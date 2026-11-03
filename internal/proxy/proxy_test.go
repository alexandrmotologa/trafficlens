package proxy

import (
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alexandrmotologa/trafficlens/internal/certs"
	"github.com/alexandrmotologa/trafficlens/internal/rules"
	"github.com/alexandrmotologa/trafficlens/internal/storage"
)

func setupTestProxy(t *testing.T) (*Server, *certs.CA, *storage.RingBuffer, *rules.Manager) {
	tempDir, err := os.MkdirTemp("", "trafficlens-proxy-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	t.Cleanup(func() { os.RemoveAll(tempDir) })

	ca, err := certs.LoadOrGenerateCA(tempDir)
	if err != nil {
		t.Fatalf("failed to load CA: %v", err)
	}

	cm, err := certs.NewCertificateManager(ca)
	if err != nil {
		t.Fatalf("failed to create CM: %v", err)
	}

	buf := storage.NewRingBuffer(100)
	ruleMgr := rules.NewManager()

	proxyServer, err := NewServer(ServerConfig{
		Addr:        "127.0.0.1:0", // random port
		CA:          ca,
		CertManager: cm,
		Storage:     buf,
		Rules:       ruleMgr,
		InsecureTLS: true,
	})
	if err != nil {
		t.Fatalf("failed to create proxy server: %v", err)
	}

	return proxyServer, ca, buf, ruleMgr
}

func TestProxyCAPortal(t *testing.T) {
	proxyServer, ca, _, _ := setupTestProxy(t)

	// Test /ca.crt
	req := httptest.NewRequest("GET", "http://127.0.0.1:9090/ca.crt", nil)
	rec := httptest.NewRecorder()
	proxyServer.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "BEGIN CERTIFICATE") {
		t.Errorf("expected PEM certificate in response")
	}
	if rec.Body.String() != string(ca.CertPEM) {
		t.Errorf("certificate PEM mismatch")
	}

	// Test portal HTML landing page
	reqHTML := httptest.NewRequest("GET", "http://traffic.lens/", nil)
	recHTML := httptest.NewRecorder()
	proxyServer.ServeHTTP(recHTML, reqHTML)

	if recHTML.Code != http.StatusOK {
		t.Fatalf("expected 200 for portal HTML, got %d", recHTML.Code)
	}
	if !strings.Contains(recHTML.Body.String(), "TrafficLens Certificate Portal") {
		t.Errorf("expected portal HTML content")
	}
}

func TestProxyPlainHTTPAndMockRule(t *testing.T) {
	// Upstream test server
	upstreamCalls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamCalls++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"origin":"upstream"}`))
	}))
	defer upstream.Close()

	proxyServer, _, buf, ruleMgr := setupTestProxy(t)

	// 1. Plain HTTP request forwarded to upstream
	req := httptest.NewRequest("GET", upstream.URL+"/test", nil)
	req.Host = upstream.Listener.Addr().String()
	rec := httptest.NewRecorder()

	proxyServer.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"upstream"`) {
		t.Errorf("expected upstream response, got %s", rec.Body.String())
	}
	if upstreamCalls != 1 {
		t.Errorf("expected 1 upstream call, got %d", upstreamCalls)
	}
	if buf.Count() != 1 {
		t.Errorf("expected 1 session in storage, got %d", buf.Count())
	}

	// 2. Add mocking rule that overrides status to 503 and returns custom JSON
	err := ruleMgr.AddRule(&rules.Rule{
		ID:      "mock-503",
		Name:    "Mock Outage",
		Enabled: true,
		Match: rules.RuleMatch{
			URLPattern: "*/test*",
			Method:     "GET",
		},
		Action: rules.RuleAction{
			OverrideStatus: 503,
			OverrideBody:   `{"mocked":true,"error":"service_unavailable"}`,
		},
	})
	if err != nil {
		t.Fatalf("failed to add rule: %v", err)
	}

	recMock := httptest.NewRecorder()
	reqMock := httptest.NewRequest("GET", upstream.URL+"/test", nil)
	reqMock.Host = upstream.Listener.Addr().String()

	proxyServer.ServeHTTP(recMock, reqMock)

	if recMock.Code != 503 {
		t.Fatalf("expected mock status 503, got %d", recMock.Code)
	}
	if !strings.Contains(recMock.Body.String(), `"mocked":true`) {
		t.Errorf("expected mock body, got %s", recMock.Body.String())
	}
	// Upstream should NOT have been called for this mocked request!
	if upstreamCalls != 1 {
		t.Errorf("upstream should not be called when rule mocks response, calls: %d", upstreamCalls)
	}
	if buf.Count() != 2 {
		t.Errorf("expected 2 sessions in storage, got %d", buf.Count())
	}
}

