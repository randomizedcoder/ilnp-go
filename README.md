# ilnp-go

Experimental [Identifier-Locator Network Protocol](https://ilnp.cs.st-andrews.ac.uk/)
(ILNP) support for Go.

ILNP (RFC 6740–6744) splits an IPv6 address into a 64-bit **locator** (where a
node is reachable) and a 64-bit **node identifier** (who it is). Transport
sessions bind to the identifier, so a node can change locators — move networks,
multihome — without breaking connections. DNS publishes the parts as the
`NID`, `L64`, `L32` and `LP` resource records (RFC 6742).

> **Status: experimental.** ILNPv6 on Linux first. Stock Linux does not
> implement ILNP; nothing here assumes kernel support until it is verified.

## Approach

1. **External module (this repo).** Typed DNS codec for the ILNP record types on
   top of `golang.org/x/net/dns/dnsmessage`, I-LV helpers, and an opt-in
   `LookupILNP` resolver. No toolchain rebuild needed.
2. **Upstream patches (`upstream/`).** Once proven, port the work to
   `golang.org/x/net` and the Go standard library following the Go
   contribution and proposal process.

The full engineering plan is in
[docs/go-ilnp-development.md](docs/go-ilnp-development.md).

## Roadmap

| Phase | Scope | Status |
|---|---|---|
| A | DNS codec: NID (104), L32 (105), L64 (106), LP (107) | done in `dnsrr` (on `UnknownResource`, no x/net fork) |
| B | Native resolver API: `LookupILNP` | planned |
| C | Test DNS server and integration tests (no ILNP kernel) | zone, knotd app and integration check done; resolver tests follow B |
| D | Connection integration (needs an ILNP-capable kernel) | not started |

## Layout

| Path | Contents |
|---|---|
| `ilnp.go` | `NodeID`, `Locator64`, `Locator32`, I-LV assembly |
| `dnsrr/` | NID/L32/L64/LP RDATA codec |
| `testdata/zones/` | Test zone (`ilnp.test.`) |
| `upstream/` | Pinned go + x/net commits and patch workflow |
| `nix/` | Flake modules: dev shell, checks, tests, apps |
| `docs/` | Plans and design notes |

## Quick start

```sh
nix develop path:.               # Go 1.27, linters, dig, knot
go test ./...
nix flake check path:. -L        # fmt, vet, lint, unit, race, fuzz smoke, nix lints
nix run path:.#dns-test-server   # knotd serving ilnp.test. on 127.0.0.1:5353
dig @127.0.0.1 -p 5353 node.ilnp.test. TYPE104
```

Flake refs use `path:.` because this repo uses SHA-256 git objects, which
Nix cannot read. See [nix/README.md](nix/README.md) for every target.

## References

- [RFC 6740](https://www.rfc-editor.org/rfc/rfc6740) — architecture
- [RFC 6741](https://www.rfc-editor.org/rfc/rfc6741) — engineering considerations
- [RFC 6742](https://www.rfc-editor.org/rfc/rfc6742) — DNS records
- [RFC 6743](https://www.rfc-editor.org/rfc/rfc6743) — ICMPv6 locator update
- [RFC 6744](https://www.rfc-editor.org/rfc/rfc6744) — IPv6 nonce option
- [draft-bhatti-ilnp-ip6-apps](https://datatracker.ietf.org/doc/draft-bhatti-ilnp-ip6-apps/)

## Licence

MIT — see [LICENSE](LICENSE).
