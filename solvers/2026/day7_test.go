package main

import (
	"context"
	"fmt"
	"strings"
	"testing"

	pb "github.com/brotherlogic/adventofcode/proto"
)

func buildDeepDiamondDAG(levels int) string {
	var sb strings.Builder
	sb.WriteString("C0 is at 100,200\n")
	for i := 1; i <= levels; i++ {
		fmt.Fprintf(&sb, "A%d is +1,+0 from C%d\n", i, i-1)
		fmt.Fprintf(&sb, "B%d is -1,+0 from C%d\n", i, i-1)
		fmt.Fprintf(&sb, "C%d is between A%d and B%d\n", i, i, i)
	}
	fmt.Fprintf(&sb, "SHOVEL is +0,+0 from C%d\n", levels)
	return sb.String()
}

func TestDay7Part1(t *testing.T) {
	tests := []struct {
		name     string
		data     string
		expected string
	}{
		{
			name: "sample",
			data: `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`,
			expected: "10185,13797",
		},
		{
			name: "sample_with_whitespace",
			data: `
  A   is   at   10606,13707

B is +17,-161   from A
  C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H

SHOVEL   is between F and C
F is at 9960,13817
D is between E and B
`,
			expected: "10185,13797",
		},
		{
			name:     "direct_shovel",
			data:     "SHOVEL is at -5,12",
			expected: "-5,12",
		},
		{
			name: "odd_midpoint_and_negative",
			data: `A is at 1,3
B is at 2,-4
SHOVEL is between A and B`,
			expected: "1,0",
		},
		{
			name:     "deep_diamond_dag",
			data:     buildDeepDiamondDAG(50),
			expected: "100,200",
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Solve(context.Background(), &pb.SolveRequest{
				Year: 2026,
				Day:  7,
				Part: 1,
				Data: tc.data,
			})
			if err != nil {
				t.Fatalf("Unable to solve: %v", err)
			}
			if resp.GetStringAnswer() != tc.expected {
				t.Fatalf("Expected %q, got %q", tc.expected, resp.GetStringAnswer())
			}
		})
	}
}

func TestDay7Part1InvalidInput(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "empty", data: "  \n\t \n"},
		{name: "malformed_line", data: "A is somewhere 1,2"},
		{name: "bad_coord_count", data: "A is at 1,2,3"},
		{name: "non_integer_coord", data: "A is at 1,abc"},
		{name: "duplicate_definition", data: "A is at 1,2\nA is at 3,4\nSHOVEL is +0,+0 from A"},
		{name: "missing_shovel", data: "A is at 1,2"},
		{name: "undefined_reachable_dependency", data: "SHOVEL is +1,+2 from MISSING"},
		{name: "direct_cycle", data: "SHOVEL is +1,+1 from SHOVEL"},
		{name: "indirect_cycle", data: "SHOVEL is between A and B\nA is +1,+0 from B\nB is +0,+1 from A"},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := server.Solve(context.Background(), &pb.SolveRequest{
				Year: 2026,
				Day:  7,
				Part: 1,
				Data: tc.data,
			})
			if err == nil {
				t.Fatalf("Expected error for invalid input %q, got nil", tc.data)
			}
		})
	}
}
