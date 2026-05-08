package bootstrap

import (
	"sse/internal/app"
	"sse/internal/app/port"
	infraHub "sse/internal/infra/hub"
	"sse/pkg/config"
)

// Container holds the wired-up application services.
type Container struct {
	ConnSvc    port.ConnectionUseCase
	PublishSvc port.PublishUseCase
}

func NewContainer(cfg *config.Config) *Container {
	if cfg == nil {
		cfg = config.Default()
	}

	registry := infraHub.NewRegistry(cfg.Hub.MaxConnsPerUser)
	router := infraHub.NewShardedRouter(cfg.Hub.Shards, cfg.Hub.RingBufSize)

	connSvc := app.NewConnectionService(registry, router, router, cfg.Sse.ClientChanSize)
	publishSvc := app.NewPublishService(registry, router, router, connSvc, cfg.Hub.DropSlowClient)

	return &Container{
		ConnSvc:    connSvc,
		PublishSvc: publishSvc,
	}
}
