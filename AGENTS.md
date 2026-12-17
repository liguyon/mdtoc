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

- Run `make check` before finishing if any go code was written.
