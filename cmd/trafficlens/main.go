package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/alexandrmotologa/trafficlens/internal/certs"
	"github.com/alexandrmotologa/trafficlens/internal/proxy"
	"github.com/alexandrmotologa/trafficlens/internal/rules"
	"github.com/alexandrmotologa/trafficlens/internal/server"
	"github.com/alexandrmotologa/trafficlens/internal/storage"
)

const version = "1.0.0"

func main() {
	if len(os.Args) < 2 {
		runStart(os.Args[1:])
		return
	}

	command := os.Args[1]

	switch command {
	case "start", "serve":
		runStart(os.Args[2:])
	case "ca":
		runCA(os.Args[2:])
	case "proxy":
		runProxy(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Printf("TrafficLens v%s\n", version)
	case "help", "-h", "--help":
		printUsage()
	default:
		// Default to start if arguments are flags (e.g. `trafficlens --port 9090`)
		if len(command) > 0 && command[0] == '-' {
			runStart(os.Args[1:])
		} else {
			fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", command)
			printUsage()
			os.Exit(1)
		}
	}
}

func printUsage() {
	fmt.Println("TrafficLens - High-performance debugging proxy and traffic inspection studio")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  trafficlens [command] [options]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  start                  Start MITM proxy and web studio (default)")
	fmt.Println("  proxy enable [--port]  Set TrafficLens as native operating system proxy")
	fmt.Println("  proxy disable          Disable native operating system proxy")
	fmt.Println("  proxy status           Check system proxy configuration")
	fmt.Println("  ca trust               Install Root CA into operating system trust store")
	fmt.Println("  ca status              Check if Root CA is trusted on this machine")
	fmt.Println("  ca export [--out file] Export Root CA certificate to file")
	fmt.Println("  version                Show version information")
	fmt.Println()
	fmt.Println("Options for 'start':")
	fmt.Println("  --port int             Proxy listening port (default: 9090)")
	fmt.Println("  --web-port int         Web studio and API port (default: 9091)")
	fmt.Println("  --upstream-proxy str   Chain through corporate/SOCKS5 proxy (e.g. socks5://127.0.0.1:9050)")
	fmt.Println("  --insecure-tls         Skip TLS verification for development upstreams")
	fmt.Println("  --ca-dir string        Custom directory for CA certificate and key")
}

func runStart(args []string) {
	fs := flag.NewFlagSet("start", flag.ExitOnError)
	port := fs.Int("port", 9090, "Proxy listening port")
	webPort := fs.Int("web-port", 9091, "Web studio port")
	upstreamProxy := fs.String("upstream-proxy", "", "Upstream proxy URL (http, https, or socks5)")
	insecureTLS := fs.Bool("insecure-tls", false, "Allow insecure upstream TLS certificates")
	caDir := fs.String("ca-dir", "", "Custom directory for CA storage")
	_ = fs.Parse(args)

	// Initialize Root CA
	ca, err := certs.LoadOrGenerateCA(*caDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing Root CA: %v\n", err)
		os.Exit(1)
	}

	cm, err := certs.NewCertificateManager(ca)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating Certificate Manager: %v\n", err)
		os.Exit(1)
	}

	// Shared storage and rules
	buf := storage.NewRingBuffer(storage.DefaultBufferCapacity)
	ruleMgr := rules.NewManager()
	hub := server.NewWSHub()

	proxyAddr := fmt.Sprintf(":%d", *port)
	webAddr := fmt.Sprintf(":%d", *webPort)

	// Proxy Server
	proxyServer, err := proxy.NewServer(proxy.ServerConfig{
		Addr:             proxyAddr,
		CA:               ca,
		CertManager:      cm,
		Storage:          buf,
		Rules:            ruleMgr,
		InsecureTLS:      *insecureTLS,
		UpstreamProxyURL: *upstreamProxy,
		OnSessionCreated: func(s *storage.Session) {
			hub.BroadcastSessionCreated(s)
		},
		OnSessionUpdated: func(s *storage.Session) {
			hub.BroadcastSessionUpdated(s)
		},
		OnWebSocketFrame: func(sessionID string, frame storage.WebSocketFrame) {
			hub.BroadcastWebSocketFrame(sessionID, frame)
		},
		OnBreakpointPaused: func(bp *rules.PendingBreakpoint) {
			hub.BroadcastBreakpointPaused(bp)
		},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing proxy server: %v\n", err)
		os.Exit(1)
	}

	// Web Studio & REST API Server
	apiServer := server.NewAPIServer(server.APIServerConfig{
		Storage:   buf,
		Rules:     ruleMgr,
		CA:        ca,
		Hub:       hub,
		ProxyAddr: fmt.Sprintf("127.0.0.1:%d", *port),
	})

	staticServer := server.NewStaticServer()

	// Combine API routes and static embedded React routes
	webMux := http.NewServeMux()
	webMux.Handle("/api/", apiServer.Handler())
	webMux.Handle("/", staticServer)

	webHTTPServer := &http.Server{
		Addr:    webAddr,
		Handler: webMux,
	}

	// Start servers
	go func() {
		if err := proxyServer.Start(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "Proxy server error: %v\n", err)
		}
	}()

	go func() {
		if err := webHTTPServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "Web server error: %v\n", err)
		}
	}()

	// Status banner
	isTrusted := certs.IsCATrusted()
	trustStatus := "[TRUSTED]"
	if !isTrusted {
		trustStatus = "[NOT TRUSTED - run 'trafficlens ca trust']"
	}

	fmt.Println("==================================================================")
	fmt.Printf(" TrafficLens v%s - Network Debugging Studio\n", version)
	fmt.Println("==================================================================")
	fmt.Printf(" -> Proxy Listener:    http://127.0.0.1:%d\n", *port)
	fmt.Printf(" -> Web Studio:        http://127.0.0.1:%d\n", *webPort)
	fmt.Printf(" -> Mobile CA Portal:  http://127.0.0.1:%d/ca.crt or http://traffic.lens\n", *port)
	fmt.Printf(" -> CA Trust Status:   %s\n", trustStatus)
	fmt.Printf(" -> Certificate Path:  %s\n", ca.CertPath)
	fmt.Println("==================================================================")
	fmt.Println(" Press Ctrl+C to terminate.")

	// Graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\nShutting down TrafficLens gracefully...")
	_ = proxyServer.Close()
	_ = webHTTPServer.Close()
	fmt.Println("TrafficLens stopped.")
}

