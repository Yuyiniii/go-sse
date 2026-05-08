package hub

import (
	"hash/fnv"
	"sort"
	"sync"

	"sse/internal/domain"
)

// ringBuf is a fixed-capacity circular buffer for a single topic's message history.
type ringBuf struct {
	events []domain.Message
	head   int
	count  int
	cap    int
}

func newRingBuf(size int) *ringBuf {
	return &ringBuf{events: make([]domain.Message, size), cap: size}
}

func (rb *ringBuf) push(m domain.Message) {
	if rb.count < rb.cap {
		rb.events[(rb.head+rb.count)%rb.cap] = m
		rb.count++
	} else {
		rb.events[rb.head] = m
		rb.head = (rb.head + 1) % rb.cap
	}
}

func (rb *ringBuf) since(sinceID uint64) []domain.Message {
	out := make([]domain.Message, 0)
	for i := 0; i < rb.count; i++ {
		m := rb.events[(rb.head+i)%rb.cap]
		if m.ID > sinceID {
			out = append(out, m)
		}
	}
	return out
}

// topicBucket owns the subscriber list and replay buffer for one hash bucket.
// Its mutex is independent of the Registry mutex, so concurrent topic broadcasts
// and registry reads never block each other.
type topicBucket struct {
	mu      sync.RWMutex
	subs    map[string][]int64  // topic → subscriber client IDs
	buffers map[string]*ringBuf // topic → ring buffer
}

// ShardedRouter implements port.TopicRouter and port.MessageStore.
// Topics are distributed across N buckets via FNV hashing so that concurrent
// broadcasts to different topics are not serialized by a single lock.
//
// Lock ordering: ShardedRouter bucket locks are always acquired without holding
// any Registry lock, preventing deadlocks.
type ShardedRouter struct {
	numBuckets  int
	ringBufSize int
	buckets     []topicBucket
}

func NewShardedRouter(numBuckets, ringBufSize int) *ShardedRouter {
	if numBuckets <= 0 {
		numBuckets = 256
	}
	if ringBufSize <= 0 {
		ringBufSize = 64
	}
	buckets := make([]topicBucket, numBuckets)
	for i := range buckets {
		buckets[i] = topicBucket{
			subs:    make(map[string][]int64),
			buffers: make(map[string]*ringBuf),
		}
	}
	return &ShardedRouter{numBuckets: numBuckets, ringBufSize: ringBufSize, buckets: buckets}
}

func (r *ShardedRouter) bucketOf(topic string) *topicBucket {
	h := fnv.New32a()
	_, _ = h.Write([]byte(topic))
	return &r.buckets[int(h.Sum32())%r.numBuckets]
}

// AddSubscriptions records new topic→clientID entries. Called after the client
// is added to the Registry; a brief window exists where the ID is in the shard
// but not yet in the Registry — dispatchByIDs handles this gracefully.
func (r *ShardedRouter) AddSubscriptions(clientID int64, topics []string) {
	for _, topic := range topics {
		b := r.bucketOf(topic)
		b.mu.Lock()
		b.subs[topic] = append(b.subs[topic], clientID)
		b.mu.Unlock()
	}
}

// RemoveSubscriptions removes topic→clientID entries. Called after the client
// is removed from the Registry, so another brief window may leave the ID absent
// from the Registry but still in the shard — handled gracefully at dispatch time.
func (r *ShardedRouter) RemoveSubscriptions(clientID int64, topics []string) {
	for _, topic := range topics {
		b := r.bucketOf(topic)
		b.mu.Lock()
		b.subs[topic] = removeInt64(b.subs[topic], clientID)
		b.mu.Unlock()
	}
}

// Subscribers returns a snapshot of client IDs subscribed to topic.
func (r *ShardedRouter) Subscribers(topic string) []int64 {
	b := r.bucketOf(topic)
	b.mu.RLock()
	ids := make([]int64, len(b.subs[topic]))
	copy(ids, b.subs[topic])
	b.mu.RUnlock()
	return ids
}

// Append stores a message in the topic's ring buffer under a write lock.
func (r *ShardedRouter) Append(topic string, msg domain.Message) {
	b := r.bucketOf(topic)
	b.mu.Lock()
	if b.buffers[topic] == nil {
		b.buffers[topic] = newRingBuf(r.ringBufSize)
	}
	b.buffers[topic].push(msg)
	b.mu.Unlock()
}

// Since returns messages from the given topics with ID > sinceID, sorted ascending by ID.
func (r *ShardedRouter) Since(topics []string, sinceID uint64) []domain.Message {
	all := make([]domain.Message, 0)
	for _, topic := range topics {
		b := r.bucketOf(topic)
		b.mu.RLock()
		if buf := b.buffers[topic]; buf != nil {
			all = append(all, buf.since(sinceID)...)
		}
		b.mu.RUnlock()
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	return all
}
