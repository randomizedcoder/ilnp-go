# Linux ILNPv6 implementation plan

**Completed 25 December 2026 UTC.** All 43 tasks across 12 phases are
complete for the experimental one-client port. [Run V02](linux-ilnp-implementation-status.md#final-acceptance)
passed all nine L11 checks with the first eight patches of the
[series](../upstream/patches/linux/README.md). The
[testing tracker](linux-ilnp-testing-implementation-status.md) records the
later patches and tests.

**Acceptance criterion** — One Go client dials once, one server accepts once, and fresh
data crosses each new IPv6 prefix on the original TCP sockets, both before
and after the previous path disappears. Verify this on the packaged Linux
v7.4 port in [L11](#l11-final-integration-tests).

Use the [port design](linux-ilnp-port.md) for kernel call sites and the
[handover design](ilnp-handover-test.md) for the topology and packet evidence.
The task descriptions below define the acceptance criteria. Keep task IDs
stable and record changes, reruns and evidence in the
[implementation tracker](linux-ilnp-implementation-status.md#progress).

## Working across repositories

- **Linux** development used the [`ilnp/v7.4` branch](https://github.com/randomizedcoder/linux/tree/ilnp/v7.4)
  of `randomizedcoder/linux`.
  The [exported series](../upstream/patches/linux/README.md) includes the
  kernel code, KUnit tests and C networking selftest.
  Start each commit subject with the affected subsystem. Include task IDs in
  the accompanying review description.
- **ilnp-go** owns the pins, exported patches, Nix builds, VM runner, Go
  probes, trace verifier and progress record. Link the corresponding Linux
  commits in each packaging PR. Use the existing [upstream workflow](../upstream/README.md)
  as a model for exporting commits.
- Review a phase as one series, with separate buildable commits for the
  tasks below. Split cross-repo work into a Linux series and an ilnp-go PR.
  Run the phase checks on the exact revisions under review. During development
  test temporary exports through the same Nix builder used for L09.
- Limit this port to opt-in unicast TCP over IPv6, with a mobile client and
  fixed server. Keep ordinary IPv6 working in the same namespace. Defer
  ILNP UDP, ILNPv4, moving both peers, load sharing and public Go API changes.

## Dependencies

```text
L00 ─┬─ L01 ─┬─ L02 ───────────────────────────────┐
     │       │                                     │
     ├─ L03 ─┼─ L05 ─ L06 ─ L07 ─┬─ L08 ─ L09 ─────┼─ L11
     └─ L04 ─┘                   └─ L10 ───────────┘
```

L01, L03 and L04 can proceed in parallel. L05 needs all three. L02 can run
alongside kernel development. Start the Go work once C proves the ABI in
L07. L11 requires the historical report, the reviewed package and the Go
probe. The phase prerequisites below specify the handoffs.

## L00 Baselines

**ilnp-go and Linux · start here.** Freeze the [source inventory](linux-ilnp-port.md#baselines-and-source-inspection)
before adapting code.

- **L00-T01** Check for newer work from the ILNP project. Record the
  outcome and create the Linux development branch at v7.4
  (`87b69755cfd30f028f8f8822a7f1ea88036f7d88`). Keep this base through L11.
- **L00-T02** Extend [pins.json](../upstream/pins.json) with immutable
  revisions or release URLs and verified source hashes for v7.4, vanilla
  4.9.52, the reference kernel and patched glibc inputs. Keep the existing
  Go and x/net checkout behavior intact.
- **L00-T03** Repeat the design's two archive diffs from the pinned
  inputs. Map the 28 networking files to port, replace or defer. Record
  authorship and notices for adapted code.

**Check.** Compare `git rev-parse HEAD` in the new Linux branch with the pin.
Fetch the inputs from a clean checkout and retain the hashes and diff
inventory. Resolve any unexplained delta before importing code.

## L01 Stock test lab

**ilnp-go · needs L00.** Establish the negative control before testing mobility.

- **L01-T01** Build stock x86_64 Linux with `pkgs.buildLinux` in
  `nix/kernel/ilnp.nix`. Accept an ordered development patch list, empty
  for stock. Build role initramfs images with `pkgs.makeInitrd`. Boot the namespace smoke
  test with five veth pairs. Verify setup and cleanup on partial failure.
- **L01-T02** Implement the [three-guest layout](ilnp-handover-test.md#topology)
  under `nix/microvms/`. Generate paired QEMU Unix sockets, NICs, routes,
  tokens and router advertisements from one link table. Keep the router
  stock and the serial control channel independent of the five data links.
- **L01-T03** Package the runner with `pkgs.writeShellApplication` and
  expose it through [the Nix aggregator](../nix/default.nix). Add capture
  readiness, monotonic deadlines, per-run artifacts, failure reporting and
  cleanup. Implement the ordinary TCP echo and separate reachability probe.

**Check.** Run the `--mode ipv6` command in L11. In fresh guests,
prove connectivity through all four links, then verify the bound link-0
stream fails after the cut while a new link-1 connection succeeds.
Interrupt setup once and check that owned guests and sockets are gone.

## L02 Historical experiment

**ilnp-go · needs L01.** Isolate the original environment from the new port.

**Outcome.** The historical client panicked during address configuration
in both the ping and TCP attempts. The [reproduction report](../nix/README.md#reference-experiment)
completes L02. Cross-version interoperability remains unverified.

- **L02-T01** Pin a compatible toolchain and build separate 4.9.52
  endpoint guests with the reference kernel and patched glibc 2.24. Use
  each initial network namespace and the reference hosts configuration.
- **L02-T02** Follow the [reference run order](ilnp-handover-test.md#run-order).
  Attempt the documented ping handover, then run C TCP with
  `getaddrinfo` through 0 → 1. Save the effective settings and captures.
- **L02-T03** Compare observed updates, nonces and checksums with the
  [wire criteria](linux-ilnp-port.md#wire-compatibility-needs-an-independent-test).
  Record any mismatch and the first failing step, including build failures.

**Check.** Run `--mode reference` and attach a reproducible report. A
documented failed reproduction completes the investigation. Keep the actual
test result failed and historical interoperability unverified. Never use
historical bytes as the sole expected output for the port.

## L03 Namespace and session state

**Linux · needs L00.** Establish ownership before wiring in TCP.

- **L03-T01** Add a default-off IPv6 Kconfig option and Makefile entries.
  Register per-network-namespace state, limits and counters in `net/ipv6/`.
  Unwind partially initialized state on failure.
- **L03-T02** Implement the [ILNP communication cache](rfc/rfc6741.txt#L679)
  with local identity, peer NID and directional nonce lookup, established
  I-LV lookup, provisional sessions, expiry and per-flow references.
- **L03-T03** Publish locator snapshots with RCU, serialize updates per
  session and recheck generations after route work. On teardown unpublish
  indexes, cancel timers and drain work before freeing references.

**Check.** Build the same kernel with the option off and on. Run KUnit for
duplicate keys, bounded pending state, expiry, last-reference release and
identical identities in two namespaces. Verify no cross-namespace lookup.

## L04 Wire helpers and independent fixtures

**Linux and ilnp-go · needs L00.** Agree on bytes independently of the prototype.

- **L04-T01** Implement the [Nonce option](rfc/rfc6744.txt#L237) in IPv6
  Destination Options. Parse `0x8b` once, validate both 4- and 12-byte
  values and check metadata lifetime through `tcp_v6_fill_cb`.
- **L04-T02** Encode and decode [Locator Updates](rfc/rfc6743.txt#L243)
  and acknowledgements. Apply the [operation correction](rfc/README.md).
  Validate count, length, network byte order and 64/16/16-bit entries.
- **L04-T03** Implement [checksum helpers](rfc/rfc6741.txt#L642) using
  zero locator halves for ILNP TCP and full addresses for ICMPv6. Preserve
  live addresses. Build hand-calculated fixtures and an independent
  userspace decoder in ilnp-go for later router captures.

**Check.** Run KUnit and the userspace fixture tests against the same
expected bytes. Include one- and two-entry messages (20 and 32 ICMPv6
bytes), both nonce lengths, truncated options, zero count, inconsistent
lengths and bad checksums. Reject invalid input before changing state.

## L05 Strict sockets and one-link TCP

**Linux · needs L01, L03 and L04.** Establish a working C contract first.

- **L05-T01** Implement the [socket contract](linux-ilnp-port.md#application-contract)
  in `ipv6_sockglue.c`. Opt in before connect or listen on fresh IPv6-only
  TCP sockets. Query negotiated mode and current locators without exposing
  nonces. Document the tested UAPI layout and errors with the selftest.
- **L05-T02** Set mode before SYN, validate incoming traffic before
  committing session state, and transfer ownership through the request
  socket to the child in `tcp_ipv6.c`. Cover SYN-ACK, retransmits, standalone
  replies and both checksum directions. Account once for 8 or 16 bytes of
  extension headers in MSS calculations.
- **L05-T03** Add a strict C client and echo server under
  `tools/testing/selftests/net/`. Query both endpoints. Test unsupported
  sockets, late opt-in, an ordinary peer and ordinary TCP/UDP in parallel.

**Check.** Run on link 0 with offloads, Fast Open, SYN cookies and reuseport
disabled in the lab. Compare captures with L04 for both nonce lengths and
MSS boundaries. Strict negotiation must fail closed. Exercise ordinary
established data without a nonce against existing session state.

## L06 Stable flow identity and routing

**Linux · needs L05.** Separate the original socket tuple from wire addresses.

- **L06-T01** Map session, direction and ports to the original tuple.
  Validate established lookup and early demultiplexing against the session,
  namespace and interface. Reject ambiguous mappings. Preserve ordinary
  IPv6 lookup and stable `getsockname` and `getpeername` results.
- **L06-T02** Use a consistent path snapshot in `inet6_csk_xmit` and
  `inet6_sk_rebuild_header`. Invalidate stale destinations, rebuild
  `flowi6`, re-evaluate path MTU and check final addresses at `ip6_xmit`.
- **L06-T03** Extend tests through retransmission, FIN, RST, TIME_WAIT,
  port reuse and device constraints. Exercise a path generation change and
  MTU decrease with controlled test snapshots.

**Check.** Run KUnit with two locator snapshots and two flows sharing one
session. Verify the original socket is found after changing the locator,
old routes are discarded and stale generations cannot overwrite new ones.
Rerun L05. Live movement follows in L07.

## L07 Live C handover

**Linux and ilnp-go · needs L06.** Demonstrate movement on real interfaces.

- **L07-T01** Queue address and device changes from `addrconf.c` with
  namespace, interface index and generation. Require the same NID, a
  preferred address, completed duplicate address detection and a usable
  route. Prefer the newly eligible link in the lab.
- **L07-T02** Send the complete locator set and process validated
  replacements in the ICMPv6 path. Allow one pending update per session,
  coalesce changes, acknowledge duplicates and bound retries. Switch only
  on a matching acknowledgement. Withdraw the old locator after the cut.
- **L07-T03** Drive the C selftest through 0 → 1 using the
  [handover sequence](ilnp-handover-test.md#how-to-drive-the-test). Repeat
  with two flows to the same peer and concurrent ordinary IPv6 traffic.
  Have the runner request unique markers over serial and log each endpoint's
  `SO_COOKIE`, addresses and queried locators at each transition.

**Check.** Match the socket query to router captures and fresh echoes
on link 1 before and after cutting link 0. Check withdrawal and its
acknowledgement. Withhold acknowledgements in a separate run and require a
reported timeout with the old path still usable. Test data arriving before
its update per [RFC 6744](rfc/rfc6744.txt#L361).

## L08 Concurrency and regression tests

**Linux · needs L07.** Exercise failure paths before freezing the series.

- **L08-T01** Repeat namespace creation and destruction with overlapping
  identities. Delete and reuse an interface during retry. Close both peers
  while work and timers are pending.
- **L08-T02** Exercise delayed, duplicate and mismatched acknowledgements,
  rapid address churn, locator expiry and return to an earlier prefix.
  Verify the final locator set and path on every flow.
- **L08-T03** Repeat kernel tests and C handover under lockdep and
  separate KASAN and KCSAN builds. Run ordinary TCP and UDP regressions
  with ILNP disabled and enabled. Keep unverified offloads disabled.

**Check.** Record builds, repetition counts, TAP results and kernel logs.
Fail on leaks observed during teardown, races, lock warnings, crashes,
cross-namespace delivery or ordinary IPv6 regressions. Rerun affected cases
after fixes.

## L09 Reproducible patch series

**ilnp-go · needs L08.** Package exactly the reviewed Linux commits.

- **L09-T01** Use `git format-patch` over the pinned base through the
  reviewed tip. Store ordered patches and a series file under
  `upstream/patches/linux/`. Record commit mapping and patch hashes.
- **L09-T02** Extend the L01 builder for the [kernel builds](ilnp-handover-test.md#nix-implementation-plan)
  in `nix/kernel/ilnp.nix`. Apply the series with zero fuzz. Fail on missing
  patches, hash mismatches or rejects. Build stock, patched-disabled and
  patched-enabled variants with the same unrelated settings.
- **L09-T03** Build from a clean ilnp-go checkout without sibling
  sources. Compare the applied source tree with the reviewed tip, diff
  effective configs and boot all three variants. Preserve the manifests.

**Check.** Verify patch order and hashes, inspect config differences and
rerun the stock control and L07 C test on the packaged builds. Keep the
debug builds separate from the final acceptance kernels.

## L10 Go probe and trace verification

**ilnp-go · needs L07 and the L04 decoder.** Keep the ABI private to the probe.

- **L10-T01** Build Linux-only client and server roles in `cmd/ilnp-probe/`.
  Set strict mode via `net.Dialer.ControlContext` and `net.ListenConfig.Control`
  using the C-tested ABI. Resolve `node.ilnp.test.` once with the [Knot
  fixture](../testdata/zones/ilnp.test.zone). Dial only the preference-10
  numeric candidate over `tcp6`. Disable MPTCP, AAAA fallback and redial.
- **L10-T02** Close the listener after one accept. Log socket cookies,
  mode, locators and lifecycle events. Send numbered frames every 100 ms,
  verify exact echoes and generate fresh markers on serial command.
- **L10-T03** Reassemble TCP sequence ranges across locator changes on
  router access ports and `rs`. Match marker bytes, NIDs, ports, nonces,
  updates and checksums. Package the verifier and probe in `nix/binaries.nix`.
- **L10-T04** Connect the shared runner to the manual flake app and a
  separate KVM derivation with `requiredSystemFeatures = [ "kvm" ]`.
  Keep ordinary `nix flake check path:.` independent of KVM.

**Check.** Run Go unit tests for a valid trace with retransmission, a
reconnect, stale marker, absent update, silent downgrade and capture loss.
Only the valid trace passes. Run a strict one-link Go echo in the VMs and
compare the queried mode and locators with the independent trace.

## L11 Final integration tests

**ilnp-go · needs L02, L09 and L10.** Run on a clean checkout with KVM.
Use fresh guests per scenario and a stock router. Keep the historical
report separate. Run the [packaged targets](../nix/README.md#linux-handover-lab)
from the ilnp-go root.

```sh
nix flake check path:.
nix run path:.#test-handover-vm -- --mode ipv6
nix run path:.#test-handover-vm -- --mode ilnp
nix build path:.#test-handover-kvm -L --keep-failed
```

The IPv6 mode runs T01. The ILNP mode runs T02–T09. The KVM build runs
T01–T09 through the same runner and saves evidence in `$out`. Run the
[L02 comparison](#l02-historical-experiment) separately and record its
result even if it fails. Require a fresh candidate run or matching evidence
for the exact inputs when Nix returns a cached result.

- **L11-T01** Stock control. Bind the stream to link 0. Cut it without
  waiting for ILNP. Require an error or missed post-cut echo while a fresh
  probe on another port succeeds via link 1. Check links 2 and 3 too.
- **L11-T02** Patched-disabled control. Require strict opt-in to fail
  and ordinary IPv6 TCP and UDP to work.
- **L11-T03** Enabled single link. Verify strict negotiation on both Go
  endpoints and ten intact echoes on link 0.
- **L11-T04** C handover. Repeat 0 → 1 on the packaged enabled kernel
  with the original connection and fresh markers on either side of the cut.
- **L11-T05** Go handover. Run 0 → 1 → 2 → 3 without reconnecting.
  Apply the transition checks below on every move.
- **L11-T06** Locator reuse. In a separate run continue through 3 → 0
  after acknowledged withdrawal and a 61 s wait for the original 60 s
  locator lifetime to elapse. Verify the returning path with new markers
  and a matching update.
- **L11-T07** Multiple flows. Repeat L07 with two concurrent streams
  sharing one session. Both must move, retain their own identities and
  return their own payloads.
- **L11-T08** Ordinary IPv6 regression. During movement verify ordinary
  TCP and UDP between the router and server on the fixed segment in the
  server's ILNP namespace. Check fresh client traffic over each new link.
  Keep the bound negative control separate.
- **L11-T09** Independent wire verdict. Check all strict runs against
  [the evidence requirements](ilnp-handover-test.md#what-counts-as-a-pass).
  Correlate each flow's original TCP sequence spaces with both directions
  of traffic. Verify nonce options, TCP and ICMPv6 checksums, complete
  locator sets, acknowledgements and withdrawals.

### Transition checks

1. Raise the next link with capture armed before router advertisements.
   Confirm the new /64, stable NID, completed address checks and return route.
2. Observe the update and matching acknowledgement. Require a newly issued
   marker and its echo on the new access link and `rs` while both links
   are up. On timeout stop here and preserve the overlap for diagnosis.
3. Disable the old link at both ends and remove its return route. Confirm
   the old /64 is unreachable. Only then issue a different marker.
4. Require that echo plus nine further echoes on the new link. Verify stable
   NIDs, ports and per-endpoint socket cookies, continuous frame numbers,
   unchanged application socket addresses and updated queried locators.
   Require one dial and one accept per stream and no new handshake.

Use the [test budgets](ilnp-handover-test.md#how-to-drive-the-test) of 30 s
per transition, 5 s maximum echo gap and 3 min after boot per run. Configure
the reuse fixture so expiry fits this budget. Record switch times and
maximum gaps. Treat missing proof, dropped captures, fallback, unexpected
EOF, crashes and timeouts as failures. TCP retransmissions are allowed.

**Completion rule.** Link the exact kernel base and tip, series hashes,
effective configs, ilnp-go revision, logs, pcaps and JSON verdicts in the
[status record](linux-ilnp-implementation-status.md#final-acceptance).
All nine cases must pass on the same candidate and L00–L10 must be complete.
Reopen affected tasks and rerun L11 after changing the candidate. This
establishes port-to-port operation within the tested profile. Report
historical interoperability separately.
