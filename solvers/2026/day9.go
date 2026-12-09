package main

import (
	"context"
	"fmt"
	"strings"

	pb "github.com/brotherlogic/adventofcode/proto"
)

const (
	dirUp uint8 = 1 << iota
	dirDown
	dirLeft
	dirRight
)

var day9PipeCandidates = []byte{'F', '7', 'L', 'J', '|', '-'}

// day9PipeMask returns the 2-direction connection bitmask for a pipe character.
func day9PipeMask(ch byte) (uint8, bool) {
	switch ch {
	case 'F':
		return dirDown | dirRight, true
	case '7':
		return dirDown | dirLeft, true
	case 'L':
		return dirUp | dirRight, true
	case 'J':
		return dirUp | dirLeft, true
	case '|':
		return dirUp | dirDown, true
	case '-':
		return dirLeft | dirRight, true
	default:
		return 0, false
	}
}

// day9PipeCost returns the printing microsecond cost for a pipe tile, or 0 for non-pipe tiles.
func day9PipeCost(ch byte) int64 {
	switch ch {
	case '|':
		return 2
	case '-':
		return 3
	case 'F':
		return 5
	case '7':
		return 7
	case 'L':
		return 11
	case 'J':
		return 13
	default:
		return 0
	}
}

// parseDay9Grid parses and validates a rectangular grid of Day 9 map tiles.
func parseDay9Grid(data string) ([][]byte, error) {
	var grid [][]byte
	width := -1

	for rowIdx, rawLine := range strings.Split(data, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if width == -1 {
			width = len(line)
		} else if len(line) != width {
			return nil, fmt.Errorf("non-rectangular grid at line %d: expected width %d, got %d", rowIdx+1, width, len(line))
		}

		row := make([]byte, len(line))
		for colIdx := 0; colIdx < len(line); colIdx++ {
			ch := line[colIdx]
			switch ch {
			case '#', '.', 'F', '7', 'L', 'J', '|', '-':
				row[colIdx] = ch
			default:
				return nil, fmt.Errorf("invalid character %q at line %d, col %d", ch, rowIdx+1, colIdx+1)
			}
		}
		grid = append(grid, row)
	}

	if len(grid) == 0 {
		return nil, fmt.Errorf("empty input")
	}

	return grid, nil
}

type day9Neighbor struct {
	nx  int
	ny  int
	dir uint8
	opp uint8
}

func day9Neighbors(x, y int) [4]day9Neighbor {
	return [4]day9Neighbor{
		{nx: x, ny: y - 1, dir: dirUp, opp: dirDown},
		{nx: x, ny: y + 1, dir: dirDown, opp: dirUp},
		{nx: x - 1, ny: y, dir: dirLeft, opp: dirRight},
		{nx: x + 1, ny: y, dir: dirRight, opp: dirLeft},
	}
}

// day9ValidCandidates returns all pipe types matching the 4 orthogonal neighbor constraints at (x, y).
func day9ValidCandidates(grid [][]byte, x, y int) []byte {
	height := len(grid)
	width := len(grid[0])

	var require, forbid uint8
	for _, nb := range day9Neighbors(x, y) {
		if nb.ny < 0 || nb.ny >= height || nb.nx < 0 || nb.nx >= width {
			forbid |= nb.dir
			continue
		}
		ch := grid[nb.ny][nb.nx]
		if ch == '.' {
			continue
		}
		if ch == '#' {
			forbid |= nb.dir
			continue
		}
		nbMask, _ := day9PipeMask(ch)
		if nbMask&nb.opp != 0 {
			require |= nb.dir
		} else {
			forbid |= nb.dir
		}
	}

	var candidates []byte
	for _, cand := range day9PipeCandidates {
		m, _ := day9PipeMask(cand)
		if (m&require == require) && (m&forbid == 0) {
			candidates = append(candidates, cand)
		}
	}
	return candidates
}

// tryResolveDay9Tile checks whether an unknown '.' tile at (x, y) has a unique valid pipe placement,
// and if placed, recursively re-checks its four orthogonal '.' neighbors.
func tryResolveDay9Tile(grid [][]byte, x, y int) {
	if grid[y][x] != '.' {
		return
	}

	candidates := day9ValidCandidates(grid, x, y)
	if len(candidates) != 1 {
		return
	}

	height := len(grid)
	width := len(grid[0])
	grid[y][x] = candidates[0]
	for _, nb := range day9Neighbors(x, y) {
		if nb.ny >= 0 && nb.ny < height && nb.nx >= 0 && nb.nx < width && grid[nb.ny][nb.nx] == '.' {
			tryResolveDay9Tile(grid, nb.nx, nb.ny)
		}
	}
}

// day9FillDeterministic runs Part 1's deterministic fill pass across all cells in the grid.
func day9FillDeterministic(grid [][]byte) {
	for y := 0; y < len(grid); y++ {
		for x := 0; x < len(grid[y]); x++ {
			if grid[y][x] == '.' {
				tryResolveDay9Tile(grid, x, y)
			}
		}
	}
}

