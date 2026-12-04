# Day 4 Part 2 — Agreed Approach

## Specification
- **Input format:** Reuse Part 1's `parseBarcodes` on `req.GetData()`:
  - Split on `\n`, trim leading and trailing whitespace on each line (`strings.TrimSpace`), and skip blank lines.
  - Validate that every character in every non-empty line is in `{'r', 'o', 'y', 'g', 'b', 'v', '?'}`; return a descriptive error otherwise.
  - If there are 0 non-empty lines, return `0`.
- **Compaction:**
  - Join all non-empty trimmed lines with `""` (`strings.Join(barcodes, "")`) to produce a single compacted barcode string.
- **Shortest repeating pattern length:**
  - Reuse Part 1's `shortestRepeatingPatternLength` unchanged on the compacted barcode string:
    - Count the number of unique non-`?` characters present in the compacted barcode.
    - Set starting length `minLen = max(1, uniqueCount)`.
    - Loop `N` from `minLen` up to `len(barcode)` (inclusive):
      - Break the barcode into pieces of size `N`, padding the final piece with `?` if its length is less than `N`.
      - Check each position `pos` in `0..N-1` across all pieces: `?` cannot clash; if two pieces have different non-`?` characters at the same position `pos`, that is a clash, so move on to `N + 1`.
      - If there are no clashing characters at any position, `N` is the result.
- **Output:** Return the shortest repeating pattern length in `pb.SolveResponse.BigAnswer` (`int64`).

## Test Cases (`day4_2.md`)
- 14-line multi-line sample -> `16`
- Single-line compacted sample `"rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r"` -> `16`
- Empty / whitespace-only input -> `0`
- Invalid character -> error
