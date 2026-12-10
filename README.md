# DeviceRCA-Bench

A benchmark for root-cause analysis of device failures from their captures. Each item is a set of
captures and a question; an answer is an RCAfile report. DeviceRCA-Bench is built and maintained by logcat.ai.
Results, the card and how to submit a system: https://logcat.ai/benchmark.
Public dev dataset (80 items): https://huggingface.co/datasets/logcat-ai/devicerca-bench.
Release documents in this repository: `DATASHEET.md`, `CARD.md`, `MANIFEST.json`, `ERRATA.md`, and `docs/` (`docs/submitting.md` for entrant submissions).

## Use

Check that every report in a folder is a valid RCAfile report:

    go run ./cmd/devicerca-bench validate -reports <dir>

A report is one `<item directory name>.rca.json` file; a malformed report is listed as invalid.

Score a folder of reports against the items:

    go run ./cmd/devicerca-bench grade -items <items dir> -reports <dir> -out <new dir>

Each item directory holds `question.json`, `key.json` and `grading.json`. One `<item>.score.json`
is written per item; a malformed report, or a missing one, scores nothing. Scores are produced by
the same scoring code as the maintainers' grader. Where the release's `MANIFEST.json` sits beside
the items folder, every file a score reads is checked against it first.

A configuration item may need the maintainers' equivalence verdicts, passed with
`-config-verdicts <file>`: without them, an answer naming its setting in other words than the
key's is scored `unrunnable` and counted in the summary line.

This grader does not check a report's citations against the captures. A score it writes is a
self-run score, not an official one: only the maintainers' grading of a submission is.

## Build

    go build ./...
    go test ./...

The packages depend on the Go standard library only.

## Licence

Code: Apache License, Version 2.0 (LICENSE). Documentation and specification text: CC BY 4.0
(see NOTICE).
