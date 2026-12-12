package main

import (
	"container/heap"
	"context"
	"fmt"
	"strings"

	pb "github.com/brotherlogic/adventofcode/proto"
)

type day12Side int

const (
	day12Top day12Side = iota
	day12Right
	day12Bottom
	day12Left
)

type day12Room struct {
	name      byte
	recursive []string
	mundane   []string
}

type day12Costs [4][4]int64

func newDay12Costs() day12Costs {
	var c day12Costs
	for i := range c {
		for j := range c[i] {
			c[i][j] = -1
		}
	}
	return c
}

func day12OppositeSide(s day12Side) day12Side {
	return day12Side((int(s) + 2) % 4)
}

func day12SideDelta(s day12Side) (int, int) {
	switch s {
	case day12Top:
		return -1, 0
	case day12Right:
		return 0, 1
	case day12Bottom:
		return 1, 0
	case day12Left:
		return 0, -1
	default:
		panic(fmt.Sprintf("invalid day12Side: %d", s))
	}
}

func day12SideMidpoint(s day12Side, n int) (int, int) {
	mid := n / 2
	switch s {
	case day12Top:
		return 0, mid
	case day12Right:
		return mid, n - 1
	case day12Bottom:
		return n - 1, mid
	case day12Left:
		return mid, 0
	default:
		panic(fmt.Sprintf("invalid day12Side: %d", s))
	}
}

type day12PQItem struct {
	r      int
	c      int
	inSide day12Side
	dist   int64
}

type day12PQ []day12PQItem

func (pq day12PQ) Len() int           { return len(pq) }
func (pq day12PQ) Less(i, j int) bool { return pq[i].dist < pq[j].dist }
func (pq day12PQ) Swap(i, j int)      { pq[i], pq[j] = pq[j], pq[i] }
func (pq *day12PQ) Push(x any)        { *pq = append(*pq, x.(day12PQItem)) }
func (pq *day12PQ) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

func parseDay12Header(line string) (byte, bool) {
	if !strings.HasPrefix(line, `Room "`) || !strings.HasSuffix(line, `":`) {
		return 0, false
	}
	inner := line[len(`Room "`):]
	inner = inner[:len(inner)-len(`":`)]
	if len(inner) != 1 {
		return 0, false
	}
	return inner[0], true
}

func parseDay12Rooms(data string) (map[byte]day12Room, int, error) {
	lines := strings.Split(data, "\n")

	type rawRoom struct {
		name  byte
		lines []string
	}
	var rawRooms []rawRoom
	var current *rawRoom

	for lineIdx, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "Room ") {
			name, ok := parseDay12Header(line)
			if !ok {
				return nil, 0, fmt.Errorf("line %d: malformed room header %q", lineIdx+1, line)
			}
			rawRooms = append(rawRooms, rawRoom{name: name})
			current = &rawRooms[len(rawRooms)-1]
			continue
		}

		if current == nil {
			return nil, 0, fmt.Errorf("line %d: unexpected line before room header: %q", lineIdx+1, line)
		}
		current.lines = append(current.lines, line)
	}

	if len(rawRooms) == 0 {
		return nil, 0, fmt.Errorf("empty input: no rooms found")
	}

	rooms := make(map[byte]day12Room, len(rawRooms))
	gridSize := 0

	for _, rr := range rawRooms {
		if _, exists := rooms[rr.name]; exists {
			return nil, 0, fmt.Errorf("duplicate room %q", rr.name)
		}
		if len(rr.lines) == 0 {
			return nil, 0, fmt.Errorf("room %q has no grid lines", rr.name)
		}
		n := len(rr.lines[0])
		if n < 3 || n%2 == 0 {
			return nil, 0, fmt.Errorf("room %q: grid size %d must be an odd integer >= 3", rr.name, n)
		}
		if gridSize == 0 {
			gridSize = n
		} else if n != gridSize {
			return nil, 0, fmt.Errorf("room %q: grid size %d does not match %d", rr.name, n, gridSize)
		}
		if len(rr.lines) != 2*n {
			return nil, 0, fmt.Errorf("room %q: expected %d grid lines (%dx%d recursive + %dx%d mundane), got %d", rr.name, 2*n, n, n, n, n, len(rr.lines))
		}
		for i, row := range rr.lines {
			if len(row) != n {
				return nil, 0, fmt.Errorf("room %q: row %d has length %d, want %d", rr.name, i+1, len(row), n)
			}
		}

		recursive := rr.lines[:n]
		mundane := rr.lines[n:]
		for r := range n {
			for c := range n {
				ch := mundane[r][c]
				if ch != '#' && ch != '.' {
					return nil, 0, fmt.Errorf("room %q: invalid mundane character %q at (%d,%d)", rr.name, ch, r, c)
				}
			}
		}

		rooms[rr.name] = day12Room{
			name:      rr.name,
			recursive: recursive,
			mundane:   mundane,
		}
	}

	for _, room := range rooms {
		for r := range gridSize {
			for c := range gridSize {
				ref := room.recursive[r][c]
				if _, ok := rooms[ref]; !ok {
					return nil, 0, fmt.Errorf("room %q: recursive cell (%d,%d) references undefined room %q", room.name, r, c, ref)
				}
			}
		}
	}

	if _, ok := rooms['T']; !ok {
		return nil, 0, fmt.Errorf("missing root room %q", 'T')
	}

	return rooms, gridSize, nil
}

