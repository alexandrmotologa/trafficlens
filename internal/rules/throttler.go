package rules

import (
	"context"
	"io"
	"time"
)

// ApplyDelay pauses execution for the configured delay duration.
func ApplyDelay(ctx context.Context, delayMs int) {
	if delayMs <= 0 {
		return
	}
	timer := time.NewTimer(time.Duration(delayMs) * time.Millisecond)
	defer timer.Stop()

	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}

// ThrottledReader restricts the read rate to a specified kilobytes per second.
type ThrottledReader struct {
	reader        io.Reader
	bytesPerSec   int64
	startTime     time.Time
	bytesRead     int64
}

// NewThrottledReader wraps an io.Reader with a rate limiter in KB/s.
func NewThrottledReader(r io.Reader, kbps int) io.Reader {
	if kbps <= 0 {
		return r
	}
	return &ThrottledReader{
		reader:      r,
		bytesPerSec: int64(kbps) * 1024,
		startTime:   time.Now(),
	}
}

func (tr *ThrottledReader) Read(p []byte) (int, error) {
	n, err := tr.reader.Read(p)
	if n <= 0 {
		return n, err
	}

	tr.bytesRead += int64(n)
	elapsed := time.Since(tr.startTime)
	expectedTime := time.Duration(float64(tr.bytesRead) / float64(tr.bytesPerSec) * float64(time.Second))

	if expectedTime > elapsed {
		time.Sleep(expectedTime - elapsed)
	}

	return n, err
}
