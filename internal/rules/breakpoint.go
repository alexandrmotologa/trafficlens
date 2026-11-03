package rules

import (
	"errors"
	"net/http"
	"sync"
	"time"
)

var ErrBreakpointTimeout = errors.New("breakpoint timed out without user action")

// PendingBreakpoint holds an in-flight suspended request or response awaiting user action.
type PendingBreakpoint struct {
	ID         string                  `json:"id"`
	SessionID  string                  `json:"sessionId"`
	URL        string                  `json:"url"`
	Method     string                  `json:"method"`
	Headers    http.Header             `json:"headers"`
	Body       string                  `json:"body"`
	IsResponse bool                    `json:"isResponse"`
	StatusCode int                     `json:"statusCode,omitempty"`
	CreatedAt  time.Time               `json:"createdAt"`
	resumeChan chan BreakpointModification `json:"-"`
}

// BreakpointManager coordinates in-flight request suspension and resumption.
type BreakpointManager struct {
	mu      sync.RWMutex
	pending map[string]*PendingBreakpoint
	timeout time.Duration
}

// NewBreakpointManager initializes a BreakpointManager with default 60-second timeout.
func NewBreakpointManager() *BreakpointManager {
	return &BreakpointManager{
		pending: make(map[string]*PendingBreakpoint),
		timeout: 60 * time.Second,
	}
}

// Pause blocks the calling goroutine until the developer resumes or drops the breakpoint from the UI.
func (bm *BreakpointManager) Pause(bp *PendingBreakpoint) (BreakpointModification, error) {
	bp.resumeChan = make(chan BreakpointModification, 1)

	bm.mu.Lock()
	bm.pending[bp.ID] = bp
	bm.mu.Unlock()

	defer func() {
		bm.mu.Lock()
		delete(bm.pending, bp.ID)
		bm.mu.Unlock()
	}()

	timer := time.NewTimer(bm.timeout)
	defer timer.Stop()

	select {
	case mod := <-bp.resumeChan:
		return mod, nil
	case <-timer.C:
		return BreakpointModification{Action: "resume"}, ErrBreakpointTimeout
	}
}

// Resume delivers developer modifications to a paused breakpoint.
func (bm *BreakpointManager) Resume(id string, mod BreakpointModification) error {
	bm.mu.RLock()
	bp, found := bm.pending[id]
	bm.mu.RUnlock()

	if !found {
		return errors.New("breakpoint not found or already resumed")
	}

	select {
	case bp.resumeChan <- mod:
		return nil
	default:
		return errors.New("breakpoint resume channel blocked")
	}
}

// ListPending returns all currently paused breakpoints.
func (bm *BreakpointManager) ListPending() []*PendingBreakpoint {
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	list := make([]*PendingBreakpoint, 0, len(bm.pending))
	for _, bp := range bm.pending {
		list = append(list, bp)
	}
	return list
}
