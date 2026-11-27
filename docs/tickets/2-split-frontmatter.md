# Split Markdown front matter

- Context
  - `docs/architecture.md` §4.2 describes the splitter and its line offset.
- Scope
  - `internal/parse/frontmatter.go`
  - `internal/parse/frontmatter_test.go`

## Implementation tasks

- Add `parse.SplitFrontmatter(text []byte) (body []byte, fmLines int)` for normalized LF input.
- Find the first valid closing delimiter after the opener and return the remaining input slice and the number of lines consumed.

## Acceptance tests

- `internal/parse/frontmatter_test.go` checks the body and consumed line count for both closing delimiters and an opener with trailing spaces and tabs.
- The same test covers an unterminated opener, a delimiter below line 1, an indented opener, a closer with trailing whitespace, and empty input.
- The test checks that the first exact closer ends the front matter, any following blank line stays in the body, and front-matter-only input returns an empty body with or without a final newline.

## Acceptance criteria

- Front matter starts on line 1 with `---` followed by zero or more spaces or tabs.
- The first later line equal to `---` or `...` closes the front matter. A closing line at EOF counts even without a final newline.
- Return the slice immediately after the closing line and count every consumed line, including both delimiters.
- Return the full input and zero if the opener or closer is absent.

## Decisions

- Line-ending normalization belongs to the source stage.
