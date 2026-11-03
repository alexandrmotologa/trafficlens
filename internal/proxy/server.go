package proxy

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/alexandrmotologa/trafficlens/internal/certs"
	"github.com/alexandrmotologa/trafficlens/internal/rules"
	"github.com/alexandrmotologa/trafficlens/internal/storage"
)

// ServerConfig configures the MITM proxy listener.
type ServerConfig struct {
	Addr               string
	CA                 *certs.CA
	CertManager        *certs.CertificateManager
	Storage            *storage.RingBuffer
	Rules              *rules.Manager
	InsecureTLS        bool
	UpstreamProxyURL   string
	OnSessionCreated   func(*storage.Session)
	OnSessionUpdated   func(*storage.Session)
	OnWebSocketFrame   func(string, storage.WebSocketFrame)
	OnBreakpointPaused func(*rules.PendingBreakpoint)
}

// Server is the high-performance MITM proxy server.
type Server struct {
	cfg        ServerConfig
	httpServer *http.Server
	forwarder  *Forwarder
	listener   net.Listener
	mu         sync.Mutex
	closed     bool
}

// NewServer initializes a new proxy Server instance.
func NewServer(cfg ServerConfig) (*Server, error) {
	if cfg.CA == nil || cfg.CertManager == nil {
		return nil, fmt.Errorf("CA and CertificateManager are required")
	}
	if cfg.Storage == nil {
		cfg.Storage = storage.NewRingBuffer(storage.DefaultBufferCapacity)
	}
	if cfg.Rules == nil {
		cfg.Rules = rules.NewManager()
	}
	if cfg.Addr == "" {
		cfg.Addr = ":9090"
	}

	fwd, err := NewForwarder(cfg.InsecureTLS, cfg.UpstreamProxyURL)
	if err != nil {
		return nil, err
	}

	s := &Server{
		cfg:       cfg,
		forwarder: fwd,
	}

	s.httpServer = &http.Server{
		Addr:              cfg.Addr,
		Handler:           s,
		ReadHeaderTimeout: 30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	return s, nil
}

// Start begins listening on the configured address.
func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.cfg.Addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", s.cfg.Addr, err)
	}
	s.mu.Lock()
	s.listener = ln
	s.mu.Unlock()

	return s.httpServer.Serve(ln)
}

// Close gracefully terminates the proxy server.
func (s *Server) Close() error {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	return s.httpServer.Close()
}

// ServeHTTP delegates requests to CA portal, CONNECT tunnels, or direct HTTP forwarders.
func (s *Server) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	host := certs.CleanHost(req.Host)

	// In-proxy portal for 1-click certificate download
	if host == "traffic.lens" || host == "trafficlens.local" || req.URL.Path == "/ca.crt" || req.URL.Path == "/ca.pem" {
		s.handleCAPortal(w, req)
		return
	}

	// HTTPS CONNECT Tunnel
	if req.Method == http.MethodConnect {
		s.handleConnect(w, req)
		return
	}

	// Plain HTTP Proxying
	s.handlePlainHTTP(w, req)
}

