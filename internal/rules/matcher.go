package rules

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

// CompilePattern compiles a URL pattern (glob or regex) into a *regexp.Regexp.
func CompilePattern(pattern string, isRegex bool) (*regexp.Regexp, error) {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" || pattern == "*" {
		return regexp.Compile(".*")
	}

	if isRegex {
		return regexp.Compile(pattern)
	}

	// Convert glob to regex
	var sb strings.Builder
	sb.WriteString("^")
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		switch c {
		case '*':
			sb.WriteString(".*")
		case '?':
			sb.WriteString(".")
		case '.', '+', '(', ')', '[', ']', '{', '}', '^', '$', '\\', '|':
			sb.WriteString("\\")
			sb.WriteByte(c)
		default:
			sb.WriteByte(c)
		}
	}
	sb.WriteString("$")

	return regexp.Compile(sb.String())
}

// Compile prepares a Rule by pre-compiling its regex matcher.
func (r *Rule) Compile() error {
	re, err := CompilePattern(r.Match.URLPattern, r.Match.IsRegex)
	if err != nil {
		return fmt.Errorf("invalid URL pattern %q: %w", r.Match.URLPattern, err)
	}
	r.Match.compiledPattern = re
	return nil
}

// Matches evaluates whether an HTTP request matches the rule criteria.
func (r *Rule) Matches(req *http.Request) bool {
	if !r.Enabled {
		return false
	}

	// Method check
	if r.Match.Method != "" && !strings.EqualFold(r.Match.Method, "ANY") {
		if !strings.EqualFold(req.Method, r.Match.Method) {
			return false
		}
	}

	// URL Pattern check
	if r.Match.compiledPattern != nil {
		reqURL := req.URL.String()
		// If req.URL is relative (common in reverse proxies), build full URL from Host
		if !strings.HasPrefix(reqURL, "http://") && !strings.HasPrefix(reqURL, "https://") {
			scheme := "http"
			if req.TLS != nil {
				scheme = "https"
			}
			reqURL = fmt.Sprintf("%s://%s%s", scheme, req.Host, reqURL)
		}

		if !r.Match.compiledPattern.MatchString(reqURL) {
			return false
		}
	}

	// Header checks
	for k, v := range r.Match.Headers {
		reqVal := req.Header.Get(k)
		if reqVal == "" {
			return false
		}
		if v != "" && !strings.Contains(strings.ToLower(reqVal), strings.ToLower(v)) {
			return false
		}
	}

	return true
}
