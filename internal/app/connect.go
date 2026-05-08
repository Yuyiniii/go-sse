package app

import (
	"context"
	"sort"

	"sse/internal/app/port"
	"sse/internal/domain"
	"sse/pkg/id"
)

// ConnectionService implements port.ConnectionUseCase.
// It orchestrates the registry (client lookup), the router (topic index),
// and the store (replay buffer) without owning any of their state directly.
type ConnectionService struct {
	registry port.ConnectionRegistry
	router   port.TopicRouter
	store    port.MessageStore
	bufSize  int
}

func NewConnectionService(
	registry port.ConnectionRegistry,
	router port.TopicRouter,
	store port.MessageStore,
	bufSize int,
) *ConnectionService {
	return &ConnectionService{
		registry: registry,
		router:   router,
		store:    store,
		bufSize:  bufSize,
	}
}

func (s *ConnectionService) Connect(_ context.Context, req port.ConnectRequest) (*domain.Client, error) {
	c := domain.NewClient(id.NextGlobalID(), req.UserID, req.ClientType, s.bufSize, req.Topics)
	if err := s.registry.Register(c); err != nil {
		return nil, err
	}
	s.router.AddSubscriptions(c.ID, req.Topics)
	return c, nil
}

func (s *ConnectionService) Disconnect(_ context.Context, clientID int64) {
	c := s.registry.Deregister(clientID)
	if c == nil {
		return
	}
	s.router.RemoveSubscriptions(clientID, c.TopicSnapshot())
	c.Close()
}

func (s *ConnectionService) Subscribe(_ context.Context, clientID int64, topics []string) error {
	c, ok := s.registry.Get(clientID)
	if !ok {
		return domain.ErrClientNotFound
	}
	added := c.AddTopics(topics)
	s.router.AddSubscriptions(clientID, added)
	return nil
}

func (s *ConnectionService) Unsubscribe(_ context.Context, clientID int64, topics []string) error {
	c, ok := s.registry.Get(clientID)
	if !ok {
		return domain.ErrClientNotFound
	}
	removed := c.RemoveTopics(topics)
	s.router.RemoveSubscriptions(clientID, removed)
	return nil
}

func (s *ConnectionService) Replay(_ context.Context, topics []string, sinceID uint64) []domain.Message {
	return s.store.Since(topics, sinceID)
}

func (s *ConnectionService) Status(_ context.Context) []domain.ClientStatus {
	clients := s.registry.All()
	stats := make([]domain.ClientStatus, 0, len(clients))
	for _, c := range clients {
		topics := c.TopicSnapshot()
		sort.Strings(topics)
		stats = append(stats, domain.ClientStatus{
			ClientID:   c.ID,
			UserID:     c.UserID,
			ClientType: c.ClientType,
			Topics:     topics,
		})
	}
	sort.Slice(stats, func(i, j int) bool { return stats[i].ClientID < stats[j].ClientID })
	return stats
}
