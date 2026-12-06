#!/usr/bin/env bash
#
# Guard against toolchain version drift.
#
# The supported Go and TinyGo versions live in exactly one place:
# .tool-versions. CI, the docs and every go.mod must agree with it.
#
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

tool_versions=".tool-versions"
if [ ! -f "$tool_versions" ]; then
  echo "::error file=$tool_versions::missing; it is the single source of truth for Go and TinyGo versions"
  exit 1
fi

go_version="$(awk '$1 == "golang" { print $2; exit }' "$tool_versions")"
tinygo_version="$(awk '$1 == "tinygo" { print $2; exit }' "$tool_versions")"

if [ -z "$go_version" ]; then
  echo "::error file=$tool_versions::no 'golang <version>' entry"
  exit 1
fi
if [ -z "$tinygo_version" ]; then
  echo "::error file=$tool_versions::no 'tinygo <version>' entry"
  exit 1
fi

status=0

while IFS= read -r mod; do
  declared="$(awk '$1 == "go" { print $2; exit }' "$mod")"
  if [ "$declared" != "$go_version" ]; then
    echo "::error file=$mod::go directive '$declared' does not match pinned Go $go_version from $tool_versions"
    status=1
  fi
done < <(find . -name go.mod -not -path './.git/*' | sort)

if ! grep -qF "Go** version **$go_version**" README.md; then
  echo "::error file=README.md::prerequisites must state Go $go_version"
  status=1
fi
if ! grep -qF "TinyGo** version **$tinygo_version**" README.md; then
  echo "::error file=README.md::prerequisites must state TinyGo $tinygo_version"
  status=1
fi

if ! grep -qF "Go $go_version" doc/Status_Message_Tutorial.md; then
  echo "::error file=doc/Status_Message_Tutorial.md::must state Go $go_version"
  status=1
fi
if ! grep -qF "TinyGo $tinygo_version" doc/Status_Message_Tutorial.md; then
  echo "::error file=doc/Status_Message_Tutorial.md::must state TinyGo $tinygo_version"
  status=1
fi

# CI has to consume the pinned values, never hardcode its own copies.
if grep -nE "go-version:[[:space:]]*'?[0-9]+\.[0-9]+" .github/workflows/ci.yml >/dev/null; then
  echo "::error file=.github/workflows/ci.yml::hardcoded go-version; use the value read from $tool_versions"
  status=1
fi
if grep -nE "tinygo_[0-9]+\.[0-9]+\.[0-9]+" .github/workflows/ci.yml >/dev/null; then
  echo "::error file=.github/workflows/ci.yml::hardcoded TinyGo version; use the value read from $tool_versions"
  status=1
fi

if [ "$status" -ne 0 ]; then
  echo "Toolchain version check failed."
  exit "$status"
fi

echo "Toolchain versions are consistent: Go $go_version, TinyGo $tinygo_version."
