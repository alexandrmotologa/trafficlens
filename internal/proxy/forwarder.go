package proxy

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// Forwarder manages upstream HTTP requests with connection pooling and decompression.
type Forwarder struct {
	transport *http.Transport
}

// NewForwarder initializes a Forwarder with optimal pooling settings.
func NewForwarder(insecureTLS bool) *Forwarder {
	return &Forwarder{
		transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout:   15 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          200,
			MaxIdleConnsPerHost:   50,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: insecureTLS,
			},
		},
	}
}

// RoundTrip executes an upstream HTTP request and records latency metrics.
func (f *Forwarder) RoundTrip(req *http.Request) (*http.Response, time.Duration, error) {
	start := time.Now()
	resp, err := f.transport.RoundTrip(req)
	duration := time.Since(start)
	return resp, duration, err
}

// DecompressBody decodes compressed payload bytes based on Content-Encoding header.
func DecompressBody(raw []byte, encoding string) ([]byte, error) {
	encoding = strings.ToLower(strings.TrimSpace(encoding))
	switch encoding {
	case "gzip":
		r, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			return raw, err
		}
		defer r.Close()
		return io.ReadAll(r)

	case "deflate":
		r := flate.NewReader(bytes.NewReader(raw))
		defer r.Close()
		return io.ReadAll(r)

	default:
		return raw, nil
	}
}
