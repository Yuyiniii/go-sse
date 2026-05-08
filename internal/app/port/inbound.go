package port

import (
	"context"
	"sse/internal/domain"
)

// ConnectRequest carries parameters for a new SSE connection.
type ConnectRequest struct {
	UserID     int64
	ClientType string
	Topics     []string
}

// ConnectionUseCase manages the lifecycle of SSE connections.
type ConnectionUseCase interface {
	// Connect registers a new client. Returns domain.ErrTooManyConnections when
	// the user is at the per-user limit.
	Connect(ctx context.Context, req ConnectRequest) (*domain.Client, error)
	// Disconnect removes a client and frees its resources.
	Disconnect(ctx context.Context, clientID int64)
	// Subscribe adds topics to an existing connection.
	Subscribe(ctx context.Context, clientID int64, topics []string) error
	// Unsubscribe removes topics from an existing connection.
	Unsubscribe(ctx context.Context, clientID int64, topics []string) error
	// Replay returns stored topic messages with ID > sinceID.
	Replay(ctx context.Context, topics []string, sinceID uint64) []domain.Message
	// Status returns a snapshot of every active connection.
	Status(ctx context.Context) []domain.ClientStatus
}

// PublishUseCase routes messages to connected clients.
type PublishUseCase interface {
	// ToTopic broadcasts to all subscribers of a topic. The message is assigned an
	// event ID and stored in the replay buffer.
	ToTopic(ctx context.Context, topic string, payload []byte) error
	// ToUser delivers to all connections belonging to userID.
	ToUser(ctx context.Context, userID int64, payload []byte) error
	// ToType delivers to all connections of clientType.
	ToType(ctx context.Context, clientType string, payload []byte) error
	// ToClient delivers to connections matching both userID and clientType.
	ToClient(ctx context.Context, userID int64, clientType string, payload []byte) error
	// Heartbeat fans out a keep-alive ping to every connected client.
	Heartbeat(data []byte)
}
