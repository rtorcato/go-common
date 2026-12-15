<!-- brand-kit:banner:start -->
<picture>
  <source media="(max-width: 640px)" srcset="./brand/banner-mobile.png">
  <img src="./brand/banner.png" alt="Go packages for building CLIs and services quicker." width="1600">
</picture>
<!-- brand-kit:banner:end -->

# go-common

[![CI](https://github.com/rtorcato/go-common/actions/workflows/ci.yml/badge.svg)](https://github.com/rtorcato/go-common/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/rtorcato/go-common.svg)](https://pkg.go.dev/github.com/rtorcato/go-common)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Go packages for building CLIs and services quicker: the Go counterpart to
[js-common](https://github.com/rtorcato/js-common).

**Docs:** [docs.torcato.dev/go-common](https://docs.torcato.dev/go-common/) ·
[pkg.go.dev](https://pkg.go.dev/github.com/rtorcato/go-common)

> **Early days.** [v0.1.0](https://github.com/rtorcato/go-common/releases/tag/v0.1.0)
> is out. The module is pre-1.0, so the API can still change before 1.0. See
> [ROADMAP.md](ROADMAP.md).

## Install

```bash
go get github.com/rtorcato/go-common@latest
```

Reference docs for every package: <https://pkg.go.dev/github.com/rtorcato/go-common>.

Requires Go 1.26 or later. CI tests the floor (1.26) and the current release (1.27), plus macOS and Windows on 1.27.

## Package layout

One package per concern, imported on its own. There is **no root package**:
`github.com/rtorcato/go-common` itself is not importable, so you only pull in
what you use.

| Package | Import | What it does |
|---|---|---|
| `env` | `github.com/rtorcato/go-common/env` | Typed environment variables with fallbacks |
| `text` | `github.com/rtorcato/go-common/text` | Rune-safe `Truncate`, `Printable` (strip control runes), `Plural` |
| `file` | `github.com/rtorcato/go-common/file` | `WriteAtomic` crash-safe writes, `ExpandHome` for `~` paths |

```go
import "github.com/rtorcato/go-common/env"

addr := env.String("ADDR", ":8080")
debug := env.Bool("DEBUG", false)
```

Rules for every package:

- Standard library first. A third-party dependency needs a reason in the PR.
- No `init()` side effects and no global state you can't override.
- Exported identifiers have doc comments, and each package has a table test.
- Internal helpers shared between packages live under `internal/`.

## Develop

```bash
go vet ./...
golangci-lint run ./...        # v2, config in .golangci.yml
go test -race -count=1 ./...
```

CI (`.github/workflows/ci.yml`) runs the same checks plus a `go mod tidy` and
`gofmt` drift check. See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE)
