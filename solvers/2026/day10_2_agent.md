# Day 10 Part 2 — Agreed Approach

## Specification
- **Input format:** One or more rectangular boards passed in `req.GetData()`, separated by one or more blank lines, parsed and validated identically to Part 1 (`parseDay10Boards`):
  - Split on `\n`, trim leading and trailing whitespace on each line (`strings.TrimSpace`), ignore leading and trailing blank lines, and group consecutive non-empty lines into boards separated by one or more blank lines.
  - Return a descriptive error on empty or whitespace-only input (0 boards), non-rectangular boards (rows of differing widths within a board), any character outside `{'#', '.', '@', 'S'}`, or any board containing no `'@'` robot.
- **Unison multi-robot BFS per board:**
  - On each board, collect all `N` starting `'@'` robot positions in row-major scan order (`y` from `0` to `height-1`, `x` from `0` to `width-1`).
  - Represent each state by the ordered tuple of all `N` robot positions in that scan order, with `visited` tracking seen position tuples so states already reached are not re-explored.
  - Initialize the BFS queue with the starting positions at distance `0` and mark the starting tuple as visited.
  - At each step from the current state, try each of the 4 orthogonal unison instructions in `day10Dirs` order: Down `(0, +1)`, Right `(+1, 0)`, Left `(-1, 0)`, Up `(0, -1)`.
  - For each robot `i` at `(x, y)`:
    - Compute `(nx, ny) = (x + dx, y + dy)`.
    - If `(nx, ny)` is out of bounds or `board[ny][nx] == '#'`, the robot ignores the instruction and stays at `(x, y)`.
    - Otherwise, the robot moves to `(nx, ny)`.
    - Robots do not block each other (multiple robots may occupy the same cell, including the same `'S'`), and a robot currently on `'S'` continues to move on subsequent instructions unless blocked by `'#'` or a board boundary.
  - If the resulting ordered tuple of `N` positions has already been visited, skip it.
  - If every robot in the resulting state is on a cell with `board[y][x] == 'S'`, return `cur.dist + 1`.
  - Otherwise, mark the tuple visited and enqueue it at `cur.dist + 1`.
  - If the queue empties without finding a state where all robots are on `'S'` simultaneously, return a descriptive error.
- **Aggregation & Output:**
  - Each board's value is the minimum number of unison instructions required for all robots on that board to be on `'S'` simultaneously (`int64`).
  - Compute the product of the board values across all boards (`int64`, initialized to `1`).
  - Return the product in `pb.SolveResponse.BigAnswer` (`int64`).

## Test Cases (`day10_2.md`)
- Full 3-board sample from `day10_2.md` -> `11424`
- Full 3-board sample with extra surrounding whitespace and multiple blank lines between boards -> `11424`
- Wall-ignore alignment (`######\n#@..S#\n######\n##@.S#\n######`) -> `3`
- Multiple robots sharing cells and the same goal (`#####\n#@@S#\n#####`) -> `2`
- Robot moving off `'S'` and returning so all robots finish on `'S'` together (`#######\n#@S.###\n#######\n#@..S.#\n#######`) -> `5`
- Invalid and unreachable inputs (empty, whitespace-only, non-rectangular board, invalid character, board with no `'@'`, unreachable `'S'`, and individually reachable `'S'` cells that can never be occupied simultaneously) -> error
