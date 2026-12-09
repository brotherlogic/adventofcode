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

// tryResolveDay9Tile checks whether an unknown '.' tile at (x, y) has a unique valid pipe placement,
// and if placed, recursively re-checks its four orthogonal '.' neighbors.
func tryResolveDay9Tile(grid [][]byte, x, y int) {
	if grid[y][x] != '.' {
		return
	}

	height := len(grid)
	width := len(grid[0])

	type neighborSpec struct {
		nx  int
		ny  int
		dir uint8
		opp uint8
	}
	neighbors := [4]neighborSpec{
		{nx: x, ny: y - 1, dir: dirUp, opp: dirDown},
		{nx: x, ny: y + 1, dir: dirDown, opp: dirUp},
		{nx: x - 1, ny: y, dir: dirLeft, opp: dirRight},
		{nx: x + 1, ny: y, dir: dirRight, opp: dirLeft},
	}

	var require, forbid uint8
	for _, nb := range neighbors {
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

	var matched byte
	matchCount := 0
	for _, cand := range day9PipeCandidates {
		m, _ := day9PipeMask(cand)
		if (m&require == require) && (m&forbid == 0) {
			matched = cand
			matchCount++
		}
	}

	if matchCount != 1 {
		return
	}

	grid[y][x] = matched
	for _, nb := range neighbors {
		if nb.ny >= 0 && nb.ny < height && nb.nx >= 0 && nb.nx < width && grid[nb.ny][nb.nx] == '.' {
			tryResolveDay9Tile(grid, nb.nx, nb.ny)
		}
	}
}

// Day9Part1 fills determinable '.' pipe tiles and returns the total printing cost in microseconds.
func (s *Server) Day9Part1(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	grid, err := parseDay9Grid(req.GetData())
	if err != nil {
		return nil, err
	}

	for y := 0; y < len(grid); y++ {
		for x := 0; x < len(grid[y]); x++ {
			if grid[y][x] == '.' {
				tryResolveDay9Tile(grid, x, y)
			}
		}
	}

	var total int64
	for y := 0; y < len(grid); y++ {
		for x := 0; x < len(grid[y]); x++ {
			if cost := day9PipeCost(grid[y][x]); cost > 0 {
				total += cost * (1 + int64(y) + 1000*int64(x))
			}
		}
	}

	return &pb.SolveResponse{BigAnswer: total}, nil
}
