package domain

// MessageKind distinguishes between a regular data payload and an internal heartbeat ping.
type MessageKind uint8

const (
	KindData      MessageKind = iota // user-visible data message
	KindHeartbeat                    // SSE keep-alive ping; written raw, not wrapped in JSON
)

// Message is the unit of data flowing from publishers to subscribers.
// EventID is non-zero only for topic broadcasts; it is used to populate the SSE "id:" field
// and stored in the replay ring buffer.
type Message struct {
	ID      uint64
	Kind    MessageKind
	Payload []byte
}
