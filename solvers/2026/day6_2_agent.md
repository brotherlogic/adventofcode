# Day 6 Part 2 — Agreed Approach

## Specification
- **Input format:** Reuse Part 1's `parseConnections` on `req.GetData()` (connection lines `<node>-<neighbor1>[,<neighbor2>,...]`; split on `\n`, trim whitespace, skip blank lines, and return a descriptive error on empty input, malformed lines, non-integer IDs, or self-loops).
- **Hardcoded puzzle parameters (`Day6Part2`):**
  - Anchor 1: ID `1` -> `(47, 30)`
  - Anchor 2: ID `2` -> `(29, 59)`
  - Anchor 3: ID `3` -> `(56, 35)`
  - Target ID: `2026`
  - Expose a package-internal helper `solveDay6Part2(data string, anchor1, anchor2, anchor3 gridAnchor, targetID int64) (string, error)` so tests can exercise arbitrary anchors and target IDs.
- **Full grid reconstruction (`buildFullGrid`):**
  - Let `N = len(adj)` and `S = int(math.Round(math.Sqrt(float64(N))))`.
  - Require `N > 0`, `S*S == N`, and `S >= 2` (any valid square grid `S x S` with `S >= 2`; return a descriptive error otherwise).
  - Locate a corner: select the lowest-ID node with `len(adj[node]) == 2` (return a descriptive error if none exists).
  - Place `grid[0][0] = corner`, `grid[0][1] = adj[corner][0]`, and `grid[1][0] = adj[corner][1]`, marking all three as placed.
  - Expand across all diagonal layers `d = 2 .. 2*(S-1)` (`d = r + c`):
    1. For `r = max(1, d-(S-1)) .. min(d-1, S-1)` and `c = d - r`: find the unique shared unplaced neighbor of `grid[r-1][c]` and `grid[r][c-1]`, place it at `grid[r][c]`, and mark it placed.
    2. If `d < S`: place `grid[0][d]` as the unique remaining unplaced neighbor of `grid[0][d-1]`, and place `grid[d][0]` as the unique remaining unplaced neighbor of `grid[d-1][0]`, marking both placed.
  - Return a descriptive error if no unique unplaced neighbor exists at any step.
- **Coordinate mapping & orientation matching:**
  - Record each node's grid coordinate `(c, r)` as `gridPoint{x: int64(c), y: int64(r)}` in `pos`.
  - Verify `anchor1.id`, `anchor2.id`, `anchor3.id`, and `targetID` all exist in `pos` (return a descriptive error if any is missing).
  - Compute grid offsets from `anchor1`: `gridD2 = pos[anchor2.id] - pos[anchor1.id]`, `gridD3 = pos[anchor3.id] - pos[anchor1.id]`, and `gridDTarget = pos[targetID] - pos[anchor1.id]`.
  - Compute real offsets from `anchor1`: `realD2 = anchor2.coord - anchor1.coord` and `realD3 = anchor3.coord - anchor1.coord`.
  - Check all 8 square-grid orientations (`swap ∈ {false, true}`, `signX ∈ {+1, -1}`, `signY ∈ {+1, -1}`), where applying an orientation optionally swaps `(x, y)` and multiplies by `(signX, signY)`, to find all orientations matching both `gridD2 -> realD2` and `gridD3 -> realD3`.
  - Require exactly 1 matching orientation (return a descriptive error if 0 match or more than 1 match).
  - Apply the unique orientation to `gridDTarget` and add to `anchor1.coord` to obtain the target's coordinates.
- **Output:** Return the formatted coordinate string `"X,Y"` in `pb.SolveResponse.StringAnswer`.

## Test Cases (`day6_2.md`)
- Sample 3x3 grid with anchors `1 -> (11,20)`, `2 -> (10,22)`, `3 -> (12,20)`, target `7` -> `"12,22"`
- Sample 3x3 grid with extra whitespace and blank lines -> `"12,22"`
- Sample 3x3 grid with 90-degree rotated orientation (`1 -> (10,10)`, `2 -> (12,9)`, `3 -> (10,11)`), target `7` -> `"12,11"`
- Even 2x2 square grid (`1-2,3`, `4-2,3`) with `1 -> (0,0)`, `2 -> (1,0)`, `3 -> (0,1)`, target `4` -> `"1,1"`
- Shuffled 5x5 grid with transpose+flip orientation (`1 -> (100,200)`, `2 -> (98,198)`, `3 -> (97,199)`), target `13` -> `"101,197"`
- Full `Day6Part2` gRPC dispatch on a synthetic 46x46 grid (`2116` nodes) using the hardcoded anchors and target `2026` -> `"52,45"`
- Invalid inputs (empty input, malformed lines, non-square node count, missing anchor/target IDs, 0 matching orientations, ambiguous/multiple matching orientations) -> error
