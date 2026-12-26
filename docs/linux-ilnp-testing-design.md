# ILNPv6 TCP correctness and endurance test design

**Design for Linux 7.4 · proposed extensions to the four-link lab**

Can the same TCP sockets keep exchanging the right bytes when network changes
overlap, take longer than expected, or get cancelled? When a move cannot
complete, can we prove which path the endpoints kept and whether the next
move still works?

The [four-link design](ilnp-handover-test.md) and [V02 acceptance record](linux-ilnp-implementation-status.md#final-acceptance)
establish the baseline. Keep those nine checks unchanged. This document
specifies additional tests, their expected results and the changes needed
to run them. The **Coverage** column records the original inventory.
For current results use the implementation status below.

Use the [testing implementation plan](linux-ilnp-testing-implementation-plan.md)
for the individual inputs and assertions behind each template. Record changes,
results and findings in the [testing implementation status](linux-ilnp-testing-implementation-status.md).

The [case catalogue](#case-catalogue) contains **105 test templates in
17 families**. The baseline covers 37, partially covers 21 and leaves 47
new cases. Five additional [exploratory scenarios](#exploratory-scenarios)
record behavior outside the release criteria.

| To check | Start here |
|---|---|
| What a successful move must prove | [Transition rules](#transition-rules) |
| Option values, lengths, checksums and node identity | [Socket ABI](#socket-abi) and [wire format](#wire-format-and-identifiers) |
| Which locator wins and when a reply still counts | [Locators, updates and timing](#locators-updates-and-timing) |
| Capacity, cleanup and isolation | [Session ownership, routes and namespaces](#session-ownership-routes-and-namespaces) |
| Stream integrity under changing conditions | [TCP, MTU and shared sessions](#tcp-data-path-mtu-and-shared-sessions) and [mobility](#mobility-and-controlled-link-conditions) |
| False positives and regressions | [Ordinary IPv6, Go and evidence controls](#ordinary-ipv6-go-and-evidence-controls) |
| Repeatability over many moves | [Endurance](#endurance-and-repeated-transitions) and [scenario replay](#scenario-input-and-replay) |
| Implementation order and release criteria | [Implementing the tables](#implementing-the-tables) and [execution and acceptance](#execution-and-acceptance) |

## Scope and sources of truth

The release profile is opt-in unicast TCP over IPv6, one moving client,
one fixed server and overlapping access links. Both endpoints use the
[nine-patch Linux port](../upstream/patches/linux/README.md) at `e98b454b31b4`.
Source links below show the first eight patches. Apply the
[ABI and C selftest update](../upstream/patches/linux/0009.patch) on top.
Keep the router stock and confine link changes to private guests. Use
the same offload, Fast Open, syncookie and reuseport settings as the
[baseline](linux-ilnp-implementation-status.md#limitations-and-interoperability).

Use three distinct sources for expected results.

1. **Protocol.** Use the [offline RFC collection and operation correction](rfc/README.md),
   especially [checksums and cache semantics](rfc/rfc6741.txt#L642),
   [Locator Update layout](rfc/rfc6743.txt#L243), [complete set replacement](rfc/rfc6743.txt#L424)
   and [Nonce behavior](rfc/rfc6744.txt#L237). Use independent
   [wire fixtures](../ilnpv6/testdata/fixtures.txt) for byte comparisons.
2. **Port.** Pin the [socket contract](../upstream/patches/linux/README.md#socket-contract),
   [session and path implementation][kernel], [wire helpers][wire] and
   [ordered commits](../upstream/patches/linux/commits). Treat local limits,
   selection policy and private option numbers as versioned implementation choices.
3. **Lab.** Use the [runner](../nix/microvms/runner.py), endpoint logs and
   [independent trace verifier](../internal/ilnpwire/handover.go). Timing
   budgets and capture limits apply to the lab. Record an RFC disagreement
   explicitly before changing a test expectation.

### Where each test runs

| Layer | Fixture and responsibility | Evidence |
|---|---|---|
| KUnit | Extend [ilnp-cache][kunit] with isolated namespace, clock and path fixtures | Named TAP cases, return code, before/after state and reference counts |
| Go unit | [Codec](../ilnpv6/), [trace](../internal/ilnpwire/), [probe](../cmd/ilnp-probe/) and [dialer](../ilnpnet/) tables | Named subtests, golden bytes, typed errors and attempt logs |
| C socket contract | Extend [ilnp_tcp.c][c] on fresh sockets in the endpoint guest | errno, returned length, negotiated state, tuple and cookie |
| Namespace integration | Extend [stress.py](../nix/microvms/stress.py) inside one enabled guest | Route and interface snapshots, TCP_INFO, payload records, teardown inventory |
| KVM and endurance | [Three-guest lab](../nix/README.md#linux-handover-lab), C and Go probes, four access links and fixed segment rs | Event journal, per-flow marker and socket history, five captures and independent verdict |

### Transition rules

Use a fresh guest set per scenario unless the case explicitly repeats work
in the same guest. Run capture and serial control before address setup.
For a normal move from link A to B use these barriers in order.

1. **Established.** One dial and one accept per flow. Close each listener
   after accept. Record both socket cookies, application addresses, ports,
   negotiated mode, queried locators and directional nonces. Require ten
   unique marked echoes on A. Keep background traffic running on a 100 ms
   timer between markers.
2. **Eligible.** Raise B, wait for duplicate address detection and verify the
   intended source, unchanged node identifier (NID) and both routes. Keep A up.
3. **Overlap.** Observe a full Locator Update (LU) and matching acknowledgement
   (ACK) on A. Require B first in the two-locator offer. Check a fresh marker
   and its echo on B and rs for **each** flow, with both endpoint queries
   matching B. Never cut A while evidence is missing.
4. **Cut.** Disable A at both ends, remove the router's return route and
   confirm absence. Require a replacement LU containing only B and its ACK
   on B. Generate a new marker only after the cut, then nine more. Require
   all ten replies for each flow on B and rs.
5. **Verify.** Reassemble each TCP direction independently. Match original
   sequence spaces, exact echo bytes, nonces, ports, checksums and marker
   order. Require unchanged per-endpoint cookies and application addresses,
   continuous Go frame numbers, no new handshake and ordinary TCP/UDP reachability
   on the fixed segment and through B. Retransmitted bytes count once.

The C probe echoes unnumbered 64-byte records. Verify their exact byte
order and count against the sender's log and TCP sequence range. Use the
fresh markers to identify each barrier in both probes.

**Move** below means all five checks, with establishment once per scenario.
For a clean run with *n* moves, expect 10 + 11 × *n* marked echoes per
flow and 2 × *n* acknowledged changes per shared session. Count retries
separately. Only count markers generated for the stated barrier.
A multi-link overlap retains all eligible prefixes in each replacement set.
**Stay** means keep A up, observe no switch to the rejected candidate,
verify unchanged queries and cookies, then require ten new marked echoes
on A. For a negative case, prove the triggering condition happened before
checking the expected refusal or timeout. A missing event alone cannot pass.

## Case catalogue

Each row is a table template. Expand every listed input into a named subtest
unless the row specifies an ordered sequence. Use a stable ID plus variant,
for example `ABI-003/5`. Each row inherits the fixture above, with
its starting state and actions in the input column. Capture the evidence
for its layer plus the specific observations named in the outcome.

- **Class** is positive, negative, low, high or corner. Low and high include
  neighbors on both sides of a boundary where representable.
- **Priority** P0 covers release invariants, P1 extended regressions and P2
  optional endurance or characterization.
- **Coverage** uses the original ilnp-go `dd15af3` inventory updated for
  the nine-patch port in `32bab24`. V02 predates the ABI change.
  Existing names a test or run. Partial names a related test missing some
  inputs or assertions. New means proposed. Run IDs refer to the
  [implementation history](linux-ilnp-implementation-status.md#run-history).

### Socket ABI

Use a fresh IPv6-only TCP socket with the feature enabled unless stated.
Test both endpoints. The [experimental ABI](../upstream/patches/linux/README.md#socket-contract)
uses option 79 for strict mode and 81 for the 44-byte info query. Check
local and peer nonce sizes independently. A 40-byte caller from the old
ABI must receive EINVAL on the new option.

| ID | Class | Description and input | Expected outcome and evidence | Layer | Priority | Coverage |
|---|---|---|---|---|---|---|
| ABI-001 | Low | Set strict mode with a 4-byte nonce before connect or listen | Success, both established sockets report negotiated and size 4 | C | P0 | Existing C02 |
| ABI-002 | High | Repeat with 12 bytes | Success, negotiated size 12 on both sockets | C | P0 | Existing C02 |
| ABI-003 | Negative | Request sizes 0, 3, 5, 8, 11, 13, then retry with 4 on each fresh socket | Each invalid call returns EINVAL, retry succeeds | C | P0 | Partial C selftest tests 8 |
| ABI-004 | Negative | Try UDP, dual-stack TCP, device-bound TCP and reuseport TCP separately | EOPNOTSUPP, no strict session created | C | P0 | Partial C02 and R02 |
| ABI-005 | Corner | Repeat opt-in before connect, after connect and after listen | EALREADY, original setting unchanged | C | P0 | Partial C02 covers late calls |
| ABI-006 | Negative | Opt in on patched-disabled kernel | ENOPROTOOPT at both endpoints, ordinary echo works | KVM | P0 | Existing V02 disabled |
| ABI-007 | Positive | Query connected and accepted sockets before and after a move | Negotiated mode remains 1, current addresses follow the move | C, KVM | P0 | Existing V02 c-handover |
| ABI-008 | Low | Query established TCP with lengths 0, 39, 40, 41, 43, 44, 45 | Below 44 returns EINVAL. Otherwise return 44 bytes with both sizes and addresses, spare byte intact | C | P0 | Partial ilnp_tcp query tests 44 |
| ABI-009 | Corner | Query fresh, opted-in unconnected and listening TCP sockets | Negotiated 0, zero addresses, size 0 before opt-in and configured size afterwards | C | P1 | New |
| ABI-010 | Negative | Strict client connects to a plain listener, ordinary echo works before and after | Strict negotiation fails, no successful plain connection from strict dial | KVM | P0 | Existing E03 strict-errors |
| ABI-011 | Low | Set size 4 with option length 3, 4, 5 using valid backing storage | Only length 4 succeeds on the x86_64 fixture, others return EINVAL | C | P1 | New |

### Wire format and identifiers

Use local byte fixtures for parser and writer tables. Keep structural decoding,
checksum validation and session policy in separate tests. For example,
[ParseLocatorUpdate](../ilnpv6/update.go) checks structure, while the
kernel parser also checks the ICMPv6 checksum.

| ID | Class | Description and input | Expected outcome and evidence | Layer | Priority | Coverage |
|---|---|---|---|---|---|---|
| WIRE-001 | Positive | Encode and parse nonce sizes 4 and 12 | Destination Options occupy 8 and 16 bytes, nonce TLVs 6 and 14, exact value round-trips | Go, KUnit | P0 | Existing TestParseDestOptions and ilnp_test_wire |
| WIRE-002 | Negative | Construct a Go nonce from 0, 3, 5, 8, 11, 13 bytes | ErrNonceLength and invalid result | Go | P0 | Existing TestNonceFrom |
| WIRE-003 | Low | Encode LU counts 0, 1, 2 | Zero rejected with ErrLocatorCount or -EINVAL, valid bodies 20 and 32 bytes | Go, KUnit | P0 | Partial TestMarshalLocatorUpdate and ilnp_test_wire |
| WIRE-004 | High | Round-trip 3, 4, 5 distinct entries at each codec | Go accepts all three. Kernel accepts 44 and 56 bytes for 3 and 4, rejects count 5 with -EINVAL | Go, KUnit | P0 | New |
| WIRE-005 | High | Go marshal 254, 255, 256 entries | 3056 and 3068 bytes round-trip, 256 returns ErrLocatorCount | Go | P1 | Partial TestMarshalLocatorUpdate |
| WIRE-006 | Low | Four-entry kernel writer with capacities 55, 56, 57 | -EMSGSIZE, 56, 56 respectively. Successful bytes match the independent fixture | KUnit | P1 | New |
| WIRE-007 | Corner | Round-trip preference and lifetime separately at 0, 1, 65534, 65535 | Exact unsigned 16-bit values in network order. Apply zero-lifetime policy separately in LOC-005 | Go, KUnit | P1 | New |
| WIRE-008 | Negative | Parse LU operations 0, 1, 2, 3, 255 with otherwise valid fixtures | Only 1 and 2 decode. Others return ErrOperation or -EINVAL | Go, KUnit | P0 | Partial TestParseLocatorUpdate and ilnp_test_wire |
| WIRE-009 | Negative | Compare a correct LU fixture, a one-byte-short body and a checksum mismatch | Kernel returns 0, -EINVAL, -EBADMSG. Go reports ErrLength at parse and ErrChecksum at verification | Go, KUnit | P0 | Existing ilnp_test_wire, TestParseLocatorUpdate and TestPacketLocatorUpdate |
| WIRE-010 | Corner | Encode an ordinary LU, decode fixture with nonzero reserved field | Port emits zero, receiver ignores reserved bits for selection, Go preserves them for inspection | Go, KUnit | P1 | Partial TestParseLocatorUpdate |
| NID-001 | Positive | Change only the locator halves in the checksum fixtures | Same ILNP TCP checksum, recomputed ICMPv6 checksum matches full-address fixture | Go, KUnit | P0 | Partial TestVerifyChecksum, ExampleChecksum and ilnp_test_wire |
| NID-002 | Negative | Replace path with different local or peer NID at current generation | -EINVAL, original path and generation unchanged | KUnit | P0 | New |
| NID-003 | Corner | Same NID pair, new peer locator before and after path publication | Exact lookup follows active tuple, original application addresses remain stable | KUnit, KVM | P0 | Existing ilnp_test_isolation and V02 |
| NID-004 | Low | Assemble upper and lower halves with zero, one and all bits set independently | Exact big-endian halves preserved with no carry. Codec-only values need no routable address | Go | P1 | New matrix |

### Locators, updates and timing

Use a confirmed session on A. Test the mobile sender and fixed receiver
separately. On the receiver, accepting an offer, delivering data to TCP and
selecting a new return path are three distinct observations.

| ID | Class | Description and input | Expected outcome and evidence | Layer | Priority | Coverage |
|---|---|---|---|---|---|---|
| LOC-001 | Low | Collect with zero eligible /64s, then one | No candidate, then exactly one with preference 10 and lifetime 60 s | KUnit | P0 | New |
| LOC-002 | High | Collect 3, 4, 5 distinct eligible /64s, then return to 4 | First two complete sets succeed. At 5 collection declines the whole set, no partial advertisement. At 4 collection resumes | KUnit | P0 | New |
| LOC-003 | Negative | Add a tentative, DAD-failed, deprecated, temporary, link-local, non-/64 or different-NID address | Each is excluded, A remains selected | KUnit | P0 | New |
| LOC-004 | Corner | Present duplicate prefix on two interfaces, then a later distinct eligible prefix | Count each prefix once, newest distinct prefix first, preferences increase from 10 | KUnit | P1 | New |
| LOC-005 | Negative | Evaluate candidate sets containing a zero lifetime, duplicate prefix, link-local or multicast address | Fixed peer declines each set, prior candidate and active path unchanged, no ACK | KUnit | P0 | New |
| LOC-006 | Corner | Receive two eligible entries with preferences (0,65535), (65535,0), (10,10) | Select first, second, first respectively under current tie policy. Selection alone leaves reply path unchanged | KUnit | P1 | New |
| LU-001 | Positive | Overlap offer [B,A], matching ACK, then withdrawal [B] and ACK | Active path B, only B advertised, pending cleared, two complete exchanges | KVM | P0 | Existing V02 c-handover |
| LU-002 | Negative | Change one pending ACK field at a time, including order, count, prefix, preference and lifetime | No match, pending remains, no path publication | KUnit | P0 | Partial ilnp_test_ack |
| LU-003 | Corner | Deliver identical offer twice on A before switching, acknowledge twice after first commit | Receiver can acknowledge both offers, client publishes once, no duplicate transition | KUnit | P0 | Partial ilnp_test_ack |
| LU-004 | Corner | Increment address generation between offer and ACK | Old ACK cannot commit, fresh matching generation can complete | KUnit | P0 | Partial ilnp_test_ack |
| LU-005 | Negative | Withhold all LU replies while A works | Five transmissions, zero ACKs, retry timeout, ten additional A echoes | KVM | P0 | Existing E03 c-timeout |
| LU-006 | High | Allow first ACK on transmission 1, 2, 4 or 5, separately after timeout | Pending attempts 1–5 can commit once. Post-timeout ACK cannot commit | KUnit | P0 | Partial ilnp_test_ack |
| LU-007 | Corner | Valid session data on new peer prefix before offer, during live offer, at expiry | Fixed peer decisions DELIVER, MOVE, DELIVER on independent fixtures. Only MOVE permits reply path change | KUnit | P0 | Existing ilnp_test_reordering |
| LU-008 | Corner | Established data without nonce on active tuple, different interface or changed prefix | DELIVER only for exact active tuple and interface, otherwise DROP | KUnit | P0 | Existing ilnp_test_reordering |
| TIME-001 | Low | Confirm a pending session at 30 s minus one tick, exactly 30 s and one tick later | First succeeds, latter two return -ETIMEDOUT | KUnit | P0 | Partial ilnp_test_limit |
| TIME-002 | High | Evaluate candidate at lifetime 1, 60 and 65535 s at expiry minus one tick, expiry and plus one tick | Eligible only strictly before expiry. Existing active path unchanged by decision alone | KUnit | P0 | Partial ilnp_test_reordering |
| TIME-003 | Corner | Poll unchanged pending update at retry deadline minus one tick, at deadline and just after | No early transmission, one due attempt, no immediate second send after rescheduling | KUnit | P1 | New |
| TIME-004 | Corner | Repeat deadline comparisons with clock crossing unsigned tick wrap | Same outcomes as TIME-001 through TIME-003 for representable intervals | KUnit | P1 | New |

Use an explicit tick argument in testable decision helpers with production
callers supplying jiffies. Drive boundary cases from a fixed clock and use
the actual kernel HZ. Never wait 65535 seconds for a unit assertion.
Test delayed work separately under KVM. Scheduling can delay a retry
beyond its one-second minimum. Record event order and attempt counts.

### Session ownership, routes and namespaces

Use distinct NID pairs for capacity tests. Hold a caller reference per
entry, confirm each immediately for the total-session table, and use fresh
namespaces for each variant. This isolates the 256-session bound from the
32-pending bound. Release all test references and drain work at teardown.

| ID | Class | Description and input | Expected outcome and evidence | Layer | Priority | Coverage |
|---|---|---|---|---|---|---|
| SESSION-001 | Low | Empty namespace, begin one session, look up before and after confirmation | Counts (total,pending) go (0,0) → (1,1) → (1,0), lookup succeeds only after confirmation | KUnit | P0 | Partial ilnp_test_isolation |
| SESSION-002 | Negative | Repeat begin for same NID pair, then confirm twice | Second begin returns -EEXIST, second confirm -EALREADY, counts do not change on either error | KUnit | P0 | Partial ilnp_test_isolation |
| SESSION-003 | High | Begin 31, 32 and 33 pending sessions. Reap one expired entry | First 32 succeed, 33rd returns -ENOSPC. One new begin succeeds after reap | KUnit | P0 | Existing ilnp_test_limit |
| SESSION-004 | High | Confirm 255 then 256 sessions, attempt a 257th. Release and reap one, retry | At capacity begin returns -ENOSPC with zero pending. Retry succeeds, final total 256 | KUnit | P1 | New |
| SESSION-005 | Corner | Two flows share one session, detach one, then both and reap | First detach preserves second flow and lookup, last release allows removal. Counts return to zero | KUnit | P0 | New |
| SESSION-006 | Corner | Two readers sample paths while a writer alternates complete snapshots 100 times | Each read matches one complete generation, no mixed interface/address pair, each reader sees nondecreasing generations | KUnit | P1 | New |
| ROUTE-001 | Corner | Publish generation 1 with a new peer prefix, repeat stale publication | First succeeds at generation 2, stale write returns -EAGAIN, generation stays 2 | KUnit | P0 | Existing ilnp_test_isolation |
| ROUTE-002 | Negative | B is eligible but its source-specific route explicitly reports unreachable, then restore route | Stay on A, no B offer while lookup fails. Move after restoration | KVM | P0 | New |
| ROUTE-003 | Corner | Remove and recreate candidate interface with index 42 during LU retries | Observe a new offer and retry, A echoes during each cycle, close delivers reset | Namespace | P1 | Existing R02 |
| ROUTE-004 | Positive | Cache route via A, move to B, remove A and read current path | New traffic uses B in both directions, old return route absent, both queries show B | KVM | P0 | Existing V02 |
| NETNS-001 | Positive | Same identity and TCP tuple in two isolated namespace pairs | Distinct payloads return only to their senders, lookups remain local | Namespace, KUnit | P0 | Existing R02 and ilnp_test_isolation |
| NETNS-002 | Corner | Tear down one pair during another pair's established transfer, recreate first with identical names and tuple | Surviving pair returns ten fresh echoes, recreated pair negotiates independently, no residual namespaces | Namespace | P1 | New |
| NETNS-003 | Negative | Interrupt partial topology setup and normal guest operation separately | Failure reported, all owned guests, namespace names and control sockets removed | KVM | P0 | Existing S01 and S03 |

### TCP data, path MTU and shared sessions

Keep the baseline 64-byte echo frames and 32-byte markers for mobility.
Use the namespace fixture for variable payloads. With timestamps enabled
and the lab's offloads disabled, expected MSS is MTU minus 40 IPv6 bytes,
20 TCP bytes, 12 timestamp bytes and the 8- or 16-byte options header.
Check negotiated options first. Reassemble application bytes independently
of packet boundaries.

For TCP-006 compare ordinary IPv6, strict 4-byte and strict 12-byte
sockets on the same kernel. Pause the server and the client in separate
runs. Sample the advertised window before, during and after the pause.
A send must block while the receiver is paused. Check the recovered
stream byte for byte and require a further exchange on the same sockets.
The [T06 target](../nix/README.md#tcp-and-mtu-tests) checks the
observed MSS and packet lengths in both directions. For routed MTU
changes set the reverse route MTU explicitly. Compare a segmented
4096-byte echo before and after each move. Keep the previous link
active if the candidate falls below the IPv6 minimum.

| ID | Class | Description and input | Expected outcome and evidence | Layer | Priority | Coverage |
|---|---|---|---|---|---|---|
| TCP-001 | Positive | Negotiate on one link, both nonce lengths | Ten exact marked echoes and one handshake per run | C, KVM | P0 | Existing C02 |
| TCP-002 | Low | Send 0, 1, 63, 64, 65 bytes, followed by a distinct delimiter record | Empty send contributes no data, exact bytes precede delimiter, no EOF | Namespace | P1 | New |
| TCP-003 | Corner | Withhold delivery of `retry` on the accepted socket until the first retransmission, then resume | TCP_INFO total retransmits increases, server reads `retry` once, client reads `echo`, next exchange succeeds | Namespace | P0 | Existing R02 |
| TCP-004 | Corner | FIN, reverse FIN, then bind original local tuple without reuse | Ordered EOFs, TIME_WAIT present, early bind returns EADDRINUSE | Namespace | P0 | Existing R02 on unmoved tuple |
| TCP-005 | Corner | Complete a move, then half-close, drain final reverse record and close | All queued bytes arrive before EOF, final reverse record arrives once, no unexpected reset | KVM | P1 | New |
| TCP-006 | High | Pause receiver reads for 500 ms with 8 KiB receive buffer during a 256 KiB transfer, then drain | Sender resumes, exact stream digest and byte count, next exchange succeeds. Record window and blocked writes | Namespace | P1 | New |
| TCP-007 | Corner | Reset one connection while an update is pending | Peer observes reset, teardown completes, no remaining fixture namespaces | Namespace | P0 | Existing R02 |
| MTU-001 | Low | Change 1500 → 1280, for sizes 4 and 12 | TCP_MAXSEG changes 1420 → 1200 and 1412 → 1192, respectively | Namespace | P0 | Existing R02 |
| MTU-002 | High | Payload MSS−1, MSS, MSS+1 at both MTUs and nonce lengths | All bytes echo exactly once in sequence, no change in negotiated mode | Namespace | P0 | Partial R02 checks bytes |
| MTU-003 | Corner | Move A at 1500 → B at 1280 → C at 1500 with matching router MTUs | Move twice, each data packet fits the selected MTU, smaller effective MSS on B. Record any conservative MSS retained on C | KVM | P1 | New |
| MTU-004 | Low | Configure IPv6 access link at 1279, 1280 and 1281 in separate fixtures | Below 1280 excluded from usable IPv6 paths. At 1280 and 1281 verify IPv6 readiness before moving | KVM | P1 | New |
| MULTI-001 | Positive | Two Go flows to one peer on ports 9002 and 9003, 0 → 1 → 2 → 3 | Both move with distinct cookies and payloads, one shared update sequence and nonce per direction, 86 marked echoes | KVM | P0 | Existing V02 go-two |
| MULTI-002 | Corner | Close first flow after move 1, move surviving flow again | Closed flow ends at planned barrier, surviving flow retains its cookie and moves without reconnect | KVM | P0 | New |
| MULTI-003 | Corner | Pause one stream between frames through overlap, keep other active, resume before cut | Active stream moves, idle stream resumes on B with next sequence and original cookie before cut | KVM | P1 | New |
| MULTI-004 | High | 4, 8, 16 established streams on distinct server ports with same NID pair | Every flow moves 0 → 1 and returns its own markers, exactly one negotiated session | KVM | P1 | New |

For TCP-001 and MULTI-002 require the last echo before the client FIN.
For TCP-005 require the client FIN after its 4096-byte write on B and
before any byte of the reverse block. In all three cases require the
server FIN after the last reverse byte. Reject resets and any FIN on
another flow. For MULTI-003 suspend the idle flow's send timer
and deadline explicitly. Record the idle interval separately and require
the first echo within five seconds of resumption.

### Mobility and controlled link conditions

Run the new deterministic movement rows with the Go probe at **both**
nonce sizes. Repeat MOVE-001, MOVE-007 and MOVE-008 in C. The coverage
column for existing rows names the baseline variant only. Keep the old
link usable for every planned Stay. Use a fresh scenario for each input.

| ID | Class | Description and input | Expected outcome and evidence | Layer | Priority | Coverage |
|---|---|---|---|---|---|---|
| MOVE-001 | Positive | Forward 0 → 1 → 2 → 3 | Three moves, 43 marked echoes per flow, six LU/ACK exchanges without impairment | KVM | P0 | Existing V02 Go size 4 |
| MOVE-002 | Positive | Reverse 3 → 2 → 1 → 0 starting on 3 | Three moves, handshake only on 3, final queries show 0 | KVM | P0 | New |
| MOVE-003 | Corner | Alternate 0 → 1 → 0 → 1 immediately after each confirmed withdrawal | Three moves, fresh address readiness and markers on each return, no retired route reused | KVM | P0 | New |
| MOVE-004 | Corner | Circular 0 → 1 → 2 → 3 → 0. Wait at least 61 s from acknowledged withdrawal of 0, then send one extra marker on 3 before returning | Four moves, eight exchanges, 55 marked echoes and original sockets | KVM | P0 | Existing V02 go-reuse |
| MOVE-005 | Positive | Non-sequential 0 → 3 → 1 → 2 | Three moves in exactly that order, no traffic on an unconfigured link | KVM | P1 | New |
| MOVE-006 | High | Raise 1, 2, 3 successively, retain earlier links, then withdraw 0, 1, 2 one at a time | Each newest eligible link leads its full set, confirm sets of sizes 2,3,4,3,2,1 with fresh echoes after each, finally only 3 | KVM | P1 | New |
| MOVE-007 | Negative | Hold all LU replies for [B,A]. Remove B, confirm its address is gone, release held replies, then add C | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | KVM | P0 | New |
| MOVE-008 | Corner | Withhold only the first LU ACK during 0 → 1 | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | KVM | P0 | New |
| MOVE-009 | Low | Stationary on 0 for 20 s with no address changes | No LU, unchanged queries and ten additional fresh echoes | KVM | P1 | Partial V02 go |
| MOVE-010 | Corner | Delay B becoming preferred for 2 s while A carries data | No early B selection, Stay while tentative, Move after readiness | KVM | P1 | New |
| MOVE-011 | Corner | Add 25 or 100 ms one-way delay to B during overlap, then remove delay after cut | Move within lab budgets, measured delay present, post-cut echoes continue after restoration | KVM | P1 | New |
| MOVE-012 | Corner | Hold the first of two consecutive data segments on A until the second passes, then release before overlap | Observed reordering, exact ordered application delivery, subsequent Move succeeds | KVM | P1 | New |
| MOVE-013 | Negative | Suppress LU ACKs through timeout, remove B, restore replies and introduce C | LU-005 then Move A → C, old timed-out offer does not commit | KVM | P1 | Partial E03 covers timeout |
| MOVE-014 | Corner | Interrupt B data for 250 ms just after confirmed cut, then restore B | First post-cut marker eventually echoed on B within five seconds, original sockets and payload intact | KVM | P1 | New |

Pace multi-address changes with readiness and ACK barriers so creation
timestamps are distinct. Do not infer preference from link numbers. For
MOVE-012 use a test-only two-frame pipeline with distinct sequence numbers
and verify two actual segments before asserting order. The default probe
waits for one echo at a time. Leave TCP acknowledgements enabled when
withholding LU replies.
For interrupted paths, include a final clean move or echo after restoration.

For MOVE-008, the following sequence distinguishes working recovery from
a run in which the impairment never took effect.

| Event | Required observation |
|---|---|
| First offer | The same [1,0] offer crosses r0 and rs. The server's reply enters the rs queue at s0. |
| First reply dropped | The queue records one drop. No matching reply reaches rs or r0. A fresh echo still crosses r0 and both queries show 0. |
| Retry | A second [1,0] offer crosses both segments. Its reply enters rs and exits r0. |
| Switch | Only after delivery of that reply can the first link 1 marker and echo count. Both queries show 1. |
| Cut | The [1] withdrawal and its reply cross r1 and rs. Ten new echoes arrive on 1. The drop record is consumed exactly once. |

### Ordinary IPv6, Go and evidence controls

| ID | Class | Description and input | Expected outcome and evidence | Layer | Priority | Coverage |
|---|---|---|---|---|---|---|
| REG-001 | Negative | Stock client bound to 0, cut 0, independently connect on 1 and check 2 and 3 | Original stream stops, new probes work on each route | KVM | P0 | Existing V02 ipv6 |
| REG-002 | Positive | Ordinary TCP and UDP with feature disabled and during enabled moves | Echo bytes match on fixed and newly enabled segments | KVM | P0 | Existing V02 disabled and go-handover |
| REG-003 | Corner | Keep a plain TCP stream on fixed segment throughout three moves | Original plain socket stays connected, independent numbered echoes continue without ILNP options | KVM | P1 | New |
| GO-001 | Positive | Resolve NID/L64 and LP, refuse first preferred candidate | Attempts follow preference order within one dial deadline, second succeeds | Go | P0 | Existing TestDialContext and TestShare |
| GO-002 | Negative | All strict attempts refused with fallback configured, or all return the wrong nonce size with default settings | Refusal or ErrNotNegotiated respectively, no ordinary connection | Go | P0 | Existing TestDialContext |
| GO-003 | Corner | Negative DNS result or unsupported kernel, with and without explicit fallback | Default returns ErrNotILNP or ErrUnsupported. Configured fallback uses original address | Go | P0 | Existing TestDialContext |
| GO-004 | Negative | DNS server failure followed by negative search-list result | Server failure remains visible, no fallback | Go | P0 | Existing TestDialContext |
| GO-005 | Positive | HTTP transport using dialer with test TLS peer | Original hostname used for SNI and Host, wrong certificate fails | Go | P1 | Existing TestHTTPTransport with substituted dial |
| GO-006 | Corner | Use real ilnpnet.Dialer as client against strict probe in guest, disable fallback, move 0 → 1 | Single connection, ConnInfo follows new locator, original socket identity and full marker proof | KVM | P1 | New |
| TRACE-001 | Positive | Capture fixture with out-of-order, repeated bytes and sequence wrap | One complete reassembled flow and marker accepted | Go | P0 | Existing TestHandoverProof |
| TRACE-002 | Negative | Replay separate fixtures with reconnect, stale marker, wrong link, absent LU, changed port or conflicting bytes | Each rejected for its named reason, no success with incomplete proof | Go | P0 | Existing TestHandoverProof |
| TRACE-003 | Negative | Remove one packet from either capture side in lossless mode | Missing access or fixed packet error respectively | Go | P0 | Existing TestHandoverProof |
| TRACE-004 | High | Reassembly range ends at 4 MiB−1, 4 MiB, 4 MiB+1 | First two inside verifier budget, last reports range outside lab budget | Go | P1 | New |
| TRACE-005 | Corner | Marker lengths 31, 32, 33 and valid marker split across segments | Only unique complete 32-byte markers pass, including split marker | Go | P0 | Partial TestHandoverProof |
| TRACE-006 | Negative | Replay an impaired run with missing, extra or wrong event records | Every unexplained packet difference or unused record fails verification | Go | P0 | New |
| TRACE-007 | Positive | Replay identical recorded event schedule and captures twice | Identical verdict, ordered IDs, byte and event counts | Go | P1 | New |

### Endurance and repeated transitions

Use a bounded campaign of short, independently replayable runs plus one
long-lived connection. Short runs measure setup and cleanup. Only the
long-lived case demonstrates continuity across many moves.

| ID | Class | Description and input | Expected outcome and evidence | Layer | Priority | Coverage |
|---|---|---|---|---|---|---|
| SOAK-001 | High | One Go flow, 100 moves cycling 0 → 1 → 2 → 3 → 0, no guest restart | Exactly 100 completed moves, 1110 distinct marked echoes, original cookie pair and one handshake | KVM | P2 | New |
| SOAK-002 | Corner | 32 seeded runs of four moves with either one or two streams and both nonce sizes across runs | Every scheduled transition passes, 54 marked echoes per flow per run, each run independently replayable | KVM | P2 | New |
| SOAK-003 | High | 100 namespace create, transfer, close and delete cycles in one guest, alternating nonce sizes | Correct data every cycle, empty namespace inventory between cycles, no surviving test processes | Namespace | P2 | New |
| SOAK-004 | Corner | Repeat MOVE-007, MOVE-008, ROUTE-003 and TCP-007 once per nonce size on each debug build | Every required assertion and named KUnit test passes, no kernel diagnostic failures | KVM, Namespace | P2 | New |

For SOAK-002 use seeds 0 through 31. Select one or two flows by bit 0,
4 or 12 bytes by bit 1, and initial link by bits 2–3. Derive each next link
from a seeded permutation of the other three links. On odd-numbered
moves apply the delay from MOVE-011, 25 ms for bit 4 clear and 100 ms
otherwise. All other moves are clean. Save the expanded schedule so
replay does not depend on a specific random generator. Generate fresh
markers on live reruns. Never reuse an old response as evidence.

### Exploratory scenarios

Keep these observations out of release pass counts. Record timestamps,
path queries, exact bytes delivered, close reason, kernel logs and cleanup
for each. A missing observation is an incomplete run.

| ID | Starting condition and action | Question to record |
|---|---|---|
| EXP-001 | Cut A before B is ready, restore connectivity after 1 s | Did the stream recover, remain on A or terminate? When did traffic resume? |
| EXP-002 | Keep only the active path for 61 s without a new advertisement | What happens to the active path and candidate separately? MOVE-004 tests acknowledged withdrawal instead. |
| EXP-003 | Give the server a second access link and change both peers' locators | Which peer initiated an update, and what was each peer's last agreed path? Requires a separate topology. |
| EXP-004 | Change addresses after FIN while the original tuple is in TIME_WAIT | What state and bind behavior remain on the original tuple? |
| EXP-005 | Independent conforming test sender delivers established data before its LU or omits the nonce on the exact established tuple | Do live delivery and reply routing match LU-007 and LU-008? Use a separate verifier profile for that sender. |

An exploratory run still fails on corrupted application bytes, cross-flow
delivery or a kernel fault. Do not promise successful handover for simultaneous
movement or loss of the only path. Keep the [historical 4.9.52 experiment](../nix/README.md#reference-experiment)
separate. Its failed setup supplies no interoperability verdict.

## Implementing the tables

Reuse native Go and KUnit tables. Use the catalogue ID and description in
failure output, name expanded variants and report expected and actual values.
Prefer typed errors over message matching except when testing a diagnostic.
These examples illustrate the pattern for WIRE-002 and WIRE-006.

```go
// In package ilnpv6, with errors and testing imported.
func TestNonceBoundary(t *testing.T) {
	for _, tc := range []struct {
		description string
		size        int
		want        error
	}{
		{"WIRE-002/3 bytes", 3, ErrNonceLength},
		{"WIRE-001/4 bytes", 4, nil},
		{"WIRE-002/5 bytes", 5, ErrNonceLength},
	} {
		t.Run(tc.description, func(t *testing.T) {
			n, err := NonceFrom(make([]byte, tc.size))
			if !errors.Is(err, tc.want) || n.IsValid() != (tc.want == nil) {
				t.Fatalf("size=%d valid=%t err=%v, want %v", tc.size, n.IsValid(), err, tc.want)
			}
		})
	}
}
```

```c
/* In the ilnp-cache suite. Only the supplied capacity varies. */
static void ilnp_test_update_capacity(struct kunit *test)
{
	static const struct {
		const char *description;
		size_t capacity;
		int expected;
	} cases[] = {
		{ "WIRE-006/short", 55, -EMSGSIZE },
		{ "WIRE-006/exact", 56, 56 },
		{ "WIRE-006/spare", 57, 56 },
	};
	struct ilnp_update lu = { .operation = 1, .count = 4 };
	const struct in6_addr src = IN6ADDR_LOOPBACK_INIT;
	const struct in6_addr dst = IN6ADDR_ANY_INIT;
	u8 buf[57];
	int i, ret;

	for (i = 0; i < ARRAY_SIZE(cases); i++) {
		ret = ilnp_write_update(buf, cases[i].capacity, &lu, &src, &dst);
		KUNIT_EXPECT_EQ_MSG(test, ret, cases[i].expected, "%s",
				    cases[i].description);
	}
}
```

The C example tests capacity only. For the complete case use four distinct
fixture entries and compare the successful output against independently
encoded bytes. Register each test in the suite. The
[runner](../nix/microvms/runner.py) checks a versioned list of
required KUnit names, parsed TAP plan, totals, failures and skips. Retain
the existing five tests. Exercise the parser with missing, failed, skipped
and truncated TAP fixtures before accepting a larger suite.

### Scenario input and replay

Use the [runner](../nix/README.md#scheduled-handovers) with
`--scenario FILE` for MOVE-001 through MOVE-005,
[MULTI-001](../nix/microvms/scenarios/two.json),
[MULTI-002](../nix/microvms/scenarios/close.json) and
[MULTI-003](../nix/microvms/scenarios/idle.json). Other recipes are planned. A scenario selects
a catalogue recipe with a finite set of parameters. Resolve defaults and
write the concrete scenario before guest startup. This reverse traversal
starts on link 3.

```json
{
  "version": 1,
  "case": "MOVE-002",
  "seed": 17,
  "probe": "go",
  "nonce_bytes": 12,
  "ports": [9002],
  "initial_link": 3,
  "events": [
    {"action": "move", "to": 2},
    {"action": "move", "to": 1},
    {"action": "move", "to": 0}
  ],
  "expect": {"moves": 3, "markers_per_flow": 43, "handshakes_per_flow": 1},
  "budgets_s": {"move": 30, "echo_gap": 5, "run": 180}
}
```

Reject unknown versions, cases and actions, duplicate ports, invalid links,
inconsistent counts and contradictory schedules before boot. Each action
expands into the ordered barriers defined by its recipe. Derive expectations
from the declared inputs before observing results. Include the action,
flow and sequence in the serial log. Use monotonic elapsed times from the
controller and event IDs to correlate guests without comparing guest clocks.

### Harness changes required before new results count

1. **Topology and flow identity.** Parameterize the initial link, guest
   addressing, source rules and verifier's initial SYN check together.
   Reconfigure a returned link idempotently and verify its route. Pass the
   declared port set to probes, capture filtering and reassembly. The C
   selftest accepts 9002 and 9003. Go can use other listener ports
   outside the ordinary control pair. Use ports starting at 9002 for new
   multi-flow cases, with a distinct client tuple and marker stream per
   listener. Keep the original link and port defaults for baseline runs.
2. **Controlled impairments.** Add an opt-in queue on the private router
   path with event barriers for hold, release, delay and intentional loss.
   Log the actual input and output event, direction, interface, packet
   identity, occurrence number, action and time. Validate each action on a
   clean calibration exchange first. Stop if the requested condition was
   never observed. Always remove the queue and restore the clean path.
3. **Proof under impairment.** Preserve the lossless verifier's exact
   packet multiplicities. For a scheduled loss inside the router, match
   each ingress-only packet to one recorded drop using normalized IPv6
   bytes (hop limit excluded), direction and occurrence. For held or
   reordered traffic require actual egress and match in delivery order.
   Validate a delivered LU/ACK pair and the application markers using the
   destination-side evidence. A withheld ACK cannot authorize a switch.
   Reject missing captures, unplanned differences and unconsumed events.
   Never excuse an arbitrary percentage of packet loss.
4. **Duration.** Keep the current 180 s post-boot limit for ordinary runs.
   For SOAK-001 allow 3600 s and for SOAK-003 allow 1800 s, with progress
   reported per iteration. Extend guest and controller deadlines together.
   Run SOAK-003 one cycle per control request in the same guest so the
   current 90 s stress request timeout bounds a single cycle. Keep a
   separate progress deadline for trace verification, which currently
   has a three-second subprocess timeout per invocation.
   Use incremental trace processing for long runs. Carry handshake, nonce,
   per-flow sequence, byte digest, pending LU and outstanding marker state
   across capture chunks. Retain captures for replay. Verify chunked and
   original processing agree on small fixtures including split markers and
   retransmissions spanning a chunk boundary. Keep the existing 4 MiB
   per-direction limit for the original verifier.
5. **Observation.** Save an endpoint query at each barrier per live flow,
   including failure and recovery. For a declared idle flow use explicit
   control-channel queries. Preserve the distinction between a socket's
   stable addresses and its current wire addresses. Add a running record
   count and byte digest to the C probe for the final comparison. Do not infer a session
   count from socket count alone. Correlate shared directional nonces and
   LU sequences with a test-only session count for MULTI-004.

## Execution and acceptance

The following are proposed Nix interfaces except for the existing KVM
target. Run the [current lab commands](../nix/README.md#strict-handover-and-replay)
for a baseline. Keep regular `nix flake check path:.` independent of KVM
and keep expensive suites opt-in.

| Target | Workload | When |
|---|---|---|
| `test-ilnp-unit` | Go tables plus KUnit in a dedicated guest, with separate Go-only checks available without KVM | Each relevant change |
| `test-ilnp-contract` | C socket cases on stock, disabled and enabled builds as applicable | Each ABI or kernel change |
| `test-handover-kvm` | Existing nine L11 checks with unchanged verdict rules | Each candidate |
| `test-ilnp-extended` | P0 and P1 movement, namespace, impairment, trace and regression cases | Before merging kernel changes |
| `test-ilnp-soak` | SOAK-001 through SOAK-003 with a four-hour campaign ceiling | Scheduled overnight or manually |
| `test-ilnp-debug` | KUnit, namespace stress, C handover and SOAK-004 with separate KASAN and KCSAN kernels, each with lockdep | Scheduled and after lifecycle changes |

### Rollout order

1. Inventory the baseline by ID. Add unit and ABI tables, the TAP reader,
   scenario validation and negative verifier fixtures. Run existing L11.
2. Parameterize the runner, then prove the original scenarios and stored
   V02 captures give the same verdicts. Add reverse, repeated and concurrent
   moves before introducing impairments.
3. Calibrate and verify the impairment journal. Add the controlled timing
   and recovery cases. Run on release and debug kernels separately.
4. Validate chunked replay, then run the bounded endurance campaign.
   Report the number of attempted and completed moves, maximum echo gap,
   switch times, retransmits, LU attempts, cleanup totals and first failure
   per case. Compare timing distributions only between matching workloads.

### Verdicts and regression workflow

- **Pass** requires every expected observation and cleanup. A negative
  case passes only on the specified rejection or recovery. Keep the
  five-second maximum echo gap during active traffic and 30 seconds from
  raising the next link through its first confirmed marker. Record full
  cut and withdrawal duration separately. These are lab budgets.
- **Fail** on any wrong outcome, missing data on a required flow, unintended
  reconnect, deadline breach during the test, unexpected kernel warning,
  panic, lockdep or sanitizer report, or incomplete cleanup.
- **Inconclusive** covers missing prerequisites, failed fixture setup,
  incomplete captures or an impairment that did not occur. Preserve the
  failed verifier assertion. Neither inconclusive nor skipped cases count
  towards acceptance. A suite exits nonzero unless every required case
  passes. A successful rerun never erases an earlier failure.

Keep scenarios under a run ID outside the source tree. Extend the existing
`result.json` with case ID, variant, seed, verdict, expected and observed
results, first failed barrier and artifact paths. Retain its boolean
`pass` for existing consumers. Save the resolved scenario, event and
impairment journals, exact command, toolchain and kernel revisions,
patch and config hashes, guest logs, routes, endpoint queries, TAP,
expectations, five pcaps, timing and verifier output where applicable.
Record the evidence manifest and hashes even for interrupted runs.

First replay the saved evidence offline. Then rerun the same schedule on
fresh guests. Remove unrelated steps one at a time while preserving the
same failing observation. Add the smallest deterministic case at the lowest
layer that can express it and retain the original integration regression.
After a correction, rerun both cases, their neighboring boundaries and the
unchanged L11 suite. Record results separately from the original
[implementation status](linux-ilnp-implementation-status.md).

[kernel]: https://github.com/randomizedcoder/linux/blob/fb96d9b5bed41d9378eabf32a2de8786474aa0f0/net/ipv6/ilnp.c
[wire]: https://github.com/randomizedcoder/linux/blob/fb96d9b5bed41d9378eabf32a2de8786474aa0f0/net/ipv6/ilnp_wire.c
[kunit]: https://github.com/randomizedcoder/linux/blob/fb96d9b5bed41d9378eabf32a2de8786474aa0f0/net/ipv6/ilnp_test.c
[c]: https://github.com/randomizedcoder/linux/blob/fb96d9b5bed41d9378eabf32a2de8786474aa0f0/tools/testing/selftests/net/ilnp_tcp.c