func (s *Server) handleCAPortal(w http.ResponseWriter, req *http.Request) {
	if strings.HasSuffix(req.URL.Path, "ca.crt") || strings.HasSuffix(req.URL.Path, "ca.pem") {
		w.Header().Set("Content-Type", "application/x-x509-ca-cert")
		w.Header().Set("Content-Disposition", `attachment; filename="trafficlens-ca.crt"`)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(s.cfg.CA.CertPEM)
		return
	}

	// Mobile Friendly Landing Page
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprint(w, `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>TrafficLens Root CA Installation</title>
  <style>
    body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #0f172a; color: #f8fafc; display: flex; align-items: center; justify-content: center; min-height: 100vh; margin: 0; padding: 20px; }
    .card { background: #1e293b; border: 1px solid #334155; border-radius: 12px; max-width: 480px; width: 100%; padding: 32px; box-shadow: 0 10px 25px rgba(0,0,0,0.5); text-align: center; }
    h1 { font-size: 24px; margin-bottom: 12px; color: #38bdf8; }
    p { font-size: 15px; color: #94a3b8; line-height: 1.6; margin-bottom: 24px; }
    .btn { display: inline-block; background: #0284c7; color: white; padding: 14px 28px; border-radius: 8px; font-weight: 600; text-decoration: none; font-size: 16px; transition: background 0.2s; }
    .btn:hover { background: #0369a1; }
    ol { text-align: left; color: #cbd5e1; font-size: 14px; line-height: 1.8; margin-top: 24px; padding-left: 20px; }
  </style>
</head>
<body>
  <div class="card">
    <h1>TrafficLens Certificate Portal</h1>
    <p>Download and install the TrafficLens Root CA certificate to inspect encrypted HTTPS traffic on this mobile device or simulator.</p>
    <a href="/ca.crt" class="btn">Download Root CA (.crt)</a>
    <ol>
      <li>Download the certificate using the button above.</li>
      <li>On <strong>iOS</strong>: Go to Settings &gt; Profile Downloaded &gt; Install. Then Settings &gt; General &gt; About &gt; Certificate Trust Settings &gt; Enable full trust.</li>
      <li>On <strong>Android</strong>: Go to Settings &gt; Security &gt; Encryption &amp; Credentials &gt; Install a certificate &gt; CA certificate.</li>
    </ol>
  </div>
</body>
</html>`)
}

