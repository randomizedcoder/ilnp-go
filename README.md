# ilnp-go

Experimental [Identifier-Locator Network Protocol](https://ilnp.cs.st-andrews.ac.uk/)
(ILNP) support for Go.

ILNP (RFC 6740–6744) splits an IPv6 address into a 64-bit **locator** (where a
node is reachable) and a 64-bit **node identifier** (who it is). Transport
sessions bind to the identifier, so a node can change locators — move networks,
multihome — without breaking connections. DNS publishes the parts as the
`NID`, `L64`, `L32` and `LP` resource records (RFC 6742).

> **Experimental.** The DNS resolver and its integration tests run on stock
> Linux. Keeping a TCP connection alive across IPv6 address changes requires
> the [experimental ILNPv6 kernel port](#linux-kernels).

> [!IMPORTANT]
> **Where the ILNP RFCs contradict each other, this implementation follows
> RFC 6742.**
>
> RFC 6740 §8 says DNS servers SHOULD add a node's ILNP records to replies
> for ordinary AAAA queries. RFC 6742 §1.2, the DNS specification it cites,
> allows them only in replies to NID, L64, L32 and LP queries. A client built
> to one and a server built to the other fall back to plain IP without any
> error.
>
> Here a host is an ILNP node **only if an explicit NID query returns
> records**. The resolver never sends an AAAA query to find out, and never
> reads ILNP records from an AAAA reply. Read the
> [analysis, options and draft note to the RFC authors](docs/ilnp-dns-additional-section-conflict.md).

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
| B | Native resolver API: `LookupILNP` | done in `resolver` (own DNS client; ILNP support decided by NID query, uses NID-reply additional records, [RFC 6742 over RFC 6740](docs/ilnp-dns-additional-section-conflict.md)) |
| C | Test DNS server and integration tests (no ILNP kernel) | done: in-process fake server, knotd zone, integration check |
| D | [TCP handover across four links](#tcp-handover) | C and Go handovers passed under KVM, [implementation status](docs/linux-ilnp-implementation-status.md) |
| Later | [PowerDNS patches](docs/ilnp-dns-additional-section-conflict.md#a-server-that-does-the-same-patched-powerdns): a server that adds ILNP records to replies for ILNP queries only | done in [`upstream/patches/pdns/`](upstream/README.md#powerdns) against PowerDNS 5.1.7; tested against the resolver, not sent upstream |

## Linux kernels

The [port design](docs/linux-ilnp-port.md) compares the original St Andrews
implementation with Linux 7.4. The [experimental socket options](upstream/patches/linux/README.md#socket-contract)
let a Go application opt in on individual IPv6 TCP sockets. The port is
disabled by default and tested with one moving client and a fixed server.

- **Linux 4.9.52 with ILNP** — the historical kernel for reproducing the
  original handover with patched glibc and a C client.
  <https://github.com/ilnp/ilnp-public-1/tree/068701b8ac26164d38a82b3a5008027539722787>
- **Linux 7.4** — the exact upstream revision for both the stock control
  and the new port. Building both from this revision isolates the effect
  of the ILNP patches.
  <https://github.com/torvalds/linux/tree/87b69755cfd30f028f8f8822a7f1ea88036f7d88>
- **Linux 7.4 with ILNP** — the [thirteen patches](upstream/patches/linux/README.md)
  apply to that same upstream revision. The [ninth patch](upstream/patches/linux/0009.patch)
  moves the status query to option 81 and reports the peer's nonce size.
  The [tenth patch](upstream/patches/linux/0010.patch) adds kernel tests.
  The [eleventh patch](upstream/patches/linux/0011.patch) extends the C socket tests.
  The [twelfth patch](upstream/patches/linux/0012.patch) tests locator updates and deadlines.
  The [thirteenth patch](upstream/patches/linux/0013.patch) tests session limits and concurrent path changes.
  The [commit list](upstream/patches/linux/commits) ends at `4828221becb5`.
  <https://github.com/randomizedcoder/ilnp-go/tree/main/upstream/patches/linux>

## Integration tests

The [ILNPv6 testing design](docs/linux-ilnp-testing-design.md) maps existing
tests to their expected results and proposes additional boundary tests,
cancelled handovers, controlled link disruptions and endurance runs.
The [testing implementation plan](docs/linux-ilnp-testing-implementation-plan.md)
lists the inputs and expected outcomes for each variant. Follow the
[testing progress tracker](docs/linux-ilnp-testing-implementation-status.md)
for implementation, run results and findings.

Run `nix build path:.#test-ilnp-wire --no-link --print-out-paths` on
x86_64 Linux with KVM for the [wire and identity tests](nix/README.md#wire-and-identity-tests).
They check nonce lengths, Locator Update encoding and rejection, checksums,
and whether changing a locator preserves the TCP socket. The output includes
each variant’s description, expected result and evidence from every required layer.

Run `nix build path:.#test-ilnp-contract --no-link --print-out-paths`
for the [31 socket contract tests](nix/README.md#socket-contract-tests).
They check opt-in errors and retries, query lengths with different nonce
sizes at each end, and both sockets across a live move. Ordinary IPv6
echoes check reachability before and after a strict connection attempt
to a plain listener.

Run `nix build path:.#test-ilnp-locators --no-link --print-out-paths`
for the [73 locator and timing tests](nix/README.md#locator-and-time-tests).
They check which addresses qualify, when an ACK can change the path,
and how the kernel handles deadlines across clock wrap. Two C runs
check that the original socket works after a move and after five
unanswered offers on the original link.

Run `nix build path:.#test-ilnp-sessions --no-link --print-out-paths`
for the [22 session and isolation tests](nix/README.md#session-and-isolation-tests).
They fill and drain the session cache, check concurrent path updates
and reuse identical TCP tuples in separate namespaces. A live test
makes link 1 unreachable, verifies traffic stays on link 0, then
restores the route and checks that the original connection moves.
Two more runs interrupt the lab and check for leftover resources.

The [Go API and ordinary IPv6 checks](nix/README.md#go-api-and-ordinary-ipv6)
exercise `ilnpnet.Dialer`, `ListenConfig` and `ConnInfo` during a handover.
A separate run keeps a plain TCP stream on the fixed segment while the
strict stream migrates three times.

Run `nix run path:.#test-handover-vm -- --mode paths` for all twelve
single-stream variants, or try the [reverse handover scenario](nix/README.md#scheduled-handovers)
to start on link 3 and move through 2 and 1 to 0. The runner and trace verifier
require the original handshake on link 3, six update exchanges and
43 marked echoes. The [verified matrix](docs/linux-ilnp-testing-implementation-status.md#measurements)
completed 38 moves and 540 marked echoes after a serial logging fix.
The [two-flow scenario](nix/microvms/scenarios/two.json) moves both Go
streams from link 0 through links 1, 2 and 3. Each socket must retain
its cookie and return its own 43 markers across the six shared updates.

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
See the [lab instructions](nix/README.md#linux-handover-lab) to replay
the captures and the [run history](docs/linux-ilnp-implementation-status.md#run-history)
for timings and limitations. In the [verified run](docs/linux-ilnp-implementation-status.md#final-acceptance),
the four-link Go stream returned all 43 marked frames with a maximum echo
gap of 300 ms.

## Layout

| Path | Contents |
|---|---|
| `ilnp.go` | `NodeID`, `Locator64`, `Locator32`, I-LV assembly |
| `dnsrr/` | NID/L32/L64/LP RDATA codec |
| `ilnpv6/` | ILNPv6 wire decoder: Nonce option, ICMPv6 Locator Update, identifier-only checksums, packet walker; scapy-checked fixtures |
| `ilnpnet/` | Opt-in TCP dialer, listener and negotiated socket queries |
| `resolver/` | `LookupILNP`: resolv.conf search, CNAMEs, LP chase, UDP→TCP, owner-scoped results |
| `cmd/ilnp-lookup/` | dig-like CLI printing the records and ILNPv6 I-LVs |
| `cmd/ilnp-probe/`, `cmd/ilnp-trace/` | Strict TCP endpoints and router capture verifier |
| `internal/dnstest/` | In-process fake DNS server for tests |
| `testdata/zones/` | Test zone (`ilnp.test.`) |
| `upstream/` | Pinned Go, x/net and Linux sources and patches |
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
