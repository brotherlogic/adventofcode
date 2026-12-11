# Day 11 Part 1 — Agreed Approach

## Specification
- **Input format:** Instructions in `req.GetData()`, split on `\n`, trim leading and trailing whitespace on each line (`strings.TrimSpace`), and skip blank lines.
  - Return a descriptive error on empty or whitespace-only input (0 instructions).
- **Instruction syntax:** Tokenize each non-empty line with `strings.Fields`. Accept only:
  - Unconditional (5 tokens):
    - `acc = acc + X` (`X` is a signed 64-bit integer)
    - `acc = X - acc` (`X` is a signed 64-bit integer)
  - Conditional (9 tokens): one of the two instructions above followed by:
    - `if acc < Y` (execute only if `acc < Y`, strictly less than; `Y` is a signed 64-bit integer)
    - `if acc > Y` (execute only if `acc > Y`, strictly greater than; `Y` is a signed 64-bit integer)
  - Return a descriptive error (including 1-based line number) for any line with a different token count, unsupported operator/tokens, or non-integer `X` / `Y`.
- **Execution:**
  - Start with `acc := int64(2026)`.
  - Run each instruction in order once:
    - If a postfix conditional is present, check `acc < Y` or `acc > Y` against the current `acc`; if false, skip the instruction.
    - If executed:
      - `acc = acc + X` sets `acc = acc + X`.
      - `acc = X - acc` sets `acc = X - acc`.
- **Output:** Return the final `acc` in `pb.SolveResponse.BigAnswer` (`int64`).

## Test Cases (`day11_1.md`)
- Sample from `day11_1.md` (12 instructions) -> `3545`
- Sample with extra leading/trailing whitespace and blank lines -> `3545`
- Strict inequality boundary cases (`acc = acc + 10 if acc < 2026` -> `2026`, `acc = acc + 10 if acc > 2026` -> `2026`, `acc = acc + 10 if acc < 2027` -> `2036`, `acc = acc + 10 if acc > 2025` -> `2036`)
- Negative operand/result cases (`acc = 1000 - acc` then `acc = -500 - acc` -> `526`)
- Invalid inputs (empty, whitespace-only, unsupported operators, unsupported conditional operators, wrong variable name, non-integer `X` or `Y`, extra tokens, malformed conditional) -> error
