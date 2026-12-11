# Contributing

Thanks for your interest in `go-common`. It is a small library of Go packages
for CLIs and services; contributions that keep it small, idiomatic and
dependency-light are welcome.

## Setup

- Go 1.26 or later (the floor in `go.mod`; CI tests 1.26 and 1.27).
- [golangci-lint v2](https://golangci-lint.run/welcome/install/).

## Checks

Run these before opening a PR. CI runs the same set.

```bash
gofmt -l .                     # must print nothing
go vet ./...
golangci-lint run ./...
go test -race -count=1 ./...
go mod tidy                    # must not change go.mod/go.sum
```

## Adding a package

1. Create a directory at the repo root named after the concern (`retry/`,
   `slogx/`, …). There is no root package.
2. Add a package doc comment, doc comments on every exported identifier, a
   table-driven test, and an `Example` in `example_test.go`.
3. Add a row to the package table in `README.md`.
4. Prefer the standard library. If you add a dependency, explain why in the PR.

## Commits and PRs

- [Conventional Commits](https://www.conventionalcommits.org/): `feat:`,
  `fix:`, `chore:`, `docs:`, `refactor:`, `test:`, `build:`, `ci:`, `perf:`.
  Use the package as the scope: `feat(env): add Duration`.
- One issue per branch and PR, branched from `main`. Put `Closes #N` in the PR
  body.
- Every `TODO`/`FIXME` comment references an issue: `// TODO(#42): …`.

Releases are cut by the maintainer; contributors never tag or bump versions.

## Reporting bugs

Open an issue with a minimal reproduction, your Go version (`go version`) and
OS. Report security issues privately; see [SECURITY.md](SECURITY.md).
