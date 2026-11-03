package storage

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// HARExport represents the root of a HAR 1.2 document.
type HARExport struct {
	Log HARLog `json:"log"`
}

type HARLog struct {
	Version string     `json:"version"`
	Creator HARCreator `json:"creator"`
	Pages   []HARPage  `json:"pages"`
	Entries []HAREntry `json:"entries"`
}

type HARCreator struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type HARPage struct {
	StartedDateTime string          `json:"startedDateTime"`
	ID              string          `json:"id"`
	Title           string          `json:"title"`
	PageTimings     map[string]int64 `json:"pageTimings"`
}

type HAREntry struct {
	StartedDateTime string      `json:"startedDateTime"`
	Time            int64       `json:"time"`
	Request         HARRequest  `json:"request"`
	Response        HARResponse `json:"response"`
	Cache           struct{}    `json:"cache"`
	Timings         HARTimings  `json:"timings"`
	ServerIPAddress string      `json:"serverIPAddress,omitempty"`
	Connection      string      `json:"connection,omitempty"`
}

type HARHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type HARQueryParam struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type HARCookie struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type HARPostData struct {
	MimeType string `json:"mimeType"`
	Text     string `json:"text"`
}

type HARContent struct {
	Size     int64  `json:"size"`
	MimeType string `json:"mimeType"`
	Text     string `json:"text,omitempty"`
}

type HARRequest struct {
	Method      string          `json:"method"`
	URL         string          `json:"url"`
	HTTPVersion string          `json:"httpVersion"`
	Headers     []HARHeader     `json:"headers"`
	QueryString []HARQueryParam `json:"queryString"`
	Cookies     []HARCookie     `json:"cookies"`
	HeadersSize int64           `json:"headersSize"`
	BodySize    int64           `json:"bodySize"`
	PostData    *HARPostData    `json:"postData,omitempty"`
}

type HARResponse struct {
	Status      int         `json:"status"`
	StatusText  string      `json:"statusText"`
	HTTPVersion string      `json:"httpVersion"`
	Headers     []HARHeader `json:"headers"`
	Cookies     []HARCookie `json:"cookies"`
	Content     HARContent  `json:"content"`
	RedirectURL string      `json:"redirectURL"`
	HeadersSize int64       `json:"headersSize"`
	BodySize    int64       `json:"bodySize"`
}

type HARTimings struct {
	Blocked int64 `json:"blocked"`
	DNS     int64 `json:"dns"`
	Connect int64 `json:"connect"`
	SSL     int64 `json:"ssl"`
	Send    int64 `json:"send"`
	Wait    int64 `json:"wait"`
	Receive int64 `json:"receive"`
}

// ExportToHAR formats a slice of Sessions into a valid HAR 1.2 JSON document.
func ExportToHAR(sessions []*Session) ([]byte, error) {
	entries := make([]HAREntry, 0, len(sessions))

	for _, s := range sessions {
		reqHeaders := convertHeaders(s.RequestHeaders)
		respHeaders := convertHeaders(s.ResponseHeaders)
		reqCookies := extractCookies(s.RequestHeaders)
		respCookies := extractCookies(s.ResponseHeaders)

		queryParams := make([]HARQueryParam, 0, len(s.Query))
		for k, v := range s.Query {
			queryParams = append(queryParams, HARQueryParam{Name: k, Value: v})
		}

		var postData *HARPostData
		if len(s.RequestBody) > 0 || s.RequestBodyStr != "" {
			bodyText := s.RequestBodyStr
			if bodyText == "" && len(s.RequestBody) > 0 {
				bodyText = string(s.RequestBody)
			}
			postData = &HARPostData{
				MimeType: s.RequestHeaders.Get("Content-Type"),
				Text:     bodyText,
			}
		}

		respText := s.ResponseBodyStr
		if respText == "" && len(s.ResponseBody) > 0 {
			respText = string(s.ResponseBody)
		}

		entry := HAREntry{
			StartedDateTime: s.Timestamp.Format(time.RFC3339Nano),
			Time:            s.DurationMs,
			ServerIPAddress: s.RemoteIP,
			Request: HARRequest{
				Method:      s.Method,
				URL:         s.URL,
				HTTPVersion: s.Protocol,
				Headers:     reqHeaders,
				QueryString: queryParams,
				Cookies:     reqCookies,
				HeadersSize: -1,
				BodySize:    s.RequestSize,
				PostData:    postData,
			},
			Response: HARResponse{
				Status:      s.StatusCode,
				StatusText:  s.StatusText,
				HTTPVersion: s.Protocol,
				Headers:     respHeaders,
				Cookies:     respCookies,
				Content: HARContent{
					Size:     s.ResponseSize,
					MimeType: s.ContentType,
					Text:     respText,
				},
				RedirectURL: s.ResponseHeaders.Get("Location"),
				HeadersSize: -1,
				BodySize:    s.ResponseSize,
			},
			Timings: HARTimings{
				Blocked: s.Timings.Blocked,
				DNS:     s.Timings.DNS,
				Connect: s.Timings.Connect,
				SSL:     s.Timings.SSL,
				Send:    s.Timings.Send,
				Wait:    s.Timings.Wait,
				Receive: s.Timings.Receive,
			},
		}

		entries = append(entries, entry)
	}

	har := HARExport{
		Log: HARLog{
			Version: "1.2",
			Creator: HARCreator{
				Name:    "TrafficLens",
				Version: "1.0.0",
			},
			Pages:   []HARPage{},
			Entries: entries,
		},
	}

	return json.MarshalIndent(har, "", "  ")
}

func convertHeaders(h http.Header) []HARHeader {
	list := make([]HARHeader, 0, len(h))
	for k, values := range h {
		for _, v := range values {
			list = append(list, HARHeader{Name: k, Value: v})
		}
	}
	return list
}

func extractCookies(h http.Header) []HARCookie {
	cookies := make([]HARCookie, 0)
	for _, cookieStr := range h["Cookie"] {
		parts := strings.Split(cookieStr, ";")
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if idx := strings.Index(part, "="); idx > 0 {
				cookies = append(cookies, HARCookie{
					Name:  part[:idx],
					Value: part[idx+1:],
				})
			}
		}
	}
	return cookies
}
