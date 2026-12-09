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
- **Phase 2 — Breadth-First Search (BFS) trace with trace-only fast resolution:**
  - Maintain a FIFO queue of branching states, each holding `grid`, `visited`, current trace coordinates `(x, y)`, `fromDir`, `visitedCount`, `startOutDir`, and `candidates`.
  - **Fast-resolution advance** along the circuit trace from `(x, y, fromDir, visitedCount)`:
    - Repeat:
      - If `(x, y)` is out of bounds: dead end (discard).
      - If `(x, y) == (startX, startY)`: complete circuit found if and only if the start pipe connects in `fromDir`, `fromDir != startOutDir`, and `visitedCount == totalNonObstructions` (one single complete loop covering every non-`#` square on the board, leaving no `.` tiles); otherwise dead end (discard).
      - If `visited[y][x]` is true or `grid[y][x] == '#'`: dead end (discard).
      - If `grid[y][x]` is an already-placed pipe: verify `mask & fromDir != 0` (otherwise dead end), mark `visited[y][x] = true`, step in `nextDir = mask ^ fromDir`, increment `visitedCount`, and continue.
      - If `grid[y][x] == '.'`: collect all pipe candidates from `day9ValidCandidates(grid, x, y)` whose mask includes `fromDir` (do not run Part 1 propagation inside BFS):
        - `0` candidates: dead end (discard).
        - `1` candidate (certain node): place `grid[y][x] = cand`, mark `visited[y][x] = true`, step in `nextDir = mask ^ fromDir`, increment `visitedCount`, and continue immediately without enqueuing.
        - `>= 2` candidates: stop advancing and enqueue this branching state at the back of the FIFO queue.
  - **Initialization from `(startX, startY)`:**
    - If `(startX, startY)` is already placed, mark `visited[startY][startX] = true`, step along `outDir = day9FirstDir(mask)` with `visitedCount = 1`, and run fast-resolution advance (returning immediately if solved, or enqueuing if a branching state is reached).
    - If `(startX, startY)` is `.`, for each valid candidate from `day9ValidCandidates(grid, startX, startY)`, clone the grid with a fresh `visited` grid (`visited[startY][startX] = true`), place the candidate, step along `outDir = day9FirstDir(mask)` with `visitedCount = 1`, and run fast-resolution advance (returning immediately if solved, or enqueuing if a branching state is reached).
  - **BFS loop:**
    - Pop the front node from the FIFO queue.
    - For each candidate in `node.candidates`, clone `node.grid` and `node.visited`, place the candidate at `(node.x, node.y)`, mark visited, step along `mask ^ node.fromDir` with `node.visitedCount + 1`, and run fast-resolution advance (returning immediately if solved, or enqueuing if a branching state is reached).
  - If the queue empties without finding a valid complete circuit, return a descriptive error (`"no valid complete circuit found"`).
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
