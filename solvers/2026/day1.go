package main

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	pb "github.com/brotherlogic/adventofcode/proto"
)

func (s *Server) Day1Part1(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	counts := make(map[int64]int)

	for _, line := range strings.Split(req.GetData(), "\n") {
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

	type numberCount struct {
		num   int64
		count int
	}

	entries := make([]numberCount, 0, len(counts))
	for num, count := range counts {
		entries = append(entries, numberCount{num: num, count: count})
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].count > entries[j].count
	})

	answer := entries[0].num * entries[1].num * entries[2].num
	return &pb.SolveResponse{BigAnswer: answer}, nil
}
