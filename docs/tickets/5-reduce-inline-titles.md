# Reduce inline heading titles

- Context
  - `docs/tasks.md` task 5 and `docs/architecture.md` §4.3 define plain-text title reduction.
  - `internal/parse/goldmark_test.go` pins the Goldmark v2 text, code span, and autolink behavior used by the reducer.
- Scope
  - `internal/parse/title.go`
  - `internal/parse/parse.go`
  - `internal/parse/parse_test.go`

## Implementation tasks

- Walk the heading's inline children in source order and collect their text in a `strings.Builder`. Read decoded text values from Goldmark and append one space when a text node marks a soft or hard break.
- Read code span values and autolink labels directly. Skip raw HTML nodes and recurse through the children of other inline nodes so link labels, image alt text, and nested formatting contribute their text.
- Replace each Unicode control character, line separator, and paragraph separator with one space. Trim surrounding whitespace and use `(untitled)` when the title is empty.
- Replace source-segment title assembly in `Headings` with the reducer. Read inline values from the prepared source passed to Goldmark. Keep the current source-position lookup and empty ATX shortcut.

## Acceptance tests

- `internal/parse/parse_test.go` uses `TestHeadingTitles` to check decoded escapes and references, nested formatting in link labels and image alt text, literal and multiline code spans, and URL and email autolinks.
- The same test checks Setext soft and hard breaks and absolute start lines, inline HTML removal, empty results, control characters, Unicode separators, and literal CommonMark syntax.

## Acceptance criteria

- Return decoded plain text for both ATX and Setext headings. Preserve labels and alt text while discarding link destinations, link and image titles, and raw HTML tags. Code spans and autolinks retain their literal content as exposed by Goldmark.
- Use a space for each soft or hard break, control character, and Unicode line or paragraph separator. Preserve other interior whitespace, trim the result, and return `(untitled)` when it is empty.
- Keep `~~x~~`, bare `www.` URLs, and `{#id}` literal. Preserve heading levels, source order, absolute start lines, and the existing empty ATX behavior.

## Decisions
