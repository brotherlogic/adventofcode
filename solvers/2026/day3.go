package main

import (
	"context"
	"fmt"
	"strings"

	pb "github.com/brotherlogic/adventofcode/proto"
)

// parseTreeGrid parses a rectangular grid of '.' (0) and '#' (1) from newline-separated trimmed lines.
func parseTreeGrid(data string) ([][]int, error) {
	var grid [][]int
	width := -1

	for rowIdx, rawLine := range strings.Split(data, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		runes := []rune(line)
		if width == -1 {
			width = len(runes)
		} else if len(runes) != width {
			return nil, fmt.Errorf("non-rectangular grid at line %d: expected width %d, got %d", rowIdx+1, width, len(runes))
		}

		row := make([]int, len(runes))
		for colIdx, ch := range runes {
			switch ch {
			case '.':
				row[colIdx] = 0
			case '#':
				row[colIdx] = 1
			default:
				return nil, fmt.Errorf("invalid character %q at line %d, col %d", ch, rowIdx+1, colIdx+1)
			}
		}
		grid = append(grid, row)
	}

	return grid, nil
}

// countTreeSquares scans the grid top-left to bottom-right and counts axis-aligned squares of 4 trees.
func countTreeSquares(grid [][]int) int64 {
	numRows := len(grid)
	if numRows == 0 {
		return 0
	}
	numCols := len(grid[0])

	var count int64
	for r := 0; r < numRows; r++ {
		for c1 := 0; c1 < numCols; c1++ {
			if grid[r][c1] != 1 {
				continue
			}

			for c2 := c1 + 1; c2 < numCols && r+(c2-c1) < numRows; c2++ {
				if grid[r][c2] != 1 {
					continue
				}

				d := c2 - c1
				if grid[r+d][c1] == 1 && grid[r+d][c2] == 1 {
					count++
				}
			}
		}
	}

	return count
}

func (s *Server) Day3Part1(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	grid, err := parseTreeGrid(req.GetData())
	if err != nil {
		return nil, err
	}

	return &pb.SolveResponse{BigAnswer: countTreeSquares(grid)}, nil
}
