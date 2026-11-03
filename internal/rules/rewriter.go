package rules

import (
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ModifiedResponse holds the result of applying rule actions on a response.
type ModifiedResponse struct {
	StatusCode int
	StatusText string
	Headers    http.Header
	Body       []byte
	Modified   bool
}

// LoadLocalFile reads a local file and returns its content with detected MIME content type.
func LoadLocalFile(filePath string) ([]byte, string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, "", fmt.Errorf("failed to read local file %q: %w", filePath, err)
	}

	ext := filepath.Ext(filePath)
	contentType := mime.TypeByExtension(ext)
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}

	return data, contentType, nil
}

// RewriteRemoteURL computes the target URL when Map Remote is configured.
func RewriteRemoteURL(origURLStr, remoteBaseStr string) (string, error) {
	origURL, err := url.Parse(origURLStr)
	if err != nil {
		return origURLStr, err
	}

	remoteBase, err := url.Parse(remoteBaseStr)
	if err != nil {
		return origURLStr, err
	}

	rewritten := *origURL
	rewritten.Scheme = remoteBase.Scheme
	rewritten.Host = remoteBase.Host

	// If remoteBase specifies a path, prepend or replace it
	if remoteBase.Path != "" && remoteBase.Path != "/" {
		rewritten.Path = strings.TrimSuffix(remoteBase.Path, "/") + "/" + strings.TrimPrefix(origURL.Path, "/")
	}

	return rewritten.String(), nil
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
