package main

import (
	"context"
	"testing"

	pb "github.com/brotherlogic/adventofcode/proto"
)

func TestDay5Part1(t *testing.T) {
	tests := []struct {
		name     string
		data     string
		expected int64
	}{
		{
			name:     "sample",
			data:     "[9] [*9] [/2] [1->9] [oct] [bksp]",
			expected: 4268,
		},
		{
			name:     "empty_input",
			data:     "  \n\t \n",
			expected: 0,
		},
		{
			name: "multiline_whitespace",
			data: `
[9]   [*9]
[/2] [1->9]
	[oct] [bksp]
`,
			expected: 4268,
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Solve(context.Background(), &pb.SolveRequest{
				Year: 2026,
				Day:  5,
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

func TestDay5Part1ReachableSet(t *testing.T) {
	buttons, err := parseButtons("[9] [*9] [/2] [1->9] [oct] [bksp]")
	if err != nil {
		t.Fatalf("parseButtons failed: %v", err)
	}

	got, err := reachableValues(buttons, 3)
	if err != nil {
		t.Fatalf("reachableValues failed: %v", err)
	}

	expectedValues := []int64{
		0, 1, 2, 4, 5, 8, 9, 11, 13, 36, 40, 49, 81, 89, 99, 119, 121, 143, 729, 819, 891, 999,
	}
	if len(got) != len(expectedValues) {
		t.Fatalf("Expected %d reachable values, got %d: %v", len(expectedValues), len(got), got)
	}
	for _, v := range expectedValues {
		if !got[v] {
			t.Fatalf("Missing expected reachable value %d; got %v", v, got)
		}
	}
}

func TestDay5Part1InvalidInput(t *testing.T) {
	invalidInputs := []string{
		"9",
		"[]",
		"[foo]",
		"[/0]",
		"[*]",
		"[1->]",
		"[->2]",
		"[1->2->3]",
		"[-5]",
		"[+5]",
		"[9",
	}

	server := &Server{}
	for _, data := range invalidInputs {
		t.Run(data, func(t *testing.T) {
			_, err := server.Solve(context.Background(), &pb.SolveRequest{
				Year: 2026,
				Day:  5,
				Part: 1,
				Data: data,
			})
			if err == nil {
				t.Fatalf("Expected error for invalid input %q, got nil", data)
			}
		})
	}
}

func TestDay5Part2(t *testing.T) {
	tests := []struct {
		name     string
		data     string
		expected int64
	}{
		{
			name:     "sample",
			data:     "[9] [*9] [/2] [1->9] [oct] [bksp]",
			expected: 35332647,
		},
		{
			name:     "four_digit_limit",
			data:     "[9]",
			expected: 11106,
		},
		{
			name:     "empty_input",
			data:     "  \n\t \n",
			expected: 0,
		},
		{
			name: "multiline_whitespace",
			data: `
[9]   [*9]
[/2] [1->9]
	[oct] [bksp]
`,
			expected: 35332647,
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Solve(context.Background(), &pb.SolveRequest{
				Year: 2026,
				Day:  5,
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

func TestDay5Part2InvalidInput(t *testing.T) {
	invalidInputs := []string{
		"9",
		"[]",
		"[foo]",
		"[/0]",
		"[*]",
		"[1->]",
		"[->2]",
		"[1->2->3]",
		"[-5]",
		"[+5]",
		"[9",
	}

	server := &Server{}
	for _, data := range invalidInputs {
		t.Run(data, func(t *testing.T) {
			_, err := server.Solve(context.Background(), &pb.SolveRequest{
				Year: 2026,
				Day:  5,
				Part: 2,
				Data: data,
			})
			if err == nil {
				t.Fatalf("Expected error for invalid input %q, got nil", data)
			}
		})
	}
}
