# Day 9 Part 1 — Agreed Approach

## Specification
- **Input format:** A rectangular grid passed in `req.GetData()`.
  - Split on `\n`, trim leading and trailing whitespace on each line (`strings.TrimSpace`), and skip blank lines.
  - Return a descriptive error on empty or whitespace-only input, non-rectangular grids (rows of differing widths), or any character outside `{'#', 'F', '7', 'L', 'J', '|', '-', '.'}`.
- **Tile types & connections:**
  - `#`: obstruction (connects in no directions).
  - `.`: unknown tile.
  - Pipe connectors (each connects in 2 orthogonal directions):
    - `F`: below, right
    - `7`: below, left
    - `L`: above, right
    - `J`: above, left
    - `|`: above, below
    - `-`: left, right
- **Phase 1 — Fill unknown `.` tiles:**
  - Iterate over every cell `(x, y)` on the board (`y` from `0` to `height-1`, `x` from `0` to `width-1`, where `x` is column left-to-right and `y` is row top-to-bottom).
  - If the cell is `.`, evaluate its 4 orthogonal neighbors (up `(x, y-1)`, down `(x, y+1)`, left `(x-1, y)`, right `(x+1, y)`):
    - Out-of-bounds, `#`, or a placed pipe that does **not** connect back toward `(x, y)` -> `(x, y)` **cannot** connect in that direction.
    - A placed pipe that **does** connect back toward `(x, y)` -> `(x, y)` **must** connect in that direction.
    - `.` -> unconstrained (may or may not connect in that direction).
  - Test all 6 pipe types (`F`, `7`, `L`, `J`, `|`, `-`) against the 4 directional constraints.
  - If **exactly 1** of the 6 pipe types matches, place that pipe at `(x, y)` and recursively re-check each of its 4 orthogonal neighbors that is in-bounds and still `.`.
  - If 0 or more than 1 pipe types match, leave the cell as `.`.
- **Phase 2 — Compute printing cost:**
  - Pipe microsecond costs: `|` = `2`, `-` = `3`, `F` = `5`, `7` = `7`, `L` = `11`, `J` = `13`.
  - Skip `#` and any remaining unresolved `.` tiles (they contribute `0`).
  - For each pipe tile at `(x, y)` (`x` = 0-based column, `y` = 0-based row), add `cost * (1 + y + 1000*x)` (using `int64`).
- **Output:** Return the total cost in `pb.SolveResponse.BigAnswer` (`int64`).

## Test Cases (`day9_1.md`)
- Sample 1 (6x6 board with obstructions and partial pipes) -> `290521`
- Sample 2 (3x3 complete loop around `#`) -> `50104`
- Sample 3 (10x10 board) -> `1853455`
- Sample 2 with extra surrounding whitespace and blank lines -> `50104`
- Unresolvable board (e.g., 1x1 `.` or `#.#\n###` where 0-candidate `.` cells remain unchanged and contribute `0`) -> `0`
- Invalid inputs (empty, whitespace-only, non-rectangular grid, invalid character) -> error
