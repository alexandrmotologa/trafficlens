package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/alexandrmotologa/trafficlens/internal/certs"
	"github.com/alexandrmotologa/trafficlens/internal/proxy"
	"github.com/alexandrmotologa/trafficlens/internal/rules"
	"github.com/alexandrmotologa/trafficlens/internal/storage"
)

// APIServerConfig provides dependencies for the REST API.
type APIServerConfig struct {
	Storage   *storage.RingBuffer
	Rules     *rules.Manager
	CA        *certs.CA
	Hub       *WSHub
	ProxyAddr string
}

// APIServer handles all REST API and WebSocket routes.
type APIServer struct {
	cfg       APIServerConfig
	startTime time.Time
	mux       *http.ServeMux
}

// NewAPIServer creates and configures the API router.
func NewAPIServer(cfg APIServerConfig) *APIServer {
	api := &APIServer{
		cfg:       cfg,
		startTime: time.Now(),
		mux:       http.NewServeMux(),
	}

	api.routes()
	return api
}

// Handler returns the http.Handler for the API router.
func (a *APIServer) Handler() http.Handler {
	return a.mux
}

func (a *APIServer) routes() {
	// Real-time WebSocket
	a.mux.HandleFunc("/api/v1/ws", a.cfg.Hub.ServeHTTP)

	// Status & Metrics
	a.mux.HandleFunc("/api/v1/status", a.handleStatus)

	// Sessions
	a.mux.HandleFunc("/api/v1/sessions", a.handleSessions)
	a.mux.HandleFunc("/api/v1/sessions/", a.handleSessionDetail)

	// Exports & Diff
	a.mux.HandleFunc("/api/v1/export/har", a.handleExportHAR)
	a.mux.HandleFunc("/api/v1/export/openapi", a.handleExportOpenAPI)
	a.mux.HandleFunc("/api/v1/export/postman", a.handleExportPostman)
	a.mux.HandleFunc("/api/v1/diff", a.handleDiff)

	// Throttling
	a.mux.HandleFunc("/api/v1/throttle", a.handleThrottle)

	// System Proxy
	a.mux.HandleFunc("/api/v1/system-proxy/status", a.handleSystemProxyStatus)
	a.mux.HandleFunc("/api/v1/system-proxy/toggle", a.handleSystemProxyToggle)

	// Rules
	a.mux.HandleFunc("/api/v1/rules", a.handleRules)
	a.mux.HandleFunc("/api/v1/rules/", a.handleRuleDetail)

	// Breakpoints
	a.mux.HandleFunc("/api/v1/breakpoints", a.handleBreakpoints)
	a.mux.HandleFunc("/api/v1/breakpoints/", a.handleBreakpointAction)

	// Certificate
	a.mux.HandleFunc("/api/v1/ca/status", a.handleCAStatus)
	a.mux.HandleFunc("/api/v1/ca/trust", a.handleCATrust)
	a.mux.HandleFunc("/api/v1/ca/download", a.handleCADownload)
}

func (a *APIServer) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	data := map[string]interface{}{
		"status":         "running",
		"uptimeSeconds":  int64(time.Since(a.startTime).Seconds()),
		"proxyAddress":   a.cfg.ProxyAddr,
		"totalSessions":  a.cfg.Storage.Count(),
		"activeRules":    len(a.cfg.Rules.ListRules()),
		"isCATrusted":    certs.IsCATrusted(),
		"caCertPath":     a.cfg.CA.CertPath,
	}

	writeJSON(w, http.StatusOK, data)
}

