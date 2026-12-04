# Day 4 Part 1 — Agreed Approach

## Specification
- **Input format:** A list of barcode strings passed in `req.GetData()`.
  - Split on `\n`, trim leading and trailing whitespace on each line (`strings.TrimSpace`), and skip blank lines.
  - Validate that every character in every non-empty barcode is in `{'r', 'o', 'y', 'g', 'b', 'v', '?'}`; return a descriptive error otherwise.
  - If there are 0 non-empty barcodes, return `0`.
- **Shortest repeating pattern length per barcode:**
  - Count the number of unique non-`?` characters present in the barcode (point 1 in `day4_1.md` is used only to establish this starting length).
  - Set starting length `minLen = max(1, uniqueCount)` (so all-`?` barcodes like `???` start at `N = 1` and return `1`).
  - Loop `N` from `minLen` up to `len(barcode)` (inclusive):
    - Break the barcode into pieces of size `N`, padding the final piece with `?` if its length is less than `N`.
    - Check each position `pos` in `0..N-1` across all pieces: `?` cannot clash; if two pieces have different non-`?` characters at the same position `pos`, that is a clash, so move on to `N + 1`.
    - If there are no clashing characters at any position, `N` is the result for this barcode.
- **Output:** Sum the shortest repeating pattern lengths across all barcodes and return the total in `pb.SolveResponse.BigAnswer` (`int64`).

## Test Cases (`day4_1.md`)
- `"rgbrgbrgbr"` -> `3`
- `"?rv"` -> `2`
- `"o??v???y"` -> `5`
- `"??bg?v??"` -> `4`
- `"??b?????"` -> `1`
- `"???"` -> `1`
- Full 6-barcode set -> `16` (`3 + 2 + 5 + 4 + 1 + 1`)
