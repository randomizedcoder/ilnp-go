#!/usr/bin/env bash
# Clone go and x/net at upstream/pins.json into build/, on the experiment
# branches, and apply upstream/patches/<repo>/*.patch. Run from the repo root.
set -euo pipefail

if [[ ! -f upstream/pins.json ]]; then
  echo "upstream-checkout: run from the ilnp-go repo root" >&2
  exit 2
fi

mkdir -p build
# A go.mod here makes build/ its own module, so go list/vet/test ./... and
# golangci-lint from the repo root stop at it instead of walking into the go
# tree (build/go/test has no go.mod of its own). gofmt ignores module
# boundaries: use gofmt -l $(git ls-files '*.go') from the root instead.
cat >build/go.mod <<'GOMOD'
// Written by upstream-checkout: a module boundary that keeps the ilnp-go
// module's ./... patterns out of the go and x/net checkouts below.
module ilnp-go-build
GOMOD
for key in go x-net; do
  url=$(jq -r ".\"$key\".url" upstream/pins.json)
  rev=$(jq -r ".\"$key\".rev" upstream/pins.json)
  branch=$(jq -r ".\"$key\".branch" upstream/pins.json)
  dir="build/$([[ $key == x-net ]] && echo net || echo go)"

  if [[ ! -d $dir/.git ]]; then
    git clone --filter=blob:none "$url" "$dir"
  fi
  git -C "$dir" fetch --quiet origin "$rev"
  git -C "$dir" switch --quiet --force-create "$branch" "$rev"

  shopt -s nullglob
  patches=("upstream/patches/$key"/*.patch)
  shopt -u nullglob
  if ((${#patches[@]})); then
    git -C "$dir" am --3way "${patches[@]/#/$PWD/}"
  fi
  echo "$dir: $branch at $(git -C "$dir" rev-parse --short HEAD) (${#patches[@]} patches)"
done
