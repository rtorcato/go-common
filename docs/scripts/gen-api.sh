#!/usr/bin/env bash
# Regenerate docs/docs/api/<package>.md from the Go doc comments with gomarkdoc.
#
# Run from anywhere: `pnpm --filter @rtorcato/go-common-docs gen:api`. It also runs
# at the start of every docs build and `start` (see docs/package.json), so the pages
# always match the source. The output is gitignored, not committed: the deploy and
# the `docs` CI job both generate it, which needs a Go toolchain on the runner.
#
# gomarkdoc runs via `go run pkg@version`, which resolves outside the module:
# go.mod and go.sum are not touched. Keep GOMARKDOC in step with Dependabot's
# view of the tool (it cannot see this pin, so bump it by hand).
set -euo pipefail

GOMARKDOC="github.com/princjef/gomarkdoc/cmd/gomarkdoc@v1.1.0"
MODULE="github.com/rtorcato/go-common"
REPO_URL="https://github.com/rtorcato/go-common"

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
out="$root/docs/docs/api"
cd "$root"

mkdir -p "$out"
# Drop pages for packages that no longer exist; the index page is hand-written.
find "$out" -maxdepth 1 -name '*.md' ! -name 'index.md' -delete

# Every importable package, minus internal/ (the module root has no package).
packages=()
while IFS= read -r dir; do
	packages+=("$dir")
done < <(go list -f '{{.Dir}}' ./... | sed "s#^$root/##" | grep -v '^internal' | sort)

position=1
for pkg in "${packages[@]}"; do
	tmp="$(mktemp)"
	go run "$GOMARKDOC" \
		--repository.url "$REPO_URL" \
		--repository.default-branch main \
		--repository.path / \
		--output "$tmp" \
		"./$pkg"
	{
		printf -- '---\ntitle: %s\nsidebar_position: %d\n---\n\n' "$pkg" "$position"
		# Two fixups on gomarkdoc's output:
		#  1. Put the pkg.go.dev link right after the import block (first closing fence).
		#  2. Turn `<a name="X"></a>` + heading into `## heading {#X}`: Docusaurus ignores
		#     raw anchors, so the Index links would otherwise be broken.
		awk -v link="[pkg.go.dev ↗](https://pkg.go.dev/$MODULE/$pkg)" '
			/^<a name="[^"]+"><\/a>$/ { name = $0; sub(/^<a name="/, "", name); sub(/"><\/a>$/, "", name); next }
			name != "" && /^#+ / { print $0 " {#" name "}"; name = ""; next }
			/^```/ { fences++ }
			{ print }
			fences == 2 && !done { print ""; print link; done = 1 }
		' "$tmp"
	} > "$out/$pkg.md"
	rm -f "$tmp"
	position=$((position + 1))
done

echo "gen-api: wrote ${#packages[@]} package page(s) to docs/docs/api"
