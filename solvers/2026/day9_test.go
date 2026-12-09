package main

import (
	"context"
	"testing"

	pb "github.com/brotherlogic/adventofcode/proto"
)

func TestDay9Part1(t *testing.T) {
	tests := []struct {
		name     string
		data     string
		expected int64
	}{
		{
			name: "sample_1",
			data: `...#..
......
F...F.
L..7..
......
...#..`,
			expected: 290521,
		},
		{
			name: "sample_2",
			data: `F-7
|#|
L-J`,
			expected: 50104,
		},
		{
			name: "sample_3",
			data: `..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........`,
			expected: 1853455,
		},
		{
			name: "sample_2_with_whitespace_and_blank_lines",
			data: `
  F-7  

  |#|
  L-J
`,
			expected: 50104,
		},
		{
			name:     "unresolved_single_dot",
			data:     `.`,
			expected: 0,
		},
		{
			name: "unresolved_zero_candidates_surrounded",
			data: `#.#
###`,
			expected: 0,
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Day9Part1(context.Background(), &pb.SolveRequest{Data: tc.data})
			if err != nil {
				t.Fatalf("Day9Part1 returned unexpected error: %v", err)
			}
			if resp.GetBigAnswer() != tc.expected {
				t.Fatalf("got %d, expected %d", resp.GetBigAnswer(), tc.expected)
			}
		})
	}
}

func TestDay9Part1InvalidInput(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{
			name: "empty",
			data: "",
		},
		{
			name: "whitespace_only",
			data: "  \n\t\n ",
		},
		{
			name: "non_rectangular",
			data: "F-7\n|#",
		},
		{
			name: "invalid_character",
			data: "F-7\n|X|\nL-J",
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Day9Part1(context.Background(), &pb.SolveRequest{Data: tc.data})
			if err == nil {
				t.Fatalf("expected error for %s, got response %v", tc.name, resp)
			}
		})
	}
}
