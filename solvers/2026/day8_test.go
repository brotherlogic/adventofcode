package main

import (
	"context"
	"testing"

	pb "github.com/brotherlogic/adventofcode/proto"
)

func TestDay8Part1(t *testing.T) {
	tests := []struct {
		name     string
		data     string
		expected string
	}{
		{
			name: "sample",
			data: `Seed: abcde
Password start: 60
Password length: 8`,
			expected: "dceacbed",
		},
		{
			name: "sample_with_whitespace_and_reordered_fields",
			data: `
  Password length :  8  

  Seed :   abcde
  Password start : 60
`,
			expected: "dceacbed",
		},
		{
			name: "seed_already_long_enough",
			data: `Seed: abcde
Password start: 2
Password length: 3`,
			expected: "bcd",
		},
		{
			name: "step_1_prefix",
			data: `Seed: abcde
Password start: 1
Password length: 6`,
			expected: "abcdea",
		},
		{
			name: "step_2_prefix",
			data: `Seed: abcde
Password start: 1
Password length: 8`,
			expected: "abcdeacb",
		},
		{
			name: "step_3_prefix",
			data: `Seed: abcde
Password start: 1
Password length: 11`,
			expected: "abcdeacbedc",
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Day8Part1(context.Background(), &pb.SolveRequest{Data: tc.data})
			if err != nil {
				t.Fatalf("Day8Part1 returned unexpected error: %v", err)
			}
			if resp.GetStringAnswer() != tc.expected {
				t.Fatalf("got %q, expected %q", resp.GetStringAnswer(), tc.expected)
			}
		})
	}
}

func TestDay8Part1InvalidInput(t *testing.T) {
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
			data: "  \n\t\n  ",
		},
		{
			name: "missing_seed",
			data: "Password start: 1\nPassword length: 2",
		},
		{
			name: "missing_password_start",
			data: "Seed: abcde\nPassword length: 2",
		},
		{
			name: "missing_password_length",
			data: "Seed: abcde\nPassword start: 1",
		},
		{
			name: "malformed_line_no_colon",
			data: "Seed abcde\nPassword start: 1\nPassword length: 2",
		},
		{
			name: "unknown_key",
			data: "Seed: abcde\nPassword start: 1\nPassword length: 2\nExtra: foo",
		},
		{
			name: "duplicate_key",
			data: "Seed: abcde\nSeed: xyz\nPassword start: 1\nPassword length: 2",
		},
		{
			name: "empty_seed_value",
			data: "Seed:   \nPassword start: 1\nPassword length: 2",
		},
		{
			name: "non_integer_password_start",
			data: "Seed: abcde\nPassword start: abc\nPassword length: 2",
		},
		{
			name: "non_integer_password_length",
			data: "Seed: abcde\nPassword start: 1\nPassword length: xyz",
		},
		{
			name: "password_start_zero",
			data: "Seed: abcde\nPassword start: 0\nPassword length: 2",
		},
		{
			name: "password_start_negative",
			data: "Seed: abcde\nPassword start: -1\nPassword length: 2",
		},
		{
			name: "password_length_zero",
			data: "Seed: abcde\nPassword start: 1\nPassword length: 0",
		},
		{
			name: "password_length_negative",
			data: "Seed: abcde\nPassword start: 1\nPassword length: -5",
		},
		{
			name: "seed_too_short_for_step",
			data: "Seed: a\nPassword start: 3\nPassword length: 1",
		},
	}

	server := &Server{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := server.Day8Part1(context.Background(), &pb.SolveRequest{Data: tc.data})
			if err == nil {
				t.Fatalf("expected error for %s, got response %v", tc.name, resp)
			}
		})
	}
}