func runCA(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: trafficlens ca [trust|status|export]")
		os.Exit(1)
	}

	sub := args[0]
	ca, err := certs.LoadOrGenerateCA("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error accessing CA: %v\n", err)
		os.Exit(1)
	}

	switch sub {
	case "trust":
		fmt.Printf("Installing Root CA into system store (%s)...\n", ca.CertPath)
		if err := certs.InstallCA(ca.CertPath); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to install CA into system store: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Successfully installed and trusted TrafficLens Root CA.")

	case "status":
		trusted := certs.IsCATrusted()
		if trusted {
			fmt.Printf("TrafficLens Root CA is TRUSTED on this machine.\nPath: %s\n", ca.CertPath)
		} else {
			fmt.Printf("TrafficLens Root CA is NOT TRUSTED on this machine.\nPath: %s\nRun 'trafficlens ca trust' to install.\n", ca.CertPath)
		}

	case "export":
		fs := flag.NewFlagSet("ca export", flag.ExitOnError)
		outFile := fs.String("out", "trafficlens-ca.crt", "Output certificate file path")
		_ = fs.Parse(args[1:])

		absOut, _ := filepath.Abs(*outFile)
		if err := os.WriteFile(absOut, ca.CertPEM, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to export certificate: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Exported Root CA certificate to %s\n", absOut)

	default:
		fmt.Fprintf(os.Stderr, "Unknown ca subcommand: %s\n", sub)
		os.Exit(1)
	}
}

func runProxy(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: trafficlens proxy [enable|disable|status]")
		os.Exit(1)
	}

	sub := args[0]
	switch sub {
	case "enable":
		fs := flag.NewFlagSet("proxy enable", flag.ExitOnError)
		port := fs.Int("port", 9090, "Proxy port")
		_ = fs.Parse(args[1:])

		addr := fmt.Sprintf("127.0.0.1:%d", *port)
		if err := proxy.SetSystemProxy(addr, true); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to enable system proxy: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("System proxy ENABLED and pointing to %s\n", addr)

	case "disable":
		if err := proxy.SetSystemProxy("", false); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to disable system proxy: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("System proxy DISABLED.")

	case "status":
		enabled, addr, err := proxy.IsSystemProxyEnabled()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to inspect system proxy: %v\n", err)
			os.Exit(1)
		}
		if enabled {
			fmt.Printf("System proxy is currently ENABLED (Address: %s)\n", addr)
		} else {
			fmt.Println("System proxy is currently DISABLED.")
		}

	default:
		fmt.Fprintf(os.Stderr, "Unknown proxy subcommand: %s\n", sub)
		os.Exit(1)
	}
}
