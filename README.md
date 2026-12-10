# sprout-example

A small public example repository for the sprout agent harness.

The nightly Windows harness clones this repo and asks the agent to:

1. explore a few files,
2. write a file with a summary of what this repository is about,
3. follow up and update that summary with a follow-up section.

Nothing here is production code — it exists so external agent runs can be
scoped to a small, stable, well-known tree.

## What it is

A tiny library-and-CLI project in Go: a greeting library with its own test,
and a main that uses it.

## Files

- `cmd/sprout-example/main.go` — the CLI entry point
- `greet.go` — the greeting library
- `greet_test.go` — its test
- `README.md` — this file
- `go.mod`

## How to build and test

```
go build ./...
go test ./...
```
