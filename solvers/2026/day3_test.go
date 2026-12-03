package main

import (
	"context"
	"testing"

	pb "github.com/brotherlogic/adventofcode/proto"
)

func TestDay3Part1(t *testing.T) {
	tests := []struct {
		name     string
		data     string
		expected int64
	}{
		{
			name: "case1_outer_corners",
			data: `#...#
.....
.....
.....
#...#`,
			expected: 1,
		},
		{
			name: "case2_offset_corners",
			data: `.#..#
.....
.....
.#..#
.....`,
			expected: 1,
		},
		{
			name: "case3_adjacent_block",
			data: `.....
.....
.##..
.##..
.....`,
			expected: 1,
		},
		{
			name: "case4_dense_grid",
			data: `#.###
.##.#
##.##
.#.#.
.##.#`,
			expected: 1,
		},
		{
			name: "case5_outer_and_inner",
			data: `#..#
.##.
.##.
#..#`,
			expected: 2,
		},
		{
			name: "case6_overlapping_corners",
			data: `#...#
.....
..#.#
.....
#.#.#`,
			expected: 2,
		},
		{
			name: "case7_two_offset_squares",
			data: `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`,
			expected: 2,
		},
		{
			name: "case8_two_squares",
			data: `.##..
.##.#
.....
#.##.
..##.`,
			expected: 2,
		},
		{
			name: "case9_lattice",
			data: `#.#.#
.....
#.#.#
.....
#.#.#`,
			expected: 5,
		},
		{
			name: "case10_all_trees",
			data: `#####
#####
#####
#####
#####`,
			expected: 30,
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Solve(context.Background(), &pb.SolveRequest{
				Year: 2026,
				Day:  3,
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

func TestDay3Part1InvalidChar(t *testing.T) {
	server := &Server{}
	_, err := server.Solve(context.Background(), &pb.SolveRequest{
		Year: 2026,
		Day:  3,
		Part: 1,
		Data: "#.#\n.x.\n#.#",
	})
	if err == nil {
		t.Fatalf("Expected error for invalid grid character, got nil")
	}
}

func TestDay3Part1NonRectangular(t *testing.T) {
	server := &Server{}
	_, err := server.Solve(context.Background(), &pb.SolveRequest{
		Year: 2026,
		Day:  3,
		Part: 1,
		Data: "#.#\n#.",
	})
	if err == nil {
		t.Fatalf("Expected error for non-rectangular grid, got nil")
	}
}

func TestDay3Part2(t *testing.T) {
	tests := []struct {
		name     string
		data     string
		expected int64
	}{
		{
			name: "example_rotated",
			data: `.#...
....#
.....
#....
...#.`,
			expected: 1,
		},
		{
			name: "case1_lattice",
			data: `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`,
			expected: 6,
		},
		{
			name: "case2_rotated_lattice",
			data: `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`,
			expected: 6,
		},
		{
			name: "case3_dense_grid",
			data: `#.###
.##.#
##.##
.#.#.
.##.#`,
			expected: 5,
		},
		{
			name: "case4_all_trees",
			data: `#######
#######
#######
#######
#######
#######
#######`,
			expected: 196,
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Solve(context.Background(), &pb.SolveRequest{
				Year: 2026,
				Day:  3,
				Part: 2,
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
