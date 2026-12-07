# Day 7 Part 1 — Agreed Approach

## Specification
- **Input format:** Lines in `req.GetData()` defining location instructions, split on `\n`, trimmed with `strings.TrimSpace`, skipping blank lines. Return a descriptive error on empty or whitespace-only input.
- **Instruction forms** (tokenized with `strings.Fields`, single-token location names):
  - `<X> is at <x>,<y>`: defines absolute `int64` coordinates `(x, y)` for `<X>`.
  - `<Y> is <dx>,<dy> from <X>`: defines `<Y>` at `(X.x + dx, X.y + dy)`, where `dx` and `dy` are signed `int64` integers (optional leading `+` or `-`). Also appends the derived inverted rule for `<X>`: `(Y.x - dx, Y.y - dy)`.
  - `<Z> is between <X> and <Y>`: defines `<Z>` at midpoint `((X.x + Y.x) / 2, (X.y + Y.y) / 2)` using `int64` integer division. Also appends derived inverted rules for `<X>` (`(2*Z.x - Y.x, 2*Z.y - Y.y)`) and `<Y>` (`(2*Z.x - X.x, 2*Z.y - X.y)`).
  - Return a descriptive error on malformed lines or non-integer coordinates.
  - All explicit and derived rules for each location name are appended directly to `rules[name]` in input order (`map[string][]day7Rule`).
- **Recursive resolution with memoization:**
  - Store parsed instructions (explicit and derived) in a map keyed by location name (`map[string][]day7Rule`), preserving input order.
  - Maintain a per-solve resolved-locations cache (`map[string]day7Point`) updated as each location resolves to avoid repeated recursive work, and a `visiting` map (`map[string]bool`) to detect dependency cycles.
  - When a location has a single rule, evaluate it directly. When a location has multiple options, choose the first **fully-ready** option in input order:
    - `is at`: always fully ready.
    - `from <X>`: fully ready if `<X>` is already in `resolved`.
    - `between <X> and <Y>` and inverted `between` (`<Z>` and `<other>`): fully ready if both referenced locations are already in `resolved`.
    - If no option is fully ready, pick one option at random (`math/rand/v2`).
  - Evaluate only the chosen option; if `"SHOVEL"` or any dependency required by the chosen option is undefined, or if a dependency cycle is encountered, return a descriptive error immediately without falling back to other options for that location.
  - Start resolution from `"SHOVEL"` and resolve dependencies recursively.
  - Unreachable definitions referencing undefined locations (such as `G is +0,-0 from H` in the sample) are never visited and do not cause an error.
- **Output:** Return `"x,y"` (formatted with `fmt.Sprintf("%d,%d", pt.x, pt.y)`) in `pb.SolveResponse.StringAnswer`.

## Test Cases (`day7_1.md`)
- Sample from `day7_1.md` (including unreachable `G is +0,-0 from H`) -> `"10185,13797"`
- Sample with extra whitespace and blank lines -> `"10185,13797"`
- Direct absolute `SHOVEL` definition (`"SHOVEL is at -5,12"`) -> `"-5,12"`
- Signed/negative coordinates and odd-sum midpoint integer division (`A is at 1,3`, `B is at 2,-4`, `SHOVEL is between A and B`) -> `"1,0"`
- Deep 50-level diamond DAG verifying cached resolution avoids exponential recursion -> `"100,200"`
- Duplicate definitions:
  - Prefers `is at` over an unresolved option -> `"42,-7"`
  - Prefers `from <X>` when `<X>` is already resolved -> `"12,18"`
  - Prefers `between <X> and <Y>` when both `<X>` and `<Y>` are already resolved -> `"20,30"`
  - Does not treat `between <X> and <Y>` as ready when only one ref is resolved -> `"20,30"`
  - Multiple fully-ready options pick the first in input order -> `"1,2"`
  - Random selection among unresolved consistent options (20 iterations) -> `"10,5"`
  - Unreachable duplicate definitions are ignored -> `"3,4"`
- Inverted rules:
  - `inverted_from`: `"A is +3,-4 from SHOVEL\nA is at 10,20"` -> `"7,24"`
  - `inverted_between_first`: `"M is between SHOVEL and B\nM is at 10,20\nB is at 14,16"` -> `"6,24"`
  - `inverted_between_second`: `"M is between A and SHOVEL\nM is at 10,20\nA is at 6,24"` -> `"14,16"`
- Invalid inputs (empty/whitespace-only, malformed lines, bad coordinate count, non-integer coordinates, missing `SHOVEL`, undefined reachable dependency, direct cycle, indirect cycle, duplicate options all unresolved and invalid) -> error