func (a *APIServer) handleSessions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

		opts := storage.FilterOptions{
			Query:       r.URL.Query().Get("q"),
			Method:      r.URL.Query().Get("method"),
			Status:      r.URL.Query().Get("status"),
			Protocol:    r.URL.Query().Get("protocol"),
			ContentType: r.URL.Query().Get("contentType"),
			Bookmarked:  r.URL.Query().Get("bookmarked") == "true",
			Limit:       limit,
			Offset:      offset,
		}

		summaries, total := a.cfg.Storage.List(opts)
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"items":  summaries,
			"total":  total,
			"limit":  opts.Limit,
			"offset": opts.Offset,
		})

	case http.MethodDelete:
		a.cfg.Storage.Clear()
		writeJSON(w, http.StatusOK, map[string]string{"message": "All sessions cleared"})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *APIServer) handleSessionDetail(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/sessions/")
	parts := strings.Split(path, "/")
	id := parts[0]

	if id == "" {
		http.Error(w, "Session ID required", http.StatusBadRequest)
		return
	}

	// Sub-actions: /api/v1/sessions/{id}/curl, /bookmark, /replay
	if len(parts) > 1 {
		subAction := parts[1]
		switch subAction {
		case "curl":
			if r.Method != http.MethodGet {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
				return
			}
			s, found := a.cfg.Storage.Get(id)
			if !found {
				http.Error(w, "Session not found", http.StatusNotFound)
				return
			}
			cmd := storage.GenerateCurlCommand(s)
			writeJSON(w, http.StatusOK, map[string]string{"curl": cmd})
			return

		case "bookmark":
			if r.Method != http.MethodPost {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
				return
			}
			newStatus := a.cfg.Storage.ToggleBookmark(id)
			writeJSON(w, http.StatusOK, map[string]bool{"bookmarked": newStatus})
			return

		case "replay":
			if r.Method != http.MethodPost {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
				return
			}
			a.replaySession(w, r, id)
			return
		}
	}

	switch r.Method {
	case http.MethodGet:
		s, found := a.cfg.Storage.Get(id)
		if !found {
			http.Error(w, "Session not found", http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, s)

	case http.MethodDelete:
		a.cfg.Storage.Delete(id)
		writeJSON(w, http.StatusOK, map[string]string{"message": "Session deleted"})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *APIServer) replaySession(w http.ResponseWriter, r *http.Request, id string) {
	s, found := a.cfg.Storage.Get(id)
	if !found {
		http.Error(w, "Session not found", http.StatusNotFound)
		return
	}

	reqBody := s.RequestBody
	if len(reqBody) == 0 && s.RequestBodyStr != "" {
		reqBody = []byte(s.RequestBodyStr)
	}

	client := &http.Client{
		Timeout: 15 * time.Second,
	}

	httpReq, err := http.NewRequest(s.Method, s.URL, bytes.NewReader(reqBody))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	for k, values := range s.RequestHeaders {
		if strings.HasPrefix(k, ":") {
			continue
		}
		for _, v := range values {
			httpReq.Header.Add(k, v)
		}
	}

	start := time.Now()
	resp, err := client.Do(httpReq)
	duration := time.Since(start).Milliseconds()

	if err != nil {
		http.Error(w, fmt.Sprintf("Replay failed: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	replayedSession := &storage.Session{
		ID:              fmt.Sprintf("replay-%d", time.Now().UnixNano()),
		Timestamp:       time.Now(),
		Method:          s.Method,
		URL:             s.URL,
		Scheme:          s.Scheme,
		Host:            s.Host,
		Path:            s.Path,
		Query:           s.Query,
		Protocol:        resp.Proto,
		StatusCode:      resp.StatusCode,
		StatusText:      http.StatusText(resp.StatusCode),
		RequestHeaders:  httpReq.Header.Clone(),
		RequestBody:     reqBody,
		RequestBodyStr:  string(reqBody),
		ResponseHeaders: resp.Header.Clone(),
		ResponseBody:    respBody,
		ResponseBodyStr: string(respBody),
		ResponseSize:    int64(len(respBody)),
		DurationMs:      duration,
		ContentType:     resp.Header.Get("Content-Type"),
	}

	a.cfg.Storage.Add(replayedSession)
	a.cfg.Hub.BroadcastSessionCreated(replayedSession)

	writeJSON(w, http.StatusOK, replayedSession)
}

func (a *APIServer) handleExportHAR(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	sessions := a.cfg.Storage.GetAllFull()
	data, err := storage.ExportToHAR(sessions)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="trafficlens-export.har"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (a *APIServer) handleExportOpenAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	sessions := a.cfg.Storage.GetAllFull()
	data, err := storage.GenerateOpenAPISpec(sessions, "TrafficLens Exported API")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="openapi.json"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (a *APIServer) handleDiff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id1 := r.URL.Query().Get("s1")
	id2 := r.URL.Query().Get("s2")

	if id1 == "" || id2 == "" {
		http.Error(w, "Parameters s1 and s2 are required", http.StatusBadRequest)
		return
	}

	s1, found1 := a.cfg.Storage.Get(id1)
	s2, found2 := a.cfg.Storage.Get(id2)

	if !found1 || !found2 {
		http.Error(w, "One or both sessions not found", http.StatusNotFound)
		return
	}

	diffReport := storage.CompareSessions(s1, s2)
	writeJSON(w, http.StatusOK, diffReport)
}

func (a *APIServer) handleRules(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rulesList := a.cfg.Rules.ListRules()
		writeJSON(w, http.StatusOK, rulesList)

	case http.MethodPost:
		var rule rules.Rule
		if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
			http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
			return
		}

		if err := a.cfg.Rules.AddRule(&rule); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		writeJSON(w, http.StatusCreated, rule)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *APIServer) handleRuleDetail(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/rules/")
	if id == "" {
		http.Error(w, "Rule ID required", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		rule, found := a.cfg.Rules.GetRule(id)
		if !found {
			http.Error(w, "Rule not found", http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, rule)

	case http.MethodPut:
		var rule rules.Rule
		if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
			http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
			return
		}
		rule.ID = id

		if err := a.cfg.Rules.UpdateRule(&rule); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusOK, rule)

	case http.MethodDelete:
		if err := a.cfg.Rules.DeleteRule(id); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"message": "Rule deleted"})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *APIServer) handleBreakpoints(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	pending := a.cfg.Rules.Breakpoints.ListPending()
	writeJSON(w, http.StatusOK, pending)
}

func (a *APIServer) handleBreakpointAction(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/breakpoints/")
	parts := strings.Split(path, "/")
	id := parts[0]

	if r.Method != http.MethodPost || len(parts) < 2 || parts[1] != "resume" {
		http.Error(w, "Invalid breakpoint route, expected POST .../resume", http.StatusBadRequest)
		return
	}

	var mod rules.BreakpointModification
	_ = json.NewDecoder(r.Body).Decode(&mod)

	if err := a.cfg.Rules.Breakpoints.Resume(id, mod); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	a.cfg.Hub.BroadcastBreakpointResumed(id)
	writeJSON(w, http.StatusOK, map[string]string{"status": "resumed"})
}

func (a *APIServer) handleCAStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"trusted":  certs.IsCATrusted(),
		"certPath": a.cfg.CA.CertPath,
		"keyPath":  a.cfg.CA.KeyPath,
	})
}

