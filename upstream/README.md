# Upstream work

The external module in this repository proves the design. This directory
holds the path into `golang.org/x/net` and the Go standard library
([plan §2, §9](../docs/go-ilnp-development.md)).

| File | Purpose |
|---|---|
| `pins.json` | The go and x/net commits the patches apply to (release tags, so a released Go can bootstrap them); `hash` is the Nix fetch hash |
| `patches/x-net/` | `git format-patch` series for `dns/dnsmessage`. `0001`: typed NID/L32/L64/LP records (Patch 1) |
| `patches/go/` | Series for the Go tree. `0001`: Patch 1 applied to the vendored `dnsmessage` (temporary, Patch 2). `0002`: `net` tests that ILNP records leave native lookups unchanged (Patch 2). Later: resolver and dial (Patches 3–4) |
| `patches/pdns/` | Series for PowerDNS Authoritative Server, see [PowerDNS](#powerdns). `0001`: RFC 6742 additional section processing. `0002`: leave those records out when they do not fit |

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

## PowerDNS

No authoritative server surveyed for the
[RFC conflict analysis](../docs/ilnp-dns-additional-section-conflict.md)
does the additional section processing RFC 6742 allows, apart from BIND 9
for LP queries. `patches/pdns/` adds it to PowerDNS Authoritative Server,
so that the rule this repository follows has a server as well as a client.

The series applies to the release tarball that nixpkgs builds
(`pins.json`, `pdns.version`). It does not apply unchanged to the PowerDNS
git tree: against a checkout of September 2026 the hunks in
`packethandler.cc`, `packethandler.hh`, `dnsrecords.hh` and `dnspacket.cc`
apply, and those in `qtype.cc`, `qtype.hh`, `auth-main.cc` and
`dnspacket.hh` need their context rebased.

| QTYPE | Added to the additional section |
|---|---|
| NID, L32 or L64 | The other three ILNP RRsets of the owner name (RFC 6742 §2.1.4, §2.2.4, §2.3.4) |
| LP | The L32 and L64 RRsets of the owner name and of each LP target in the same zone (§2.4.4) |
| Anything else, A and AAAA included | Nothing (§1.2) |

- Only records the zone is authoritative for are added, so nothing below
  a zone cut and nothing from another zone.
- An owner name synthesised from a wildcard gets no additional records.
  The targets of a synthesised LP record still do.
- If the reply does not fit the client's buffer, all the ILNP additional
  records are left out and the reply is not truncated on their account
  ("if space permits", §1.2; RFC 2181 §9).
- The setting `ilnp-additional-processing` (default `yes`) turns it off.

```sh
nix build path:.#pdns-patched              # the patched server
nix run path:.#pdns-test-server            # serves rfc6742.test. on 127.0.0.1:5354
dig @127.0.0.1 -p 5354 multi.rfc6742.test. NID
nix build path:.#checks.x86_64-linux.test-pdns-ilnp -L
```

`checks.test-pdns-ilnp` starts four servers on sandbox loopback: the
patched one, the patched one with the setting off, stock PowerDNS, and the
patched one with the zone signed (`pdnsutil zone secure`, ECDSA P-256).
Against each it runs the `integration`-tagged tests in `resolver`:

- `TestIntegrationAdditional` compares the additional section of each
  reply for [`rfc6742.test.`](../testdata/zones/rfc6742.test.zone) with
  what RFC 6742 allows. The two servers that do no processing must add
  nothing and give the same answers.
- `TestIntegrationAdditionalSigned` asks the signed server for DNSSEC
  records. Each added RRset must come with its signature. The signed reply
  for `multi` is 596 bytes: with a 596-byte buffer it arrives whole, and
  with 595 bytes all the ILNP additional records and signatures are gone
  and the reply is not truncated.
- `TestIntegrationAdditionalSavesQueries` resolves names with
  `LookupILNP` and counts the queries it sends: 6, 6 and 4 without
  additional records, and 3, 5 and 3 with them.

The servers do not load [`ilnp.test.`](../testdata/zones/ilnp.test.zone):
it is written in RFC 3597 generic syntax, which the PowerDNS bind backend
rejects for a type it knows, answering SERVFAIL. `rfc6742.test.` uses the
RFC 6742 presentation format.

To change the series, unpack the tarball, commit it, apply the patches
with `git am`, edit, and write them back with `git format-patch`.

Not in the series: the `docs/settings.rst` entry and the tests under
`regression-tests/`. The release tarball has neither directory, so they
belong to a pull request against the PowerDNS git tree.
