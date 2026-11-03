package rules

import (
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Manager coordinates all mocking rules and breakpoints.
type Manager struct {
	mu          sync.RWMutex
	rules       []*Rule
	Breakpoints *BreakpointManager
}

// NewManager initializes an empty rule manager.
func NewManager() *Manager {
	return &Manager{
		rules:       make([]*Rule, 0),
		Breakpoints: NewBreakpointManager(),
	}
}

// AddRule compiles and adds a new rule.
func (m *Manager) AddRule(r *Rule) error {
	if r == nil {
		return errors.New("cannot add nil rule")
	}
	if r.ID == "" {
		r.ID = fmt.Sprintf("rule-%d", time.Now().UnixNano())
	}
	if r.CreatedAt.IsZero() {
		r.CreatedAt = time.Now()
	}

	if err := r.Compile(); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.rules = append(m.rules, r)
	return nil
}

// UpdateRule updates an existing rule by ID.
func (m *Manager) UpdateRule(r *Rule) error {
	if r == nil || r.ID == "" {
		return errors.New("invalid rule")
	}

	if err := r.Compile(); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	for i, existing := range m.rules {
		if existing.ID == r.ID {
			m.rules[i] = r
			return nil
		}
	}

	return errors.New("rule not found")
}

// DeleteRule removes a rule by ID.
func (m *Manager) DeleteRule(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for i, r := range m.rules {
		if r.ID == id {
			m.rules = append(m.rules[:i], m.rules[i+1:]...)
			return nil
		}
	}

	return errors.New("rule not found")
}

// GetRule returns a rule by ID.
func (m *Manager) GetRule(id string) (*Rule, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, r := range m.rules {
		if r.ID == id {
			copyRule := *r
			return &copyRule, true
		}
	}
	return nil, false
}

// ListRules returns all rules in evaluation order.
func (m *Manager) ListRules() []*Rule {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]*Rule, len(m.rules))
	for i, r := range m.rules {
		copyRule := *r
		result[i] = &copyRule
	}
	return result
}

// FindMatchingRule returns the first enabled rule that matches the incoming request.
func (m *Manager) FindMatchingRule(req *http.Request) *Rule {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, r := range m.rules {
		if r.Matches(req) {
			copyRule := *r
			return &copyRule
		}
	}
	return nil
}
