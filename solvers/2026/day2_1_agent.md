# Day 2 Part 1 — Agreed Approach

## Specification
- **Waypoint string:** Fixed string `"roygbv"` repeating infinitely (`roygbvroygbvroygbv...`).
- **Input format:** A single program string passed in `req.GetData()`.
  - Trim leading and trailing whitespace and newlines (`strings.TrimSpace`).
  - Return an error if any character in the trimmed program is not in `"roygbv"`.
- **Graph construction:** Build a directed weighted graph mapping each waypoint character in `"roygbv"` to every target waypoint character in `"roygbv"` using the rightward wrap-around step distance:
  - For `from` at index `i` and `to` at index `j` in `"roygbv"` (length `n = 6`):
    - `dist = (j - i + n) % n`
    - If `dist == 0` (moving right to the next occurrence of the same character), `dist = n` (`6`).
  - Examples: `'r' -> 'o' = 1`, `'r' -> 'y' = 2`, `'v' -> 'r' = 1`, `'o' -> 'r' = 5`, `'r' -> 'r' = 6`, `'v' -> 'v' = 6`.
- **Program execution:**
  - Start standing on `'r'` (index 0 of `"roygbv"`), with `total = 0`.
  - For each character `target` in the trimmed program string:
    - Look up the directed edge weight `graph[current][target]` (returning an error if the character is invalid).
    - Add the edge weight to `total`.
    - Set `current = target`.
  - Return `total` in `pb.SolveResponse.BigAnswer` (`int64`).

## Test Cases (`day2_1.md`)
- `"roygbv"` -> `11`
- `"vbgyor"` -> `30`
- `"vvvvvv"` -> `35`
