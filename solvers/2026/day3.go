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

// countRotatedTreeSquares scans pairs of trees and counts squares formed with the (+dc, -dr) bottom edge.
func countRotatedTreeSquares(grid [][]int) int64 {
	numRows := len(grid)
	if numRows == 0 {
		return 0
	}
	numCols := len(grid[0])

	var count int64
	for r1 := 0; r1 < numRows; r1++ {
		for c1 := 0; c1 < numCols; c1++ {
			if grid[r1][c1] != 1 {
				continue
			}

			for r2 := r1; r2 < numRows; r2++ {
				c2Start := 0
				if r2 == r1 {
					c2Start = c1 + 1
				}
				for c2 := c2Start; c2 < numCols; c2++ {
					if grid[r2][c2] != 1 {
						continue
					}

					dr := r2 - r1
					dc := c2 - c1
					r3, c3 := r1+dc, c1-dr
					r4, c4 := r2+dc, c2-dr

					if r3 >= 0 && r3 < numRows && c3 >= 0 && c3 < numCols &&
						r4 >= 0 && r4 < numRows && c4 >= 0 && c4 < numCols &&
						grid[r3][c3] == 1 && grid[r4][c4] == 1 {
						count++
					}
				}
			}
		}
	}

	return count / 2
}

func (s *Server) Day3Part2(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	grid, err := parseTreeGrid(req.GetData())
	if err != nil {
		return nil, err
	}

	return &pb.SolveResponse{BigAnswer: countRotatedTreeSquares(grid)}, nil
}
