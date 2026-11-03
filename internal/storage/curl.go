package storage

import (
	"fmt"
	"strings"
)

// GenerateCurlCommand produces a copyable cURL CLI command from a Session.
func GenerateCurlCommand(s *Session) string {
	if s == nil {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("curl")

	// Method
	if s.Method != "GET" && s.Method != "" {
		sb.WriteString(fmt.Sprintf(" -X %s", s.Method))
	}

	// URL
	sb.WriteString(fmt.Sprintf(" '%s'", escapeSingleQuotes(s.URL)))

	// Headers
	for k, values := range s.RequestHeaders {
		// Filter out pseudo headers or proxy specific headers
		if strings.HasPrefix(k, ":") || strings.EqualFold(k, "Proxy-Connection") {
			continue
		}
		for _, v := range values {
			sb.WriteString(fmt.Sprintf(" \\\n  -H '%s: %s'", k, escapeSingleQuotes(v)))
		}
	}

	// Body
	body := s.RequestBodyStr
	if body == "" && len(s.RequestBody) > 0 {
		body = string(s.RequestBody)
	}

	if body != "" {
		sb.WriteString(fmt.Sprintf(" \\\n  --data-raw '%s'", escapeSingleQuotes(body)))
	}

	sb.WriteString(" \\\n  --compressed")

	return sb.String()
}

func escapeSingleQuotes(s string) string {
	return strings.ReplaceAll(s, "'", "'\\''")
}
