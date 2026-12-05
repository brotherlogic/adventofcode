# Day 1 Part 1 — Agreed Approach

## Specification
- **Input format:** A newline-separated list of integers passed in `req.GetData()`.
  - Split on `\n`, trim leading and trailing whitespace on each line (`strings.TrimSpace`), and skip blank lines.
  - Parse each non-empty line as a base-10 64-bit signed integer (`strconv.ParseInt(line, 10, 64)`); return a descriptive error if any line is not a valid integer.
- **Counting and selection:**
  - Build a frequency map (`map[int64]int`) counting occurrences of each distinct integer.
  - Require at least 3 distinct integers; return a descriptive error if fewer than 3 distinct integers are present.
  - Convert the map entries to `{num, count}` structs and sort in descending order by `count` (`entries[i].count > entries[j].count`, with no secondary tie-breaker).
  - Select the three numbers with the highest counts (`entries[0].num`, `entries[1].num`, `entries[2].num`).
- **Output:** Multiply those three numbers together (`entries[0].num * entries[1].num * entries[2].num`) and return the product in `pb.SolveResponse.BigAnswer` (`int64`).

## Test Cases (`day1_1.md`)
- Sample 21-integer input (highest counts: `57` × 6, `43` × 5, `76` × 4) -> `186276` (`57 * 43 * 76`) (`TestDay1Part1`)
- Fewer than 3 distinct integers (`10`, `10`, `20`) -> error (`TestDay1Part1FewerThanThreeDistinct`)
