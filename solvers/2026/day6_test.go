package main

import (
	"context"
	"testing"

	pb "github.com/brotherlogic/adventofcode/proto"
)

func TestDay6Part1(t *testing.T) {
	tests := []struct {
		name     string
		data     string
		expected int64
	}{
		{
			name: "sample",
			data: `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`,
			expected: 6,
		},
		{
			name: "sample_with_whitespace",
			data: `
  7 - 8
6 - 9 , 8

1-4, 6
5-7,6,2
  9 - 2,4
3-1
8-3
`,
			expected: 6,
		},
		{
			name: "five_by_five",
			data: `21-14,5
14-3,25
3-19,11
19-8,2
8-16
5-25,12
25-11,7
11-2,17
2-16,23
16-4
12-7,20
7-17,1
17-23,15
23-4,9
4-24
20-1,6
1-15,18
15-9,10
9-24,22
24-13
6-18
18-10
10-22
22-13`,
			expected: 17,
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Solve(context.Background(), &pb.SolveRequest{
				Year: 2026,
				Day:  6,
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

func TestDay6Part1InvalidInput(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "empty", data: "  \n\t \n"},
		{name: "missing_dash", data: "7 8"},
		{name: "multiple_dashes", data: "7-8-9"},
		{name: "missing_neighbors", data: "7-"},
		{name: "empty_neighbor_token", data: "7-8,"},
		{name: "non_integer_id", data: "7-abc"},
		{name: "self_loop", data: "7-7"},
		{name: "non_square_count", data: "1-2\n2-3"},
		{name: "even_two_by_two", data: "1-2,3\n4-2,3"},
		{
			name: "nine_cycle_no_interior_match",
			data: `1-2
2-3
3-4
4-5
5-6
6-7
7-8
8-9
9-1`,
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := server.Solve(context.Background(), &pb.SolveRequest{
				Year: 2026,
				Day:  6,
				Part: 1,
				Data: tc.data,
			})
			if err == nil {
				t.Fatalf("Expected error for invalid input %q, got nil", tc.data)
			}
		})
	}
}
