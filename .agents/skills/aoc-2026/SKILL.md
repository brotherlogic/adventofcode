---
name: aoc-2026
description: >-
  Implements Advent of Code 2026 puzzle specs in Go under solvers/2026 strictly
  according to the user's stated approach, sample data, and expected output.
  Use whenever the user works on a 2026 Advent of Code day/part in solvers/2026.
---

# Advent of Code 2026 Go Workflow

Follow the strict "literal compiler" rules in `AGENTS.md` for all work in `solvers/2026`.

## File Conventions (`solvers/2026`)
- Implementation: `solvers/2026/day<N>.go` in `package main`.
- Tests: `solvers/2026/day<N>_test.go` in `package main`.
- Method signatures dispatched automatically by `solvers/2026/solver.go`:
  ```go
  func (s *Server) Day<N>Part<P>(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error)
  ```
- Response fields on `*pb.SolveResponse`:
  - Use `BigAnswer: int64(...)` for 64-bit integer answers (or `Answer: int32(...)` if small/specified).
  - Use `StringAnswer: ...` for string answers.

## Step-by-Step Procedure
1. **Review the user's spec only:**
   - Capture the day, part, sample input, expected output, and exact algorithm described by the user.
   - If a puzzle-logic detail is unspecified or ambiguous, ask a brief, neutral clarifying question before writing code. Do not suggest solutions or edge-case fixes.
2. **Write the sample test first** in `solvers/2026/day<N>_test.go`:
   - Add `TestDay<N>Part<P>(t *testing.T)` calling `(&Server{}).Day<N>Part<P>(context.Background(), &pb.SolveRequest{Data: data})` and checking against the user's expected output.
3. **Translate the spec literally** into `solvers/2026/day<N>.go`:
   - Implement the exact steps, data structures, and rules the user described—nothing more, nothing less.
   - Keep the Go code clean, readable, and straightforward so the user can inspect it if they want.
4. **Run the tests:**
   ```bash
   cd solvers/2026 && go test -v -run TestDay<N> ./...
   ```
5. **Report factual results only:**
   - **Pass:** Report pass status, answer, and runtime.
   - **Fail / Timeout:** First confirm there is no Go translation bug (code vs. user's written spec). If the code matches the spec, stop immediately and report expected vs. actual (plus runtime or requested trace output) without proposing algorithmic fixes or hints.
6. **Optional diagnostics:**
   - If the user asks for traces, intermediate state dumps, or input inspection scripts, provide factual output without interpreting the puzzle or proposing the fix unless explicitly asked.
