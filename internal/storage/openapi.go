package storage

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// GenerateOpenAPISpec infers an OpenAPI 3.0 specification from captured sessions.
func GenerateOpenAPISpec(sessions []*Session, title string) ([]byte, error) {
	if title == "" {
		title = "TrafficLens Inferred API"
	}

	doc := map[string]interface{}{
		"openapi": "3.0.0",
		"info": map[string]interface{}{
			"title":       title,
			"version":     "1.0.0",
			"description": "Auto-generated OpenAPI 3.0 specification inferred from TrafficLens network captures.",
		},
		"paths": make(map[string]interface{}),
	}

	paths := doc["paths"].(map[string]interface{})

	for _, s := range sessions {
		// Only consider HTTP/HTTPS REST sessions
		if s.Protocol == "WebSocket" || s.Method == "" {
			continue
		}

		u, err := url.Parse(s.URL)
		if err != nil {
			continue
		}

		cleanPath := u.Path
		if cleanPath == "" {
			cleanPath = "/"
		}

		var pathItem map[string]interface{}
		if existing, ok := paths[cleanPath]; ok {
			pathItem = existing.(map[string]interface{})
		} else {
			pathItem = make(map[string]interface{})
			paths[cleanPath] = pathItem
		}

		method := strings.ToLower(s.Method)
		op := map[string]interface{}{
			"summary":     fmt.Sprintf("%s %s", s.Method, cleanPath),
			"operationId": fmt.Sprintf("%s_%s", method, sanitizeOpID(cleanPath)),
			"parameters":  extractParameters(s),
			"responses":   extractResponses(s),
		}

		if len(s.RequestBody) > 0 || s.RequestBodyStr != "" {
			op["requestBody"] = extractRequestBody(s)
		}

		pathItem[method] = op
	}

	return json.MarshalIndent(doc, "", "  ")
}

func sanitizeOpID(path string) string {
	clean := strings.ReplaceAll(path, "/", "_")
	clean = strings.ReplaceAll(clean, "-", "_")
	clean = strings.Trim(clean, "_")
	if clean == "" {
		return "root"
	}
	return clean
}

func extractParameters(s *Session) []map[string]interface{} {
	params := make([]map[string]interface{}, 0)

	for k := range s.Query {
		params = append(params, map[string]interface{}{
			"name":        k,
			"in":          "query",
			"required":    false,
			"schema":      map[string]interface{}{"type": "string"},
			"description": fmt.Sprintf("Query parameter %s", k),
		})
	}

	return params
}

func extractResponses(s *Session) map[string]interface{} {
	statusCode := fmt.Sprintf("%d", s.StatusCode)
	if s.StatusCode == 0 {
		statusCode = "200"
	}

	respObj := map[string]interface{}{
		"description": s.StatusText,
	}

	bodyText := s.ResponseBodyStr
	if bodyText == "" && len(s.ResponseBody) > 0 {
		bodyText = string(s.ResponseBody)
	}

	if bodyText != "" {
		contentType := s.ContentType
		if contentType == "" {
			contentType = "application/json"
		}
		if idx := strings.Index(contentType, ";"); idx > 0 {
			contentType = strings.TrimSpace(contentType[:idx])
		}

		schema := inferSchema(bodyText)
		respObj["content"] = map[string]interface{}{
			contentType: map[string]interface{}{
				"schema": schema,
			},
		}
	}

	return map[string]interface{}{
		statusCode: respObj,
	}
}

func extractRequestBody(s *Session) map[string]interface{} {
	bodyText := s.RequestBodyStr
	if bodyText == "" && len(s.RequestBody) > 0 {
		bodyText = string(s.RequestBody)
	}

	contentType := s.RequestHeaders.Get("Content-Type")
	if contentType == "" {
		contentType = "application/json"
	}
	if idx := strings.Index(contentType, ";"); idx > 0 {
		contentType = strings.TrimSpace(contentType[:idx])
	}

	return map[string]interface{}{
		"required": true,
		"content": map[string]interface{}{
			contentType: map[string]interface{}{
				"schema": inferSchema(bodyText),
			},
		},
	}
}

func inferSchema(text string) map[string]interface{} {
	text = strings.TrimSpace(text)
	if text == "" {
		return map[string]interface{}{"type": "string"}
	}

	var raw interface{}
	if err := json.Unmarshal([]byte(text), &raw); err != nil {
		return map[string]interface{}{"type": "string"}
	}

	return buildSchema(raw)
}

func buildSchema(val interface{}) map[string]interface{} {
	if val == nil {
		return map[string]interface{}{"nullable": true}
	}

	switch v := val.(type) {
	case bool:
		return map[string]interface{}{"type": "boolean"}
	case float64:
		return map[string]interface{}{"type": "number"}
	case string:
		return map[string]interface{}{"type": "string"}
	case []interface{}:
		itemSchema := map[string]interface{}{"type": "string"}
		if len(v) > 0 {
			itemSchema = buildSchema(v[0])
		}
		return map[string]interface{}{
			"type":  "array",
			"items": itemSchema,
		}
	case map[string]interface{}:
		props := make(map[string]interface{})
		for k, propVal := range v {
			props[k] = buildSchema(propVal)
		}
		return map[string]interface{}{
			"type":       "object",
			"properties": props,
		}
	default:
		return map[string]interface{}{"type": "string"}
	}
}
