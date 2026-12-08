package server

import (
	"context"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
	"mockelot/models"
)

type HTTPServer struct {
	httpServer         *http.Server
	httpsServer        *http.Server
	socks5Server       *SOCKS5Server
	config             *models.AppConfig
	configMutex        sync.RWMutex
	requestLogger      RequestLogger
	scriptErrorLogger  ScriptErrorLogger
	httpStopChan       chan struct{}
	httpsStopChan      chan struct{}
	certManager        *CertificateManager
	certCache          *CertCache // Certificate cache for SOCKS5 TLS interception
	proxyHandler       *ProxyHandler
	containerHandler   *ContainerHandler
	devServerHandler   *DevServerHandler
	responseHandler    *ResponseHandler   // shared response handler — kept for regex cache warming on config updates
	startupCtx         context.Context    // Context for container startup
	startupCancel      context.CancelFunc // Cancel function for startup
	logRequestMatching bool               // Enable verbose request matching logs
	dnsResolver        *DNSResolver       // DNS resolver with override support
	overlaySimModes    sync.Map           // shared fault-injection map for overlay endpoints
	proxySimModes      sync.Map           // shared fault-injection map for proxy endpoints
}

// SetOverlaySimulationMode sets fault-injection config for a system-overlay-* endpoint.
func (s *HTTPServer) SetOverlaySimulationMode(endpointID string, cfg models.OverlaySimConfig) {
	if cfg.Mode == "" || cfg.Mode == OverlaySimNormal {
		s.overlaySimModes.Delete(endpointID)
	} else {
		s.overlaySimModes.Store(endpointID, cfg)
	}
}

// SetProxySimulationMode sets fault-injection config for a proxy endpoint.
func (s *HTTPServer) SetProxySimulationMode(endpointID string, cfg models.OverlaySimConfig) {
	if cfg.Mode == "" || cfg.Mode == OverlaySimNormal {
		s.proxySimModes.Delete(endpointID)
	} else {
		s.proxySimModes.Store(endpointID, cfg)
	}
}

func NewHTTPServer(config *models.AppConfig, requestLogger RequestLogger, scriptErrorLogger ScriptErrorLogger, eventSender EventSender, containerHandler *ContainerHandler, devServerHandler *DevServerHandler, proxyHandler *ProxyHandler, logRequestMatching bool) *HTTPServer {
	certManager, err := NewCertificateManager()
	if err != nil {
		log.Printf("Warning: Failed to initialize certificate manager: %v", err)
	}

	// Proxy handler is passed in (shared with container handler)

	// Initialize DNS resolver (always create for SOCKS5 DNS support)
	var dnsResolver *DNSResolver
	if config.DNSOverrides != nil {
		dnsResolver = NewDNSResolver(config.DNSOverrides)
		log.Printf("DNS resolver initialized with %d overrides", len(config.DNSOverrides.Overrides))
	} else {
		// Create with empty config for DNS passthrough (needed for SOCKS5 UDP ASSOCIATE)
		dnsResolver = NewDNSResolver(&models.DNSOverrideConfig{
			Enabled:      false,
			UseSystemDNS: true,
		})
		log.Printf("DNS resolver initialized for SOCKS5 DNS passthrough")
	}

	return &HTTPServer{
		config:             config,
		requestLogger:      requestLogger,
		scriptErrorLogger:  scriptErrorLogger,
		httpStopChan:       make(chan struct{}),
		httpsStopChan:      make(chan struct{}),
		certManager:        certManager,
		proxyHandler:       proxyHandler,
		containerHandler:   containerHandler,
		devServerHandler:   devServerHandler,
		logRequestMatching: logRequestMatching,
		dnsResolver:        dnsResolver,
	}
}

