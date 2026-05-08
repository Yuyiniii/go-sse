package heartbeat

import (
	"log"
	"sync"
	"time"
)

// Broadcaster is satisfied by port.PublishUseCase; declared here to avoid
// importing the app layer from pkg.
type Broadcaster interface {
	Heartbeat(data []byte)
}

type Heartbeat struct {
	ticker    *time.Ticker
	stop      chan struct{}
	stopOnce  sync.Once
	startOnce sync.Once
	wg        sync.WaitGroup
	svc       Broadcaster
	interval  time.Duration
}

func NewHeartbeat(interval int, svc Broadcaster) *Heartbeat {
	if interval <= 0 {
		interval = 15
	}
	return &Heartbeat{
		stop:     make(chan struct{}),
		svc:      svc,
		interval: time.Duration(interval) * time.Second,
	}
}

func (h *Heartbeat) Start() {
	h.startOnce.Do(func() {
		if h.ticker == nil {
			h.ticker = time.NewTicker(h.interval)
		}
		h.wg.Add(1)
		go func() {
			defer h.wg.Done()
			for {
				select {
				case <-h.ticker.C:
					h.svc.Heartbeat([]byte("ping"))
				case <-h.stop:
					h.ticker.Stop()
					log.Println("Heartbeat stopped")
					return
				}
			}
		}()
		log.Printf("Heartbeat started with interval %s", h.interval)
	})
}

func (h *Heartbeat) Stop() {
	h.stopOnce.Do(func() { close(h.stop) })
	h.wg.Wait()
}
