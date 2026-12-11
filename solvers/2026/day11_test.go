package main

import (
	"context"
	"slices"
	"testing"

	pb "github.com/brotherlogic/adventofcode/proto"
)

func TestDay11Part1(t *testing.T) {
	sample := `acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359`

	tests := []struct {
		name     string
		data     string
		expected int64
	}{
		{
			name:     "sample",
			data:     sample,
			expected: 3545,
		},
		{
			name:     "sample_with_whitespace_and_blank_lines",
			data:     "\n  " + sample + "\n\n  \t \n",
			expected: 3545,
		},
		{
			name:     "strict_lt_equal_skipped",
			data:     "acc = acc + 10 if acc < 2026",
			expected: 2026,
		},
		{
			name:     "strict_gt_equal_skipped",
			data:     "acc = acc + 10 if acc > 2026",
			expected: 2026,
		},
		{
			name:     "strict_lt_triggered",
			data:     "acc = acc + 10 if acc < 2027",
			expected: 2036,
		},
		{
			name:     "strict_gt_triggered",
			data:     "acc = acc + 10 if acc > 2025",
			expected: 2036,
		},
		{
			name:     "sub_from_negative_values",
			data:     "acc = 1000 - acc\nacc = -500 - acc",
			expected: 526,
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Day11Part1(context.Background(), &pb.SolveRequest{Data: tc.data})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.GetBigAnswer() != tc.expected {
				t.Fatalf("got %d, want %d", resp.GetBigAnswer(), tc.expected)
			}
		})
	}

	invalidTests := []struct {
		name string
		data string
	}{
		{name: "empty", data: ""},
		{name: "whitespace_only", data: "   \n\t\n  "},
		{name: "unsupported_sub_op", data: "acc = acc - 5"},
		{name: "unsupported_mul_op", data: "acc = acc * 2"},
		{name: "unsupported_le_cond", data: "acc = acc + 1 if acc <= 2026"},
		{name: "unsupported_eq_cond", data: "acc = acc + 1 if acc == 2026"},
		{name: "wrong_variable", data: "x = x + 1"},
		{name: "non_integer_operand", data: "acc = acc + abc"},
		{name: "non_integer_threshold", data: "acc = acc + 1 if acc < xyz"},
		{name: "extra_trailing_tokens", data: "acc = acc + 1 extra"},
		{name: "malformed_conditional", data: "acc = acc + 1 when acc < 3000"},
	}

	for _, tc := range invalidTests {
		t.Run("invalid_"+tc.name, func(t *testing.T) {
			if _, err := server.Day11Part1(context.Background(), &pb.SolveRequest{Data: tc.data}); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay11Part2(t *testing.T) {
	sample := `acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359`

	tests := []struct {
		name     string
		data     string
		expected int64
	}{
		{
			name:     "sample",
			data:     sample,
			expected: 40,
		},
		{
			name:     "sample_with_whitespace_and_blank_lines",
			data:     "\n  " + sample + "\n\n  \t \n",
			expected: 40,
		},
		{
			name:     "unconditional_add",
			data:     "acc = acc + 10",
			expected: 1,
		},
		{
			name:     "unconditional_sub_from",
			data:     "acc = 1000 - acc",
			expected: 1,
		},
		{
			name:     "conditional_both_branches_valid",
			data:     "acc = acc + 10 if acc < 2020",
			expected: 2,
		},
		{
			name:     "conditional_strict_lt_boundary_equal",
			data:     "acc = acc + 10 if acc < 2026",
			expected: 2,
		},
		{
			name:     "conditional_taken_rejected_at_boundary",
			data:     "acc = acc + 10 if acc < 2016",
			expected: 1,
		},
		{
			name:     "conditional_gt_both_branches",
			data:     "acc = acc + -10 if acc > 2030",
			expected: 2,
		},
		{
			name:     "conditional_negative_starting_value",
			data:     "acc = 1000 - acc if acc < 0",
			expected: 2,
		},
		{
			name:     "unreachable_zero_solutions_lt",
			data:     "acc = acc + -10 if acc < 2030",
			expected: 0,
		},
		{
			name:     "unreachable_zero_solutions_gt",
			data:     "acc = 4000 - acc if acc > 2000",
			expected: 0,
		},
		{
			name:     "partial_range_split_add_lt",
			data:     "acc = acc + 10 if acc < 2385\nacc = 4769 - acc if acc < 2385\nacc = acc + -359",
			expected: 3,
		},
		{
			name:     "partial_range_split_sub_from_gt",
			data:     "acc = 4769 - acc if acc > 2384\nacc = 4769 - acc if acc < 2385\nacc = acc + -359",
			expected: 2,
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Day11Part2(context.Background(), &pb.SolveRequest{Data: tc.data})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.GetBigAnswer() != tc.expected {
				t.Fatalf("got %d, want %d", resp.GetBigAnswer(), tc.expected)
			}
		})
	}

	invalidTests := []struct {
		name string
		data string
	}{
		{name: "empty", data: ""},
		{name: "whitespace_only", data: "   \n\t\n  "},
		{name: "unsupported_sub_op", data: "acc = acc - 5"},
		{name: "unsupported_mul_op", data: "acc = acc * 2"},
		{name: "unsupported_le_cond", data: "acc = acc + 1 if acc <= 2026"},
		{name: "unsupported_eq_cond", data: "acc = acc + 1 if acc == 2026"},
		{name: "wrong_variable", data: "x = x + 1"},
		{name: "non_integer_operand", data: "acc = acc + abc"},
		{name: "non_integer_threshold", data: "acc = acc + 1 if acc < xyz"},
		{name: "extra_trailing_tokens", data: "acc = acc + 1 extra"},
		{name: "malformed_conditional", data: "acc = acc + 1 when acc < 3000"},
	}

	for _, tc := range invalidTests {
		t.Run("invalid_"+tc.name, func(t *testing.T) {
			if _, err := server.Day11Part2(context.Background(), &pb.SolveRequest{Data: tc.data}); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestMergeDay11Ranges(t *testing.T) {
	tests := []struct {
		name string
		in   []day11Range
		want []day11Range
	}{
		{
			name: "empty",
			in:   nil,
			want: nil,
		},
		{
			name: "single",
			in:   []day11Range{{lo: 2026, hi: 2026}},
			want: []day11Range{{lo: 2026, hi: 2026}},
		},
		{
			name: "unsorted_overlapping_contained_adjacent_disjoint",
			in: []day11Range{
				{lo: 10, hi: 12},
				{lo: 1, hi: 3},
				{lo: 4, hi: 5},
				{lo: 2, hi: 6},
				{lo: 12, hi: 15},
			},
			want: []day11Range{
				{lo: 1, hi: 6},
				{lo: 10, hi: 15},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := slices.Clone(tc.in)
			got := mergeDay11Ranges(in)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
