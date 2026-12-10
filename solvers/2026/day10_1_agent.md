# Day 10 Part 1 — Agreed Approach

## Specification
- **Input format:** One or more rectangular boards passed in `req.GetData()`, separated by one or more blank lines.
  - Split on `\n`, trim leading and trailing whitespace on each line (`strings.TrimSpace`), ignore leading and trailing blank lines, and group consecutive non-empty lines into boards separated by one or more blank lines.
  - Return a descriptive error on empty or whitespace-only input (0 boards), non-rectangular boards (rows of differing widths within a board), any character outside `{'#', '.', '@', 'S'}`, or any board containing no `'@'` robot.
- **Shortest-path search per robot:**
  - On each board, locate every `'@'` robot cell `(x, y)` (`x` = 0-based column, `y` = 0-based row).
  - For each robot independently, run an unweighted Dijkstra / BFS expanding cells in increasing step-count order starting from `(x, y)` at distance `0`.
  - Moves are 1 step orthogonally in the 4 directions: Down `(0, +1)`, Right `(+1, 0)`, Left `(-1, 0)`, Up `(0, -1)`.
  - Any in-bounds non-wall cell (`'.'`, `'S'`, or `'@'`) is traversable; `'#'` walls and out-of-bounds positions are blocked.
  - Return the distance as soon as any goal `'S'` is reached.
  - If a robot cannot reach any `'S'`, return a descriptive error.
- **Aggregation & Output:**
  - Each board's move count is the sum of the minimum move counts across all `'@'` robots on that board (`int64`).
  - Compute the product of the board move counts across all boards (`int64`, initialized to `1`).
  - Return the product in `pb.SolveResponse.BigAnswer` (`int64`).

## Test Cases (`day10_1.md`)
- Full 3-board sample from `day10_1.md` -> `48384`
- Individual boards from `day10_1.md`: Board 1 -> `28`, Board 2 -> `36`, Board 3 -> `48`
- Full 3-board sample with extra surrounding whitespace and multiple blank lines between boards -> `48384`
- Single board where one robot traverses another robot's `'@'` cell (`#@@.S#`) -> `5` (`3 + 2`)
- Invalid inputs (empty, whitespace-only, non-rectangular board, invalid character, board with no `'@'`, robot with no reachable `'S'`) -> error
