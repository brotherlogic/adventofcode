# Day 2 Part 2 — Agreed Approach

## Specification
- **Waypoint string:** Fixed string `"roygbv"` repeating infinitely (`roygbvroygbvroygbv...`).
- **Input format:** A single program string passed in `req.GetData()`.
  - Trim leading and trailing whitespace and newlines (`strings.TrimSpace`).
  - Return an error if any character in the trimmed program is not in `"roygbv"`.
- **Step (a) — Rearrangement:**
  - Count occurrences of each valid character in the trimmed program.
  - Rebuild the program string in the fixed order `'r'`, `'v'`, `'b'`, `'g'`, `'y'`, `'o'` (`"rvbgyo"`), skipping any character with count 0.
- **Step (b) — Distance calculation:**
  - Reuse Day 2 Part 1's exact rules on the rearranged program:
    - Directed weighted graph on `"roygbv"` (length `n = 6`) with rightward wrap-around step distance (`dist = (j - i + n) % n`, or `6` if `dist == 0`).
    - Start standing on `'r'`, with `total = 0`.
    - For each character `target` in the rearranged program, add `graph[current][target]` to `total` and set `current = target`.
  - Return `total` in `pb.SolveResponse.BigAnswer` (`int64`).

## Test Cases (`day2_2.md`)
- `"rybryb"` -> `32`
- `"vrvbvg"` -> `33`
- `"groovyyoyo"` -> `55`
- `"roygbvroygbvroygbv"` -> `103`
