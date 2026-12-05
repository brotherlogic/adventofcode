# Day 1 Part 2 — Agreed Approach

## Specification
- **Input format:** A newline-separated list of integers passed in `req.GetData()`.
  - Split on `\n`, trim leading and trailing whitespace on each line (`strings.TrimSpace`), and skip blank lines.
  - Parse each non-empty line as a base-10 64-bit signed integer (`strconv.ParseInt(line, 10, 64)`); return a descriptive error if any line is not a valid integer.
- **Counting and selection:**
  - Reuse the shared `sortedNumberCounts` helper from Part 1:
    - Build a frequency map (`map[int64]int`) counting occurrences of each distinct integer.
    - Require at least 3 distinct integers; return a descriptive error if fewer than 3 distinct integers are present.
    - Convert the map entries to `{num, count}` structs and sort in descending order by `count` (`entries[i].count > entries[j].count`, with no secondary tie-breaker).
  - Select the three numbers at the end of the sorted slice (lowest counts: `entries[n-3].num`, `entries[n-2].num`, `entries[n-1].num`, where `n = len(entries)`).
- **Output:** Multiply those three numbers together (`entries[n-3].num * entries[n-2].num * entries[n-1].num`) and return the product in `pb.SolveResponse.BigAnswer` (`int64`).

## Test Cases (`day1_2.md`)
- Sample 21-integer input (same as Part 1; lowest counts: `78` × 3, `45` × 2, `55` × 1) -> `193050` (`78 * 45 * 55`) (`TestDay1Part2`)
