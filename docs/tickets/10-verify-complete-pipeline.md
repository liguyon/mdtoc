# Verify the complete mdtoc pipeline

- Context
  - `internal/cli/cli_test.go` covers CLI wiring and diagnostics.
  - `cmd/mdtoc/main_test.go` covers the compiled binary's closed-pipe behavior.
- Scope
  - `internal/cli/pipeline_test.go` and `internal/cli/testdata/guide*`
  - `internal/outline/pipeline_fuzz_test.go`

## Implementation tasks

- Check in the worked example and literal UTF-8 and ASCII output fixtures.
- Exercise line-ending normalization and heading-depth filtering through `cli.Run`.
- Fuzz the pipeline from source normalization through outline construction.

## Acceptance tests

- `internal/cli/pipeline_test.go` compares both worked-example goldens byte for byte, with the supplied file path as the root.
- `internal/cli/pipeline_test.go` compares LF and CRLF output for each corpus document and verifies ordered heading selection at depths 1–6.
- `internal/outline/pipeline_fuzz_test.go` checks parser and outline invariants across normalization, front matter splitting, heading extraction, and outline construction.

## Acceptance criteria

- Both golden runs exit 0 with empty stderr and match the expected connectors, titles, spacing, inclusive ranges, and final newline.
- Converting LF to CRLF preserves stdout. Unlimited output matches the generated heading order, titles, and start lines. Each depth limit preserves the selected headings' titles and ranges in order, including duplicates. The H3-only document renders just the root at depths 1 and 2.
- Fuzz inputs produce no errors or panics. Parsed heading levels and start lines are valid. Outline preorder matches the parsed headings one for one, every range stays within the document and its parent, and siblings have disjoint, ordered ranges.
- Production code and public interfaces stay unchanged.

## Decisions

- Use a local PCG seeded with 10 and 42. Number generated cases so a failed subtest can be rerun directly.
