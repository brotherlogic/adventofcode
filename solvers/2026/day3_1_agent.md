# Day 3 Part 1 — Agreed Approach

## Specification
- **Input format:** A 2D rectangular grid of `.` (nothing) and `#` (tree) passed in `req.GetData()`.
  - Split on `\n`, trim leading and trailing whitespace on each line (`strings.TrimSpace`), and skip empty lines.
  - Validate that every character is `.` or `#` and that every non-empty row has the same length; return an error otherwise.
  - Build a `[][]int` grid using `0` for `.` and `1` for `#`.
  - If there are 0 non-empty rows, return `0`.
- **Scanning and square counting:**
  - Scan the grid row by row from the top-left corner (`r` from `0` to `numRows-1`, `c1` from `0` to `numCols-1`).
  - Whenever `grid[r][c1] == 1` (a tree):
    - Traverse right along row `r` for `c2 := c1 + 1; c2 < numCols && r+(c2-c1) < numRows; c2++`.
    - If `grid[r][c2] == 1` (a candidate top-right corner at horizontal distance `d = c2 - c1`):
      - Check the axis-aligned bottom corners `(r+d, c1)` and `(r+d, c2)`.
      - If `grid[r+d][c1] == 1 && grid[r+d][c2] == 1`, increment `count` (`int64`).
    - Continue traversing rightward along row `r` even after finding a square (trees may be shared across squares; only the 4 corner cells must be trees, and non-corner edge/interior cells can be anything).
- **Output:** Return `count` in `pb.SolveResponse.BigAnswer` (`int64`).

## Test Cases (`day3_1.md`)
- Case 1 (5x5 outer corners) -> `1`
- Case 2 (5x5 offset 3x3 corners) -> `1`
- Case 3 (5x5 adjacent 1x1 block) -> `1`
- Case 4 (5x5 dense grid) -> `1`
- Case 5 (4x4 outer + inner squares) -> `2`
- Case 6 (5x5 overlapping corners) -> `2`
- Case 7 (7x7 two offset 4x4 squares) -> `2`
- Case 8 (5x5 two squares) -> `2`
- Case 9 (5x5 3x3 lattice of trees) -> `5`
- Case 10 (5x5 all trees) -> `30`
