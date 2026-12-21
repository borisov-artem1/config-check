package grpc_server

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "configcheck/api/gen/configcheck/v1"
	"configcheck/internal/analyzer"
	"configcheck/internal/config"
)

type Server struct {
	pb.UnimplementedConfigCheckServer
	analyzer *analyzer.Analyzer
}

func New(a *analyzer.Analyzer) *Server {
	return &Server{analyzer: a}
}

func (s *Server) Check(ctx context.Context, req *pb.CheckRequest) (*pb.CheckResponse, error) {
	if len(req.GetContent()) == 0 {
		return nil, status.Error(codes.InvalidArgument, "empty content")
	}

	root, err := config.ParseAuto(req.GetContent())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "parse error: %v", err)
	}

	problems := s.analyzer.Analyze(root)
	out := make([]*pb.Problem, len(problems))
	for i, p := range problems {
		out[i] = &pb.Problem{
			Severity:       string(p.Severity),
			Rule:           p.Rule,
			Path:           p.Path,
			Message:        p.Message,
			Recommendation: p.Recommendation,
		}
	}
	return &pb.CheckResponse{Problems: out}, nil
}
