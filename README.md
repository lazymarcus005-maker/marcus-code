# Marcus Code

Marcus Code is an open agent harness for developer workflows. It is inspired by modern terminal-native coding agents, but it is provider-neutral and implementation-transparent.

This repository currently implements a tested MVP focused on:

- Cobra CLI entrypoints
- Viper-backed project config in `.marcus/marcus.yaml`
- SQLite session and trace storage in `.marcus/marcus.db`
- interactive mode, print mode, `init`, `doctor`, `providers list`, `resume`, and `trace`
- provider abstraction with `mock`, `openai`, `ollama`, and an `anthropic-go` scaffold

## What It Is Not

- not Claude Code
- not a copy of any proprietary runtime
- not a fully complete multi-provider agent loop yet

## Quickstart

```bash
go run ./cmd/marcus init
go run ./cmd/marcus doctor
go run ./cmd/marcus -p "say ok" --provider mock
go run ./cmd/marcus
```

## Architecture

See [docs/architecture.md](docs/architecture.md) and [docs/runtime-loop.md](docs/runtime-loop.md).

## Provider Notes

- `mock` works without external dependencies.
- `openai` requires the configured API key environment variable.
- `ollama` expects a local Ollama server.
- `anthropic-go` is intentionally scaffold-only in this MVP.

## Development

```bash
GOTELEMETRY=off go test ./...
```
