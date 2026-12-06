package main

import (
	"context"
	"fmt"
	"strings"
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

func buildSyntheticGridData(side int, placements map[int64][2]int) string {
	grid := make([][]int64, side)
	pos := make(map[int64][2]int, side*side)
	nextID := int64(1)
	for r := 0; r < side; r++ {
		grid[r] = make([]int64, side)
		for c := 0; c < side; c++ {
			grid[r][c] = nextID
			pos[nextID] = [2]int{r, c}
			nextID++
		}
	}

	for id, target := range placements {
		cur := pos[id]
		if cur == target {
			continue
		}
		other := grid[target[0]][target[1]]
		grid[target[0]][target[1]] = id
		grid[cur[0]][cur[1]] = other
		pos[id] = target
		pos[other] = cur
	}

	var lines []string
	for r := 0; r < side; r++ {
		for c := 0; c < side; c++ {
			var neighbors []string
			if c+1 < side {
				neighbors = append(neighbors, fmt.Sprintf("%d", grid[r][c+1]))
			}
			if r+1 < side {
				neighbors = append(neighbors, fmt.Sprintf("%d", grid[r+1][c]))
			}
			if len(neighbors) > 0 {
				lines = append(lines, fmt.Sprintf("%d-%s", grid[r][c], strings.Join(neighbors, ",")))
			}
		}
	}
	return strings.Join(lines, "\n")
}

func TestDay6Part2(t *testing.T) {
	sampleData := `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

	fiveByFiveData := `21-14,5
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
22-13`

	tests := []struct {
		name     string
		data     string
		anchor1  gridAnchor
		anchor2  gridAnchor
		anchor3  gridAnchor
		targetID int64
		expected string
	}{
		{
			name:     "sample",
			data:     sampleData,
			anchor1:  gridAnchor{id: 1, coord: gridPoint{x: 11, y: 20}},
			anchor2:  gridAnchor{id: 2, coord: gridPoint{x: 10, y: 22}},
			anchor3:  gridAnchor{id: 3, coord: gridPoint{x: 12, y: 20}},
			targetID: 7,
			expected: "12,22",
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
			anchor1:  gridAnchor{id: 1, coord: gridPoint{x: 11, y: 20}},
			anchor2:  gridAnchor{id: 2, coord: gridPoint{x: 10, y: 22}},
			anchor3:  gridAnchor{id: 3, coord: gridPoint{x: 12, y: 20}},
			targetID: 7,
			expected: "12,22",
		},
		{
			name:     "sample_rotated_90",
			data:     sampleData,
			anchor1:  gridAnchor{id: 1, coord: gridPoint{x: 10, y: 10}},
			anchor2:  gridAnchor{id: 2, coord: gridPoint{x: 12, y: 9}},
			anchor3:  gridAnchor{id: 3, coord: gridPoint{x: 10, y: 11}},
			targetID: 7,
			expected: "12,11",
		},
		{
			name:     "two_by_two",
			data:     "1-2,3\n4-2,3",
			anchor1:  gridAnchor{id: 1, coord: gridPoint{x: 0, y: 0}},
			anchor2:  gridAnchor{id: 2, coord: gridPoint{x: 1, y: 0}},
			anchor3:  gridAnchor{id: 3, coord: gridPoint{x: 0, y: 1}},
			targetID: 4,
			expected: "1,1",
		},
		{
			name:     "five_by_five",
			data:     fiveByFiveData,
			anchor1:  gridAnchor{id: 1, coord: gridPoint{x: 100, y: 200}},
			anchor2:  gridAnchor{id: 2, coord: gridPoint{x: 98, y: 198}},
			anchor3:  gridAnchor{id: 3, coord: gridPoint{x: 97, y: 199}},
			targetID: 13,
			expected: "101,197",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay6Part2(tc.data, tc.anchor1, tc.anchor2, tc.anchor3, tc.targetID)
			if err != nil {
				t.Fatalf("Unable to solve: %v", err)
			}
			if got != tc.expected {
				t.Fatalf("Expected %q, got %q", tc.expected, got)
			}
		})
	}

	t.Run("server_solve_part2_dispatch", func(t *testing.T) {
		data := buildSyntheticGridData(46, map[int64][2]int{
			1:    {10, 20},
			2:    {39, 2},
			3:    {15, 29},
			2026: {25, 25},
		})
		server := &Server{}
		resp, err := server.Solve(context.Background(), &pb.SolveRequest{
			Year: 2026,
			Day:  6,
			Part: 2,
			Data: data,
		})
		if err != nil {
			t.Fatalf("Unable to solve: %v", err)
		}
		if resp.GetStringAnswer() != "52,45" {
			t.Fatalf("Expected %q, got %q", "52,45", resp.GetStringAnswer())
		}
	})
}

func TestDay6Part2InvalidInput(t *testing.T) {
	sampleData := `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

	server := &Server{}
	serverTests := []struct {
		name string
		data string
	}{
		{name: "empty", data: "  \n\t \n"},
		{name: "malformed_line", data: "7 8"},
		{name: "non_square_count", data: "1-2\n2-3"},
		{name: "missing_target_2026", data: sampleData},
	}
	for _, tc := range serverTests {
		t.Run("server_"+tc.name, func(t *testing.T) {
			_, err := server.Solve(context.Background(), &pb.SolveRequest{
				Year: 2026,
				Day:  6,
				Part: 2,
				Data: tc.data,
			})
			if err == nil {
				t.Fatalf("Expected error for invalid input %q, got nil", tc.data)
			}
		})
	}

	helperTests := []struct {
		name     string
		anchor1  gridAnchor
		anchor2  gridAnchor
		anchor3  gridAnchor
		targetID int64
	}{
		{
			name:     "missing_anchor_id",
			anchor1:  gridAnchor{id: 99, coord: gridPoint{x: 11, y: 20}},
			anchor2:  gridAnchor{id: 2, coord: gridPoint{x: 10, y: 22}},
			anchor3:  gridAnchor{id: 3, coord: gridPoint{x: 12, y: 20}},
			targetID: 7,
		},
		{
			name:     "missing_target_id",
			anchor1:  gridAnchor{id: 1, coord: gridPoint{x: 11, y: 20}},
			anchor2:  gridAnchor{id: 2, coord: gridPoint{x: 10, y: 22}},
			anchor3:  gridAnchor{id: 3, coord: gridPoint{x: 12, y: 20}},
			targetID: 99,
		},
		{
			name:     "no_matching_orientation",
			anchor1:  gridAnchor{id: 1, coord: gridPoint{x: 11, y: 20}},
			anchor2:  gridAnchor{id: 2, coord: gridPoint{x: 10, y: 22}},
			anchor3:  gridAnchor{id: 3, coord: gridPoint{x: 99, y: 99}},
			targetID: 7,
		},
		{
			name:     "ambiguous_orientation",
			anchor1:  gridAnchor{id: 1, coord: gridPoint{x: 11, y: 20}},
			anchor2:  gridAnchor{id: 3, coord: gridPoint{x: 12, y: 20}},
			anchor3:  gridAnchor{id: 4, coord: gridPoint{x: 10, y: 20}},
			targetID: 7,
		},
	}
	for _, tc := range helperTests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := solveDay6Part2(sampleData, tc.anchor1, tc.anchor2, tc.anchor3, tc.targetID)
			if err == nil {
				t.Fatalf("Expected error for %s, got nil", tc.name)
			}
		})
	}
}
