package port

import "sse/internal/domain"

// ConnectionRegistry stores and retrieves active client connections.
// Implementations must be safe for concurrent use.
type ConnectionRegistry interface {
	// Register adds a new client. Returns domain.ErrTooManyConnections when the
	// user is at the per-user limit.
	Register(c *domain.Client) error
	// Deregister removes a client and returns it. Returns nil if not found.
	Deregister(id int64) *domain.Client
	// Get returns a client by ID.
	Get(id int64) (*domain.Client, bool)
	// ByUser returns all clients belonging to a user.
	ByUser(userID int64) []*domain.Client
	// ByType returns all clients of a given client type.
	ByType(clientType string) []*domain.Client
	// All returns a snapshot of every connected client.
	All() []*domain.Client
}

// TopicRouter manages topic-to-client subscriptions.
// Implementations must be safe for concurrent use.
type TopicRouter interface {
	// AddSubscriptions records new topic subscriptions for a client.
	AddSubscriptions(clientID int64, topics []string)
	// RemoveSubscriptions removes topic subscriptions for a client.
	RemoveSubscriptions(clientID int64, topics []string)
	// Subscribers returns the IDs of clients subscribed to topic.
	Subscribers(topic string) []int64
}

// MessageStore persists recent topic messages for Last-Event-ID replay.
// Implementations must be safe for concurrent use.
type MessageStore interface {
	// Append stores a message under its topic.
	Append(topic string, msg domain.Message)
	// Since returns messages from the given topics with ID > sinceID, sorted ascending.
	Since(topics []string, sinceID uint64) []domain.Message
}