// StartHTTP starts the HTTP server
func (s *HTTPServer) StartHTTP() error {
	// Thread-safe config access
	s.configMutex.RLock()
	port := s.config.Port
	httpToHTTPSRedirect := s.config.HTTPToHTTPSRedirect
	httpsEnabled := s.config.HTTPSEnabled
	httpsPort := s.config.HTTPSPort
	s.configMutex.RUnlock()

	var handler http.Handler

	// If HTTP to HTTPS redirect is enabled and HTTPS is enabled, use redirect handler
	if httpToHTTPSRedirect && httpsEnabled {
		handler = HTTPSRedirectHandler(httpsPort)
	} else {
		// Use normal response handler
		responseHandler := NewResponseHandler(s.config, s.requestLogger, s.scriptErrorLogger, s.proxyHandler, s.containerHandler, s.devServerHandler, s.logRequestMatching, s.dnsResolver, &s.overlaySimModes, &s.proxySimModes)
		handler = http.HandlerFunc(responseHandler.HandleRequest)
	}

	// Wrap with h2c if HTTP/2 is enabled (for cleartext HTTP/2)
	s.configMutex.RLock()
	http2Enabled := s.config.HTTP2Enabled
	s.configMutex.RUnlock()

	if http2Enabled {
		h2s := &http2.Server{}
		handler = h2c.NewHandler(handler, h2s)
	}

	// Create HTTP server
	s.httpServer = &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting HTTP server on port %d", port)
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("HTTP server error: %v", err)
		}
		s.httpStopChan <- struct{}{}
	}()

	return nil
}

// StartHTTPS starts the HTTPS server with TLS configuration
func (s *HTTPServer) StartHTTPS() error {
	if s.certManager == nil {
		return fmt.Errorf("certificate manager not initialized")
	}

	// Thread-safe config access
	s.configMutex.RLock()
	httpsPort := s.config.HTTPSPort
	certMode := s.config.CertMode
	certPaths := s.config.CertPaths
	certNames := s.config.CertNames
	s.configMutex.RUnlock()

	// Default to auto mode if not specified
	if certMode == "" {
		certMode = models.CertModeAuto
	}

	// Always start with defaults
	dnsNames, ipAddresses := GetDefaultCertNames()

	// If custom names provided, append them to the defaults
	if len(certNames) > 0 {
		customDNS, customIPs := ParseCertNames(certNames)
		dnsNames = append(dnsNames, customDNS...)
		ipAddresses = append(ipAddresses, customIPs...)
	}

	var certPEM, keyPEM []byte
	var err error

	switch certMode {
	case models.CertModeAuto:
		// Auto-generate certificates
		var caCert *x509.Certificate
		var caPrivKey *rsa.PrivateKey

		// Check if CA exists, otherwise generate it
		if s.certManager.CAExists() {
			caCert, caPrivKey, err = s.certManager.LoadCA()
			if err != nil {
				log.Printf("Failed to load existing CA, generating new one: %v", err)
				caCert, caPrivKey, err = s.certManager.GenerateCA()
				if err != nil {
					return fmt.Errorf("failed to generate CA: %w", err)
				}
			}
		} else {
			caCert, caPrivKey, err = s.certManager.GenerateCA()
			if err != nil {
				return fmt.Errorf("failed to generate CA: %w", err)
			}
		}

		// Generate server certificate with custom or default names
		certPEM, keyPEM, err = s.certManager.GenerateServerCert(caCert, caPrivKey, dnsNames, ipAddresses)
		if err != nil {
			return fmt.Errorf("failed to generate server certificate: %w", err)
		}

	case models.CertModeCAProvided:
		// User provides CA cert + key, we generate server cert
		if certPaths.CACertPath == "" || certPaths.CAKeyPath == "" {
			return fmt.Errorf("CA certificate and key paths are required for ca-provided mode")
		}

		caCert, caPrivKey, err := LoadUserCACert(certPaths.CACertPath, certPaths.CAKeyPath)
		if err != nil {
			return fmt.Errorf("failed to load user CA certificate: %w", err)
		}

		// Generate server certificate using user's CA with custom or default names
		certPEM, keyPEM, err = s.certManager.GenerateServerCert(caCert, caPrivKey, dnsNames, ipAddresses)
		if err != nil {
			return fmt.Errorf("failed to generate server certificate with user CA: %w", err)
		}

	case models.CertModeCertProvided:
		// User provides server cert + key + optional bundle
		if certPaths.ServerCertPath == "" || certPaths.ServerKeyPath == "" {
			return fmt.Errorf("server certificate and key paths are required for cert-provided mode")
		}

		certPEM, keyPEM, err = LoadUserServerCert(certPaths.ServerCertPath, certPaths.ServerKeyPath, certPaths.ServerBundlePath)
		if err != nil {
			return fmt.Errorf("failed to load user server certificate: %w", err)
		}

	default:
		return fmt.Errorf("unknown certificate mode: %s", certMode)
	}

	// Create TLS config from PEM-encoded cert and key
	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return fmt.Errorf("failed to load TLS certificate: %w", err)
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}

	// Create response handler
	responseHandler := NewResponseHandler(s.config, s.requestLogger, s.scriptErrorLogger, s.proxyHandler, s.containerHandler, s.devServerHandler, s.logRequestMatching, s.dnsResolver, &s.overlaySimModes, &s.proxySimModes)

	// Create HTTPS server
	s.httpsServer = &http.Server{
		Addr:         fmt.Sprintf(":%d", httpsPort),
		Handler:      http.HandlerFunc(responseHandler.HandleRequest),
		TLSConfig:    tlsConfig,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Configure HTTP/2 support
	s.configMutex.RLock()
	http2Enabled := s.config.HTTP2Enabled
	s.configMutex.RUnlock()

	if http2Enabled {
		// Enable HTTP/2 (default behavior, but explicit for clarity)
		http2.ConfigureServer(s.httpsServer, &http2.Server{})
	} else {
		// Disable HTTP/2 by setting TLSNextProto to empty map
		s.httpsServer.TLSNextProto = make(map[string]func(*http.Server, *tls.Conn, http.Handler))
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting HTTPS server on port %d", httpsPort)
		// Use ListenAndServeTLS with empty strings since we provided TLSConfig
		if err := s.httpsServer.ListenAndServeTLS("", ""); err != nil && err != http.ErrServerClosed {
			log.Printf("HTTPS server error: %v", err)
		}
		s.httpsStopChan <- struct{}{}
	}()

	return nil
}

