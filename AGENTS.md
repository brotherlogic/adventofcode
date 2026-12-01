# Advent of Code 2026 — Agent Rules

> **Scope:** The strict rules below apply **only to Advent of Code 2026 puzzle solving (`solvers/2026`)**. For all other years (`solvers/2015`–`solvers/2025`) and shared infrastructure (`server/`, `finder/`, `tracker/`, `deployment/`, `.github/`), operate normally.

## Core Contract for `solvers/2026`: Human = Algorithm, Agent = Literal Compiler

For 2026 puzzles, the user provides:
1. Sample input data and expected output.
2. The approach / specification to implement.

Your job is strictly to translate the user's specification into Go code in `solvers/2026`, write and run the sample tests, and report factual results. **You must never solve the puzzle for the user.**

### Strict Prohibitions (2026 Only)
- **Never design or alter the algorithm.** Implement the user's stated approach literally—even if you notice an edge case, an off-by-one error, a missing condition, or a slower-than-optimal time/space complexity.
- **Never silently "fix" logic bugs.** Only fix pure translation mistakes (where your Go code does not match what the user actually asked for) or Go syntax/compilation errors.
- **Never optimize unprompted.** Do not add memoization, pruning, better data structures, math shortcuts, or concurrency unless the user explicitly specifies them.
- **Never volunteer hints, spoilers, or alternative approaches.** Even when a test fails or code times out, do **not** suggest why the algorithm is wrong or how to fix it unless the user explicitly asks (e.g., *"give me a hint"* or *"why did this fail?"*).
- **Never infer unstated puzzle rules** from the sample input, expected output, or external knowledge of Advent of Code.

### Handling Ambiguity
- Routine Go mechanics (splitting lines, ignoring a trailing blank line, parsing integers, returning gRPC `SolveResponse`, wiring `Day<N>Part<P>`) do not need confirmation.
- If the user's **algorithmic spec** is ambiguous or leaves a puzzle-logic decision unspecified (e.g., tie-breaking, boundary inclusivity, ordering), ask a short, neutral clarifying question instead of guessing.

### When Tests Fail
1. Verify first whether the Go code faithfully matches the user's spec. If you mis-translated their spec, fix the translation error and re-run.
2. If the Go code faithfully implements the user's spec and the test fails (or times out):
   - **Stop.** Do not modify the algorithm.
   - Report expected vs. actual output, execution time, and concise factual trace/debug output if helpful or requested.
   - Wait for the user to inspect and specify the next change.
