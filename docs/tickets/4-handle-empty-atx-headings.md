# Handle empty ATX headings

- Context
  - `docs/tasks.md` task 4 and `docs/architecture.md` §§4.3 and 8 define the placeholder technique and its known limitation.
  - `internal/parse/goldmark_test.go` verifies that Goldmark supplies no source segment for empty ATX headings.
- Scope
  - `internal/parse/emptyatx.go`
  - `internal/parse/parse.go`
  - `internal/parse/parse_test.go`

## Implementation tasks

- Scan the LF-normalized body for lines matching `^ {0,3}#{1,6}([ \t]+#+)?[ \t]*$`. Record their 1-based body lines and append ` x` before each candidate's newline or at EOF in a copy. Use the original body when there are no candidates.
- Use the prepared source for Goldmark, line indexing, and title segment reads. Continue collecting only direct document children.
- For a heading that starts on a recorded line, set `Text` to `(untitled)`. Check membership using the body line, then add `fmLines` to get the absolute start. Keep the internal error for any top-level heading that still lacks a source segment.

## Acceptance tests

- `internal/parse/parse_test.go` uses `TestEmptyATXHeadings` to check consecutive empty headings, closing hashes, indentation, trailing spaces and tabs, and an empty heading at EOF without a newline. It checks candidates in fences and lists, a real title of `x`, a later multiline Setext heading, and the documented link-definition limitation.
- `TestHeadingsAfterFrontmatter` in the same file checks the absolute line of an empty heading after front matter.

## Acceptance criteria

- Return document-level empty ATX headings in source order with `(untitled)`, their Markdown levels, and their 1-based absolute start lines.
- Ignore candidates inside a fence or list. Preserve the titles and positions of surrounding headings, including a real title of `x` and a multiline Setext title.
- Return an untitled H1 on line 2 for `[label]:` followed by a line containing only `#`, as documented in architecture §8.

## Decisions

- Accept the link-definition behavior in §8 (L1) for this task.
- Defer inline Markdown reduction to task 5 and preserve the existing title extraction for other headings.