// Start starts both HTTP and HTTPS servers based on configuration
func (s *HTTPServer) Start() error {
	s.configMutex.RLock()
	httpsEnabled := s.config.HTTPSEnabled
	serverMode := s.config.ServerMode
	endpoints := s.config.Endpoints
	s.configMutex.RUnlock()

	// Default to HTTP mode if not set
	if serverMode == "" {
		serverMode = models.ServerModeHTTP
	}

	// Create cancellable context for container startup (will be used when frontend calls StartContainers)
	s.startupCtx, s.startupCancel = context.WithCancel(context.Background())

	log.Printf("Server started. Waiting for frontend to signal readiness before starting containers...")

	// Note: Containers will be started by explicit call to StartContainers() from frontend
	// This prevents race condition where backend emits progress events before frontend is ready

	// Start health checks for proxy endpoints
	if s.proxyHandler != nil {
		var proxyEndpoints []*models.Endpoint
		for i := range endpoints {
			if endpoints[i].Type == models.EndpointTypeProxy {
				proxyEndpoints = append(proxyEndpoints, &endpoints[i])
			}
		}
		s.proxyHandler.StartHealthChecks(proxyEndpoints)
	}

	if serverMode == models.ServerModeSOCKS5 {
		log.Printf("SOCKS5 mode: skipping HTTP/HTTPS listeners")
	} else {
		// Start HTTP server in HTTP mode
		if err := s.StartHTTP(); err != nil {
			return fmt.Errorf("failed to start HTTP server: %w", err)
		}

		// Start HTTPS server if enabled (only when HTTP mode is active)
		if httpsEnabled {
			if err := s.StartHTTPS(); err != nil {
				log.Printf("Failed to start HTTPS server: %v", err)
				// Don't fail completely if HTTPS fails, HTTP is still running
			}
		}
	}

	// Start SOCKS5 proxy if enabled or if in SOCKS5 mode
	s.configMutex.RLock()
	socks5Config := s.config.SOCKS5Config
	domainTakeover := s.config.DomainTakeover
	certMode := s.config.CertMode
	s.configMutex.RUnlock()

	if socks5Config != nil && (socks5Config.Enabled || serverMode == models.ServerModeSOCKS5) {
		responseHandler := NewResponseHandler(s.config, s.requestLogger, s.scriptErrorLogger, s.proxyHandler, s.containerHandler, s.devServerHandler, s.logRequestMatching, s.dnsResolver, &s.overlaySimModes, &s.proxySimModes)
		s.responseHandler = responseHandler
		responseHandler.WarmRegexCache()

		// Initialize certificate cache for TLS interception.
		// In SOCKS5 mode, TLS interception is needed whenever there are domain
		// takeover entries (the browser connects via HTTPS and we need to MITM).
		// In HTTP mode, it requires httpsEnabled to be set explicitly.
		needsTLS := httpsEnabled
		if serverMode == models.ServerModeSOCKS5 && domainTakeover != nil && len(domainTakeover.Domains) > 0 {
			needsTLS = true
		}
		if needsTLS && s.certManager != nil && (certMode == "" || certMode == models.CertModeAuto) {
			// Load or generate CA certificate for signing domain certs
			var caCert *x509.Certificate
			var caKey *rsa.PrivateKey
			var err error

			if s.certManager.CAExists() {
				caCert, caKey, err = s.certManager.LoadCA()
			} else {
				caCert, caKey, err = s.certManager.GenerateCA()
			}

			if err != nil {
				log.Printf("Warning: Failed to load/generate CA for SOCKS5 TLS interception: %v", err)
			} else {
				// Create certificate cache with capacity for 100 domain certs
				s.certCache = NewCertCache(s.certManager, caCert, caKey, 100)
				log.Printf("SOCKS5 TLS interception enabled (certificate cache initialized)")
			}
		}

		s.socks5Server = NewSOCKS5Server(socks5Config, responseHandler, s.certCache, domainTakeover, s.dnsResolver, s.requestLogger)
		go func() {
			if err := s.socks5Server.Start(); err != nil {
				log.Printf("Failed to start SOCKS5 server: %v", err)
			}
		}()
	}

	// Start monitoring for any container endpoints in config
	// This will detect and track any containers already running from previous sessions
	s.EnsureContainerMonitoring()

	return nil
}

