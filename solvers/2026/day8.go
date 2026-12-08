package main

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	pb "github.com/brotherlogic/adventofcode/proto"
)

const (
	day8Part2StartOffset int64 = 100000000000000
	maxDay8TriangleN     int64 = 4294967295
)

type day8Input struct {
	seed   string
	start  int64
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
			start, err := strconv.ParseInt(val, 10, 64)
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
	targetLen := (input.start - 1) + int64(input.length)

	for n := 1; int64(len(buf)) < targetLen; n++ {
		startIdx := n - 1
		if startIdx+n > len(buf) {
			return nil, fmt.Errorf("step %d requires %d characters from index %d, but string length is %d", n, n, startIdx+1, len(buf))
		}
		for i := startIdx + n - 1; i >= startIdx; i-- {
			buf = append(buf, buf[i])
		}
	}

	password := string(buf[input.start-1 : input.start-1+int64(input.length)])
	return &pb.SolveResponse{
		StringAnswer: password,
	}, nil
}

// day8Triangle returns the k-th triangle number k*(k+1)/2 without intermediate int64 overflow up to maxDay8TriangleN.
func day8Triangle(k int64) int64 {
	if k%2 == 0 {
		return (k / 2) * (k + 1)
	}
	return k * ((k + 1) / 2)
}

// findDay8Step finds the smallest step n >= 1 whose cumulative appended length T(n) exceeds rem.
func findDay8Step(rem int64) (int64, error) {
	if rem >= day8Triangle(maxDay8TriangleN) {
		return 0, fmt.Errorf("index offset %d exceeds maximum supported step range", rem)
	}
	lo, hi := int64(1), maxDay8TriangleN
	for lo < hi {
		mid := lo + (hi-lo)/2
		if day8Triangle(mid) > rem {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo, nil
}

// resolveDay8Char resolves the 0-based character index in the expanded Day 8 string backwards to the seed.
func resolveDay8Char(seed string, idx int64) (byte, error) {
	seedLen := int64(len(seed))
	for idx >= seedLen {
		n, err := findDay8Step(idx - seedLen)
		if err != nil {
			return 0, err
		}
		prevLen := seedLen + day8Triangle(n-1)
		if 2*n-1 > prevLen {
			return 0, fmt.Errorf("step %d requires %d characters from index %d, but string length is %d", n, n, n, prevLen)
		}
		offset := idx - prevLen
		idx = (2*n - 2) - offset
	}
	return seed[idx], nil
}

// solveDay8Backward resolves the password substring starting at (input.start + startOffset) backwards to the seed.
func solveDay8Backward(input day8Input, startOffset int64) (string, error) {
	if input.start > math.MaxInt64-startOffset {
		return "", fmt.Errorf("effective Password start overflows int64")
	}
	effectiveStart := input.start + startOffset
	firstIdx := effectiveStart - 1
	if firstIdx > math.MaxInt64-int64(input.length-1) {
		return "", fmt.Errorf("target password end index overflows int64")
	}
	lastIdx := firstIdx + int64(input.length-1)

	seedLen := int64(len(input.seed))
	if lastIdx >= seedLen {
		maxN, err := findDay8Step(lastIdx - seedLen)
		if err != nil {
			return "", err
		}
		checkSteps := maxN
		if checkSteps > 3 {
			checkSteps = 3
		}
		for n := int64(1); n <= checkSteps; n++ {
			prevLen := seedLen + day8Triangle(n-1)
			if 2*n-1 > prevLen {
				return "", fmt.Errorf("step %d requires %d characters from index %d, but string length is %d", n, n, n, prevLen)
			}
		}
	}

	out := make([]byte, input.length)
	for i := 0; i < input.length; i++ {
		ch, err := resolveDay8Char(input.seed, firstIdx+int64(i))
		if err != nil {
			return "", err
		}
		out[i] = ch
	}
	return string(out), nil
}

// Day8Part2 resolves the shifted password substring backwards without constructing the full expanded string.
func (s *Server) Day8Part2(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	input, err := parseDay8Input(req.GetData())
	if err != nil {
		return nil, err
	}

	password, err := solveDay8Backward(input, day8Part2StartOffset)
	if err != nil {
		return nil, err
	}

	return &pb.SolveResponse{
		StringAnswer: password,
	}, nil
}
