package main

import (
	"context"
	"testing"

	pb "github.com/brotherlogic/adventofcode/proto"
)

func TestDay0Part1(t *testing.T) {
	server := &Server{}
	resp, err := server.Solve(context.Background(), &pb.SolveRequest{
		Year: 2026,
		Day:  0,
		Part: 1,
	})
	if err != nil {
		t.Fatalf("Unable to solve: %v", err)
	}
	if resp.GetAnswer() <= 0 {
		t.Fatalf("Expected positive answer, got: %v", resp.GetAnswer())
	}
}
