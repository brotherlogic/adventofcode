package main

import (
	"context"
	"fmt"
	"strings"

	pb "github.com/brotherlogic/adventofcode/proto"
)

const (
	day2Waypoints  = "roygbv"
	day2Part2Order = "rvbgyo"
)

// buildWaypointGraph builds a directed weighted graph of rightward wrap-around step distances between waypoints.
func buildWaypointGraph(waypoints string) map[rune]map[rune]int64 {
	chars := []rune(waypoints)
	n := len(chars)
	graph := make(map[rune]map[rune]int64, n)

	for i, from := range chars {
		graph[from] = make(map[rune]int64, n)
		for j, to := range chars {
			dist := (j - i + n) % n
			if dist == 0 {
				dist = n
			}
			graph[from][to] = int64(dist)
		}
	}

	return graph
}

// computeDay2Distance computes the total rightward wrap-around step distance for a waypoint program starting at 'r'.
func computeDay2Distance(program string) (int64, error) {
	graph := buildWaypointGraph(day2Waypoints)
	current := 'r'
	var total int64

	for idx, target := range program {
		dist, ok := graph[current][target]
		if !ok {
			return 0, fmt.Errorf("invalid waypoint character %q at index %d", target, idx)
		}
		total += dist
		current = target
	}

	return total, nil
}

// rearrangeDay2Program validates all waypoint characters and groups them in the fixed r->v->b->g->y->o order.
func rearrangeDay2Program(program string) (string, error) {
	counts := make(map[rune]int, len(day2Waypoints))
	for _, ch := range day2Waypoints {
		counts[ch] = 0
	}

	for idx, ch := range program {
		if _, ok := counts[ch]; !ok {
			return "", fmt.Errorf("invalid waypoint character %q at index %d", ch, idx)
		}
		counts[ch]++
	}

	var b strings.Builder
	b.Grow(len(program))
	for _, ch := range day2Part2Order {
		for i := 0; i < counts[ch]; i++ {
			b.WriteRune(ch)
		}
	}

	return b.String(), nil
}

func (s *Server) Day2Part1(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	program := strings.TrimSpace(req.GetData())
	total, err := computeDay2Distance(program)
	if err != nil {
		return nil, err
	}

	return &pb.SolveResponse{BigAnswer: total}, nil
}

func (s *Server) Day2Part2(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	program := strings.TrimSpace(req.GetData())
	rearranged, err := rearrangeDay2Program(program)
	if err != nil {
		return nil, err
	}

	total, err := computeDay2Distance(rearranged)
	if err != nil {
		return nil, err
	}

	return &pb.SolveResponse{BigAnswer: total}, nil
}
