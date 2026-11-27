# Extract top-level Markdown headings

- Context
  - `docs/tasks.md` task 3 and `docs/architecture.md` §4.3 define heading recognition and line lookup.
  - `internal/parse/goldmark_test.go` verifies Goldmark's source offsets and document traversal.
- Scope
  - `internal/parse/parse.go`
  - `internal/parse/lineindex.go`
  - `internal/parse/parse_test.go`

## Implementation tasks

- Add `Heading` with fields `Level int`, `Text string`, and `Start int`. Expose `Headings(body []byte, fmLines int) ([]Heading, error)` for a normalized, front-matter-free body.
- Parse the body with Goldmark v2's default parser. Collect `*ast.Heading` nodes from the document's direct children in source order.
- Index line-start byte offsets in one pass. Use binary search to map the first heading source segment to its 1-based body line, then add `fmLines`.
- Trim the heading's title source segments and join them with a single space. Return an internal error and no partial results if a top-level heading has no source segment.

## Acceptance tests

- `internal/parse/parse_test.go` checks levels, titles, and source order for indented ATX headings with closing markers and both forms of Setext heading. It checks positions after multibyte text, at the first line of a multiline Setext title, and at EOF without a final newline.
- The same file checks that blockquotes, lists, HTML blocks, fenced code, indented code, and standalone thematic breaks contribute no headings. It covers empty and front-matter-only input and absolute numbering after front matter.
- The missing-position case checks that a top-level empty ATX heading returns an error and discards earlier results.

## Acceptance criteria

- Return document-level ATX and Setext headings in source order with their Markdown levels and 1-based absolute start lines. A multiline Setext heading starts on its first title line.
- Exclude ATX closing markers from `Text` and join the lines of a plain Setext title with a space.
- Ignore headings inside blockquotes, lists, HTML blocks, and code blocks, as well as standalone thematic breaks. Return zero headings for an empty body.
- Return an error and no headings when a top-level heading has no source segment.

## Decisions

- Task 4 adds positions for empty ATX headings. Until then, a missing position takes the internal error path.
- Task 5 adds inline Markdown reduction. At this stage, `Text` comes from the title source segments.
- Trim Unicode whitespace at the edges of each title segment and preserve whitespace within each segment.
- Place `Text` first in `Heading` to satisfy the enabled field alignment check.