func (a *APIServer) handleCATrust(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err := certs.InstallCA(a.cfg.CA.CertPath)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"trusted": certs.IsCATrusted(),
	})
}

func (a *APIServer) handleCADownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/x-x509-ca-cert")
	w.Header().Set("Content-Disposition", `attachment; filename="trafficlens-ca.crt"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(a.cfg.CA.CertPEM)
}

func (a *APIServer) handleExportPostman(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	sessions := a.cfg.Storage.GetAllFull()
	data, err := storage.ExportToPostman(sessions, "TrafficLens Collection")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="trafficlens-postman-collection.json"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (a *APIServer) handleThrottle(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		delay, kbps := a.cfg.Rules.GetGlobalThrottle()
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"delayMs":       delay,
			"rateLimitKbps": kbps,
		})

	case http.MethodPost:
		var payload struct {
			DelayMs       int `json:"delayMs"`
			RateLimitKbps int `json:"rateLimitKbps"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		a.cfg.Rules.SetGlobalThrottle(payload.DelayMs, payload.RateLimitKbps)
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"success":       true,
			"delayMs":       payload.DelayMs,
			"rateLimitKbps": payload.RateLimitKbps,
		})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *APIServer) handleSystemProxyStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	enabled, addr, _ := proxy.IsSystemProxyEnabled()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"enabled": enabled,
		"address": addr,
	})
}

func (a *APIServer) handleSystemProxyToggle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		Enable bool `json:"enable"`
	}
	_ = json.NewDecoder(r.Body).Decode(&payload)

	err := proxy.SetSystemProxy(a.cfg.ProxyAddr, payload.Enable)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	enabled, addr, _ := proxy.IsSystemProxyEnabled()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"enabled": enabled,
		"address": addr,
	})
}

func writeJSON(w http.ResponseWriter, code int, val interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(val)
}
