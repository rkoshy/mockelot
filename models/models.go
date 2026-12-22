package models

import (
	"time"
)

// ResponseMode constants
const (
	ResponseModeStatic   = "static"   // Simple static response (default)
	ResponseModeTemplate = "template" // Go text/template with request context
	ResponseModeScript   = "script"   // JavaScript (goja) for complex logic
)

// ValidationMode constants
const (
	ValidationModeNone   = "none"   // No validation (default) - always match
	ValidationModeStatic = "static" // Static text match (exact or contains)
	ValidationModeRegex  = "regex"  // Regex match with named group extraction
	ValidationModeScript = "script" // JavaScript validation with variable extraction
)

// ValidationMatchType constants for static validation
const (
	ValidationMatchExact    = "exact"    // Body must exactly match pattern
	ValidationMatchContains = "contains" // Body must contain pattern
)

// HeaderValidationMode constants for header validation
const (
	HeaderValidationModeNone     = "none"     // No validation (default)
	HeaderValidationModeExact    = "exact"    // Exact match
	HeaderValidationModeContains = "contains" // Contains substring
	HeaderValidationModeRegex    = "regex"    // Regex pattern
	HeaderValidationModeScript   = "script"   // JavaScript expression
)

// OverlaySimConfig configures fault-injection for a system-overlay-* endpoint.
// All fields are optional — zero values use the handler's defaults.
type OverlaySimConfig struct {
	Mode        string `json:"mode"`                   // "normal"|"timeout"|"dns_error"|"other"
	TimeoutSecs int    `json:"timeout_secs,omitempty"` // for "timeout" mode (default 30 s)
	StatusCode  int    `json:"status_code,omitempty"`  // for "other" mode
}

// WebSocket opcode name constants
const (
	WSOpcodeText         = "TEXT"
	WSOpcodeBinary       = "BINARY"
	WSOpcodePing         = "PING"
	WSOpcodePong         = "PONG"
	WSOpcodeClose        = "CLOSE"
	WSOpcodeContinuation = "CONTINUATION"
)

// WebSocket frame direction constants
const (
	WSDirectionSend = "send" // client → server  (↑)
	WSDirectionRecv = "recv" // server → client  (↓)
)

// SSEEvent represents a single Server-Sent Events event captured during a proxied SSE stream
type SSEEvent struct {
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"`              // ISO8601/RFC3339Nano
	OffsetMs  int64  `json:"offset_ms"`              // ms elapsed since the SSE stream opened
	EventType string `json:"event_type"`             // "message" (default) or custom event: field value
	EventID   string `json:"event_id,omitempty"`     // SSE id: field value
	Data      string `json:"data"`                   // Joined data: field lines
	DataSize  int    `json:"data_size"`              // Total size of data in bytes
	RawText   string `json:"raw_text"`               // Full unparsed event block for display
	Retry     int    `json:"retry,omitempty"`        // SSE retry: field in ms (if present)
}

// WebSocketEvent represents a single WebSocket frame captured during a proxied connection
type WebSocketEvent struct {
	ID          string `json:"id"`
	Timestamp   string `json:"timestamp"`              // ISO8601/RFC3339Nano
	OffsetMs    int64  `json:"offset_ms"`              // ms elapsed since the WS upgrade
	Direction   string `json:"direction"`              // WSDirectionSend / WSDirectionRecv
	Opcode      string `json:"opcode"`                 // WSOpcodeText, WSOpcodeBinary, etc.
	DataSize    int    `json:"data_size"`              // payload size in bytes
	DataPreview string `json:"data_preview,omitempty"` // first 200 chars for TEXT frames
	CloseCode   int    `json:"close_code,omitempty"`   // for CLOSE frames
	CloseText   string `json:"close_text,omitempty"`   // for CLOSE frames
}

// ServerMode constants for server operation mode
const (
	ServerModeHTTP   = "http"   // Start HTTP (and optionally HTTPS) listener
	ServerModeSOCKS5 = "socks5" // Start only SOCKS5 proxy, no HTTP/HTTPS listener
)

// CertMode constants for HTTPS certificate modes
const (
	CertModeAuto         = "auto"          // Auto-generate CA and server certs
	CertModeCAProvided   = "ca-provided"   // User provides CA cert + key
	CertModeCertProvided = "cert-provided" // User provides server cert + key + bundle
)

// CORSMode constants for CORS configuration modes
const (
	CORSModeHeaders = "headers" // Use header list with JavaScript expressions
	CORSModeScript  = "script"  // Use custom JavaScript script
)

// TranslationRule is a single regex match/replace pair used in multi-rule translation.
// Rules are evaluated in order; the first matching rule wins (nginx `rewrite ... break` semantics).
type TranslationRule struct {
	Pattern string `json:"pattern" yaml:"pattern"` // Go regex applied to the request path
	Replace string `json:"replace" yaml:"replace"` // Replacement string ($1, $2, … for capture groups)
}

// PathTranslationMode constants for endpoint path translation
const (
	TranslationModeNone      = "none"      // No translation - use path as-is
	TranslationModeStrip     = "strip"     // Strip prefix before matching
	TranslationModeTranslate = "translate" // Regex match/replace
)

// EndpointType constants for different endpoint behaviors
const (
	EndpointTypeMock       = "mock"        // Script-based mock responses
	EndpointTypeProxy      = "proxy"       // Reverse proxy with translation
	EndpointTypeContainer  = "container"   // Docker container management
	EndpointTypeFileServer = "file_server" // Serve a local directory
	EndpointTypeDevServer  = "dev_server"  // Local dev server (npm/yarn/pnpm/custom)
)

// CSP directive name constants — all standard directives recognised by browsers
const (
	CSPDirectiveDefaultSrc              = "default-src"
	CSPDirectiveScriptSrc               = "script-src"
	CSPDirectiveStyleSrc                = "style-src"
	CSPDirectiveImgSrc                  = "img-src"
	CSPDirectiveConnectSrc              = "connect-src"
	CSPDirectiveFontSrc                 = "font-src"
	CSPDirectiveFrameSrc                = "frame-src"
	CSPDirectiveFrameAncestors          = "frame-ancestors"
	CSPDirectiveFormAction              = "form-action"
	CSPDirectiveMediaSrc                = "media-src"
	CSPDirectiveObjectSrc               = "object-src"
	CSPDirectiveWorkerSrc               = "worker-src"
	CSPDirectiveScriptSrcAttr           = "script-src-attr"
	CSPDirectiveScriptSrcElem           = "script-src-elem"
	CSPDirectiveManifestSrc             = "manifest-src"
	CSPDirectiveBaseURI                 = "base-uri"
	CSPDirectiveChildSrc                = "child-src"
	CSPDirectiveNavigateTo              = "navigate-to"
	CSPDirectiveUpgradeInsecureRequests = "upgrade-insecure-requests"
	CSPDirectiveBlockAllMixedContent    = "block-all-mixed-content"
	CSPDirectiveReportURI               = "report-uri"
	CSPDirectiveReportTo                = "report-to"
)

// CSPDirective represents a single CSP directive (e.g. "img-src" with its source list)
type CSPDirective struct {
	Name    string   `json:"name" yaml:"name"`       // e.g. "default-src", "img-src"
	Sources []string `json:"sources" yaml:"sources"` // e.g. ["'self'", "blob:", "*.example.com"]
}

