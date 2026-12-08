package main

import (
	"context"
	"fmt"
	"strings"
	"testing"

	pb "github.com/brotherlogic/adventofcode/proto"
)

func buildDeepDiamondDAG(levels int, target string) string {
	var sb strings.Builder
	sb.WriteString("C0 is at 100,200\n")
	for i := 1; i <= levels; i++ {
		fmt.Fprintf(&sb, "A%d is +1,+0 from C%d\n", i, i-1)
		fmt.Fprintf(&sb, "B%d is -1,+0 from C%d\n", i, i-1)
		fmt.Fprintf(&sb, "C%d is between A%d and B%d\n", i, i, i)
	}
	fmt.Fprintf(&sb, "%s is +0,+0 from C%d\n", target, levels)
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
			data:     buildDeepDiamondDAG(50, "SHOVEL"),
			expected: "100,200",
		},
		{
			name: "duplicate_prefers_at_rule",
			data: `SHOVEL is +1,+0 from MISSING
SHOVEL is at 42,-7`,
			expected: "42,-7",
		},
		{
			name: "duplicate_prefers_resolved_from",
			data: `X is at 10,20
A is +0,+0 from X
B is +1,+1 from MISSING
B is +5,-3 from X
SHOVEL is between A and B`,
			expected: "12,18",
		},
		{
			name: "duplicate_prefers_resolved_between",
			data: `X is at 10,20
Y is at 30,40
A is between X and Y
B is +1,+1 from MISSING
B is between X and Y
SHOVEL is between A and B`,
			expected: "20,30",
		},
		{
			name: "duplicate_between_requires_both_resolved",
			data: `A is at 10,20
B is between A and MISSING
B is at 30,40
SHOVEL is between A and B`,
			expected: "20,30",
		},
		{
			name: "duplicate_multiple_ready_first_in_order",
			data: `SHOVEL is at 1,2
SHOVEL is at 9,9`,
			expected: "1,2",
		},
		{
			name: "duplicate_unreachable",
			data: `G is +1,+0 from MISSING1
G is +2,+0 from MISSING2
SHOVEL is at 3,4`,
			expected: "3,4",
		},
		{
			name: "inverted_from",
			data: `A is +3,-4 from SHOVEL
A is at 10,20`,
			expected: "7,24",
		},
		{
			name: "inverted_between_first",
			data: `M is between SHOVEL and B
M is at 10,20
B is at 14,16`,
			expected: "6,24",
		},
		{
			name: "inverted_between_second",
			data: `M is between A and SHOVEL
M is at 10,20
A is at 6,24`,
			expected: "14,16",
		},
		{
			name: "fallback_after_cycle_at_child",
			data: `SHOVEL is +1,+0 from A
A is +2,+3 from B
B is at 10,20`,
			expected: "13,23",
		},
		{
			name: "fallback_bubbles_up",
			data: `SHOVEL is +1,+0 from A
A is +1,+0 from DEADEND
SHOVEL is +2,+3 from B
B is at 10,20`,
			expected: "12,23",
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

func TestDay7Part1DuplicateRandomConsistent(t *testing.T) {
	data := `A is at 9,5
B is at 11,5
SHOVEL is +1,+0 from A
SHOVEL is -1,+0 from B`

	server := &Server{}
	for i := 0; i < 20; i++ {
		resp, err := server.Solve(context.Background(), &pb.SolveRequest{
			Year: 2026,
			Day:  7,
			Part: 1,
			Data: data,
		})
		if err != nil {
			t.Fatalf("iteration %d: Unable to solve: %v", i, err)
		}
		if resp.GetStringAnswer() != "10,5" {
			t.Fatalf("iteration %d: Expected %q, got %q", i, "10,5", resp.GetStringAnswer())
		}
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
		{name: "duplicate_all_unresolved_invalid", data: "SHOVEL is +1,+0 from MISSING1\nSHOVEL is +1,+0 from MISSING2"},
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

func TestDay7Part2(t *testing.T) {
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
X is between F and C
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

X   is between F and C
F is at 9960,13817
D is between E and B
`,
			expected: "10185,13797",
		},
		{
			name:     "direct_x",
			data:     "X is at -5,12",
			expected: "-5,12",
		},
		{
			name: "exact_midpoint_and_negative",
			data: `A is at 1,3
B is at 3,-5
X is between A and B`,
			expected: "2,-1",
		},
		{
			name:     "deep_diamond_dag",
			data:     buildDeepDiamondDAG(50, "X"),
			expected: "100,200",
		},
		{
			name: "duplicate_prefers_at_rule",
			data: `X is +1,+0 from MISSING
X is at 42,-7`,
			expected: "42,-7",
		},
		{
			name: "duplicate_prefers_resolved_from",
			data: `P is at 10,20
A is +0,+0 from P
B is +1,+1 from MISSING
B is +4,-2 from P
X is between A and B`,
			expected: "12,19",
		},
		{
			name: "duplicate_prefers_resolved_between",
			data: `P is at 10,20
Q is at 30,40
A is between P and Q
B is +1,+1 from MISSING
B is between P and Q
X is between A and B`,
			expected: "20,30",
		},
		{
			name: "duplicate_between_requires_both_resolved",
			data: `A is at 10,20
B is between A and MISSING
B is at 30,40
X is between A and B`,
			expected: "20,30",
		},
		{
			name: "duplicate_unreachable_and_ignores_shovel",
			data: `SHOVEL is +1,+0 from MISSING1
G is +2,+0 from MISSING2
X is at 3,4`,
			expected: "3,4",
		},
		{
			name: "inverted_from",
			data: `A is +3,-4 from X
A is at 10,20`,
			expected: "7,24",
		},
		{
			name: "inverted_between_first",
			data: `M is between X and B
M is at 10,20
B is at 14,16`,
			expected: "6,24",
		},
		{
			name: "inverted_between_second",
			data: `M is between A and X
M is at 10,20
A is at 6,24`,
			expected: "14,16",
		},
		{
			name: "fallback_after_cycle_at_child",
			data: `X is +1,+0 from A
A is +2,+3 from B
B is at 10,20`,
			expected: "13,23",
		},
		{
			name: "fallback_bubbles_up",
			data: `X is +1,+0 from A
A is +1,+0 from DEADEND
X is +2,+3 from B
B is at 10,20`,
			expected: "12,23",
		},
		{
			name: "coupled_free_variables",
			data: `GH is at 100,200
TFT is +274,-10 from VWMD
G is +274,-10 from JFH
GH is between VWMD and JFH
X is between G and TFT`,
			expected: "374,190",
		},
		{
			name: "coupled_simultaneous_system",
			data: `A is between X and Y
A is at 10,20
X is +4,-6 from Y`,
			expected: "12,17",
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Solve(context.Background(), &pb.SolveRequest{
				Year: 2026,
				Day:  7,
				Part: 2,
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

func TestDay7Part2DuplicateRandomConsistent(t *testing.T) {
	data := `A is at 9,5
B is at 11,5
X is +1,+0 from A
X is -1,+0 from B`

	server := &Server{}
	for i := 0; i < 20; i++ {
		resp, err := server.Solve(context.Background(), &pb.SolveRequest{
			Year: 2026,
			Day:  7,
			Part: 2,
			Data: data,
		})
		if err != nil {
			t.Fatalf("iteration %d: Unable to solve: %v", i, err)
		}
		if resp.GetStringAnswer() != "10,5" {
			t.Fatalf("iteration %d: Expected %q, got %q", i, "10,5", resp.GetStringAnswer())
		}
	}
}

func TestDay7Part2InvalidInput(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "empty", data: "  \n\t \n"},
		{name: "malformed_line", data: "A is somewhere 1,2"},
		{name: "bad_coord_count", data: "A is at 1,2,3"},
		{name: "non_integer_coord", data: "A is at 1,abc"},
		{name: "duplicate_all_unresolved_invalid", data: "X is +1,+0 from MISSING1\nX is +1,+0 from MISSING2"},
		{name: "missing_x", data: "SHOVEL is at 1,2"},
		{name: "undefined_reachable_dependency", data: "X is +1,+2 from MISSING"},
		{name: "direct_cycle", data: "X is +1,+1 from X"},
		{name: "indirect_cycle", data: "X is between A and B\nA is +1,+0 from B\nB is +0,+1 from A"},
		{name: "inconsistent_system", data: "X is at 1,2\nX is at 9,9"},
		{name: "non_integer_solution", data: "A is at 1,3\nB is at 2,-4\nX is between A and B"},
		{name: "underdetermined_target", data: "X is +1,+2 from Y"},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := server.Solve(context.Background(), &pb.SolveRequest{
				Year: 2026,
				Day:  7,
				Part: 2,
				Data: tc.data,
			})
			if err == nil {
				t.Fatalf("Expected error for invalid input %q, got nil", tc.data)
			}
		})
	}
}

func TestDay7FailureTrace(t *testing.T) {
	data := `MJ is -153,+197 from TBC
SHOVEL is +137,+36 from TBC
WG is between MJ and SGKTGN
WG is at 100,200`

	server := &Server{}
	_, err := server.Solve(context.Background(), &pb.SolveRequest{
		Year: 2026,
		Day:  7,
		Part: 1,
		Data: data,
	})
	if err == nil {
		t.Fatalf("Expected error, got nil")
	}

	msg := err.Error()
	expectedSubstrings := []string{
		"trace:",
		"FAIL SHOVEL -> TBC [+153,-197 from MJ]",
		`FAIL SHOVEL -> TBC [-137,-36 from SHOVEL]: dependency cycle detected at "SHOVEL"`,
		"OK   SHOVEL -> TBC -> MJ -> WG [at 100,200] = 100,200",
		"FAIL SHOVEL -> TBC -> MJ [2*WG - SGKTGN]",
	}
	for _, want := range expectedSubstrings {
		if !strings.Contains(msg, want) {
			t.Fatalf("Expected error message to contain %q, got:\n%s", want, msg)
		}
	}
}
