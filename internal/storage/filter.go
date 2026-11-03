package storage

import (
	"strconv"
	"strings"
)

// FilterOptions defines search and filter parameters for session queries.
type FilterOptions struct {
	Query       string `json:"query"`       // Free text search in URL, headers, bodies
	Method      string `json:"method"`      // Filter by HTTP method (GET, POST, etc.)
	Status      string `json:"status"`      // Filter by status category ("2xx", "4xx", "5xx", or exact "404")
	Protocol    string `json:"protocol"`    // Filter by protocol ("http", "ws", "grpc", "sse")
	ContentType string `json:"contentType"` // Filter by mime type ("json", "html", "image", "text")
	Bookmarked  bool   `json:"bookmarked"`  // Only bookmarked sessions
	Limit       int    `json:"limit"`       // Pagination limit (default 100, max 1000)
	Offset      int    `json:"offset"`      // Pagination offset
}

// Matches returns true if the session satisfies the filter criteria.
func (f *FilterOptions) Matches(s *Session) bool {
	if f == nil {
		return true
	}

	if f.Bookmarked && !s.Bookmarked {
		return false
	}

	if f.Method != "" && !strings.EqualFold(s.Method, f.Method) && f.Method != "ALL" {
		return false
	}

	if f.Protocol != "" && f.Protocol != "ALL" {
		pLower := strings.ToLower(f.Protocol)
		sProto := strings.ToLower(s.Protocol)
		if !strings.Contains(sProto, pLower) {
			return false
		}
	}

	if f.Status != "" && f.Status != "ALL" {
		if !matchStatus(s.StatusCode, f.Status) {
			return false
		}
	}

	if f.ContentType != "" && f.ContentType != "ALL" {
		cLower := strings.ToLower(f.ContentType)
		sContent := strings.ToLower(s.ContentType)
		if !strings.Contains(sContent, cLower) {
			return false
		}
	}

	if f.Query != "" {
		q := strings.ToLower(f.Query)
		if strings.Contains(strings.ToLower(s.URL), q) {
			return true
		}
		if strings.Contains(strings.ToLower(s.Host), q) {
			return true
		}
		if strings.Contains(strings.ToLower(s.Path), q) {
			return true
		}
		if strings.Contains(strings.ToLower(s.StatusText), q) {
			return true
		}
		if strings.Contains(strings.ToLower(s.RequestBodyStr), q) {
			return true
		}
		if strings.Contains(strings.ToLower(s.ResponseBodyStr), q) {
			return true
		}
		return false
	}

	return true
}

func matchStatus(code int, pattern string) bool {
	pattern = strings.TrimSpace(strings.ToLower(pattern))
	if pattern == "" || pattern == "all" {
		return true
	}

	// Range matches like "2xx", "3xx", "4xx", "5xx"
	if strings.HasSuffix(pattern, "xx") && len(pattern) == 3 {
		prefix := pattern[0]
		codeStr := strconv.Itoa(code)
		return len(codeStr) == 3 && codeStr[0] == prefix
	}

	// Exact code match
	if exact, err := strconv.Atoi(pattern); err == nil {
		return code == exact
	}

	return false
}