// StopHTTP stops the HTTP server
func (s *HTTPServer) StopHTTP() error {
	if s.httpServer == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.httpServer.Shutdown(ctx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
		return err
	}

	<-s.httpStopChan
	log.Println("HTTP server stopped")
	return nil
}

// StopHTTPS stops the HTTPS server
func (s *HTTPServer) StopHTTPS() error {
	if s.httpsServer == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.httpsServer.Shutdown(ctx); err != nil {
		log.Printf("HTTPS server shutdown error: %v", err)
		return err
	}

	<-s.httpsStopChan
	log.Println("HTTPS server stopped")
	return nil
}

// EnsureContainerMonitoring starts status/stats polling for all container endpoints in config
// This is called when server starts or config is loaded to monitor any already-running containers
func (s *HTTPServer) EnsureContainerMonitoring() {
	if s.containerHandler == nil {
		log.Printf("WARNING: Container handler is nil")
		return
	}

	s.configMutex.RLock()

	// Build list of container endpoints - use pointers to ACTUAL config endpoints, not copies
	var containerEndpoints []*models.Endpoint
	for i := range s.config.Endpoints {
		endpoint := &s.config.Endpoints[i]
		if endpoint.Type == models.EndpointTypeContainer {
			containerEndpoints = append(containerEndpoints, endpoint)
		}
	}
	s.configMutex.RUnlock()

	if len(containerEndpoints) > 0 {
		// Stop any existing polling to avoid duplicates
		s.containerHandler.StopPolling()

		// Start fresh polling for all container endpoints
		s.containerHandler.StartContainerStatusPolling(containerEndpoints)
		s.containerHandler.StartContainerStatsPolling(containerEndpoints)
	}
}

