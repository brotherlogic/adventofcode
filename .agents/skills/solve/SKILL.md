---
name: solve
description: >-
  Discovers the earliest solvers/<YYYY>/day<D>_<P>.md file lacking a corresponding
  _agent.md specification (or uses an explicit target), runs a /grill-me interview
  for new puzzles or backfills _agent.md for already-implemented puzzles, verifies
  tests, and opens a PR on a feature branch. Use whenever the user invokes /solve
  or asks to solve the next pending day specification.
---

# Advent of Code `/solve` Workflow

This skill automates the end-to-end puzzle specification, implementation, and PR workflow for `solvers/<YYYY>/day<D>_<P>.md` files, handling **at most one puzzle per invocation**.

> [!IMPORTANT]
> **Strict Rules for `solvers/2026/`:** Whenever the selected puzzle is under `solvers/2026/`, you MUST strictly obey `AGENTS.md` ("Human = Algorithm, Agent = Literal Compiler") and `.agents/skills/aoc-2026/SKILL.md`:
> - Never design, alter, or optimize the algorithm, and never infer unstated puzzle rules.
> - Never volunteer hints, spoilers, or algorithmic suggestions—even when a test fails or times out.
> - If tests fail after verifying the Go code literally matches the spec, stop immediately and report factual expected vs. actual output and runtime.
>
> For other years (`solvers/2015`–`solvers/2025`), follow that year's existing language, directory layout, and test conventions.

---

## Step 1: Discover and Select One Target (One Puzzle Per Turn)

1. **Explicit Target Override:** If the user passed a target with `/solve` (e.g., `/solve 2026/day5_2` or `/solve solvers/2026/day5_2.md`), resolve it to `solvers/<YYYY>/day<D>_<P>.md`.
2. **Automatic Discovery:** Otherwise, scan `solvers/` for files matching `solvers/<YYYY>/day<D>_<P>.md` (where `YYYY`, `D`, `P` are positive integers, excluding `*_agent.md`) whose sibling `solvers/<YYYY>/day<D>_<P>_agent.md` does not exist.
3. **Date Ordering:** Sort matches ascending by numeric `(YYYY, D, P)` (e.g., `2026/day1_1.md` -> `2026/day1_2.md` -> `2026/day5_2.md`).
4. **Single Selection:** Select **only the first** matching file. If no matching files exist, inform the user and stop.

---

## Step 2: Detect Existing Implementation (Backfill vs. New Puzzle)

Inspect the target year's solver directory to see whether `Day <D> Part <P>` is already implemented in code (e.g., `func (s *Server) Day<D>Part<P>` in `solvers/<YYYY>/day<D>.go` for Go years, or the corresponding method/module for other years):

- **If already implemented (Backfill Mode):**
  1. Skip the `/grill-me` interview.
  2. Read `solvers/<YYYY>/day<D>_<P>.md`, the existing solver code, and the existing test file.
  3. Write `solvers/<YYYY>/day<D>_<P>_agent.md` accurately documenting the existing implementation's specification and test cases (matching the style of `solvers/2026/day4_1_agent.md` / `day5_1_agent.md`).
  4. Run the day's tests and the full test suite for `solvers/<YYYY>/` to verify they pass.
  5. Proceed directly to **Step 6** (staging only `day<D>_<P>_agent.md`, plus `day<D>_<P>.md` if untracked or modified).
- **If not yet implemented (New Puzzle Mode):** Continue to **Step 3**.

---

## Step 3: Interview (`/grill-me`)

1. Read `solvers/<YYYY>/day<D>_<P>.md` and inspect the target year's existing solver and test conventions first—never ask questions that can be answered from the codebase.
2. Walk through every branch of the specification and resolve ambiguities (input parsing, edge cases, bounds, error handling, return type, test expectations) using `ask_question`:
   - Ask **one question at a time**.
   - Put the recommended answer first, prefixed with `(Recommended)`.
   - For `solvers/2026/`, keep questions and recommended options strictly neutral and grounded in the user's written spec (no hints, spoilers, or algorithmic suggestions).

---

## Step 4: Write `solvers/<YYYY>/day<D>_<P>_agent.md`

Create `solvers/<YYYY>/day<D>_<P>_agent.md` capturing the agreed approach in the repository's standard format:
- `# Day <D> Part <P> — Agreed Approach`
- `## Specification` (input format, exact rules/operations, edge cases, output field/type)
- `## Test Cases (\`day<D>_<P>.md\`)` (samples, edge cases, invalid input expectations)

---

## Step 5: Implement and Verify

1. Write the sample and edge-case tests first (e.g., `solvers/<YYYY>/day<D>_test.go` for Go years, per `.agents/skills/aoc-2026/SKILL.md`).
2. Implement the solution literally according to `day<D>_<P>_agent.md` (e.g., `Day<D>Part<P>` in `solvers/<YYYY>/day<D>.go`).
3. Run both the day-specific tests and the full year test suite (e.g., `cd solvers/<YYYY> && go test -v -run TestDay<D> ./... && go test ./...`).
4. **Gate:** Only proceed to Step 6 if all tests pass.
   - If a test fails, do **not** commit or push. For `solvers/2026/`, verify literal translation first; if the code faithfully matches `day<D>_<P>_agent.md`, stop immediately and report expected vs. actual output and runtime without altering the algorithm or offering hints.

---

## Step 6: Feature Branch, Commit, Push, and Open PR

1. Fetch the latest `main`:
   ```bash
   git fetch origin main
   ```
2. Choose a feature branch name (never commit directly to `main`):
   - New 2026 puzzle: `day<D>_part<P>`
   - New non-2026 puzzle: `<YYYY>_day<D>_part<P>`
   - Backfill-only `_agent.md` (or if the primary branch name already exists locally or on `origin`): append `_agent` (e.g., `day<D>_part<P>_agent`).
3. Create and switch to the feature branch off `origin/main`:
   ```bash
   git checkout -b <branch> origin/main
   ```
   Ensure the target puzzle's files are preserved in the working tree and unrelated untracked files (such as other pending `day*_*.md` files) remain untouched.
4. Stage **only** the files belonging to this puzzle (`day<D>_<P>.md`, `day<D>_<P>_agent.md`, and the created/modified solver and test files).
5. Commit with a clear message:
   - New puzzle: `"Implement <YYYY> Day <D> Part <P>"`
   - Backfill: `"Document <YYYY> Day <D> Part <P> spec"`
6. Push and open a PR without auto-merging:
   ```bash
   git push -u origin <branch>
   gh pr create --fill
   ```
7. Report a concise factual summary including clickable links to the files created/updated, test results, and the PR URL.
