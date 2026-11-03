package proxy

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/alexandrmotologa/trafficlens/internal/storage"
)

// SniffWebSocket proxies bidirectional traffic between client and upstream, parsing RFC 6455 frames.
func SniffWebSocket(clientConn, upstreamConn net.Conn, onFrame func(storage.WebSocketFrame)) {
	var wg sync.WaitGroup
	wg.Add(2)

	// Client to Server (Outbound)
	go func() {
		defer wg.Done()
		defer upstreamConn.Close()
		defer clientConn.Close()
		forwardAndSniffFrames(clientConn, upstreamConn, "outbound", onFrame)
	}()

	// Server to Client (Inbound)
	go func() {
		defer wg.Done()
		defer clientConn.Close()
		defer upstreamConn.Close()
		forwardAndSniffFrames(upstreamConn, clientConn, "inbound", onFrame)
	}()

	wg.Wait()
}

func forwardAndSniffFrames(src, dst net.Conn, direction string, onFrame func(storage.WebSocketFrame)) {
	buf := make([]byte, 32*1024)

	for {
		// Read frame header (at least 2 bytes)
		header := make([]byte, 2)
		if _, err := io.ReadFull(src, header); err != nil {
			return
		}

		opcode := int(header[0] & 0x0F)
		masked := (header[1] & 0x80) != 0
		payloadLen := uint64(header[1] & 0x7F)

		var extraHeader []byte
		if payloadLen == 126 {
			extended := make([]byte, 2)
			if _, err := io.ReadFull(src, extended); err != nil {
				return
			}
			payloadLen = uint64(binary.BigEndian.Uint16(extended))
			extraHeader = append(extraHeader, extended...)
		} else if payloadLen == 127 {
			extended := make([]byte, 8)
			if _, err := io.ReadFull(src, extended); err != nil {
				return
			}
			payloadLen = binary.BigEndian.Uint64(extended)
			extraHeader = append(extraHeader, extended...)
		}

		var maskKey []byte
		if masked {
			maskKey = make([]byte, 4)
			if _, err := io.ReadFull(src, maskKey); err != nil {
				return
			}
		}

		// Read payload
		var payload []byte
		if payloadLen > 0 {
			// Limit captured memory per frame to 1MB to prevent OOM on giant binary transfers
			readSize := payloadLen
			if readSize > 1024*1024 {
				readSize = 1024 * 1024
			}
			payload = make([]byte, readSize)
			if _, err := io.ReadFull(src, payload); err != nil {
				return
			}
			// Drain remaining if payload was truncated
			if payloadLen > readSize {
				remaining := payloadLen - readSize
				if _, err := io.CopyN(io.Discard, src, int64(remaining)); err != nil {
					return
				}
			}
		}

		// Re-assemble raw frame to forward to destination
		rawFrame := make([]byte, 0, len(header)+len(extraHeader)+len(maskKey)+len(payload))
		rawFrame = append(rawFrame, header...)
		rawFrame = append(rawFrame, extraHeader...)
		if masked {
			rawFrame = append(rawFrame, maskKey...)
		}
		rawFrame = append(rawFrame, payload...)

		// Forward to destination
		if _, err := dst.Write(rawFrame); err != nil {
			return
		}

		// Decode unmasked payload for recording
		unmaskedPayload := make([]byte, len(payload))
		copy(unmaskedPayload, payload)
		if masked && len(maskKey) == 4 {
			for i := 0; i < len(unmaskedPayload); i++ {
				unmaskedPayload[i] ^= maskKey[i%4]
			}
		}

		// Build storage frame
		wsFrame := storage.WebSocketFrame{
			Timestamp: time.Now(),
			Direction: direction,
			Opcode:    opcode,
			Length:    int(payloadLen),
		}

		switch opcode {
		case 1:
			wsFrame.OpcodeName = "Text"
			if utf8.Valid(unmaskedPayload) {
				wsFrame.PayloadText = string(unmaskedPayload)
			} else {
				wsFrame.PayloadText = fmt.Sprintf("[%d bytes text]", len(unmaskedPayload))
			}
		case 2:
			wsFrame.OpcodeName = "Binary"
			wsFrame.IsBinary = true
			wsFrame.PayloadText = fmt.Sprintf("[%d bytes binary]", len(unmaskedPayload))
		case 8:
			wsFrame.OpcodeName = "Close"
		case 9:
			wsFrame.OpcodeName = "Ping"
		case 10:
			wsFrame.OpcodeName = "Pong"
		default:
			wsFrame.OpcodeName = fmt.Sprintf("Opcode(%d)", opcode)
		}

		if onFrame != nil {
			onFrame(wsFrame)
		}

		if opcode == 8 {
			// Close frame received
			return
		}
	}
	_ = buf
}
