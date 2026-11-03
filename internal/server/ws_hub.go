package server

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/alexandrmotologa/trafficlens/internal/rules"
	"github.com/alexandrmotologa/trafficlens/internal/storage"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow local cross-origin connections for dev/web studio
	},
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

// EventMessage represents a real-time event streamed to the web studio.
type EventMessage struct {
	Type      string      `json:"type"`
	Timestamp time.Time   `json:"timestamp"`
	Data      interface{} `json:"data"`
}

// WSClient wraps an active WebSocket client connection.
type WSClient struct {
	hub  *WSHub
	conn *websocket.Conn
	send chan []byte
}

// WSHub maintains active WebSocket clients and broadcasts events.
type WSHub struct {
	mu         sync.RWMutex
	clients    map[*WSClient]bool
	broadcast  chan []byte
	register   chan *WSClient
	unregister chan *WSClient
	closed     bool
}

// NewWSHub initializes and starts a new WebSocket event hub.
func NewWSHub() *WSHub {
	hub := &WSHub{
		clients:    make(map[*WSClient]bool),
		broadcast:  make(chan []byte, 1024),
		register:   make(chan *WSClient),
		unregister: make(chan *WSClient),
	}
	go hub.run()
	return hub
}

func (h *WSHub) run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mu.Unlock()

		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					// Slow client, drop to avoid blocking proxy
				}
			}
			h.mu.RUnlock()
		}
	}
}

// Broadcast sends a typed event to all connected clients.
func (h *WSHub) Broadcast(eventType string, data interface{}) {
	msg := EventMessage{
		Type:      eventType,
		Timestamp: time.Now(),
		Data:      data,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return
	}

	select {
	case h.broadcast <- payload:
	default:
	}
}

// BroadcastSessionCreated notifies clients of a new request.
func (h *WSHub) BroadcastSessionCreated(s *storage.Session) {
	h.Broadcast("session_created", s.ToSummary())
}

// BroadcastSessionUpdated notifies clients of an updated/completed request.
func (h *WSHub) BroadcastSessionUpdated(s *storage.Session) {
	h.Broadcast("session_updated", s.ToSummary())
}

// BroadcastWebSocketFrame notifies clients of a captured WebSocket frame.
func (h *WSHub) BroadcastWebSocketFrame(sessionID string, frame storage.WebSocketFrame) {
	h.Broadcast("ws_frame", map[string]interface{}{
		"sessionId": sessionID,
		"frame":     frame,
	})
}

// BroadcastBreakpointPaused notifies clients of an in-flight suspended request.
func (h *WSHub) BroadcastBreakpointPaused(bp *rules.PendingBreakpoint) {
	h.Broadcast("breakpoint_paused", bp)
}

// BroadcastBreakpointResumed notifies clients that a breakpoint was resolved.
func (h *WSHub) BroadcastBreakpointResumed(id string) {
	h.Broadcast("breakpoint_resumed", map[string]string{"id": id})
}

// ServeHTTP upgrades HTTP requests to WebSocket and registers the client.
func (h *WSHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := &WSClient{
		hub:  h,
		conn: conn,
		send: make(chan []byte, 256),
	}

	h.register <- client

	go client.writePump()
	go client.readPump()
}

func (c *WSClient) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(4096)
	_ = c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

func (c *WSClient) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			_, _ = w.Write(message)

			// Drain queued messages
			n := len(c.send)
			for i := 0; i < n; i++ {
				_, _ = w.Write([]byte{'\n'})
				_, _ = w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
