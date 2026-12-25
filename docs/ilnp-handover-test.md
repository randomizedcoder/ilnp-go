# Keeping one TCP connection alive across four ILNPv6 links

**Phase D test design.** The client dials once on link 0. While it sends
numbered requests and receives echoes, move it through links 1, 2 and 3.
At each step, prove that data has moved **before** cutting the old link, then
prove that **new** data gets through after the cut. The server accepts once.

The [Go engineering plan](go-ilnp-development.md#7-phase-d--connection-integration-kernel-dependent)
covers socket integration. See the [lab commands](../nix/README.md#linux-handover-lab)
and [tested builds](linux-ilnp-implementation-status.md#candidate-builds)
to run this design or check the evidence.

## Which Linux kernel to use

The St Andrews [public release](https://github.com/ilnp/ilnp-public-1) contains
a complete Linux 4.9.52 tree. Its [change summary][changes] includes TCP,
IPv6 address configuration, transport checksums and a new ILNP cache. Its
[configuration guide][configure] demonstrates switching interfaces during
`ping6`. The first experiment is to reproduce that handover and then test TCP.

| Build | Source to pin | Purpose |
|---|---|---|
| Reference | [ilnp-public-1 at 068701b8][kernel] and [ilnp-glibc-1 at c815f2d3][glibc] | Reproduce the prototype in isolated guests and save a trace |
| Control | [Linux v7.4 at 87b69755][base] | Validate all four paths and demonstrate loss of the original IPv6 stream |
| Port | Same v7.4 commit and config as the control, plus an ordered ILNP patch series | Run the strict Go handover test and ordinary IPv6 regressions |

### Why separate endpoint VMs

The [reference implementation][ilnp6] keeps global interface and cache state
and creates its Netlink socket in `init_net`. Give each endpoint its own
kernel and run it in that kernel's initial network namespace. Two namespaces
sharing that implementation could interfere with each other. Keep the router
on stock Linux so it sees ordinary IPv6 packets.

There is a second dependency. The [glibc 2.24 patch][glibc-patch] parses
special I-LVs in `/etc/hosts` and sends the peer mapping to the kernel over
Netlink. [Our Go binaries](../nix/lib/mkGoBinary.nix) use `CGO_ENABLED=0`.
A successful DNS lookup and a call to `net.Dial` alone cannot establish that
the kernel selected ILNP.

### Run order

1. Boot the reference tree with a compatible pinned toolchain and minimal
   userspace. Follow the [installation notes][install] for router advertisements
   (RAs) and the [configuration guide][configure] for privacy addresses and
   offloads. Verify the actual settings in each guest.
   Use the patched libc with a small C client calling `getaddrinfo` and
   a TCP echo server. Record startup, listener behaviour, locator selection
   and the packet exchange during 0 → 1. Keep the old libc confined to these
   guests. The [reference experiment](../nix/README.md#reference-experiment)
   uses the original binary packages and stops before the first exchange.
2. Follow the [Linux port design](linux-ilnp-port.md) to test a strict
   per-socket mode with C, then Go. Use the ordinary connect address to
   supply the initial peer I-LV. Verify the negotiated mode on both endpoints.
3. Run the IPv6 control and strict test in fresh guests. Compare their
   traces with the [wire compatibility checks](linux-ilnp-port.md#wire-compatibility-needs-an-independent-test)
   before treating the historical run as an interoperability reference.

## Topology

```text
  client VM (C)             router VM (R)             server VM (S)
  Go dialer                 IPv6 forwarding           Go echo listener
     c0 ─── link 0 ─── r0 ┐
     c1 ─── link 1 ─── r1 ├──── rs ─── fixed ─── s0
     c2 ─── link 2 ─── r2 │
     c3 ─── link 3 ─── r3 ┘
```

Four direct links between the endpoints would require coordinating changes
at both ends. A fixed fifth link lets us change only the client locator and
observe every packet at one point, `rs`.

| Link | Prefix advertised by R | Initial state |
|---|---|---|
| 0 | `2001:db8:10:0::/64` | Up |
| 1 | `2001:db8:10:1::/64` | Down |
| 2 | `2001:db8:10:2::/64` | Down |
| 3 | `2001:db8:10:3::/64` | Down |
| Fixed | `2001:db8:1140:1000::/64` | Always up |

Use `::1` within each prefix for R. Give C one NID across all links, for
example `0014:4fff:ff20:ee65`. Ensure address configuration preserves it
across distinct NICs. If the reference kernel chooses a session NID, record
it at establishment and require it to stay constant. R advertises each
active prefix with `radvd` and routes each /64 only via its own interface.
Check source-specific routing during overlap. Disable forwarding on C and S.
Allow no NAT, tunnel, bridge between prefixes or alternate data interface.

For the Go ILNP test, run Knot on C's loopback using the [fixture zone][zone] and
[existing Knot template](../nix/scripts/knot.conf.in). Use an explicit
`resolver.Resolver` as in the [DNS integration test][dns]. Resolve
`node.ilnp.test.` once. Select the preference-10 candidate
`2001:db8:1140:1000:14:4fff:ff20:ee64` configured on S. Leave the second
locator unrouted. Set strict mode before connecting to the selected I-LV.
Disable AAAA fallback, MPTCP and redialing. The reference
C run uses the equivalent hosts entry. Neither run needs DNS during a move.

## How to drive the test

Use one Go probe binary with client and server roles. Close the listener
immediately after the first accept. Keep the same connected sockets until
the runner requests shutdown. Log each dial, accept, close and error. Record
each socket's Linux `SO_COOKIE` when supported and compare it locally at
each step. A file descriptor number alone can be reused.

Send a 64-byte frame every 100 ms with an increasing sequence number
and payload. Use unique 32-character markers to identify test phases.
Read complete frames, verify them on S and compare each echo byte for
byte on C. Never reset the sequence. Use a serial control
channel to request a fresh marker in the next frame and report its echo.
A marker created after a cut rules out counting bytes buffered before it.

Start full IPv6 captures on R's active interfaces before dialing. For each
new link, start capture before enabling RAs. Stream packet events to the
runner and retain the pcaps. Parse IPv6 extension headers so a Nonce option
cannot hide the TCP header. Wait for capture readiness, a listening event,
then ten good echoes on link 0. Run this sequence for each pair in order.

| Step | Action | Required observation before proceeding |
|---|---|---|
| Prepare | Raise the next pair, arm capture and enable RAs. Keep the old pair up. | The new address is usable, duplicate address detection has succeeded and R has a return route. |
| Move | Check events since Prepare began, as the first RA may trigger handover. Use the verified kernel preference mechanism if required. | Observe the new locator advertised and acknowledged, then a fresh marker and echo on the new link with the new prefix in both directions. |
| Cut | Disable the old pair at C and R, stop its RAs and remove the old return route. | Confirm the old path is down and the old /64 is unreachable from R. |
| Prove | Issue a new marker over serial after confirming the cut. | See that marker and nine further echoes on the new link with the same NIDs, ports and sockets. |

Run **0 → 1 → 2 → 3**. Add **3 → 0** as a separate reuse case after the
original locator has expired. The [prototype distinguishes aged and expired
locators][header]. Record time to switch and the longest gap between echoes.
Start with 30 seconds for each transition, 5 seconds maximum without an echo
and a 3-minute test deadline after boot. These are tunable test budgets.
Use monotonic deadlines and event waits. A timeout in Move fails the test
while both links are still up, preserving the state for diagnosis.

## What counts as a pass

Require all three kinds of evidence for the strict run.

- **Application.** One dial and one accept, unchanged socket cookies where
  available, ordered and intact frames through the final marker, no premature
  EOF or reset. TCP retransmissions are allowed.
- **Path.** Match marker bytes to reassembled TCP sequence ranges on R's
  access ports and `rs`. Use the [wire decoder](../ilnpv6/) to compare
  both NIDs and the changing L64 on the wire. Track the original TCP sequence
  spaces and ports across address changes. Reject any new handshake after
  establishment. Interface counters and `LocalAddr()` alone are insufficient.
- **Protocol.** Verify the [ILNP Nonce option][nonce] in both directions at
  setup and on the [Locator Update and acknowledgement][lu] for each move.
  Correlate the advertised locator and peer with the observed stream. Fail
  on missing evidence, capture drops or silent downgrade. Report prototype
  deviations separately from a strict pass.

**Negative control.** In a fresh stock-kernel run, bind ordinary TCP to C's
link-0 address and establish the same baseline. Bring up link 1 and cut link
0 without waiting for ILNP signaling. Require the old socket to error or
fail to echo a post-cut marker within the deadline. A separate probe on a
different port must simultaneously succeed via link 1. Check fresh connectivity
on each remaining link too. This distinguishes a broken lab from a connection
that cannot migrate. Report the control separately from ILNP success.

## Nix implementation plan

Follow the [flake](../flake.nix) and [aggregator](../nix/default.nix) split.
The x86_64 Linux VM app and the KVM build use the same runner.

```sh
nix run path:.#test-handover-vm -- --mode ipv6
nix run path:.#test-handover-vm -- --mode reference
nix run path:.#test-handover-vm -- --mode ilnp
nix build path:.#test-handover-kvm -L
```

| Implementation | Responsibility |
|---|---|
| [Kernel builder](../nix/kernel/ilnp.nix) and [patch checks](../nix/kernel/series.nix) | Build stock, patched-disabled and enabled kernels from the same [pin](../upstream/pins.json). Verify the [series](../upstream/patches/linux/README.md) and resulting files. |
| [Reference builder](../nix/kernel/reference.nix) | Extract the historical kernel and libc into a separate guest image. |
| [VM app](../nix/microvms/handover.nix) | Build initramfs images with `makeInitrd` and package the Python driver with `writeShellApplication`. |
| [Driver](../nix/microvms/runner.py) and [guest agent](../nix/microvms/guest.py) | Assign NICs, MACs and prefixes, run private QEMU links and drive each transition over serial. |
| [Go probe](../cmd/ilnp-probe/), [trace command](../cmd/ilnp-trace/) and [verifier](../internal/ilnpwire/) | Exercise strict sockets and verify the reassembled streams independently of the endpoints. |
| [KVM build](../nix/microvms/kvm.nix) | Require a KVM builder, compare configs and preserve the controls, packet traces and verdicts in one output. |

The launcher uses private QEMU Unix datagram sockets as in xtcp2. It
needs no TAP devices or host routing changes. Separate serial ports carry
commands and logs. QEMU filter-dump captures packets at each router NIC
from boot. The [lab instructions](../nix/README.md#strict-handover-and-replay)
cover the directory layout and replay.

For a fast first run, put C, R and S in separate namespaces inside **one
stock guest** with five veth pairs. Follow Linux's
`tools/testing/selftests/net/amt.sh` for namespace lifecycle and link setup.
Use gosrt's `nix/network/setup.nix` and `nix/testing/runner.nix` as models
for generating links and waiting for services. Reuse the IPv6 control in the
three-guest topology before running the reference and port. Only use the
single-guest layout for ILNP once namespace isolation has been demonstrated.

Trap exit and signals before setup. Collect addresses, routes, link state,
per-phase logs, serial consoles, kernel revisions/configs, patch hashes,
pcaps and a JSON verdict in a per-run directory. Stop and reap owned processes,
delete created namespaces and remove temporary sockets even on partial startup.
Fail on missing prerequisites, guest crashes, timeouts or missing final results.
Print the failing transition and artifact path. Preserve successful build
evidence in `$out` and use `--keep-failed` for failed Nix builds.

[changes]: https://github.com/ilnp/ilnp-public-1/blob/068701b8ac26164d38a82b3a5008027539722787/README-ilnp_code_change_summary
[configure]: https://github.com/ilnp/ilnp-public-1/blob/068701b8ac26164d38a82b3a5008027539722787/README-ilnp_configure
[install]: https://github.com/ilnp/ilnp-public-1/blob/068701b8ac26164d38a82b3a5008027539722787/README-ilnp_install
[kernel]: https://github.com/ilnp/ilnp-public-1/tree/068701b8ac26164d38a82b3a5008027539722787
[glibc]: https://github.com/ilnp/ilnp-glibc-1/tree/c815f2d3d77146b4a33cd6178a9008f4b1a14630
[glibc-patch]: https://github.com/ilnp/ilnp-glibc-1/blob/c815f2d3d77146b4a33cd6178a9008f4b1a14630/ilnp-glibc-1-patch_for_glibc2.24.patch
[ilnp6]: https://github.com/ilnp/ilnp-public-1/blob/068701b8ac26164d38a82b3a5008027539722787/net/ipv6/ilnp6.c#L1600
[header]: https://github.com/ilnp/ilnp-public-1/blob/068701b8ac26164d38a82b3a5008027539722787/include/net/ilnp6.h
[base]: https://github.com/torvalds/linux/commit/87b69755cfd30f028f8f8822a7f1ea88036f7d88
[zone]: ../testdata/zones/ilnp.test.zone
[dns]: ../resolver/integration_test.go
[nonce]: rfc/rfc6744.txt#L436
[lu]: rfc/rfc6743.txt#L243
