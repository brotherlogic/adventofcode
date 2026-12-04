package main

import (
	"context"
	"testing"

	pb "github.com/brotherlogic/adventofcode/proto"
)

func TestDay4Part1(t *testing.T) {
	tests := []struct {
		name     string
		data     string
		expected int64
	}{
		{
			name:     "rgbrgbrgbr",
			data:     "rgbrgbrgbr",
			expected: 3,
		},
		{
			name:     "question_rv",
			data:     "?rv",
			expected: 2,
		},
		{
			name:     "o??v???y",
			data:     "o??v???y",
			expected: 5,
		},
		{
			name:     "??bg?v??",
			data:     "??bg?v??",
			expected: 4,
		},
		{
			name:     "??b?????",
			data:     "??b?????",
			expected: 1,
		},
		{
			name:     "all_questions",
			data:     "???",
			expected: 1,
		},
		{
			name: "full_sample_set",
			data: `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`,
			expected: 16,
		},
		{
			name:     "empty_input",
			data:     "   \n\n  \t  \n",
			expected: 0,
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Solve(context.Background(), &pb.SolveRequest{
				Year: 2026,
				Day:  4,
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

func TestDay4Part1InvalidChar(t *testing.T) {
	server := &Server{}
	_, err := server.Solve(context.Background(), &pb.SolveRequest{
		Year: 2026,
		Day:  4,
		Part: 1,
		Data: "rgbx",
	})
	if err == nil {
		t.Fatalf("Expected error for invalid barcode character, got nil")
	}
}

func TestDay4Part2(t *testing.T) {
	tests := []struct {
		name     string
		data     string
		expected int64
	}{
		{
			name: "multi_line_sample",
			data: `rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`,
			expected: 16,
		},
		{
			name:     "single_line_compacted",
			data:     "rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r",
			expected: 16,
		},
		{
			name:     "empty_input",
			data:     "   \n\n  \t  \n",
			expected: 0,
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Solve(context.Background(), &pb.SolveRequest{
				Year: 2026,
				Day:  4,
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

func TestDay4Part2InvalidChar(t *testing.T) {
	server := &Server{}
	_, err := server.Solve(context.Background(), &pb.SolveRequest{
		Year: 2026,
		Day:  4,
		Part: 2,
		Data: "rro??\n?x",
	})
	if err == nil {
		t.Fatalf("Expected error for invalid barcode character, got nil")
	}
}
