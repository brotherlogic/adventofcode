package main

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	pb "github.com/brotherlogic/adventofcode/proto"
)

type numberCount struct {
	num   int64
	count int
}

// sortedNumberCounts parses newline-separated integers and returns distinct numbers sorted by descending count.
func sortedNumberCounts(data string) ([]numberCount, error) {
	counts := make(map[int64]int)

	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		num, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid integer %q: %w", line, err)
		}
		counts[num]++
	}

	if len(counts) < 3 {
		return nil, fmt.Errorf("expected at least 3 distinct integers, got %d", len(counts))
	}

	entries := make([]numberCount, 0, len(counts))
	for num, count := range counts {
		entries = append(entries, numberCount{num: num, count: count})
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].count > entries[j].count
	})

	return entries, nil
}

func (s *Server) Day1Part1(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	entries, err := sortedNumberCounts(req.GetData())
	if err != nil {
		return nil, err
	}

	answer := entries[0].num * entries[1].num * entries[2].num
	return &pb.SolveResponse{BigAnswer: answer}, nil
}

func (s *Server) Day1Part2(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	entries, err := sortedNumberCounts(req.GetData())
	if err != nil {
		return nil, err
	}

	n := len(entries)
	answer := entries[n-3].num * entries[n-2].num * entries[n-1].num
	return &pb.SolveResponse{BigAnswer: answer}, nil
}
