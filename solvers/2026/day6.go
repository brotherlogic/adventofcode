package main

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	pb "github.com/brotherlogic/adventofcode/proto"
)

func addUniqueNeighbor(adj map[int64][]int64, u, v int64) {
	if !slices.Contains(adj[u], v) {
		adj[u] = append(adj[u], v)
	}
}

func parseConnections(data string) (map[int64][]int64, error) {
	adj := make(map[int64][]int64)
	lines := strings.Split(data, "\n")
	nonEmptyLines := 0

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		nonEmptyLines++

		parts := strings.Split(line, "-")
		if len(parts) != 2 {
			return nil, fmt.Errorf("malformed connection line %q", line)
		}

		left := strings.TrimSpace(parts[0])
		u, err := strconv.ParseInt(left, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid node ID %q in line %q: %w", left, line, err)
		}

		neighborTokens := strings.Split(parts[1], ",")
		if len(neighborTokens) == 0 {
			return nil, fmt.Errorf("missing neighbors in line %q", line)
		}

		for _, rawTok := range neighborTokens {
			tok := strings.TrimSpace(rawTok)
			if tok == "" {
				return nil, fmt.Errorf("empty neighbor entry in line %q", line)
			}
			v, err := strconv.ParseInt(tok, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("invalid neighbor ID %q in line %q: %w", tok, line, err)
			}
			if u == v {
				return nil, fmt.Errorf("self-loop detected on node %d in line %q", u, line)
			}
			addUniqueNeighbor(adj, u, v)
			addUniqueNeighbor(adj, v, u)
		}
	}

	if nonEmptyLines == 0 {
		return nil, fmt.Errorf("empty input")
	}

	return adj, nil
}

func findSharedUnplacedNeighbor(adj map[int64][]int64, a, b int64, placed map[int64]bool) (int64, error) {
	var matches []int64
	for _, n := range adj[a] {
		if !placed[n] && slices.Contains(adj[b], n) {
			matches = append(matches, n)
		}
	}
	if len(matches) != 1 {
		return 0, fmt.Errorf("expected 1 shared unplaced neighbor for (%d, %d), found %d", a, b, len(matches))
	}
	return matches[0], nil
}

func findRemainingUnplacedNeighbor(adj map[int64][]int64, a int64, placed map[int64]bool) (int64, error) {
	var matches []int64
	for _, n := range adj[a] {
		if !placed[n] {
			matches = append(matches, n)
		}
	}
	if len(matches) != 1 {
		return 0, fmt.Errorf("expected 1 unplaced neighbor for %d, found %d", a, len(matches))
	}
	return matches[0], nil
}

// Day6Part1 reconstructs the grid from a corner using diagonal layers and returns the center value.
func (s *Server) Day6Part1(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	adj, err := parseConnections(req.GetData())
	if err != nil {
		return nil, err
	}

	n := len(adj)
	side := int(math.Round(math.Sqrt(float64(n))))
	if n == 0 || side*side != n || side%2 != 1 || side < 3 {
		return nil, fmt.Errorf("node count %d does not form an odd square grid of size >= 3x3", n)
	}

	var corner int64
	foundCorner := false
	for node, neighbors := range adj {
		if len(neighbors) == 2 && (!foundCorner || node < corner) {
			corner = node
			foundCorner = true
		}
	}
	if !foundCorner {
		return nil, fmt.Errorf("no corner node with 2 neighbors found")
	}

	grid := make([][]int64, side)
	for i := range grid {
		grid[i] = make([]int64, side)
	}
	placed := make(map[int64]bool, n)

	grid[0][0] = corner
	grid[0][1] = adj[corner][0]
	grid[1][0] = adj[corner][1]
	placed[grid[0][0]] = true
	placed[grid[0][1]] = true
	placed[grid[1][0]] = true

	mid := side / 2
	for d := 2; d <= 2*mid; d++ {
		for r := 1; r < d; r++ {
			c := d - r
			val, err := findSharedUnplacedNeighbor(adj, grid[r-1][c], grid[r][c-1], placed)
			if err != nil {
				return nil, err
			}
			grid[r][c] = val
			placed[val] = true
			if r == mid && c == mid {
				return &pb.SolveResponse{BigAnswer: val}, nil
			}
		}

		topVal, err := findRemainingUnplacedNeighbor(adj, grid[0][d-1], placed)
		if err != nil {
			return nil, err
		}
		grid[0][d] = topVal
		placed[topVal] = true

		leftVal, err := findRemainingUnplacedNeighbor(adj, grid[d-1][0], placed)
		if err != nil {
			return nil, err
		}
		grid[d][0] = leftVal
		placed[leftVal] = true
	}

	return nil, fmt.Errorf("failed to reach center cell (%d, %d)", mid, mid)
}
