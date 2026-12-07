package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	pb "github.com/brotherlogic/adventofcode/proto"
)

type day7Point struct {
	x, y int64
}

type day7RuleKind int

const (
	day7RuleAt day7RuleKind = iota
	day7RuleRelative
	day7RuleBetween
)

type day7Rule struct {
	kind day7RuleKind
	x, y int64
	ref1 string
	ref2 string
}

func parseDay7Coord(raw string) (int64, int64, error) {
	parts := strings.Split(raw, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid coordinate pair %q", raw)
	}
	x, err := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid x coordinate in %q: %w", raw, err)
	}
	y, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid y coordinate in %q: %w", raw, err)
	}
	return x, y, nil
}

func parseDay7Instructions(data string) (map[string]day7Rule, error) {
	rules := make(map[string]day7Rule)
	for _, rawLine := range strings.Split(data, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		name := fields[0]

		var rule day7Rule
		switch {
		case len(fields) == 4 && fields[1] == "is" && fields[2] == "at":
			x, y, err := parseDay7Coord(fields[3])
			if err != nil {
				return nil, fmt.Errorf("line %q: %w", line, err)
			}
			rule = day7Rule{kind: day7RuleAt, x: x, y: y}
		case len(fields) == 5 && fields[1] == "is" && fields[3] == "from":
			dx, dy, err := parseDay7Coord(fields[2])
			if err != nil {
				return nil, fmt.Errorf("line %q: %w", line, err)
			}
			rule = day7Rule{kind: day7RuleRelative, x: dx, y: dy, ref1: fields[4]}
		case len(fields) == 6 && fields[1] == "is" && fields[2] == "between" && fields[4] == "and":
			rule = day7Rule{kind: day7RuleBetween, ref1: fields[3], ref2: fields[5]}
		default:
			return nil, fmt.Errorf("malformed instruction line %q", line)
		}

		if _, exists := rules[name]; exists {
			return nil, fmt.Errorf("duplicate definition for location %q", name)
		}
		rules[name] = rule
	}

	if len(rules) == 0 {
		return nil, fmt.Errorf("empty location instructions")
	}
	return rules, nil
}

func (s *Server) Day7Part1(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	rules, err := parseDay7Instructions(req.GetData())
	if err != nil {
		return nil, err
	}

	resolved := make(map[string]day7Point)
	visiting := make(map[string]bool)

	var resolve func(name string) (day7Point, error)
	resolve = func(name string) (day7Point, error) {
		if pt, ok := resolved[name]; ok {
			return pt, nil
		}
		if visiting[name] {
			return day7Point{}, fmt.Errorf("dependency cycle detected at %q", name)
		}
		rule, ok := rules[name]
		if !ok {
			return day7Point{}, fmt.Errorf("undefined location %q", name)
		}

		visiting[name] = true
		defer delete(visiting, name)

		var pt day7Point
		switch rule.kind {
		case day7RuleAt:
			pt = day7Point{x: rule.x, y: rule.y}
		case day7RuleRelative:
			base, err := resolve(rule.ref1)
			if err != nil {
				return day7Point{}, err
			}
			pt = day7Point{x: base.x + rule.x, y: base.y + rule.y}
		case day7RuleBetween:
			p1, err := resolve(rule.ref1)
			if err != nil {
				return day7Point{}, err
			}
			p2, err := resolve(rule.ref2)
			if err != nil {
				return day7Point{}, err
			}
			pt = day7Point{x: (p1.x + p2.x) / 2, y: (p1.y + p2.y) / 2}
		}

		resolved[name] = pt
		return pt, nil
	}

	shovel, err := resolve("SHOVEL")
	if err != nil {
		return nil, err
	}

	return &pb.SolveResponse{
		StringAnswer: fmt.Sprintf("%d,%d", shovel.x, shovel.y),
	}, nil
}
