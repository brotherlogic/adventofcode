package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	pb "github.com/brotherlogic/adventofcode/proto"
)

type day8Input struct {
	seed   string
	start  int
	length int
}

// parseDay8Input parses the Seed, Password start, and Password length lines from input data.
func parseDay8Input(data string) (day8Input, error) {
	var out day8Input
	var hasSeed, hasStart, hasLength bool
	lineCount := 0

	for rowIdx, rawLine := range strings.Split(data, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		lineCount++

		key, val, ok := strings.Cut(line, ":")
		if !ok {
			return day8Input{}, fmt.Errorf("line %d missing ':' separator: %q", rowIdx+1, line)
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)

		switch key {
		case "Seed":
			if hasSeed {
				return day8Input{}, fmt.Errorf("duplicate Seed on line %d", rowIdx+1)
			}
			if val == "" {
				return day8Input{}, fmt.Errorf("empty Seed on line %d", rowIdx+1)
			}
			out.seed = val
			hasSeed = true
		case "Password start":
			if hasStart {
				return day8Input{}, fmt.Errorf("duplicate Password start on line %d", rowIdx+1)
			}
			start, err := strconv.Atoi(val)
			if err != nil {
				return day8Input{}, fmt.Errorf("invalid Password start %q on line %d: %w", val, rowIdx+1, err)
			}
			if start < 1 {
				return day8Input{}, fmt.Errorf("Password start must be >= 1, got %d", start)
			}
			out.start = start
			hasStart = true
		case "Password length":
			if hasLength {
				return day8Input{}, fmt.Errorf("duplicate Password length on line %d", rowIdx+1)
			}
			length, err := strconv.Atoi(val)
			if err != nil {
				return day8Input{}, fmt.Errorf("invalid Password length %q on line %d: %w", val, rowIdx+1, err)
			}
			if length < 1 {
				return day8Input{}, fmt.Errorf("Password length must be >= 1, got %d", length)
			}
			out.length = length
			hasLength = true
		default:
			return day8Input{}, fmt.Errorf("unknown key %q on line %d", key, rowIdx+1)
		}
	}

	if lineCount == 0 {
		return day8Input{}, fmt.Errorf("empty input")
	}
	if !hasSeed {
		return day8Input{}, fmt.Errorf("missing Seed")
	}
	if !hasStart {
		return day8Input{}, fmt.Errorf("missing Password start")
	}
	if !hasLength {
		return day8Input{}, fmt.Errorf("missing Password length")
	}

	return out, nil
}

// Day8Part1 expands the seed string according to the Day 8 Part 1 specification and returns the password substring.
func (s *Server) Day8Part1(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	input, err := parseDay8Input(req.GetData())
	if err != nil {
		return nil, err
	}

	buf := []byte(input.seed)
	targetLen := (input.start - 1) + input.length

	for n := 1; len(buf) < targetLen; n++ {
		startIdx := n - 1
		if startIdx+n > len(buf) {
			return nil, fmt.Errorf("step %d requires %d characters from index %d, but string length is %d", n, n, startIdx+1, len(buf))
		}
		for i := startIdx + n - 1; i >= startIdx; i-- {
			buf = append(buf, buf[i])
		}
	}

	password := string(buf[input.start-1 : input.start-1+input.length])
	return &pb.SolveResponse{
		StringAnswer: password,
	}, nil
}
