# Day 7 Part 2 — Agreed Approach

## Specification
- **Input format & parsing:** Reuse Part 1's `parseDay7Instructions` on `req.GetData()` (lines split on `\n`, trimmed with `strings.TrimSpace`, skipping blank lines; descriptive error on empty or whitespace-only input, malformed lines, or non-integer coordinates).
- **Instruction forms** (tokenized with `strings.Fields`, single-token location names):
  - `<A> is at <x>,<y>`: defines absolute `int64` coordinates `(x, y)` for `<A>`.
  - `<B> is <dx>,<dy> from <A>`: defines `<B>` at `(A.x + dx, A.y + dy)`, where `dx` and `dy` are signed `int64` integers (optional leading `+` or `-`).
  - `<C> is between <A> and <B>`: defines `<C>` at midpoint `((A.x + B.x) / 2, (A.y + B.y) / 2)` using `int64` integer division.
  - Repeated definitions for the same location name are all retained in input order (`map[string][]day7Rule`).
- **Recursive resolution with memoization:**
  - Reuse Part 1's resolution logic via shared helper `solveDay7Target(req.GetData(), "X")`:
    - Per-solve resolved-locations cache (`map[string]day7Point`) and `visiting` map (`map[string]bool`) to detect dependency cycles.
    - Rule selection via `selectDay7Rule`: when a location has multiple options, choose the first **fully-ready** option in input order (`is at` always ready; `from <A>` ready when `<A>` is in `resolved`; `between <A> and <B>` ready when both `<A>` and `<B>` are in `resolved`); otherwise pick one option at random (`math/rand/v2`).
    - Evaluate only the chosen option; if `"X"` or any dependency required by the chosen option is undefined, or if a dependency cycle is encountered, return a descriptive error immediately without falling back to other options for that location.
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
- Invalid inputs (empty/whitespace-only, malformed lines, bad coordinate count, non-integer coordinates, missing `X` even when `SHOVEL` is defined, undefined reachable dependency, direct cycle, indirect cycle, duplicate options all unresolved and invalid) -> error