func TestHTTPSConnectTunnel(t *testing.T) {
	// HTTPS Upstream server
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Custom-Echo", "UpstreamTLS")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"secure":true}`))
	}))
	defer upstream.Close()

	proxyServer, ca, buf, _ := setupTestProxy(t)

	// Start proxy listener on real TCP port
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer ln.Close()

	go func() {
		_ = proxyServer.httpServer.Serve(ln)
	}()

	proxyAddr := ln.Addr().String()
	proxyURL, _ := url.Parse("http://" + proxyAddr)

	// Configure HTTP client with proxy and trusted Root CA
	clientPool := ca.CertPool()
	client := &http.Client{
		Transport: &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
			TLSClientConfig: &tls.Config{
				RootCAs: clientPool,
			},
		},
		Timeout: 5 * time.Second,
	}

	// Make request through proxy to HTTPS upstream
	resp, err := client.Get(upstream.URL + "/secure/data")
	if err != nil {
		t.Fatalf("HTTPS request through proxy failed: %v", err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
	if !strings.Contains(string(bodyBytes), `"secure":true`) {
		t.Errorf("unexpected body: %s", string(bodyBytes))
	}

	// Verify session was captured in proxy storage
	if buf.Count() != 1 {
		t.Fatalf("expected 1 captured HTTPS session, got %d", buf.Count())
	}

	session, found := buf.Get(buf.GetAllFull()[0].ID)
	if !found {
		t.Fatal("session not found in storage")
	}
	if session.Scheme != "https" {
		t.Errorf("expected scheme https, got %s", session.Scheme)
	}
	if session.StatusCode != 200 {
		t.Errorf("expected session status 200, got %d", session.StatusCode)
	}
	if !strings.Contains(session.ResponseBodyStr, `"secure":true`) {
		t.Errorf("captured body missing in session: %s", session.ResponseBodyStr)
	}
}

func TestGRPCWebDecoder(t *testing.T) {
	// Frame 1: data frame with length 5 ("hello")
	// Flag: 0x00, Len: 0x00000005, Payload: "hello"
	frame1 := []byte{0x00, 0x00, 0x00, 0x00, 0x05, 'h', 'e', 'l', 'l', 'o'}

	// Frame 2: trailer frame with length 28
	// Flag: 0x80, Len: 0x0000001C, Payload: "grpc-status: 0\r\ngrpc-msg: OK"
	trailerPayload := []byte("grpc-status: 0\r\ngrpc-msg: OK")
	frame2 := []byte{0x80, 0x00, 0x00, 0x00, byte(len(trailerPayload))}
	frame2 = append(frame2, trailerPayload...)

	combined := append(frame1, frame2...)

	frames := ParseGRPCWebFrames(combined)
	if len(frames) != 2 {
		t.Fatalf("expected 2 grpc-web frames, got %d", len(frames))
	}

	if frames[0].IsTrailer {
		t.Errorf("frame 0 should not be trailer")
	}
	if !frames[1].IsTrailer {
		t.Errorf("frame 1 should be trailer")
	}
	if frames[1].Trailers.Get("grpc-status") != "0" {
		t.Errorf("expected trailer grpc-status 0, got %s", frames[1].Trailers.Get("grpc-status"))
	}
}

func TestSSEParser(t *testing.T) {
	stream := "event: ping\r\ndata: {\"time\":123}\r\nid: evt-1\r\n\r\nevent: message\r\ndata: line 1\r\ndata: line 2\r\n\r\n"

	var events []storage.SSEEvent
	err := ParseSSEStream(strings.NewReader(stream), func(e storage.SSEEvent) {
		events = append(events, e)
	})
	if err != nil {
		t.Fatalf("ParseSSEStream failed: %v", err)
	}

	if len(events) != 2 {
		t.Fatalf("expected 2 SSE events, got %d", len(events))
	}

	if events[0].Event != "ping" || events[0].ID != "evt-1" || events[0].Data != `{"time":123}` {
		t.Errorf("unexpected event 0: %+v", events[0])
	}
	if events[1].Event != "message" || !strings.Contains(events[1].Data, "line 1\nline 2") {
		t.Errorf("unexpected event 1: %+v", events[1])
	}
}

func TestMapLocalInProxy(t *testing.T) {
	tempFile, err := os.CreateTemp("", "proxy-maplocal-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tempFile.Name())

	_, _ = tempFile.WriteString(`{"local_mock":true,"data":[1,2,3]}`)
	tempFile.Close()

	proxyServer, _, buf, ruleMgr := setupTestProxy(t)

	err = ruleMgr.AddRule(&rules.Rule{
		ID:      "rule-maplocal",
		Name:    "Map Local Test",
		Enabled: true,
		Match: rules.RuleMatch{
			URLPattern: "*/api/mocked-data*",
			Method:     "GET",
		},
		Action: rules.RuleAction{
			MapLocalPath: tempFile.Name(),
		},
	})
	if err != nil {
		t.Fatalf("failed to add rule: %v", err)
	}

	req := httptest.NewRequest("GET", "http://example.com/api/mocked-data", nil)
	rec := httptest.NewRecorder()

	proxyServer.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"local_mock":true`) {
		t.Errorf("expected map local response, got %s", rec.Body.String())
	}
	if buf.Count() != 1 {
		t.Errorf("expected 1 session in storage, got %d", buf.Count())
	}
}


