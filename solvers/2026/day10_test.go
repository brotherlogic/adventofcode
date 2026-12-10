package main

import (
	"context"
	"testing"

	pb "github.com/brotherlogic/adventofcode/proto"
)

func TestDay10Part1(t *testing.T) {
	board1 := `###################
#@#...#@....#@....#
#.#.#.#.###.#.#####
#...#.#.#.#.#.#...#
#.#####.#.#.#.#.#.#
#....S#...#S#...#S#
###################`

	board2 := `#########################
#@..#.#@....#@..#.#@....#
#.###.#.#####.#.#.#####.#
#.....#.#...#.#.#.#.#...#
#####.#.#.###.###.#.#.###
#....S#....S#....S#....S#
#########################`

	board3 := `#########################
#@..#...#@....#.#@......#
#.#.#.#.#.#####.#.#.#####
#.#...#.#.#.....#.#.....#
#.#######.#.###.#.#####.#
#...#...#.#...#.#.#...#.#
#.#.#.###.###.#.#.###.#.#
#.#....S#.....#S#...#..S#
#########################`

	tests := []struct {
		name     string
		data     string
		expected int64
	}{
		{
			name:     "sample_all_boards",
			data:     board1 + "\n\n" + board2 + "\n\n" + board3,
			expected: 48384,
		},
		{
			name:     "sample_board_1",
			data:     board1,
			expected: 28,
		},
		{
			name:     "sample_board_2",
			data:     board2,
			expected: 36,
		},
		{
			name:     "sample_board_3",
			data:     board3,
			expected: 48,
		},
		{
			name: "sample_with_whitespace_and_blank_lines",
			data: "\n\n  " + board1 + "  \n\n\n\t" + board2 + "\n\n\n  " + board3 + "  \n\n",
			expected: 48384,
		},
		{
			name:     "traverses_other_robot_cell",
			data:     "#@@.S#",
			expected: 5,
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Day10Part1(context.Background(), &pb.SolveRequest{Data: tc.data})
			if err != nil {
				t.Fatalf("Day10Part1 returned unexpected error: %v", err)
			}
			if resp.GetBigAnswer() != tc.expected {
				t.Fatalf("got %d, expected %d", resp.GetBigAnswer(), tc.expected)
			}
		})
	}
}

func TestDay10Part1InvalidInput(t *testing.T) {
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
			data: "###\n#@S#\n###",
		},
		{
			name: "invalid_character",
			data: "######\n#@X.S#\n######",
		},
		{
			name: "no_robots",
			data: "#####\n#..S#\n#####",
		},
		{
			name: "unreachable_goal",
			data: "#####\n#@#S#\n#####",
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Day10Part1(context.Background(), &pb.SolveRequest{Data: tc.data})
			if err == nil {
				t.Fatalf("expected error for %s, got response %v", tc.name, resp)
			}
		})
	}
}

func TestDay10Part2(t *testing.T) {
	board1 := `###################
#@#...#@....#@....#
#.#.#.#.###.#.#####
#...#.#.#.#.#.#...#
#.#####.#.#.#.#.#.#
#....S#...#S#...#S#
###################`

	board2 := `#########################
#@..#.#@....#@..#.#@....#
#.###.#.#####.#.#.#####.#
#.....#.#...#.#.#.#.#...#
#####.#.#.###.###.#.#.###
#....S#....S#....S#....S#
#########################`

	board3 := `#########################
#@..#...#@....#.#@......#
#.#.#.#.#.#####.#.#.#####
#.#...#.#.#.....#.#.....#
#.#######.#.###.#.#####.#
#...#...#.#...#.#.#...#.#
#.#.#.###.###.#.#.###.#.#
#.#....S#.....#S#...#..S#
#########################`

	tests := []struct {
		name     string
		data     string
		expected int64
	}{
		{
			name:     "sample_all_boards",
			data:     board1 + "\n\n" + board2 + "\n\n" + board3,
			expected: 11424,
		},
		{
			name:     "sample_with_whitespace_and_blank_lines",
			data:     "\n\n  " + board1 + "  \n\n\n\t" + board2 + "\n\n\n  " + board3 + "  \n\n",
			expected: 11424,
		},
		{
			name:     "wall_ignore_alignment",
			data:     "######\n#@..S#\n######\n##@.S#\n######",
			expected: 3,
		},
		{
			name:     "shared_cell_and_goal",
			data:     "#####\n#@@S#\n#####",
			expected: 2,
		},
		{
			name:     "robot_moves_off_goal_and_back",
			data:     "#######\n#@S.###\n#######\n#@..S.#\n#######",
			expected: 5,
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Day10Part2(context.Background(), &pb.SolveRequest{Data: tc.data})
			if err != nil {
				t.Fatalf("Day10Part2 returned unexpected error: %v", err)
			}
			if resp.GetBigAnswer() != tc.expected {
				t.Fatalf("got %d, expected %d", resp.GetBigAnswer(), tc.expected)
			}
		})
	}
}

func TestDay10Part2InvalidInput(t *testing.T) {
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
			data: "###\n#@S#\n###",
		},
		{
			name: "invalid_character",
			data: "######\n#@X.S#\n######",
		},
		{
			name: "no_robots",
			data: "#####\n#..S#\n#####",
		},
		{
			name: "unreachable_goal",
			data: "#####\n#@#S#\n#####",
		},
		{
			name: "unreachable_simultaneous_goals",
			data: "#######\n#@S..##\n#######\n#@..S##\n#######",
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Day10Part2(context.Background(), &pb.SolveRequest{Data: tc.data})
			if err == nil {
				t.Fatalf("expected error for %s, got response %v", tc.name, resp)
			}
		})
	}
}
