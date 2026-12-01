package main

import (
	"context"
	"testing"

	pb "github.com/brotherlogic/adventofcode/proto"
)

const day1SampleData = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestDay1Part1(t *testing.T) {
	server := &Server{}
	resp, err := server.Solve(context.Background(), &pb.SolveRequest{
		Year: 2026,
		Day:  1,
		Part: 1,
		Data: day1SampleData,
	})
	if err != nil {
		t.Fatalf("Unable to solve: %v", err)
	}
	if resp.GetBigAnswer() != 186276 {
		t.Fatalf("Expected 186276, got: %v", resp.GetBigAnswer())
	}
}

func TestDay1Part2(t *testing.T) {
	server := &Server{}
	resp, err := server.Solve(context.Background(), &pb.SolveRequest{
		Year: 2026,
		Day:  1,
		Part: 2,
		Data: day1SampleData,
	})
	if err != nil {
		t.Fatalf("Unable to solve: %v", err)
	}
	if resp.GetBigAnswer() != 193050 {
		t.Fatalf("Expected 193050, got: %v", resp.GetBigAnswer())
	}
}

func TestDay1Part1FewerThanThreeDistinct(t *testing.T) {
	data := `10
10
20`

	server := &Server{}
	_, err := server.Solve(context.Background(), &pb.SolveRequest{
		Year: 2026,
		Day:  1,
		Part: 1,
		Data: data,
	})
	if err == nil {
		t.Fatalf("Expected error when fewer than 3 distinct integers are provided, got nil")
	}
}
