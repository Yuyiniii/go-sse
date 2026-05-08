package grpc

import (
	"log"
	"net"

	"google.golang.org/grpc"
	"sse/internal/app/port"
)

func Run(connSvc port.ConnectionUseCase, publishSvc port.PublishUseCase) {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen on port 50051: %v", err)
	}
	grpcServer := grpc.NewServer()
	RegisterMessageServiceServer(grpcServer, NewServer(connSvc, publishSvc))
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve gRPC: %s", err)
	}
}
