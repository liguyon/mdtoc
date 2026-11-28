# mdtoc

`mdtoc` is a pipeline-ready section locator for Markdown. It annotates each heading
with its inclusive section line range, and renders the result as a tree or JSON.
Target: Go 1.27, Linux.

## Architecture

```
read bytes -> split frontmatter -> parse blocks -> build outline -> render -> stdout
```

### Layout

- `cmd/mdtoc/`: process setup and entrypoint
- `internal/cli/`: flags, environment, and exit codes. `cli.Run` wires together `source`, `parse`, `outline`, and `render`.
- `internal/source/`: reader stage
- `internal/parse/`: splitter and parser stage
- `internal/outline/`: builds the outline from `parse` headings
- `internal/render/`: renders the outline as a tree or JSON

## Verification

- Start with `internal/cli/pipeline_test.go` for tree output, `internal/cli/structured_test.go` for JSON, and `internal/cli/testdata/` for shared fixtures and golden files.
- Run `make test` for race-enabled tests or `make check` for lint and tests.

## Guidelines

- Read `docs/develop/plan.md` at the start of a planning session.
- Read `docs/develop/implement.md` at the start of an implementation session.
