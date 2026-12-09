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
- **Phase 2 — Minimum-candidate recursive backtracking with Part 1 neighbor propagation and premature sub-loop pruning:**
  - **Chain initialization after Phase 1:**
    - Validate existing placed pipes (must not connect out of bounds, into `#`, or mismatch an adjacent placed pipe).
    - Track open pipe chains using `otherEnd` and `chainLen` indexed by `y*width + x`: each isolated pipe (0 placed neighbors) has `otherEnd[u] = u, chainLen[u] = 1`; each multi-tile open chain with endpoints `a` and `b` has `otherEnd[a] = b, otherEnd[b] = a, chainLen[a] = chainLen[b] = length`.
    - If any closed loop already exists after Phase 1: if its length `< totalNonObstructions`, fail immediately (`"no valid complete circuit found"`); if its length `== totalNonObstructions`, return the board cost immediately.
  - Respect `ctx.Err()` at the start of each recursive step (return the context error if canceled/expired).
  - Scan all remaining `.` cells on the board in row-major order (`y` from `0` to `height-1`, `x` from `0` to `width-1`):
    - Compute valid pipe candidates via `day9ValidPart2Candidates` (which filters `day9ValidCandidates(grid, x, y)` to reject any candidate whose two connected neighbors belong to the same open chain `otherEnd[p0] == p1` with `chainLen[p0] + 1 < totalNonObstructions`).
    - If any `.` cell has `0` valid candidates: dead end (backtrack immediately).
    - Select the `.` cell `(bestX, bestY)` with the fewest valid candidates (ties broken by first in row-major `(y, x)` order).
  - **Completion check (when no `.` cells remain):**
    - Trace from `(startX, startY)` starting in `startOutDir = day9FirstDir(startMask)` with `visitedCount = 1`, verifying each step is in-bounds, not `#`, connects back in `fromDir`, and has not been visited before.
    - Accept if and only if the trace returns to `(startX, startY)` with `startMask & fromDir != 0`, `fromDir != startOutDir`, and `visitedCount == totalNonObstructions`. Otherwise backtrack.
  - **Branching, chain updates & propagation:**
    - For each candidate in `bestCandidates` (in `day9PipeCandidates` order: `F`, `7`, `L`, `J`, `|`, `-`):
      - Clone the grid, `otherEnd`, and `chainLen`, and place the candidate at `(bestX, bestY)` via `day9PlacePipeOnChain`, updating `otherEnd` and `chainLen` in O(1):
        - 0 placed neighbors: new length-1 chain (`otherEnd[u] = u`, `chainLen[u] = 1`).
        - 1 placed neighbor `p0`: extend chain (`e0 = otherEnd[p0]`, `newLen = chainLen[p0] + 1`, link `e0 <-> u` with `newLen`).
        - 2 placed neighbors `p0, p1`:
          - If `otherEnd[p0] == p1`: closing a loop of length `chainLen[p0] + 1`; fail fast if `< totalNonObstructions`, allow if `== totalNonObstructions`.
          - Otherwise merge the two chains (`e0 = otherEnd[p0]`, `e1 = otherEnd[p1]`, `newLen = chainLen[p0] + chainLen[p1] + 1`, link `e0 <-> e1` with `newLen`).
      - Apply Part 1's recursive neighbor resolution to the 4 orthogonal in-bounds `.` neighbors of `(bestX, bestY)`: for each checked `.` neighbor, compute `day9ValidPart2Candidates`; if `0` candidates, fail and backtrack immediately; if `1` candidate, place it via `day9PlacePipeOnChain` (failing fast if it closes a short loop) and recursively check its 4 orthogonal in-bounds `.` neighbors; if `>= 2` candidates, leave it `.`.
      - If propagation succeeds, recurse on the updated grid and chain state.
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
- 4x2 board requiring short-loop rejection (`F..7\nL..J`) -> `78078`
- Unsolvable boards (single `.`, all `#`, disconnected loops `F7F7\nLJLJ`, partial board with pre-existing short loop `F7..\nLJ..`) -> error
- Invalid inputs (empty, whitespace-only, non-rectangular grid, invalid character) -> error
