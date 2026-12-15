---
title: API reference
description: Every go-common package, generated from the Go doc comments.
sidebar_position: 0
---

# API reference

One page per package, generated from the Go doc comments with
[gomarkdoc](https://github.com/princjef/gomarkdoc) on every docs build, so a page
always matches the source. Each page links to the same package on
[pkg.go.dev](https://pkg.go.dev/github.com/rtorcato/go-common).

There is no root package. Import each one on its own:

| Package | Import | What it does |
|---|---|---|
| [`env`](./env.md) | `github.com/rtorcato/go-common/env` | Typed environment variables with fallbacks |
| [`text`](./text.md) | `github.com/rtorcato/go-common/text` | Rune-safe `Truncate`, `Printable` (strip control runes), `Plural` |
| [`file`](./file.md) | `github.com/rtorcato/go-common/file` | `WriteAtomic` crash-safe writes, `ExpandHome` for `~` paths |

The API can change between minor versions until 1.0. See the
[roadmap](https://github.com/rtorcato/go-common/blob/main/ROADMAP.md).
