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
Phase D has separate designs for the [Linux kernel port](docs/linux-ilnp-port.md)
and the [four-link handover test](docs/ilnp-handover-test.md).

## Roadmap

| Phase | Scope | Status |
|---|---|---|
| A | DNS codec: NID (104), L32 (105), L64 (106), LP (107) | done in `dnsrr` (on `UnknownResource`, no x/net fork); x/net Patch 1 in `upstream/patches/x-net/`, Go vendor integration (Patch 2) in `upstream/patches/go/` |
| B | Native resolver API: `LookupILNP` | done in `resolver` (own DNS client; uses NID-reply additional records, RFC 6742 §3) |
| C | Test DNS server and integration tests (no ILNP kernel) | done: in-process fake server, knotd zone, integration check |
| D | Connection integration (needs an ILNP-capable kernel) | in progress: `ilnpv6` decodes the Nonce option, Locator Updates and ILNP checksums from captures (L04 userspace decoder); kernel port tracked in the [port design](docs/linux-ilnp-port.md) |

## Layout

| Path | Contents |
|---|---|
| `ilnp.go` | `NodeID`, `Locator64`, `Locator32`, I-LV assembly |
| `dnsrr/` | NID/L32/L64/LP RDATA codec |
| `ilnpv6/` | ILNPv6 wire decoder: Nonce option, ICMPv6 Locator Update, identifier-only checksums, packet walker; scapy-checked fixtures |
| `resolver/` | `LookupILNP`: resolv.conf search, CNAMEs, LP chase, UDP→TCP, owner-scoped results |
| `cmd/ilnp-lookup/` | dig-like CLI printing the records and ILNPv6 I-LVs |
| `internal/dnstest/` | In-process fake DNS server for tests |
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
nix run path:. -- -server 127.0.0.1:5353 mobile.ilnp.test
```

`ilnp-lookup` (the default package) follows the LP and prints:

```text
mobile.ilnp.test. 60 NID 10 0014:4fff:ff20:ee64
mobile.ilnp.test. 60 LP  10 site.ilnp.test.
  site.ilnp.test. 60 L64 10 2001:0db8:8140:8000

;; ILNPv6 candidates for mobile.ilnp.test.
2001:db8:8140:8000:14:4fff:ff20:ee64	; L64 10, NID 10 via LP 10 site.ilnp.test.
```

From Go:

```go
set, err := resolver.LookupILNP(ctx, "mobile.ilnp.test")
if err != nil {
	return err // *net.DNSError; errors.Is(err, resolver.ErrNoLocator) etc.
}
for _, c := range set.Candidates() {
	fmt.Println(c.ILV) // 2001:db8:8140:8000:14:4fff:ff20:ee64
}
```

Flake refs use `path:.` because this repo uses SHA-256 git objects, which
Nix cannot read. See [nix/README.md](nix/README.md) for every target.

## References

The [offline RFC collection](docs/rfc/README.md) covers RFCs 6740–6748.

- [RFC 6740](docs/rfc/rfc6740.txt) — architecture
- [RFC 6741](docs/rfc/rfc6741.txt) — engineering considerations
- [RFC 6742](docs/rfc/rfc6742.txt) — DNS records
- [RFC 6743](docs/rfc/rfc6743.txt) — ICMPv6 locator update
- [RFC 6744](docs/rfc/rfc6744.txt) — IPv6 nonce option
- [draft-bhatti-ilnp-ip6-apps](https://datatracker.ietf.org/doc/draft-bhatti-ilnp-ip6-apps/)

## Licence

MIT — see [LICENSE](LICENSE).