// CSPConfig holds a structured Content-Security-Policy definition
type CSPConfig struct {
	Enabled    bool           `json:"enabled" yaml:"enabled"`
	Directives []CSPDirective `json:"directives,omitempty" yaml:"directives,omitempty"`
}

// BuildHeader serialises the CSPConfig into a Content-Security-Policy header value.
// Returns an empty string when not enabled or when there are no directives.
func (c *CSPConfig) BuildHeader() string {
	if c == nil || !c.Enabled || len(c.Directives) == 0 {
		return ""
	}
	var parts []string
	for _, d := range c.Directives {
		if d.Name == "" {
			continue
		}
		// Directives with no sources (e.g. upgrade-insecure-requests) are emitted as bare names
		if len(d.Sources) == 0 {
			parts = append(parts, d.Name)
		} else {
			parts = append(parts, d.Name+" "+joinSources(d.Sources))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	result := ""
	for i, p := range parts {
		if i > 0 {
			result += "; "
		}
		result += p
	}
	return result
}

// joinSources joins CSP source tokens with a single space.
func joinSources(sources []string) string {
	result := ""
	for i, s := range sources {
		if i > 0 {
			result += " "
		}
		result += s
	}
	return result
}

// DefaultCSPConfig returns a sensible baseline CSP configuration that allows
// normal single-origin web app operation without breaking common patterns.
func DefaultCSPConfig() *CSPConfig {
	return &CSPConfig{
		Enabled: true,
		Directives: []CSPDirective{
		{Name: CSPDirectiveDefaultSrc, Sources: []string{"'self'", "blob:", "data:", "ws:"}},
		{Name: CSPDirectiveScriptSrc, Sources: []string{"'self'", "'unsafe-eval'"}},
		// script-src-attr covers inline event handlers (onclick="...", onload="...", etc.)
		// script-src-elem covers inline <script> blocks and external script URLs.
		// Both are treated separately from script-src by modern browsers.
		{Name: CSPDirectiveScriptSrcAttr, Sources: []string{"'unsafe-inline'"}},
		{Name: "script-src-elem", Sources: []string{"'self'", "'unsafe-eval'", "'unsafe-inline'"}},
		{Name: CSPDirectiveStyleSrc, Sources: []string{"'self'", "'unsafe-inline'"}},
		{Name: CSPDirectiveImgSrc, Sources: []string{"'self'", "blob:", "data:"}},
		{Name: CSPDirectiveWorkerSrc, Sources: []string{"'self'", "blob:"}},
		},
	}
}

// HeaderManipulation mode constants for proxy endpoints
const (
	HeaderModeDrop       = "drop"       // Drop the header
	HeaderModeReplace    = "replace"    // Replace with static value
	HeaderModeExpression = "expression" // JS expression for dynamic value
)

// DomainFilterMode constants for endpoint domain filtering
const (
	DomainFilterModeAny      = "any"      // Match any domain (no filtering)
	DomainFilterModeAll      = "all"      // Match all intercepted domains
	DomainFilterModeSpecific = "specific" // Match specific selected domains
)

// HeaderValidation defines validation for a single request header
type HeaderValidation struct {
	Name       string `json:"name" yaml:"name"`                                 // Header name to validate
	Mode       string `json:"mode,omitempty" yaml:"mode,omitempty"`             // Validation mode: "none", "exact", "contains", "regex", "script"
	Value      string `json:"value,omitempty" yaml:"value,omitempty"`           // For exact/contains modes
	Pattern    string `json:"pattern,omitempty" yaml:"pattern,omitempty"`       // For regex mode
	Expression string `json:"expression,omitempty" yaml:"expression,omitempty"` // For script mode (JS)
	Required   bool   `json:"required,omitempty" yaml:"required,omitempty"`     // Whether header must exist
}

// RequestValidation defines how to validate and extract data from request body
type RequestValidation struct {
	Mode      string              `json:"mode,omitempty" yaml:"mode,omitempty"`             // "none", "static", "regex", "script"
	Pattern   string              `json:"pattern,omitempty" yaml:"pattern,omitempty"`       // Static text or regex pattern
	MatchType string              `json:"match_type,omitempty" yaml:"match_type,omitempty"` // For static: "exact" or "contains"
	Script    string              `json:"script,omitempty" yaml:"script,omitempty"`         // JavaScript validation script
	Headers   []HeaderValidation  `json:"headers,omitempty" yaml:"headers,omitempty"`       // Header validations (AND logic with body)
}

// MethodResponse represents the configuration for a specific HTTP method's response
type MethodResponse struct {
	ID            string            `json:"id,omitempty" yaml:"id,omitempty"`                         // Unique identifier for this response rule
	Enabled       *bool             `json:"enabled,omitempty" yaml:"enabled,omitempty"`               // Whether this response is enabled (default: true)
	PathPattern   string            `json:"path_pattern" yaml:"path_pattern"`                         // Glob pattern like /api/*, regex like ^/api/v[0-9]+, or exact match
	Methods       []string          `json:"methods" yaml:"methods"`                                   // HTTP methods this response applies to (GET, POST, etc.)
	StatusCode    int               `json:"status_code" yaml:"status_code"`                           // HTTP response status code
	StatusText    string            `json:"status_text,omitempty" yaml:"status_text,omitempty"`       // Status text description
	Headers       map[string]string `json:"headers,omitempty" yaml:"headers,omitempty"`               // Response headers
	Body          string            `json:"body,omitempty" yaml:"body,omitempty"`                     // Response body (used for static and template modes)
	ResponseDelay int               `json:"response_delay,omitempty" yaml:"response_delay,omitempty"` // Delay in milliseconds before sending response
	ResponseMode       string             `json:"response_mode,omitempty" yaml:"response_mode,omitempty"`       // Response mode: "static", "template", or "script"
	ScriptBody         string             `json:"script_body,omitempty" yaml:"script_body,omitempty"`           // JavaScript code for script mode
	RequestValidation  *RequestValidation `json:"request_validation,omitempty" yaml:"request_validation,omitempty"` // Request body validation config
	UseGlobalCORS      *bool              `json:"use_global_cors,omitempty" yaml:"use_global_cors,omitempty"`   // Whether to use global CORS (nil=use group setting, true=use, false=disable)
	CSP                *CSPConfig         `json:"csp,omitempty" yaml:"csp,omitempty"`                           // Structured Content-Security-Policy header
}

// IsEnabled returns whether this response rule is enabled (defaults to true if not set)
func (r *MethodResponse) IsEnabled() bool {
	return r.Enabled == nil || *r.Enabled
}

// ResponseGroup represents a named group of response rules
type ResponseGroup struct {
	ID            string           `json:"id,omitempty" yaml:"id,omitempty"`                               // Unique identifier for this group
	Name          string           `json:"name" yaml:"name"`                                               // Display name for the group
	Expanded      *bool            `json:"expanded,omitempty" yaml:"expanded,omitempty"`                   // Whether group is expanded in UI (default: true)
	Enabled       *bool            `json:"enabled,omitempty" yaml:"enabled,omitempty"`                     // Whether all responses in group are enabled (default: true)
	UseGlobalCORS *bool            `json:"use_global_cors,omitempty" yaml:"use_global_cors,omitempty"`     // Whether to use global CORS (nil=enabled, true=use, false=disable)
	Responses     []MethodResponse `json:"responses,omitempty" yaml:"responses,omitempty"`                 // Responses within this group
}

// IsExpanded returns whether this group is expanded (defaults to true if not set)
func (g *ResponseGroup) IsExpanded() bool {
	return g.Expanded == nil || *g.Expanded
}

// IsEnabled returns whether this group is enabled (defaults to true if not set)
func (g *ResponseGroup) IsEnabled() bool {
	return g.Enabled == nil || *g.Enabled
}

// ResponseItem represents either a single response or a group of responses
// This allows mixing groups and individual responses in the same list
type ResponseItem struct {
	Type     string          `json:"type" yaml:"type"`                             // "response" or "group"
	Response *MethodResponse `json:"response,omitempty" yaml:"response,omitempty"` // Set if Type is "response"
	Group    *ResponseGroup  `json:"group,omitempty" yaml:"group,omitempty"`       // Set if Type is "group"
}

// HeaderManipulation defines how to modify a header (for proxy endpoints)
type HeaderManipulation struct {
	Name       string `json:"name" yaml:"name"`                                 // Header name
	Mode       string `json:"mode" yaml:"mode"`                                 // "drop", "replace", "expression"
	Value      string `json:"value,omitempty" yaml:"value,omitempty"`           // For replace mode
	Expression string `json:"expression,omitempty" yaml:"expression,omitempty"` // For expression mode (JS)
}

// StatusTranslation defines status code mapping (for proxy endpoints)
type StatusTranslation struct {
	FromPattern string `json:"from_pattern" yaml:"from_pattern"` // e.g., "5xx", "404", "2xx"
	ToCode      int    `json:"to_code" yaml:"to_code"`           // e.g., 403
}

// ProxyConfig contains reverse proxy configuration
type ProxyConfig struct {
	BackendURL             string `json:"backend_url" yaml:"backend_url"`
	ConnectTimeoutSeconds  int    `json:"connect_timeout_seconds,omitempty" yaml:"connect_timeout_seconds,omitempty"` // TCP dial timeout (default 30s)
	TimeoutSeconds         int    `json:"timeout_seconds" yaml:"timeout_seconds"`                                     // Total request timeout; 0 = unlimited

	// Path translation uses endpoint's TranslationMode, TranslatePattern, TranslateReplace

	// Header manipulation
	InboundHeaders  []HeaderManipulation `json:"inbound_headers,omitempty" yaml:"inbound_headers,omitempty"`
	OutboundHeaders []HeaderManipulation `json:"outbound_headers,omitempty" yaml:"outbound_headers,omitempty"`

	// Status code translation
	StatusPassthrough bool                `json:"status_passthrough" yaml:"status_passthrough"` // Default: true
	StatusTranslation []StatusTranslation `json:"status_translation,omitempty" yaml:"status_translation,omitempty"`

	// Body transformation
	RequestBodyTransform string `json:"request_body_transform,omitempty" yaml:"request_body_transform,omitempty"` // JS script applied to request body before forwarding
	BodyTransform        string `json:"body_transform,omitempty" yaml:"body_transform,omitempty"`                 // JS script applied to response body

	// Health check
	HealthCheckEnabled  bool   `json:"health_check_enabled" yaml:"health_check_enabled"`
	HealthCheckInterval int    `json:"health_check_interval" yaml:"health_check_interval"`         // Seconds, default: 30
	HealthCheckPath     string `json:"health_check_path,omitempty" yaml:"health_check_path,omitempty"` // Default: "/"

	// Content Security Policy — structured CSP header generation
	CSP *CSPConfig `json:"csp,omitempty" yaml:"csp,omitempty"`
}

// DefaultContainerInboundHeaders returns the default inbound header manipulation rules for container endpoints.
// These rules ensure proper proxying to containers by:
// - Dropping hop-by-hop headers that should not be forwarded
// - Setting Host header to the container's dynamic port (127.0.0.1:PORT)
// - Adding X-Forwarded-* headers for proxy transparency
func DefaultContainerInboundHeaders() []HeaderManipulation {
	return []HeaderManipulation{
		// Drop hop-by-hop headers (RFC 7230 section 6.1)
		{Name: "Connection", Mode: HeaderModeDrop},
		{Name: "Keep-Alive", Mode: HeaderModeDrop},
		{Name: "Proxy-Authenticate", Mode: HeaderModeDrop},
		{Name: "Proxy-Authorization", Mode: HeaderModeDrop},
		{Name: "Te", Mode: HeaderModeDrop},
		{Name: "Trailers", Mode: HeaderModeDrop},
		{Name: "Transfer-Encoding", Mode: HeaderModeDrop},
		{Name: "Upgrade", Mode: HeaderModeDrop},

		// Set Host to container backend (127.0.0.1:DYNAMIC_PORT)
		// The hostPort variable is provided by ContainerHandler via customContext
		{Name: "Host", Mode: HeaderModeExpression, Expression: `"127.0.0.1:" + request.hostPort`},

		// Add X-Forwarded-* headers for proxy transparency
		{Name: "X-Forwarded-For", Mode: HeaderModeExpression, Expression: `request.remoteAddr`},
		{Name: "X-Forwarded-Host", Mode: HeaderModeExpression, Expression: `request.host`},
		{Name: "X-Forwarded-Proto", Mode: HeaderModeExpression, Expression: `request.scheme`},
	}
}

// VolumeMapping defines a volume mount (for container endpoints)
type VolumeMapping struct {
	HostPath      string `json:"host_path" yaml:"host_path"`           // Host directory or volume name
	ContainerPath string `json:"container_path" yaml:"container_path"` // Container mount point
	ReadOnly      bool   `json:"read_only" yaml:"read_only"`           // Default: false
}

// EnvironmentVar defines an environment variable (for container endpoints)
type EnvironmentVar struct {
	Name       string `json:"name" yaml:"name"`
	Value      string `json:"value,omitempty" yaml:"value,omitempty"`           // Static value
	Expression string `json:"expression,omitempty" yaml:"expression,omitempty"` // JS expression for dynamic value
}

// FileServerConfig contains configuration for file server endpoints.
// A file server endpoint serves files from a local directory, with optional SSI processing.
// Path translation uses the endpoint's TranslationMode/TranslatePattern/TranslateReplace fields
// (identical to proxy endpoints). The translated path is joined onto BasePath to locate the file.
//
// SSI virtual includes (<!--#include virtual="..."-->) are resolved by re-issuing the virtual
// path as a new internal sub-request through the full endpoint matching pipeline — the same way
// a browser request would be handled. No separate path-mapping config is needed.
type FileServerConfig struct {
	BasePath        string       `json:"base_path" yaml:"base_path"`                                       // Filesystem directory to serve from
	EnableSSI       bool         `json:"enable_ssi" yaml:"enable_ssi"`                                     // Process SSI directives in .shtml files
	SpaFallback     bool         `json:"spa_fallback" yaml:"spa_fallback"`                                 // Serve fallback file for unknown paths (SPA client-side routing)
	SpaFallbackFile string       `json:"spa_fallback_file,omitempty" yaml:"spa_fallback_file,omitempty"`   // File to serve for unmatched paths (default: index.html)
	ProxyConfig     *ProxyConfig `json:"proxy_config,omitempty" yaml:"proxy_config,omitempty"`             // Header manipulation and status translation
}

// DomainFilter defines domain-based filtering for endpoints (SOCKS5 proxy)
// Allows endpoints to be scoped to specific domains from the takeover list
type DomainFilter struct {
	Mode     string   `json:"mode" yaml:"mode"`           // "any", "all", "specific"
	Patterns []string `json:"patterns,omitempty" yaml:"patterns,omitempty"` // For "specific" mode - selected domain patterns
}

// ContainerConfig contains Docker container configuration
// A container is a special type of proxy where the backend is a dynamically-started container.
// The ProxyConfig handles HTTP proxying (headers, status codes, health checks, etc.)
// Container-specific fields handle Docker/Podman management (image, volumes, environment, etc.)
type ContainerConfig struct {
	// Proxy configuration - handles HTTP proxying to the container
	// Note: BackendURL is not used for containers (dynamically set to http://127.0.0.1:{hostPort})
	// Note: Health check fields in ProxyConfig apply to the container's HTTP endpoint
	ProxyConfig ProxyConfig `json:"proxy_config" yaml:"proxy_config"`

	// Container image and startup
	ImageName     string   `json:"image_name" yaml:"image_name"`
	ContainerPort int      `json:"container_port" yaml:"container_port"`
	ExposedPorts  []string `json:"exposed_ports,omitempty" yaml:"exposed_ports,omitempty"` // Ports detected from image inspection (e.g., ["80/tcp", "443/tcp"])
	PullOnStartup bool     `json:"pull_on_startup" yaml:"pull_on_startup"`                 // Default: true
	RestartPolicy string   `json:"restart_policy,omitempty" yaml:"restart_policy,omitempty"` // "no", "always", "unless-stopped", "on-failure"

	// Port mapping (Mockelot forwards to container on this port)
	// The endpoint's PathPrefix determines routing, container receives on ContainerPort

	// Volume mappings
	Volumes []VolumeMapping `json:"volumes,omitempty" yaml:"volumes,omitempty"`

	// Environment variables
	Environment []EnvironmentVar `json:"environment,omitempty" yaml:"environment,omitempty"`

	// Special permissions
	HostNetworking     bool `json:"host_networking,omitempty" yaml:"host_networking,omitempty"`         // Use host network stack
	DockerSocketAccess bool `json:"docker_socket_access,omitempty" yaml:"docker_socket_access,omitempty"` // Mount Docker socket into container

	// Startup behavior
	RestartOnServerStart bool `json:"restart_on_server_start,omitempty" yaml:"restart_on_server_start,omitempty"` // Restart container if already running when server starts

	// Runtime state (not persisted)
	ContainerID string `json:"-" yaml:"-"` // Set when container is running
}

// HealthStatus represents health check state
type HealthStatus struct {
	EndpointID   string `json:"endpoint_id"`
	Healthy      bool   `json:"healthy"`
	LastCheck    string `json:"last_check"` // ISO8601/RFC3339 formatted timestamp
	ErrorMessage string `json:"error_message,omitempty"`
}

// ContainerStatus represents the runtime state of a container (separate from health checks)
type ContainerStatus struct {
	EndpointID  string `json:"endpoint_id"`
	ContainerID string `json:"container_id"` // Docker/Podman container ID
	Running     bool   `json:"running"`
	Status      string `json:"status"` // "running", "exited", "dead", "not started", "gone"
	Gone        bool   `json:"gone"`   // true if container doesn't exist (not found)
	LastCheck   string `json:"last_check"` // ISO8601/RFC3339 formatted timestamp
}

// ContainerStartProgress represents a startup progress event
type ContainerStartProgress struct {
	EndpointID string `json:"endpoint_id"`
	Stage      string `json:"stage"`               // "pulling", "creating", "starting", "ready", "error"
	Message    string `json:"message"`
	Progress   int    `json:"progress"`             // 0-100 percentage
	ErrorType  string `json:"error_type,omitempty"` // "runtime_unavailable", "startup_crash"
	LogOutput  string `json:"log_output,omitempty"` // container stdout/stderr for startup_crash
	Platform   string `json:"platform,omitempty"`   // "linux", "windows", "darwin"
}

// DevServerConfig contains configuration for a local dev server endpoint.
// The dev server manages a child process (npm/yarn/pnpm/custom command) and
// proxies HTTP requests to it on a dynamically assigned port.
type DevServerConfig struct {
	// Persisted configuration
	ProjectDir   string           `json:"project_dir" yaml:"project_dir"`             // Directory containing package.json
	Command      string           `json:"command" yaml:"command"`                     // e.g. "npm run dev" — may contain $PORT
	AutoInstall  bool             `json:"auto_install" yaml:"auto_install"`           // Run npm/yarn/pnpm install if node_modules missing
	StartOnBoot  bool             `json:"start_on_boot" yaml:"start_on_boot"`         // Auto-start when Mockelot server starts
	EnvVars      []EnvironmentVar `json:"env_vars,omitempty" yaml:"env_vars,omitempty"`
	ProxyConfig  *ProxyConfig     `json:"proxy_config,omitempty" yaml:"proxy_config,omitempty"` // Header/status manipulation on responses

	// Node version management
	// NodeVersionManager: "" = system default, "nvm" = use nvm, "fnm" = use fnm
	NodeVersionManager string `json:"node_version_manager,omitempty" yaml:"node_version_manager,omitempty"`
	// NodeVersion: specific version e.g. "18", "20.11.1", "lts/hydrogen". Empty = use .nvmrc/.node-version
	NodeVersion string `json:"node_version,omitempty" yaml:"node_version,omitempty"`

	// Shell scripts (run via the user's $SHELL)
	PreRunScript  string `json:"pre_run_script,omitempty" yaml:"pre_run_script,omitempty"`  // Runs before the command in the same shell session
	CleanupScript string `json:"cleanup_script,omitempty" yaml:"cleanup_script,omitempty"`  // Runs after the process stops as a separate invocation

	// Runtime state (not persisted)
	Port      int `json:"-" yaml:"-"` // Dynamically assigned port
	ProcessID int `json:"-" yaml:"-"` // OS PID of child process
}

// DevServerStatus represents the runtime state of a dev server process
type DevServerStatus struct {
	EndpointID string `json:"endpoint_id"`
	Running    bool   `json:"running"`
	Ready      bool   `json:"ready"`   // Server is accepting connections
	Port       int    `json:"port"`
	ProcessID  int    `json:"process_id"`
	StartedAt  string `json:"started_at,omitempty"` // ISO8601
	UptimeMs   int64  `json:"uptime_ms,omitempty"`
}

// DevServerStartProgress represents a dev server startup progress event
type DevServerStartProgress struct {
	EndpointID string `json:"endpoint_id"`
	Stage      string `json:"stage"`               // "installing", "starting", "ready", "error", "stopped"
	Message    string `json:"message"`
	Progress   int    `json:"progress"`             // 0-100
	ErrorType  string `json:"error_type,omitempty"` // "process_failed", "timeout", "port_error"
}

// DevServerOutputLine represents a single line of dev server stdout/stderr output
type DevServerOutputLine struct {
	EndpointID string `json:"endpoint_id"`
	Line       string `json:"line"`
	IsError    bool   `json:"is_error"` // true if from stderr
}

// ContainerStats represents real-time container resource usage metrics
type ContainerStats struct {
	EndpointID      string  `json:"endpoint_id"`
	CPUPercent      float64 `json:"cpu_percent"`       // CPU usage percentage (0-100+)
	MemoryUsageMB   float64 `json:"memory_usage_mb"`   // Memory usage in MB
	MemoryLimitMB   float64 `json:"memory_limit_mb"`   // Memory limit in MB (0 if unlimited)
	MemoryPercent   float64 `json:"memory_percent"`    // Memory usage percentage
	NetworkRxBytes  uint64  `json:"network_rx_bytes"`  // Network bytes received
	NetworkTxBytes  uint64  `json:"network_tx_bytes"`  // Network bytes transmitted
	BlockReadBytes  uint64  `json:"block_read_bytes"`  // Block I/O bytes read
	BlockWriteBytes uint64  `json:"block_write_bytes"` // Block I/O bytes written
	PIDs            uint64  `json:"pids"`              // Number of processes
	LastCheck       string  `json:"last_check"`        // ISO8601/RFC3339 formatted timestamp
}

// Endpoint represents a top-level container for response rules with path prefix and translation
type Endpoint struct {
	ID               string         `json:"id" yaml:"id"`                                                   // Unique identifier
	Name             string         `json:"name" yaml:"name"`                                               // Display name
	PathPrefix       string         `json:"path_prefix" yaml:"path_prefix"`                                 // Path prefix to match (e.g., "/api/v1")
	TranslationMode  string            `json:"translation_mode" yaml:"translation_mode"`                             // Translation mode: "none", "strip", "translate"
	TranslatePattern string            `json:"translate_pattern,omitempty" yaml:"translate_pattern,omitempty"`       // Legacy single regex pattern (translate mode)
	TranslateReplace string            `json:"translate_replace,omitempty" yaml:"translate_replace,omitempty"`       // Legacy single replacement (translate mode)
	TranslationRules []TranslationRule `json:"translation_rules,omitempty" yaml:"translation_rules,omitempty"`       // Ordered list of regex rules (translate mode); overrides single pattern/replace when non-empty
	Enabled          *bool          `json:"enabled,omitempty" yaml:"enabled,omitempty"`                     // Whether endpoint is enabled (default: true)
	IsSystem         bool           `json:"is_system,omitempty" yaml:"is_system,omitempty"`                 // System endpoint (cannot be deleted)
	DisplayOrder     int            `json:"display_order,omitempty" yaml:"display_order,omitempty"`         // Order for request matching (lower = higher priority)

	// Domain filtering (for SOCKS5 proxy)
	DomainFilter *DomainFilter `json:"domain_filter,omitempty" yaml:"domain_filter,omitempty"` // Domain filter for SOCKS5 intercepted domains

	// Endpoint type and type-specific configurations
	Type             string            `json:"type" yaml:"type"`                                                   // "mock", "proxy", "container", "file_server"
	Items            []ResponseItem    `json:"items,omitempty" yaml:"items,omitempty"`                             // For mock type only
	ProxyConfig      *ProxyConfig      `json:"proxy_config,omitempty" yaml:"proxy_config,omitempty"`               // For proxy type
	ContainerConfig  *ContainerConfig  `json:"container_config,omitempty" yaml:"container_config,omitempty"`       // For container type
	FileServerConfig *FileServerConfig `json:"file_server_config,omitempty" yaml:"file_server_config,omitempty"`   // For file_server type
	DevServerConfig  *DevServerConfig  `json:"dev_server_config,omitempty" yaml:"dev_server_config,omitempty"`     // For dev_server type
}

// IsEnabled returns whether this endpoint is enabled (defaults to true if not set)
func (e *Endpoint) IsEnabled() bool {
	return e.Enabled == nil || *e.Enabled
}

// CORSHeader represents a single CORS header with JavaScript expression
type CORSHeader struct {
	Name       string `json:"name" yaml:"name"`               // Header name (e.g., "Access-Control-Allow-Origin")
	Expression string `json:"expression" yaml:"expression"`   // JavaScript expression to evaluate
}

// CORSConfig stores global CORS configuration
type CORSConfig struct {
	Enabled              bool         `json:"enabled" yaml:"enabled"`                                             // Whether global CORS is enabled
	Mode                 string       `json:"mode,omitempty" yaml:"mode,omitempty"`                               // "headers" or "script"
	HeaderExpressions    []CORSHeader `json:"header_expressions,omitempty" yaml:"header_expressions,omitempty"`   // Header list mode: headers with JS expressions
	Script               string       `json:"script,omitempty" yaml:"script,omitempty"`                           // Script mode: custom JavaScript
	OptionsDefaultStatus int          `json:"options_default_status,omitempty" yaml:"options_default_status,omitempty"` // Default status for OPTIONS (200 or 204)
}

// CACertInfo contains information about the CA certificate
type CACertInfo struct {
	Exists    bool   `json:"exists"`              // Whether CA cert exists
	Generated string `json:"generated,omitempty"` // When CA was generated (ISO8601/RFC3339 format)
}

// CertPaths contains file paths for user-provided certificates
type CertPaths struct {
	CACertPath       string `json:"ca_cert_path,omitempty"`
	CAKeyPath        string `json:"ca_key_path,omitempty"`
	ServerCertPath   string `json:"server_cert_path,omitempty"`
	ServerKeyPath    string `json:"server_key_path,omitempty"`
	ServerBundlePath string `json:"server_bundle_path,omitempty"`
}

// DomainConfig represents a single domain in the takeover list
type DomainConfig struct {
	ID          string `json:"id" yaml:"id"`                                     // Unique identifier
	Pattern     string `json:"pattern" yaml:"pattern"`                           // Regex pattern (e.g., "api\\.example\\.com")
	OverlayMode bool   `json:"overlay_mode" yaml:"overlay_mode"`                 // Pass through to real server if no endpoint matches
	Enabled     bool   `json:"enabled" yaml:"enabled"`                           // Whether this domain is enabled
	// Per-overlay timeouts (0 = use default)
	ConnectTimeoutSecs int `json:"connect_timeout_secs,omitempty" yaml:"connect_timeout_secs,omitempty"` // TCP connection timeout (default 30s)
	TotalTimeoutSecs   int `json:"total_timeout_secs,omitempty" yaml:"total_timeout_secs,omitempty"`   // Full request timeout (default 0 = unlimited)
}

// DomainTakeoverConfig contains the list of domains to intercept via SOCKS5
type DomainTakeoverConfig struct {
	Domains []DomainConfig `json:"domains" yaml:"domains"` // List of intercepted domains
}

// SOCKS5Config contains SOCKS5 proxy server configuration
type SOCKS5Config struct {
	Enabled        bool   `json:"enabled" yaml:"enabled"`                           // Whether SOCKS5 proxy is enabled
	Port           int    `json:"port" yaml:"port"`                                 // SOCKS5 server port (default: 1080)
	Authentication bool   `json:"authentication" yaml:"authentication"`             // Whether authentication is required
	Username       string `json:"username,omitempty" yaml:"username,omitempty"`     // Username for authentication
	Password       string `json:"password,omitempty" yaml:"password,omitempty"`     // Password for authentication
	TrackRequests  bool   `json:"track_requests" yaml:"track_requests"`             // Whether to log SOCKS5 requests to a dedicated endpoint
}

// SOCKS5RequestInfo contains SOCKS5-specific request information for logging
type SOCKS5RequestInfo struct {
	TargetHost    string `json:"target_host"`              // Target host (domain or IP)
	TargetPort    int    `json:"target_port"`              // Target port
	Protocol      string `json:"protocol"`                 // "HTTP", "HTTPS", or "PASS-THROUGH"
	IsIntercepted bool   `json:"is_intercepted"`           // true if domain was in takeover list and intercepted
}

// SOCKS5DomainInfo contains aggregated information about a domain accessed via SOCKS5
type SOCKS5DomainInfo struct {
	Domain        string `json:"domain"`         // Domain name
	RequestCount  int    `json:"request_count"`  // Number of requests to this domain
	FirstSeen     string `json:"first_seen"`     // ISO8601/RFC3339 timestamp of first request
	LastSeen      string `json:"last_seen"`      // ISO8601/RFC3339 timestamp of most recent request
	IsConfigured  bool   `json:"is_configured"`  // Whether domain is already in takeover list
	IsIntercepted bool   `json:"is_intercepted"` // Whether any request was intercepted by an endpoint
}

// UserConfig stores all configuration (server settings + user content) in a single file
type UserConfig struct {
	// User Content
	Responses      []MethodResponse        `json:"responses,omitempty" yaml:"responses,omitempty"` // Legacy: flat response list (for backward compatibility)
	Items          []ResponseItem          `json:"items,omitempty" yaml:"items,omitempty"`         // New: mixed list of responses and groups (legacy app-level)
	Endpoints      []Endpoint              `json:"endpoints,omitempty" yaml:"endpoints,omitempty"` // Current: all endpoints (mock, proxy, container)

	// Server Settings (moved from ServerConfig)
	ServerMode             string    `json:"server_mode,omitempty" yaml:"server_mode,omitempty"`                           // Server mode: "http" or "socks5"
	Port                   int       `json:"port,omitempty" yaml:"port,omitempty"`                                         // HTTP server port
	HTTP2Enabled           bool      `json:"http2_enabled,omitempty" yaml:"http2_enabled,omitempty"`                       // HTTP/2 support
	HTTPSEnabled           bool      `json:"https_enabled,omitempty" yaml:"https_enabled,omitempty"`                       // HTTPS enabled
	HTTPSPort              int       `json:"https_port,omitempty" yaml:"https_port,omitempty"`                             // HTTPS server port
	HTTPToHTTPSRedirect    bool      `json:"http_to_https_redirect,omitempty" yaml:"http_to_https_redirect,omitempty"`     // HTTP to HTTPS redirect
	CertMode               string    `json:"cert_mode,omitempty" yaml:"cert_mode,omitempty"`                               // Certificate mode
	CertPaths              CertPaths `json:"cert_paths,omitempty" yaml:"cert_paths,omitempty"`                             // Certificate paths
	CertNames              []string  `json:"cert_names,omitempty" yaml:"cert_names,omitempty"`                             // Certificate names

	// Shared Settings
	CORS           CORSConfig              `json:"cors,omitempty" yaml:"cors,omitempty"`           // Global CORS configuration
	SOCKS5Config   *SOCKS5Config           `json:"socks5_config,omitempty" yaml:"socks5_config,omitempty"` // SOCKS5 proxy configuration
	DomainTakeover *DomainTakeoverConfig   `json:"domain_takeover,omitempty" yaml:"domain_takeover,omitempty"` // Domain takeover configuration

	// Container Configuration
	ContainerLogLineLimit int `json:"container_log_line_limit,omitempty" yaml:"container_log_line_limit,omitempty"` // Max log lines to retrieve

	// WebSocket Configuration
	WSCaptureBytes int `json:"ws_capture_bytes,omitempty" yaml:"ws_capture_bytes,omitempty"` // Max bytes captured per WS message (default 1024)

	// Metadata
	LastModified   time.Time               `json:"last_modified,omitempty" yaml:"last_modified,omitempty"` // Last time configuration was modified
}

// GetAllResponses returns all enabled responses in priority order (flattened from items and legacy responses)
func (c *UserConfig) GetAllResponses() []MethodResponse {
	var result []MethodResponse

	// First, process items (new format)
	for _, item := range c.Items {
		switch item.Type {
		case "response":
			if item.Response != nil {
				result = append(result, *item.Response)
			}
		case "group":
			if item.Group != nil && item.Group.IsEnabled() {
				result = append(result, item.Group.Responses...)
			}
		}
	}

	// Then, process legacy responses (if no items exist)
	if len(c.Items) == 0 {
		result = append(result, c.Responses...)
	}

	return result
}

// AppConfig stores the application's configuration (DEPRECATED - split into ServerConfig and UserConfig)
// Kept for backward compatibility with existing code
type AppConfig struct {
	// Server mode
	ServerMode   string           `json:"server_mode,omitempty" yaml:"server_mode,omitempty"`     // Server mode: "http" or "socks5"

	// HTTP Server
	Port         int              `json:"port" yaml:"port"`                                       // HTTP server port
	Responses    []MethodResponse `json:"responses,omitempty" yaml:"responses,omitempty"`         // Legacy: flat response list (for backward compatibility)
	Items        []ResponseItem   `json:"items,omitempty" yaml:"items,omitempty"`                 // Legacy: mixed list of responses and groups (pre-endpoint)
	Endpoints    []Endpoint       `json:"endpoints,omitempty" yaml:"endpoints,omitempty"`         // New: endpoint-based organization
	LastModified time.Time        `json:"last_modified,omitempty" yaml:"last_modified,omitempty"` // Last time configuration was modified

	// HTTP/2 Support
	HTTP2Enabled bool `json:"http2_enabled,omitempty" yaml:"http2_enabled,omitempty"` // Whether HTTP/2 is enabled for both HTTP and HTTPS servers

	// HTTPS Configuration
	HTTPSEnabled        bool      `json:"https_enabled,omitempty" yaml:"https_enabled,omitempty"`                       // Whether HTTPS is enabled
	HTTPSPort           int       `json:"https_port,omitempty" yaml:"https_port,omitempty"`                             // HTTPS server port
	HTTPToHTTPSRedirect bool      `json:"http_to_https_redirect,omitempty" yaml:"http_to_https_redirect,omitempty"`     // Whether to redirect HTTP to HTTPS
	CertMode            string    `json:"cert_mode,omitempty" yaml:"cert_mode,omitempty"`                               // Certificate mode: "auto", "ca-provided", "cert-provided"
	CertPaths           CertPaths `json:"cert_paths,omitempty" yaml:"cert_paths,omitempty"`                             // Paths to user-provided certificates
	CertNames           []string  `json:"cert_names,omitempty" yaml:"cert_names,omitempty"`                             // Custom DNS names and IP addresses for certificate (CN/SAN)

	// CORS Configuration
	CORS CORSConfig `json:"cors,omitempty" yaml:"cors,omitempty"` // Global CORS configuration

	// SOCKS5 Proxy Configuration
	SOCKS5Config     *SOCKS5Config           `json:"socks5_config,omitempty" yaml:"socks5_config,omitempty"`           // SOCKS5 proxy server settings
	DomainTakeover   *DomainTakeoverConfig   `json:"domain_takeover,omitempty" yaml:"domain_takeover,omitempty"`       // Domain interception configuration
	DNSOverrides     *DNSOverrideConfig      `json:"dns_overrides,omitempty" yaml:"dns_overrides,omitempty"`           // DNS override configuration

	// Container Configuration
	ContainerLogLineLimit int `json:"container_log_line_limit,omitempty" yaml:"container_log_line_limit,omitempty"` // Max number of log lines to retrieve (default 5000)

	// WebSocket Configuration
	WSCaptureBytes int `json:"ws_capture_bytes,omitempty" yaml:"ws_capture_bytes,omitempty"` // Max bytes captured per WS message (default 1024)

	// Selected Endpoint
	SelectedEndpointId string `json:"selected_endpoint_id,omitempty" yaml:"selected_endpoint_id,omitempty"` // Currently selected endpoint ID
}

// ServerSettings contains optional server configuration updates
// All fields are pointers to distinguish between "not provided" (nil) and "set to zero/false" (non-nil)
// Exception: slices and structs that are naturally optional (CertPaths, CertNames, CORS)
type ServerSettings struct {
	ServerMode             *string                `json:"server_mode,omitempty"`
	Port                   *int                   `json:"port,omitempty"`
	HTTP2Enabled           *bool                  `json:"http2_enabled,omitempty"`
	HTTPSEnabled           *bool                  `json:"https_enabled,omitempty"`
	HTTPSPort              *int                   `json:"https_port,omitempty"`
	HTTPToHTTPSRedirect    *bool                  `json:"http_to_https_redirect,omitempty"`
	CertMode               *string                `json:"cert_mode,omitempty"`
	CertPaths              *CertPaths             `json:"cert_paths,omitempty"`       // Pointer to distinguish "not provided" from "empty struct"
	CertNames              []string               `json:"cert_names,omitempty"`       // Slice can be nil to mean "not provided"
	CORS                   *CORSConfig            `json:"cors,omitempty"`             // Pointer to distinguish "not provided" from "empty struct"
	SOCKS5Config           *SOCKS5Config          `json:"socks5_config,omitempty"`
	DomainTakeover         *DomainTakeoverConfig  `json:"domain_takeover,omitempty"`
	WSCaptureBytes         *int                   `json:"ws_capture_bytes,omitempty"` // Max bytes captured per WS message (nil = use default)
}

// GetAllResponses returns all enabled responses in priority order (flattened from items and legacy responses)
func (c *AppConfig) GetAllResponses() []MethodResponse {
	var result []MethodResponse

	// First, process items (new format)
	for _, item := range c.Items {
		switch item.Type {
		case "response":
			if item.Response != nil {
				result = append(result, *item.Response)
			}
		case "group":
			if item.Group != nil && item.Group.IsEnabled() {
				result = append(result, item.Group.Responses...)
			}
		}
	}

	// Then, process legacy responses (if no items exist)
	if len(c.Items) == 0 {
		result = append(result, c.Responses...)
	}

	return result
}

// RequestLogSummary represents a lightweight summary of a request for efficient UI display
// Full details can be fetched on-demand using GetRequestLogDetails(id)
type RequestLogSummary struct {
	ID               string `json:"id"`                              // Unique request identifier
	Timestamp        string `json:"timestamp"`                       // Time request was received (ISO8601/RFC3339 format)
	EndpointID       string `json:"endpoint_id,omitempty"`           // ID of endpoint that handled this request
	ResponseID       string `json:"response_id,omitempty"`           // ID of the response that handled this request (mock endpoints only)
	Method           string `json:"method"`                          // HTTP method
	Path             string `json:"path"`                            // Request path
	SourceIP         string `json:"source_ip"`                       // Client IP address
	ClientStatus     *int   `json:"client_status,omitempty"`         // Client response status code (nil if no response sent)
	BackendStatus    *int   `json:"backend_status,omitempty"`        // Backend response status code (nil if no backend)
	ClientRTT        *int64 `json:"client_rtt,omitempty"`            // Client round-trip time (ms), nil if not measured
	BackendRTT       *int64 `json:"backend_rtt,omitempty"`           // Backend round-trip time (ms), nil if no backend
	HasBackend       bool   `json:"has_backend"`                     // Whether this request involved a backend call
	ClientBodySize   int    `json:"client_body_size"`                // Size of client request body in bytes
	Pending          bool   `json:"pending"`                         // Whether this request is still in progress (no response yet)
	ValidationFailed bool   `json:"validation_failed,omitempty"`     // (V) badge - request matched path but failed validation
	ResponseFailed   bool   `json:"response_failed,omitempty"`       // (R) badge - response generation failed (script error, etc.)
	TargetHost       string `json:"target_host,omitempty"`           // For SOCKS5 logs: target host (domain or IP)
	TargetPort       int    `json:"target_port,omitempty"`           // For SOCKS5 logs: target port
	IsWebSocket      bool   `json:"is_websocket,omitempty"`          // true when this entry is a WebSocket upgrade (101)
	// WebSocket live-tap fields — updated continuously while the connection is open
	WSIsOpen      bool   `json:"ws_is_open"`                      // true while the WebSocket connection is active (no omitempty — false must serialize)
	WSFramesSent  int    `json:"ws_frames_sent,omitempty"`         // Running count of client→backend frames
	WSFramesRecv  int    `json:"ws_frames_recv,omitempty"`         // Running count of backend→client frames
	WSBytesTotal  int64  `json:"ws_bytes_total,omitempty"`         // Total bytes across all frames
	WSCloseCode   int    `json:"ws_close_code,omitempty"`          // WebSocket close code (0 if not a clean close)
	WSOpenedAt    string `json:"ws_opened_at,omitempty"`           // ISO8601 timestamp when upgrade completed
	WSClosedAt    string `json:"ws_closed_at,omitempty"`           // ISO8601 timestamp when connection closed

	// SSE stream live-tap fields — updated continuously while the stream is open
	IsSSE         bool   `json:"is_sse,omitempty"`                // true when this entry is an SSE stream
	SSEIsOpen     bool   `json:"sse_is_open"`                     // true while the SSE stream is active (no omitempty — false must serialize)
	SSEEventCount int    `json:"sse_event_count"`                 // Running count of SSE events received
	SSEBytesTotal int64  `json:"sse_bytes_total,omitempty"`       // Total bytes across all SSE events
	SSEOpenedAt   string `json:"sse_opened_at,omitempty"`         // ISO8601 timestamp when SSE stream opened
	SSEClosedAt   string `json:"sse_closed_at,omitempty"`         // ISO8601 timestamp when SSE stream closed
}

// RequestLog represents a detailed log of an incoming HTTP request and response
// with dual-sided tracking for proxy/container endpoints (client↔server and server↔backend)
type RequestLog struct {
	ID         string `json:"id"`                    // Unique request identifier
	Timestamp  string `json:"timestamp"`             // Time request was received (ISO8601/RFC3339 format)
	EndpointID string `json:"endpoint_id,omitempty"` // ID of endpoint that handled this request
	ResponseID string `json:"response_id,omitempty"` // ID of the response that handled this request (mock endpoints only)

	// Failure indicators
	ValidationFailed bool `json:"validation_failed,omitempty"` // (V) badge - request matched path but failed validation
	ResponseFailed   bool `json:"response_failed,omitempty"`   // (R) badge - response generation failed (script error, etc.)

	// SOCKS5 proxy information (only set for SOCKS5 proxy endpoint logs)
	SOCKS5Info *SOCKS5RequestInfo `json:"socks5_info,omitempty"`

	// WebSocket connection data (only set when IsWebSocket == true)
	IsWebSocket     bool             `json:"is_websocket,omitempty"`
	WebSocketEvents []WebSocketEvent `json:"websocket_events,omitempty"`
	// WebSocket running state — updated by AppendWebSocketEvent and CloseWebSocketConnection
	WSOpenedAt    string `json:"ws_opened_at,omitempty"`
	WSClosedAt    string `json:"ws_closed_at,omitempty"`
	WSCloseCode   int    `json:"ws_close_code,omitempty"`
	WSCloseReason string `json:"ws_close_reason,omitempty"`
	WSFramesSent  int    `json:"ws_frames_sent,omitempty"`
	WSFramesRecv  int    `json:"ws_frames_recv,omitempty"`
	WSBytesTotal  int64  `json:"ws_bytes_total,omitempty"`

	// SSE stream data (only set when IsSSE == true)
	IsSSE         bool       `json:"is_sse,omitempty"`
	SSEEvents     []SSEEvent `json:"sse_events,omitempty"`
	// SSE running state — updated by AppendSSEEvent and CloseSSEStream
	SSEOpenedAt   string `json:"sse_opened_at,omitempty"`
	SSEClosedAt   string `json:"sse_closed_at,omitempty"`
	SSECloseError string `json:"sse_close_error,omitempty"`
	SSEEventCount int    `json:"sse_event_count"`
	SSEBytesTotal int64  `json:"sse_bytes_total"`

	// Client side: Client → Server
	ClientRequest struct {
		Method      string              `json:"method"`                 // HTTP method (GET, POST, etc.)
		FullURL     string              `json:"full_url"`               // Full URL as seen by client (e.g., http://localhost:8080/api/users?page=1)
		Path        string              `json:"path"`                   // Request path
		QueryParams map[string][]string `json:"query_params,omitempty"` // Query parameters
		Headers     map[string][]string `json:"headers,omitempty"`      // Request headers
		Body        string              `json:"body,omitempty"`         // Request body
		Protocol    string              `json:"protocol,omitempty"`     // HTTP protocol version (HTTP/1.1, HTTP/2)
		SourceIP    string              `json:"source_ip"`              // Client IP address
		UserAgent   string              `json:"user_agent,omitempty"`   // Client user agent
	} `json:"client_request"`

	// Client side: Server → Client
	ClientResponse struct {
		StatusCode *int                `json:"status_code,omitempty"`    // Response status code sent to client (nil if no response sent)
		StatusText string              `json:"status_text,omitempty"`    // Status text (e.g., "OK", "Not Found")
		Headers    map[string][]string `json:"headers,omitempty"`        // Response headers sent to client
		Body       string              `json:"body,omitempty"`           // Response body sent to client
		DelayMs    *int64              `json:"delay_ms,omitempty"`       // Time from request to first byte of response (ms), nil if not measured
		RTTMs      *int64              `json:"rtt_ms,omitempty"`         // Total round-trip time including body streaming (ms), nil if not measured
	} `json:"client_response"`

	// Backend side: Server → Backend (only for proxy/container endpoints)
	BackendRequest *struct {
		Method      string              `json:"method"`                 // HTTP method sent to backend
		FullURL     string              `json:"full_url"`               // Full backend URL (e.g., https://api.example.com/v1/users?page=1)
		Path        string              `json:"path"`                   // Backend request path
		QueryParams map[string][]string `json:"query_params,omitempty"` // Backend query parameters
		Headers     map[string][]string `json:"headers,omitempty"`      // Headers sent to backend
		Body        string              `json:"body,omitempty"`         // Body sent to backend
	} `json:"backend_request,omitempty"`

	// Backend side: Backend → Server (only for proxy/container endpoints)
	BackendResponse *struct {
		StatusCode *int                `json:"status_code,omitempty"` // Backend response status code (nil if not measured)
		StatusText string              `json:"status_text,omitempty"` // Backend status text
		Headers    map[string][]string `json:"headers,omitempty"`     // Headers received from backend
		Body       string              `json:"body,omitempty"`        // Body received from backend
		DelayMs    *int64              `json:"delay_ms,omitempty"`    // Time from backend request to first byte (ms), nil if not measured
		RTTMs      *int64              `json:"rtt_ms,omitempty"`      // Backend round-trip time (ms), nil if not measured
	} `json:"backend_response,omitempty"`
}

// DockerImageInfo contains metadata extracted from Docker image inspection
type DockerImageInfo struct {
	ImageName    string            `json:"image_name"`              // Full image name with tag
	ExposedPorts []string          `json:"exposed_ports"`           // Exposed ports from image (e.g., ["80/tcp", "443/tcp"])
	Volumes      []string          `json:"volumes"`                 // Volume mount points defined in image (e.g., ["/data", "/config"])
	Environment  map[string]string `json:"environment"`             // Environment variables from image (ENV directives)
	WorkingDir   string            `json:"working_dir,omitempty"`   // Working directory (WORKDIR)
	Entrypoint   []string          `json:"entrypoint,omitempty"`    // Entrypoint command
	Cmd          []string          `json:"cmd,omitempty"`           // Default command
	Labels       map[string]string `json:"labels,omitempty"`        // Image labels
	SuggestedHealthCheckPath string `json:"suggested_health_check_path,omitempty"` // Auto-detected health check path
	IsHTTPService bool             `json:"is_http_service"`         // Whether this appears to be an HTTP service
}

// RecentFile represents a recently opened/saved configuration file
// DNS override configuration
type DNSOverrideConfig struct {
	Enabled         bool            `json:"enabled" yaml:"enabled"`
	Overrides       []DNSOverride   `json:"overrides" yaml:"overrides"`
	UpstreamServers []string        `json:"upstream_servers,omitempty" yaml:"upstream_servers,omitempty"` // List of upstream DNS servers (IP addresses)
	UseSystemDNS    bool            `json:"use_system_dns" yaml:"use_system_dns"`                         // Use system's DNS servers if no upstream specified
}

// Individual DNS override rule
type DNSOverride struct {
	ID       string `json:"id" yaml:"id"`
	Pattern  string `json:"pattern" yaml:"pattern"`   // Regex pattern for domain matching
	Type     string `json:"type" yaml:"type"`         // "static" or "cname"
	Target   string `json:"target" yaml:"target"`     // IP address or domain
	Enabled  bool   `json:"enabled" yaml:"enabled"`
	Priority int    `json:"priority" yaml:"priority"` // Lower number = higher priority
}

// DNSProvider represents a DNS provider preset
type DNSProvider struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Servers     []string `json:"servers"`
	IsSystem    bool     `json:"is_system"`
}

type RecentFile struct {
	Path         string    `json:"path"`           // Absolute path to the file
	LastAccessed time.Time `json:"last_accessed"`  // Last time file was opened or saved
	Exists       bool      `json:"exists"`         // Whether file currently exists on disk
}

// RecentFiles contains the list of recent configuration files
type RecentFiles struct {
	Files []RecentFile `json:"files"`
}