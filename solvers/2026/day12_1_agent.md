# Day 12 Part 1 — Agreed Approach

## Specification
- **Input format:** Room definitions in `req.GetData()`, split on `\n` with leading and trailing whitespace trimmed on each line (`strings.TrimSpace`) and blank lines used to separate sections/rooms. Each room block consists of:
  1. A header line `Room "<X>":` where `<X>` is a single-character room name.
  2. A recursive grid (`N x N`, odd `N >= 3`, e.g., `5 x 5`) where each character is a defined room name.
  3. A mundane grid (same `N x N`) consisting of walls (`#`) and corridors (`.`).
  - Return a descriptive error on empty/whitespace-only input, malformed headers, duplicate room names, mismatched/even/`< 3` grid dimensions, invalid mundane characters, undefined recursive room references, or missing root room `"T"`.
- **Perimeter openings:** Every room (mundane or expanded) has 4 perimeter midpoint openings:
  - Top: `(0, N/2)`
  - Right: `(N/2, N-1)`
  - Bottom: `(N-1, N/2)`
  - Left: `(N/2, 0)`
- **Level 0 (Mundane base — 1 mundane expansion):** For each room, run 4-directional BFS on `.` tiles in its mundane grid from each perimeter midpoint opening to compute the minimum step count (number of `.` tiles visited, inclusive of entry and exit tiles — e.g., `5` for the example left-to-bottom path) to every other reachable distinct perimeter midpoint opening.
- **Levels 1 through 9 (9 recursive expansion steps):** Repeat 9 times bottom-up: for each room, compute the minimum step count between every reachable pair of distinct perimeter midpoint sides `(entrySide, exitSide)` across its `N x N` recursive grid using Dijkstra over `(row, col, inSide)` states:
  - Start at `(sideMidpoint(entrySide, N), entrySide)` with distance `0`.
  - From `(r, c, inSide)` with distance `d`, for every reachable `outSide != inSide` of sub-room `grid[r][c]` at the previous level with cost `c`, let `nd = d + c` (summing sub-room costs directly with no extra `+1`/`-1`):
    - If stepping out of `(r, c)` in direction `outSide` stays within the `N x N` grid at `(nr, nc)`, transition to `(nr, nc, opposite(outSide))` with distance `nd`.
    - If stepping out leaves the `N x N` grid, it is a valid exit of the recursive room only if `(r, c) == sideMidpoint(outSide, N)` and `outSide != entrySide`; update the minimum cost for `(entrySide, outSide)` with `nd`.
- **Output:** Minimum tile-to-tile moves for room `"T"` at level 9 from `Right` to `Left` (computed as the level-9 tile count minus `1`), returned in `pb.SolveResponse.BigAnswer` (`int64`). Return an error if unreachable.

## Test Cases (`day12_1.md`)
- Sample from `day12_1.md` (single set of 4 rooms `T`, `t`, `9`, `2`, ignoring the duplicate paste in `day12_1.md`) -> `19472200`
- Sample with extra leading/trailing whitespace and blank lines -> `19472200`
- Mundane step counts for example room `t`: left<->bottom = `5`, top<->right = `5`, other pairs unreachable
- Synthetic 3x3 single-room `"T"` straight horizontal corridor across middle row -> `3 * 3^9 - 1 = 59048` steps
- Invalid inputs (empty, whitespace-only, malformed header, duplicate room, missing mundane grid, mismatched/even grid size, invalid mundane character, undefined recursive room reference, missing `"T"`, unreachable right-to-left path) -> error
