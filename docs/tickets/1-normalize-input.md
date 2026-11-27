# Normalize Markdown input

- Context
  - `docs/architecture.md` §4.1
- Scope
  - `internal/source/source.go`
  - `internal/source/source_test.go`

## Implementation tasks

- Add `Doc` and `Read` to the source package.
- Read the input, strip the leading BOM, repair invalid UTF-8, and normalize line endings before counting lines.

## Acceptance tests

- `internal/source/source_test.go` exercises `Read` with BOMs, valid and invalid UTF-8, LF, CRLF, lone CR, mixed endings, and empty input. It checks the normalized bytes, line count, input name, and exact warnings.
- The read error tests cover failure before any bytes arrive and failure after a partial read. Both must return the original error and a zero-value `Doc`.

## Acceptance criteria

- `Read` preserves the supplied name and returns UTF-8 text with LF line endings and the initial BOM removed.
- Each contiguous run of invalid UTF-8 becomes one replacement character. Affected documents carry one `invalid UTF-8 replaced` warning.
- Empty normalized input has zero lines. A final unterminated line counts, and a terminal newline adds no extra line.
- Read errors are returned unchanged and partial input is discarded.

## Decisions

- Return a zero-value `Doc` on a read error so callers cannot consume partial input.