func (s *Server) handlePlainHTTP(w http.ResponseWriter, req *http.Request) {
	sessionID := fmt.Sprintf("sess-%d-%s", time.Now().UnixNano(), req.Method)
	startTime := time.Now()

	reqBody, _ := io.ReadAll(req.Body)
	req.Body = io.NopCloser(bytes.NewReader(reqBody))

	fullURL := req.URL.String()
	if !strings.HasPrefix(fullURL, "http://") && !strings.HasPrefix(fullURL, "https://") {
		fullURL = fmt.Sprintf("http://%s%s", req.Host, req.URL.RequestURI())
	}

	session := &storage.Session{
		ID:             sessionID,
		Timestamp:      startTime,
		Method:         req.Method,
		URL:            fullURL,
		Scheme:         "http",
		Host:           req.Host,
		Path:           req.URL.Path,
		Query:          extractQueryParams(req.URL.Query()),
		Protocol:       req.Proto,
		ClientIP:       req.RemoteAddr,
		RequestHeaders: req.Header.Clone(),
		RequestBody:    reqBody,
		RequestBodyStr: safeString(reqBody),
		RequestSize:    int64(len(reqBody)),
	}

	s.cfg.Storage.Add(session)
	if s.cfg.OnSessionCreated != nil {
		s.cfg.OnSessionCreated(session)
	}

	// Global Throttle
	if globalDelay, _ := s.cfg.Rules.GetGlobalThrottle(); globalDelay > 0 {
		rules.ApplyDelay(req.Context(), globalDelay)
	}

	// Rules Engine matching
	matchedRule := s.cfg.Rules.FindMatchingRule(req)

	if matchedRule != nil && matchedRule.Action.DelayMs > 0 {
		rules.ApplyDelay(req.Context(), matchedRule.Action.DelayMs)
	}

	// Active Breakpoint handling
	if matchedRule != nil && matchedRule.Action.IsBreakpoint {
		bp := &rules.PendingBreakpoint{
			ID:         fmt.Sprintf("bp-%d", time.Now().UnixNano()),
			SessionID:  sessionID,
			URL:        fullURL,
			Method:     req.Method,
			Headers:    req.Header.Clone(),
			Body:       safeString(reqBody),
			CreatedAt:  time.Now(),
		}
		if s.cfg.OnBreakpointPaused != nil {
			s.cfg.OnBreakpointPaused(bp)
		}
		mod, err := s.cfg.Rules.Breakpoints.Pause(bp)
		if err == nil {
			if mod.Action == "drop" {
				http.Error(w, "Connection dropped by breakpoint", http.StatusServiceUnavailable)
				return
			}
			if mod.OverrideBody != "" {
				reqBody = []byte(mod.OverrideBody)
				session.RequestBody = reqBody
				session.RequestBodyStr = mod.OverrideBody
			}
		}
	}

	// Map Local File
	if matchedRule != nil && matchedRule.Action.MapLocalPath != "" {
		fileBytes, contentType, err := rules.LoadLocalFile(matchedRule.Action.MapLocalPath)
		if err != nil {
			http.Error(w, fmt.Sprintf("Map Local error: %v", err), http.StatusNotFound)
			return
		}
		status := http.StatusOK
		if matchedRule.Action.OverrideStatus > 0 {
			status = matchedRule.Action.OverrideStatus
		}
		modHeaders := http.Header{}
		modHeaders.Set("Content-Type", contentType)
		modHeaders.Set("X-TrafficLens-Map-Local", matchedRule.Action.MapLocalPath)
		for k, v := range matchedRule.Action.SetHeaders {
			modHeaders.Set(k, v)
		}

		session.StatusCode = status
		session.StatusText = http.StatusText(status)
		session.ResponseHeaders = modHeaders
		session.ResponseBody = fileBytes
		session.ResponseBodyStr = safeString(fileBytes)
		session.ResponseSize = int64(len(fileBytes))
		session.DurationMs = time.Since(startTime).Milliseconds()
		session.Modified = true
		session.ContentType = contentType

		s.cfg.Storage.Update(session)
		if s.cfg.OnSessionUpdated != nil {
			s.cfg.OnSessionUpdated(session)
		}

		copyHeaders(w.Header(), modHeaders)
		w.WriteHeader(status)
		_, _ = w.Write(fileBytes)
		return
	}

	// Map Remote Redirection
	if matchedRule != nil && matchedRule.Action.MapRemoteURL != "" {
		if rewritten, err := rules.RewriteRemoteURL(fullURL, matchedRule.Action.MapRemoteURL); err == nil {
			fullURL = rewritten
			session.URL = fullURL
			session.Modified = true
		}
	}

	// Status or Body Override (Mock)
	if matchedRule != nil && (matchedRule.Action.OverrideStatus > 0 || matchedRule.Action.OverrideBody != "") {
		mod := rules.ApplyResponseRule(&matchedRule.Action, 200, http.Header{}, nil)

		session.StatusCode = mod.StatusCode
		session.StatusText = mod.StatusText
		session.ResponseHeaders = mod.Headers
		session.ResponseBody = mod.Body
		session.ResponseBodyStr = string(mod.Body)
		session.ResponseSize = int64(len(mod.Body))
		session.DurationMs = time.Since(startTime).Milliseconds()
		session.Modified = true
		session.ContentType = mod.Headers.Get("Content-Type")
		if session.ContentType == "" {
			session.ContentType = "application/json"
		}

		s.cfg.Storage.Update(session)
		if s.cfg.OnSessionUpdated != nil {
			s.cfg.OnSessionUpdated(session)
		}

		copyHeaders(w.Header(), mod.Headers)
		w.WriteHeader(mod.StatusCode)
		_, _ = w.Write(mod.Body)
		return
	}

	// Forward to upstream
	outReq, err := http.NewRequestWithContext(req.Context(), req.Method, fullURL, bytes.NewReader(reqBody))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	outReq.Header = req.Header.Clone()
	outReq.Header.Del("Proxy-Connection")

	resp, duration, err := s.forwarder.RoundTrip(outReq)
	if err != nil {
		session.Error = err.Error()
		session.DurationMs = time.Since(startTime).Milliseconds()
		s.cfg.Storage.Update(session)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	decompressedBody, _ := DecompressBody(respBody, resp.Header.Get("Content-Encoding"))

	// Apply rule modifications to live response if matched
	if matchedRule != nil {
		mod := rules.ApplyResponseRule(&matchedRule.Action, resp.StatusCode, resp.Header, decompressedBody)
		session.StatusCode = mod.StatusCode
		session.StatusText = mod.StatusText
		session.ResponseHeaders = mod.Headers
		session.ResponseBody = mod.Body
		session.ResponseBodyStr = safeString(mod.Body)
		session.ResponseSize = int64(len(mod.Body))
		session.Modified = mod.Modified
	} else {
		session.StatusCode = resp.StatusCode
		session.StatusText = http.StatusText(resp.StatusCode)
		session.ResponseHeaders = resp.Header.Clone()
		session.ResponseBody = decompressedBody
		session.ResponseBodyStr = safeString(decompressedBody)
		session.ResponseSize = int64(len(respBody))
	}

	session.DurationMs = duration.Milliseconds()
	session.ContentType = resp.Header.Get("Content-Type")

	s.cfg.Storage.Update(session)
	if s.cfg.OnSessionUpdated != nil {
		s.cfg.OnSessionUpdated(session)
	}

	copyHeaders(w.Header(), session.ResponseHeaders)
	w.WriteHeader(session.StatusCode)
	_, _ = w.Write(session.ResponseBody)
}

func (s *Server) handleConnect(w http.ResponseWriter, req *http.Request) {
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Hijacking not supported", http.StatusInternalServerError)
		return
	}

	clientConn, _, err := hijacker.Hijack()
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}

	// Send HTTP 200 Connection Established to acknowledge tunnel
	_, err = clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))
	if err != nil {
		clientConn.Close()
		return
	}

	// Check for SSL Passthrough whitelist
	if s.cfg.Rules.IsSSLPassthrough(req.Host) {
		go s.handlePassthrough(clientConn, req.Host)
		return
	}

	// Hand over connection to TLS MITM interceptor
	go s.interceptTLS(clientConn, req.Host)
}

