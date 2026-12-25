# ilnp-go

Experimental [Identifier-Locator Network Protocol](https://ilnp.cs.st-andrews.ac.uk/)
(ILNP) support for Go.

ILNP (RFC 6740–6744) splits an IPv6 address into a 64-bit **locator** (where a
node is reachable) and a 64-bit **node identifier** (who it is). Transport
sessions bind to the identifier, so a node can change locators — move networks,
multihome — without breaking connections. DNS publishes the parts as the
`NID`, `L64`, `L32` and `LP` resource records (RFC 6742).

## Current status

**One Go TCP connection survived three IPv6 prefix changes without
reconnecting.** In the [four-link test](#tcp-handover), the client received
all 43 marked echoes. The longest gap between replies was 300 ms. All nine
KVM acceptance checks passed on the experimental Linux 7.4 port.

DNS resolution works on stock Linux. TCP handover requires the
[patched kernel](#linux-kernels) and explicit opt-in at both endpoints.
The test covers one moving client and a fixed server. See the
[project status](docs/status.md) for the tested revisions, limitations
and how to repeat the checks.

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
| A | DNS codec: NID (104), L32 (105), L64 (106), LP (107) | done in `dnsrr` (on `UnknownResource`, no x/net fork); x/net Patch 1 in `upstream/patches/x-net/`, Go vendor integration (Patch 2) in `upstream/patches/go/` |
| B | Native resolver API: `LookupILNP` | done in `resolver` (own DNS client; uses NID-reply additional records, RFC 6742 §3) |
| C | Test DNS server and integration tests (no ILNP kernel) | done: in-process fake server, knotd zone, integration check |
| D | [TCP handover across four links](#tcp-handover) | C and Go handovers passed under KVM, [implementation status](docs/linux-ilnp-implementation-status.md) |

## Linux kernels

The [port design](docs/linux-ilnp-port.md) compares the original St Andrews
implementation with Linux 7.4. The [experimental socket options](upstream/patches/linux/README.md#socket-contract)
let a Go application opt in on individual IPv6 TCP sockets. The port is
disabled by default and tested with one moving client and a fixed server.

- **Linux 4.9.52 with ILNP** — the historical kernel. The client panicked
  during address setup, so interoperability remains unverified.
  <https://github.com/ilnp/ilnp-public-1/tree/068701b8ac26164d38a82b3a5008027539722787>
- **Linux 7.4** — the exact upstream revision for both the stock control
  and the new port. Building both from this revision isolates the effect
  of the ILNP patches.
  <https://github.com/torvalds/linux/tree/87b69755cfd30f028f8f8822a7f1ea88036f7d88>
- **Linux 7.4 with ILNP** — the tested revision on the
  [`ilnp/v7.4` branch](https://github.com/randomizedcoder/linux/tree/ilnp/v7.4).
  Nix applies the same [eight patches](upstream/patches/linux/README.md)
  to the upstream revision above. No separate Linux checkout is needed.
  <https://github.com/randomizedcoder/linux/tree/fb96d9b5bed41d9378eabf32a2de8786474aa0f0>

## Integration tests

### DNS resolution (available now)

The [DNS integration test](resolver/integration_test.go) starts with a real
Knot DNS server serving the [test zone](testdata/zones/ilnp.test.zone) on
loopback. It checks that the Go resolver combines one node identifier with
two locators to produce the expected IPv6 addresses and follows a locator
pointer for `mobile.ilnp.test.`. Run it with `nix flake check path:. -L`.

### Stock TCP control (available now)

On x86_64 Linux with KVM access, run the [VM lab](nix/README.md#linux-handover-lab).

```sh
nix run path:.#test-handover-vm -- --mode smoke
nix run path:.#test-handover-vm -- --mode ipv6
```

The first command checks namespace setup and cleanup. The second boots
three guests and tests ordinary IPv6 on all four access links. It saves
router captures, serial logs and a JSON verdict. The [historical experiment](nix/README.md#reference-experiment)
is separate and currently fails during initial address configuration.

### TCP handover

Run the patched endpoint tests manually, or build the full KVM suite to
save both the stock and patched runs in one Nix store output.

```sh
nix run path:.#test-handover-vm -- --mode ilnp
nix build path:.#test-handover-kvm -L --no-link --print-out-paths
```

These targets boot private guests and leave the host kernel unchanged.
Regular `nix flake check path:.` runs independently of KVM.

The [four-link test](docs/ilnp-handover-test.md) uses Nix to launch three
VMs. A Go client has four links to a stock IPv6 router, each with a different
/64 prefix. A Go echo server stays on a fixed fifth link. The client resolves
the server once, dials on link 0 and sends numbered frames every 100 ms.
The server accepts once and closes its listener.

For each move in **0 → 1 → 2 → 3**, the runner checks the transition in three steps.

1. Bring up the next link while the old one still works. Check that the
   client's IPv6 prefix changes while its node identifier stays the same.
2. Capture the ILNP Locator Update and its acknowledgement at the router.
   Require a fresh, uniquely marked frame and its echo on the new link
   **before** cutting the old one.
3. Disable the old link at both ends and remove its return route. Only then
   generate a second marker. Require its echo and nine more replies on the
   new link. Buffered data from before the cut cannot satisfy this check.

A pass requires unchanged socket IDs (`SO_COOKIE`) at both endpoints,
continuous frame numbers and no second TCP handshake. Router captures
independently verify the path, TCP sequence numbers, ILNP nonces and checksums.

**Stock Linux control.** Repeat the cut with ordinary TCP bound to the
original address. The original stream must stop echoing while a separate
connection succeeds through the new link. This checks that the old path
really disappeared and the new one works.

The [final test suite](docs/linux-ilnp-implementation-plan.md#l11-final-integration-tests)
also covers returning to link 0 after expiry, concurrent streams, a kernel
built with ILNP disabled and ordinary TCP and UDP traffic during handover.
See the [replay instructions](nix/README.md#strict-handover-and-replay)
and [measurements for each run](docs/linux-ilnp-implementation-status.md#handover-measurements).

## Layout

| Path | Contents |
|---|---|
| `ilnp.go` | `NodeID`, `Locator64`, `Locator32`, I-LV assembly |
| `dnsrr/` | NID/L32/L64/LP RDATA codec |
| `ilnpv6/` | ILNPv6 wire decoder: Nonce option, ICMPv6 Locator Update, identifier-only checksums, packet walker; scapy-checked fixtures |
| `resolver/` | `LookupILNP`: resolv.conf search, CNAMEs, LP chase, UDP→TCP, owner-scoped results |
| `cmd/ilnp-lookup/` | dig-like CLI printing the records and ILNPv6 I-LVs |
| `cmd/ilnp-probe/`, `cmd/ilnp-trace/` | Strict TCP endpoints and router capture verifier |
| `internal/dnstest/` | In-process fake DNS server for tests |
| `testdata/zones/` | Test zone (`ilnp.test.`) |
| `upstream/` | Pinned Go, x/net and Linux sources and patches |
| `nix/` | Flake modules: dev shell, checks, tests, apps |
| `docs/` | [Project status](docs/status.md), designs, implementation plan and test results |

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
