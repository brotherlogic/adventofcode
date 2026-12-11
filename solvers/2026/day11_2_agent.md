# Day 11 Part 2 — Agreed Approach

## Specification
- **Input format & syntax:** Identical to Part 1 (`parseDay11Instructions`):
  - Split `req.GetData()` on `\n`, trim leading and trailing whitespace on each line (`strings.TrimSpace`), and skip blank lines.
  - Require at least one instruction, and accept only `acc = acc + X` and `acc = X - acc` with optional `if acc < Y` or `if acc > Y` (all `X`, `Y` signed 64-bit integers).
  - Return a descriptive error on empty/whitespace-only or invalid input.
- **Reverse execution:**
  - Initialize a map (set) of possible `int64` values to `{2026}`.
  - All signed 64-bit integers (including negative numbers and `0`) are valid intermediate and initial values.
  - Iterate through the parsed instructions in reverse order (from the last instruction down to index `0`).
  - For each instruction, create a fresh map `next` and evaluate every value `v` in the current map:
    - Compute the inverse candidate `prev`:
      - For `acc = acc + X`: `prev = v - X`
      - For `acc = X - acc`: `prev = X - v`
    - If unconditional: add `prev` to `next`.
    - If conditional (`if acc < Y` or `if acc > Y`):
      - **Taken branch:** add `prev` to `next` if `prev` satisfies the condition (`prev < Y` for `<`, `prev > Y` for `>`).
      - **Not-taken branch:** add `v` to `next` if `v` does **not** satisfy the condition (`v >= Y` for `<`, `v <= Y` for `>`).
  - Replace the current map with `next`.
- **Output:** Return `int64(len(possible))` in `pb.SolveResponse.BigAnswer` (`0` with `nil` error if the map becomes empty).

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
- Invalid inputs (empty, whitespace-only, unsupported operators, unsupported conditional operators, wrong variable name, non-integer `X` or `Y`, extra tokens, malformed conditional) -> error
