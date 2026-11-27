# Complete CLI diagnostics and closed-pipe handling

- Context
  - `docs/tasks.md` task 9 and `docs/architecture.md` §§5–7 define the error and warning behavior.
  - `docs/mdtoc.md` §2 defines the public exit statuses and stderr behavior.
- Scope
  - `internal/cli/cli.go` and `internal/cli/errors.go`
  - `cmd/mdtoc/main.go`
  - `internal/cli/cli_test.go` and `cmd/mdtoc/main_test.go`

## Implementation tasks

- Introduce a private `usageError` classified with `errors.AsType`. Keep the existing reason text and send the usage diagnostic and help hint to stderr.
- Report open and read failures with the input name. Use the underlying reason from a wrapped `*fs.PathError` so the path appears once. Add the `internal error:` prefix when heading extraction fails.
- Emit `source.Read` warnings immediately after reading and before parsing. Continue the pipeline with the normalized text.
- Share stdout error handling across tree rendering, help, and version. Recognize wrapped `syscall.EPIPE` with `errors.Is`. Report other stdout failures using the `<stdout>` label.
- Register SIGPIPE with `signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)` before invoking `cli.Run` so writes to a closed pipe return an error the CLI can handle.

## Acceptance tests

- `internal/cli/cli_test.go` exercises usage failures and exact stderr in `TestRunUsageErrors`.
- `internal/cli/cli_test.go` checks missing files, directories, and injected stdin failures including wrapped `EPIPE` in `TestRunPipelineFailures`.
- `internal/cli/cli_test.go` checks exact warning and tree output for a named file and stdin in `TestRunInvalidUTF8Warning`.
- `internal/cli/cli_test.go` checks direct and wrapped `EPIPE` and ordinary write failures across tree, help, and version in `TestRunStdoutWriteFailures`.
- `cmd/mdtoc/main_test.go` builds and runs the binary with a real closed stdout pipe in `TestClosedStdoutPipe`.

## Acceptance criteria

- Invalid arguments produce `mdtoc: <reason>` and `Try 'mdtoc --help'.` on separate stderr lines, leave stdout empty, and exit 2.
- Open and read failures produce `mdtoc: <input>: <reason>` on stderr and exit 1. Input labels use the supplied path or `<stdin>`.
- A heading extraction failure produces `mdtoc: <input>: internal error: <detail>` on stderr, leaves stdout empty, and exits 1.
- Invalid UTF-8 produces one `mdtoc: <input>: warning: invalid UTF-8 replaced` line on stderr. Output uses the replacement character and a successful run exits 0.
- A stdout write that fails with direct or wrapped `EPIPE` exits 0 without a pipe diagnostic. Other stdout write failures produce `mdtoc: <stdout>: <reason>` on stderr and exit 1. Diagnostic and warning lines end with a newline.

## Decisions

- Apply the closed-pipe exception only to stdout. Input failures still exit 1, and any warning emitted before a closed stdout pipe remains visible.
- Keep the existing CLI and pipeline stage signatures. Verify the parser invariant error mapping in review because there is no supported input that deliberately triggers it.
- Close the real pipe's read end before launching the subprocess to make the failure deterministic on Linux.
- Use Go's typed `errors.AsType` for usage and path errors to satisfy the repository's modernize linter.
- Unwrap `*fs.PathError` for ordinary stdout failures as well so a pipe or redirected file's underlying error appears with the `<stdout>` label.
