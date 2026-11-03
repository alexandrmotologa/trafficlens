package storage

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestRingBuffer(t *testing.T) {
	rb := NewRingBuffer(5)

	for i := 1; i <= 7; i++ {
		rb.Add(&Session{
			ID:          string(rune('a' + i)),
			URL:         "https://example.com/api/test",
			Method:      "GET",
			StatusCode:  200,
			ContentType: "application/json",
		})
	}

	if rb.Count() != 5 {
		t.Fatalf("expected count 5, got %d", rb.Count())
	}

	summaries, total := rb.List(FilterOptions{Method: "GET"})
	if total != 5 || len(summaries) != 5 {
		t.Errorf("expected 5 summaries, got %d (total %d)", len(summaries), total)
	}

	// Verify bookmark toggle
	firstID := summaries[0].ID
	bookmarked := rb.ToggleBookmark(firstID)
	if !bookmarked {
		t.Error("expected session to be bookmarked")
	}

	bmSummaries, bmTotal := rb.List(FilterOptions{Bookmarked: true})
	if bmTotal != 1 || len(bmSummaries) != 1 {
		t.Errorf("expected 1 bookmarked session, got %d", bmTotal)
	}
}

func TestHARAndCurlExport(t *testing.T) {
	reqHeaders := http.Header{}
	reqHeaders.Set("Authorization", "Bearer secret-token")
	reqHeaders.Set("Content-Type", "application/json")

	respHeaders := http.Header{}
	respHeaders.Set("Content-Type", "application/json")
	respHeaders.Set("X-Powered-By", "TrafficLens")

	session := &Session{
		ID:              "sess-123",
		Timestamp:       time.Now(),
		Method:          "POST",
		URL:             "https://api.example.com/v1/orders",
		Protocol:        "HTTP/1.1",
		RequestHeaders:  reqHeaders,
		RequestBodyStr:  `{"item":"book","qty":2}`,
		RequestSize:     24,
		StatusCode:      201,
		StatusText:      "Created",
		ResponseHeaders: respHeaders,
		ResponseBodyStr: `{"id":"ord-999","status":"confirmed"}`,
		ResponseSize:    38,
		ContentType:     "application/json",
		DurationMs:      125,
	}

	// Test cURL
	curlCmd := GenerateCurlCommand(session)
	if !strings.Contains(curlCmd, "curl -X POST 'https://api.example.com/v1/orders'") {
		t.Errorf("unexpected curl command: %s", curlCmd)
	}
	if !strings.Contains(curlCmd, "Bearer secret-token") {
		t.Errorf("curl missing auth header: %s", curlCmd)
	}
	if !strings.Contains(curlCmd, `{"item":"book","qty":2}`) {
		t.Errorf("curl missing post body: %s", curlCmd)
	}

	// Test HAR export
	harBytes, err := ExportToHAR([]*Session{session})
	if err != nil {
		t.Fatalf("ExportToHAR failed: %v", err)
	}

	var parsed HARExport
	if err := json.Unmarshal(harBytes, &parsed); err != nil {
		t.Fatalf("HAR JSON is invalid: %v", err)
	}
	if len(parsed.Log.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(parsed.Log.Entries))
	}
	if parsed.Log.Entries[0].Response.Status != 201 {
		t.Errorf("expected status 201, got %d", parsed.Log.Entries[0].Response.Status)
	}
}

func TestOpenAPIInference(t *testing.T) {
	session := &Session{
		ID:             "sess-openapi",
		Method:         "POST",
		URL:            "https://api.example.com/users",
		RequestBodyStr: `{"name":"Alice","age":30,"active":true}`,
		StatusCode:     200,
		StatusText:     "OK",
		ResponseBodyStr: `{"id":101,"name":"Alice","roles":["admin","editor"]}`,
		ContentType:    "application/json",
		Query:          map[string]string{"notify": "true"},
	}

	specBytes, err := GenerateOpenAPISpec([]*Session{session}, "Test API")
	if err != nil {
		t.Fatalf("GenerateOpenAPISpec failed: %v", err)
	}

	var spec map[string]interface{}
	if err := json.Unmarshal(specBytes, &spec); err != nil {
		t.Fatalf("OpenAPI spec is not valid JSON: %v", err)
	}

	paths := spec["paths"].(map[string]interface{})
	if _, ok := paths["/users"]; !ok {
		t.Fatalf("path /users missing in openapi spec")
	}
}

