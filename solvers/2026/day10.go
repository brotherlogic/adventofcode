package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"strings"

	pb "github.com/brotherlogic/adventofcode/proto"
)

type day10Pos struct {
	x    int
	y    int
	dist int
}

// day10Dirs defines orthogonal movement steps in D, R, L, U order.
var day10Dirs = [4][2]int{
	{0, 1},
	{1, 0},
	{-1, 0},
	{0, -1},
}

// validateDay10Board verifies rectangular shape, allowed characters, and at least one robot.
func validateDay10Board(board [][]byte, boardNum int) error {
	width := len(board[0])
	robotCount := 0
	for rowIdx, row := range board {
		if len(row) != width {
			return fmt.Errorf("board %d: non-rectangular grid at row %d: expected width %d, got %d", boardNum, rowIdx+1, width, len(row))
		}
		for colIdx, ch := range row {
			switch ch {
			case '#', '.', 'S':
			case '@':
				robotCount++
			default:
				return fmt.Errorf("board %d: invalid character %q at row %d, col %d", boardNum, ch, rowIdx+1, colIdx+1)
			}
		}
	}
	if robotCount == 0 {
		return fmt.Errorf("board %d: no robots found", boardNum)
	}
	return nil
}

// parseDay10Boards splits the input on blank lines into validated rectangular boards.
func parseDay10Boards(data string) ([][][]byte, error) {
	var boards [][][]byte
	var curBoard [][]byte

	finalizeBoard := func() error {
		if len(curBoard) == 0 {
			return nil
		}
		if err := validateDay10Board(curBoard, len(boards)+1); err != nil {
			return err
		}
		boards = append(boards, curBoard)
		curBoard = nil
		return nil
	}

	for _, rawLine := range strings.Split(data, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			if err := finalizeBoard(); err != nil {
				return nil, err
			}
			continue
		}
		curBoard = append(curBoard, []byte(line))
	}

	if err := finalizeBoard(); err != nil {
		return nil, err
	}
	if len(boards) == 0 {
		return nil, fmt.Errorf("empty input")
	}
	return boards, nil
}

// day10ShortestPath computes the minimum number of orthogonal moves from (startX, startY) to any 'S'.
func day10ShortestPath(board [][]byte, startX, startY int) (int64, error) {
	height := len(board)
	width := len(board[0])

	visited := make([][]bool, height)
	for y := 0; y < height; y++ {
		visited[y] = make([]bool, width)
	}
	visited[startY][startX] = true

	queue := []day10Pos{{x: startX, y: startY, dist: 0}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for _, d := range day10Dirs {
			nx, ny := cur.x+d[0], cur.y+d[1]
			if nx < 0 || nx >= width || ny < 0 || ny >= height {
				continue
			}
			if visited[ny][nx] || board[ny][nx] == '#' {
				continue
			}
			if board[ny][nx] == 'S' {
				return int64(cur.dist + 1), nil
			}
			visited[ny][nx] = true
			queue = append(queue, day10Pos{x: nx, y: ny, dist: cur.dist + 1})
		}
	}

	return 0, fmt.Errorf("robot at (%d,%d) cannot reach any goal", startX, startY)
}

// Day10Part1 finds each robot's shortest path to a goal on every board and returns the product of board totals.
func (s *Server) Day10Part1(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	boards, err := parseDay10Boards(req.GetData())
	if err != nil {
		return nil, err
	}

	product := int64(1)
	for boardIdx, board := range boards {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		boardSum := int64(0)
		for y := 0; y < len(board); y++ {
			for x := 0; x < len(board[y]); x++ {
				if board[y][x] == '@' {
					steps, err := day10ShortestPath(board, x, y)
					if err != nil {
						return nil, fmt.Errorf("board %d: %w", boardIdx+1, err)
					}
					boardSum += steps
				}
			}
		}
		product *= boardSum
	}

	return &pb.SolveResponse{BigAnswer: product}, nil
}

type day10MultiState struct {
	positions []int
	dist      int
}

func encodeDay10Positions(positions []int) string {
	buf := make([]byte, len(positions)*4)
	for i, pos := range positions {
		binary.LittleEndian.PutUint32(buf[i*4:], uint32(pos))
	}
	return string(buf)
}

// day10ShortestUnisonPath finds the minimum unison moves for all robots to occupy 'S' simultaneously.
func day10ShortestUnisonPath(ctx context.Context, board [][]byte) (int64, error) {
	height := len(board)
	width := len(board[0])

	var startPositions []int
	allOnGoal := true
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if board[y][x] == '@' {
				startPositions = append(startPositions, y*width+x)
				allOnGoal = false
			}
		}
	}
	if allOnGoal {
		return 0, nil
	}

	visited := map[string]struct{}{
		encodeDay10Positions(startPositions): {},
	}
	queue := []day10MultiState{{positions: startPositions, dist: 0}}

	for head := 0; head < len(queue); head++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		cur := queue[head]
		queue[head] = day10MultiState{}

		for _, d := range day10Dirs {
			nextPositions := make([]int, len(cur.positions))
			allGoal := true
			for i, pos := range cur.positions {
				x := pos % width
				y := pos / width
				nx := x + d[0]
				ny := y + d[1]
				if nx < 0 || nx >= width || ny < 0 || ny >= height || board[ny][nx] == '#' {
					nx = x
					ny = y
				}
				nextPositions[i] = ny*width + nx
				if board[ny][nx] != 'S' {
					allGoal = false
				}
			}

			key := encodeDay10Positions(nextPositions)
			if _, seen := visited[key]; seen {
				continue
			}
			if allGoal {
				return int64(cur.dist + 1), nil
			}
			visited[key] = struct{}{}
			queue = append(queue, day10MultiState{positions: nextPositions, dist: cur.dist + 1})
		}
	}

	return 0, fmt.Errorf("robots cannot all reach goals simultaneously")
}

// Day10Part2 finds the minimum unison instruction count per board and returns the product across boards.
func (s *Server) Day10Part2(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	boards, err := parseDay10Boards(req.GetData())
	if err != nil {
		return nil, err
	}

	product := int64(1)
	for boardIdx, board := range boards {
		steps, err := day10ShortestUnisonPath(ctx, board)
		if err != nil {
			return nil, fmt.Errorf("board %d: %w", boardIdx+1, err)
		}
		product *= steps
	}

	return &pb.SolveResponse{BigAnswer: product}, nil
}
