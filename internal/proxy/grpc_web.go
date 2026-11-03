package proxy

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/alexandrmotologa/trafficlens/internal/storage"
)

// ParseGRPCWebFrames parses length-prefixed gRPC-Web frames from a byte slice.
func ParseGRPCWebFrames(data []byte) []storage.GRPCWebFrame {
	var frames []storage.GRPCWebFrame
	offset := 0
	index := 1

	for offset+5 <= len(data) {
		flag := data[offset]
		length := binary.BigEndian.Uint32(data[offset+1 : offset+5])
		offset += 5

		if offset+int(length) > len(data) {
			break
		}

		payload := data[offset : offset+int(length)]
		offset += int(length)

		frame := storage.GRPCWebFrame{
			Index:     index,
			Timestamp: time.Now(),
			IsTrailer: (flag & 0x80) != 0,
			Length:    length,
		}

		if frame.IsTrailer {
			// Trailers are encoded as HTTP/1-like headers text
			frame.Trailers = parseHTTPHeaderBlock(string(payload))
			frame.PayloadText = string(payload)
		} else {
			// Printable representation or raw
			frame.PayloadText = fmt.Sprintf("[%d bytes payload]", len(payload))
		}

		frames = append(frames, frame)
		index++
	}

	return frames
}

func parseHTTPHeaderBlock(text string) http.Header {
	h := make(http.Header)
	lines := strings.Split(text, "\r\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if idx := strings.Index(line, ":"); idx > 0 {
			k := strings.TrimSpace(line[:idx])
			v := strings.TrimSpace(line[idx+1:])
			h.Add(k, v)
		}
	}
	return h
}

// ParseSSEStream parses a text/event-stream stream from an io.Reader.
func ParseSSEStream(r io.Reader, onEvent func(storage.SSEEvent)) error {
	scanner := bufio.NewScanner(r)
	var currentEvent storage.SSEEvent
	currentEvent.Timestamp = time.Now()
	index := 1

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			// Dispatch event if populated
			if currentEvent.Data != "" || currentEvent.Event != "" {
				currentEvent.Index = index
				onEvent(currentEvent)
				index++
				currentEvent = storage.SSEEvent{Timestamp: time.Now()}
			}
			continue
		}

		if strings.HasPrefix(line, ":") {
			// Comment, ignore
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		field := parts[0]
		value := ""
		if len(parts) > 1 {
			value = strings.TrimPrefix(parts[1], " ")
		}

		switch field {
		case "event":
			currentEvent.Event = value
		case "data":
			if currentEvent.Data != "" {
				currentEvent.Data += "\n" + value
			} else {
				currentEvent.Data = value
			}
		case "id":
			currentEvent.ID = value
		}
	}

	return scanner.Err()
}
