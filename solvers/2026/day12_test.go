package main

import (
	"context"
	"testing"

	pb "github.com/brotherlogic/adventofcode/proto"
)

func TestDay12Part1(t *testing.T) {
	sample := `Room "T":

92tt9
2929t
TTt2T
ttt29
99t9t

##.##
##..#
..#..
#...#
##.##


Room "t":

t9tt9
9t2tt
t9t9t
tt22t
9tt29

##.##
##..#
..#..
#..##
##.##


Room "9":

92229
ttt9t
t2ttt
t9t29
9tt9t

##.##
###.#
..#..
#.###
##.##


Room "2":

92299
222t2
222t2
9t222
29229

##.##
#..##
..#..
##..#
##.##`

	server := &Server{}

	t.Run("sample", func(t *testing.T) {
		resp, err := server.Day12Part1(context.Background(), &pb.SolveRequest{Data: sample})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got, want := resp.GetBigAnswer(), int64(19472200); got != want {
			t.Fatalf("got %d, want %d", got, want)
		}
	})

	t.Run("sample_with_extra_whitespace", func(t *testing.T) {
		padded := "\n\n  " + sample + "\n\n   \t\n"
		resp, err := server.Day12Part1(context.Background(), &pb.SolveRequest{Data: padded})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got, want := resp.GetBigAnswer(), int64(19472200); got != want {
			t.Fatalf("got %d, want %d", got, want)
		}
	})

	t.Run("mundane_room_t_costs", func(t *testing.T) {
		grid := []string{
			"##.##",
			"##..#",
			"..#..",
			"#..##",
			"##.##",
		}
		costs := computeDay12MundaneCosts(grid, 5)

		if got := costs[day12Left][day12Bottom]; got != 5 {
			t.Fatalf("left->bottom: got %d, want 5", got)
		}
		if got := costs[day12Bottom][day12Left]; got != 5 {
			t.Fatalf("bottom->left: got %d, want 5", got)
		}
		if got := costs[day12Top][day12Right]; got != 5 {
			t.Fatalf("top->right: got %d, want 5", got)
		}
		if got := costs[day12Right][day12Top]; got != 5 {
			t.Fatalf("right->top: got %d, want 5", got)
		}

		unreachablePairs := [][2]day12Side{
			{day12Left, day12Right},
			{day12Right, day12Left},
			{day12Left, day12Top},
			{day12Top, day12Left},
			{day12Bottom, day12Top},
			{day12Top, day12Bottom},
			{day12Bottom, day12Right},
			{day12Right, day12Bottom},
		}
		for _, p := range unreachablePairs {
			if got := costs[p[0]][p[1]]; got >= 0 {
				t.Fatalf("expected unreachable for (%d, %d), got %d", p[0], p[1], got)
			}
		}
	})

	t.Run("synthetic_3x3_straight_horizontal", func(t *testing.T) {
		data := `Room "T":

TTT
TTT
TTT

###
...
###`
		resp, err := server.Day12Part1(context.Background(), &pb.SolveRequest{Data: data})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got, want := resp.GetBigAnswer(), int64(59048); got != want {
			t.Fatalf("got %d, want %d", got, want)
		}
	})

	invalidTests := []struct {
		name string
		data string
	}{
		{name: "empty", data: ""},
		{name: "whitespace_only", data: "   \n\t\n  "},
		{name: "malformed_header", data: "Room T:\nTTT\nTTT\nTTT\n###\n...\n###"},
		{name: "multi_char_room_name", data: "Room \"TT\":\nTTT\nTTT\nTTT\n###\n...\n###"},
		{name: "duplicate_room", data: "Room \"T\":\nTTT\nTTT\nTTT\n###\n...\n###\n\nRoom \"T\":\nTTT\nTTT\nTTT\n###\n...\n###"},
		{name: "missing_mundane_grid", data: "Room \"T\":\nTTT\nTTT\nTTT"},
		{name: "even_grid_size", data: "Room \"T\":\nTTTT\nTTTT\nTTTT\nTTTT\n####\n....\n....\n####"},
		{name: "mismatched_row_width", data: "Room \"T\":\nTTT\nTT\nTTT\n###\n...\n###"},
		{name: "invalid_mundane_char", data: "Room \"T\":\nTTT\nTTT\nTTT\n###\n.X.\n###"},
		{name: "undefined_recursive_room", data: "Room \"T\":\nTXT\nTTT\nTTT\n###\n...\n###"},
		{name: "missing_root_T", data: "Room \"A\":\nAAA\nAAA\nAAA\n###\n...\n###"},
		{name: "unreachable_right_to_left", data: "Room \"T\":\nTTT\nTTT\nTTT\n###\n.#.\n###"},
	}

	for _, tc := range invalidTests {
		t.Run("invalid_"+tc.name, func(t *testing.T) {
			if _, err := server.Day12Part1(context.Background(), &pb.SolveRequest{Data: tc.data}); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}
