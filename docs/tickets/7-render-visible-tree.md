# Render the visible heading tree

- Context:
  - `docs/tasks.md` task 7, `docs/architecture.md` §4.5, and `docs/mdtoc.md` §§3–4 define the renderer and its output.
  - `internal/outline/outline.go` supplies the ordered tree and inclusive section ranges.
- Scope:
  - `internal/render/render.go`
  - `internal/render/render_test.go`
  - `go.mod` for the direct `uniseg` dependency

## Implementation tasks

- Add `Render(w io.Writer, o outline.Outline, opt Options) error` and expose `Options` with `Root string`, `MaxLevel int`, and `ASCII bool`.
- Flatten visible nodes in depth-first order. Select branch connectors and ancestor continuation bars using the last visible sibling at each level.
- Measure visible labels using four columns per tree level and `uniseg.StringWidth` with default settings for the title. Measure the rendered ranges and use both maxima to pad each row.
- Write the root and rows through a buffered writer, then flush. Return the first write or flush error.

## Acceptance tests

- `internal/render/render_test.go` uses `TestRenderTree` to check both connector sets, nested continuation bars and spaces, source order, skipped levels, right-aligned ranges of different lengths, and one-line ranges.
- `TestRenderDepth` compares full and filtered output to check heading-level filtering, removal of hidden subtrees, last-visible-sibling connectors, and visible-only column widths. Surviving ranges retain their original values.
- `TestRenderDisplayWidth` checks equivalent display widths for CJK, combining marks, a ZWJ emoji, and an East Asian ambiguous character in both connector modes.
- `TestRenderRootOnly` checks empty and fully hidden outlines. `TestRenderWriterError` checks error propagation for short and long output.

## Acceptance criteria

- Emit the root label on its own line. Each visible heading follows in source order with its title, tree prefix, and inclusive decimal `start-end` range. End each line with a newline and emit no trailing padding.
- `MaxLevel == 0` shows every heading. A positive limit hides nodes whose heading level exceeds it, along with their descendants. Skipped heading levels add no indentation beyond the node's position in the tree.
- Use `├── `, `└── `, and `│   ` in UTF-8 mode or `|-- `, `` `-- ``, and `|   ` in ASCII mode. Use four spaces for indentation where the ancestor has no later visible sibling. Titles and ranges are identical in both modes.
- Right-align the ranges using only visible heading rows to determine both column widths. Leave exactly six columns between the widest visible label and the left edge of the range column.
- Emit just the root line when there are no visible headings. Return errors from the supplied writer.

## Decisions

- Use the existing `uniseg` version with its default display widths in both connector modes. The caller supplies a sanitized root label.
