package domain

import (
	"sync"
	"sync/atomic"
)

// Client represents a single active SSE connection.
// It is the aggregate root for connection state.
type Client struct {
	ID         int64
	UserID     int64
	ClientType string

	ch     chan Message  // write: publisher goroutines; read: HTTP stream goroutine
	done   chan struct{} // closed by Close(); signals stream goroutine to exit
	closed atomic.Bool

	mu       sync.RWMutex
	topicSet map[string]struct{} // O(1) membership; mirrors topics
	topics   []string
}

// ClientStatus is a read-only snapshot of a client used by the /status endpoint.
type ClientStatus struct {
	ClientID   int64    `json:"clientId"`
	UserID     int64    `json:"userId"`
	ClientType string   `json:"type"`
	Topics     []string `json:"topics"`
}

func NewClient(id, userID int64, clientType string, bufSize int, topics []string) *Client {
	set := make(map[string]struct{}, len(topics))
	cp := make([]string, len(topics))
	copy(cp, topics)
	for _, t := range cp {
		set[t] = struct{}{}
	}
	return &Client{
		ID:         id,
		UserID:     userID,
		ClientType: clientType,
		ch:         make(chan Message, bufSize),
		done:       make(chan struct{}),
		topicSet:   set,
		topics:     cp,
	}
}

// Send delivers a message non-blocking. Returns false if the channel is full.
// The channel is never closed, so Send never panics.
func (c *Client) Send(msg Message) bool {
	select {
	case c.ch <- msg:
		return true
	default:
		return false
	}
}

// Messages returns the receive-only channel for the HTTP stream goroutine.
func (c *Client) Messages() <-chan Message { return c.ch }

// Closed returns a channel that is closed when the client is removed.
func (c *Client) Closed() <-chan struct{} { return c.done }

// IsClosed reports whether the client has been closed.
func (c *Client) IsClosed() bool { return c.closed.Load() }

// Close signals the stream goroutine to exit. Safe to call multiple times.
// The message channel is intentionally not closed here to avoid send-on-closed-channel
// panics in concurrent publisher goroutines.
func (c *Client) Close() {
	if c.closed.CompareAndSwap(false, true) {
		close(c.done)
	}
}

// AddTopics records new subscriptions on the client. Returns only the topics that were
// not already subscribed, allowing callers to avoid redundant router operations.
func (c *Client) AddTopics(topics []string) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	added := make([]string, 0, len(topics))
	for _, t := range topics {
		if _, ok := c.topicSet[t]; !ok {
			c.topicSet[t] = struct{}{}
			c.topics = append(c.topics, t)
			added = append(added, t)
		}
	}
	return added
}

// RemoveTopics removes subscriptions from the client. Returns the topics that were
// actually present, allowing callers to avoid redundant router operations.
func (c *Client) RemoveTopics(topics []string) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	removed := make([]string, 0, len(topics))
	for _, t := range topics {
		if _, ok := c.topicSet[t]; ok {
			delete(c.topicSet, t)
			removed = append(removed, t)
		}
	}
	filtered := make([]string, 0, len(c.topics)-len(removed))
	for _, t := range c.topics {
		if _, ok := c.topicSet[t]; ok {
			filtered = append(filtered, t)
		}
	}
	c.topics = filtered
	return removed
}

// TopicSnapshot returns a copy of the current topic list.
func (c *Client) TopicSnapshot() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	snap := make([]string, len(c.topics))
	copy(snap, c.topics)
	return snap
}