func TestDiffReport(t *testing.T) {
	s1 := &Session{
		ID:              "s1",
		URL:             "https://api.example.com/users/1",
		Method:          "GET",
		StatusCode:      200,
		ResponseHeaders: http.Header{"X-Version": []string{"v1"}},
		ResponseBodyStr: `{"name":"Alice","status":"active"}`,
		ResponseSize:    35,
	}

	s2 := &Session{
		ID:              "s2",
		URL:             "https://api.example.com/users/1",
		Method:          "GET",
		StatusCode:      200,
		ResponseHeaders: http.Header{"X-Version": []string{"v2"}, "X-New": []string{"true"}},
		ResponseBodyStr: `{"name":"Alice","status":"suspended","role":"guest"}`,
		ResponseSize:    52,
	}

	report := CompareSessions(s1, s2)
	if report.TotalChanges == 0 {
		t.Errorf("expected diff changes, got 0")
	}

	if !report.IsJSON {
		t.Errorf("expected IsJSON to be true")
	}

	// Verify header diff found added and modified headers
	foundNew := false
	foundVersion := false
	for _, h := range report.HeaderDiffs {
		if h.Name == "X-New" && h.Kind == DiffAdded {
			foundNew = true
		}
		if h.Name == "X-Version" && h.Kind == DiffModified {
			foundVersion = true
		}
	}
	if !foundNew || !foundVersion {
		t.Errorf("header diff incomplete: %v", report.HeaderDiffs)
	}

	// Verify body diff detected status modification and role addition
	foundStatusMod := false
	foundRoleAdd := false
	for _, b := range report.BodyDiffs {
		if b.Path == "status" && b.Kind == DiffModified {
			foundStatusMod = true
		}
		if b.Path == "role" && b.Kind == DiffAdded {
			foundRoleAdd = true
		}
	}
	if !foundStatusMod || !foundRoleAdd {
		t.Errorf("body diff incomplete: %v", report.BodyDiffs)
	}
}

func TestPostmanExport(t *testing.T) {
	reqHeaders := http.Header{}
	reqHeaders.Set("Authorization", "Bearer jwt-token-xyz")
	reqHeaders.Set("Accept", "application/json")

	session := &Session{
		ID:             "sess-postman",
		Method:         "GET",
		URL:            "https://api.github.com/repos/octocat/Hello-World/issues?state=open",
		Host:           "api.github.com",
		Path:           "/repos/octocat/Hello-World/issues",
		Protocol:       "HTTP/2.0",
		RequestHeaders: reqHeaders,
		Query:          map[string]string{"state": "open"},
		StatusCode:     200,
		StatusText:     "OK",
	}

	postmanBytes, err := ExportToPostman([]*Session{session}, "GitHub API Collection")
	if err != nil {
		t.Fatalf("ExportToPostman failed: %v", err)
	}

	var parsed PostmanCollection
	if err := json.Unmarshal(postmanBytes, &parsed); err != nil {
		t.Fatalf("invalid Postman JSON: %v", err)
	}

	if parsed.Info.Name != "GitHub API Collection" {
		t.Errorf("expected collection name 'GitHub API Collection', got %s", parsed.Info.Name)
	}
	if len(parsed.Item) != 1 {
		t.Fatalf("expected 1 folder (host), got %d", len(parsed.Item))
	}
	if parsed.Item[0].Name != "api.github.com" {
		t.Errorf("expected folder name 'api.github.com', got %s", parsed.Item[0].Name)
	}
	if len(parsed.Item[0].Item) != 1 {
		t.Fatalf("expected 1 request inside folder, got %d", len(parsed.Item[0].Item))
	}
	if parsed.Item[0].Item[0].Request.Method != "GET" {
		t.Errorf("expected GET method in Postman item")
	}
}

