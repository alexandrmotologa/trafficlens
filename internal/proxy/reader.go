package proxy

import (
	"bufio"
	"io"
	"net/http"
)

// DecryptedHTTPReader parses sequential HTTP requests from a decrypted connection.
type DecryptedHTTPReader struct {
	br *bufio.Reader
}

// NewDecryptedHTTPReader wraps an io.Reader in a buffered HTTP request parser.
func NewDecryptedHTTPReader(r io.Reader) *DecryptedHTTPReader {
	return &DecryptedHTTPReader{
		br: bufio.NewReader(r),
	}
}

// ReadRequest reads and parses the next HTTP request from the underlying stream.
func (r *DecryptedHTTPReader) ReadRequest() (*http.Request, error) {
	return http.ReadRequest(r.br)
}
