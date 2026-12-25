# Adding ILNP support to Go

Experimental engineering plan — 23 December 2026

## 1. Scope and standards

Start with ILNPv6 on Linux. Keep DNS support independent of kernel support. ILNP separates a 64-bit node identifier from a 64-bit routing locator; an identifier-locator vector (I-LV) has the same width as an IPv6 address, but ordinary IPv6 communication is not thereby ILNP communication.

The [offline RFC collection](rfc/README.md) includes all nine ILNP RFCs.
Start with the following documents.

- [RFC 6740 — architecture](rfc/rfc6740.txt)
- [RFC 6741 — engineering considerations](rfc/rfc6741.txt)
- [RFC 6742 — DNS records](rfc/rfc6742.txt)
- [RFC 6743 — ICMPv6 locator update](rfc/rfc6743.txt)
- [RFC 6744 — IPv6 nonce option](rfc/rfc6744.txt)
- [Draft: ILNP usage by IPv6 applications](https://datatracker.ietf.org/doc/draft-bhatti-ilnp-ip6-apps/) — particularly relevant to this project; review its current revision before selecting a socket API.
- [ILNP project](https://ilnp.cs.st-andrews.ac.uk/)

The RFCs are Experimental, and the application draft is work in progress. Contact Saleem Bhatti to establish which kernel branch, libc changes, socket options, address representations and testbed are currently recommended. Do not assume stock Linux implements ILNP.

## 2. Clone the two Go repositories

```sh
mkdir -p ~/src/ilnp-go
cd ~/src/ilnp-go
git clone https://go.googlesource.com/go
git clone https://go.googlesource.com/net
cd go
git switch -c experiment/ilnp
git rev-parse HEAD
cd ../net
git switch -c experiment/ilnp-dns
git rev-parse HEAD
```

Mirrors: [golang/go](https://github.com/golang/go), [golang/net](https://github.com/golang/net). Record both commit IDs. For reproducibility use a supported release tag for the initial experiment if master requires an unavailable bootstrap compiler. See [building Go from source](https://go.dev/doc/install/source).

```sh
cd ~/src/ilnp-go/go/src
export GOROOT_BOOTSTRAP="$(go env GOROOT)"
./make.bash
cd ..
export ILNP_GO="$PWD/bin/go"
GOTOOLCHAIN=local "$ILNP_GO" version
GOTOOLCHAIN=local "$ILNP_GO" test net
```

On NixOS, obtain a bootstrap Go compiler and git, gcc, bash via a dev shell (for example `nix shell nixpkgs#go nixpkgs#git nixpkgs#gcc nixpkgs#bash`). Check the selected Go revision's bootstrap requirements. Avoid setting GOROOT globally; use the experimental binary explicitly.

## 3. Source map

| Repository / file | Purpose |
|---|---|
| net: `dns/dnsmessage/message.go` | DNS types, parser, builder, wire encoding |
| net: `dns/dnsmessage/message_test.go` | Codec tests |
| go: `src/vendor/golang.org/x/net/dns/dnsmessage/` | Vendored codec used by standard library |
| go: `src/net/dnsclient_unix.go` | Native DNS exchanges, lookup and address resolution |
| go: `src/net/dnsclient_unix_test.go` | Fake DNS server and resolver tests |
| go: `src/net/lookup.go` | Public Resolver methods |
| go: `src/net/lookup_unix.go` | Resolver selection and Unix lookup dispatch |
| go: `src/net/conf.go` | Native vs cgo resolver selection |
| go: `src/net/dial.go`, `ipsock.go` | DialContext, address lists, candidate selection |
| go: `src/net/ipsock_posix.go`, `tcpsock_posix.go`, `udpsock_posix.go`, `sock_posix.go`, `sockopt_linux.go` | Socket conversion and setup, if needed |

File names and internal symbols may evolve. Locate them in your pinned checkout:

```sh
cd ~/src/ilnp-go/go
git grep -n -E 'func .* (lookup|tryOneName|goLookupIPCNAMEOrder|internetAddrList|resolveAddrList|DialContext)\(' -- src/net
git grep -n 'golang.org/x/net' -- src/go.mod src/vendor/modules.txt
cd ../net
git grep -n -E 'UnknownResource|AAAAResource|unpackResourceBody|TypeAAAA' -- dns/dnsmessage
```

## 4. Phase A — DNS codec

RFC 6742 defines these RDATA layouts (all integers in network byte order):

| Type | Code | RDATA |
|---|---:|---|
| NID | 104 | uint16 preference + 8-byte identifier |
| L32 | 105 | uint16 preference + 4-byte locator |
| L64 | 106 | uint16 preference + 8-byte locator |
| LP | 107 | uint16 preference + DNS wire-format FQDN |

Smaller preference values rank ahead of larger ones. LP target names must not use DNS name compression. Preserve the original owner name, TTL and preference when collecting records.

First inspect the existing UnknownResource parser: it may already be sufficient to prototype queries for numeric RR types without modifying the codec. For a clean typed implementation, add TypeNID, TypeL32, TypeL64 and TypeLP constants and corresponding names; add resource bodies using the existing AAAA/MX implementations as patterns. Implement pack/unpack, parser methods, builder methods and resource dispatch. For LP enforce uncompressed names on encoding and decoding; validate the RDATA boundary independently of the DNS message boundary. Reject malformed lengths and truncated names. Do not change the handling of other unknown record types.

```go
// Illustrative proposed types, not an existing API.
type NIDResource struct { Preference uint16; NodeID [8]byte }
type L32Resource struct { Preference uint16; Locator [4]byte }
type L64Resource struct { Preference uint16; Locator [8]byte }
type LPResource struct { Preference uint16; FQDN Name }
```

Run `go test ./dns/dnsmessage` in x/net. Add round-trip tests, independent wire fixtures, malformed length cases, multiple records, LP compression rejection, and fuzz coverage. Example NID RDATA for preference 10 and ID 0014:4fff:ff20:ee64: `00 0a 00 14 4f ff ff 20 ee 64`.

For local integration, copy only the changed codec files into Go's vendored directory and rebuild. Keep this temporary vendor patch separate from the x/net commit. For upstream submission, land x/net changes first and coordinate a normal vendor update rather than permanently maintaining two implementations.

## 5. Phase B — native resolver API

Add an experimental method in `src/net/lookup.go`, with implementation in a new `src/net/lookup_ilnp.go` (and platform-specific files or stubs as required). Proposed API, not an existing Go feature:

```go
type ILNPRecordSet struct {
    NIDs []ILNPNID
    L64s []ILNPL64
    L32s []ILNPL32
    LPs  []ILNPLP
}
// Define the four record structs with typed values, owner, TTL and preference.
func (r *Resolver) LookupILNP(ctx context.Context, host string) (ILNPRecordSet, error)
```

For an initial Linux-only implementation use the native resolver's existing lookup/exchange machinery rather than writing a second DNS transport. Inspect `lookup`, `tryOneName`, `exchange`, and parser cursor behavior; helpers that select an answer type may skip records needed from other sections. Reuse resolver configuration, search domains, CNAME handling, deadlines, cancellation, UDP/TCP fallback and DNS error mapping. Ensure all queries for one logical host use the same canonical owner; do not accidentally combine records from different search suffixes.

1. Explicitly query NID and L64; optionally query L32 and LP. Parallelize only with bounded concurrency and shared context.
2. Follow LP to retrieve locator records for the referenced network, preserving the LP and locator preferences separately. Bound indirection and detect cycles; avoid arbitrary recursive chasing.
3. Treat missing optional records differently from transport failures and malformed responses. Return a useful error for incomplete ILNPv6 candidates; keep partial record semantics documented.
4. ~~In a subsequent patch, consume relevant additional-section records returned with AAAA responses, as described by RFC 6740/6742.~~ **Decided: not implemented.** RFC 6740 §8 and RFC 6742 §1.2 disagree about whether AAAA replies carry these records, and the resolver follows RFC 6742: an NID query is the only test for ILNP support. See the [conflict analysis](ilnp-dns-additional-section-conflict.md). Additional records in NID replies are used, as RFC 6742 §2.1.4 allows. Do not trust unrelated additional-section data or assume the AD bit alone authenticates an arbitrary response.
5. Keep ordinary LookupIP, LookupIPAddr, LookupNetIP and LookupHost unchanged. Do not expose synthesized addresses as ordinary AAAA records.

Use `net.Resolver{PreferGo: true}` and `GODEBUG=netdns=go+2` for the experiment. The latter selects/logs the Go resolver for ordinary lookups; your new API must explicitly use the native implementation or return an unsupported error. cgo getaddrinfo cannot be assumed to expose arbitrary DNS RR metadata. A custom Resolver.Dial can direct tests to a local DNS server.

## 6. Phase C — test DNS without ILNP kernel

Use an isolated authoritative DNS server supporting RFC 3597 generic records or native ILNP syntax. Example zone fragment (documentation-only addresses):

```dns
$ORIGIN ilnp.test.
node 60 IN TYPE104 \# 10 000a00144fffff20ee64
node 60 IN TYPE106 \# 10 000a20010db811401000
node 60 IN TYPE106 \# 10 001420010db821402000
node 60 IN AAAA 2001:db8:1140:1000:14:4fff:ff20:ee64
mobile 60 IN TYPE104 \# 10 000a00144fffff20ee64
mobile 60 IN TYPE107 \# 18 000a047369746504696c6e70047465737400
site 60 IN TYPE106 \# 10 000a20010db881408000
```

The LP wire name `site.ilnp.test.` is 16 bytes including the root terminator; with preference the RDATA is 18 bytes. The generic record length is therefore 18. The example AAAA is only a conventional IPv6 test fixture; it is not proof of ILNP support.

```sh
dig @127.0.0.1 -p 5353 node.ilnp.test. TYPE104
dig @127.0.0.1 -p 5353 node.ilnp.test. TYPE106
dig @127.0.0.1 -p 5353 mobile.ilnp.test. TYPE107
```

Configure your test DNS server on port 5353 first. Unit tests should use the standard library's fake DNS server pattern, not public DNS. Cover explicit queries, additional data, missing records, CNAMEs, LP, preferences, truncation/TCP retry, timeout, cancellation, NXDOMAIN vs NODATA, unrelated owners and concurrent lookups. Verify ordinary A/AAAA results remain unchanged.

## 7. Phase D — connection integration (kernel dependent)

See the [four-link handover test design](ilnp-handover-test.md) and the
[Linux port design](linux-ilnp-port.md) for the reference implementation,
proposed socket interface and Nix VM tests.

Before editing socket code, demonstrate a working ILNP connection with the reference implementation's C application. Establish whether it uses ordinary AF_INET6 sockets, a socket option, special address semantics, or another API. Determine whether libc already performs ILNP selection. If ordinary sockets suffice with kernel support, Go may need only resolver and selection changes; otherwise add Linux-specific socket setup based on the documented ABI. Never invent constants or assume a concatenated address activates ILNP.

For ILNPv6, the preferred locator and identifier can be assembled into a 128-bit I-LV:

```go
func ilv(locator, nid [8]byte) [16]byte {
    var v [16]byte
    copy(v[:8], locator[:])
    copy(v[8:], nid[:])
    return v
}
```

For the fixture above this yields `2001:db8:1140:1000:14:4fff:ff20:ee64`. Keep the two components separately in resolver and candidate state. The kernel must implement the appropriate ILNP transport semantics, nonce handling, locator updates and routing. L32 is a separate ILNPv4 task, not an IPv6 concatenation.

Prototype an explicit opt-in dial helper (e.g. `DialILNPContext`) before modifying normal DialContext. Use the RFC preferences, preserve the original hostname for TLS and HTTP, and apply a shared deadline across candidate attempts. Make fallback to ordinary IP an explicit policy; strict mode must not silently downgrade. Once proven, consider a Dialer option and transparent integration with net/http via Transport.DialContext. Investigate listener and accepted socket semantics as a separate task.

Test two ILNP-capable Linux VMs, two locators per endpoint, and a local DNS server. Compare with ordinary IPv6. Establish a long-lived TCP stream, change one locator using the reference implementation's supported mechanism, and verify application data continues on the same connection without reconnecting. Capture packets with tcpdump/Wireshark to verify actual ILNP signaling, not merely IPv6 reachability. Repeat with UDP if supported. Test TLS hostname verification and ordinary fallback.

## 8. Build and regression workflow

```sh
cd ~/src/ilnp-go/go/src
./make.bash
cd ..
export GOTOOLCHAIN=local
./bin/go test net -run 'ILNP|DNS' -count=1
./bin/go test net net/http crypto/tls
./bin/go test -race net
./bin/go vet net
# Full Go validation when ready:
cd src
./all.bash
```

Race tests require a supported platform and C toolchain. Use the patched Go binary to compile example applications. A normal application module replace directive cannot replace Go's standard-library net package or its vendored DNS codec.

## 9. Proposed upstream sequence

- Patch 1: x/net DNS record support and wire-format tests (or demonstrate why UnknownResource suffices).
- Patch 2: Go vendor integration and internal resolver tests.
- Patch 3: Experimental resolver API, after discussing API scope with Go maintainers.
- Patch 4: Linux ILNP dial integration after kernel ABI verification.
- Patch 5: Integration tests and documentation; consider broader platform support only after proof of concept.

Read [Go contribution guide](https://go.dev/doc/contribute) and [proposal process](https://github.com/golang/proposal). Open a discussion before proposing public API additions. An external module may be the best first demonstration; the standard library need not acquire a new API just to validate the protocol. Existing applications could also use an external dial helper without rebuilding Go if the kernel API permits it.

## 10. Definition of done and limitations

DNS milestone: all four RR types decode correctly, native resolver returns owner-scoped data, LP works, existing DNS behavior is unchanged. Networking milestone: packet capture confirms ILNP and a locator change does not break a long-lived session. Upstream milestone: maintainers agree on API and platform support.

This is a design and implementation guide, not a compiled patch. The current reference kernel ABI, exact Go checkout and identity of the IETF contact have not been verified. Linux-first, ILNPv6-first and opt-in behavior are proposed engineering choices, not requirements imposed by the RFCs. Review the current application draft with its authors before finalizing the socket design.
