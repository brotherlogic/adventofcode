# Day 7 Part 2 — Agreed Approach

## Specification
- **Input format & parsing:** Reuse Part 1's `parseDay7Instructions` on `req.GetData()` (lines split on `\n`, trimmed with `strings.TrimSpace`, skipping blank lines; descriptive error on empty or whitespace-only input, malformed lines, or non-integer coordinates).
- **Instruction forms** (tokenized with `strings.Fields`, single-token location names):
  - `<A> is at <x>,<y>`: defines absolute `int64` coordinates `(x, y)` for `<A>`.
  - `<B> is <dx>,<dy> from <A>`: defines `<B>` at `(A.x + dx, A.y + dy)`, where `dx` and `dy` are signed `int64` integers (optional leading `+` or `-`). Also appends the derived inverted rule for `<A>`: `(B.x - dx, B.y - dy)`.
  - `<C> is between <A> and <B>`: defines `<C>` at midpoint `((A.x + B.x) / 2, (A.y + B.y) / 2)` using `int64` integer division. Also appends derived inverted rules for `<A>` (`(2*C.x - B.x, 2*C.y - B.y)`) and `<B>` (`(2*C.x - A.x, 2*C.y - A.y)`).
  - All explicit and derived rules for each location name are appended directly to `rules[name]` in input order (`map[string][]day7Rule`).
- **Recursive resolution with memoization:**
  - Reuse Part 1's resolution logic via shared helper `solveDay7Target(req.GetData(), "X")`:
    - Per-solve resolved-locations cache (`map[string]day7Point`) and `visiting` map (`map[string]bool`) to detect dependency cycles.
    - Candidate rule ordering via `orderedDay7Rules`: snapshot candidate rules for a location into fully-ready rules in input order (`is at` always ready; `from <A>` ready when `<A>` is in `resolved`; `between <A> and <B>` and inverted `between` rules ready when both referenced locations are in `resolved`), followed by remaining rules in input order.
    - Try each candidate rule in order; on any resolution error (dependency cycle or undefined location), record the error and continue to the next candidate rule. Only if all candidate rules for that location fail, return a `*day7ResolveError` summarizing all failed candidate branches (`unable to resolve location "<name>" (...)`) so callers higher up can try their next candidate rule. When top-level resolution fails, `solveDay7Target` appends a bounded per-solve resolution trace (`trace:`, capped at 200 lines / 8192 bytes) to the returned error.
    - Unreachable definitions referencing undefined locations (including an unreachable `SHOVEL` or `G is +0,-0 from H`) are never visited and do not cause an error.
  - Start resolution from `"X"` instead of `"SHOVEL"`.
- **Output:** Return `"x,y"` (formatted with `fmt.Sprintf("%d,%d", pt.x, pt.y)`) in `pb.SolveResponse.StringAnswer`.

## Test Cases (`day7_2.md`)
- Adapted Part 1 sample targeting `X` (including unreachable `G is +0,-0 from H`) -> `"10185,13797"`
- Adapted sample with extra whitespace and blank lines -> `"10185,13797"`
- Direct absolute `X` definition (`"X is at -5,12"`) -> `"-5,12"`
- Signed/negative coordinates and odd-sum midpoint integer division (`A is at 1,3`, `B is at 2,-4`, `X is between A and B`) -> `"1,0"`
- Deep 50-level diamond DAG targeting `X` -> `"100,200"`
- Duplicate definitions targeting `X`:
  - Prefers `is at` over an unresolved option -> `"42,-7"`
  - Prefers `from <P>` when `<P>` is already resolved -> `"12,18"`
  - Prefers `between <P> and <Q>` when both `<P>` and `<Q>` are already resolved -> `"20,30"`
  - Does not treat `between <A> and <MISSING>` as ready when only one ref is resolved -> `"20,30"`
  - Multiple fully-ready options pick the first in input order -> `"1,2"`
  - Random selection among unresolved consistent options (20 iterations) -> `"10,5"`
  - Unreachable duplicate definitions (including an unreachable `SHOVEL`) are ignored -> `"3,4"`
- Inverted rules targeting `X`:
  - `inverted_from`: `"A is +3,-4 from X\nA is at 10,20"` -> `"7,24"`
  - `inverted_between_first`: `"M is between X and B\nM is at 10,20\nB is at 14,16"` -> `"6,24"`
  - `inverted_between_second`: `"M is between A and X\nM is at 10,20\nA is at 6,24"` -> `"14,16"`
- Fallback resolution targeting `X`:
  - `fallback_after_cycle_at_child`: `"X is +1,+0 from A\nA is +2,+3 from B\nB is at 10,20"` -> `"13,23"`
  - `fallback_bubbles_up`: `"X is +1,+0 from A\nA is +1,+0 from DEADEND\nX is +2,+3 from B\nB is at 10,20"` -> `"12,23"`
- Invalid inputs (empty/whitespace-only, malformed lines, bad coordinate count, non-integer coordinates, missing `X` even when `SHOVEL` is defined, undefined reachable dependency, direct cycle, indirect cycle, duplicate options all unresolved and invalid) -> error
- Diagnostic failure trace (`TestDay7FailureTrace`) -> error includes all failed branches and `trace:` output