// StartContainers starts all enabled container endpoints
// This should be called by the frontend after it's ready to receive progress events
func (s *HTTPServer) StartContainers() error {
	s.configMutex.RLock()
	endpoints := s.config.Endpoints
	s.configMutex.RUnlock()

	if s.containerHandler == nil {
		log.Printf("WARNING: Container handler not available")
		return nil
	}

	var containerEndpoints []*models.Endpoint
	for i := range endpoints {
		endpoint := &endpoints[i]
		if endpoint.Type == models.EndpointTypeContainer && endpoint.IsEnabled() {
			// Check if container is already running
			status := s.containerHandler.GetContainerStatus(endpoint.ID)

			if status != nil && status.Running {
				// Container is already running
				if endpoint.ContainerConfig != nil && endpoint.ContainerConfig.RestartOnServerStart {
					// Restart the container
					// Stop first
					if err := s.containerHandler.StopContainer(s.startupCtx, endpoint); err != nil {
						log.Printf("Failed to stop container for endpoint %s: %v", endpoint.Name, err)
						// Check if cancelled
						if s.startupCtx.Err() != nil {
							return fmt.Errorf("startup cancelled: %w", s.startupCtx.Err())
						}
						// Continue with other containers even if one fails
						continue
					}

					// Then start
					if err := s.containerHandler.StartContainer(s.startupCtx, endpoint); err != nil {
						log.Printf("Failed to start container for endpoint %s: %v", endpoint.Name, err)
						// Check if cancelled
						if s.startupCtx.Err() != nil {
							return fmt.Errorf("startup cancelled: %w", s.startupCtx.Err())
						}
						// Continue with other containers even if one fails
					}
				}
				// Skip starting - container is already running and RestartOnServerStart is false
			} else {
				// Container is not running, start it normally
				if err := s.containerHandler.StartContainer(s.startupCtx, endpoint); err != nil {
					log.Printf("Failed to start container for endpoint %s: %v", endpoint.Name, err)
					// Check if cancelled
					if s.startupCtx.Err() != nil {
						return fmt.Errorf("startup cancelled: %w", s.startupCtx.Err())
					}
					// Continue with other containers even if one fails
				}
			}

			containerEndpoints = append(containerEndpoints, endpoint)
		}
	}

	// Start container status and stats polling (status: 10s, stats: 5s)
	if len(containerEndpoints) > 0 {
		s.containerHandler.StartContainerStatusPolling(containerEndpoints)
		s.containerHandler.StartContainerStatsPolling(containerEndpoints)
	}

	return nil
}

// StartDevServers starts all enabled dev server endpoints.
// Should be called by the frontend after it's ready to receive progress events.
// Uses the server's startup context so that Stop() can cancel in-progress starts.
func (s *HTTPServer) StartDevServers() error {
	if s.devServerHandler == nil {
		return nil
	}
	s.configMutex.RLock()
	endpoints := s.config.Endpoints
	s.configMutex.RUnlock()

	for i := range endpoints {
		endpoint := &endpoints[i]
		if endpoint.Type == models.EndpointTypeDevServer && endpoint.IsEnabled() {
			cfg := endpoint.DevServerConfig
			if cfg == nil || !cfg.StartOnBoot {
				continue
			}
			ep := endpoint // capture
			go func() {
				if err := s.devServerHandler.StartDevServer(s.startupCtx, ep); err != nil {
					if s.startupCtx.Err() != nil {
						log.Printf("[DevServer] Startup cancelled for %s", ep.Name)
						return
					}
					log.Printf("[DevServer] Failed to start %s: %v", ep.Name, err)
				}
			}()
		}
	}
	return nil
}

// Stop stops both HTTP and HTTPS servers
func (s *HTTPServer) Stop() error {
	var httpErr, httpsErr error

	// Cancel any in-progress startup (container pulls, dev server installs, etc.)
	// so those goroutines bail out before we tear down the children they'd create.
	if s.startupCancel != nil {
		s.startupCancel()
	}

	// Stop proxy health checks
	if s.proxyHandler != nil {
		s.proxyHandler.StopHealthChecks()
	}

	// Stop SOCKS5 server if running
	if s.socks5Server != nil {
		if err := s.socks5Server.Stop(); err != nil {
			log.Printf("Error stopping SOCKS5 server: %v", err)
		}
	}

	// Stop dev servers before stopping HTTP servers
	if s.devServerHandler != nil {
		s.devServerHandler.StopAll()
	}

	// Stop containers before stopping servers
	if s.containerHandler != nil {
		// Stop polling goroutines first
		s.containerHandler.StopPolling()

		s.configMutex.RLock()
		endpoints := s.config.Endpoints
		s.configMutex.RUnlock()

		for i := range endpoints {
			endpoint := &endpoints[i]
			if endpoint.Type == models.EndpointTypeContainer {
				if err := s.containerHandler.StopContainer(context.Background(), endpoint); err != nil {
					log.Printf("Error stopping container for endpoint %s: %v", endpoint.Name, err)
				}
			}
		}
	}

	// Stop HTTP server if running
	if s.httpServer != nil {
		httpErr = s.StopHTTP()
	}

	// Stop HTTPS server if running
	if s.httpsServer != nil {
		httpsErr = s.StopHTTPS()
	}

	// Return first error encountered
	if httpErr != nil {
		return httpErr
	}
	if httpsErr != nil {
		return httpsErr
	}

	log.Println("All servers stopped")
	return nil
}

