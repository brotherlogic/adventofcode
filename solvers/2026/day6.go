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

type gridPoint struct {
	x int64
	y int64
}

type gridAnchor struct {
	id    int64
	coord gridPoint
}

type gridOrientation struct {
	swap  bool
	signX int64
	signY int64
}

func (o gridOrientation) apply(d gridPoint) gridPoint {
	x, y := d.x, d.y
	if o.swap {
		x, y = d.y, d.x
	}
	return gridPoint{x: o.signX * x, y: o.signY * y}
}

func subPoint(a, b gridPoint) gridPoint {
	return gridPoint{x: a.x - b.x, y: a.y - b.y}
}

func buildFullGrid(adj map[int64][]int64) ([][]int64, error) {
	n := len(adj)
	side := int(math.Round(math.Sqrt(float64(n))))
	if n == 0 || side*side != n || side < 2 {
		return nil, fmt.Errorf("node count %d does not form a square grid of size >= 2x2", n)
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

	for d := 2; d <= 2*(side-1); d++ {
		rStart := max(1, d-(side-1))
		rEnd := min(d-1, side-1)
		for r := rStart; r <= rEnd; r++ {
			c := d - r
			val, err := findSharedUnplacedNeighbor(adj, grid[r-1][c], grid[r][c-1], placed)
			if err != nil {
				return nil, err
			}
			grid[r][c] = val
			placed[val] = true
		}

		if d < side {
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
	}

	return grid, nil
}

func solveDay6Part2(data string, anchor1, anchor2, anchor3 gridAnchor, targetID int64) (string, error) {
	adj, err := parseConnections(data)
	if err != nil {
		return "", err
	}

	grid, err := buildFullGrid(adj)
	if err != nil {
		return "", err
	}

	pos := make(map[int64]gridPoint, len(adj))
	for r, row := range grid {
		for c, id := range row {
			pos[id] = gridPoint{x: int64(c), y: int64(r)}
		}
	}

	for _, id := range []int64{anchor1.id, anchor2.id, anchor3.id, targetID} {
		if _, ok := pos[id]; !ok {
			return "", fmt.Errorf("node ID %d not found in reconstructed grid", id)
		}
	}

	gridD2 := subPoint(pos[anchor2.id], pos[anchor1.id])
	gridD3 := subPoint(pos[anchor3.id], pos[anchor1.id])
	gridDTarget := subPoint(pos[targetID], pos[anchor1.id])

	realD2 := subPoint(anchor2.coord, anchor1.coord)
	realD3 := subPoint(anchor3.coord, anchor1.coord)

	var matches []gridOrientation
	for _, swap := range []bool{false, true} {
		for _, signX := range []int64{1, -1} {
			for _, signY := range []int64{1, -1} {
				o := gridOrientation{swap: swap, signX: signX, signY: signY}
				if o.apply(gridD2) == realD2 && o.apply(gridD3) == realD3 {
					matches = append(matches, o)
				}
			}
		}
	}

	if len(matches) != 1 {
		return "", fmt.Errorf("expected 1 matching grid orientation, found %d", len(matches))
	}

	realDTarget := matches[0].apply(gridDTarget)
	targetCoord := gridPoint{
		x: anchor1.coord.x + realDTarget.x,
		y: anchor1.coord.y + realDTarget.y,
	}
	return fmt.Sprintf("%d,%d", targetCoord.x, targetCoord.y), nil
}

// Day6Part2 reconstructs the full grid, matches orientation using 3 known coordinates, and locates light 2026.
func (s *Server) Day6Part2(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	ans, err := solveDay6Part2(
		req.GetData(),
		gridAnchor{id: 1, coord: gridPoint{x: 47, y: 30}},
		gridAnchor{id: 2, coord: gridPoint{x: 29, y: 59}},
		gridAnchor{id: 3, coord: gridPoint{x: 56, y: 35}},
		2026,
	)
	if err != nil {
		return nil, err
	}
	return &pb.SolveResponse{StringAnswer: ans}, nil
}