func (s *Server) handlePassthrough(clientConn net.Conn, targetHost string) {
	defer clientConn.Close()

	dest := targetHost
	if !strings.Contains(dest, ":") {
		dest = net.JoinHostPort(dest, "443")
	}

	upstreamConn, err := net.DialTimeout("tcp", dest, 10*time.Second)
	if err != nil {
		return
	}
	defer upstreamConn.Close()

	session := &storage.Session{
		ID:         fmt.Sprintf("sess-%d-pass", time.Now().UnixNano()),
		Timestamp:  time.Now(),
		Method:     "CONNECT",
		URL:        "https://" + targetHost,
		Scheme:     "https",
		Host:       targetHost,
		Protocol:   "TCP Tunnel (Passthrough)",
		ClientIP:   clientConn.RemoteAddr().String(),
		StatusCode: 200,
		StatusText: "Connection Established (Passthrough)",
	}
	s.cfg.Storage.Add(session)
	if s.cfg.OnSessionCreated != nil {
		s.cfg.OnSessionCreated(session)
	}

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		_, _ = io.Copy(upstreamConn, clientConn)
	}()

	go func() {
		defer wg.Done()
		_, _ = io.Copy(clientConn, upstreamConn)
	}()

	wg.Wait()
}

func (s *Server) interceptTLS(rawConn net.Conn, targetHost string) {
	defer rawConn.Close()

	tlsConfig := &tls.Config{
		GetCertificate: func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
			host := hello.ServerName
			if host == "" {
				host = targetHost
			}
			return s.cfg.CertManager.GetOrCreateLeafCert(host)
		},
		MinVersion: tls.VersionTLS12,
		NextProtos: []string{"http/1.1"},
	}

	tlsConn := tls.Server(rawConn, tlsConfig)
	if err := tlsConn.Handshake(); err != nil {
		return
	}
	defer tlsConn.Close()

	// Read decrypted HTTP requests from the client in a loop
	reader := NewDecryptedHTTPReader(tlsConn)

	for {
		clientReq, err := reader.ReadRequest()
		if err != nil {
			return
		}

		clientReq.URL.Scheme = "https"
		clientReq.URL.Host = targetHost

		// Check for WebSocket upgrade
		if isWebSocketUpgrade(clientReq) {
			s.handleDecryptedWebSocket(tlsConn, clientReq, targetHost)
			return
		}

		// Handle normal HTTP request inside TLS tunnel
		if shouldClose := s.handleDecryptedRequest(tlsConn, clientReq, targetHost); shouldClose {
			return
		}
	}
}

