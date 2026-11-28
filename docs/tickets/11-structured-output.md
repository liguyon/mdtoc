# Add opt-in JSON output

- Context
  - `docs/mdtoc.md` defines heading recognition and inclusive ranges.
  - `internal/cli/cli.go` assembles the pipeline and reports diagnostics.
  - `internal/outline/outline.go` already retains actual heading levels and parent-child relationships.
- Scope
  - Update `internal/cli/cli.go` and add a JSON renderer under `internal/render/`.
  - Give the existing input normalization warning a stable code in `internal/source/source.go` and update its unit test as needed.
  - Document the interface and schema in `docs/mdtoc.md` during implementation.
  - Add `internal/cli/structured_test.go` and extend `cmd/mdtoc/main_test.go`.

## Implementation tasks

- Add a case-sensitive `--format=tree|json` value flag and document it in help. Validate the selected value alongside depth before opening input. Keep the existing version and help flow.
- Pass input kind and the original path from argument resolution into the pipeline. Build the full outline once, then select a renderer. Keep path display sanitization for the tree and pass the original spelling to JSON with invalid UTF-8 replaced.
- In the JSON renderer, serialize private schema types with the standard library. Walk the outline in source order, counting all headings and tracking the first heading before applying the level filter to emitted rows. Carry the parent's start line during traversal. Compute the preamble from the front matter count, first heading, and line count.
- Give the existing invalid UTF-8 warning separate code and display text so both formats retain the stderr diagnostic and JSON also carries its code.
- Use the existing stdout error handling for the JSON encoder. Update the design spec and run the existing repository checks.

## Acceptance tests

- `internal/cli/structured_test.go` exercises the public `cli.Run` interface. `TestStructuredGuide` checks the full worked example and both depth flag spellings. `TestStructuredDocumentBoundaries` covers empty input, all front matter, prose, a preamble, hidden headings, and repeated or untitled headings.
- `TestStructuredNormalization` compares BOM-prefixed LF, CRLF, and lone-CR inputs and checks the invalid UTF-8 diagnostic and warning code.
- `TestStructuredFormatSelection` verifies explicit tree output, help and version, locale independence, and ASCII flag composition. `TestStructuredFailures` covers invalid flags, input errors, and stdout errors.
- `TestStructuredEscaping` checks JSON round trips for special characters and path spelling, including malformed path bytes. `TestStructuredLongTitle` checks that output growth stays confined to the longer title.
- `cmd/mdtoc/main_test.go` runs `TestClosedStdoutPipe` for both formats against the compiled binary.

## Acceptance criteria

- `--format=json` writes one compact UTF-8 JSON object with a final newline. Field order is immaterial. Each field below is required. An empty array is `[]`. Consumers may ignore unknown fields and warning codes. A change to the meaning or type of an existing field requires a new schema version.

  | Field | Value |
  | --- | --- |
  | `schema_version` | Integer `1`. |
  | `source` | Object with `kind` equal to `"file"` or `"stdin"` and `path` equal to the supplied file path or `null` for stdin. Preserve path spelling and replace each consecutive run of malformed UTF-8 bytes with U+FFFD. |
  | `line_count` | Normalized document line count, including front matter. Empty input has zero lines. A trailing line break adds no extra line. LF, CRLF, and lone CR are supported. |
  | `front_matter_lines` | Number of lines consumed by the existing splitter, including both delimiters, or zero. |
  | `preamble` | Object with inclusive `start_line` and `end_line` for the lines after front matter and before the first recognized heading, including blank lines. If the body has no headings, this covers the entire body. When this span is empty, emit `null`. |
  | `total_headings` | Number of recognized headings before the depth filter. |
  | `headings` | Array in source order using the row schema below. |
  | `warnings` | Array of warning codes. Invalid UTF-8 in the input document produces `"invalid_utf8_replaced"`. |

  | Heading field | Value |
  | --- | --- |
  | `title` | Existing plain-text display title, including `(untitled)`. Preserve duplicate titles as separate rows. |
  | `level` | Actual Markdown heading level from 1 through 6. |
  | `start_line` | One-based heading start within the indexed input, including the offset for front matter. Setext starts on its first title line. Uniquely identifies the heading within that input. |
  | `end_line` | Inclusive section end before the next heading of equal or shallower level, or the last document line. Includes descendants. |
  | `parent_start_line` | Start line of the closest enclosing shallower heading, or `null` for a root. A non-null reference always points to an earlier emitted row. |

- Apply `-L` and `--depth` to actual heading levels. Retained rows and document metadata are identical with or without a depth limit. For the guide fixture, the full outline has five headings, with H3 `Deep start` under H1 `Guide`. At depth 1 the rows are `Guide` at 4–18 and `Usage` at 19–20.
- Default and explicit tree outline output match byte for byte. JSON output is identical across locales and with `--ascii`. A longer title adds only its own encoded bytes. Help advertises the new option and help and version remain plain text.
- Exit codes and stderr conventions carry over. Invalid or missing format values exit 2. Input or processing failures exit 1 with empty stdout. Output failures exit 1 and may leave partial stdout. A closed stdout pipe exits silently with status 0. Replaced input bytes still emit the existing stderr warning and permit exit 0.
- The coordinates apply to the indexed snapshot. The caller retains the original path or stdin bytes and uses matching line-break rules for any subsequent range read.

## Decisions

- Use one ticket because the wire schema, renderer, and CLI option form one end-to-end contract.
- Preserve the parser's current heading and front matter rules. The JSON view inherits them.
- Use the final supplied format value on repeated flags, matching the CLI's existing repeated-flag convention.
- Use `encoding/json/v2` with `EscapeForHTML(true)` and `EscapeForJS(true)` to preserve the existing escapes for `<`, `>`, `&`, U+2028, and U+2029. Consumers get the original valid characters when they decode the JSON strings.
