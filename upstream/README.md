# Upstream work

The external module in this repository proves the design. This directory
holds the path into `golang.org/x/net` and the Go standard library
([plan §2, §9](../docs/go-ilnp-development.md)).

| File | Purpose |
|---|---|
| `pins.json` | The go and x/net commits the patches apply to (release tags, so a released Go can bootstrap them); `hash` is the Nix fetch hash |
| `patches/x-net/` | `git format-patch` series for `dns/dnsmessage`. `0001`: typed NID/L32/L64/LP records (Patch 1) |
| `patches/go/` | Series for the Go tree. `0001`: Patch 1 applied to the vendored `dnsmessage` (temporary, Patch 2). `0002`: `net` tests that ILNP records leave native lookups unchanged (Patch 2). Later: resolver and dial (Patches 3–4) |

## Workflow

```sh
nix run path:.#upstream-checkout          # clones both at pins.json into ./build/, applies patches/
cd build/net && git log --oneline    # work on branch experiment/ilnp-dns
git format-patch -o ../../upstream/patches/x-net <rev>..HEAD
```

The checkout is idempotent: an existing clone is reset to the pinned commit
and the series re-applied. It also writes `build/go.mod`, a module boundary
so `go list`/`vet`/`test ./...` and golangci-lint from the repo root skip the
checkouts. `gofmt` ignores modules: from the root use
`gofmt -l $(git ls-files '*.go')`, not `gofmt -l .`. Bump a pin by editing `pins.json` (ref and rev
together) and re-running the checkout.

## Nix check

`nix flake check` fetches x/net at the pinned commit, applies
`patches/x-net/*.patch` in order, and runs gofmt, vet, the package tests and
short fuzz runs (`checks.test-upstream-x-net`). The patched tree alone is
`nix build path:.#x-net-patched`. A patch that no longer applies fails the
build. After a pin bump, set `hash` to `""`, build, and paste the reported
hash.

The Go series is applied on top of the nixpkgs Go of the same release
(`nix build path:.#go-patched`), and `checks.test-upstream-go` runs
`net` tests with it. The pinned go `ref` must match that release.

`checks.test-go-xnet-patched` runs this module's tests with the patched
`dns/dnsmessage` in place of the vendored release (same pin), so the
resolver keeps working once the stock codec parses ILNP records itself.

`0001` edits the vendored copy by hand, so the vendor consistency test
(`cmd/internal/moddeps`, long mode, needs the network) reports it. That
is expected until x/net carries the change and Go re-vendors.

Order of submission: x/net first; Go's vendored copy is updated by the
normal vendor process, never maintained in parallel. Public API in either
repository goes through the [proposal process](https://github.com/golang/proposal)
before review.