func (s *Server) handleDecryptedRequest(tlsConn net.Conn, req *http.Request, targetHost string) bool {
	sessionID := fmt.Sprintf("sess-%d-%s", time.Now().UnixNano(), req.Method)
	startTime := time.Now()

	reqBody, _ := io.ReadAll(req.Body)
	fullURL := fmt.Sprintf("https://%s%s", targetHost, req.URL.RequestURI())

	session := &storage.Session{
		ID:             sessionID,
		Timestamp:      startTime,
		Method:         req.Method,
		URL:            fullURL,
		Scheme:         "https",
		Host:           targetHost,
		Path:           req.URL.Path,
		Query:          extractQueryParams(req.URL.Query()),
		Protocol:       req.Proto,
		ClientIP:       tlsConn.RemoteAddr().String(),
		RequestHeaders: req.Header.Clone(),
		RequestBody:    reqBody,
		RequestBodyStr: safeString(reqBody),
		RequestSize:    int64(len(reqBody)),
		TLSVersion:     "TLS 1.3",
	}

	s.cfg.Storage.Add(session)
	if s.cfg.OnSessionCreated != nil {
		s.cfg.OnSessionCreated(session)
	}

	// Global Throttle
	if globalDelay, _ := s.cfg.Rules.GetGlobalThrottle(); globalDelay > 0 {
		rules.ApplyDelay(req.Context(), globalDelay)
	}

	// Check Rules
	matchedRule := s.cfg.Rules.FindMatchingRule(req)

	if matchedRule != nil && matchedRule.Action.DelayMs > 0 {
		rules.ApplyDelay(req.Context(), matchedRule.Action.DelayMs)
	}

	// Active Breakpoint handling
	if matchedRule != nil && matchedRule.Action.IsBreakpoint {
		bp := &rules.PendingBreakpoint{
			ID:         fmt.Sprintf("bp-%d", time.Now().UnixNano()),
			SessionID:  sessionID,
			URL:        fullURL,
			Method:     req.Method,
			Headers:    req.Header.Clone(),
			Body:       safeString(reqBody),
			CreatedAt:  time.Now(),
		}
		if s.cfg.OnBreakpointPaused != nil {
			s.cfg.OnBreakpointPaused(bp)
		}
		mod, err := s.cfg.Rules.Breakpoints.Pause(bp)
		if err == nil {
			if mod.Action == "drop" {
				writeDecryptedResponse(tlsConn, 503, nil, []byte("Connection dropped by breakpoint"))
				return true
			}
			if mod.OverrideBody != "" {
				reqBody = []byte(mod.OverrideBody)
				session.RequestBody = reqBody
				session.RequestBodyStr = mod.OverrideBody
			}
		}
	}

	// Map Local File
	if matchedRule != nil && matchedRule.Action.MapLocalPath != "" {
		fileBytes, contentType, err := rules.LoadLocalFile(matchedRule.Action.MapLocalPath)
		if err != nil {
			writeDecryptedResponse(tlsConn, 404, nil, []byte(fmt.Sprintf("Map Local error: %v", err)))
			return true
		}
		status := http.StatusOK
		if matchedRule.Action.OverrideStatus > 0 {
			status = matchedRule.Action.OverrideStatus
		}
		modHeaders := http.Header{}
		modHeaders.Set("Content-Type", contentType)
		modHeaders.Set("X-TrafficLens-Map-Local", matchedRule.Action.MapLocalPath)
		for k, v := range matchedRule.Action.SetHeaders {
			modHeaders.Set(k, v)
		}

		session.StatusCode = status
		session.StatusText = http.StatusText(status)
		session.ResponseHeaders = modHeaders
		session.ResponseBody = fileBytes
		session.ResponseBodyStr = safeString(fileBytes)
		session.ResponseSize = int64(len(fileBytes))
		session.DurationMs = time.Since(startTime).Milliseconds()
		session.Modified = true
		session.ContentType = contentType

		s.cfg.Storage.Update(session)
		if s.cfg.OnSessionUpdated != nil {
			s.cfg.OnSessionUpdated(session)
		}

		writeDecryptedResponse(tlsConn, status, modHeaders, fileBytes)
		return strings.EqualFold(req.Header.Get("Connection"), "close")
	}

	// Map Remote Redirection
	if matchedRule != nil && matchedRule.Action.MapRemoteURL != "" {
		if rewritten, err := rules.RewriteRemoteURL(fullURL, matchedRule.Action.MapRemoteURL); err == nil {
			fullURL = rewritten
			session.URL = fullURL
			session.Modified = true
		}
	}

	// Status or Body Override (Mock)
	if matchedRule != nil && (matchedRule.Action.OverrideStatus > 0 || matchedRule.Action.OverrideBody != "") {
		mod := rules.ApplyResponseRule(&matchedRule.Action, 200, http.Header{}, nil)

		session.StatusCode = mod.StatusCode
		session.StatusText = mod.StatusText
		session.ResponseHeaders = mod.Headers
		session.ResponseBody = mod.Body
		session.ResponseBodyStr = string(mod.Body)
		session.ResponseSize = int64(len(mod.Body))
		session.DurationMs = time.Since(startTime).Milliseconds()
		session.Modified = true
		session.ContentType = mod.Headers.Get("Content-Type")
		if session.ContentType == "" {
			session.ContentType = "application/json"
		}

		s.cfg.Storage.Update(session)
		if s.cfg.OnSessionUpdated != nil {
			s.cfg.OnSessionUpdated(session)
		}

		writeDecryptedResponse(tlsConn, mod.StatusCode, mod.Headers, mod.Body)
		return strings.EqualFold(req.Header.Get("Connection"), "close")
	}

	// Forward to real upstream over TLS
	outReq, err := http.NewRequestWithContext(context.Background(), req.Method, fullURL, bytes.NewReader(reqBody))
	if err != nil {
		writeDecryptedResponse(tlsConn, 502, nil, []byte("Bad Gateway: "+err.Error()))
		return true
	}
	outReq.Header = req.Header.Clone()
	outReq.Header.Del("Proxy-Connection")

	resp, duration, err := s.forwarder.RoundTrip(outReq)
	if err != nil {
		session.Error = err.Error()
		session.DurationMs = time.Since(startTime).Milliseconds()
		s.cfg.Storage.Update(session)
		writeDecryptedResponse(tlsConn, 502, nil, []byte("Bad Gateway: "+err.Error()))
		return true
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	decompressedBody, _ := DecompressBody(respBody, resp.Header.Get("Content-Encoding"))

	// Check if gRPC-Web
	contentType := resp.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "application/grpc-web") {
		session.Protocol = "gRPC-Web"
		session.GRPCWebFrames = ParseGRPCWebFrames(decompressedBody)
	}

	// Apply rule modifications to live response if matched
	if matchedRule != nil {
		mod := rules.ApplyResponseRule(&matchedRule.Action, resp.StatusCode, resp.Header, decompressedBody)
		session.StatusCode = mod.StatusCode
		session.StatusText = mod.StatusText
		session.ResponseHeaders = mod.Headers
		session.ResponseBody = mod.Body
		session.ResponseBodyStr = safeString(mod.Body)
		session.ResponseSize = int64(len(mod.Body))
		session.Modified = mod.Modified
	} else {
		session.StatusCode = resp.StatusCode
		session.StatusText = http.StatusText(resp.StatusCode)
		session.ResponseHeaders = resp.Header.Clone()
		session.ResponseBody = decompressedBody
		session.ResponseBodyStr = safeString(decompressedBody)
		session.ResponseSize = int64(len(respBody))
	}

	session.DurationMs = duration.Milliseconds()
	session.ContentType = contentType

	s.cfg.Storage.Update(session)
	if s.cfg.OnSessionUpdated != nil {
		s.cfg.OnSessionUpdated(session)
	}

	writeDecryptedResponse(tlsConn, session.StatusCode, session.ResponseHeaders, session.ResponseBody)
	return strings.EqualFold(req.Header.Get("Connection"), "close")
}

