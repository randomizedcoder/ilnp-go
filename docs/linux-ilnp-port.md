# Porting ILNPv6 TCP to Linux 7.4

Design proposal · 24 December 2026

The [implementation status](linux-ilnp-implementation-status.md) records
the results for this design. The [patch series and socket ABI](../upstream/patches/linux/README.md)
and [VM instructions](../nix/README.md#linux-handover-lab) describe the
current implementation.

**First milestone.** Run a C client and server on two patched Linux guests.
Move the client from one IPv6 /64 to another while a single TCP connection
keeps echoing new data. Capture enough packets to verify the protocol
independently. Then replace the C endpoints with Go and run the
[four-link handover test](ilnp-handover-test.md).

Start with unicast TCP over IPv6, one moving endpoint, a fixed server and
overlapping links. Keep ordinary IPv6 available in the same namespace.
Defer UDP, ILNPv4, simultaneous movement, load sharing, DNS updates and
transparent application support. These are limits of the first experiment.

## Baselines and source inspection

| Role | Revision | Use |
|---|---|---|
| Historical base | [Linux 4.9.52][old] | Isolate changes made by the research project |
| Reference kernel | [ilnp/ilnp-public-1 at 068701b8][ref] | Reproduce the published experiment with [patched glibc 2.24][libc] |
| Control and port base | [torvalds/linux v7.4 at 87b69755][linux] | Build matching stock and ILNP guests from the same release |

[Kernel.org](https://www.kernel.org/) listed v7.4 as mainline on the design
date. The inspection used the final release object, including for the line
links below. Keep this base fixed until the first handover passes. Ask the
ILNP project whether newer Linux work is available before maintaining a port.

The comparison of the two 4.9.52 archives found **26 modified and two new
files** under `include/` and `net/`, totalling 2,851 added and 68 removed
lines including comments. The new files are `include/net/ilnp6.h` and
`net/ipv6/ilnp6.c`. The top-level Makefile changes the release suffix and
name. Exclude packaging, call graphs and archive omissions from the port.

To reproduce the inventory with both source archives unpacked under
`base/` and `reference/`, run the following in their parent directory.
Git returns 1 for differences.

```sh
git diff --no-index --numstat base/include reference/include
git diff --no-index --numstat base/net reference/net
```

### What to carry forward

Paths in the middle column are relative to `net/ipv6/` unless qualified.
The table groups the 28 files by the decision each requires.

| Area | Files in the 4.9.52 delta | Decision for v7.4 |
|---|---|---|
| Lifecycle | `Makefile`, `af_inet6.c`, `ilnp6.c`, `include/net/ilnp6.h` | Split the [global cache, device and timer state][globals] into per-namespace objects. |
| Application interface | `include/uapi/linux/netlink.h`, `include/net/sock.h` | Replace implicit peer registration with explicit socket intent. |
| IPv6 options | `include/uapi/linux/in6.h`, `include/linux/skbuff.h`, `exthdrs.c`, `ip6_input.c`, `ip6_output.c` | Parse the Nonce option once. Carry only the metadata needed by upper layers. |
| TCP identity | `inet6_hashtables.c`, `tcp_ipv6.c` | Preserve ordinary socket lookup. Translate a validated ILNP flow to its original TCP tuple. |
| TCP checksum and size | `include/net/ip6_checksum.h`, `net/ipv4/tcp.c`, `net/ipv4/tcp_output.c` | Select checksum semantics before the SYN. Account for extension headers once. |
| Locator changes | `ndisc.c`, `addrconf.c`, `route.c`, `icmp.c`, `include/linux/icmpv6.h` | Use usable local addresses, explicit route selection and complete Locator Updates. |
| Other transports | `datagram.c`, `ip6_checksum.c`, `raw.c`, `udp.c` | Defer the datagram and raw socket changes. Test ordinary UDP throughout. |
| Diagnostics | `include/net/dst.h`, `net/core/dev.c`, `net/core/neighbour.c` | Omit the prototype's logging and formatting changes. |

## Application contract

The [old libc patch][libc] parses a special hosts entry and sends an I-LV
to the kernel. Its private Netlink protocol 22 now belongs to
[`NETLINK_SMC`][nl]. This repo [builds without cgo](../nix/lib/mkGoBinary.nix).
A DNS result should never change the mode of other sockets contacting that peer.

For the first port, prototype a **per-socket strict mode** in
[`ipv6_sockglue.c`][sockopt]. All names, error choices and ABI details here
are proposals. Allocate no public constants in Go until the kernel interface
has been tested with C.

1. Set the mode on a fresh IPv6-only TCP socket before connect or listen.
   The client supplies the selected peer I-LV in the normal connect address.
   This registers intent for that socket. The server binds the fixture I-LV
   and accepts only ILNP connections on that listener. Use a separate port
   for the ordinary listener.
2. Return a clear error for unavailable support, late mode changes and
   unsupported socket types. Fail a strict handshake if the peer does not
   negotiate ILNP. Never retry in classic mode on that connection.
3. Expose negotiated mode and current local and peer locators through a
   read-only socket query. Keep the original socket addresses stable for
   `getsockname` and `getpeername`. Compare the query with captures after
   every move. Do not export nonce values.
4. Exercise the same ABI from Linux-only Go code with
   `net.Dialer.ControlContext` and `net.ListenConfig.Control`. Pass one
   numeric candidate from [the resolver](../resolver/lookup.go) to `tcp6`.
   Keep the kernel interface experimental and internal to the probe initially.

This design needs no replacement libc or namespace-wide peer cache populated
by a resolver. Add a named Generic Netlink family only if later experiments
need administrative locator policy or event subscriptions.

## Separate network state from TCP state

The [ILNP communication cache (ILCC)](rfc/rfc6741.txt#L679) tracks the two
nodes. A TCP flow also has ports and a lifetime of its own. An ICMP Locator
Update carries no TCP ports, so one update must reach all flows using the
same ILNP session.

| Object | Contents and lifetime |
|---|---|
| Network namespace | Local NIDs, eligible addresses keyed by interface and prefix, session indexes, limits and counters. Created through [pernet operations][pernet]. |
| ILNP session | Local and peer NIDs, directional nonces, valid locator sets and expiry, active path, pending update, route generation and references from flows. |
| TCP flow | Session reference, ports, original address pair, device constraints and generation last used. Preserve identity through request socket, child, close and TIME_WAIT. |

Follow [RFC 6741 §5.4](rfc/rfc6741.txt#L847). Within the namespace and local
identity, index incoming nonce-bearing packets by peer NID and nonce. For
established traffic without a nonce use the peer's full I-LV. Check local
destination, current locator membership and socket constraints. A new SYN
or SYN-ACK has to establish the peer nonce before that index exists. Match it
against the opted-in listener or pending connect and retain provisional
state until the handshake completes.

Use reference-counted sessions and RCU-published locator snapshots. Serialize
updates per session. Take a snapshot before route lookup or socket work,
then recheck its generation before committing a result. Avoid acquiring a
socket lock under the session lock. Queue work from address notifications
with an interface index and generation. Revalidate against the owning
namespace before using a device, including after interface removal and reuse.

On shutdown stop new work, unpublish indexes, cancel retries and drain work
before freeing state. Use `timer_shutdown_sync` outside locks needed by the
callback. Keep active sessions alive independently of DNS TTL. Bound pending
handshakes and expire unused state per [RFC 6741 §5.2](rfc/rfc6741.txt#L791).

## Follow one connection through v7.4

### Establish and receive

1. **Before SYN.** [`tcp_v6_connect`][connect] selects a route and source,
   stores a destination and calls `inet6_hash_connect`. Check the local NID
   and establish mode before this path transmits. Start with a wildcard
   client bind and a specific server address. Reject incompatible explicit
   device bindings. Track the mode on the [request socket][request] and
   transfer the session reference to the [accepted child][child]. A copied
   listener pointer alone does not convey ownership.
2. **Before checksum.** Parse option `0x8b` in the [Destination Options
   parser][tlv]. Record its validated offset and length in IPv6 receive
   metadata. Verify the available control-block space and lifetime across
   `tcp_v6_fill_cb` before choosing storage. [`tcp_v6_rcv`][rx] calls
   `skb_checksum_init` before `__inet6_lookup_skb`. Select the pseudo-header
   using the option or existing ILCC state at that point. Defer state
   changes until checksum and session validation complete.
3. **Find the original socket.** [Linux hashes both full addresses][hash]
   and [checks both on lookup][match]. Maintain a per-namespace flow index
   from session, direction and TCP ports to the original address pair.
   For validated ILNP traffic pass that pair to established lookup and
   verify the result belongs to the session. Preserve normal interface,
   namespace and port checks. Reject ambiguous mappings. Never temporarily
   clear locator bits in packet headers or live socket addresses.
4. **Cover alternate paths.** [Early demultiplexing][early] can attach a
   socket before the normal TCP lookup. Validate any attached socket against
   the same flow. Exercise retransmitted SYNs, final ACK, FIN, RST, TIME_WAIT
   and port reuse. Disable TCP Fast Open, SYN cookies and reuseport in the
   first isolated lab. Require a separate design for each before wider use.

Send the Nonce option on every packet in the initial test profile. Support
both 4- and 12-byte nonces in each direction and test a peer omitting the
option on ordinary established data. Follow [RFC 6744 §§2–4](rfc/rfc6744.txt#L237)
when a packet from a new locator precedes its update. Do not treat a bare
matching NID as evidence of a move.

### Transmit and retransmit

Treat the original address pair as a stable socket lookup key. Build the
wire addresses separately from the selected L64s and the same NIDs.

- [`tcp_v6_send_check`][tx] lives in `net/ipv4/tcp_output.c`. Use temporary
  address copies with the upper halves zeroed for the TCP pseudo-header.
  Apply the same rule to [SYN-ACKs][synack], [standalone responses][response]
  and receive. Leave ICMPv6 checksums on the full addresses, as specified by
  [RFC 6741 §§4.2–4.3](rfc/rfc6741.txt#L642).
- [`inet6_csk_xmit`][route] can reuse a cached destination and restores the
  socket destination after a route lookup. [`inet6_sk_rebuild_header`][rebuild]
  also reconstructs the original addresses. Use the same path snapshot in
  both places. On generation change invalidate the cached route, rebuild
  `flowi6` with the selected addresses and output interface, preserve routing
  policy and recompute path MTU. Verify the final addresses at [`ip6_xmit`][xmit].
- Account for the Nonce header in `icsk_ext_hdr_len` on connect and accept.
  With no other options it costs 8 or 16 bytes. Test both sizes at the MSS
  boundary and after an MTU decrease. Begin with checksum and segmentation
  offloads disabled in the guests. Gate each offload on separate packet
  comparisons, including [GSO checksum preparation][gso] and GRO receive.

### Move from link 0 to link 1

The prototype [borrows a device identity][addr-old] and [decrements a global
route metric][metric]. In the lab, configure the same IPv6 interface token
on each client NIC before enabling advertisements. [v7.4 address
configuration][addr] already supports this for /64 prefixes. Confirm the
resulting addresses. An [address-add notification][notify] can precede
[duplicate address detection completion][dad].

| Event | Action | Evidence |
|---|---|---|
| Link 1 becomes usable | Require an assigned, preferred address with the expected NID, completed DAD and a working route. Keep link 0 active. | C has both L64s. Other sockets retain their route policy. |
| C announces the change | Send the full set with link 1 preferred. Keep one outstanding update per session and retry with a bounded timer. | S validates the update, replaces its peer set and acknowledges the same contents. |
| C receives the matching acknowledgement | Switch the preferred source and increment the route generation. Re-evaluate every associated flow. | Fresh TCP payload and its echo cross link 1 before link 0 goes down. |
| Link 0 disappears | Remove its locator, send the remaining set and verify acknowledgement. | Neither endpoint depends on the old route. A fresh application marker returns. |
| Update times out | Preserve the old path while valid. Report failure and record the pending set. | No reconnect, forced cut or success based on a route change alone. |

Coalesce further local changes while an update is pending. Re-acknowledge
duplicates idempotently. Match acknowledgements against the session and
outstanding payload. A local generation number cannot distinguish identical
wire messages. Test delayed updates and returning to a previous prefix before
claiming reliable repeated movement.

## Wire compatibility needs an independent test

The reference source and the Experimental RFCs differ in observable ways.
Check these predictions on the router before treating a captured reference
packet as a fixture.

| Item | Reference source | Port acceptance criterion |
|---|---|---|
| Update layout | [`struct lu_data`][layout] uses two 32-bit fields after the L64. [`send_lu`][send] emits one entry. | [RFC 6743 §2](rfc/rfc6743.txt#L243) gives 64+16+16 bits per entry. Decode network byte order and require a nonzero count. ICMP lengths for one and two entries are 20 and 32 bytes. |
| Update contents | The sender supplies a single locator and default preference and lifetime. | [§4](rfc/rfc6743.txt#L408) requires the full valid set and replacement at the receiver. Test addition and withdrawal. Check the [operation-field correction](rfc/README.md). |
| Checksum | [`send_lu`][send] clears the locator halves before computing its checksum. | Recompute the ICMPv6 checksum over the full pseudo-header at the router. Separately verify the identifier-only TCP checksum. |
| Nonce | [The prototype option][layout] has a 32-bit value. | Decode both lengths required by [RFC 6744 §2](rfc/rfc6744.txt#L237). Verify each direction separately. |

Use an independent userspace decoder and hand-checked byte fixtures. Compare
with captures from reference-to-reference and port-to-port runs. Record
cross-version interoperability as a separate result. If the historical
handover cannot be reproduced, record the failing step and trace with the
comparison. A port-to-port pass alone establishes no historical compatibility.

## Patch and validation plan

Use the [implementation plan](linux-ilnp-implementation-plan.md) for the
task breakdown and the [status tracker](linux-ilnp-implementation-status.md)
to record results. The plan runs stress tests before final packaging and
repeats the full handover suite on the packaged kernels.

Develop on a dedicated `ilnp/v7.4` branch of the existing
[Linux fork](https://github.com/randomizedcoder/linux). Keep the historical
source pinned for comparison. Preserve authorship and notices on adapted
code. Each series below should build and pass its own tests before the next.

| Order | Change | Required result |
|---|---|---|
| 0 | Pin sources and build stock guests. Reproduce the [reference setup][setup] with its libc, then run C TCP. | Record stock control, reference packet traces and any deviations. |
| 1 | Add a default-off IPv6 Kconfig switch, namespace lifecycle, ILCC and wire helpers. | KUnit covers encoding, lookup, expiry, duplicate updates and teardown. Build with the switch off and on. |
| 2 | Add strict socket mode, option parsing, checksums and handshake paths. | C echo on one link, both nonce lengths, no fallback. Plain TCP and UDP still work on the same host. |
| 3 | Add flow mapping, path selection and update handling. | One C stream survives 0 → 1. Repeat with two flows to the same peer and a concurrent ordinary IPv6 control. |
| 4 | Exercise the Linux ABI from Go and package the complete series. | Pass the [handover test](ilnp-handover-test.md) across four links with unchanged socket cookies and independent trace verification. |
| 5 | Stress namespace isolation and lifetime rules. | Repeated namespace creation and teardown, link deletion during retry, simultaneous close, and delayed acknowledgements pass under lockdep and separate KASAN and KCSAN builds. |

Place kernel tests in `tools/testing/selftests/net/` and unit tests beside
the kernel implementation. Keep Go-specific checks in this repo. Export
reviewed commits as ordered patches under `upstream/patches/linux/`.
Record the base revision and source hash in [the pins](../upstream/pins.json).
Use the [Nix VM plan](ilnp-handover-test.md#nix-implementation-plan) to build
a stock kernel, the patched kernel with ILNP disabled and the enabled build.
Keep all other config identical. Fail on patch rejects or fuzz. Save the
effective config, series hashes, kernel log, trace and verdict per run.

For the next release, update the base in a separate branch, review changes
to the call sites above and rerun the controls before moving the pin.
Keep the first working release available for comparison.

[old]: https://cdn.kernel.org/pub/linux/kernel/v4.x/linux-4.9.52.tar.xz
[ref]: https://github.com/ilnp/ilnp-public-1/tree/068701b8ac26164d38a82b3a5008027539722787
[libc]: https://github.com/ilnp/ilnp-glibc-1/blob/c815f2d3d77146b4a33cd6178a9008f4b1a14630/ilnp-glibc-1-patch_for_glibc2.24.patch
[linux]: https://github.com/torvalds/linux/commit/87b69755cfd30f028f8f8822a7f1ea88036f7d88
[globals]: https://github.com/ilnp/ilnp-public-1/blob/068701b8ac26164d38a82b3a5008027539722787/net/ipv6/ilnp6.c#L86-L127
[setup]: https://github.com/ilnp/ilnp-public-1/blob/068701b8ac26164d38a82b3a5008027539722787/README-ilnp_configure
[layout]: https://github.com/ilnp/ilnp-public-1/blob/068701b8ac26164d38a82b3a5008027539722787/include/net/ilnp6.h#L148-L195
[send]: https://github.com/ilnp/ilnp-public-1/blob/068701b8ac26164d38a82b3a5008027539722787/net/ipv6/ilnp6.c#L989-L1079
[addr-old]: https://github.com/ilnp/ilnp-public-1/blob/068701b8ac26164d38a82b3a5008027539722787/net/ipv6/addrconf.c#L2597-L2637
[metric]: https://github.com/ilnp/ilnp-public-1/blob/068701b8ac26164d38a82b3a5008027539722787/net/ipv6/route.c#L2456-L2466
[nl]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/include/uapi/linux/netlink.h#L31
[sockopt]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/net/ipv6/ipv6_sockglue.c#L376
[pernet]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/include/net/net_namespace.h#L468-L505
[connect]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/net/ipv6/tcp_ipv6.c#L291-L327
[request]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/net/ipv6/tcp_ipv6.c#L783-L804
[child]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/net/ipv6/tcp_ipv6.c#L1390-L1495
[tlv]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/net/ipv6/exthdrs.c#L114-L212
[rx]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/net/ipv6/tcp_ipv6.c#L1774-L1794
[hash]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/net/ipv6/inet6_hashtables.c#L34-L76
[match]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/include/net/inet6_hashtables.h#L172-L190
[early]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/net/ipv6/ip6_input.c#L49-L104
[tx]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/net/ipv4/tcp_output.c#L1575-L1578
[synack]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/net/ipv6/tcp_ipv6.c#L557-L601
[response]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/net/ipv6/tcp_ipv6.c#L952
[route]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/net/ipv6/inet6_connection_sock.c#L61-L125
[rebuild]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/net/ipv6/af_inet6.c#L796-L835
[xmit]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/net/ipv6/ip6_output.c#L291-L336
[gso]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/include/net/ip6_checksum.h#L65
[addr]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/net/ipv6/addrconf.c#L2937-L2956
[notify]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/net/ipv6/addrconf.c#L1209
[dad]: https://github.com/torvalds/linux/blob/87b69755cfd30f028f8f8822a7f1ea88036f7d88/net/ipv6/addrconf.c#L4371-L4384

## Baseline verification (L00)

On 2026-12-25 UTC the [public ILNP repositories](https://github.com/ilnp)
listed the Linux and libc projects above and a FreeBSD port. The Linux
master still pointed to the reference revision. Its separate
[Locator Update fix](https://github.com/ilnp/ilnp-public-1/commit/96efc6506e84b46d41a2998c14c9041470f6d800)
diverges by one commit each way and changes the two ILNP-specific files.
Keep master for reproduction and use the RFCs for the new wire format.
This check covers public sources only.

Run `nix build path:.#handover-baselines --no-link --print-out-paths`
to verify the five [pinned archives](../upstream/pins.json), repeat both
archive comparisons and check the exact [per-file counts](../upstream/linux-4.9.52.numstat)
against the classification above. The output includes the normalized
libc patch. GNU libc 2.24 already has the sixth hosts hunk's NO_DATA
result. The builder verifies that line before omitting that hunk and
applies the rest with zero fuzz.

The original ILNP kernel files credit Saleem Bhatti, Ryo Yanagida, Khawar
Shehzad and Ditchaphong Phoomikiattisak (2019, dual BSD/GPLv2). Retain
their notices on any adapted code. The libc patch README credits Ryo
Yanagida and Saleem N. Bhatti (2019). The archive comparison imports
no reference implementation into the modern kernel.
