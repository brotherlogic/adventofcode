# Day 9 Part 2 — Agreed Approach

## Specification
- **Input format:** Same rectangular grid format as Part 1, passed in `req.GetData()`.
  - Split on `\n`, trim leading and trailing whitespace on each line (`strings.TrimSpace`), and skip blank lines.
  - Return a descriptive error on empty or whitespace-only input, non-rectangular grids (rows of differing widths), or any character outside `{'#', 'F', '7', 'L', 'J', '|', '-', '.'}`.
- **Phase 1 — Deterministic fill (Part 1):**
  - Run Part 1's deterministic fill (`tryResolveDay9Tile` across every cell `(x, y)`) to produce the partially solved board.
- **Start cell selection:**
  - Scan left-to-right, top-to-bottom (`y` from `0` to `height-1`, `x` from `0` to `width-1`) for the first non-`#` cell `(startX, startY)` and count `totalNonObstructions` (all cells `!= '#'`).
  - If no non-`#` cell exists, return an error (`"no non-obstruction cells found"`).
- **Phase 2 — Depth-First Search (DFS) trace:**
  - Follow the circuit starting from `(startX, startY)` along one of its two outgoing pipe directions (`startOutDir`), tracking visited cells in `visited[y][x]`.
  - If `(startX, startY)` is still `.` after Phase 1, branch over its valid pipe candidates (same 4-neighbor compatibility check as Part 1), trying each candidate and backtracking on failure.
  - At each trace step `(x, y)` entered from `fromDir` (the side of `(x, y)` facing the previous cell):
    - If `(x, y)` is out of bounds: return `false` (backtrack).
    - If `(x, y) == (startX, startY)`: return `true` if and only if the start pipe connects in `fromDir`, `fromDir != startOutDir`, and `visitedCount == totalNonObstructions` (one single complete loop covering every non-`#` square on the board, leaving no `.` tiles); otherwise return `false` (backtrack).
    - If `visited[y][x]` is true or `grid[y][x] == '#'`: return `false` (backtrack).
    - If `grid[y][x]` is an already-placed pipe: verify `mask & fromDir != 0` (otherwise return `false`), mark `visited[y][x] = true`, step in `nextDir = mask ^ fromDir` with `visitedCount + 1`, and unmark `visited[y][x] = false` on backtrack.
    - If `grid[y][x] == '.'`: collect all pipe candidates from `{'F', '7', 'L', 'J', '|', '-'}` matching all 4 orthogonal neighbor constraints (same compatibility rules as Part 1: must connect to adjacent placed pipes pointing into `(x, y)`, must not connect to out-of-bounds, `#`, or adjacent placed pipes not pointing into `(x, y)`). Do not run Part 1 propagation inside DFS. Try each matching candidate in order by placing `grid[y][x] = cand`, marking `visited[y][x] = true`, and stepping in `nextDir = mask ^ fromDir` with `visitedCount + 1`; on failure, restore `grid[y][x] = '.'` and `visited[y][x] = false` and try the next candidate.
  - If DFS exhausts all possibilities without finding a valid complete circuit, return a descriptive error (`"no valid complete circuit found"`).
- **Phase 3 — Compute printing cost & output:**
  - Once the first valid complete circuit is found, compute the printing cost of the completed board using the Part 1 formula (`sum of cost * (1 + y + 1000*x)` as `int64`, where `|` = `2`, `-` = `3`, `F` = `5`, `7` = `7`, `L` = `11`, `J` = `13`).
  - Return the total cost in `pb.SolveResponse.BigAnswer` (`int64`).

## Test Cases (`day9_2.md`)
- Sample 1 (6x6 board) -> `662985`
- Sample 2 (10x10 board) -> `2663193`
- Already-complete 3x3 loop around `#` -> `50104`
- Board with `#` at `(0, 0)` where start falls back to first non-`#` cell (`#F7\n#||\n#LJ`) -> `62092`
- Sample 1 with extra surrounding whitespace and blank lines -> `662985`
- Unsolvable boards (single `.`, all `#`, disconnected loops `F7F7\nLJLJ`) -> error
- Invalid inputs (empty, whitespace-only, non-rectangular grid, invalid character) -> error
