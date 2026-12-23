package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"runtime"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"mockelot/config"
	"mockelot/server"
)

func init() {
	// On Linux with NVIDIA (and some other GPU drivers), WebKit2GTK 2.44+
	// enables the DMABuf renderer and GPU compositing by default, which
	// causes the WebView to render as a blank/black window. Force software
	// rendering unless the caller has already set these vars explicitly.
	if runtime.GOOS == "linux" {
		if _, ok := os.LookupEnv("WEBKIT_DISABLE_DMABUF_RENDERER"); !ok {
			os.Setenv("WEBKIT_DISABLE_DMABUF_RENDERER", "1")
		}
		if _, ok := os.LookupEnv("WEBKIT_DISABLE_COMPOSITING_MODE"); !ok {
			os.Setenv("WEBKIT_DISABLE_COMPOSITING_MODE", "1")
		}
		// Disable GTK overlay scrollbars — they appear on top of WebKit-rendered
		// content and cannot be suppressed with CSS alone (the OS draws them as a
		// native layer over the WebView). Must be set before GTK initialises.
		if _, ok := os.LookupEnv("GTK_OVERLAY_SCROLLING"); !ok {
			os.Setenv("GTK_OVERLAY_SCROLLING", "0")
		}
	}
}

// version is set at build time via -ldflags "-X main.version=x.y.z"
var version = "dev"

// Command-line flags
var logRequestMatching = flag.Bool("log-request-matching", false, "Enable verbose logging for request matching (logs to mockelot-matching.log)")
var headlessConfig = flag.String("headless", "", "Run in headless mode with the specified config file (no GUI)")

//go:embed all:frontend/dist
var assets embed.FS

var logFile *os.File

func initLogging() error {
	// Get platform-specific log file path
	logPath, err := config.GetLogFilePath()
	if err != nil {
		return fmt.Errorf("failed to get log file path: %w", err)
	}

	// Open log file (append mode)
	logFile, err = os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open log file %s: %w", logPath, err)
	}

	// Set log output to file
	log.SetOutput(logFile)
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	// Log startup with diagnostic info
	log.Printf("=== Mockelot starting at %s ===", time.Now().Format(time.RFC3339))
	log.Printf("Platform: GOOS=%s, GOARCH=%s", runtime.GOOS, runtime.GOARCH)
	log.Printf("Log file: %s", logPath)

	// Log app data directory for debugging
	appDir, err := config.GetAppDataDir()
	if err != nil {
		log.Printf("WARNING: Could not get app data directory: %v", err)
	} else {
		log.Printf("App data directory: %s", appDir)
	}

	// Log relevant environment variables for debugging (Windows-specific)
	if runtime.GOOS == "windows" {
		log.Printf("Environment: APPDATA=%s", os.Getenv("APPDATA"))
		log.Printf("Environment: USERPROFILE=%s", os.Getenv("USERPROFILE"))
	}

	return nil
}

func main() {
	// Parse command-line flags
	flag.Parse()

	// Publish version to server package for error responses
	server.SetAppVersion(version)

	// Initialize logging first
	if err := initLogging(); err != nil {
		// If logging fails, write error to known location and stderr
		config.WriteStartupError(fmt.Errorf("logging initialization failed: %w", err))
		os.Exit(1)
	}

	// Log if request matching debug is enabled
	if *logRequestMatching {
		log.Println("Request matching debug logging enabled (logs to mockelot-matching.log)")
	}
	defer func() {
		if logFile != nil {
			logFile.Close()
		}
	}()

	// Headless mode: start the mock server without a GUI and block until signal.
	if *headlessConfig != "" {
		runHeadless(*headlessConfig)
		return
	}

	// Recover from panics
	defer func() {
		if r := recover(); r != nil {
			log.Printf("PANIC RECOVERED: %v\nStack trace:\n%s", r, debug.Stack())
			config.WriteStartupError(fmt.Errorf("panic: %v", r))
			if logFile != nil {
				logFile.Sync()
			}
			os.Exit(1)
		}
	}()

	// Create an instance of the app structure
	app := NewApp(*logRequestMatching)
	log.Println("App instance created")

	// Create application with options
	log.Println("Starting Wails application...")
	err := wails.Run(&options.App{
		Title:  "Mockelot",
		Width:  1400,
		Height: 900,
		MinWidth: 1200,
		MinHeight: 700,
		Menu:   menu.NewMenuFromItems(menu.EditMenu()),
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 17, G: 24, B: 39, A: 1}, // Tailwind gray-900
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		log.Printf("ERROR: Wails application failed: %v", err)
		config.WriteStartupError(fmt.Errorf("Wails application failed: %w", err))
		if logFile != nil {
			logFile.Sync()
		}
		os.Exit(1)
	}

	log.Println("=== Mockelot shutdown complete ===")
}

// runHeadless starts the mock server (HTTP, HTTPS, SOCKS5) in headless mode using
// the specified config file.  No Wails GUI is started.  Blocks until SIGINT or SIGTERM.
func runHeadless(configPath string) {
	// In headless mode, log to both the log file and stdout so the operator can
	// see activity in their terminal (journal, Docker logs, etc.).
	if logFile != nil {
		log.SetOutput(io.MultiWriter(logFile, os.Stdout))
	} else {
		log.SetOutput(os.Stdout)
	}

	log.Printf("=== Mockelot %s — headless mode ===", version)
	log.Printf("Config file: %s", configPath)

	app := NewApp(*logRequestMatching)
	app.headless = true

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// startup() initialises the log store, event polling infrastructure, etc.
	// In headless mode a.emit() is a no-op, so the EventsEmit calls inside
	// startup are harmless.
	app.startup(ctx)

	// Load the config file.  LoadConfigFromPath() handles YAML decoding, UUID
	// assignment, system-endpoint injection, etc. — identical to the GUI path.
	cfg, err := app.LoadConfigFromPath(configPath)
	if err != nil {
		log.Fatalf("[headless] Failed to load config %q: %v", configPath, err)
	}
	log.Printf("[headless] Config loaded: port=%d, endpoints=%d", cfg.Port, len(cfg.Endpoints))

	// Start the HTTP (and HTTPS) mock server on the configured port.
	if err := app.StartServer(cfg.Port); err != nil {
		log.Fatalf("[headless] Failed to start server: %v", err)
	}
	log.Printf("[headless] Mock server running on :%d", cfg.Port)

	// Start container endpoints with start_on_boot=true (best-effort; logged on error).
	if err := app.StartContainers(); err != nil {
		log.Printf("[headless] StartContainers: %v", err)
	}

	// Start dev-server endpoints with start_on_boot=true (best-effort).
	if err := app.StartDevServers(); err != nil {
		log.Printf("[headless] StartDevServers: %v", err)
	}

	// Block until SIGINT (Ctrl-C) or SIGTERM (systemd stop / kill).
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	received := <-sig
	log.Printf("[headless] Received signal %s — shutting down", received)

	if err := app.StopServer(); err != nil {
		log.Printf("[headless] StopServer: %v", err)
	}
	app.shutdown(ctx)
	log.Println("=== Mockelot headless shutdown complete ===")
}
