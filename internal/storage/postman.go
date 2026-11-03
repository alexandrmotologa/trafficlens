package storage

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// PostmanCollection represents the root of a Postman Collection v2.1 document.
type PostmanCollection struct {
	Info PostmanInfo   `json:"info"`
	Item []PostmanItem `json:"item"`
}

type PostmanInfo struct {
	PostmanID string `json:"_postman_id"`
	Name      string `json:"name"`
	Schema    string `json:"schema"`
}

type PostmanItem struct {
	Name    string          `json:"name"`
	Item    []PostmanItem   `json:"item,omitempty"` // For folders
	Request *PostmanRequest `json:"request,omitempty"`
}

type PostmanRequest struct {
	Method string          `json:"method"`
	Header []PostmanHeader `json:"header"`
	URL    PostmanURL      `json:"url"`
	Body   *PostmanBody    `json:"body,omitempty"`
}

type PostmanHeader struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	Type  string `json:"type"`
}

type PostmanURL struct {
	Raw      string              `json:"raw"`
	Protocol string              `json:"protocol"`
	Host     []string            `json:"host"`
	Path     []string            `json:"path"`
	Query    []PostmanQueryParam `json:"query,omitempty"`
}

type PostmanQueryParam struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type PostmanBody struct {
	Mode    string                 `json:"mode"`
	Raw     string                 `json:"raw"`
	Options map[string]interface{} `json:"options,omitempty"`
}

// ExportToPostman creates a Postman Collection v2.1.0 document from captured sessions.
func ExportToPostman(sessions []*Session, collectionName string) ([]byte, error) {
	if collectionName == "" {
		collectionName = "TrafficLens Exported Collection"
	}

	// Group sessions by Host into folders
	folderMap := make(map[string][]PostmanItem)

	for _, s := range sessions {
		if s.Protocol == "WebSocket" || s.Method == "" {
			continue
		}

		u, err := url.Parse(s.URL)
		if err != nil {
			continue
		}

		headers := make([]PostmanHeader, 0)
		for k, values := range s.RequestHeaders {
			if strings.HasPrefix(k, ":") || strings.EqualFold(k, "Proxy-Connection") {
				continue
			}
			for _, v := range values {
				headers = append(headers, PostmanHeader{
					Key:   k,
					Value: v,
					Type:  "text",
				})
			}
		}

		queryParams := make([]PostmanQueryParam, 0)
		for k, v := range s.Query {
			queryParams = append(queryParams, PostmanQueryParam{
				Key:   k,
				Value: v,
			})
		}

		hostParts := strings.Split(u.Hostname(), ".")
		pathParts := make([]string, 0)
		for _, p := range strings.Split(u.Path, "/") {
			if p != "" {
				pathParts = append(pathParts, p)
			}
		}

		var body *PostmanBody
		bodyStr := s.RequestBodyStr
		if bodyStr == "" && len(s.RequestBody) > 0 {
			bodyStr = string(s.RequestBody)
		}
		if bodyStr != "" {
			body = &PostmanBody{
				Mode: "raw",
				Raw:  bodyStr,
				Options: map[string]interface{}{
					"raw": map[string]string{"language": "json"},
				},
			}
		}

		reqItem := PostmanItem{
			Name: fmt.Sprintf("%s %s", s.Method, u.Path),
			Request: &PostmanRequest{
				Method: s.Method,
				Header: headers,
				URL: PostmanURL{
					Raw:      s.URL,
					Protocol: u.Scheme,
					Host:     hostParts,
					Path:     pathParts,
					Query:    queryParams,
				},
				Body: body,
			},
		}

		folderMap[s.Host] = append(folderMap[s.Host], reqItem)
	}

	folders := make([]PostmanItem, 0, len(folderMap))
	for host, items := range folderMap {
		folders = append(folders, PostmanItem{
			Name: host,
			Item: items,
		})
	}

	collection := PostmanCollection{
		Info: PostmanInfo{
			PostmanID: fmt.Sprintf("tl-%d", time.Now().UnixNano()),
			Name:      collectionName,
			Schema:    "https://schema.getpostman.com/json/collection/v2.1.0/collection.json",
		},
		Item: folders,
	}

	return json.MarshalIndent(collection, "", "  ")
}
