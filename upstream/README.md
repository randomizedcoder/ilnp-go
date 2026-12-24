# Upstream work

The external module in this repository proves the design. This directory
holds the path into `golang.org/x/net` and the Go standard library
([plan §2, §9](../docs/go-ilnp-development.md)).

| File | Purpose |
|---|---|
| `pins.json` | The go and x/net commits the patches apply to (release tags, so a released Go can bootstrap them) |
| `patches/x-net/` | `git format-patch` series for `dns/dnsmessage` (Patch 1) |
| `patches/go/` | Series for vendor integration, resolver and dial (Patches 2–4) |

## Workflow

```sh
nix run path:.#upstream-checkout          # clones both at pins.json into ./build/, applies patches/
cd build/net && git log --oneline    # work on branch experiment/ilnp-dns
git format-patch -o ../../upstream/patches/x-net <rev>..HEAD
```

The checkout is idempotent: an existing clone is reset to the pinned commit
and the series re-applied. Bump a pin by editing `pins.json` (ref and rev
together) and re-running the checkout.

Order of submission: x/net first; Go's vendored copy is updated by the
normal vendor process, never maintained in parallel. Public API in either
repository goes through the [proposal process](https://github.com/golang/proposal)
before review.
