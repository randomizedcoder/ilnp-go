#!/usr/bin/env bash
# Run every Go fuzz target in turn, FUZZTIME each (default 30s).
# FUZZ_FILTER=<regex> restricts the targets by name. Crashers land in the
# package's testdata/fuzz/, ready to commit.
set -euo pipefail

fuzztime=${FUZZTIME:-30s}
filter=${FUZZ_FILTER:-.}
ran=0
for pkg in $(go list ./...); do
  for target in $(go test -list '^Fuzz' "$pkg" | grep '^Fuzz' | grep -E "$filter" || true); do
    echo "== $pkg $target ($fuzztime)"
    go test "$pkg" -run '^$' -fuzz "^${target}\$" -fuzztime "$fuzztime"
    ran=$((ran + 1))
  done
done
echo "fuzz-all: $ran targets"
[[ $ran -gt 0 ]]
