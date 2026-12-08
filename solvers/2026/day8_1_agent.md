# Day 8 Part 1 — Agreed Approach

## Specification
- **Input format:** Lines in `req.GetData()` specifying the seed and password parameters.
  - Split on `\n`, trim leading and trailing whitespace on each line (`strings.TrimSpace`), and skip blank lines.
  - Return a descriptive error on empty or whitespace-only input.
  - Parse three `Key: Value` lines (splitting on the first `:` via `strings.Cut(line, ":")`, trimming both key and value), accepted in any order:
    - `Seed`: non-empty string
    - `Password start`: integer `>= 1` (1-indexed)
    - `Password length`: integer `>= 1`
  - Return a descriptive error on lines without `:`, unknown keys, duplicate keys, missing required keys, empty `Seed`, non-integer `Password start` or `Password length`, `Password start < 1`, or `Password length < 1`.
- **Password string generation:**
  - Start with `buf := []byte(input.seed)`.
  - Compute `targetLen := (input.start - 1) + input.length` (using 1-indexed `Password start`).
  - Repeat for `n := 1; len(buf) < targetLen; n++`:
    - Let `startIdx := n - 1` (0-based index of the 1-indexed `n`th letter).
    - If `startIdx + n > len(buf)`, return a descriptive error because fewer than `n` letters are available starting from the `n`th letter.
    - Take the `n` letters `buf[startIdx : startIdx+n]` and append them in reverse order to the end of `buf`.
  - Extract the substring of length `input.length` starting at 1-indexed position `input.start`: `string(buf[input.start-1 : input.start-1+input.length])`.
- **Output:** Return the extracted password string in `pb.SolveResponse.StringAnswer`.

## Test Cases (`day8_1.md`)
- Sample from `day8_1.md` (`Seed: abcde`, `Password start: 60`, `Password length: 8`) -> `"dceacbed"`
- Sample with extra whitespace, blank lines, and reordered fields -> `"dceacbed"`
- Seed already long enough (`Seed: abcde`, `Password start: 2`, `Password length: 3`) -> `"bcd"`
- Worked example prefixes from `day8_1.md`:
  - Step 1 (`Seed: abcde`, `Password start: 1`, `Password length: 6`) -> `"abcdea"`
  - Step 2 (`Seed: abcde`, `Password start: 1`, `Password length: 8`) -> `"abcdeacb"`
  - Step 3 (`Seed: abcde`, `Password start: 1`, `Password length: 11`) -> `"abcdeacbedc"`
- Invalid inputs (empty/whitespace-only, missing required keys, line without `:`, unknown key, duplicate key, empty `Seed`, non-integer `Password start` or `Password length`, `Password start < 1`, `Password length < 1`, seed too short to take `N` letters at step `N`) -> error
