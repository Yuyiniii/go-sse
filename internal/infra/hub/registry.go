package hub

import (
	"sync"

	"sse/internal/domain"
)

// Registry is a thread-safe store for active SSE connections.
// It maintains secondary indexes by userID and clientType for O(1) fan-out.
//
// Lock order: Registry.mu is always the outermost lock; domain.Client.mu
// (if ever needed) must be acquired after releasing Registry.mu.
type Registry struct {
	mu         sync.RWMutex
	clients    map[int64]*domain.Client
	byUser     map[int64][]int64  // userID → clientIDs
	byType     map[string][]int64 // clientType → clientIDs
	maxPerUser int
}

func NewRegistry(maxPerUser int) *Registry {
	if maxPerUser <= 0 {
		maxPerUser = 10
	}
	return &Registry{
		clients:    make(map[int64]*domain.Client),
		byUser:     make(map[int64][]int64),
		byType:     make(map[string][]int64),
		maxPerUser: maxPerUser,
	}
}

func (r *Registry) Register(c *domain.Client) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.byUser[c.UserID]) >= r.maxPerUser {
		return domain.ErrTooManyConnections
	}
	r.clients[c.ID] = c
	r.byUser[c.UserID] = append(r.byUser[c.UserID], c.ID)
	r.byType[c.ClientType] = append(r.byType[c.ClientType], c.ID)
	return nil
}

func (r *Registry) Deregister(id int64) *domain.Client {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.clients[id]
	if !ok {
		return nil
	}
	delete(r.clients, id)
	r.byUser[c.UserID] = removeInt64(r.byUser[c.UserID], id)
	r.byType[c.ClientType] = removeInt64(r.byType[c.ClientType], id)
	return c
}

func (r *Registry) Get(id int64) (*domain.Client, bool) {
	r.mu.RLock()
	c, ok := r.clients[id]
	r.mu.RUnlock()
	return c, ok
}

func (r *Registry) ByUser(userID int64) []*domain.Client {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.lookup(r.byUser[userID])
}

func (r *Registry) ByType(clientType string) []*domain.Client {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.lookup(r.byType[clientType])
}

func (r *Registry) All() []*domain.Client {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*domain.Client, 0, len(r.clients))
	for _, c := range r.clients {
		out = append(out, c)
	}
	return out
}

// lookup resolves a slice of client IDs to client objects under the read lock.
func (r *Registry) lookup(ids []int64) []*domain.Client {
	out := make([]*domain.Client, 0, len(ids))
	for _, id := range ids {
		if c, ok := r.clients[id]; ok {
			out = append(out, c)
		}
	}
	return out
}

// removeInt64 removes the first occurrence of val using swap-and-shrink (O(1), no alloc).
// The caller must hold an exclusive lock on the slice's owner.
func removeInt64(slice []int64, val int64) []int64 {
	for i, v := range slice {
		if v == val {
			slice[i] = slice[len(slice)-1]
			return slice[:len(slice)-1]
		}
	}
	return slice
}
