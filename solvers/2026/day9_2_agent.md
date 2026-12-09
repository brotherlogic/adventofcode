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
- **Phase 2 — Minimum-candidate recursive backtracking with Part 1 neighbor propagation:**
  - Respect `ctx.Err()` at the start of each recursive step (return the context error if canceled/expired).
  - Scan all remaining `.` cells on the board in row-major order (`y` from `0` to `height-1`, `x` from `0` to `width-1`):
    - Compute valid pipe candidates via `day9ValidCandidates(grid, x, y)`.
    - If any `.` cell has `0` valid candidates: dead end (backtrack immediately).
    - Select the `.` cell `(bestX, bestY)` with the fewest valid candidates (ties broken by first in row-major `(y, x)` order).
  - **Completion check (when no `.` cells remain):**
    - Trace from `(startX, startY)` starting in `startOutDir = day9FirstDir(startMask)` with `visitedCount = 1`, verifying each step is in-bounds, not `#`, connects back in `fromDir`, and has not been visited before.
    - Accept if and only if the trace returns to `(startX, startY)` with `startMask & fromDir != 0`, `fromDir != startOutDir`, and `visitedCount == totalNonObstructions`. Otherwise backtrack.
  - **Branching & propagation:**
    - For each candidate in `bestCandidates` (in `day9PipeCandidates` order: `F`, `7`, `L`, `J`, `|`, `-`):
      - Clone the grid and place the candidate at `(bestX, bestY)`.
      - Apply Part 1's recursive neighbor resolution to the 4 orthogonal in-bounds `.` neighbors of `(bestX, bestY)`: for each checked `.` neighbor, compute `day9ValidCandidates`; if `0` candidates, fail and backtrack immediately; if `1` candidate, place it and recursively check its 4 orthogonal in-bounds `.` neighbors; if `>= 2` candidates, leave it `.`.
      - If propagation succeeds, recurse on the updated grid.
  - If all branches fail without finding a valid complete circuit, return a descriptive error (`"no valid complete circuit found"`).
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
