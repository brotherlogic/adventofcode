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

// cloneDay9Grid returns a deep copy of a 2D byte grid.
func cloneDay9Grid(grid [][]byte) [][]byte {
	cloned := make([][]byte, len(grid))
	for y, row := range grid {
		cloned[y] = make([]byte, len(row))
		copy(cloned[y], row)
	}
	return cloned
}

// cloneDay9Ints returns a copy of an int slice.
func cloneDay9Ints(src []int) []int {
	dst := make([]int, len(src))
	copy(dst, src)
	return dst
}

// day9InitChains validates already-placed pipes and builds endpoint/length tables for open pipe chains.
func day9InitChains(grid [][]byte, totalNonObstructions int) (otherEnd []int, chainLen []int, solved bool, ok bool) {
	height := len(grid)
	width := len(grid[0])
	n := height * width

	otherEnd = make([]int, n)
	for i := range otherEnd {
		otherEnd[i] = -1
	}
	chainLen = make([]int, n)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			ch := grid[y][x]
			if ch == '.' || ch == '#' {
				continue
			}
			mask, valid := day9PipeMask(ch)
			if !valid {
				return nil, nil, false, false
			}
			for _, nb := range day9Neighbors(x, y) {
				if mask&nb.dir == 0 {
					continue
				}
				if nb.ny < 0 || nb.ny >= height || nb.nx < 0 || nb.nx >= width || grid[nb.ny][nb.nx] == '#' {
					return nil, nil, false, false
				}
				if grid[nb.ny][nb.nx] != '.' {
					nbMask, nbValid := day9PipeMask(grid[nb.ny][nb.nx])
					if !nbValid || nbMask&nb.opp == 0 {
						return nil, nil, false, false
					}
				}
			}
		}
	}

	seen := make([]bool, n)

	// Pass 1: trace all open chains starting from endpoints (degree < 2 among placed pipes).
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			ch := grid[y][x]
			if ch == '.' || ch == '#' {
				continue
			}
			c := y*width + x
			if seen[c] {
				continue
			}
			mask, _ := day9PipeMask(ch)
			var placed [2]int
			count := 0
			for _, nb := range day9Neighbors(x, y) {
				if mask&nb.dir != 0 && grid[nb.ny][nb.nx] != '.' {
					placed[count] = nb.ny*width + nb.nx
					count++
				}
			}
			if count == 2 {
				continue
			}

			seen[c] = true
			if count == 0 {
				otherEnd[c] = c
				chainLen[c] = 1
				continue
			}

			prev := c
			cur := placed[0]
			length := 1
			for {
				seen[cur] = true
				length++
				cx, cy := cur%width, cur/width
				cmask, _ := day9PipeMask(grid[cy][cx])
				nextIdx := -1
				for _, nb := range day9Neighbors(cx, cy) {
					if cmask&nb.dir != 0 && grid[nb.ny][nb.nx] != '.' {
						idx := nb.ny*width + nb.nx
						if idx != prev {
							nextIdx = idx
							break
						}
					}
				}
				if nextIdx == -1 {
					break
				}
				prev, cur = cur, nextIdx
			}
			otherEnd[c] = cur
			otherEnd[cur] = c
			chainLen[c] = length
			chainLen[cur] = length
		}
	}

	// Pass 2: check any remaining unvisited placed tiles (closed loops).
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			ch := grid[y][x]
			if ch == '.' || ch == '#' {
				continue
			}
			c := y*width + x
			if seen[c] {
				continue
			}

			mask, _ := day9PipeMask(ch)
			seen[c] = true
			length := 1
			cx, cy, fromDir := day9Step(x, y, day9FirstDir(mask))
			for {
				cur := cy*width + cx
				if cur == c {
					break
				}
				if seen[cur] {
					return nil, nil, false, false
				}
				seen[cur] = true
				length++
				cmask, _ := day9PipeMask(grid[cy][cx])
				nextDir := cmask ^ fromDir
				cx, cy, fromDir = day9Step(cx, cy, nextDir)
			}

			if length < totalNonObstructions {
				return nil, nil, false, false
			}
			if length == totalNonObstructions {
				return otherEnd, chainLen, true, true
			}
		}
	}

	return otherEnd, chainLen, false, true
}

