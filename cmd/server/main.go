package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"sse/bootstrap"
	adapterHttp "sse/internal/adapter/http"
	apiGrpc "sse/internal/api/grpc"
	"sse/pkg/config"
	"sse/pkg/heartbeat"
)

func main() {
	configPath := flag.String("config", "", "config file path")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	c := bootstrap.NewContainer(cfg)

	mux := http.NewServeMux()
	adapterHttp.RegisterRoutes(mux, c.ConnSvc, c.PublishSvc)

	hb := heartbeat.NewHeartbeat(cfg.Sse.HeartbeatSec, c.PublishSvc)
	hb.Start()

	srv := &http.Server{
		Addr:              ":" + strconv.Itoa(cfg.Server.Addr),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		<-sigCtx.Done()
		log.Println("Shutting down...")
		hb.Stop()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("HTTP shutdown error: %v", err)
		}
	}()

	if cfg.Grpc.Enabled {
		go apiGrpc.Run(c.ConnSvc, c.PublishSvc)
		log.Println("gRPC server listening on :50051")
	}

	log.Printf("HTTP server listening on :%d", cfg.Server.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("HTTP server error: %v", err)
	}
}
