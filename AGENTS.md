# go-common

Go module `github.com/rtorcato/go-common`: small, focused packages for building
CLIs and services. The Go counterpart to js-common. Pre-1.0 (v0.1.0 is tagged; the API can still change).

## Layout

- One package per concern at the repo root (`env/`, …). **No root package**:
  never add `.go` files at the module root.
- A package name is short, lower-case, singular, and doesn't repeat its import
  path (`env.String`, not `env.EnvString`).
- Code shared between packages but not part of the public API goes in
  `internal/`.
- `docs/` is the Docusaurus docs site (https://docs.torcato.dev/go-common/), the
  only Node project; `go.mod` and the Go CI jobs ignore it. API pages are
  generated from doc comments on every docs build (`pnpm --filter
  @rtorcato/go-common-docs build`), so don't hand-edit `docs/docs/api/` except
  `index.md`.
- Standard library first. Adding a third-party dependency needs a stated reason
  in the PR body; keep `go.sum` small.

## Code rules

- Target the Go version in `go.mod` (1.26, the oldest supported release); CI
  tests it and the current release. Don't use APIs newer than the floor. Use current idioms (generics, `slices`,
  `maps`, `iter`, `log/slog`, `errors.Join`) over hand-rolled helpers.
- Every exported identifier has a doc comment starting with its name; every
  package has a package comment.
- No `init()` side effects, no package-level mutable state without a setter.
- Return errors; don't panic or `os.Exit` from library code. Wrap with
  `fmt.Errorf("…: %w", err)`.
- Accept `context.Context` as the first parameter for anything that blocks or
  does I/O.

## Tests

- Table-driven tests (`tests := []struct{…}` + `t.Run`) next to the code, in
  the same package. Add an `Example…` in `example_test.go` for the main
  entry points; examples are docs and must have `// Output:`.
- Tests must pass under `-race`. Use `t.Setenv`, `t.TempDir`, `t.Context`
  instead of touching global state by hand.

## Before you push

```bash
gofmt -l .                     # must print nothing
go vet ./...
golangci-lint run ./...        # v2; config in .golangci.yml
go test -race -count=1 ./...
go mod tidy                    # must leave go.mod/go.sum unchanged
```

CI runs all of these; the required check is the `ci` gate job.

## Conventions

- Conventional Commits (`feat(env): …`, `fix: …`, `chore(ci): …`).
- One issue per branch and PR; include `Closes #N`.
- Every TODO/FIXME references an issue: `// TODO(#42): …`.
- Don't bump versions, tag, or add release workflows. Releases are decided by
  the maintainer.
- GitHub Actions are pinned to a full commit SHA with the version in a
  trailing comment; Dependabot keeps them current.