// day9ClosesShortLoop reports whether placing cand at (x, y) closes a loop shorter than totalNonObstructions.
func day9ClosesShortLoop(grid [][]byte, otherEnd, chainLen []int, x, y int, cand byte, totalNonObstructions int) bool {
	width := len(grid[0])
	mask, _ := day9PipeMask(cand)

	var placed [2]int
	count := 0
	for _, nb := range day9Neighbors(x, y) {
		if mask&nb.dir != 0 && grid[nb.ny][nb.nx] != '.' {
			placed[count] = nb.ny*width + nb.nx
			count++
		}
	}

	if count == 2 && otherEnd[placed[0]] == placed[1] {
		return chainLen[placed[0]]+1 < totalNonObstructions
	}
	return false
}

// day9ValidPart2Candidates returns valid pipe candidates at (x, y), filtering out any that close a premature short loop.
func day9ValidPart2Candidates(grid [][]byte, otherEnd, chainLen []int, x, y int, totalNonObstructions int) []byte {
	base := day9ValidCandidates(grid, x, y)
	if len(base) == 0 {
		return nil
	}
	filtered := base[:0]
	for _, cand := range base {
		if !day9ClosesShortLoop(grid, otherEnd, chainLen, x, y, cand, totalNonObstructions) {
			filtered = append(filtered, cand)
		}
	}
	return filtered
}

// day9PlacePipeOnChain places cand at (x, y) and updates open chain endpoints/lengths, returning false if it closes a short loop.
func day9PlacePipeOnChain(grid [][]byte, otherEnd, chainLen []int, x, y int, cand byte, totalNonObstructions int) bool {
	width := len(grid[0])
	u := y*width + x
	mask, _ := day9PipeMask(cand)

	var placed [2]int
	count := 0
	for _, nb := range day9Neighbors(x, y) {
		if mask&nb.dir != 0 && grid[nb.ny][nb.nx] != '.' {
			placed[count] = nb.ny*width + nb.nx
			count++
		}
	}

	switch count {
	case 0:
		otherEnd[u] = u
		chainLen[u] = 1
	case 1:
		p0 := placed[0]
		e0 := otherEnd[p0]
		newLen := chainLen[p0] + 1
		otherEnd[e0] = u
		otherEnd[u] = e0
		chainLen[e0] = newLen
		chainLen[u] = newLen
	case 2:
		p0, p1 := placed[0], placed[1]
		if otherEnd[p0] == p1 {
			if chainLen[p0]+1 < totalNonObstructions {
				return false
			}
		} else {
			e0, e1 := otherEnd[p0], otherEnd[p1]
			newLen := chainLen[p0] + chainLen[p1] + 1
			otherEnd[e0] = e1
			otherEnd[e1] = e0
			chainLen[e0] = newLen
			chainLen[e1] = newLen
		}
	}

	grid[y][x] = cand
	return true
}

// tryResolveDay9TileStrict attempts to resolve an unknown '.' tile at (x, y) and recursively
// propagates to its orthogonal '.' neighbors, returning false if any checked '.' cell has 0 valid candidates
// or closes a premature short loop.
func tryResolveDay9TileStrict(grid [][]byte, otherEnd, chainLen []int, x, y, totalNonObstructions int) bool {
	if grid[y][x] != '.' {
		return true
	}

	candidates := day9ValidPart2Candidates(grid, otherEnd, chainLen, x, y, totalNonObstructions)
	if len(candidates) == 0 {
		return false
	}
	if len(candidates) != 1 {
		return true
	}

	if !day9PlacePipeOnChain(grid, otherEnd, chainLen, x, y, candidates[0], totalNonObstructions) {
		return false
	}

	height := len(grid)
	width := len(grid[0])
	for _, nb := range day9Neighbors(x, y) {
		if nb.ny >= 0 && nb.ny < height && nb.nx >= 0 && nb.nx < width && grid[nb.ny][nb.nx] == '.' {
			if !tryResolveDay9TileStrict(grid, otherEnd, chainLen, nb.nx, nb.ny, totalNonObstructions) {
				return false
			}
		}
	}
	return true
}

