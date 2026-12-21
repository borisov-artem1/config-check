package grpc_server_test

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "configcheck/api/gen/configcheck/v1"
	"configcheck/internal/analyzer"
	"configcheck/internal/grpc-server"
)

func TestCheckFindsProblems(t *testing.T) {
	s := grpc_server.New(analyzer.NewDefault())
	resp, err := s.Check(context.Background(), &pb.CheckRequest{
		Content: []byte(`{"log":{"level":"debug"}}`),
	})
	if err != nil {
		t.Fatal(err)
	}

	found := false
	for _, p := range resp.GetProblems() {
		if p.GetRule() == "debug-log" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("не найдена проблема debug-log: %+v", resp.GetProblems())
	}
}

func TestCheckEmptyContent(t *testing.T) {
	s := grpc_server.New(analyzer.NewDefault())
	_, err := s.Check(context.Background(), &pb.CheckRequest{})
	if err == nil {
		t.Fatal("ожидалась ошибка")
	}
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("ожидался InvalidArgument, получено %s", status.Code(err))
	}
}

func TestCheckInvalidContent(t *testing.T) {
	s := grpc_server.New(analyzer.NewDefault())
	_, err := s.Check(context.Background(), &pb.CheckRequest{
		Content: []byte(`{not valid`),
	})
	if err == nil {
		t.Fatal("ожидалась ошибка")
	}
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("ожидался InvalidArgument, получено %s", status.Code(err))
	}
}

func TestCheckSafeConfig(t *testing.T) {
	s := grpc_server.New(analyzer.NewDefault())
	resp, err := s.Check(context.Background(), &pb.CheckRequest{
		Content: []byte(`{"log":{"level":"info"}}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.GetProblems()) != 0 {
		t.Fatalf("ожидалось 0 проблем, получено: %+v", resp.GetProblems())
	}
}
