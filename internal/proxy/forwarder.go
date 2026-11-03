package proxy

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/proxy"
)

// Forwarder manages upstream HTTP requests with connection pooling and decompression.
type Forwarder struct {
	transport *http.Transport
}

// NewForwarder initializes a Forwarder with optimal pooling settings and optional upstream proxy chaining.
func NewForwarder(insecureTLS bool, upstreamProxy string) (*Forwarder, error) {
	baseDialer := &net.Dialer{
		Timeout:   15 * time.Second,
		KeepAlive: 30 * time.Second,
	}

	tr := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           baseDialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          200,
		MaxIdleConnsPerHost:   50,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: insecureTLS,
		},
	}

	if upstreamProxy != "" {
		proxyURL, err := url.Parse(upstreamProxy)
		if err != nil {
			return nil, fmt.Errorf("invalid upstream proxy URL %q: %w", upstreamProxy, err)
		}

		switch strings.ToLower(proxyURL.Scheme) {
		case "http", "https":
			tr.Proxy = http.ProxyURL(proxyURL)

		case "socks5", "socks5h":
			socksDialer, err := proxy.FromURL(proxyURL, baseDialer)
			if err != nil {
				return nil, fmt.Errorf("failed to create SOCKS5 dialer: %w", err)
			}
			tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
				return socksDialer.Dial(network, addr)
			}

		default:
			return nil, fmt.Errorf("unsupported upstream proxy scheme: %s (expected http, https, or socks5)", proxyURL.Scheme)
		}
	}

	return &Forwarder{transport: tr}, nil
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
