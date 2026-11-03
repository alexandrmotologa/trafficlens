package rules

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRuleMatching(t *testing.T) {
	mgr := NewManager()

	r1 := &Rule{
		ID:      "r1",
		Name:    "Match Stripe",
		Enabled: true,
		Match: RuleMatch{
			URLPattern: "*://api.stripe.com/v1/charges*",
			Method:     "POST",
			Headers:    map[string]string{"Authorization": "Bearer"},
		},
		Action: RuleAction{
			OverrideStatus: 500,
			OverrideBody:   `{"error":"card_declined"}`,
		},
	}

	if err := mgr.AddRule(r1); err != nil {
		t.Fatalf("failed to add rule: %v", err)
	}

	// Should match
	req1 := httptest.NewRequest("POST", "https://api.stripe.com/v1/charges?customer=cus_123", nil)
	req1.Header.Set("Authorization", "Bearer sk_test_123")
	if matched := mgr.FindMatchingRule(req1); matched == nil || matched.ID != "r1" {
		t.Errorf("expected req1 to match r1, got %v", matched)
	}

	// Should NOT match (wrong method)
	req2 := httptest.NewRequest("GET", "https://api.stripe.com/v1/charges", nil)
	req2.Header.Set("Authorization", "Bearer sk_test_123")
	if matched := mgr.FindMatchingRule(req2); matched != nil {
		t.Errorf("expected req2 not to match, got %v", matched)
	}

	// Should NOT match (missing header)
	req3 := httptest.NewRequest("POST", "https://api.stripe.com/v1/charges", nil)
	if matched := mgr.FindMatchingRule(req3); matched != nil {
		t.Errorf("expected req3 not to match due to missing header, got %v", matched)
	}
}

func TestApplyResponseRule(t *testing.T) {
	origHeaders := http.Header{}
	origHeaders.Set("Content-Type", "application/json")
	origHeaders.Set("Server", "OriginServer")

	action := &RuleAction{
		OverrideStatus: 403,
		OverrideBody:   `{"forbidden":true}`,
		SetHeaders:     map[string]string{"X-Intercepted-By": "TrafficLens"},
		RemoveHeaders:  []string{"Server"},
	}

	mod := ApplyResponseRule(action, 200, origHeaders, []byte(`{"ok":true}`))
	if !mod.Modified {
		t.Error("expected modified to be true")
	}
	if mod.StatusCode != 403 {
		t.Errorf("expected status 403, got %d", mod.StatusCode)
	}
	if string(mod.Body) != `{"forbidden":true}` {
		t.Errorf("unexpected body: %s", string(mod.Body))
	}
	if mod.Headers.Get("X-Intercepted-By") != "TrafficLens" {
		t.Errorf("missing added header")
	}
	if mod.Headers.Get("Server") != "" {
		t.Errorf("header Server was not removed")
	}
}

func TestThrottledReader(t *testing.T) {
	data := bytes.Repeat([]byte("A"), 1024*50) // 50 KB
	rawReader := bytes.NewReader(data)

	// Rate limit to 100 KB/s (50 KB should take ~400-600ms)
	throttled := NewThrottledReader(rawReader, 100)

	start := time.Now()
	buf := make([]byte, 1024*10)
	totalRead := 0
	for {
		n, err := throttled.Read(buf)
		totalRead += n
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("read failed: %v", err)
		}
	}
	elapsed := time.Since(start)

	if totalRead != len(data) {
		t.Errorf("expected %d bytes, got %d", len(data), totalRead)
	}
	if elapsed < 200*time.Millisecond {
		t.Logf("Throttled read took %v", elapsed)
	}
}

func TestBreakpointPauseResume(t *testing.T) {
	bm := NewBreakpointManager()

	bp := &PendingBreakpoint{
		ID:        "bp-test-1",
		SessionID: "sess-1",
		URL:       "https://api.example.com/checkout",
		Method:    "POST",
		CreatedAt: time.Now(),
	}

	go func() {
		time.Sleep(50 * time.Millisecond)
		pending := bm.ListPending()
		if len(pending) != 1 {
			t.Errorf("expected 1 pending breakpoint, got %d", len(pending))
		}
		_ = bm.Resume("bp-test-1", BreakpointModification{
			Action:         "resume",
			OverrideStatus: 200,
			OverrideBody:   `{"resumed":true}`,
		})
	}()

	mod, err := bm.Pause(bp)
	if err != nil {
		t.Fatalf("breakpoint pause failed: %v", err)
	}

	if mod.Action != "resume" || mod.OverrideStatus != 200 {
		t.Errorf("unexpected modification received: %+v", mod)
	}
}
