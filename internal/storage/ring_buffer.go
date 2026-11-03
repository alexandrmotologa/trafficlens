package storage

import (
	"sync"
)

const DefaultBufferCapacity = 10000

// RingBuffer stores captured network sessions in a thread-safe circular structure.
type RingBuffer struct {
	mu       sync.RWMutex
	capacity int
	items    []*Session
	byId     map[string]*Session
	nextSeq  int
}

// NewRingBuffer initializes a new RingBuffer with a fixed capacity.
func NewRingBuffer(capacity int) *RingBuffer {
	if capacity <= 0 {
		capacity = DefaultBufferCapacity
	}
	return &RingBuffer{
		capacity: capacity,
		items:    make([]*Session, 0, 1024),
		byId:     make(map[string]*Session, 1024),
		nextSeq:  1,
	}
}

// Add appends a new session into the ring buffer, assigning an ascending index.
func (rb *RingBuffer) Add(s *Session) {
	if s == nil {
		return
	}

	rb.mu.Lock()
	defer rb.mu.Unlock()

	s.Index = rb.nextSeq
	rb.nextSeq++

	// If at capacity, evict oldest
	if len(rb.items) >= rb.capacity {
		oldest := rb.items[0]
		delete(rb.byId, oldest.ID)
		rb.items = rb.items[1:]
	}

	rb.items = append(rb.items, s)
	rb.byId[s.ID] = s
}

// Update updates an existing session in place.
func (rb *RingBuffer) Update(s *Session) {
	if s == nil {
		return
	}

	rb.mu.Lock()
	defer rb.mu.Unlock()

	existing, found := rb.byId[s.ID]
	if !found {
		return
	}

	*existing = *s
}

// AppendWebSocketFrame adds a frame to an active session.
func (rb *RingBuffer) AppendWebSocketFrame(sessionID string, frame WebSocketFrame) {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	s, found := rb.byId[sessionID]
	if !found {
		return
	}

	frame.Index = len(s.WebSocketFrames) + 1
	s.WebSocketFrames = append(s.WebSocketFrames, frame)
}

// AppendSSEEvent adds an SSE event to an active session.
func (rb *RingBuffer) AppendSSEEvent(sessionID string, event SSEEvent) {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	s, found := rb.byId[sessionID]
	if !found {
		return
	}

	event.Index = len(s.SSEEvents) + 1
	s.SSEEvents = append(s.SSEEvents, event)
}

// AppendGRPCWebFrame adds a gRPC-Web frame to an active session.
func (rb *RingBuffer) AppendGRPCWebFrame(sessionID string, frame GRPCWebFrame) {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	s, found := rb.byId[sessionID]
	if !found {
		return
	}

	frame.Index = len(s.GRPCWebFrames) + 1
	s.GRPCWebFrames = append(s.GRPCWebFrames, frame)
}

// Get retrieves a session by its ID.
func (rb *RingBuffer) Get(id string) (*Session, bool) {
	rb.mu.RLock()
	defer rb.mu.RUnlock()

	s, found := rb.byId[id]
	if !found {
		return nil, false
	}
	// Return a shallow copy
	copySession := *s
	return &copySession, true
}

// List returns a filtered, paginated slice of session summaries and total count.
func (rb *RingBuffer) List(opts FilterOptions) ([]*SessionSummary, int) {
	rb.mu.RLock()
	defer rb.mu.RUnlock()

	matched := make([]*SessionSummary, 0, len(rb.items))

	// Iterate in reverse (newest first)
	for i := len(rb.items) - 1; i >= 0; i-- {
		s := rb.items[i]
		if opts.Matches(s) {
			matched = append(matched, s.ToSummary())
		}
	}

	total := len(matched)
	if opts.Offset >= total {
		return []*SessionSummary{}, total
	}

	limit := opts.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}

	end := opts.Offset + limit
	if end > total {
		end = total
	}

	return matched[opts.Offset:end], total
}

// GetAllFull returns all sessions stored in the buffer.
func (rb *RingBuffer) GetAllFull() []*Session {
	rb.mu.RLock()
	defer rb.mu.RUnlock()

	result := make([]*Session, len(rb.items))
	for i, item := range rb.items {
		copySession := *item
		result[i] = &copySession
	}
	return result
}

// Clear flushes all sessions from memory.
func (rb *RingBuffer) Clear() {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	rb.items = make([]*Session, 0, 1024)
	rb.byId = make(map[string]*Session, 1024)
}

// Delete removes a single session by ID.
func (rb *RingBuffer) Delete(id string) {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	if _, found := rb.byId[id]; !found {
		return
	}

	delete(rb.byId, id)
	for i, s := range rb.items {
		if s.ID == id {
			rb.items = append(rb.items[:i], rb.items[i+1:]...)
			break
		}
	}
}

// ToggleBookmark flips the bookmark status of a session and returns the new value.
func (rb *RingBuffer) ToggleBookmark(id string) bool {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	s, found := rb.byId[id]
	if !found {
		return false
	}
	s.Bookmarked = !s.Bookmarked
	return s.Bookmarked
}

// Count returns the current number of sessions in the buffer.
func (rb *RingBuffer) Count() int {
	rb.mu.RLock()
	defer rb.mu.RUnlock()
	return len(rb.items)
}
