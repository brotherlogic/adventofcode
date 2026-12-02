package main

import (
	"context"
	"fmt"
	"strings"

	pb "github.com/brotherlogic/adventofcode/proto"
)

const day2Waypoints = "roygbv"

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

func (s *Server) Day2Part1(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	graph := buildWaypointGraph(day2Waypoints)
	program := strings.TrimSpace(req.GetData())

	current := 'r'
	var total int64

	for idx, target := range program {
		dist, ok := graph[current][target]
		if !ok {
			return nil, fmt.Errorf("invalid waypoint character %q at index %d", target, idx)
		}
		total += dist
		current = target
	}

	return &pb.SolveResponse{BigAnswer: total}, nil
}