// RestartHTTPS restarts the HTTPS server (used after CA regeneration)
func (s *HTTPServer) RestartHTTPS() error {
	// Stop HTTPS server if running
	if s.httpsServer != nil {
		if err := s.StopHTTPS(); err != nil {
			log.Printf("Error stopping HTTPS server: %v", err)
		}
		// Reset the stop channel
		s.httpsStopChan = make(chan struct{})
	}

	// Start HTTPS server
	return s.StartHTTPS()
}

func (s *HTTPServer) UpdateConfig(newConfig *models.AppConfig) {
	s.configMutex.Lock()
	defer s.configMutex.Unlock()
	s.config = newConfig

	// Invalidate and re-warm the regex cache so all new patterns are pre-compiled
	// before the next request arrives. This runs in a goroutine to avoid blocking
	// the caller (app.go) while potentially compiling many new regexes.
	if s.responseHandler != nil {
		rh := s.responseHandler
		go func() {
			rh.InvalidateRegexCache()
			rh.WarmRegexCache()
		}()
	}

	// Update DNS resolver configuration
	if s.dnsResolver != nil {
		if newConfig.DNSOverrides != nil {
			s.dnsResolver.UpdateConfig(newConfig.DNSOverrides)
			log.Printf("[Server] Updated DNS resolver with %d overrides", len(newConfig.DNSOverrides.Overrides))
		} else {
			// Update to empty config for passthrough
			s.dnsResolver.UpdateConfig(&models.DNSOverrideConfig{
				Enabled:      false,
				UseSystemDNS: true,
			})
			log.Printf("[Server] Updated DNS resolver for passthrough mode")
		}
	} else {
		// Create DNS resolver if it doesn't exist (shouldn't happen but safety check)
		if newConfig.DNSOverrides != nil {
			s.dnsResolver = NewDNSResolver(newConfig.DNSOverrides)
			log.Printf("[Server] Created DNS resolver with %d overrides", len(newConfig.DNSOverrides.Overrides))
		} else {
			s.dnsResolver = NewDNSResolver(&models.DNSOverrideConfig{
				Enabled:      false,
				UseSystemDNS: true,
			})
			log.Printf("[Server] Created DNS resolver for passthrough mode")
		}
	}
}

// UpdateDomainTakeover updates the domain takeover configuration for the SOCKS5 server
func (s *HTTPServer) UpdateDomainTakeover(domainTakeover *models.DomainTakeoverConfig) {
	s.configMutex.Lock()
	defer s.configMutex.Unlock()

	// Update the config
	s.config.DomainTakeover = domainTakeover

	// Update the SOCKS5 server if it exists
	if s.socks5Server != nil {
		s.socks5Server.UpdateDomainTakeover(domainTakeover)
	}
}

// GetProxyHealthStatus returns the health status for a proxy endpoint
func (s *HTTPServer) GetProxyHealthStatus(endpointID string) *models.HealthStatus {
	if s.proxyHandler == nil {
		return nil
	}
	return s.proxyHandler.GetHealthStatus(endpointID)
}

// GetContainerHealthStatus returns the health status for a container endpoint
func (s *HTTPServer) GetContainerHealthStatus(endpointID string) *models.HealthStatus {
	if s.containerHandler == nil {
		return nil
	}
	return s.containerHandler.GetHealthStatus(endpointID)
}

