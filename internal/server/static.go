package server

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed all:dist
var WebDistFS embed.FS

// StaticServer serves the embedded React 19 single-page application with SPA fallback.
type StaticServer struct {
	fileServer http.Handler
	fs         fs.FS
}

// NewStaticServer initializes a static asset server backed by embedded files.
func NewStaticServer() *StaticServer {
	sub, err := fs.Sub(WebDistFS, "dist")
	if err != nil {
		// Fallback to root if sub fails
		sub = WebDistFS
	}

	return &StaticServer{
		fileServer: http.FileServer(http.FS(sub)),
		fs:         sub,
	}
}

// ServeHTTP serves static assets or falls back to index.html for SPA routes.
func (s *StaticServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" {
		path = "index.html"
	}

	// Check if file exists in embedded filesystem
	f, err := s.fs.Open(path)
	if err != nil {
		// File does not exist, serve index.html for SPA routing
		r.URL.Path = "/"
		s.fileServer.ServeHTTP(w, r)
		return
	}
	_ = f.Close()

	s.fileServer.ServeHTTP(w, r)
}
