package storage

import (
	"net/http"
	"time"
)

// TimingInfo tracks duration of various network phases.
type TimingInfo struct {
	Blocked   int64 `json:"blocked"`   // Time spent waiting before request started (ms)
	DNS       int64 `json:"dns"`       // DNS lookup duration (ms)
	Connect   int64 `json:"connect"`   // TCP connection duration (ms)
	SSL       int64 `json:"ssl"`       // TLS handshake duration (ms)
	Send      int64 `json:"send"`      // Time spent sending HTTP request (ms)
	Wait      int64 `json:"wait"`      // Time spent waiting for initial response / TTFB (ms)
	Receive   int64 `json:"receive"`   // Time spent reading response body (ms)
	Total     int64 `json:"total"`     // Total round-trip time (ms)
}

// WebSocketFrame represents a single bidirectional WebSocket frame.
type WebSocketFrame struct {
	Index       int       `json:"index"`
	Timestamp   time.Time `json:"timestamp"`
	Direction   string    `json:"direction"` // "outbound" (client->server) or "inbound" (server->client)
	Opcode      int       `json:"opcode"`
	OpcodeName  string    `json:"opcodeName"` // "Text", "Binary", "Close", "Ping", "Pong"
	PayloadText string    `json:"payloadText"`
	Length      int       `json:"length"`
	IsBinary    bool      `json:"isBinary"`
}

// SSEEvent represents a single Server-Sent Event item.
type SSEEvent struct {
	Index     int       `json:"index"`
	Timestamp time.Time `json:"timestamp"`
	Event     string    `json:"event"`
	Data      string    `json:"data"`
	ID        string    `json:"id"`
	Retry     int       `json:"retry"`
}

// GRPCWebFrame represents a single frame in a gRPC-Web stream.
type GRPCWebFrame struct {
	Index       int         `json:"index"`
	Timestamp   time.Time   `json:"timestamp"`
	IsTrailer   bool        `json:"isTrailer"`
	Length      uint32      `json:"length"`
	PayloadText string      `json:"payloadText"`
	Trailers    http.Header `json:"trailers,omitempty"`
}

// Session represents an intercepted HTTP, HTTPS, WebSocket, or gRPC-Web exchange.
type Session struct {
	ID              string            `json:"id"`
	Index           int               `json:"index"`
	Timestamp       time.Time         `json:"timestamp"`
	Method          string            `json:"method"`
	URL             string            `json:"url"`
	Scheme          string            `json:"scheme"` // "http", "https", "ws", "wss"
	Host            string            `json:"host"`
	Path            string            `json:"path"`
	Query           map[string]string `json:"query"`
	Protocol        string            `json:"protocol"` // "HTTP/1.1", "HTTP/2.0", "WebSocket", "gRPC-Web", "SSE"
	ClientIP        string            `json:"clientIP"`
	RemoteIP        string            `json:"remoteIP"`
	TLSVersion      string            `json:"tlsVersion,omitempty"`
	TLSCipher       string            `json:"tlsCipher,omitempty"`
	RequestHeaders  http.Header       `json:"requestHeaders"`
	RequestBody     []byte            `json:"-"` // Not serialized in summary list
	RequestBodyStr  string            `json:"requestBody,omitempty"`
	RequestSize     int64             `json:"requestSize"`
	StatusCode      int               `json:"statusCode"`
	StatusText      string            `json:"statusText"`
	ResponseHeaders http.Header       `json:"responseHeaders"`
	ResponseBody    []byte            `json:"-"` // Not serialized in summary list
	ResponseBodyStr string            `json:"responseBody,omitempty"`
	ResponseSize    int64             `json:"responseSize"`
	ContentType     string            `json:"contentType"`
	DurationMs      int64             `json:"durationMs"`
	Timings         TimingInfo        `json:"timings"`
	WebSocketFrames []WebSocketFrame  `json:"webSocketFrames,omitempty"`
	SSEEvents       []SSEEvent        `json:"sseEvents,omitempty"`
	GRPCWebFrames   []GRPCWebFrame    `json:"grpcWebFrames,omitempty"`
	Error           string            `json:"error,omitempty"`
	Modified        bool              `json:"modified"`
	Bookmarked      bool              `json:"bookmarked"`
	IsStreaming     bool              `json:"isStreaming"`
}

// SessionSummary provides lightweight metadata for list rendering in UI.
type SessionSummary struct {
	ID           string    `json:"id"`
	Index        int       `json:"index"`
	Timestamp    time.Time `json:"timestamp"`
	Method       string    `json:"method"`
	URL          string    `json:"url"`
	Scheme       string    `json:"scheme"`
	Host         string    `json:"host"`
	Path         string    `json:"path"`
	Protocol     string    `json:"protocol"`
	StatusCode   int       `json:"statusCode"`
	StatusText   string    `json:"statusText"`
	ContentType  string    `json:"contentType"`
	RequestSize  int64     `json:"requestSize"`
	ResponseSize int64     `json:"responseSize"`
	DurationMs   int64     `json:"durationMs"`
	Error        string    `json:"error,omitempty"`
	Modified     bool      `json:"modified"`
	Bookmarked   bool      `json:"bookmarked"`
	IsStreaming  bool      `json:"isStreaming"`
}

// ToSummary converts a full Session to a lightweight SessionSummary.
func (s *Session) ToSummary() *SessionSummary {
	return &SessionSummary{
		ID:           s.ID,
		Index:        s.Index,
		Timestamp:    s.Timestamp,
		Method:       s.Method,
		URL:          s.URL,
		Scheme:       s.Scheme,
		Host:         s.Host,
		Path:         s.Path,
		Protocol:     s.Protocol,
		StatusCode:   s.StatusCode,
		StatusText:   s.StatusText,
		ContentType:  s.ContentType,
		RequestSize:  s.RequestSize,
		ResponseSize: s.ResponseSize,
		DurationMs:   s.DurationMs,
		Error:        s.Error,
		Modified:     s.Modified,
		Bookmarked:   s.Bookmarked,
		IsStreaming:  s.IsStreaming,
	}
}
