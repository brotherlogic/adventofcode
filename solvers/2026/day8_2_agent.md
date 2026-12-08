# Day 8 Part 2 — Agreed Approach

## Specification
- **Scope:** Implement `Day8Part2` using backward index resolution without constructing the full expanded string. Keep `Day8Part1`'s forward string-building behavior intact (sharing `parseDay8Input`, upgraded to `int64` for `start`).
- **Input format:** Reuse `parseDay8Input` on `req.GetData()` (trim lines, skip blank lines, require `Seed` non-empty, `Password start` integer `>= 1` parsed as `int64`, `Password length` integer `>= 1`; return a descriptive error on empty input, missing `:`, unknown/duplicate/missing keys, or invalid values).
- **Part 2 start offset:** Add `day8Part2StartOffset = int64(100000000000000)` (`10^14`) to `input.start` to obtain 1-indexed `effectiveStart`. Return a descriptive error on `int64` overflow when computing `effectiveStart` or `lastIdx := (effectiveStart - 1) + int64(input.length) - 1`.
- **Triangle-number step lookup (`day8Triangle`, `findDay8Step`):**
  - Base string `seed` has length `L = int64(len(input.seed))` covering 0-based indices `0 .. L-1`.
  - Step `n >= 1` appends `n` characters at 0-based indices `[L + T(n-1), L + T(n) - 1]`, where `T(k) = k*(k+1)/2` (`day8Triangle(k)` computes `(k/2)*(k+1)` for even `k` and `k*((k+1)/2)` for odd `k` to avoid intermediate `int64` overflow up to `maxDay8TriangleN = 4294967295`).
  - For any 0-based index `idx >= L`, let `rem = idx - L` and find the smallest `n >= 1` such that `day8Triangle(n) > rem` via binary search over `[1, maxDay8TriangleN]` (return a descriptive error if `rem >= day8Triangle(maxDay8TriangleN)`).
- **Early-step seed length validation:**
  - Compute `lastIdx = (effectiveStart - 1) + int64(input.length) - 1`.
  - If `lastIdx >= L`, find `maxN, err := findDay8Step(lastIdx - L)` (the total number of additions required to reach the needed string length).
  - Verify that every earlier step `1 .. maxN` has at least `n` characters starting from the 1-indexed `n`-th character: check `2*n - 1 <= L + day8Triangle(n-1)` for `n = 1 .. min(maxN, 3)` (the only steps where `L + n*(n-1)/2 < 2*n - 1` can occur) and also check `2*n - 1 <= prevLen` at every step visited during backward resolution. Return the same descriptive error as Part 1 (`step %d requires %d characters from index %d, but string length is %d`) if violated (e.g., `Seed: a`).
- **Backward character resolution (`resolveDay8Char`):**
  - For each password position `i = 0 .. input.length-1`, start at 0-based index `idx = (effectiveStart - 1) + int64(i)`.
  - While `idx >= L`:
    - Find step `n` for `rem = idx - L`.
    - Compute `prevLen = L + day8Triangle(n-1)` and check `2*n - 1 <= prevLen`.
    - Compute 0-based offset within addition `n`: `offset = idx - prevLen` (`0 <= offset < n`).
    - Since step `n` reversed the `n` characters at 0-based `[n-1, 2*n-2]`, map backwards: `idx = (2*n - 2) - offset`.
  - Once `idx < L`, take `seed[idx]`.
- **Output:** Return the resolved password string in `pb.SolveResponse.StringAnswer`.

## Test Cases (`day8_2.md`)
- Sample from `day8_2.md` (`Seed: abcde`, `Password start: 60`, `Password length: 8`) -> `"edebcaac"`
- Sample with extra whitespace, blank lines, and reordered fields -> `"edebcaac"`
- Cross-check helper `solveDay8Backward` (with `startOffset = 0`) against Part 1 sample (`Seed: abcde`, `Password start: 60`, `Password length: 8` -> `"dceacbed"`), `seed_already_long_enough`, and worked prefixes (`abcdea`, `abcdeacb`, `abcdeacbedc`)
- Invalid inputs (`TestDay8Part2InvalidInput`): empty/whitespace-only, missing required keys, line without `:`, unknown key, duplicate key, empty `Seed`, non-integer `Password start` or `Password length`, `Password start < 1`, `Password length < 1`, `seed_too_short_for_step` (`Seed: a`), and `int64` overflow on `Password start` -> error
