package grpc

import (
	"context"
	"fmt"

	"sse/internal/app/port"
)

type Server struct {
	UnimplementedMessageServiceServer
	connSvc    port.ConnectionUseCase
	publishSvc port.PublishUseCase
}

func NewServer(connSvc port.ConnectionUseCase, publishSvc port.PublishUseCase) *Server {
	return &Server{connSvc: connSvc, publishSvc: publishSvc}
}

func (s *Server) mustEmbedUnimplementedMessageServiceServer() {}

func (s *Server) PublishByTopic(ctx context.Context, req *PublishByTopicRequest) (*Empty, error) {
	return &Empty{}, s.publishSvc.ToTopic(ctx, req.Topic, []byte(req.Message))
}

func (s *Server) PublishByUserId(ctx context.Context, req *PublishByUserIdRequest) (*Empty, error) {
	return &Empty{}, s.publishSvc.ToUser(ctx, req.UserId, []byte(req.Message))
}

func (s *Server) PublishByClientType(ctx context.Context, req *PublishByClientTypeRequest) (*Empty, error) {
	return &Empty{}, s.publishSvc.ToType(ctx, req.ClientType, []byte(req.Message))
}

func (s *Server) PublishToClient(ctx context.Context, req *PublishToClientRequest) (*Empty, error) {
	return &Empty{}, s.publishSvc.ToClient(ctx, req.UserId, req.ClientType, []byte(req.Message))
}

func (s *Server) Status(ctx context.Context, _ *StatusRequest) (*StatusResponse, error) {
	stats := s.connSvc.Status(ctx)
	resp := &StatusResponse{Stats: make([]*ClientStat, 0, len(stats))}
	for _, st := range stats {
		resp.Stats = append(resp.Stats, &ClientStat{
			ClientId: fmt.Sprintf("%d", st.ClientID),
			Status:   st.ClientType,
		})
	}
	return resp, nil
}