func computeDay12MundaneCosts(grid []string, n int) day12Costs {
	costs := newDay12Costs()
	type pos struct{ r, c int }
	dirs := [4]pos{{-1, 0}, {0, 1}, {1, 0}, {0, -1}}

	for entrySide := day12Side(0); entrySide < 4; entrySide++ {
		sr, sc := day12SideMidpoint(entrySide, n)
		if grid[sr][sc] != '.' {
			continue
		}

		dist := make([]int64, n*n)
		for i := range dist {
			dist[i] = -1
		}
		dist[sr*n+sc] = 1
		queue := []pos{{sr, sc}}

		for head := 0; head < len(queue); head++ {
			cur := queue[head]
			curDist := dist[cur.r*n+cur.c]
			for _, d := range dirs {
				nr, nc := cur.r+d.r, cur.c+d.c
				if nr < 0 || nr >= n || nc < 0 || nc >= n {
					continue
				}
				if grid[nr][nc] != '.' || dist[nr*n+nc] >= 0 {
					continue
				}
				dist[nr*n+nc] = curDist + 1
				queue = append(queue, pos{nr, nc})
			}
		}

		for exitSide := day12Side(0); exitSide < 4; exitSide++ {
			if exitSide == entrySide {
				continue
			}
			er, ec := day12SideMidpoint(exitSide, n)
			if d := dist[er*n+ec]; d >= 0 {
				costs[entrySide][exitSide] = d
			}
		}
	}

	return costs
}

func expandDay12RoomCosts(recursive []string, n int, prev map[byte]day12Costs) day12Costs {
	costs := newDay12Costs()
	stateIdx := func(r, c int, s day12Side) int {
		return (r*n+c)*4 + int(s)
	}

	for entrySide := day12Side(0); entrySide < 4; entrySide++ {
		dist := make([]int64, n*n*4)
		for i := range dist {
			dist[i] = -1
		}

		sr, sc := day12SideMidpoint(entrySide, n)
		dist[stateIdx(sr, sc, entrySide)] = 0
		pq := &day12PQ{{r: sr, c: sc, inSide: entrySide, dist: 0}}
		heap.Init(pq)

		for pq.Len() > 0 {
			cur := heap.Pop(pq).(day12PQItem)
			if cur.dist != dist[stateIdx(cur.r, cur.c, cur.inSide)] {
				continue
			}

			roomCosts := prev[recursive[cur.r][cur.c]]
			for outSide := day12Side(0); outSide < 4; outSide++ {
				if outSide == cur.inSide {
					continue
				}
				stepCost := roomCosts[cur.inSide][outSide]
				if stepCost < 0 {
					continue
				}

				nd := cur.dist + stepCost
				dr, dc := day12SideDelta(outSide)
				nr, nc := cur.r+dr, cur.c+dc
				if nr >= 0 && nr < n && nc >= 0 && nc < n {
					nextIn := day12OppositeSide(outSide)
					idx := stateIdx(nr, nc, nextIn)
					if dist[idx] < 0 || nd < dist[idx] {
						dist[idx] = nd
						heap.Push(pq, day12PQItem{r: nr, c: nc, inSide: nextIn, dist: nd})
					}
					continue
				}

				er, ec := day12SideMidpoint(outSide, n)
				if cur.r == er && cur.c == ec && outSide != entrySide {
					if costs[entrySide][outSide] < 0 || nd < costs[entrySide][outSide] {
						costs[entrySide][outSide] = nd
					}
				}
			}
		}
	}

	return costs
}

func solveDay12Part1(data string, recursiveLevels int) (int64, error) {
	rooms, n, err := parseDay12Rooms(data)
	if err != nil {
		return 0, err
	}

	current := make(map[byte]day12Costs, len(rooms))
	for name, room := range rooms {
		current[name] = computeDay12MundaneCosts(room.mundane, n)
	}

	for range recursiveLevels {
		next := make(map[byte]day12Costs, len(rooms))
		for name, room := range rooms {
			next[name] = expandDay12RoomCosts(room.recursive, n, current)
		}
		current = next
	}

	ans := current['T'][day12Right][day12Left]
	if ans < 0 {
		return 0, fmt.Errorf("no path from Right to Left in room %q after %d recursive expansions", 'T', recursiveLevels)
	}
	return ans - 1, nil
}

// Day12Part1 computes the minimum steps from Right to Left across 9 recursive expansions over a mundane base.
func (s *Server) Day12Part1(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	ans, err := solveDay12Part1(req.GetData(), 9)
	if err != nil {
		return nil, err
	}
	return &pb.SolveResponse{BigAnswer: ans}, nil
}
