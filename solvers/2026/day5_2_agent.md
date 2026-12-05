# Day 5 Part 2 — Agreed Approach

## Specification
- **Input format & button parsing:** Reuse Part 1's `parseButtons` and 6 button forms (`[A]`, `[*A]`, `[/A]`, `[A->B]`, `[oct]`, `[bksp]`) on `req.GetData()` (whitespace-separated bracketed tokens; any unrecognized token or `[/0]` returns a descriptive error).
  - If there are 0 tokens (empty or whitespace-only input), return `0`.
  - Unlimited button presses are allowed.
- **4-digit limit:** After applying a button via `btn.apply(cur)` (dropping leading zeros as in Part 1), check the numeric value `nextVal > 9999`. If `nextVal > 9999`, the button press does nothing (skip that transition).
- **Tree search & pruning (DFS):** Recursive depth-first expansion starting from root `0`:
  - Initialize `seen := map[int64]bool{0: true}`.
  - From `cur`, apply each button in `buttons`: skip if `nextVal > 9999`, and if `!seen[nextVal]`, mark `seen[nextVal] = true` and recurse into `nextVal` (stopping expansion whenever an already-seen number is reached).
- **Output:** Sum all keys in `seen` and return the total in `pb.SolveResponse.BigAnswer` (`int64`).

## Test Cases (`day5_2.md`)
- `"[9] [*9] [/2] [1->9] [oct] [bksp]"` -> sum `35332647`
- `"[9]"` (4-digit cap `{0, 9, 99, 999, 9999}`) -> sum `11106`
- Empty / whitespace-only input -> `0`
- Multiline whitespace input -> sum `35332647`
- Invalid button tokens or `[/0]` -> error