func (s *Server) handleDecryptedWebSocket(clientConn net.Conn, req *http.Request, targetHost string) {
	sessionID := fmt.Sprintf("sess-%d-ws", time.Now().UnixNano())
	fullURL := fmt.Sprintf("wss://%s%s", targetHost, req.URL.RequestURI())

	session := &storage.Session{
		ID:             sessionID,
		Timestamp:      time.Now(),
		Method:         "GET",
		URL:            fullURL,
		Scheme:         "wss",
		Host:           targetHost,
		Path:           req.URL.Path,
		Protocol:       "WebSocket",
		ClientIP:       clientConn.RemoteAddr().String(),
		RequestHeaders: req.Header.Clone(),
		StatusCode:     101,
		StatusText:     "Switching Protocols",
		IsStreaming:    true,
	}

	s.cfg.Storage.Add(session)
	if s.cfg.OnSessionCreated != nil {
		s.cfg.OnSessionCreated(session)
	}

	// Connect to upstream WebSocket server over TLS
	upstreamTLS, err := tls.Dial("tcp", targetHost, &tls.Config{
		InsecureSkipVerify: s.cfg.InsecureTLS,
		ServerName:         certs.CleanHost(targetHost),
	})
	if err != nil {
		session.Error = err.Error()
		s.cfg.Storage.Update(session)
		return
	}
	defer upstreamTLS.Close()

	// Forward client handshake request to upstream
	if err := req.Write(upstreamTLS); err != nil {
		return
	}

	// Read upstream 101 response and forward to client
	var respBuf [4096]byte
	n, err := upstreamTLS.Read(respBuf[:])
	if err != nil {
		return
	}
	if _, err := clientConn.Write(respBuf[:n]); err != nil {
		return
	}

	// Begin sniffing bidirectional WebSocket frames
	SniffWebSocket(clientConn, upstreamTLS, func(frame storage.WebSocketFrame) {
		s.cfg.Storage.AppendWebSocketFrame(sessionID, frame)
		if s.cfg.OnWebSocketFrame != nil {
			s.cfg.OnWebSocketFrame(sessionID, frame)
		}
	})
}

