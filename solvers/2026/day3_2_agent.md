# Day 3 Part 2 — Agreed Approach

## Specification
- **Input format:** Reuse the Part 1 grid parser (`parseTreeGrid`) on `req.GetData()`:
  - Split on `\n`, trim leading and trailing whitespace on each line (`strings.TrimSpace`), and skip empty lines.
  - Validate that every character is `.` or `#` and that every non-empty row has the same length; return an error otherwise.
  - Build a `[][]int` grid using `0` for `.` and `1` for `#`.
  - If there are 0 non-empty rows, return `0`.
- **Two-step search and square counting (including rotated squares):**
  - **Step 1 (outer scan):** Scan the grid left to right, top to bottom (`r1` from `0` to `numRows-1`, `c1` from `0` to `numCols-1`).
  - Whenever `grid[r1][c1] == 1` (`tree1`):
    - **Step 2 (inner scan):** Scan cells strictly after `(r1, c1)` in left-to-right, top-to-bottom order (`r2` from `r1` to `numRows-1`, with `c2` starting at `c1 + 1` when `r2 == r1` and `0` when `r2 > r1`, up to `numCols-1`).
    - Whenever `grid[r2][c2] == 1` (`tree2`):
      - Treat `tree1 -> tree2` as the top edge with `dr = r2 - r1` and `dc = c2 - c1` (where row increases downward and col increases rightward).
      - Compute the other two corners using `(+dc, -dr)`:
        - `(r3, c3) = (r1 + dc, c1 - dr)`
        - `(r4, c4) = (r2 + dc, c2 - dr)`
      - If both `(r3, c3)` and `(r4, c4)` are within the grid bounds (`0 <= r < numRows && 0 <= c < numCols`) and both contain a tree (`grid[r3][c3] == 1 && grid[r4][c4] == 1`), increment `count` (`int64`).
- **Output:** Because each valid square is matched twice in scan order, return `count / 2` in `pb.SolveResponse.BigAnswer` (`int64`).

## Test Cases (`day3_2.md`)
- Intro example (5x5 single rotated square) -> `1`
- Case 1 (7x7 3x3 lattice of trees) -> `6`
- Case 2 (7x7 rotated lattice of trees) -> `6`
- Case 3 (5x5 dense grid) -> `5`
- Case 4 (7x7 all trees) -> `196`
