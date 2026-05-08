package hub_test

import (
	"testing"

	"sse/internal/domain"
	"sse/internal/infra/hub"
)

// --- Registry tests ---

func TestRegistry_RegisterAndGet(t *testing.T) {
	r := hub.NewRegistry(5)
	c := domain.NewClient(1, 100, "web", 16, nil)
	if err := r.Register(c); err != nil {
		t.Fatalf("Register: %v", err)
	}
	got, ok := r.Get(1)
	if !ok || got != c {
		t.Fatal("Get returned wrong client")
	}
}

func TestRegistry_MaxPerUser(t *testing.T) {
	r := hub.NewRegistry(2)
	c1 := domain.NewClient(1, 100, "web", 16, nil)
	c2 := domain.NewClient(2, 100, "mobile", 16, nil)
	c3 := domain.NewClient(3, 100, "desktop", 16, nil)
	if err := r.Register(c1); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(c2); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(c3); err != domain.ErrTooManyConnections {
		t.Fatalf("expected ErrTooManyConnections, got %v", err)
	}
}

func TestRegistry_Deregister(t *testing.T) {
	r := hub.NewRegistry(5)
	c := domain.NewClient(1, 100, "web", 16, nil)
	_ = r.Register(c)
	got := r.Deregister(1)
	if got != c {
		t.Fatal("Deregister returned wrong client")
	}
	if _, ok := r.Get(1); ok {
		t.Fatal("client still present after deregister")
	}
}

func TestRegistry_DeregisterIdempotent(t *testing.T) {
	r := hub.NewRegistry(5)
	c := domain.NewClient(1, 100, "web", 16, nil)
	_ = r.Register(c)
	r.Deregister(1)
	if got := r.Deregister(1); got != nil {
		t.Fatal("second Deregister should return nil")
	}
}

func TestRegistry_ByUser(t *testing.T) {
	r := hub.NewRegistry(5)
	c1 := domain.NewClient(1, 100, "web", 16, nil)
	c2 := domain.NewClient(2, 100, "mobile", 16, nil)
	c3 := domain.NewClient(3, 200, "web", 16, nil)
	_ = r.Register(c1)
	_ = r.Register(c2)
	_ = r.Register(c3)
	clients := r.ByUser(100)
	if len(clients) != 2 {
		t.Fatalf("expected 2 clients for user 100, got %d", len(clients))
	}
}

func TestRegistry_ByType(t *testing.T) {
	r := hub.NewRegistry(5)
	c1 := domain.NewClient(1, 100, "web", 16, nil)
	c2 := domain.NewClient(2, 200, "web", 16, nil)
	c3 := domain.NewClient(3, 300, "mobile", 16, nil)
	_ = r.Register(c1)
	_ = r.Register(c2)
	_ = r.Register(c3)
	clients := r.ByType("web")
	if len(clients) != 2 {
		t.Fatalf("expected 2 web clients, got %d", len(clients))
	}
}

// --- ShardedRouter tests ---

func TestShardedRouter_SubscribeAndSubscribers(t *testing.T) {
	sr := hub.NewShardedRouter(8, 32)
	sr.AddSubscriptions(1, []string{"news", "sports"})
	sr.AddSubscriptions(2, []string{"news"})

	subs := sr.Subscribers("news")
	if len(subs) != 2 {
		t.Fatalf("expected 2 subscribers for news, got %d", len(subs))
	}
	subs2 := sr.Subscribers("sports")
	if len(subs2) != 1 || subs2[0] != 1 {
		t.Fatalf("expected [1] for sports, got %v", subs2)
	}
}

func TestShardedRouter_RemoveSubscriptions(t *testing.T) {
	sr := hub.NewShardedRouter(8, 32)
	sr.AddSubscriptions(1, []string{"news"})
	sr.AddSubscriptions(2, []string{"news"})
	sr.RemoveSubscriptions(1, []string{"news"})

	subs := sr.Subscribers("news")
	if len(subs) != 1 || subs[0] != 2 {
		t.Fatalf("expected [2] after remove, got %v", subs)
	}
}

func TestShardedRouter_ReplayRingBuffer(t *testing.T) {
	sr := hub.NewShardedRouter(8, 4)
	topic := "chat"
	for i := uint64(1); i <= 6; i++ {
		sr.Append(topic, domain.Message{ID: i, Kind: domain.KindData, Payload: []byte("msg")})
	}
	// ring size 4: should contain events 3-6
	msgs := sr.Since([]string{topic}, 2)
	if len(msgs) != 4 {
		t.Fatalf("expected 4 messages since ID 2, got %d", len(msgs))
	}
	for i, m := range msgs {
		if m.ID != uint64(3+i) {
			t.Fatalf("expected ID %d at index %d, got %d", 3+i, i, m.ID)
		}
	}
}

func TestShardedRouter_SinceMultipleTopics(t *testing.T) {
	sr := hub.NewShardedRouter(8, 16)
	sr.Append("a", domain.Message{ID: 1, Payload: []byte("a1")})
	sr.Append("b", domain.Message{ID: 2, Payload: []byte("b2")})
	sr.Append("a", domain.Message{ID: 3, Payload: []byte("a3")})

	msgs := sr.Since([]string{"a", "b"}, 0)
	if len(msgs) != 3 {
		t.Fatalf("expected 3 messages, got %d", len(msgs))
	}
	// Must be sorted ascending by ID
	for i := 1; i < len(msgs); i++ {
		if msgs[i].ID < msgs[i-1].ID {
			t.Fatal("messages not sorted by ID")
		}
	}
}
