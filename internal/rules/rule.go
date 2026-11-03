package rules

import (
	"regexp"
	"time"
)

// RuleMatch defines conditions for intercepting requests.
type RuleMatch struct {
	URLPattern      string            `json:"urlPattern"` // e.g. "*://api.example.com/v1/*" or regex
	Method          string            `json:"method"`     // GET, POST, or "" for ANY
	Headers         map[string]string `json:"headers"`    // Header key-value matching
	IsRegex         bool              `json:"isRegex"`
	compiledPattern *regexp.Regexp    `json:"-"`
}

// RuleAction defines modifications or constraints to apply to matching traffic.
type RuleAction struct {
	OverrideStatus int               `json:"overrideStatus,omitempty"` // e.g. 500, 404, 403
	OverrideBody   string            `json:"overrideBody,omitempty"`   // Custom response body (JSON/text)
	SetHeaders     map[string]string `json:"setHeaders,omitempty"`     // Headers to inject or overwrite
	RemoveHeaders  []string          `json:"removeHeaders,omitempty"`  // Headers to delete
	DelayMs        int               `json:"delayMs,omitempty"`        // Simulated latency in milliseconds
	RateLimitKbps  int               `json:"rateLimitKbps,omitempty"`  // Simulated bandwidth cap (KB/s)
	IsBreakpoint   bool              `json:"isBreakpoint,omitempty"`   // Pause for manual editing in Web UI
	MapLocalPath   string            `json:"mapLocalPath,omitempty"`   // Local file path to serve directly
	MapRemoteURL   string            `json:"mapRemoteURL,omitempty"`   // Redirect request to different target origin
	SSLPassthrough bool              `json:"sslPassthrough,omitempty"` // Tunnel raw TLS without MITM decryption
}

// Rule is a single mocking, rewriting, or throttling rule.
type Rule struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Enabled   bool       `json:"enabled"`
	Match     RuleMatch  `json:"match"`
	Action    RuleAction `json:"action"`
	CreatedAt time.Time  `json:"createdAt"`
}

// BreakpointModification contains developer edits made in the Web UI for a paused request.
type BreakpointModification struct {
	Action         string            `json:"action"` // "resume" or "drop"
	OverrideStatus int               `json:"overrideStatus,omitempty"`
	OverrideBody   string            `json:"overrideBody,omitempty"`
	Headers        map[string]string `json:"headers,omitempty"`
}
