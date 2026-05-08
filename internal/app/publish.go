package app

import (
	"context"
	"log"
	"sync/atomic"

	"sse/internal/app/port"
	"sse/internal/domain"
)

// globalEventID is the service-wide monotonic counter for SSE event IDs.
// Only topic broadcasts (ToTopic) use this — user/type/direct/heartbeat messages
// carry EventID=0 and are not stored in the replay buffer.
var globalEventID atomic.Uint64

// PublishService implements port.PublishUseCase.
// It fans out messages to connected clients and removes slow ones when configured.
// Slow-client disconnection is handled inline here rather than via ConnectionService
// to avoid exposing the cleanup path in the public UseCase interface.
type PublishService struct {
	registry port.ConnectionRegistry
	router   port.TopicRouter
	store    port.MessageStore
	connSvc  port.ConnectionUseCase
	dropSlow bool
}

func NewPublishService(
	registry port.ConnectionRegistry,
	router port.TopicRouter,
	store port.MessageStore,
	connSvc port.ConnectionUseCase,
	dropSlow bool,
) *PublishService {
	return &PublishService{
		registry: registry,
		router:   router,
		store:    store,
		connSvc:  connSvc,
		dropSlow: dropSlow,
	}
}

func (s *PublishService) ToTopic(ctx context.Context, topic string, payload []byte) error {
	evtID := globalEventID.Add(1)
	msg := domain.Message{ID: evtID, Kind: domain.KindData, Payload: payload}
	s.store.Append(topic, msg)
	s.fanoutByIDs(ctx, s.router.Subscribers(topic), msg, "ToTopic")
	return nil
}

func (s *PublishService) ToUser(ctx context.Context, userID int64, payload []byte) error {
	msg := domain.Message{Kind: domain.KindData, Payload: payload}
	s.fanoutClients(ctx, s.registry.ByUser(userID), msg, "ToUser")
	return nil
}

func (s *PublishService) ToType(ctx context.Context, clientType string, payload []byte) error {
	msg := domain.Message{Kind: domain.KindData, Payload: payload}
	s.fanoutClients(ctx, s.registry.ByType(clientType), msg, "ToType")
	return nil
}

func (s *PublishService) ToClient(ctx context.Context, userID int64, clientType string, payload []byte) error {
	msg := domain.Message{Kind: domain.KindData, Payload: payload}
	for _, c := range s.registry.ByUser(userID) {
		if c.ClientType != clientType {
			continue
		}
		if !c.Send(msg) {
			log.Printf("PublishService.ToClient: client %d slow", c.ID)
			if s.dropSlow {
				s.connSvc.Disconnect(ctx, c.ID)
			}
		}
	}
	return nil
}

// Heartbeat fans out a keep-alive ping to every client. Slow clients are logged
// but not disconnected — a missed ping is not cause for removal.
func (s *PublishService) Heartbeat(data []byte) {
	msg := domain.Message{Kind: domain.KindHeartbeat, Payload: data}
	for _, c := range s.registry.All() {
		if !c.Send(msg) {
			log.Printf("Heartbeat: client %d slow, dropping ping", c.ID)
		}
	}
}

// fanoutByIDs delivers msg to each client whose ID is in the list.
// Used for topic broadcasts where the router returns IDs, not client objects.
func (s *PublishService) fanoutByIDs(ctx context.Context, ids []int64, msg domain.Message, label string) {
	for _, cid := range ids {
		c, ok := s.registry.Get(cid)
		if !ok {
			continue
		}
		if !c.Send(msg) {
			log.Printf("PublishService.%s: client %d slow", label, cid)
			if s.dropSlow {
				s.connSvc.Disconnect(ctx, c.ID)
			}
		}
	}
}

// fanoutClients delivers msg to each client in the list.
// Used when the registry already returned client objects (user/type lookups).
func (s *PublishService) fanoutClients(ctx context.Context, clients []*domain.Client, msg domain.Message, label string) {
	for _, c := range clients {
		if !c.Send(msg) {
			log.Printf("PublishService.%s: client %d slow", label, c.ID)
			if s.dropSlow {
				s.connSvc.Disconnect(ctx, c.ID)
			}
		}
	}
}
