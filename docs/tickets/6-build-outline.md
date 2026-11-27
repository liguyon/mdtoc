# Build the heading outline

- Context:
  - `docs/tasks.md` task 6, `docs/architecture.md` §4.4, and `docs/mdtoc.md` §4 define the outline and section ranges.
  - `internal/parse/parse.go` supplies document-level headings in source order with absolute start lines.
- Scope:
  - `internal/outline/outline.go`
  - `internal/outline/outline_test.go`

## Implementation tasks

- Add `Build(headings []parse.Heading, lastLine int) Outline`. Expose `Outline.Roots []*Node` and node fields `Level`, `Title`, `Start`, `End`, and `Children`.
- Keep a stack of open nodes with a level-0 sentinel. Before inserting a heading, close every open section whose level is numerically greater than or equal to the incoming level at `heading.Start - 1`. Attach the new node to the remaining stack top and push it.
- Close all open sections at the full document's `lastLine` and return the sentinel's children as roots.

## Acceptance tests

- `internal/outline/outline_test.go` uses `TestBuild` to compare the ordered tree and every node's metadata. It covers a first heading below H1, skipped levels, equal-level siblings, a shallower heading closing several sections, parent containment, a one-line section, and trailing content in the final sections.
- `TestBuild` also checks for zero roots when both an empty file and a nonempty file have no headings.

## Acceptance criteria

- Preserve each heading's level, title, and absolute start line. Attach it to the nearest open heading with a numerically smaller level, or make it a root if none exists. Preserve sibling order.
- End each section on the line before the next heading of equal or higher rank, or at the last line of the document. Ranges are inclusive, siblings are disjoint, and parents enclose their descendants.
- Return zero roots for an empty heading list.

## Decisions

- Use nil slices for a document without roots and for nodes without children.
