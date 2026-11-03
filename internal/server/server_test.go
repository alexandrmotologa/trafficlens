package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/alexandrmotologa/trafficlens/internal/certs"
	"github.com/alexandrmotologa/trafficlens/internal/rules"
	"github.com/alexandrmotologa/trafficlens/internal/storage"
)

func setupTestAPIServer(t *testing.T) (*APIServer, *storage.RingBuffer, *rules.Manager) {
	tempDir, err := os.MkdirTemp("", "trafficlens-api-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	t.Cleanup(func() { os.RemoveAll(tempDir) })

	ca, err := certs.LoadOrGenerateCA(tempDir)
	if err != nil {
		t.Fatalf("failed to create CA: %v", err)
	}

	buf := storage.NewRingBuffer(100)
	ruleMgr := rules.NewManager()
	hub := NewWSHub()

	api := NewAPIServer(APIServerConfig{
		Storage:   buf,
		Rules:     ruleMgr,
		CA:        ca,
		Hub:       hub,
		ProxyAddr: "127.0.0.1:9090",
	})

	return api, buf, ruleMgr
}

func TestAPIStatusAndSessions(t *testing.T) {
	api, buf, _ := setupTestAPIServer(t)

	// Add test session
	sess := &storage.Session{
		ID:              "sess-1",
		Timestamp:       time.Now(),
		Method:          "GET",
		URL:             "https://api.github.com/user",
		Host:            "api.github.com",
		Path:            "/user",
		Protocol:        "HTTP/2.0",
		StatusCode:      200,
		StatusText:      "OK",
		RequestHeaders:  http.Header{"Authorization": []string{"Bearer token123"}},
		ResponseHeaders: http.Header{"Content-Type": []string{"application/json"}},
		ResponseBodyStr: `{"login":"octocat"}`,
		DurationMs:      120,
	}
	buf.Add(sess)

	// Test GET /api/v1/status
	reqStatus := httptest.NewRequest("GET", "/api/v1/status", nil)
	recStatus := httptest.NewRecorder()
	api.Handler().ServeHTTP(recStatus, reqStatus)

	if recStatus.Code != http.StatusOK {
		t.Fatalf("status failed, got %d", recStatus.Code)
	}

	var statusData map[string]interface{}
	if err := json.Unmarshal(recStatus.Body.Bytes(), &statusData); err != nil {
		t.Fatalf("invalid status json: %v", err)
	}
	if statusData["status"] != "running" {
		t.Errorf("expected running status")
	}

	// Test GET /api/v1/sessions
	reqSessions := httptest.NewRequest("GET", "/api/v1/sessions", nil)
	recSessions := httptest.NewRecorder()
	api.Handler().ServeHTTP(recSessions, reqSessions)

	if recSessions.Code != http.StatusOK {
		t.Fatalf("sessions list failed: %d", recSessions.Code)
	}

	var sessList struct {
		Items []storage.SessionSummary `json:"items"`
		Total int                      `json:"total"`
	}
	if err := json.Unmarshal(recSessions.Body.Bytes(), &sessList); err != nil {
		t.Fatalf("invalid sessions list json: %v", err)
	}
	if sessList.Total != 1 || len(sessList.Items) != 1 {
		t.Fatalf("expected 1 session, got %d", sessList.Total)
	}

	// Test GET /api/v1/sessions/sess-1/curl
	reqCurl := httptest.NewRequest("GET", "/api/v1/sessions/sess-1/curl", nil)
	recCurl := httptest.NewRecorder()
	api.Handler().ServeHTTP(recCurl, reqCurl)

	if recCurl.Code != http.StatusOK {
		t.Fatalf("curl command failed: %d", recCurl.Code)
	}
	if !bytes.Contains(recCurl.Body.Bytes(), []byte("curl")) {
		t.Errorf("curl output missing curl: %s", recCurl.Body.String())
	}
}

func TestAPIRulesCRUD(t *testing.T) {
	api, _, _ := setupTestAPIServer(t)

	// Create rule
	newRule := rules.Rule{
		Name:    "Test Auth Rule",
		Enabled: true,
		Match: rules.RuleMatch{
			URLPattern: "*://api.example.com/*",
			Method:     "POST",
		},
		Action: rules.RuleAction{
			OverrideStatus: 401,
			OverrideBody:   `{"error":"unauthorized"}`,
		},
	}
	bodyBytes, _ := json.Marshal(newRule)

	reqPost := httptest.NewRequest("POST", "/api/v1/rules", bytes.NewReader(bodyBytes))
	recPost := httptest.NewRecorder()
	api.Handler().ServeHTTP(recPost, reqPost)

	if recPost.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d (%s)", recPost.Code, recPost.Body.String())
	}

	var created rules.Rule
	_ = json.Unmarshal(recPost.Body.Bytes(), &created)
	if created.ID == "" {
		t.Fatal("expected assigned rule ID")
	}

	// List rules
	reqList := httptest.NewRequest("GET", "/api/v1/rules", nil)
	recList := httptest.NewRecorder()
	api.Handler().ServeHTTP(recList, reqList)

	var list []rules.Rule
	_ = json.Unmarshal(recList.Body.Bytes(), &list)
	if len(list) != 1 {
		t.Fatalf("expected 1 rule in list, got %d", len(list))
	}

	// Delete rule
	reqDel := httptest.NewRequest("DELETE", "/api/v1/rules/"+created.ID, nil)
	recDel := httptest.NewRecorder()
	api.Handler().ServeHTTP(recDel, reqDel)

	if recDel.Code != http.StatusOK {
		t.Fatalf("expected 200 on delete, got %d", recDel.Code)
	}
}
