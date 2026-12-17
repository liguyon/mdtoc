# mdtoc

`mdtoc` is a section locator for Markdown. Find a section by heading, then jump
to it in an editor or extract its line range in a pipeline.

```console
$ mdtoc story.md
story.md
└── The Moonlight Bakery Heist       1-17
    ├── The Plan                     5-14
    │   ├── Find a way in            7-10
    │   └── Avoid the baker         11-14
    └── The Twist                   15-17
$ sed -n '15,17p' story.md
## The Twist

The baker has been waiting with two mugs of cocoa.
```

Line ranges are 1-based and inclusive. A section starts at its heading and
includes its subsections. Front matter counts toward line numbers.

For programs and agents, `--format=json` returns the outline as structured
heading and range data.

## Install

Requires go1.27.

```bash
git clone https://github.com/liguyon/mdtoc.git && cd mdtoc && go install ./cmd/mdtoc
```

## Usage

Pass `-` or omit the filename to read piped input.

- `-L N`, `--depth N` shows headings through Markdown level N and preserves their ranges.
- `--ascii` uses ASCII tree connectors.
- `--dots` uses dot leaders before line ranges in tree output. JSON output ignores this flag.
- `--format=json` emits JSON. `--format=tree` is the default.
- `--help` lists all options.
