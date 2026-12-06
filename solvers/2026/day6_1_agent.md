# Day 6 Part 1 — Agreed Approach

## Specification
- **Input format:** Lines in `req.GetData()` representing undirected grid connections `<node>-<neighbor1>[,<neighbor2>,...]`.
  - Split on `\n`, trim leading and trailing whitespace on each line (`strings.TrimSpace`), and skip blank lines.
  - Return a descriptive error on empty or whitespace-only input, malformed lines (not exactly one `-`, empty neighbor entries, self-loops), or non-integer node IDs.
- **Connectivity map:**
  - Build `map[int64][]int64` mapping each node ID to a slice of unique neighbor IDs.
  - For each connection `u`–`v`, append `v` to `adj[u]` if not already present, and append `u` to `adj[v]` if not already present.
- **Grid size & middle coordinate:**
  - Let `N = len(adj)` and `S = int(math.Round(math.Sqrt(float64(N))))`.
  - Require `N > 0`, `S*S == N`, `S%2 == 1`, and `S >= 3` (return a descriptive error otherwise).
  - The middle coordinate is `(mid, mid)` where `mid = S / 2` (0-indexed).
- **Corner placement & diagonal layer expansion:**
  - Locate a corner: select the lowest-ID node with `len(adj[node]) == 2` (return a descriptive error if none exists).
  - Place `grid[0][0] = corner`, `grid[0][1] = adj[corner][0]`, and `grid[1][0] = adj[corner][1]`, marking all three as placed.
  - Expand by diagonal layers `d = 2 .. 2*mid` (`d = r + c`):
    1. For each interior cell `(r, c)` with `r = 1 .. d-1` and `c = d - r`: find the unique unplaced neighbor shared by `grid[r-1][c]` and `grid[r][c-1]`, place it at `grid[r][c]`, and mark it placed. If `r == mid && c == mid`, stop immediately and return `grid[mid][mid]`.
    2. Place top-edge cell `grid[0][d]` as the unique remaining unplaced neighbor of `grid[0][d-1]` and mark it placed.
    3. Place left-edge cell `grid[d][0]` as the unique remaining unplaced neighbor of `grid[d-1][0]` and mark it placed.
  - Return a descriptive error if no unique unplaced neighbor exists at any step.
- **Output:** Return the middle grid value in `pb.SolveResponse.BigAnswer` (`int64`).

## Test Cases (`day6_1.md`)
- Sample 3x3 grid (`7-8`, `6-9,8`, `1-4,6`, `5-7,6,2`, `9-2,4`, `3-1`, `8-3`) -> `6`
- Sample with extra whitespace and blank lines -> `6`
- Shuffled 5x5 grid (`1..25`, center `17`) -> `17`
- Invalid inputs (empty/whitespace-only, malformed lines, non-integer IDs, self-loop, non-square node count, even 2x2 grid, missing corner / unplaceable graph) -> error
