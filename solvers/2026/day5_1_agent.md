# Day 5 Part 1 — Agreed Approach

## Specification
- **Input format:** A single microwave puzzle passed in `req.GetData()` as whitespace-separated bracketed button tokens (`strings.Fields`, ignoring blank lines and extra whitespace).
  - If there are 0 tokens (empty or whitespace-only input), return `0`.
  - The press limit is fixed at `3` presses.
- **Button parsing & validation:** Every token must be enclosed in `[` and `]`. Only the 6 button forms below are allowed (any unrecognized token or `[/0]` returns a descriptive error), where `A` and `B` are non-negative integers (single- or multi-digit, ASCII digits `'0'`–`'9'` only):
  - `[A]`: If the current value is `0`, replace it with `A`; otherwise append `A`'s decimal digits to the base-10 representation of the current value and parse as base-10 `int64`.
  - `[*A]`: Multiply the current value by `A`.
  - `[/A]`: Integer-divide the current value by `A` (rounding down for non-negative values). Reject `A == 0` with an error.
  - `[A->B]`: Format the current value in base 10, replace all non-overlapping occurrences of `A` with `B` via `strings.ReplaceAll`, and parse the result as base-10 `int64` (dropping leading zeros, e.g. `"02"` -> `2`, `"00"` -> `0`).
  - `[oct]`: Format the current value in octal (`strconv.FormatInt(cur, 8)`), then parse that string as a base-10 `int64` (e.g. `9` -> `"11"` -> `11`, `0` -> `0`).
  - `[bksp]`: Remove the rightmost decimal digit (`cur / 10`), so single-digit values become `0`.
- **Tree search & pruning:** Level-by-level BFS for depths `0..3` starting from root `0`:
  - Initialize `seen := map[int64]bool{0: true}` and `frontier := []int64{0}`.
  - For each press `0..2`, apply every button to every value in `frontier`; if a resulting value is not already in `seen`, record it in `seen` and add it to `nextFrontier` (pruning any value already seen at an earlier or equal depth).
- **Output:** Sum all keys in `seen` and return the total in `pb.SolveResponse.BigAnswer` (`int64`).

## Test Cases (`day5_1.md`)
- `"[9] [*9] [/2] [1->9] [oct] [bksp]"` -> 22 reachable values `{0, 1, 2, 4, 5, 8, 9, 11, 13, 36, 40, 49, 81, 89, 99, 119, 121, 143, 729, 819, 891, 999}`, sum `4268`
- Empty / whitespace-only input -> `0`
- Invalid button tokens or `[/0]` -> error
