# Wire the mdtoc command line

- Context:
  - `docs/tasks.md` task 8 and `docs/architecture.md` §5 describe the CLI and its pipeline.
  - `docs/mdtoc.md` §§2–4 define the command interface and output.
- Scope:
  - `internal/cli/`
  - `cmd/mdtoc/main.go`
  - `go.mod` and `go.sum`

## Implementation tasks

- Add `Run(args []string, stdin io.Reader, stdout, stderr io.Writer, getenv func(string) string, stdinIsTTY bool) int` in `internal/cli`. Have `main` pass the process arguments, streams, and environment, detect terminal stdin with `term.IsTerminal`, and exit with the returned status.
- Use a private `pflag.FlagSet` with `ContinueOnError`, discarded default output, and custom usage text. Handle `pflag.ErrHelp` and implement version output using Go build metadata and a linker override.
- Resolve the input before running `source.Read`, `parse.SplitFrontmatter`, `parse.Headings`, `outline.Build`, and `render.Render`. Close any file opened by the CLI and pass the full line count to the outline builder. Pass the heading-level limit and locale-derived connector choice to the renderer.
- Use the original path to open files and sanitize only the displayed root. Return status 1 on input, parse, or output failures. Task 9 covers detailed error formatting, invalid UTF-8 warnings, and closed-pipe handling.
- Declare `pflag` as a direct dependency, add `golang.org/x/term` v0.47.0, and update the module checksums.

## Acceptance tests

- `internal/cli/cli_test.go` uses `TestRunInputSelection` to cover implicit and explicit stdin, file precedence, preservation of the path spelling, and display sanitization.
- `TestRunUsageErrors` covers missing input on a TTY, excess positional arguments, invalid depth values, and unknown flags.
- `TestRunPipelineFailures` checks status 1 for file-open, input-read, and output-write failures.
- `TestRunPipelineAndDepth` verifies exact output from a BOM-prefixed CRLF document with front matter and a skipped heading level. It checks both depth aliases and confirms that filtering preserves the parent's absolute range.
- `TestRunLocale` covers locale precedence in both directions, case-insensitive UTF-8 detection, ASCII defaults, and the explicit ASCII override.
- `TestRunHelpAndVersion` covers both help and version aliases, successful status, output on stdout, and no stdin reads.
- After implementation, build and smoke-test the binary with piped stdin and a linker-injected version.

## Acceptance criteria

- Read stdin when the only positional argument is `-`, even on a TTY, or when no argument is supplied and stdin is piped. One path reads that file. No argument on a TTY gives a missing `FILE` diagnostic. Missing input on a TTY, extra arguments, and invalid flags or depth values return status 2 with a diagnostic on stderr and empty stdout.
- The root line is `<stdin>` or the supplied path as spelled, with malformed UTF-8 replaced by U+FFFD and control characters and Unicode line and paragraph separators replaced by spaces.
- `-L` and `--depth` limit output by heading level after the complete outline and ranges have been built. An omitted depth or a value above 6 shows all headings. Explicit values below 1 are invalid.
- Use the first nonempty value of `LC_ALL`, `LC_CTYPE`, and `LANG`. A locale containing `utf8` or `utf-8` in any case selects UTF-8 connectors. All other values and `--ascii` select ASCII connectors. Titles and ranges are identical across connector modes.
- `-h` and `--help` print usage and the supported options. `-V` and `--version` print a single version line. Both commands return 0 and write to stdout before selecting an input.
- A successful pipeline exits with status 0. A pipeline failure returns status 1, with detailed diagnostics and the closed-pipe exception covered by Task 9.

## Decisions

- Format the version line as `mdtoc <version>` followed by a newline. Prefer the linker-injected value, then Go build metadata, then `(devel)`.
- Keep the existing `pflag` version and use `golang.org/x/term` v0.47.0 for terminal detection.
- Set the version with `go build -ldflags "-X github.com/liguyon/mdtoc/internal/cli.version=VALUE" ./cmd/mdtoc`.
- Use the final value when a flag is repeated. Help stops parsing when pflag encounters it. Version output follows successful flag parsing and depth validation. A write failure for either command returns status 1.
- Replace each consecutive run of malformed filename bytes with one U+FFFD, matching the input reader's UTF-8 normalization.