// GetContainerStatus returns the runtime status for a container endpoint
func (s *HTTPServer) GetContainerStatus(endpointID string) *models.ContainerStatus {
	if s.containerHandler == nil {
		return nil
	}
	return s.containerHandler.GetContainerStatus(endpointID)
}

// GetContainerStats returns the resource usage stats for a container endpoint
func (s *HTTPServer) GetContainerStats(endpointID string) *models.ContainerStats {
	if s.containerHandler == nil {
		return nil
	}
	return s.containerHandler.GetContainerStats(endpointID)
}

// GetContainerLogs retrieves container stdout/stderr logs
func (s *HTTPServer) GetContainerLogs(ctx context.Context, endpointID string, tail int) (string, error) {
	if s.containerHandler == nil {
		return "", fmt.Errorf("container handler not available")
	}
	return s.containerHandler.GetContainerLogs(ctx, endpointID, tail)
}

// StartSingleContainer starts a single container endpoint
func (s *HTTPServer) StartSingleContainer(ctx context.Context, endpoint *models.Endpoint) error {
	if s.containerHandler == nil {
		return fmt.Errorf("container handler not available")
	}

	if err := s.containerHandler.StartContainer(ctx, endpoint); err != nil {
		return fmt.Errorf("failed to start container: %w", err)
	}

	return nil
}

// StopSingleContainer stops (and removes) a single container endpoint
func (s *HTTPServer) StopSingleContainer(ctx context.Context, endpoint *models.Endpoint) error {
	if s.containerHandler == nil {
		return fmt.Errorf("container handler not available")
	}

	if err := s.containerHandler.StopContainer(ctx, endpoint); err != nil {
		return fmt.Errorf("failed to stop container: %w", err)
	}

	return nil
}

// GetSOCKS5Server returns the SOCKS5 server instance
func (s *HTTPServer) GetSOCKS5Server() *SOCKS5Server {
	return s.socks5Server
}

// RestartContainer restarts a container endpoint
func (s *HTTPServer) RestartContainer(ctx context.Context, endpoint *models.Endpoint) error {
	if s.containerHandler == nil {
		return fmt.Errorf("container handler not available")
	}

	if err := s.containerHandler.StopContainer(ctx, endpoint); err != nil {
		return fmt.Errorf("failed to stop container: %w", err)
	}

	if err := s.containerHandler.StartContainer(ctx, endpoint); err != nil {
		return fmt.Errorf("failed to start container: %w", err)
	}

	return nil
}

// StartSingleDevServer starts a single dev server endpoint
func (s *HTTPServer) StartSingleDevServer(ctx context.Context, endpoint *models.Endpoint) error {
	if s.devServerHandler == nil {
		return fmt.Errorf("dev server handler not available")
	}
	return s.devServerHandler.StartDevServer(ctx, endpoint)
}

// StopSingleDevServer stops a single dev server endpoint
func (s *HTTPServer) StopSingleDevServer(endpoint *models.Endpoint) error {
	if s.devServerHandler == nil {
		return fmt.Errorf("dev server handler not available")
	}
	return s.devServerHandler.StopDevServer(endpoint)
}

// RestartSingleDevServer restarts a single dev server endpoint
func (s *HTTPServer) RestartSingleDevServer(ctx context.Context, endpoint *models.Endpoint) error {
	if s.devServerHandler == nil {
		return fmt.Errorf("dev server handler not available")
	}
	if err := s.devServerHandler.StopDevServer(endpoint); err != nil {
		log.Printf("[DevServer] Stop error during restart for %s: %v", endpoint.Name, err)
	}
	return s.devServerHandler.StartDevServer(ctx, endpoint)
}

// GetDevServerStatus returns the status of a dev server endpoint
func (s *HTTPServer) GetDevServerStatus(endpointID string) *models.DevServerStatus {
	if s.devServerHandler == nil {
		return nil
	}
	return s.devServerHandler.GetDevServerStatus(endpointID)
}

// GetDevServerLogs returns buffered output from a dev server process
func (s *HTTPServer) GetDevServerLogs(endpointID string, tail int) string {
	if s.devServerHandler == nil {
		return ""
	}
	return s.devServerHandler.GetDevServerLogs(endpointID, tail)
}