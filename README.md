# mdtoc

`mdtoc` is a section locator for Markdown. Find a section by heading, then jump
to it in an editor or extract its line range in a pipeline.

```console
$ mdtoc internal/cli/testdata/guide.md
internal/cli/testdata/guide.md
├── Guide                 4-18
│   ├── Deep start        8-12
│   ├── Install          13-14
│   └── Alt Heading      15-18
└── Usage                19-20
$ sed -n '15,18p' internal/cli/testdata/guide.md
Alt Heading
-----------

text
```

Line ranges are 1-based and inclusive. A section starts at its heading and
includes its subsections. Front matter counts toward line numbers.

For programs and agents, `--format=json` returns the outline as structured
heading and range data.

## Install

Install from this checkout with Go 1.27.4 or later.

```sh
go install ./cmd/mdtoc
```

## Options

Pass `-` or omit the filename to read piped input.

- `-L N`, `--depth N` shows headings through Markdown level N and preserves their ranges.
- `--ascii` uses ASCII tree connectors.
- `--dots` uses dot leaders before line ranges in tree output. JSON output ignores this flag.
- `--format=json` emits JSON. `--format=tree` is the default.
- `--help` lists all options.
