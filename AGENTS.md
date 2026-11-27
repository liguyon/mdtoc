# mdtoc

A pipeline-ready command that prints the heading hierarchy of one Markdown file and
annotates each heading with its inclusive section line range. Target: Go 1.27, Linux.

## Architecture

The program is implemented as a pipeline of pure functions over plain structs.
```
read bytes -> split frontmatter -> parse blocks -> build outline -> render -> stdout
```

### Layout

- `cmd/mdtoc/`: entrypoint
- `internal/cli/`: flags, env, wiring, error -> exit code
- `internal/source/`: reader stage
- `internal/parse/`: splitter and parser stage
- `internal/outline/`: outline builder
- `internal/render/`: renderer

Dependency direction: `cli -> source -> parse -> outline -> render`. 

## Guidelines

- Read `docs/plan.md` at the start of a planning session.
- Read `docs/implement.md` at the start of an implementation session.
