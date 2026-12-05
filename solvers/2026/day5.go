package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	pb "github.com/brotherlogic/adventofcode/proto"
)

type buttonKind int

const (
	btnAppend buttonKind = iota
	btnMul
	btnDiv
	btnReplace
	btnOct
	btnBksp
)

type microwaveButton struct {
	kind    buttonKind
	val     int64
	strVal  string
	fromStr string
	toStr   string
}

func parseNonNegInt(s string) (int64, error) {
	if s == "" {
		return 0, fmt.Errorf("empty integer")
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("invalid non-negative integer %q", s)
		}
	}
	return strconv.ParseInt(s, 10, 64)
}

func parseButton(token string) (microwaveButton, error) {
	if len(token) < 3 || token[0] != '[' || token[len(token)-1] != ']' {
		return microwaveButton{}, fmt.Errorf("invalid button token %q", token)
	}

	inner := token[1 : len(token)-1]
	switch {
	case inner == "oct":
		return microwaveButton{kind: btnOct}, nil
	case inner == "bksp":
		return microwaveButton{kind: btnBksp}, nil
	case strings.HasPrefix(inner, "*"):
		val, err := parseNonNegInt(inner[1:])
		if err != nil {
			return microwaveButton{}, fmt.Errorf("invalid multiply button %q: %w", token, err)
		}
		return microwaveButton{kind: btnMul, val: val}, nil
	case strings.HasPrefix(inner, "/"):
		val, err := parseNonNegInt(inner[1:])
		if err != nil {
			return microwaveButton{}, fmt.Errorf("invalid divide button %q: %w", token, err)
		}
		if val == 0 {
			return microwaveButton{}, fmt.Errorf("division by zero button %q", token)
		}
		return microwaveButton{kind: btnDiv, val: val}, nil
	case strings.Contains(inner, "->"):
		parts := strings.Split(inner, "->")
		if len(parts) != 2 {
			return microwaveButton{}, fmt.Errorf("invalid replace button %q", token)
		}
		if _, err := parseNonNegInt(parts[0]); err != nil {
			return microwaveButton{}, fmt.Errorf("invalid replace button %q: %w", token, err)
		}
		if _, err := parseNonNegInt(parts[1]); err != nil {
			return microwaveButton{}, fmt.Errorf("invalid replace button %q: %w", token, err)
		}
		return microwaveButton{kind: btnReplace, fromStr: parts[0], toStr: parts[1]}, nil
	default:
		val, err := parseNonNegInt(inner)
		if err != nil {
			return microwaveButton{}, fmt.Errorf("unknown button %q: %w", token, err)
		}
		return microwaveButton{kind: btnAppend, val: val, strVal: inner}, nil
	}
}

func parseButtons(data string) ([]microwaveButton, error) {
	fields := strings.Fields(data)
	buttons := make([]microwaveButton, 0, len(fields))
	for _, field := range fields {
		btn, err := parseButton(field)
		if err != nil {
			return nil, err
		}
		buttons = append(buttons, btn)
	}
	return buttons, nil
}

func (b microwaveButton) apply(cur int64) (int64, error) {
	switch b.kind {
	case btnAppend:
		if cur == 0 {
			return b.val, nil
		}
		return strconv.ParseInt(strconv.FormatInt(cur, 10)+b.strVal, 10, 64)
	case btnMul:
		return cur * b.val, nil
	case btnDiv:
		return cur / b.val, nil
	case btnReplace:
		replaced := strings.ReplaceAll(strconv.FormatInt(cur, 10), b.fromStr, b.toStr)
		return strconv.ParseInt(replaced, 10, 64)
	case btnOct:
		octStr := strconv.FormatInt(cur, 8)
		return strconv.ParseInt(octStr, 10, 64)
	case btnBksp:
		return cur / 10, nil
	default:
		return 0, fmt.Errorf("unknown button kind %d", b.kind)
	}
}

func reachableValues(buttons []microwaveButton, maxPresses int) (map[int64]bool, error) {
	seen := map[int64]bool{0: true}
	frontier := []int64{0}

	for press := 0; press < maxPresses; press++ {
		var nextFrontier []int64
		for _, cur := range frontier {
			for _, btn := range buttons {
				nextVal, err := btn.apply(cur)
				if err != nil {
					return nil, err
				}
				if !seen[nextVal] {
					seen[nextVal] = true
					nextFrontier = append(nextFrontier, nextVal)
				}
			}
		}
		frontier = nextFrontier
		if len(frontier) == 0 {
			break
		}
	}

	return seen, nil
}

// Day5Part1 computes the sum of unique values reachable in up to 3 microwave button presses.
func (s *Server) Day5Part1(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	buttons, err := parseButtons(req.GetData())
	if err != nil {
		return nil, err
	}
	if len(buttons) == 0 {
		return &pb.SolveResponse{BigAnswer: 0}, nil
	}

	seen, err := reachableValues(buttons, 3)
	if err != nil {
		return nil, err
	}

	var total int64
	for val := range seen {
		total += val
	}

	return &pb.SolveResponse{BigAnswer: total}, nil
}

func reachableValuesDFS(buttons []microwaveButton, maxVal int64) (map[int64]bool, error) {
	seen := map[int64]bool{0: true}

	var dfs func(cur int64) error
	dfs = func(cur int64) error {
		for _, btn := range buttons {
			nextVal, err := btn.apply(cur)
			if err != nil {
				return err
			}
			if nextVal > maxVal {
				continue
			}
			if !seen[nextVal] {
				seen[nextVal] = true
				if err := dfs(nextVal); err != nil {
					return err
				}
			}
		}
		return nil
	}

	if err := dfs(0); err != nil {
		return nil, err
	}

	return seen, nil
}

// Day5Part2 computes the sum of unique values up to 4 digits reachable with unlimited microwave button presses.
func (s *Server) Day5Part2(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	buttons, err := parseButtons(req.GetData())
	if err != nil {
		return nil, err
	}
	if len(buttons) == 0 {
		return &pb.SolveResponse{BigAnswer: 0}, nil
	}

	seen, err := reachableValuesDFS(buttons, 9999)
	if err != nil {
		return nil, err
	}

	var total int64
	for val := range seen {
		total += val
	}

	return &pb.SolveResponse{BigAnswer: total}, nil
}