// day9BoardCost computes the printing cost sum for all pipe tiles on the board.
func day9BoardCost(grid [][]byte) int64 {
	var total int64
	for y := 0; y < len(grid); y++ {
		for x := 0; x < len(grid[y]); x++ {
			if cost := day9PipeCost(grid[y][x]); cost > 0 {
				total += cost * (1 + int64(y) + 1000*int64(x))
			}
		}
	}
	return total
}

// day9Step advances one cell in dir and returns the destination coordinates and incoming direction bit.
func day9Step(x, y int, dir uint8) (nx, ny int, opp uint8) {
	switch dir {
	case dirUp:
		return x, y - 1, dirDown
	case dirDown:
		return x, y + 1, dirUp
	case dirLeft:
		return x - 1, y, dirRight
	case dirRight:
		return x + 1, y, dirLeft
	default:
		return x, y, 0
	}
}

// day9FirstDir picks one direction bit from a pipe's 2-direction mask.
func day9FirstDir(mask uint8) uint8 {
	for _, d := range []uint8{dirRight, dirDown, dirLeft, dirUp} {
		if mask&d != 0 {
			return d
		}
	}
	return 0
}

// Day9Part1 fills determinable '.' pipe tiles and returns the total printing cost in microseconds.
func (s *Server) Day9Part1(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	grid, err := parseDay9Grid(req.GetData())
	if err != nil {
		return nil, err
	}

	day9FillDeterministic(grid)

	return &pb.SolveResponse{BigAnswer: day9BoardCost(grid)}, nil
}

// Day9Part2 completes the single circuit across all non-obstruction tiles via DFS and returns its printing cost.
func (s *Server) Day9Part2(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	grid, err := parseDay9Grid(req.GetData())
	if err != nil {
		return nil, err
	}

	day9FillDeterministic(grid)

	height := len(grid)
	width := len(grid[0])

	startX, startY := 0, 0
	foundStart := false
	totalNonObstructions := 0
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if grid[y][x] != '#' {
				if !foundStart {
					startX, startY = x, y
					foundStart = true
				}
				totalNonObstructions++
			}
		}
	}
	if !foundStart {
		return nil, fmt.Errorf("no non-obstruction cells found")
	}

	visited := make([][]bool, height)
	for y := 0; y < height; y++ {
		visited[y] = make([]bool, width)
	}
	visited[startY][startX] = true

	var dfs func(x, y int, fromDir uint8, visitedCount int, startOutDir uint8) bool
	dfs = func(x, y int, fromDir uint8, visitedCount int, startOutDir uint8) bool {
		if x < 0 || x >= width || y < 0 || y >= height {
			return false
		}
		if x == startX && y == startY {
			startMask, ok := day9PipeMask(grid[startY][startX])
			return ok && (startMask&fromDir != 0) && fromDir != startOutDir && visitedCount == totalNonObstructions
		}
		if visited[y][x] || grid[y][x] == '#' {
			return false
		}

		if grid[y][x] != '.' {
			mask, ok := day9PipeMask(grid[y][x])
			if !ok || mask&fromDir == 0 {
				return false
			}
			visited[y][x] = true
			nextDir := mask ^ fromDir
			nx, ny, opp := day9Step(x, y, nextDir)
			if dfs(nx, ny, opp, visitedCount+1, startOutDir) {
				return true
			}
			visited[y][x] = false
			return false
		}

		for _, cand := range day9ValidCandidates(grid, x, y) {
			mask, _ := day9PipeMask(cand)
			if mask&fromDir == 0 {
				continue
			}
			grid[y][x] = cand
			visited[y][x] = true
			nextDir := mask ^ fromDir
			nx, ny, opp := day9Step(x, y, nextDir)
			if dfs(nx, ny, opp, visitedCount+1, startOutDir) {
				return true
			}
			visited[y][x] = false
			grid[y][x] = '.'
		}
		return false
	}

	solved := false
	if grid[startY][startX] == '.' {
		for _, cand := range day9ValidCandidates(grid, startX, startY) {
			grid[startY][startX] = cand
			mask, _ := day9PipeMask(cand)
			outDir := day9FirstDir(mask)
			nx, ny, opp := day9Step(startX, startY, outDir)
			if dfs(nx, ny, opp, 1, outDir) {
				solved = true
				break
			}
			grid[startY][startX] = '.'
		}
	} else {
		mask, _ := day9PipeMask(grid[startY][startX])
		outDir := day9FirstDir(mask)
		nx, ny, opp := day9Step(startX, startY, outDir)
		solved = dfs(nx, ny, opp, 1, outDir)
	}

	if !solved {
		return nil, fmt.Errorf("no valid complete circuit found")
	}

	return &pb.SolveResponse{BigAnswer: day9BoardCost(grid)}, nil
}
