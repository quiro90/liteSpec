#!/usr/bin/env bash
# Prints the GitHub Release notes for a tag, taken from its section in CHANGELOG.md.
# Usage: scripts/release-notes.sh v0.1.10 [previous-tag]
# Fails when CHANGELOG.md has no section for the version, so a release is never empty.
set -euo pipefail

tag=${1:?usage: release-notes.sh <tag> [previous-tag]}
previous=${2:-}
version=${tag#v}
repo=https://github.com/quiro90/liteSpec
root=$(cd "$(dirname "$0")/.." && pwd)

heading=$(grep -m1 -F "## [$version]" "$root/CHANGELOG.md" || true)
if [[ -z $heading ]]; then
  echo "CHANGELOG.md has no section '## [$version]'. Add it before tagging $tag." >&2
  exit 1
fi

# Section body up to the next version, with ### headings promoted to ##
# and leading/trailing blank lines removed.
body=$(awk -v h="## [$version]" '
  index($0, h) == 1 { on = 1; next }
  on && index($0, "## [") == 1 { exit }
  on { print }
' "$root/CHANGELOG.md" | sed 's/^### /## /' | sed -e '/./,$!d')
body=$(printf '%s\n' "$body" | sed -e :a -e '/^\n*$/{$d;N;ba' -e '}')
if [[ -z ${body//[[:space:]]/} ]]; then
  echo "The CHANGELOG.md section for $version is empty." >&2
  exit 1
fi

# GitHub anchor for "## [0.1.9] - 2026-11-29" is "019---2026-11-29".
date=$(sed -n 's/^## \[[^]]*\] - \([^[:space:]]*\).*/\1/p' <<<"$heading")
anchor="${version//./}---$date"

printf '%s\n\n---\n\n' "$body"
printf '🇪🇸 [Notas en español](%s/blob/main/CHANGELOG.ES.md#%s) · [Changelog](%s/blob/main/CHANGELOG.md#%s)\n' \
  "$repo" "$anchor" "$repo" "$anchor"
if [[ -n $previous ]]; then
  printf '\n**Diff**: [%s...%s](%s/compare/%s...%s)\n' "$previous" "$tag" "$repo" "$previous" "$tag"
fi
