package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	pb "github.com/brotherlogic/adventofcode/proto"
)

type day11Op int

const (
	day11OpAdd day11Op = iota
	day11OpSubFrom
)

type day11Cond int

const (
	day11CondNone day11Cond = iota
	day11CondLT
	day11CondGT
)

type day11Instruction struct {
	op   day11Op
	x    int64
	cond day11Cond
	y    int64
}

// parseDay11Instructions parses and validates all Day 11 instructions from input text.
func parseDay11Instructions(data string) ([]day11Instruction, error) {
	lines := strings.Split(data, "\n")
	var instructions []day11Instruction

	for lineIdx, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) != 5 && len(fields) != 9 {
			return nil, fmt.Errorf("line %d: unexpected token count %d in %q", lineIdx+1, len(fields), line)
		}
		if fields[0] != "acc" || fields[1] != "=" {
			return nil, fmt.Errorf("line %d: expected 'acc =' prefix in %q", lineIdx+1, line)
		}

		var inst day11Instruction
		switch {
		case fields[2] == "acc" && fields[3] == "+":
			x, err := strconv.ParseInt(fields[4], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("line %d: invalid integer operand %q: %w", lineIdx+1, fields[4], err)
			}
			inst.op = day11OpAdd
			inst.x = x
		case fields[3] == "-" && fields[4] == "acc":
			x, err := strconv.ParseInt(fields[2], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("line %d: invalid integer operand %q: %w", lineIdx+1, fields[2], err)
			}
			inst.op = day11OpSubFrom
			inst.x = x
		default:
			return nil, fmt.Errorf("line %d: unsupported instruction %q", lineIdx+1, line)
		}

		if len(fields) == 9 {
			if fields[5] != "if" || fields[6] != "acc" {
				return nil, fmt.Errorf("line %d: expected 'if acc' conditional in %q", lineIdx+1, line)
			}
			switch fields[7] {
			case "<":
				inst.cond = day11CondLT
			case ">":
				inst.cond = day11CondGT
			default:
				return nil, fmt.Errorf("line %d: unsupported conditional operator %q", lineIdx+1, fields[7])
			}
			y, err := strconv.ParseInt(fields[8], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("line %d: invalid conditional threshold %q: %w", lineIdx+1, fields[8], err)
			}
			inst.y = y
		}

		instructions = append(instructions, inst)
	}

	if len(instructions) == 0 {
		return nil, fmt.Errorf("empty input: no instructions found")
	}

	return instructions, nil
}

// Day11Part1 executes the accumulator program starting from 2026 and returns the final acc value.
func (s *Server) Day11Part1(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	instructions, err := parseDay11Instructions(req.GetData())
	if err != nil {
		return nil, err
	}

	acc := int64(2026)
	for _, inst := range instructions {
		switch inst.cond {
		case day11CondLT:
			if !(acc < inst.y) {
				continue
			}
		case day11CondGT:
			if !(acc > inst.y) {
				continue
			}
		}

		switch inst.op {
		case day11OpAdd:
			acc = acc + inst.x
		case day11OpSubFrom:
			acc = inst.x - acc
		}
	}

	return &pb.SolveResponse{BigAnswer: acc}, nil
}

// Day11Part2 works backwards from 2026 to count all initial acc values that produce 2026.
func (s *Server) Day11Part2(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	instructions, err := parseDay11Instructions(req.GetData())
	if err != nil {
		return nil, err
	}

	possible := map[int64]struct{}{2026: {}}
	for i := len(instructions) - 1; i >= 0; i-- {
		inst := instructions[i]
		next := make(map[int64]struct{}, len(possible))
		for v := range possible {
			var prev int64
			switch inst.op {
			case day11OpAdd:
				prev = v - inst.x
			case day11OpSubFrom:
				prev = inst.x - v
			}

			switch inst.cond {
			case day11CondNone:
				next[prev] = struct{}{}
			case day11CondLT:
				if prev < inst.y {
					next[prev] = struct{}{}
				}
				if !(v < inst.y) {
					next[v] = struct{}{}
				}
			case day11CondGT:
				if prev > inst.y {
					next[prev] = struct{}{}
				}
				if !(v > inst.y) {
					next[v] = struct{}{}
				}
			}
		}
		possible = next
	}

	return &pb.SolveResponse{BigAnswer: int64(len(possible))}, nil
}
