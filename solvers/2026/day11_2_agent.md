# Day 11 Part 2 — Agreed Approach

## Specification
- **Input format & syntax:** Identical to Part 1 (`parseDay11Instructions`):
  - Split `req.GetData()` on `\n`, trim leading and trailing whitespace on each line (`strings.TrimSpace`), and skip blank lines.
  - Require at least one instruction, and accept only `acc = acc + X` and `acc = X - acc` with optional `if acc < Y` or `if acc > Y` (all `X`, `Y` signed 64-bit integers).
  - Return a descriptive error on empty/whitespace-only or invalid input.
- **Reverse execution (inclusive ranges):**
  - Initialize the set of possible `int64` values as a slice of inclusive ranges `[{2026, 2026}]`.
  - All signed 64-bit integers (including negative numbers and `0`) are valid intermediate and initial values.
  - Iterate through the parsed instructions in reverse order (from the last instruction down to index `0`).
  - For each instruction, compute a new list of candidate inclusive ranges `next` from every range `[lo, hi]` in `ranges`:
    - Invert `[lo, hi]`:
      - For `acc = acc + X`: `inv = [lo - X, hi - X]`
      - For `acc = X - acc`: `inv = [X - hi, X - lo]`
    - If unconditional: append `inv` to `next`.
    - If conditional (`if acc < Y` or `if acc > Y`):
      - **Taken branch:** clamp `inv` to `<= Y - 1` (for `< Y`) or `>= Y + 1` (for `> Y`); append only if non-empty (`lo <= hi`).
      - **Not-taken branch:** clamp `[lo, hi]` to `>= Y` (for `< Y`) or `<= Y` (for `> Y`); append only if non-empty (`lo <= hi`).
  - After processing the instruction, sort `next` by `(lo, hi)` and merge any overlapping or immediately adjacent ranges (`c <= b + 1` -> `[a, max(b, d)]`), replacing `ranges` with the merged slice.
- **Output:** Sum `r.hi - r.lo + 1` across all final merged ranges and return it in `pb.SolveResponse.BigAnswer` (`0` with `nil` error if no ranges remain).

## Test Cases (`day11_2.md`)
- Sample from `day11_2.md` (12 instructions) -> `40`
- Sample with extra leading/trailing whitespace and blank lines -> `40`
- Unconditional add (`acc = acc + 10`) -> `1`
- Unconditional sub-from (`acc = 1000 - acc`) -> `1`
- Conditional with both branches valid (`acc = acc + 10 if acc < 2020`) -> `2`
- Conditional strict `<` boundary equality (`acc = acc + 10 if acc < 2026`) -> `2`
- Conditional taken branch rejected at boundary (`acc = acc + 10 if acc < 2016`) -> `1`
- Conditional `>` with both branches valid (`acc = acc + -10 if acc > 2030`) -> `2`
- Conditional producing negative starting value (`acc = 1000 - acc if acc < 0`) -> `2`
- Unreachable zero-solution cases (`acc = acc + -10 if acc < 2030` -> `0`, `acc = 4000 - acc if acc > 2000` -> `0`)
- Partial range split with `acc = acc + X if acc < Y` (`acc = acc + 10 if acc < 2385` / `acc = 4769 - acc if acc < 2385` / `acc = acc + -359`) -> `3`
- Partial range split with `acc = X - acc if acc > Y` merging adjacent sub-ranges (`acc = 4769 - acc if acc > 2384` / `acc = 4769 - acc if acc < 2385` / `acc = acc + -359`) -> `2`
- Range merge unit tests (`mergeDay11Ranges` on empty, single, unsorted overlapping, contained, adjacent, and disjoint ranges)
- Invalid inputs (empty, whitespace-only, unsupported operators, unsupported conditional operators, wrong variable name, non-integer `X` or `Y`, extra tokens, malformed conditional) -> error
