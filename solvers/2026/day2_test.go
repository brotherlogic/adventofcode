package main

import (
	"context"
	"testing"

	pb "github.com/brotherlogic/adventofcode/proto"
)

func TestDay2Part1(t *testing.T) {
	tests := []struct {
		name     string
		data     string
		expected int64
	}{
		{name: "roygbv", data: "roygbv", expected: 11},
		{name: "vbgyor", data: "vbgyor", expected: 30},
		{name: "vvvvvv", data: "vvvvvv", expected: 35},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Solve(context.Background(), &pb.SolveRequest{
				Year: 2026,
				Day:  2,
				Part: 1,
				Data: tc.data,
			})
			if err != nil {
				t.Fatalf("Unable to solve: %v", err)
			}
			if resp.GetBigAnswer() != tc.expected {
				t.Fatalf("Expected %d, got: %v", tc.expected, resp.GetBigAnswer())
			}
		})
	}
}

func TestDay2Part1InvalidChar(t *testing.T) {
	server := &Server{}
	_, err := server.Solve(context.Background(), &pb.SolveRequest{
		Year: 2026,
		Day:  2,
		Part: 1,
		Data: "rox",
	})
	if err == nil {
		t.Fatalf("Expected error for non-roygbv character, got nil")
	}
}
