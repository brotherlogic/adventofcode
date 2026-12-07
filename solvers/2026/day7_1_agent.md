# Day 7 Part 1 — Agreed Approach

## Specification
- **Input format:** Lines in `req.GetData()` defining location instructions, split on `\n`, trimmed with `strings.TrimSpace`, skipping blank lines. Return a descriptive error on empty or whitespace-only input.
- **Instruction forms** (tokenized with `strings.Fields`, single-token location names):
  - `<X> is at <x>,<y>`: defines absolute `int64` coordinates `(x, y)` for `<X>`.
  - `<Y> is <dx>,<dy> from <X>`: defines `<Y>` at `(X.x + dx, X.y + dy)`, where `dx` and `dy` are signed `int64` integers (optional leading `+` or `-`).
  - `<Z> is between <X> and <Y>`: defines `<Z>` at midpoint `((X.x + Y.x) / 2, (X.y + Y.y) / 2)` using `int64` integer division.
  - Return a descriptive error on malformed lines, non-integer coordinates, or duplicate definitions for the same location name.
- **Recursive resolution with memoization:**
  - Store parsed instructions in a map keyed by location name.
  - Maintain a per-solve resolved-locations cache (`map[string]day7Point`) updated as each location resolves to avoid repeated recursive work, and a `visiting` map (`map[string]bool`) to detect dependency cycles.
  - Start resolution from `"SHOVEL"` and resolve dependencies recursively.
  - Unreachable definitions referencing undefined locations (such as `G is +0,-0 from H` in the sample) are never visited and do not cause an error.
  - If `"SHOVEL"` or any dependency required to resolve `"SHOVEL"` is undefined, or if a dependency cycle is encountered, return a descriptive error.
- **Output:** Return `"x,y"` (formatted with `fmt.Sprintf("%d,%d", pt.x, pt.y)`) in `pb.SolveResponse.StringAnswer`.

## Test Cases (`day7_1.md`)
- Sample from `day7_1.md` (including unreachable `G is +0,-0 from H`) -> `"10185,13797"`
- Sample with extra whitespace and blank lines -> `"10185,13797"`
- Direct absolute `SHOVEL` definition (`"SHOVEL is at -5,12"`) -> `"-5,12"`
- Signed/negative coordinates and odd-sum midpoint integer division (`A is at 1,3`, `B is at 2,-4`, `SHOVEL is between A and B`) -> `"1,0"`
- Deep 50-level diamond DAG verifying cached resolution avoids exponential recursion -> `"100,200"`
- Invalid inputs (empty/whitespace-only, malformed lines, bad coordinate count, non-integer coordinates, duplicate definitions, missing `SHOVEL`, undefined reachable dependency, direct cycle, indirect cycle) -> error