func isWebSocketUpgrade(req *http.Request) bool {
	return strings.EqualFold(req.Header.Get("Upgrade"), "websocket") ||
		strings.Contains(strings.ToLower(req.Header.Get("Connection")), "upgrade")
}

func extractQueryParams(q map[string][]string) map[string]string {
	res := make(map[string]string, len(q))
	for k, v := range q {
		if len(v) > 0 {
			res[k] = v[0]
		}
	}
	return res
}

func safeString(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	return fmt.Sprintf("[%d bytes binary payload]", len(b))
}

func copyHeaders(dst, src http.Header) {
	for k, values := range src {
		for _, v := range values {
			dst.Add(k, v)
		}
	}
}

func writeDecryptedResponse(conn net.Conn, status int, headers http.Header, body []byte) {
	var sb strings.Builder
	statusText := http.StatusText(status)
	if statusText == "" {
		statusText = fmt.Sprintf("HTTP %d", status)
	}

	sb.WriteString(fmt.Sprintf("HTTP/1.1 %d %s\r\n", status, statusText))
	for k, values := range headers {
		if strings.EqualFold(k, "Content-Length") {
			continue
		}
		for _, v := range values {
			sb.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
		}
	}
	sb.WriteString(fmt.Sprintf("Content-Length: %d\r\n", len(body)))
	sb.WriteString("\r\n")

	_, _ = conn.Write([]byte(sb.String()))
	if len(body) > 0 {
		_, _ = conn.Write(body)
	}
}