// propagateDay9Neighbors runs strict Part 1 resolution across the 4 orthogonal in-bounds '.' neighbors of (x, y).
func propagateDay9Neighbors(grid [][]byte, otherEnd, chainLen []int, x, y, totalNonObstructions int) bool {
	height := len(grid)
	width := len(grid[0])
	for _, nb := range day9Neighbors(x, y) {
		if nb.ny >= 0 && nb.ny < height && nb.nx >= 0 && nb.nx < width && grid[nb.ny][nb.nx] == '.' {
			if !tryResolveDay9TileStrict(grid, otherEnd, chainLen, nb.nx, nb.ny, totalNonObstructions) {
				return false
			}
		}
	}
	return true
}

// day9IsCompleteCircuit verifies that tracing from (startX, startY) forms a single loop covering all non-obstruction tiles.
func day9IsCompleteCircuit(grid [][]byte, startX, startY, totalNonObstructions int) bool {
	height := len(grid)
	width := len(grid[0])

	startMask, ok := day9PipeMask(grid[startY][startX])
	if !ok {
		return false
	}

	visited := make([][]bool, height)
	for y := 0; y < height; y++ {
		visited[y] = make([]bool, width)
	}
	visited[startY][startX] = true

	startOutDir := day9FirstDir(startMask)
	x, y, fromDir := day9Step(startX, startY, startOutDir)
	visitedCount := 1

	for {
		if x < 0 || x >= width || y < 0 || y >= height {
			return false
		}
		if x == startX && y == startY {
			return (startMask&fromDir != 0) && fromDir != startOutDir && visitedCount == totalNonObstructions
		}
		if visited[y][x] || grid[y][x] == '#' {
			return false
		}
		mask, ok := day9PipeMask(grid[y][x])
		if !ok || mask&fromDir == 0 {
			return false
		}
		visited[y][x] = true
		nextDir := mask ^ fromDir
		x, y, fromDir = day9Step(x, y, nextDir)
		visitedCount++
	}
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

// Day9Part2 completes the single circuit across all non-obstruction tiles via minimum-candidate backtracking with Part 1 propagation and returns its printing cost.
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

	otherEnd, chainLen, alreadySolved, ok := day9InitChains(grid, totalNonObstructions)
	if !ok {
		return nil, fmt.Errorf("no valid complete circuit found")
	}
	if alreadySolved {
		return &pb.SolveResponse{BigAnswer: day9BoardCost(grid)}, nil
	}

	var solve func(g [][]byte, curOtherEnd, curChainLen []int) ([][]byte, bool, error)
	solve = func(g [][]byte, curOtherEnd, curChainLen []int) ([][]byte, bool, error) {
		if err := ctx.Err(); err != nil {
			return nil, false, err
		}

		bestX, bestY := 0, 0
		var bestCands []byte
		hasBest := false

		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				if g[y][x] != '.' {
					continue
				}
				cands := day9ValidPart2Candidates(g, curOtherEnd, curChainLen, x, y, totalNonObstructions)
				if len(cands) == 0 {
					return nil, false, nil
				}
				if !hasBest || len(cands) < len(bestCands) {
					bestX, bestY = x, y
					bestCands = cands
					hasBest = true
				}
			}
		}

		if !hasBest {
			if day9IsCompleteCircuit(g, startX, startY, totalNonObstructions) {
				return g, true, nil
			}
			return nil, false, nil
		}

		for _, cand := range bestCands {
			nextGrid := cloneDay9Grid(g)
			nextOtherEnd := cloneDay9Ints(curOtherEnd)
			nextChainLen := cloneDay9Ints(curChainLen)
			if !day9PlacePipeOnChain(nextGrid, nextOtherEnd, nextChainLen, bestX, bestY, cand, totalNonObstructions) {
				continue
			}
			if !propagateDay9Neighbors(nextGrid, nextOtherEnd, nextChainLen, bestX, bestY, totalNonObstructions) {
				continue
			}
			solved, ok, err := solve(nextGrid, nextOtherEnd, nextChainLen)
			if err != nil {
				return nil, false, err
			}
			if ok {
				return solved, true, nil
			}
		}

		return nil, false, nil
	}

	solved, ok, err := solve(grid, otherEnd, chainLen)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("no valid complete circuit found")
	}

	return &pb.SolveResponse{BigAnswer: day9BoardCost(solved)}, nil
}
