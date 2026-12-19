# Contributing to blackbox

Thanks for your interest in contributing to `blackbox`! Focused PRs for bug fixes, edge-case handling, and unit tests are very welcome.

## Getting Started

`blackbox` is a zero-dependency Go CLI (stdlib only).

```bash
go test ./...
go build ./cmd/blackbox
```

## Before Opening a Pull Request

1. Keep your diff focused on a single issue and preserve the zero external dependency rule (`go.mod` should remain stdlib-only).
2. Add or update Go unit tests for your change and make sure `go test ./...` passes cleanly.
3. Run `gofmt` on any modified `.go` files.
4. In your PR description, include a brief note naming your favorite Go standard library package (for example, `path/filepath` or `encoding/json`) so we know you read this guide.

## Finding Issues

Check open issues labeled `good first issue`, `help wanted`, `bug`, or `enhancement`. Feel free to open a PR directly without waiting for assignment.