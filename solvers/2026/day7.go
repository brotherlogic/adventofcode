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
	day7RuleBetweenInverse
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

func parseDay7Instructions(data string) (map[string][]day7Rule, error) {
	rules := make(map[string][]day7Rule)
	for _, rawLine := range strings.Split(data, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		name := fields[0]

		switch {
		case len(fields) == 4 && fields[1] == "is" && fields[2] == "at":
			x, y, err := parseDay7Coord(fields[3])
			if err != nil {
				return nil, fmt.Errorf("line %q: %w", line, err)
			}
			rules[name] = append(rules[name], day7Rule{kind: day7RuleAt, x: x, y: y})
		case len(fields) == 5 && fields[1] == "is" && fields[3] == "from":
			dx, dy, err := parseDay7Coord(fields[2])
			if err != nil {
				return nil, fmt.Errorf("line %q: %w", line, err)
			}
			rules[name] = append(rules[name], day7Rule{kind: day7RuleRelative, x: dx, y: dy, ref1: fields[4]})
			rules[fields[4]] = append(rules[fields[4]], day7Rule{kind: day7RuleRelative, x: -dx, y: -dy, ref1: name})
		case len(fields) == 6 && fields[1] == "is" && fields[2] == "between" && fields[4] == "and":
			rules[name] = append(rules[name], day7Rule{kind: day7RuleBetween, ref1: fields[3], ref2: fields[5]})
			rules[fields[3]] = append(rules[fields[3]], day7Rule{kind: day7RuleBetweenInverse, ref1: name, ref2: fields[5]})
			rules[fields[5]] = append(rules[fields[5]], day7Rule{kind: day7RuleBetweenInverse, ref1: name, ref2: fields[3]})
		default:
			return nil, fmt.Errorf("malformed instruction line %q", line)
		}
	}

	if len(rules) == 0 {
		return nil, fmt.Errorf("empty location instructions")
	}
	return rules, nil
}

func isDay7RuleReady(rule day7Rule, resolved map[string]day7Point) bool {
	switch rule.kind {
	case day7RuleAt:
		return true
	case day7RuleRelative:
		_, ok := resolved[rule.ref1]
		return ok
	case day7RuleBetween, day7RuleBetweenInverse:
		_, ok1 := resolved[rule.ref1]
		_, ok2 := resolved[rule.ref2]
		return ok1 && ok2
	default:
		return false
	}
}

func orderedDay7Rules(options []day7Rule, resolved map[string]day7Point) []day7Rule {
	ordered := make([]day7Rule, 0, len(options))
	for _, opt := range options {
		if isDay7RuleReady(opt, resolved) {
			ordered = append(ordered, opt)
		}
	}
	for _, opt := range options {
		if !isDay7RuleReady(opt, resolved) {
			ordered = append(ordered, opt)
		}
	}
	return ordered
}

type day7ResolveError struct {
	name    string
	summary string
}

func (e *day7ResolveError) Error() string {
	return e.summary
}

const (
	maxDay7TraceLines = 200
	maxDay7TraceBytes = 8192
)

func formatDay7Rule(rule day7Rule) string {
	switch rule.kind {
	case day7RuleAt:
		return fmt.Sprintf("at %d,%d", rule.x, rule.y)
	case day7RuleRelative:
		return fmt.Sprintf("%+d,%+d from %s", rule.x, rule.y, rule.ref1)
	case day7RuleBetween:
		return fmt.Sprintf("between %s and %s", rule.ref1, rule.ref2)
	case day7RuleBetweenInverse:
		return fmt.Sprintf("2*%s - %s", rule.ref1, rule.ref2)
	default:
		return "unknown"
	}
}

func solveDay7Target(data, target string) (*pb.SolveResponse, error) {
	rules, err := parseDay7Instructions(data)
	if err != nil {
		return nil, err
	}

	resolved := make(map[string]day7Point)
	visiting := make(map[string]bool)
	var path []string
	var trace []string
	traceBytes := 0
	traceTruncated := false
	addTrace := func(line string) {
		if len(trace) >= maxDay7TraceLines || traceBytes+len(line)+1 > maxDay7TraceBytes {
			traceTruncated = true
			return
		}
		trace = append(trace, line)
		traceBytes += len(line) + 1
	}

	var resolve func(name string) (day7Point, error)
	resolve = func(name string) (day7Point, error) {
		if pt, ok := resolved[name]; ok {
			return pt, nil
		}
		if visiting[name] {
			return day7Point{}, fmt.Errorf("dependency cycle detected at %q", name)
		}
		options, ok := rules[name]
		if !ok || len(options) == 0 {
			return day7Point{}, fmt.Errorf("undefined location %q", name)
		}
		visiting[name] = true
		defer delete(visiting, name)
		path = append(path, name)
		defer func() { path = path[:len(path)-1] }()

		branchSummaries := make([]string, 0, len(options))
		for _, rule := range orderedDay7Rules(options, resolved) {
			var pt day7Point
			var err error
			switch rule.kind {
			case day7RuleAt:
				pt = day7Point{x: rule.x, y: rule.y}
			case day7RuleRelative:
				var base day7Point
				base, err = resolve(rule.ref1)
				if err == nil {
					pt = day7Point{x: base.x + rule.x, y: base.y + rule.y}
				}
			case day7RuleBetween:
				var p1, p2 day7Point
				p1, err = resolve(rule.ref1)
				if err == nil {
					p2, err = resolve(rule.ref2)
					if err == nil {
						pt = day7Point{x: (p1.x + p2.x) / 2, y: (p1.y + p2.y) / 2}
					}
				}
			case day7RuleBetweenInverse:
				var mid, other day7Point
				mid, err = resolve(rule.ref1)
				if err == nil {
					other, err = resolve(rule.ref2)
					if err == nil {
						pt = day7Point{x: 2*mid.x - other.x, y: 2*mid.y - other.y}
					}
				}
			}

			ruleDesc := formatDay7Rule(rule)
			if err == nil {
				addTrace(fmt.Sprintf("OK   %s [%s] = %d,%d", strings.Join(path, " -> "), ruleDesc, pt.x, pt.y))
				resolved[name] = pt
				return pt, nil
			}

			reason := err.Error()
			if re, ok := err.(*day7ResolveError); ok {
				reason = fmt.Sprintf("failed to resolve %q", re.name)
			}
			addTrace(fmt.Sprintf("FAIL %s [%s]: %s", strings.Join(path, " -> "), ruleDesc, reason))
			branchSummaries = append(branchSummaries, fmt.Sprintf("[%s]: %s", ruleDesc, reason))
		}

		return day7Point{}, &day7ResolveError{
			name:    name,
			summary: fmt.Sprintf("unable to resolve location %q (%s)", name, strings.Join(branchSummaries, "; ")),
		}
	}

	pt, err := resolve(target)
	if err != nil {
		if len(trace) > 0 {
			if traceTruncated {
				trace = append(trace, "... (trace truncated)")
			}
			return nil, fmt.Errorf("%v\ntrace:\n%s", err, strings.Join(trace, "\n"))
		}
		return nil, err
	}

	return &pb.SolveResponse{
		StringAnswer: fmt.Sprintf("%d,%d", pt.x, pt.y),
	}, nil
}

func (s *Server) Day7Part1(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	return solveDay7Target(req.GetData(), "SHOVEL")
}

func (s *Server) Day7Part2(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	return solveDay7Target(req.GetData(), "X")
}
