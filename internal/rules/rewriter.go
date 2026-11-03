package rules

import (
	"fmt"
	"net/http"
	"strconv"
)

// ModifiedResponse holds the result of applying rule actions on a response.
type ModifiedResponse struct {
	StatusCode int
	StatusText string
	Headers    http.Header
	Body       []byte
	Modified   bool
}

// ApplyResponseRule applies rule modifications to status, headers, and body.
func ApplyResponseRule(action *RuleAction, originalStatus int, originalHeaders http.Header, originalBody []byte) *ModifiedResponse {
	if action == nil {
		return &ModifiedResponse{
			StatusCode: originalStatus,
			StatusText: http.StatusText(originalStatus),
			Headers:    originalHeaders.Clone(),
			Body:       originalBody,
			Modified:   false,
		}
	}

	res := &ModifiedResponse{
		StatusCode: originalStatus,
		StatusText: http.StatusText(originalStatus),
		Headers:    originalHeaders.Clone(),
		Body:       originalBody,
		Modified:   false,
	}

	// Status Override
	if action.OverrideStatus > 0 && action.OverrideStatus != originalStatus {
		res.StatusCode = action.OverrideStatus
		res.StatusText = http.StatusText(action.OverrideStatus)
		if res.StatusText == "" {
			res.StatusText = fmt.Sprintf("HTTP %d", action.OverrideStatus)
		}
		res.Modified = true
	}

	// Body Override
	if action.OverrideBody != "" {
		res.Body = []byte(action.OverrideBody)
		res.Headers.Set("Content-Length", strconv.Itoa(len(res.Body)))
		res.Modified = true
	}

	// Set Headers
	for k, v := range action.SetHeaders {
		res.Headers.Set(k, v)
		res.Modified = true
	}

	// Remove Headers
	for _, k := range action.RemoveHeaders {
		res.Headers.Del(k)
		res.Modified = true
	}

	return res
}
