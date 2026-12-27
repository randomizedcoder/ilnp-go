# Experimental Linux 7.4 ILNPv6 TCP port

The [baseline](../../pins.json) is Linux
[87b69755cfd3](https://github.com/torvalds/linux/tree/87b69755cfd30f028f8f8822a7f1ea88036f7d88).
The last entry in [commits](commits) identifies the source tip of the port.
No sibling checkout is required to [run the tests](../../../nix/README.md#linux-handover-lab).

Read [series](series) in order. Patches 1–2 provide namespace and session
state, 3 adds wire helpers, 4 adds strict TCP and the C selftest, 5 maps
flows to their original sockets, 6 adds live locator changes and 7 handles
late segments on a previous path. Patch 8 separates delivery of early data
from selection of the reply path. Patch 9 moves the info query off
netfilter's option 80 and reports the peer's nonce size. Patch 10 adds
34 parameterized wire and identity checks to the KUnit suite. It changes
only `net/ipv6/ilnp_test.c`. Run the [T02 check](../../../nix/README.md#wire-and-identity-tests)
to exercise the suite on both endpoints of a C handover.
Patch 11 adds 28 socket cases to the C selftest and checks the exact
negotiated flag during migration. The [T03 check](../../../nix/README.md#socket-contract-tests)
runs each case in a fresh pair of namespaces and verifies the controls
on stock, disabled and enabled kernels.
Patch 12 shares the kernel's decision helpers with 71 KUnit cases for
locator selection, updates, data delivery and deadlines. The
[T04 check](../../../nix/README.md#locator-and-time-tests) uses the KUnit
build's publication logs to verify that the pending update clears after
each ACK. Production callers supply jiffies and emit no publication log.
Patch 13 adds 15 KUnit cases covering session capacity and recovery,
shared flows, concurrent path readers and stale publication. It changes
only `net/ipv6/ilnp_test.c`. The [T05 check](../../../nix/README.md#session-and-isolation-tests)
also exercises routing, namespace reuse and interrupted lab cleanup.

Patch 14 changes only the C selftest. It numbers every 64-byte record
and reports a running count and FNV-1a digest on both endpoints. The
[stream checks](../../../nix/README.md#stream-controls-and-replay)
compare those observations with the reassembled TCP bytes.

Patch 15 disables generic segmentation offload (GSO) when an application
opts into strict ILNP. TCP can still create software GSO packets when the
veth offloads are disabled. The ILNP transmit path needs individual TCP
segments for the identifier-based checksum. The
[TCP-006 test](../../../nix/README.md#tcp-and-mtu-tests) compares both
directions with ordinary IPv6 after a pause in receiver reads.

Patch 16 adds `close MARKER` to the C probe. The client checks the
last echo before sending FIN. Both programs require EOF and exit
successfully. Patch 17 reports the number of cached sessions, pending
negotiations and attached flows at Locator Update receipt on KUnit
builds. The [shared-session tests](../../../nix/README.md#tcp-and-mtu-tests)
compare these counts on both peers during overlap and withdrawal.

Patch 18 keeps the immediately previous local locator available for
nonce-authenticated data already in flight when a Locator Update ACK changes
the active path. It never selects that locator for replies and expires the
receive allowance after 60 seconds. The existing reordering KUnit case now
checks late delivery, absent nonce, wrong interface and expiry.

Patch 19 lets a packet with a valid session nonce reach path validation
when its local node identifier matches. A packet without a nonce still
requires the exact established local and peer addresses. This admits
the previous local locator only through patch 18's bounded checks.

Patch 20 resolves the old local address to its interface when the socket
was not bound to one. This keeps the late-packet allowance tied to the
actual previous link during the first move.

[series.nix](../../../nix/kernel/series.nix) checks each mail header against
the corresponding commit and each patch against [SHA256SUMS](SHA256SUMS).
The kernel and C selftest builders apply the series with zero fuzz and check
all modified source files against [files.sha256](files.sha256). To compare
with GNU Coreutils, Bash and a clean local checkout at the recorded Linux tip, run from this folder
with `LINUX` set to the absolute path of that checkout.

```sh
sha256sum --check SHA256SUMS
base=$(jq -r .linux.rev ../../pins.json)
test "$(git -C "$LINUX" rev-parse HEAD)" = "$(tail -1 commits)"
git -C "$LINUX" rev-list --reverse "$base"..HEAD | diff -u commits -
git -C "$LINUX" diff --name-only "$base"..HEAD | diff -u <(cut -c67- files.sha256) -
manifest=$PWD/files.sha256
(cd "$LINUX" && sha256sum --check "$manifest")
```

To extend the series, export each new commit with
`git format-patch -1 --full-index --no-signature --stdout <commit>` into
the next numbered patch. Append its filename and full commit ID to the two
lists. Refresh both manifests from the clean tip and repeat the [validation
procedure](../../../docs/linux-ilnp-implementation-plan.md#l11-final-integration-tests).

```sh
xargs sha256sum < series > SHA256SUMS
(cd "$LINUX" && git diff --name-only -z "$base"..HEAD | xargs -0 sha256sum) > files.sha256
```

## Socket contract

This is an experimental ABI for the lab. Enable `CONFIG_IPV6_ILNP` on
both endpoints. It defaults off. The C reference program lives at
`tools/testing/selftests/net/ilnp_tcp.c` in the applied source.

1. Create an IPv6 TCP socket and set `IPV6_V6ONLY`. Before connect or
   listen, set `IPV6_ILNP_STRICT` (79 at level `IPPROTO_IPV6`) to an
   `int` nonce size of 4 or 12 bytes. Both endpoints must opt in.
2. Query `IPV6_ILNP_INFO` (81) on the connected and accepted sockets.
   The 44-byte structure contains two native-endian unsigned 32-bit fields
   (`negotiated`, `nonce_size`), the current local and peer IPv6 addresses
   in network order, then a native-endian `peer_nonce_size`. Require
   `negotiated == 1`. `nonce_size` is the length this end sends and
   `peer_nonce_size` the length the peer sends: RFC 6744 lets each end
   choose 4 or 12, and the kernel accepts either. Nonce values stay
   private. The application-visible addresses and socket cookies
   stay fixed through handovers.
3. Expect `ENOPROTOOPT` with the feature disabled, `EOPNOTSUPP` for UDP,
   dual-stack, device-bound or reuseport sockets, `EINVAL` for an invalid
   nonce size or short query buffer and `EALREADY` for repeated or late
   opt-in. A plain listener cannot complete a strict connection.

The [status record](../../../docs/linux-ilnp-implementation-status.md)
defines the tested profile and remaining limits. These option numbers
are private to the experiment.
