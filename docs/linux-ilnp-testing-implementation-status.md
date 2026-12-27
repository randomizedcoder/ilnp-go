# Linux ILNPv6 testing implementation status

**39 of 39 tasks complete · 14 of 14 phases complete · 336 of 336 variants verified**

All 336 scheduled variants passed in the fresh [C03 campaign](#execution-history)
on one pinned candidate: 286 P0 and P1 variants in extended, 16 debug
variants, and 34 soak variants. The nine unchanged L11 checks ran last.
Offline replay matched the unit, extended and debug reports, all 34 soak
variants, and all five strict L11 captures. The six optional exploratory
observations have explicit deferrals below.

The C03 soak took 21 minutes 8 seconds. The earlier
[34-case soak](#packaged-soak-evidence) took 21 minutes 25 seconds,
down from 35 minutes 9 seconds. The [fast subset](#development-test-timings)
took about 90 seconds with prebuilt images.

Live tests share a lock on each builder. An earlier two-job repeat hit
an echo timeout during MOVE-004 (F018). The three-patch correction
passes a controlled post-ACK old-locator echo at both nonce sizes. Both
original MOVE-004 variants also pass in C03. The historical two-job
failure was not repeated under concurrent host load.

The last eight
[link condition runs](#link-condition-evidence) kept the original sockets
through delayed address readiness, delayed forwarding or a brief pause
after the cut.

The [100-move test](#endurance-and-seeded-evidence) kept one connection
open for all 1,110 marked echoes. All 32 seeded routes passed, including
the two-flow runs with a 100 ms delay.

The [first endurance run](#namespace-cycling-evidence) completed 100
connections in one guest with 200 distinct namespace cookies. No test
process or named namespace remained after any cycle.

All ten [locator recovery variants](#locator-recovery-evidence) passed.
After a late reply or a timeout, the connection stayed on A until
a fresh offer moved it to C. When only the first reply was lost,
the same connection moved to B on retry.

Both [MOVE-012 variants](#queued-delivery-evidence) passed. The server
captured two segments in reverse order, read their records in order
and kept the same TCP connection through the move to link 1. Separate
calibration runs recovered from a single dropped request. Removing
the corresponding record from either run caused replay to fail.

All [16 T08 schedules](#overlap-and-stationary-evidence) passed on the
seventeen-patch build. With all four links up, the original connection
moved to link 3 and stayed there through three separate withdrawals.
With just link 0 up, the same sockets kept sending and receiving for
20 seconds without a locator update. Both nonce sizes passed.

All [36 T06 variants](#stream-and-session-evidence) passed. Both
endpoints reported one negotiated session during overlap and withdrawal
with 4, 8 and 16 active TCP streams. The largest group delivered 336
marked echoes per run. After a separate single-stream move, a client
half-closed on B and received the entire 4096-byte reply through EOF.

All [18 path MTU cases](#routed-mtu-evidence) passed. In eight routed
runs the original sockets delivered 4096-byte echoes at both nonce
sizes. At 1279 bytes neither end of link B could use IPv6. At 1280
and 1281 bytes the connection moved to B. A third link at 1500 bytes
restored the initial MSS on both peers.

The [23 TCP and MTU namespace variants](#tcp-and-mtu-evidence) passed on
the seventeen-patch Linux 7.4 kernel. After a 500 ms pause, all eight
strict transfers drained 256 KiB in at most 1.56 ms in N05. These are
local veth measurements. Before the segmentation fix in patch 15,
only 56,800 or 56,480 bytes arrived in eight seconds.

The [close and idle handover tests](#shared-session-evidence) passed
with both nonce sizes. One stream closed after the first handover and the survivor
moved again on its original socket. In a separate run the idle stream
resumed on link 1 before link 0 went down. Both endpoints kept their
original cookies and agreed on the next sequence number.

The [scenario runner](#scheduled-listener-evidence) verified two Go
flows across three moves with 43 marked echoes each. Both the original
port pair and a pair including port 65535 passed. The reverse traversal
passed on port 1 and the C probe passed on port 9003.

All [22 session and isolation variants](#session-and-routing-evidence)
passed again on the seventeen-patch Linux 7.4 build. Both readers saw all 100
path changes. With B unreachable, the original TCP connection stayed
on A. It moved to B after route restoration with both nonce sizes.
The controller also restored the lab inventory on both interruptions.

All [73 locator and timing variants](#locator-and-time-evidence) passed
on D07, D12, D16, D18 and D21. After a successful move the kernel
reported only the new locator and no pending update. After five
unanswered offers the original socket delivered ten more echoes on
the original link. The old route disappeared in both successful C
handover checks for ROUTE-004.

The [namespace runs](#namespace-recreation-evidence) kept one TCP
connection alive while another pair of namespaces was deleted and
recreated with the original names and tuple. Both pairs completed
ten distinct echoes each after recreation.

All [31 socket contract variants](#socket-contract-evidence) and all
nine L11 regression checks passed again on the seventeen-patch series.
The [17 ordinary IPv6 and Go variants](#go-and-ordinary-ipv6-evidence)
passed on D06 and D16.

All **51 wire and identity variants** passed on the [KUnit build](#wire-and-identity-evidence).
Both endpoints passed all 125 kernel cases on D21.
The C stream moved to link 1 with its original application tuple. All 20 trace
variants passed, including [offline replay of recorded drops](#trace-replay-evidence).

On the earlier nine-patch Linux 7.4 port, the
[twelve single-stream runs](#measurements) completed 38 moves with
540 marked echoes and 76 acknowledged updates. In those twelve runs the longest
echo gap was 121.068 ms. See the
[baseline inventory](#baseline-inventory) and [run history](#execution-history).
The [port acceptance record](linux-ilnp-implementation-status.md#final-acceptance)
is historical evidence. See the [testing design](linux-ilnp-testing-design.md) and
[implementation plan](linux-ilnp-testing-implementation-plan.md) for fixtures and required assertions.

## Progress

| Inventory | Count |
|---|---:|
| Existing / partial / new design templates | 37 / 21 / 47 |
| P0 / P1 / P2 templates | 66 / 35 / 4 |
| P0 / P1 / P2 variants | 185 / 101 / 50 |
| Exploratory questions / runs | 5 / 6 |
| Variant implementation verified / passed / failed / inconclusive / skipped | 336 / 336 / 0 / 0 / 0 |
| Required P0 and P1 variants awaiting results | 0 |
| Scheduled P2 variants awaiting results | 0 |
| Open findings | 2: concurrent lab timing (F008) and a PS/2 driver race (F017) |

### Coverage by test class

Count each variant under its primary class. Link regression findings to
the original rows so they retain their boundary or behavior classification.

| Class | Planned | Implemented | Passed | Failed |
|---|---:|---:|---:|---:|
| Positive | 43 | 43 | 43 | 0 |
| Negative | 68 | 68 | 68 | 0 |
| Lower boundary | 36 | 36 | 36 | 0 |
| Upper boundary | 65 | 65 | 65 | 0 |
| Corner | 124 | 124 | 124 | 0 |
| Total | 336 | 336 | 336 | 0 |

### Phase progress

Phase links open the plan. Counts link to the local task and variant
registers. The six optional observations are listed under T13.
T07 and T10 passed their exit checks on D16. T06 passed on D21, T09 on D25 and T11 on D28.

| Phase and plan | Tasks complete | Variants passed | State |
|---|---|---|---|
| [T00 Baseline and evidence](linux-ilnp-testing-implementation-plan.md#t00-baseline-and-evidence) | [3/3](#t00-register) | — | Complete |
| [T01 Table and result infrastructure](linux-ilnp-testing-implementation-plan.md#t01-table-and-result-infrastructure) | [3/3](#t01-register) | — | Complete |
| [T02 Wire formats and identity](linux-ilnp-testing-implementation-plan.md#t02-wire-formats-and-identity) | [3/3](#t02-register) | 51/51 | Complete |
| [T03 Socket contract](linux-ilnp-testing-implementation-plan.md#t03-socket-contract) | [3/3](#t03-register) | 31/31 | Complete |
| [T04 Locators and time](linux-ilnp-testing-implementation-plan.md#t04-locators-and-time) | [3/3](#t04-register) | 73/73 | Complete |
| [T05 Session ownership and isolation](linux-ilnp-testing-implementation-plan.md#t05-session-ownership-and-isolation) | [3/3](#t05-register) | 22/22 | Complete |
| [T06 TCP and MTU](linux-ilnp-testing-implementation-plan.md#t06-tcp-and-mtu) | [3/3](#t06-register) | 36/36 | Complete |
| [T07 Scenario runner and trace proof](linux-ilnp-testing-implementation-plan.md#t07-scenario-runner-and-trace-proof) | [3/3](#t07-register) | 20/20 | Complete |
| [T08 Repeated and overlapping moves](linux-ilnp-testing-implementation-plan.md#t08-repeated-and-overlapping-moves) | [2/2](#t08-register) | 16/16 | Complete |
| [T09 Controlled changes and recovery](linux-ilnp-testing-implementation-plan.md#t09-controlled-changes-and-recovery) | [3/3](#t09-register) | 20/20 | Complete |
| [T10 Ordinary IPv6 and Go clients](linux-ilnp-testing-implementation-plan.md#t10-ordinary-ipv6-and-go-clients) | [2/2](#t10-register) | 17/17 | Complete |
| [T11 Endurance and debug kernels](linux-ilnp-testing-implementation-plan.md#t11-endurance-and-debug-kernels) | [3/3](#t11-register) | 50/50 | Complete |
| [T12 Nix packaging](linux-ilnp-testing-implementation-plan.md#t12-nix-packaging) | [2/2](#t12-register) | — | Complete |
| [T13 Acceptance and follow-up](linux-ilnp-testing-implementation-plan.md#t13-acceptance-and-follow-up) | [3/3](#t13-register) | — | Complete |

## Updating this record

1. Select a candidate below. In the same PR as each change update the
   engineering task and its individual variants. The plan owns the IDs,
   inputs, layers and assertions. Keep compact descriptions and expected
   outcomes here synchronized. Add a dated entry for each milestone.
2. Task and implementation states are **Not started**, **In progress**,
   **Blocked**, **Ready for verification** and **Complete**. Credit a
   variant implementation once the test and all its assertions are
   reviewed and runnable. A failing product test can have a complete
   implementation. Keep the relevant phase blocked until its checks pass.
   For example, if SESSION-003/33 returns success, mark a reviewed test
   **Complete** and its execution **Fail**. Record the unexpected 33rd
   admission, observed pending count and run ID in a finding.
3. Execution starts at **Not run**. Record **Pass**, **Fail**,
   **Inconclusive** or **Skipped** with a run ID and actual observations.
   A negative test passes on its specified rejection. A missing prerequisite,
   incomplete trace or unobserved impairment is inconclusive. Record
   **Observed** for a completed exploratory run. Exclude it from pass totals.
4. An ID spanning layers counts once. Record all layer results in the
   evidence and require every one to pass. Recalculate counts and phase
   state from the rows. Complete a task only with a verification reference.
   Complete a phase when all tasks and its exit checks are complete.
5. On a candidate change retain historical runs, reopen affected work,
   clear candidate-specific verdicts and repeat acceptance. Never overwrite
   a failure with a retry. Record both runs and link any finding.

## Candidate builds

| Candidate | ilnp-go SHA | Linux SHA and patch hash | Config hashes | Toolchain and Nix outputs | Notes |
|---|---|---|---|---|---|
| B01 | `32bab2426317c76c372391149bc23273884bf4011fe05375c144a01bcd40497e` | `e98b454b31b4767b79224f4089712129560af1b1` | See below | Nix 2.35.6, GCC 16.2.0, Go 1.27.4 | Original runner, option 81 |
| D01 | B01 plus development changes | Same series | Same inputs | Go 1.27.4 | Before serial record fix |
| D02 | B01 plus working tree changes | Same series | Same inputs | Go 1.27.4 | After serial record fix, development results |
| D03 | B01 plus T02 working tree | `b255458728b379d126fd4cf3ae12dd44eb6f7202` | See W01 | Same toolchain as B01 | [Patch 10](../upstream/patches/linux/0010.patch) adds KUnit tests only |
| D04 | D03 plus offline drop replay | Same as D03 | No guest rebuild | Go 1.27.4 | Synthetic tests and replay of saved captures |
| D05 | D04 plus the T03 runner | `f5798d2013159d6f9c33cb75c3c97bc938d985d5` | Same as B01 | Same toolchain as B01 | [Patch 11](../upstream/patches/linux/0011.patch) changes the C selftest only |
| D06 | D05 plus public Go API and fixed TCP checks | Same as D05 | Same as B01 | Same toolchain as B01 | Final G03 tightens the error checks in Go test code only |
| D07 | `526d4991922b` plus T04 | `39f9baf314584fee34c9265aa2fee939a9e4b7a3` | See L01 | Same toolchain as B01 | [Patch 12](../upstream/patches/linux/0012.patch) exposes the clock to the kernel tests and adds KUnit-only publication logs |
| D08 | D07 plus namespace checks | Same as D07 | Same as D07 | Same toolchain as B01 | Added namespace recreation and checked both current paths during retries |
| D09 | D08 plus the T05 runner | `4828221becb5f3384638df227449e9bc1a99384c` | See S06 | Same toolchain as B01 | [Patch 13](../upstream/patches/linux/0013.patch) adds session and snapshot tests only |
| D10 | D09 plus numeric TCP protocol selection | Same as D09 | Same as D09 | Same toolchain as B01 | S05 also serializes DNS startup logs with kernel messages |
| D11 | D10 plus explicit source rule priorities | Same as D09 | Same as D09 | Same toolchain as B01 | Record rule order and verify both lookups before removing the unreachable rule |
| D12 | D11 with consistent timeout accounting | Same as D09 | Same as D09 | Same toolchain as B01 | Count offers and replies after QEMU closes the capture |
| D13 | D12 with scheduled listener ports | Same as D09 | Same as D09 | Same toolchain as B01 | Read the declared port set in the probes and trace verifier |
| D14 | `ad32e1e67e5b` plus T07 stream controls | `ba03671836b10f4ee41abfedc8a08a247b950c77` | Same as D09 | Same toolchain as B01 | [Patch 14](../upstream/patches/linux/0014.patch) changes the C selftest only |
| D15 | D14 with serialized guest diagnostics and shared-session scenarios | Same as D14 | Same as D09 | Same toolchain as B01 | Use the original cookie for each listener when resuming or closing a stream |
| D16 | D15 plus per-probe C output pipes | Same as D14 | Same as D09 | Same toolchain as B01 | Forward complete diagnostic lines under a shared lock |
| D17 | `079bf7f4520d` plus the T06 namespace tests | Same as D14 | Same as D09 | Same toolchain as B01 | First 256 KiB transfer with a 500 ms read pause |
| D18 | D17 with both transfer directions and ordinary IPv6 controls | `ec9fb5ab04450399e56448df0b34648afb209a92` | Same as D09 | Same toolchain as B01 | [Patch 15](../upstream/patches/linux/0015.patch) disables GSO on strict sockets |
| D19 | D18 plus segmented Go echoes and routed MTU scenarios | Same as D18 | Same as D09 | Same toolchain as B01 | Record both MSS values and packet lengths per access link |
| D20 | D19 with C close, Go half-close and shared groups | `996ea6015ebd2314ef27c58922513f5e53db130e` | Same as D09 | Same toolchain as B01 | [C shutdown](../upstream/patches/linux/0016.patch) and [KUnit membership](../upstream/patches/linux/0017.patch) |
| D21 | D20 with synchronized capture checks, established-state queries and queued FIN replay | Same as D20 | Same as D09 | Same toolchain as B01 | Hold only during live group verification. Keep the original five-second limit |
| D22 | `b9f973f33eb5` plus T08 overlap and stationary schedules | Same as D20 | Same as D09 | Same toolchain as B01 | Serial path matrix with offline replay of each run |
| D23 | `7d9d651` plus D22 and the private QEMU queue | Same as D20 | Same as D09 | Same toolchain as B01 | Calibration, reordered pair and six-capture replay |
| D24 | D23 plus the [reply queue](../nix/microvms/recovery.py) and [replay checks](../internal/ilnpwire/recovery.go) | Same as D20 | Same as D09 | Same toolchain as B01 | Ten cancellation, retry and timeout variants with periodic socket queries |
| D25 | `c5f99c9fdf6b` plus the [link conditions](../nix/microvms/conditions.py) and [FIFO replay](../internal/ilnpwire/conditions.go) | Same as D20 | Same as D09 | Same toolchain as B01 | Extended DAD, forward delays and post-cut interruption |
| D26 | D25 plus [SOAK-003](../nix/microvms/cycles.py) | Same as D20 | Same as D09 | Same toolchain as B01 | One guest, one request per namespace pair, 90 seconds per request and 1800 seconds overall |
| D27 | D26 plus [incremental verification](../internal/ilnpwire/chunks.go) and [endurance schedules](../nix/microvms/soak.py) | Same as D20 | Same as D09 | Same toolchain as B01 | Direct development runs on D26 guest images, then final Nix replay and fresh guests for the saved schedule |
| D28 | D27 plus [debug builds and replay](../nix/microvms/debug_report.py) | Same as D20 | Same as D09 | Same toolchain as B01 | KASAN and KCSAN separately, each with lockdep and KUnit |
| D29 | D28 plus [the unit target](../nix/microvms/unit.nix) | Same as D20 | Same as D09 | Same toolchain as B01 | Combine the T02 wire build with Go client and trace results |
| D30 | `423c415dd785` plus the [soak package](../nix/microvms/soak.nix) and [extended package](../nix/microvms/extended.nix) | Same as D20 | Same as D09 | Same toolchain as B01 | T12 development builds, one KVM job at a time |
| D31 | `5f4b1c4b9332` plus the [fast target](../nix/microvms/fast.nix), per-case Nix builds and dedicated probe port | Same as D20 | Same as D09 | Same toolchain as B01 | First timing comparison, both C and Go records forwarded by threads |
| D32 | D31 with synchronous Go diagnostics on ttyS2 | Same as D20 | Same as D09 | Same toolchain as B01 | [Separate probe and console logs](../nix/microvms/guest.py), C record assembly retained |
| D33 | D32 with a [virtio serial port](../nix/microvms/runner.py) for probe writes | Same as D20 | Same as D09 | Same toolchain as B01 | Five handovers passed. Separate guest module paths broke TCP-006 startup |
| D34 | D33 with [both guest modules in one directory](../nix/microvms/handover.nix) | Same as D20 | Same as D09 | Same toolchain as B01 | Development timing runs with prebuilt kernels |
| D35 | D34 with a [virtio control port](../nix/microvms/runner.py) for modern guests | Same as D20 | Same as D09 | Same toolchain as B01 | Reference endpoints keep ttyS1 |
| D36 | D35 with the emulated PS/2 controller removed from debug endpoints | Same as D20 | Same as D09 | Same toolchain as B01 | Non-debug guests retain their usual device lists |
| D37 | `b5202a7` plus the PR 36 review changes | Same as D20 | Same as D09 | Same toolchain as B01 | Per-builder lock, distinct lab names, run IDs and a bounded wait for virtio ports |

The ordered patch hashes for B01 through D02 (first nine entries of the
[current manifest](../upstream/patches/linux/SHA256SUMS)) have
manifest SHA-256 `d6bafeccb059092b00b45dbb2c6c2379777429df9f4544f56f466317e1608e3a`.
Patch 9 adds the peer nonce size. Retain the former 40-byte query
as a negative input alongside the new 43, 44 and 45-byte cases.

### Baseline evidence

B01 ran on a KVM-capable Nix builder. The stock, disabled and enabled
images, their effective configs, compiler version, Nixpkgs revision and
ordered patch files are recorded in
`/nix/store/34mdpg6jpx9pchnabxbkphb2zw5lz893-ilnp-handover-kvm`.
See `build.json`, `kernels.sha256`, `*.config` and `series/`. The verifier
was `/nix/store/m5lvgcx6raib62snzm8fgykdxjz6zb06-ilnp-trace-0.1.0-dev/bin/ilnp-trace`.

| Effective config | SHA-256 |
|---|---|
| Stock | `a9be99bf4e84602b59899b0362ef44a003c92794b045bac2ae87d369c941e2b4` |
| Disabled | `3f5d22863fc777b06fbb5c62469f7712510bcc8cfc761e8207ad7c895c2fd8cc` |
| Enabled | `1a8a41b01827fa7cc383606c135916db581a9b29f132202b0ef9bc901ac61304` |

| B01 L11 check | Result | Evidence in the output |
|---|---|---|
| T01 stock | Pass | ipv6 stopped the original stream and verified fresh connections |
| T02 disabled | Pass | ilnp/disabled returned ENOPROTOOPT on both endpoints |
| T03 Go single link | Pass | go, 4 B, 33 packets, 10 markers |
| T04 C handover | Pass | c-handover, 12 B, 220 packets, 21 markers |
| T05 Go forward | Pass | go-handover, 4 B, 717 packets, 43 markers |
| T06 Go delayed reuse | Pass | go-reuse, 4 B, 2327 packets, 55 markers |
| T07 Go two streams | Pass | go-two, 12 B, 1535 packets, 86 markers |
| T08 ordinary TCP and UDP | Pass | Paired echo and UDP markers checked in client.jsonl and router.jsonl |
| T09 independent replay | Pass | Each strict directory replayed with its recorded nonce size and matched both verification.json and result.json |

SHA-256 of the sorted 35-capture manifest is
`4f34e1914a519ef6a3389343b9e1639a5c2c0654ebb5ef2f091483eb99de6128`.
To reproduce it, run `LC_ALL=C find ipv6 ilnp -name '*.pcap' -print0 | LC_ALL=C sort -z | xargs -0 sha256sum | sha256sum`
from the output directory with GNU coreutils.

## Acceptance

Record a separate verdict per target. The first four cover the required
candidate checks. Track endurance and debug outcomes separately. Finish
with L11 on the same revisions.

| Target | Required result | State | Run ID |
|---|---|---|---|
| `test-ilnp-unit` | All selected Go rows and TAP names pass with no skips | Pass on development build | W04, X07 |
| `test-ilnp-contract` | Expected errors, negotiated state and ordinary reachability agree | Pass on development build | S13, X07 |
| `test-handover-kvm` | Nine checks and independent replay of all strict traces | Pass on development build | K11, K12, K13 |
| `test-ilnp-extended` | Every required flow and scheduled event accounted for, clean teardown | Pass on development build | X01, X07 |
| `test-ilnp-soak` | 100 continuous moves, 32 schedules, 100 clean cycles within four hours | Pass on development build | E08, E11, E14 |
| `test-ilnp-debug` | All required KUnit, stress, C handover and SOAK-004 cases pass without diagnostics | Pass on development build | E06, E13 |

## Findings and regressions

Use IDs F001 onward. Record severity, exact variant, candidate, expected
and observed outcomes and the smallest reproducible schedule. Link the
original run even after resolution. Reopen on recurrence.

| Finding | Severity and state | Variant and candidate | Expected | Actual | Run and reproduction | Issue and fix | Regression and verification |
|---|---|---|---|---|---|---|---|
| F001 | Medium, harness, fixed | K01 go-reuse | Complete client peer address | Serial read stopped after `2001:db8:1140:1000:` on r2. The completed log and marker showed the correct path. | K01 frame 142 and P01 MOVE-001/go-4. H02 splits a line during a read | Require fresh complete lines for each cookie | [EndpointTest](../nix/microvms/test_runner.py), P02 |
| F002 | Medium, harness, fixed | D09 KUnit client boot | Complete KTAP records | Knot startup text interrupted the SESSION-004 results despite the kernel reporting 125 passes | S02, three virtual CPUs, C handover | [Send Knot logs through /dev/kmsg](../nix/microvms/handover.nix) so printk serializes the records | S05 wire check, both endpoints passed strict parsing |
| F003 | Low, harness, fixed | D09 ROUTE-002 | Lookup reports unreachable | Guest iproute2 rejected the protocol name without a protocols database | S03, first B lookup | [Use the TCP protocol number](../nix/microvms/guest.py) | S04 reached the routing table |
| F004 | Medium, harness, fixed | D10 ROUTE-002 | Explicitly unreachable B | The automatic priority put table 101 ahead of the temporary rule | S04 and S05, first B lookup | [Set source rule priorities explicitly](../nix/microvms/runner.py) | S06 and S07, recorded rules and two failed lookups before successful restoration |
| F005 | Low, harness, fixed | D11 LU-005 | Same packet total in timeout and final reports | 307 and 308 after a delayed TCP ACK | S06, compare timeout.json with verification.json | [Read the closed capture](../nix/microvms/runner.py) and [require equal counts](../nix/microvms/locators.py) | [Regression test](../nix/microvms/test_locators.py) rejects 307 vs 308. S08 replay counted 313 in both |
| F006 | Medium, harness, fixed | D14 LU-005 and strict C handover | Unbroken C sequence reports | A guest command prefix split the line before records 34, 20 and 38. Both peers logged identical digest histories | S09, compare client and server logs | [Write each diagnostic in one call](../nix/microvms/guest.py) | [GuestLogTest and StreamTest](../nix/microvms/test_streams.py) enforce single writes and reject interrupted records. S10 passed both repeats |
| F007 | Medium, harness, fixed | D15 c-two, 4 B | Separate C records per listener | A digest line interrupted a socket query after byte 128 | P05, port 9002 record 28 | [Read each C probe through its own pipe](../nix/microvms/guest.py) before writing to the console | [Split query test](../nix/microvms/test_streams.py) and P06, six two-stream runs |
| F008 | Medium, lab timing, open | D16 concurrent LU-005 | Active echo gap at most five seconds | Record 61 took 5.258 s between router interfaces. The C server stopped after record 60 | U02, simultaneous KVM targets and direct runs | [Isolate the repeat](../nix/README.md#linux-handover-lab) with unchanged budgets | S11, identical locator derivation with one build job. Cause of the forwarding delay remains uncertain |
| F009 | High, TCP throughput, fixed | D17 TCP-006 | Drain 262,144 bytes within eight seconds | 56,800 bytes with 4-byte nonces and 56,480 with 12-byte nonces | N01, 8 KiB receive buffer and 500 ms read pause | [Disable GSO at strict opt-in](../upstream/patches/linux/0015.patch) | [N02, both directions on two builds](#tcp-and-mtu-evidence) |
| F010 | Medium, harness, fixed | D20 TCP-005 at both sizes | Drain and echo before server FIN | Server queried negotiation in CLOSE_WAIT and aborted with unread data | N04, link 0 → 1, 4096-byte write and FIN | Check negotiation during established traffic. Account for FIN on the last segment | N05, both directions fully drained and replayed |
| F011 | Medium, harness, fixed | D20 MULTI-004/16, 12 B | Verify the overlap update with every echo accounted for | Live comparison timed out with a packet in transit. Closed captures matched across links but contained unfinished echoes | N04, 16 ports from 9002 | Drain all clients before comparing captures and release them afterwards | N05, all six scaled runs plus the 16-flow repeat |
| F012 | Medium, verifier, fixed | Intermediate D21 MTU-004/1281, 12 B | Verify timestamped segments including retransmissions | Rejected the last reverse segment on A with a timestamp and a duplicate SACK | One 4096-byte block, repeated final segment | Accept a timestamp followed by one to three aligned SACK blocks with exact lengths | [Option table](../internal/ilnpwire/controls_test.go), 39-packet prefix replay and N05 |
| F013 | Medium, harness, fixed | Initial D23 calibration, 4 and 12 B | Only the marked request is lost | The server stopped before the final TCP ACK arrived. The queue reported connection refused | Q01, pause immediately after the last marker | [Keep the server capture open for 250 ms after pausing](../nix/microvms/runner.py) | Q02 and Q03, exactly one missing packet each at both sizes |
| F014 | Medium, harness, fixed | D30 KASAN MOVE-008, 4 B | Complete peer address in every socket query | Kernel messages interrupted frame 89 after `peer=2001:`. The live check treated the fragment as a separate address | E09, client.log during the cut | Separate probe records from kernel console output and preserve every query | E10 and E13, both KASAN sizes |
| F015 | Medium, harness, fixed | D31 MULTI-004/16, both sizes | Current socket queries at each marker barrier | Probe readers still forwarded old queries after the kernel committed the new address | X02, concurrent 16-stream labs | Write Go records directly to a private virtio port. Retain the pipe for split C writes | H23, X04 and [probe destination tests](../nix/microvms/test_streams.py) |
| F016 | Medium, harness, fixed | D34 KCSAN MOVE-008, both sizes | No FIN during final verification | The server read deadline expired while the controller collected three kernel logs over UART | E10, after the last echo | Move guest commands and log collection to a separate virtio port | E13 and [control channel tests](../nix/microvms/test_streams.py) |
| F017 | Medium, outside ILNP, open | D34 and D35 KCSAN boots | No kernel diagnostics | KCSAN reported a PS/2 driver race in `ps2_do_sendbyte / ps2_interrupt` during boot | E10 and E12, records 390 and 388 | Omit the unused device on debug endpoints and retain all diagnostic checks | [Debug kernel evidence](#debug-kernel-evidence) |
| F018 | High, handover, fixed on C03 | D35 MOVE-004-go-12 | Echo on link 3 before withdrawing link 2 | Client timed out after frame 148. Server saw frame 149, then sent and retransmitted its echo on link 2 | X05, two jobs, seed 17 | Patches 18–20 accept nonce-authenticated old-local data after the ACK on its prior interface. The packaged delayed-echo regression and both MOVE-004 sizes pass; C03 extended and L11 pass | [R02–R04 and C03](#execution-history) |

## Execution history

Use a new ID for every attempt, including interrupted runs. Save commands,
kernel configs, resolved schedules, logs, traces and hashes in the
[run artifacts](linux-ilnp-testing-design.md#verdicts-and-regression-workflow).
Record actual results per layer in the linked artifact.

| Run and UTC date | Candidate | Target or variants | Seed and command | Result and first failed barrier | Evidence and hashes |
|---|---|---|---|---|---|
| B01 · 2026-12-25 | B01 | L11 | `nix build path:.#test-handover-kvm path:.#ilnp-trace --no-link --print-out-paths` | Nine checks passed | [Baseline evidence](#baseline-evidence) |
| K01 · 2026-12-25 | D01 | L11 rerun | `nix build path:.#test-handover-kvm --keep-failed` | Failed in go-reuse at r2 query, F001 | `/nix/store/r87kqws27379v502r91akmjkvcq475lg-ilnp-handover-kvm/ilnp/go-reuse` |
| K02 · 2026-12-25 | D02 | L11 rerun after F001 | Same command as B01 | All nine passed and all five strict directories replayed | See below |
| H02 · 2026-12-25 | D01 repair | Host checks | Same command as H01 | Initial partial-record test exposed CRLF handling. All 12 passed after correction. | [Runner tests](../nix/microvms/test_runner.py) |
| H01 · 2026-12-25 | D01 | Runner | `python3 -B -m unittest discover -s nix/microvms -v` | 9 passed including expected refusals | [Fixtures and assertions](../nix/microvms/test_runner.py) |
| G00 · 2026-12-25 | D01 development | TRACE-004/4194303 | `go test ./internal/ilnpwire` | Test helper failed while padding a one-byte payload | Corrected odd-length sum in reseal and added a 31+1 split |
| G01 · 2026-12-25 | D01 | WIRE, NID and TRACE Go rows | `go test -count=1 . ./ilnpv6 ./internal/ilnpwire` | 61 named Go variants passed including the G00 rerun. 33 Go-only verdicts, 28 pending KUnit | [31 Scapy fixtures](../ilnpv6/testdata/fixtures.txt) and [trace cases](../internal/ilnpwire/handover_test.go) |
| P01 · 2026-12-25 | D01 | T08-T01 | 17, `--mode paths` for both nonce sizes | 11 passed. Server query incomplete at r1 in MOVE-001/go-4, F001 | paths-4 and paths-12 |
| P02 · 2026-12-25 | D02 | T08-T01 | 17, `--mode paths` for both nonce sizes | 12 passed. Replayed every case twice and checked all artifact hashes | fixed-4 and fixed-12 |
| H03 · 2026-12-25 | D02 plus debug log reader adjustment | Runner | Same command as H01 | 13 passed. Both KASAN and KCSAN boot messages can appear between KTAP headers. All six archived endpoint logs now parse | [KUnitTest](../nix/microvms/test_runner.py) |
| W01 · 2026-12-25 | D03 | T02 | `nix build path:.#test-ilnp-wire --no-link --print-out-paths -L` | 45 Go and 34 KUnit variants passed. C handover had 229 packets, 21 markers and two exchanges | [W01 evidence](#wire-and-identity-evidence) |
| H04 · 2026-12-25 | D03 | T01 and T02 | Same command as H01 | 18 tests passed including mismatched expected name, missing server row, wrong marker count and skipped Go test | [Runner](../nix/microvms/test_runner.py) and [report checks](../nix/microvms/test_wire.py) |
| W02 · 2026-12-25 | D03 with H04 fixtures | T02 repeat and Nix checks | W01 plus handover-runner, nix-fmt and test-go-unit | All passed, 51 T02 rows, 159 packets, 21 markers and two exchanges | [W02 evidence](#wire-and-identity-evidence) |
| G02 · 2026-12-25 | D04 | T07-T03 | `go test -count=1 . ./ilnpv6 ./internal/ilnpwire ./cmd/ilnp-probe` | Sandbox denied probe loopback. Rerun with loopback passed all four packages, including all 65 named Go variants | [Trace replay](#trace-replay-evidence) |
| A01 · 2026-12-25 | D05 | T03 | `nix build path:.#test-ilnp-contract --no-link --print-out-paths -L` | All 31 passed. Replayed C trace and checked artifact hashes | [Socket contract evidence](#socket-contract-evidence) |
| K03 · 2026-12-25 | D05 | L11 | Same KVM target as K02 | Nine checks and all five strict replays passed, including ordinary IPv6 controls | [Socket contract evidence](#socket-contract-evidence) |
| H05 · 2026-12-25 | D05 | Host checks | Nix handover-runner, test-go-unit, nix-fmt, statix and deadnix | All passed, including 23 runner tests | [Contract tests](../nix/microvms/test_contract.py) |
| H06 · 2026-12-25 | D06 | Host checks | Nix handover-runner and test-go-unit | Passed, 25 runner tests including missing public API evidence and missing return echo | [Host checks](../nix/microvms/test_runner.py) |
| G03 · 2026-12-25 | D06 | T10-T02 | `go test -race -count=1 -json ./ilnpnet ./resolver` | Loopback unavailable in sandbox. Host passed all 12 GO rows and `go test -count=1 ./...` | [Go and ordinary IPv6 evidence](#go-and-ordinary-ipv6-evidence) |
| V03 · 2026-12-25 | D06 | T10 | `--mode go-ilnpnet` and `--mode go-ordinary`, nonce 4 | Both passed. Replayed both twice | [Go and ordinary IPv6 evidence](#go-and-ordinary-ipv6-evidence) |
| U01 · 2026-12-25 | D06 | T04-T02 and stress regression | `--mode c-timeout` and `--mode stress` | Five updates without replies, ten fresh echoes after timeout. Both namespace sizes passed | [Timeout evidence](#timeout-evidence) |
| A02 · 2026-12-25 | D06 | T03 repeat | Same target as A01 | All 31 passed again on the updated runner, 76 artifact hashes matched | [Socket contract evidence](#socket-contract-evidence) |
| K04 · 2026-12-25 | D06 | L11 and host checks | K03 plus H05 targets | Nine checks and all five strict replays passed. All 25 runner tests, Go unit tests and three Nix checks passed | [Socket contract evidence](#socket-contract-evidence) |
| W03 · 2026-12-25 | D07 | T02 and KUnit | Same target as W01, plus an isolated boot | All 51 passed. Both endpoints and isolated boot passed 110 cases | [Saved transcript](../nix/microvms/testdata/ilnp-cache-v3.ktap) |
| L01 · 2026-12-25 | D07 | T04 and ROUTE-004 | `nix build path:.#test-ilnp-locators --no-link --print-out-paths -L` | All 73 passed. Replayed the move and timeout twice | [Locator and time evidence](#locator-and-time-evidence) |
| A03 · 2026-12-25 | D07 | T03 repeat | Same target as A01 | All 31 passed and the C trace replayed twice | [Regressions](#locator-and-time-evidence) |
| K05 · 2026-12-25 | D07 | L11 and ROUTE-004 | Same target as K03 | Nine checks and five strict replays passed. Both endpoint queries showed B after withdrawal | [Regressions](#locator-and-time-evidence) |
| H07 · 2026-12-25 | D07 | Host checks | Same targets as H05 | All passed, including 28 runner tests | [Locator report tests](../nix/microvms/test_locators.py) |
| L02 · 2026-12-25 | D08 | Repeat T04 | Same as L01 plus Nix formatting, statix, deadnix and host tests | All 73 locator cases and 29 host tests passed | [Repeat evidence](#namespace-recreation-evidence) |
| NS01 · 2026-12-25 | D08 | T05 namespace fixtures | `--mode stress` with KUnit and regular enabled kernels | Passed both nonce sizes on both kernels, including interface reuse, reset and recreation | [Namespace evidence](#namespace-recreation-evidence) |
| S01 · 2026-12-25 | D09 | Kernel boot tests | `handover-kunit` with `kunit_shutdown=poweroff` and 3, 1, 3 virtual CPUs | All 125 passed on each boot | [Saved transcript](../nix/microvms/testdata/ilnp-cache-v4.ktap) |
| S02 · 2026-12-25 | D09 | T02–T05 and L11 | Combined Nix build with `--keep-going --keep-failed` | Wire transcript rejected at SESSION-004/255, F002. T04 and T05 could not start. All 31 socket and nine L11 checks passed independently | [Session evidence](#session-and-routing-evidence) |
| S03 · 2026-12-25 | D09 | NETNS-003 and ROUTE-002 | `--mode cancel` then `--mode c-route --nonce 12` | Both cancellations cleaned up. Route test inconclusive at first lookup, F003 | `/tmp/ilnp-t05-route12/result.json` |
| S04 · 2026-12-25 | D10 | Smoke and ROUTE-002 | `--mode smoke` then `--mode c-route --nonce 12` | Smoke passed. Lookup via table 101 succeeded unexpectedly, so the unreachable interval was inconclusive | `/tmp/ilnp-t05-retry12/result.json` |
| S05 · 2026-12-25 | D10 | Combined Nix build | Same as S02 with serialized DNS logging | Wire passed. Both interruptions cleaned up. ROUTE-002 reproduced the table 101 lookup with 4-byte nonces | `/nix/store/27yx0xpqd7nnd92pvnc1r4146psqsv0j-ilnp-sessions-kvm/route` |
| S06 · 2026-12-25 | D11 | T02–T05, host tests and L11 | `nix build path:.#test-ilnp-sessions path:.#test-ilnp-locators path:.#test-ilnp-contract path:.#test-handover-kvm --no-link --print-out-paths -L` | All 22 session cases, 51 wire, 73 locator, 31 socket and nine L11 checks passed. Replay found F005 in the timeout diagnostics | [Session evidence](#session-and-routing-evidence) |
| S07 · 2026-12-25 | D11 | Repeat ROUTE-002 | `nix run path:.#test-handover-kunit -- --mode c-route --nonce 12` | Failed lookups bracketed ten A echoes, then both endpoints moved to B | [12-byte repeat](#session-and-routing-evidence) |
| S08 · 2026-12-25 | D12 | Repeat S06 after F005 | Same targets as S06 plus runner, Go unit, Nix formatting, Statix and deadnix | All 177 T02–T05 rows and nine L11 checks passed. All 33 runner tests, Go and Nix checks passed | [Closed capture](#session-and-routing-evidence) |
| H08 · 2026-12-25 | D13 | Runner and verifier tests | Host unittest discovery, Nix Go unit, gofmt, vet and golangci-lint | 35 runner tests passed. Lint flagged a test fixture append. All checks passed after using slices.Concat | [Runner cases](../nix/microvms/test_runner.py), [listener cases](../internal/ilnpwire/handover_test.go), [directory cases](../cmd/ilnp-trace/main_test.go) |
| P03 · 2026-12-25 | D13 | T07-T01 and T07-T02 | Seed 17, four scheduled handovers and independent replay | Four passed. All five archived V02 and twelve P02 traces also matched twice | [Scheduled listeners](#scheduled-listener-evidence) |
| K06 · 2026-12-25 | D13 | L11 with scheduled port support | `nix build path:.#test-handover-kvm --no-link --print-out-paths -L` | All nine passed, including replay of five strict runs without a scenario file | [L11 evidence](#scheduled-listener-evidence) |
| H09 · 2026-12-25 | D14 | T07 and T10 | Race tests for the Go probe, trace tool, wire verifier, ilnpnet and resolver, plus host unittest discovery | Corrected a fixture that sent resume before the idle echo. All five packages, 12 named Go rows and 37 runner tests passed | [Control proof](../internal/ilnpwire/controls_test.go), [probe tests](../cmd/ilnp-probe/controls_linux_test.go) |
| P04 · 2026-12-25 | D14 | Initial calibration | Go controls at both nonce sizes, C at 4 B and two C streams at 12 B | All four passed and replayed twice | [Stream controls](#stream-control-evidence) |
| S09 · 2026-12-25 | D14 | T02–T05 | S08 targets plus Go formatting, vet and lint | Wire and session checks passed. F006 stopped the contract and locator checks during C log reconciliation | [Failed runs](#stream-control-evidence) |
| K07 · 2026-12-25 | D14 | L11 | Same target as K06 | All nine checks and five strict replays passed. Replayed the 21 archived V02, P02 and P03 traces twice | [Stream controls](#stream-control-evidence) |
| H10 · 2026-12-25 | D15 | Host and Nix checks | Runner, Go unit, format, vet, lint, Nix format, Statix and deadnix | 41 runner tests and all checks passed | [Stream tests](../nix/microvms/test_streams.py) |
| S10 · 2026-12-25 | D15 | Repeat S09 after F006 | Same targets and independent replay | All 177 T02–T05 variants passed. Both C runs that exposed F006 produced contiguous transcripts | [Stream controls](#stream-control-evidence) |
| K08 · 2026-12-25 | D15 | L11 | Archived V02, P02 and P03 replay and unchanged L11 | All 21 previous traces matched twice, nine L11 checks passed and all five strict captures replayed | [Stream controls](#stream-control-evidence) |
| P05 · 2026-12-25 | D15 | T07-T02 | Go controls, one and two C flows, both nonce sizes | Five passed. Two C streams at 4 B exposed F007 | [Stream controls](#stream-control-evidence) |
| V04 · 2026-12-25 | D15 | T10 | go-ilnpnet and go-ordinary with nonce 4, K08 controls and H09 Go rows | Both guest runs passed and replayed twice | [Stream controls](#stream-control-evidence) |
| M01 · 2026-12-25 | D15 | T06-T03 | Seed 17, two.json at 12 B, close.json and idle.json at both sizes | All five passed and replayed twice | [Shared flows](#stream-control-evidence) |
| U02 · 2026-12-25 | D16 | LU-005 under concurrent load | S10 targets with four Nix jobs alongside direct KVM tests | Failed after the five-second echo budget expired. Preserved both router captures and endpoint logs | F008, `/tmp/ilnp-t07-d16-timeout-fail/` |
| H11 · 2026-12-25 | D16 | Host and Nix checks | Runner, Go unit, format, vet, lint, Nix format, Statix and deadnix | 42 runner tests and all checks passed | [Stream tests](../nix/microvms/test_streams.py) |
| S11 · 2026-12-25 | D16 | Repeat S10 after F007 | Rebuilt LU-005 in isolation after U02. Replayed all four reports | All 177 T02–T05 variants passed | [Stream controls](#stream-control-evidence) |
| K09 · 2026-12-25 | D16 | T07 exit | Archived V02, P02 and P03 replay and unchanged L11 | All 21 previous traces matched twice, nine L11 checks passed and all five strict captures replayed | [Stream controls](#stream-control-evidence) |
| P06 · 2026-12-25 | D16 | T07-T02 | Go controls, one and two C flows, both nonce sizes | All six passed, plus four additional c-two runs. The C digests matched both peers and packet replay | [Direct runs](#shared-session-evidence) |
| V05 · 2026-12-25 | D16 | T10 exit | go-ilnpnet and go-ordinary with nonce 4, K09 controls and H09 Go rows | Both live runs and both replays passed | [Direct runs](#shared-session-evidence) |
| M02 · 2026-12-25 | D16 | T06-T03 | Seed 17, two.json at 12 B, close.json and idle.json at both sizes | All five passed with two initial connections, shared updates and original cookies | [Shared flows](#shared-session-evidence) |
| N01 · 2026-12-25 | D17 | TCP-006 | Direct run, isolated MTU rows and diagnostic repeat on the enabled kernel | TCP-006 failed at both sizes. Ordinary IPv6 drained the same 256 KiB. All 14 isolated MTU rows passed | [F009 evidence](#tcp-and-mtu-evidence) |
| H12 · 2026-12-26 | D18 | Host and Nix checks | Same targets as H11, Linux checkpatch and patch manifests | 51 runner tests passed, all checks passed, all three kernels built | [TCP tests](../nix/microvms/test_tcp.py) |
| N02 · 2026-12-26 | D18 | T06-T01 and T06-T02 | `nix build path:.#test-ilnp-tcp --no-link --print-out-paths` | 23 plan rows passed, 36 namespace pairs per build, 125 KUnit results | [TCP and MTU](#tcp-and-mtu-evidence) |
| S12 · 2026-12-26 | D18 | T02–T05 | Same targets as S11, one Nix build job | All 177 variants passed. Rechecked hashes and replayed the live runs | [D18 outputs](#tcp-and-mtu-evidence) |
| K10 · 2026-12-26 | D18 | L11 | `test-handover-kvm` and independent replay | Nine checks passed, all five strict traces matched. Replayed 21 archived runs | [D18 outputs](#tcp-and-mtu-evidence) |
| M03 · 2026-12-26 | D18 | T06, T07 and T10 regressions | Two-flow schedule at 12 B, close and idle at both sizes, Go controls, C single and double at both sizes, Go API and ordinary controls at 4 B | 13 passed, result hashes checked and captures replayed twice | [D18 outputs](#tcp-and-mtu-evidence) |
| P07 · 2026-12-26 | D18 | T08-T01 | Seed 17, `--mode paths` at both nonce sizes | All twelve schedules and two replays each passed. 38 moves, 540 marked echoes, 76 exchanges and a maximum echo gap of 168.415 ms | [D18 outputs](#tcp-and-mtu-evidence) |
| H13 · 2026-12-26 | D19 | Host and Nix checks | Go unit, vet, lint and formatting, host runner, Nix formatting, statix and deadnix | 56 host tests and all checks passed. Five race-detector repetitions passed for the Go bulk and stream controls. Replayed the 25 M03 and P07 captures twice | [Routed checks](../nix/microvms/test_routed_mtu.py) |
| N03 · 2026-12-26 | D19 | T06-T02 | `test-ilnp-tcp` with one Nix build job | All 27 rows passed, including eight routed runs with 206 marked echoes and 16 acknowledged updates. Verified both namespace builds and all 125 KUnit results | [Routed MTU](#routed-mtu-evidence) |
| N04 · 2026-12-26 | D20 | T06 initial trials | Both stream sizes and 16 ports with 12-byte nonces | C passed twice. TCP-005 and the 16-stream run exposed F010 and F011 | [Stream and session evidence](#stream-and-session-evidence) |
| H14 · 2026-12-26 | D21 | Host and Nix checks | Go unit, race, vet, format and lint, runner, Nix format, Statix and deadnix | 63 host tests, five focused race repetitions and all checks passed | [Runner cases](../nix/microvms/test_streams.py) |
| N05 · 2026-12-26 | D21 | T06 | `test-ilnp-tcp` with one build job | All 36 rows passed across two namespace builds and 24 routed labs. Replayed each routed capture twice | [Stream and session evidence](#stream-and-session-evidence) |
| S13 · 2026-12-26 | D21 | T02–T05 | Wire, socket, locator and session targets | 177 rows passed. All 125 KUnit cases matched | [Stream and session evidence](#stream-and-session-evidence) |
| K11 · 2026-12-26 | D21 | L11 | `test-handover-kvm` and replay | All nine checks and both replays of each strict capture passed | [Stream and session evidence](#stream-and-session-evidence) |
| H15 · 2026-12-26 | D22 | Host checks and offline replay | Host runner, Nix format, Statix and deadnix | 70 tests passed. Recomputed all 36 T06 results unchanged. Rejected 16 altered copies of P08 evidence | [Path cases](../nix/microvms/test_overlap.py) |
| P08 · 2026-12-26 | D22 | T08-T02 | Seed 17, `--mode overlap`, 4 and 12 bytes | Four live runs passed. Replayed those and the twelve P07 runs twice | [Overlap and stationary evidence](#overlap-and-stationary-evidence) |
| P09 · 2026-12-26 | D22 | T08 | `nix build path:.#test-ilnp-paths --no-link --print-out-paths -L` | All 16 fresh runs, build replay and two additional offline replays passed | [Overlap and stationary evidence](#overlap-and-stationary-evidence) |
| Q01 · 2026-12-26 | D23 | T09-T01 | Seed 17, `--mode calibrate`, both sizes | Both runs failed during guest shutdown. Two packets missing at s0 including the delayed TCP ACK, F013 | [Queued delivery evidence](#queued-delivery-evidence) |
| Q02 · 2026-12-26 | D23 | T09-T01 and MOVE-012 | Seed 17, `--mode calibrate` and `--mode reorder` | All four passed after the drain interval and correction of the calibration marker total | [Queued delivery evidence](#queued-delivery-evidence) |
| Q03 · 2026-12-26 | D23 | T09-T01 and MOVE-012 | `nix build path:.#test-ilnp-delivery --no-link --print-out-paths -L` | Four fresh runs passed. Replay rejected both copies missing one scheduled drop | [Queued delivery evidence](#queued-delivery-evidence) |
| H16 · 2026-12-26 | D23 | Host and offline checks | Go suite, five targeted race runs, vet, lint, Nix format, Statix, deadnix, host runner | 75 host tests passed. Replayed Q02 and Q03 twice each and rejected 16 additional altered copies per batch. Matched P09 and N05 reports | [Go table](../internal/ilnpwire/delivery_test.go), [runner table](../nix/microvms/test_delivery.py) |
| Q04 · 2026-12-26 | D24 development | T09-T02 | Seed 17, `--mode recovery` | Ten direct runs passed, 3,804 packets at rs and 274 marked echoes | [Locator recovery evidence](#locator-recovery-evidence) |
| Q05 · 2026-12-26 | D24 | T09-T01, T09-T02 and MOVE-012 | `nix build path:.#test-ilnp-delivery --no-link --print-out-paths --max-jobs 1 -L` | Fourteen fresh runs passed. Eight replays missing a drop were rejected | [Locator recovery evidence](#locator-recovery-evidence) |
| H17 · 2026-12-26 | D24 | Host tests and offline replay | Go suite, five targeted race runs, vet, lint, Nix format, Statix, deadnix and 79 runner tests | Passed after making synthetic markers distinct across record boundaries. Replayed Q04 and Q05 twice, rejected 40 additional altered copies per batch and matched all 44 archived N05, P09 and Q03 routed runs | [Go cases](../internal/ilnpwire/recovery_test.go), [runner cases](../nix/microvms/test_recovery.py) |
| Q06 · 2026-12-26 | D25 development | T09-T03 | Seed 17, `--mode conditions`, both sizes | Eight fresh runs passed with 1,785 packets at rs, 188 marked echoes and 16 exchanges | [Link condition evidence](#link-condition-evidence) |
| Q07 · 2026-12-26 | D25 | T09 | `nix build path:.#test-ilnp-delivery --no-link --print-out-paths --max-jobs 1 -L` | Both calibrations and 20 variants passed. Replay rejected all eight copies missing a drop | [Link condition evidence](#link-condition-evidence) |
| H18 · 2026-12-26 | D25 | Host tests and offline replay | Go suite, five targeted race runs, vet, lint, Nix format, Statix, deadnix and 83 runner tests | Passed. Replayed Q06 and Q07 twice, rejected 32 additional edits per batch and reproduced 54 archived N05, P09 and Q05 routed runs | [Go cases](../internal/ilnpwire/conditions_test.go), [runner cases](../nix/microvms/test_conditions.py) |
| E01 · 2026-12-26 | D26 | T11-T02 | `test-handover-vm --mode cycles`, then `--mode stress` in a fresh guest | 100 clean cycles in 7.538 s, then both sizes passed namespace stress | [Namespace cycling evidence](#namespace-cycling-evidence) |
| H19 · 2026-12-26 | D26 | Cycle replay and host tests | Nix runner, formatting, Statix and deadnix, offline replay | 87 tests passed. Two replays matched and seven altered transcripts failed | [Cycling cases](../nix/microvms/test_cycles.py) |
| E02 · 2026-12-26 | D27 development | T11-T01 | `--mode endurance` | 100 moves in 791.632 s, 1,110 distinct echoes and 200 acknowledged updates on the original socket pair | [Long run](#endurance-and-seeded-evidence) |
| E03 · 2026-12-26 | D27 development | T11-T01 | `--mode seeded` | 32 fresh runs, 128 moves and 2,592 distinct echoes across 48 flows | [Seeded runs](#endurance-and-seeded-evidence) |
| E04 · 2026-12-26 | D27 | T11-T01, T11-T02 | Nix runner with saved seed 31, then `--mode cycles` | 108 new markers on the same route and another 100 clean cycles | [Rerun](#endurance-and-seeded-evidence) |
| H20 · 2026-12-26 | D27 | Host and replay checks | Go suite, five targeted race runs, vet, lint, Nix format, Statix, deadnix, 91 runner tests | Two complete replays matched. Rejected 35 altered copies and reproduced 62 archived routed runs | [Chunk tests](../internal/ilnpwire/chunks_test.go), [runner tests](../nix/microvms/test_soak.py) |
| E05 · 2026-12-26 | D28 development | T11-T03 | First serial debug matrix | Passed including in-build replay. The unlinked Nix output was no longer available for further checks | Repeated as E06 |
| E06 · 2026-12-26 | D28 | T11-T03 | `test-ilnp-debug` with an output link | 16 variants, 4 C controls, 28 endpoint boots and 12 stock router boots. All passed | [Kernel logs and recovery](#debug-kernel-evidence) |
| W04 · 2026-12-26 | D29 | T12-T01 | `test-ilnp-unit` | 77 Go results and 125 KUnit names on each endpoint. 170 distinct plan rows | [Unit report](#unit-target-evidence) |
| H21 · 2026-12-26 | D28, D29 | T11-T03, T12-T02 | 100 host tests, targeted Go tests, Nix format, Statix, deadnix and replay | Both reports reproduced twice. Rejected 26 altered debug copies and four incomplete Go logs. Eight archived link conditions and 34 endurance cases replayed | [Debug tests](../nix/microvms/test_debug.py), [unit report tests](../nix/microvms/test_unit_report.py) |
| E07 · 2026-12-26 | D30 development | T12-T02 | Initial `test-ilnp-soak` | Inconclusive. Stopped after 12 moves when archived replay exposed an integer versus string port key mismatch | [Replay correction](#packaged-soak-evidence) |
| E08 · 2026-12-26 | D30 | T12-T01, T12-T02 | `test-ilnp-soak`, fresh guests | All 34 variants passed in 2109.174 s. Read-only replay passed, seven altered copies rejected | [Packaged soak evidence](#packaged-soak-evidence) |
| X01 · 2026-12-26 | D30 | T12-T01, T12-T02 | `test-ilnp-extended`, one build job | 286 variants passed. Repeated replay matched byte for byte and rejected 14 modified copies | [Extended target evidence](#extended-target-evidence) |
| E09 · 2026-12-26 | D30 | T12-T02 | Serial `test-ilnp-debug` repeat | Inconclusive. The KASAN client log split a peer address. KCSAN and the subsequent L11 run did not start | F014, `kasan/MOVE-008-4/client.log` |
| H22 · 2026-12-26 | D31 | T12 | Five live fast scenarios, offline replay and report rebuild | All passed. Nine truncated copies rejected. Rebuilding the report reused all five runs | [Development test timings](#development-test-timings) |
| X02 · 2026-12-26 | D31 | T12 | First two-job extended comparison | Stopped after both 16-stream runs returned stale client queries. The two endpoint logs and the marker barriers are separate data sources | F015, MULTI-004/16 |
| H23 · 2026-12-26 | D32 | T12 | Isolated MULTI-004/16 retries | Passed both nonce sizes. Echo gaps peaked at 2.084104 and 0.729573 s | F015 |
| X03 · 2026-12-26 | D33 | T12 | Fast and extended targets | Fast passed. TCP-006 stopped before traffic because Python resolved the guest script outside the directory containing stress.py | [Guest module layout](../nix/microvms/handover.nix) |
| H24 · 2026-12-26 | D34 | T12 | Fast build and offline replay | Six flows, 225 markers and 22 exchanges. Rejected nine damaged copies | [Development test timings](#development-test-timings) |
| H25 · 2026-12-26 | D34 | T12 | Ordinary flake checks and all-system evaluation | All 23 x86_64 Linux checks passed, including 114 runner tests. Evaluated both ARM platforms without builds | [Host checks](../nix/README.md#checks) |
| X04 · 2026-12-26 | D34 | T12 | Two-job extended run after H24 | All 286 variants passed. The combined report matched on replay. Rejected 14 altered copies | [Extended target evidence](#extended-target-evidence) |
| E10 · 2026-12-26 | D34 | T12 | Serial debug repeat | Failed both KCSAN MOVE-008 traces after the last echo and one KCSAN stress boot. KASAN MOVE-008 passed at both sizes | F016, F017 |
| E11 · 2026-12-26 | D35 | T12 | Serial soak and replay | All 34 cases passed in 1284.850 s. Seven modified copies rejected | [Packaged soak evidence](#packaged-soak-evidence) |
| K12 · 2026-12-26 | D35 | L11 | `test-handover-kvm` and independent replay | Nine checks passed in the regression suite. All five strict traces matched both recorded verdicts | [Development test timings](#development-test-timings) |
| H26 · 2026-12-26 | D35 | T12 | Fast, host and offline verification | Five runs in 91.135 s with prebuilt images. Offline replay took 0.30 s and rejected nine damaged copies. 115 host tests passed | [Development test timings](#development-test-timings) |
| E12 · 2026-12-26 | D35 | T12 | Debug repeat using virtio control | The server deadline held. KCSAN reported the PS/2 race during the 12-byte MOVE-008 boot and failed the run | F017 |
| X05 · 2026-12-26 | D35 | T12 | Extended with two jobs | One of 73 fresh labs failed. The client timed out on the third move before delayed reuse | F018 |
| H27 · 2026-12-26 | D36 | T12 | Ordinary flake checks and all-system evaluation | All 23 checks passed, including 116 runner tests. All three systems evaluated | [Channel and device tables](../nix/microvms/test_streams.py) |
| E13 · 2026-12-26 | D36 | T12 | Serial debug run and offline replay | All 16 variants passed. Verified all 40 kernel logs and rejected 26 altered copies | [Debug kernel evidence](#debug-kernel-evidence) |
| X06 · 2026-12-26 | D35 | T12 | Isolated retry of X05 | Rebuilt one lab and two reports in 77.795 s. All 286 variants passed and replay matched | F018 was still open at X06 |
| H28 · 2026-12-26 | D36 | T12 | Serial fast run and replay | Five fresh runs in 95.798 s. Replay took 0.29 s and rejected nine damaged copies | [Development test timings](#development-test-timings) |
| X07 · 2026-12-26 | D36 | T12 | Serial extended run after H28 | All 286 variants passed in 1124.747 s. Replayed 78 runs and rejected 14 modified copies | [Extended target evidence](#extended-target-evidence) |
| H29 · 2026-12-26 | D37 | T12 | Runner tests and Nix graph comparison | 120 runner tests passed. Two new run IDs each refreshed all 95 live builds while retaining the six kernels | [Review checks](#review-checks) |
| R01 · 2026-12-26 | D37 | Reference | Legacy ping and TCP | Both ttyS1 channels worked. The original guest panicked before its first preferred address in both attempts | [Reference experiment](../nix/README.md#reference-experiment) |
| E14 · 2026-12-26 | D37 | T12 | Fresh soak and offline replay | All 34 cases passed in 1299.274 s. Verified all 62 manifest entries and 894 per-run hashes | [Review checks](#review-checks) |
| K13 · 2026-12-26 | D37 | L11 | Fresh regression and independent replay | All nine checks passed. Five strict traces and both ordinary control paths matched | [Review checks](#review-checks) |
| H30 · 2026-12-26 | D37 | T12 | Fast with two Nix jobs alongside E14 and K13 | Five handovers passed. All 46 transcript intervals were disjoint | [Review checks](#review-checks) |
| C01 · 2026-12-27 | D37 pre-fix snapshot | T13 acceptance attempt | `nix run path:.#test-ilnp-campaign -- /tmp/ilnp-t13-VpeaQk/campaign`, run ID `2ff1c087-83fc-49ed-a6bc-62e27ccf5b31` | Unit, contract, extended and debug passed. Soak was interrupted to investigate F018, so this attempt is not accepted and L11 did not run | `/tmp/ilnp-t13-VpeaQk/campaign/campaign.jsonl` |
| C02 · 2026-12-27 | `fc143c0` before suite registration fix | T13 acceptance attempt | `nix run path:.#test-ilnp-campaign -- /tmp/ilnp-t13-VpeaQk/campaign-c02`, run ID `69a52bdd-4cb0-4a16-9bcf-9bc50c8c9ab3` | Unit and contract passed. Extended was interrupted after the optional late-echo target appeared in its dependency graph; its two extra results would violate the fixed 78-result count. This attempt is not accepted | `/tmp/ilnp-t13-VpeaQk/campaign-c02/campaign.jsonl` |
| C03 · 2026-12-27 | `3560ace`, pinned source `/nix/store/fg1s481rlf98cl309arnx01584pnrxl0-source` | T13 acceptance | Run ID `474a7a23-4485-473f-92f1-af19ae70cf15`, six serial targets | Unit, contract, extended 286/286, debug 16/16, soak 34/34 and nine L11 checks passed. Soak took 1268.234 s. Unit, extended, debug, soak and five strict L11 replays matched saved evidence; both fresh MOVE-004 sizes passed | `/tmp/ilnp-t13-VpeaQk/campaign-c03/campaign.jsonl` |
| R02 · 2026-12-27 | D37, then patches 18 and 19 | T13-T02, delayed echo | Private queue released six old-locator echoes 50 ms after the LU ACK on MOVE-001/go-12 | All three candidate states timed out at the first post-ACK echo. The old-local packet reached the client NIC. Diagnostic KVM showed that patch 18 alone misses session lookup; patch 19 reaches a later receive check. Patch 20 resolves the unbound old interface | `/tmp/ilnp-t13-VpeaQk/before-12`, `/tmp/ilnp-t13-VpeaQk/diagnostic4`, `/tmp/ilnp-t13-VpeaQk/final-12` |
| R03 · 2026-12-27 | Three-patch correction, local kernel `93b5a962` | T13-T02, permanent delayed-echo runner | `MOVE-001-go-4/12 --late-echo` released old-locator echoes after the ACK on the first move | Direct runs passed with one flow, 43 markers and six update exchanges. The packaged `test-ilnp-late-echo` passed at both sizes, each holding six echoes for at least 50 ms after ACK with matching packet replay | `/tmp/ilnp-t13-VpeaQk/project-4/result.json`, `/tmp/ilnp-t13-VpeaQk/project-12/result.json`, `/tmp/ilnp-t13-VpeaQk/late-target` |
| R04 · 2026-12-27 | Three-patch correction, local kernel `93b5a962` | T13-T02, original schedule | `MOVE-004-go-4/12` in isolation with the project runner | Both sizes passed with one flow, 55 markers, eight update exchanges and matching packet replay. C03 later repeated both cases in the complete campaign | `/tmp/ilnp-t13-VpeaQk/move004-4/result.json`, `/tmp/ilnp-t13-VpeaQk/move004-12/result.json` |

C03's journal SHA-256 is
`c10bae29c72cf8b0dfafe52936cd004ade4add2700188e84488889a6eaca0201`.
Its six output links resolve to these pinned paths. The launcher checked
each physical result file for the same run ID:

| Target | Result files | Output |
|---|---:|---|
| Unit | 1 | `/nix/store/g58xwinmnns10zkmvx7x7n307cjzld31-ilnp-unit` |
| Contract | 5 | `/nix/store/5fsn40bg89x992gwfmp4nbqmhyxiqh01-ilnp-contract-kvm` |
| Extended | 78 | `/nix/store/kwnb8xilp1rp99g9937xv48yj0129mal-ilnp-extended-kvm` |
| Debug | 16 | `/nix/store/2yyid4xs8zxyqhrf9zaiax4i4c53z4bb-ilnp-debug-kvm` |
| Soak | 34 | `/nix/store/5czq0v2r65ljbfn4nd154amk9pjxbs2d-ilnp-soak-kvm` |
| L11 | 7 | `/nix/store/66yihnky4wdi2p939s0dgcqzkca43j2s-ilnp-handover-kvm` |

Extended reports 185 P0 and 101 P1 variants. Debug adds 16 P2 variants
and soak adds 34 P2 variants, giving 336 scheduled variants. Unit and
contract evidence is shared with extended and counted once. L11 is an
additional nine-check regression gate. Its five strict trace replays
matched the recorded wire and application counts, including the two-flow
case; both ordinary control result files passed.

K02 output is `/nix/store/vj4mav02pya1k4a311bgcwccxcrpm2bf-ilnp-handover-kvm`.
The kernel and config hashes matched B01. The same manifest procedure
gave `e347c8293a896dcd7e5ab837ce111a87fb4288e8411a5c06d42d115b47df712d`.
The five strict runs matched B01 for flows, markers and exchanges.
The packet totals were 28, 151, 779, 2278 and 931 in B01 table order.
The replay binary was `/nix/store/jjqbllypkbqj2pwwzx30k1b20r0cgxh4-ilnp-trace-0.1.0-dev/bin/ilnp-trace`.

The Nix Go unit, Scapy, runner and Nix formatting checks passed with
K02. The Go unit log is `/nix/store/n59g20g7icx3dp433famrgrsivdy1l36-ilnp-go-test-go-unit`.
The affected packages also passed `go test -race -count=1 . ./ilnpv6 ./internal/ilnpwire`.
H03 changed only debug log parsing and its host test after the K02 and
P02 builds. These release guests do not enable KUnit. See [D28](#debug-kernel-evidence) for the later debug runs.

### Wire and identity evidence

[W01](../nix/README.md#wire-and-identity-tests) output is
`/nix/store/d3nf8xxrqg7jplhd7qp19if9a1ymjar7-ilnp-wire-kvm`.
The [client KTAP excerpt](../nix/microvms/testdata/ilnp-cache-v2.ktap)
includes all group subtotals. Both endpoints ran the five baseline tests
and four groups of 2 nonce, 27 update, 2 checksum and 3 path cases.
All 27 update inputs matched the independent Scapy fixtures before applying
the short-body and checksum-error changes. The host reader rejects the
old five-case log unless explicitly asked to check version 1.

| W01 artifact | SHA-256 |
|---|---|
| Ten-patch SHA256SUMS | `0174e1daea9a6fb0e5dd9069350972cdf1f08c62791600e5d54addabca6ee947` |
| KUnit kernel | `5b05b13129a513fa6d4377427adb420027401dab2e657dcbed0c1c843e520931` |
| kernel.config | `907d5e967da1e92abd93ec4f3fa0dffd371f49cbf137500dd4a5d5bc8a97b4ea` |
| variants.json | `f19c7a9b3d25024ab61d5d0f13f1d66cf091ea416d3e34133a512023b52c0c53` |
| handover/result.json | `e485ba2aacf105919e858a670de0e10b0e052943304b9655db88245f37bd1f80` |

W01 replay with `/nix/store/zzqbinkf8980x2wvq9m7zhscizvh6nrb-ilnp-trace-0.1.0-dev/bin/ilnp-trace`
matched verification.json. All 21 artifact hashes matched. The C probe
reported 79 queries on each endpoint, stable cookies and ports 48606 and
9002. Each end reported both nonce sizes as 12. The client locator changed
on both sides. The server locator stayed fixed. The switch took 6.146 s.
The largest client and server echo gaps were 107.499 and 107.906 ms.
The test used a KUnit kernel without sanitizers. K02 and P02 remain
historical release results on D02. Final acceptance still requires a
fresh run on the release candidate.

W02 repeated the handover using the same kernel and produced
`/nix/store/vfwdd5vbnjvy0xwi2k7ch85mc987kh2q-ilnp-wire-kvm`.
The client switched in 3.843 s with a maximum echo gap of 122.544 ms.
The variants.json SHA-256 is
`d0fb40e0a63f31b12425a9a0b28c9565a18829259434c2342865704faa5f8979`.

### Socket contract evidence

[A01](../nix/README.md#socket-contract-tests) ran on a KVM builder.
The output is `/nix/store/3v1f269bky1c0y1f63gpfvabjlbnj7gw-ilnp-contract-kvm`.
The 28 C cases used separate pairs of network namespaces. Each invalid
nonce size left the same descriptor available for a successful retry.
Both mixed-size endpoints rejected query lengths 0, 39, 40, 41 and 43.
Lengths 44 and 45 returned 44 bytes. Both addresses, both sizes, the
negotiated flag and the spare byte matched the reference. The full
per-case transcripts are in `variants.json`.

Stock IPv6 lost the original stream on the first cut and reached the
server on each new route. Both disabled endpoints returned ENOPROTOOPT.
The enabled strict client stayed unconnected to the plain listener
between two ordinary echoes on port 9002. An independent check of
`strict-errors/rs.pcap` found the strict SYN and its retry from port
43970 between the two ordinary handshakes. The server accepted only
the two ordinary connections. The strict C handover replay
matched 168 packets, 21 markers and two acknowledged exchanges. The
switch took 4.063 s and the maximum client echo gap was 126.033 ms.

| A01 artifact | SHA-256 |
|---|---|
| Eleven-patch SHA256SUMS | `17faf4e03fdb137d9a3720a6a0069b167d8adc3e214bf855dfed52bd6b3f42d8` |
| Disabled kernel | `85b9ed70f981a48f429c125f90d893859654f2e875f71a8fb94bc7a0768625a2` |
| Enabled kernel | `181e66b79a419d79a74c8d8f04fd41d0d04113c332940cdd5a1a5824981ae8c9` |
| variants.json | `3c14909de0b6c1bc97341adcf8930b41c2f1e27cc3e0070920cf9e283c984156` |
| abi/result.json | `efe297369f4099d72105c2a6a15b7771101d5c77b176dd7f5ddec38be1b921b3` |

K03 used the same three kernels in
`/nix/store/6j59mmb8ndffds2b3d5i145wb7nna12l-ilnp-handover-kvm`.
The 35-capture manifest SHA-256 was
`32af425b63ff2cd8168b0956ffa0946a7276a52e47ec84e2a45b1af7e4f6cc05`.
Offline replay matched all five strict results. The two-stream case
recorded 86 marked echoes and six exchanges. The longest client echo
gap across the suite was 311.729 ms during reuse.

A02 repeated the contract suite after adding the Go API and ordinary
stream modes. The output is
`/nix/store/9b8jd61hrv4b5wvyjixdfcn1h6vjidjc-ilnp-contract-kvm`.
The variants.json SHA-256 is
`476033176281fd5afea154cd66d09c22b6710f5fa1700456db82b58e42907939`.
Both endpoints reported 56 queries on their original sockets. The
handover took 3.755 s. Two offline replays agreed on 160 packets,
21 marked echoes and two acknowledged updates. Across A01 and A02,
all 152 recorded artifact hashes matched.

K04 repeated the nine baseline checks on D06 in
`/nix/store/2kvaik7m50jy6k879pw6c8h576fylamj-ilnp-handover-kvm`.
The 35-capture manifest SHA-256 was
`b885bc98da91b9bd237a1df8ede786323dbf36474315686435bb0d3373454588`.
The 43-marker Go handover completed three moves with a maximum
client gap of 106.443 ms. The reuse case delivered 55 marked echoes.
Offline replay matched every strict verdict.

### Go and ordinary IPv6 evidence

[V03](../nix/README.md#go-api-and-ordinary-ipv6) used
`/nix/store/1wd0g1kv291bgr0bs34rp1yglybg6mhr-test-handover-vm/bin/test-handover-vm`.
The `go-ilnpnet` run recorded a single dial and accept, 64 sequential
reports per endpoint including frame zero and 21 marked echoes on
one connection. Both ends queried the public API. The link changed
in 4.030 s and the maximum client echo gap was 100.643 ms.

The `go-ordinary` run kept the same fixed connection from router port
48223 to server port 9000 through three moves. Both directions of
all seven numbered markers appeared directly over IPv6. The parallel
strict connection completed 43 marked echoes and six acknowledged
updates. The maximum client echo gap was 101.501 ms. Independent
TCP and UDP echoes matched on the four access paths and all seven
fixed-segment checks. K03 and K04 supplied the stock and disabled controls.

G03 used [dialer](../ilnpnet/dial_test.go) and [TLS](../ilnpnet/http_test.go)
tables. Both two-attempt success cases used a shorter first deadline
and the original final deadline. Only the two explicit fallback rows
made an ordinary connection. TLS sent the requested hostname and the
wrong-name and IP-only certificates stopped before HTTP. The race
test log was `/tmp/ilnp-t10-final-race.jsonl`. The 12 named Go results
matched the plan. H09 repeated the named cases. K09 and V05 repeated
the live controls with the completed T07 runner.

### Timeout evidence

U01 used the V03 runner. The C timeout trace had 373 packets, five
Locator Updates, no acknowledgements and one timeout message. Both
endpoints stayed on link 0 for ten fresh echoes after the timeout.
The maximum client gap was 108.368 ms. The separate stress run
reused the namespace setup shared with the new C cases. It reported
MSS changes of 1420 to 1200 and 1412 to 1192 bytes. These are regression
observations. T06 requires separate MTU and stream assertions.

All 68 artifact hashes from V03 and U01 matched. Each of the three
routed traces replayed twice with the original result. These manual
run directories are temporary.

| Run | Local artifacts | result.json SHA-256 |
|---|---|---|
| V03 | `/tmp/ilnp-t10-go-ilnpnet` | `788005b0ad118114cc8afa34bb57939d2d27a3ba8a450e9eb15526b6682c5af5` |
| V03 | `/tmp/ilnp-t10-go-ordinary` | `7065ebdd554879691ac4a88cbf24fb06d89bc60e47277dbba754f16befc0132a` |
| U01 | `/tmp/ilnp-t10-c-timeout` | `7358c32bbc65e9f67c771526b83714bcbfe5ee8e4a39be761d1b113910acc1ad` |
| U01 | `/tmp/ilnp-t10-stress` | `491b3bd195714c06514c742b2a302c3fb3f4fa1d8182f42248cd17ab5e2b73c0` |

### Locator and time evidence

L01 used the [T04 target](../nix/README.md#locator-and-time-tests) on
the KUnit kernel with `CONFIG_HZ=1000`. All 71 new parameters passed
in the client and server on both boots. This includes 22 collection
and selection checks, 19 ACK and delivery checks and 30 clock cases.
The clock cases compare decisions one tick before, at and one tick
after the deadline, including wrap and a 65,535-second candidate.
Version 3 of the [manifest](../nix/microvms/runner.py) required 110
successful results per endpoint. Use the explicit version to replay L01.

| Evidence | Value |
|---|---|
| L01 | `/nix/store/qnis12km2y1ljb01afm8csvcmh6q2963-ilnp-locators-kvm` |
| Successful move and T02 repeat | `/nix/store/b8jngrj652vfrfybnaxcwryi7hlj0kzl-ilnp-wire-kvm` |
| Kernel SHA-256 | `49e82de75933dc7eb82c1c199c93741e4acfad5b8e92aa8e230e50b448f1ddd5` |
| Config SHA-256 | `907d5e967da1e92abd93ec4f3fa0dffd371f49cbf137500dd4a5d5bc8a97b4ea` |
| Patch manifest SHA-256 | `edfe9246076b62eb0aaa4b499ecae0e6724163ae33482e1e17ef46e9a5583625` |
| L01 variants.json SHA-256 | `3cfddfcf6547a62806395fece1b6fc5e7c21d5196ea8408b2b626789dedd0213` |
| A03 | `/nix/store/qx1m5wkq97v4xbrif4hhhnbz4bn9vy33-ilnp-contract-kvm` |
| K05 | `/nix/store/q47mhlvld6v2a6q5iafcgsi5sz0wgdj9-ilnp-handover-kvm` |
| Trace verifier | `/nix/store/16k06sc515xd33v7krlp1hf0rzi8fvkb-ilnp-trace-0.1.0-dev/bin/ilnp-trace` |

LU-001 recorded 211 packets and 21 marked echoes. The two ACKs
matched the ordered lists `[B,A]` and `[B]`. The client published B with
two advertised prefixes, then one, each with zero pending. For
ROUTE-004 the router's exact lookup for `2001:db8:10:0::/64`
returned an empty result in both L01 and K05. Both probes kept their
socket cookies and reported B. The verifier matched the last ten
echoes in both directions on B after withdrawal.

LU-005 recorded 283 packets and 20 marked echoes. The fixed-side
capture counted five offers and zero ACKs. One timeout appeared in the
client log with no publication. Both endpoints reported A after the
last ten echoes. The real worker ran in both scenarios. Neither
scenario asserts an exact scheduler interval.

All 43 L01 artifact hashes matched.
Both replays of each capture set agreed with the saved results.
The 51-row wire and 73-row locator reports reproduced from the
archived evidence. A03 and K05 ran on the ordinary enabled build,
with stock and disabled controls. Their socket checks and the five
strict K05 replays passed.

### Namespace recreation evidence

NS01 ran [the guest stress fixture](../nix/microvms/stress.py) with
`nix run path:.#test-handover-kunit -- --mode stress` and with
`test-handover-vm`. Each ran with 4-byte and 12-byte nonces.
The KUnit guest also passed `ilnp_test_isolation` in its full boot suite.
Each run checked that distinct payloads on identical TCP tuples returned
to the corresponding sender. After deleting a pair, the replacement
reused the names and addresses. All six namespace cookies were distinct
across the original, surviving and replacement pairs. The surviving
connection delivered the outstanding payload. Each pair then
delivered ten fresh echoes.

ROUTE-003 reused interface index 42. Each cycle observed the two-prefix
offer and retry and echoed on A. Both socket queries still reported A.
The peer received the reset on close. The guest checked for leftover
namespace names after both fixtures. The [later runs](#session-and-routing-evidence)
also interrupted the controller.

The two local run directories are temporary. Their result hashes are
shown below. L02 reran the locator target after the guest changes.

| Run | Evidence | SHA-256 |
|---|---|---|
| NS01 KUnit | `/tmp/ilnp-t05-kunit-stress/result.json` | `bae69b13967b5569a8d960096f0916a2413b87ed281ae0ee50c247c9e629cf63` |
| NS01 enabled | `/tmp/ilnp-t05-enabled-stress/result.json` | `fe8ae3d25e06f1dcb6dc086828bbe9e207f36e580d94cd0eb5033e2d590a6034` |
| L02 | `/nix/store/6kbb70dif1nzc87i7xgjwz16vdf96zbn-ilnp-locators-kvm/variants.json` | `c44f5a8db9e3104002bd67ff32d266d7fd55dd45c7a53cdf27776fc9d29c859e` |

### Session and routing evidence

S01 ran the five baseline cases and 120 parameters on three fresh
boots. Each of the 15 new kernel cases checked session counts against
the membership list after cleanup. Pending admission succeeded through
32 and stopped at 33. With immediate confirmation, admission succeeded
through 256 and stopped at 257. Expiring one pending entry or releasing
one confirmed entry freed one slot. The shared session retained its
second flow after the first detached.

Both readers observed generation 1 and each of 100 replacements.
The writer waited for both readers before advancing again. A stale
generation 1 write returned `-EAGAIN` and left generation 2 unchanged.

The first combined build rejected a split KTAP record. The archived
client log contained both the DNS text and the test result on the
same line. The [strict parser](../nix/microvms/runner.py) still rejects
that transcript. The independent S02 socket and L11 replays passed
on the regular kernel.

| S02 evidence | Location |
|---|---|
| Split KTAP | `/nix/store/ziw8iadrgwb6pvx25ksi6wprrss4v5p7-ilnp-wire-kvm/handover/client.log` |
| Socket tests | `/nix/store/jb0dc0mynacvhnhlld9va5y3hpia17ah-ilnp-contract-kvm` |
| L11 | `/nix/store/9wxjdqvcx8dbglg689hp9v1zkffpv6xw-ilnp-handover-kvm` |

S03 and S04 used temporary local run directories. S04 and S05 showed
that automatic priority assignment placed the source lookup ahead
of the unreachable rule. The runner now installs the unreachable
rule at priority 10 and the source lookups at priorities 100–103.
The client journal includes the rule list before the first lookup.

S06 checked all 22 [T05 variants](../nix/README.md#session-and-isolation-tests)
against the plan. All five KUnit boots passed 125 cases each. Both
namespace builds passed isolation, recreation and index reuse with
both nonce sizes. Each interrupted router had three namespace names,
one QEMU child, two additional pipes and five private sockets. After
cleanup each inventory matched its starting snapshot. The two inner
runs recorded the expected interruption and the outer check passed.

| Run | Nonce | Failed lookups separated by | Packets | Marked echoes | Exchanges |
|---|---|---|---|---|---|
| S06 route | 4 B | 2.291 s | 245 | 31 | 2 |
| S07 route | 12 B | 2.271 s | 338 | 31 | 2 |
| S08 route | 4 B | 2.478 s | 258 | 31 | 2 |

Each interval contained ten distinct echoes on A. The saved prefixes
of both the A and fixed-side captures contained zero Locator Updates
or ACKs. After the rule was removed, both sockets reported B with the
original cookies. The old return route disappeared. All three traces
and their saved prefixes replayed twice. All five strict L11 traces
also replayed successfully on both builds.

| Evidence | Location or SHA-256 |
|---|---|
| S06 session output | `/nix/store/qhzwzh8p449nnxwmikkqnpr8wsbp3d35-ilnp-sessions-kvm` |
| S06 variants.json | `4e417daf1576a74eea9d7064b90f5bba558265e77f9fa79a66bf59d273dd3c8e` |
| Kernel image | `e03ddbc35892fe920ec02a5ec5a7ab6fd55253d812dc16c81cf9226e13aac247` |
| Kernel config | `907d5e967da1e92abd93ec4f3fa0dffd371f49cbf137500dd4a5d5bc8a97b4ea` |
| Patch manifest | `1fdf1fc7231713aceb20ee731d2794dccbae2ed43d5df086b9106b90234ac780` |
| Locator output | `/nix/store/gs3nfydvmp87v4iwjpxi2xylj7njbwb4-ilnp-locators-kvm` |
| Socket output | `/nix/store/nkhb6p10sdv692qgd9vq0yjsn3m8ba9s-ilnp-contract-kvm` |
| L11 output | `/nix/store/c625x5rxcj844svdrrjn66dl5zkn5pdm-ilnp-handover-kvm` |
| Trace verifier | `/nix/store/59lpqrgvbfsn2a4zj1zzya2m4xfhwcbg-ilnp-trace-0.1.0-dev/bin/ilnp-trace` |
| S07 temporary `/tmp/ilnp-t05-ordered12/result.json` | `ec77e3200076462a776b1885c1d335b8ae6158a688551d463498cfa9b09edfbc` |

The S06 timeout diagnostic read the capture while the guest was
still running. A TCP ACK with no data arrived 41.082 ms after the last
echo. Replaying the capture without that last frame reproduced 307
ILNP packets. Replaying the full file gave 308. Both had five offers,
zero Locator Update ACKs and 6,720 TCP payload bytes in each direction.

S08 used the closed capture for both reports. They agreed on 313 ILNP
packets, five offers, zero Locator Update ACKs and 6,848 bytes each way.
Independent replay reproduced the wire, locator, session and socket
reports. The kernel image, configuration and patch manifest were
unchanged from S06.

| S08 evidence | Location or SHA-256 |
|---|---|
| Wire | `/nix/store/cc96rp2cvi4l1ki766md95g1gkv8ixs9-ilnp-wire-kvm` |
| Locator | `/nix/store/c0jkka7vv0pfck2i8xs7a45l29ajpz24-ilnp-locators-kvm` |
| Locator variants.json | `08430217b85e38057529d1980f6a58f8a1a6977103800aa7e7ef2d796d2524c4` |
| Session | `/nix/store/1d78j58mc4qilzscw66xh6nmcicdnhz1-ilnp-sessions-kvm` |
| Session variants.json | `a49f798660899ae113ea0ca4e897d227f89a3a29fa730498a598f3bc9daed429` |
| Socket | `/nix/store/44jad8z0vmli4q5izk6x19m6cv5ih09n-ilnp-contract-kvm` |
| L11 | `/nix/store/i575cz7j445kv2kyhv62lz39dcdam8bk-ilnp-handover-kvm` |
| L11 capture manifest | `d56b0ced42f9e46bf440ce9c5a4b89eb979961fe095bd92b3f23325753af6832` |
| Trace verifier | `/nix/store/0lr6jbs0lxxhd9dbzfsfijagz5d7s5ab-ilnp-trace-0.1.0-dev/bin/ilnp-trace` |

### Trace replay evidence

G02 ran the [synthetic replay table](../internal/ilnpwire/replay_test.go)
twice per row, checking result and input bytes each time.
[ReplayDrops](../internal/ilnpwire/replay.go) takes independently scheduled
event IDs and records the ingress interface, one-based ILNP ingress
packet number and full IPv6 bytes for each drop. The match ignores only
the hop limit. Each drop consumes one ingress packet. Every other packet
must match its forwarded copy. A dropped Locator Update acknowledgment
failed the exchange check. The same acknowledgment delivered in the
control satisfied it.

The lossless CLI still uses the original matching rules. With the G02
verifier, two replays of each of 24 saved runs matched the recorded
results. These covered the five strict directories each from B01 and
K02, twelve from P02 and one each from W01 and W02. All 120 captures
were read and all 411 available artifact hashes matched. The Go race
check for ilnpwire and lint for ilnpwire and ilnp-trace passed.
The [T09 queue](#queued-delivery-evidence) adds an independent capture at the server.

### Measurements

| Run | Moves attempted / completed | Switch times (s) | Max echo gap (s) | Markers | LU attempts / replies | Retransmits | Cleanup counts |
|---|---|---|---|---|---|---|---|
| P02 MOVE-001/c-12 | 3/3 | 3.590, 7.690, 6.127 | 0.114827 | 43 | 6/6 | 0 | Guests stopped |
| P02 MOVE-001/c-4 | 3/3 | 6.092, 3.252, 6.161 | 0.121068 | 43 | 6/6 | 0 | Guests stopped |
| P02 MOVE-001/go-12 | 3/3 | 4.152, 9.031, 6.124 | 0.108587 | 43 | 6/6 | 0 | Guests stopped |
| P02 MOVE-001/go-4 | 3/3 | 6.109, 6.084, 7.133 | 0.107994 | 43 | 6/6 | 0 | Guests stopped |
| P02 MOVE-002/go-12 | 3/3 | 3.725, 7.378, 6.160 | 0.115267 | 43 | 6/6 | 0 | Guests stopped |
| P02 MOVE-002/go-4 | 3/3 | 6.132, 2.894, 4.859 | 0.103349 | 43 | 6/6 | 0 | Guests stopped |
| P02 MOVE-003/go-12 | 3/3 | 6.164, 7.558, 8.002 | 0.109881 | 43 | 6/6 | 0 | Guests stopped |
| P02 MOVE-003/go-4 | 3/3 | 6.113, 8.492, 7.231 | 0.107734 | 43 | 6/6 | 0 | Guests stopped |
| P02 MOVE-004/go-12 | 4/4 | 3.566, 3.774, 3.790, 6.204 | 0.106860 | 55 | 8/8 | 0 | Guests stopped |
| P02 MOVE-004/go-4 | 4/4 | 6.118, 6.105, 6.107, 6.161 | 0.104970 | 55 | 8/8 | 0 | Guests stopped |
| P02 MOVE-005/go-12 | 3/3 | 6.104, 3.474, 3.705 | 0.101474 | 43 | 6/6 | 0 | Guests stopped |
| P02 MOVE-005/go-4 | 3/3 | 3.458, 6.110, 7.987 | 0.100450 | 43 | 6/6 | 0 | Guests stopped |

P01 and P02 directories are under `/tmp/ilnp-campaign-32bab24` on the
test host. These are temporary artifacts. P02 used
`/nix/store/ai097cdxcrp6sgpc0l3b3x17bdfq35n5-test-handover-vm`.
Reproduce with [the paths command](../nix/README.md#scheduled-handovers).
The runner saved each scenario and recorded both endpoint queries at every
marker barrier. The register includes the first 12 digits of each
`result.json` SHA-256. The result contains full hashes for all its artifacts.

For P02 an independent offline check compared both directions of each
reassembled stream on rs, counted complete 64-byte records, compared
marker order, checked consecutive Go sequence numbers and reconciled C
records with both query logs. Retransmits count repeated data segment
starting offsets. The C byte digests came from the captures.
The temporary `streams.json` and `replayed.json` files contain record counts,
stream digests, switch times, full result hashes and verifier output.
P02 predates the [C stream digest](#stream-and-session-evidence) and
did not record explicit resource counters.

### Overlap and stationary evidence

P09 used [the serial KVM target](../nix/README.md#scheduled-handovers).
All 16 runs retained the original socket cookie on each peer. Together
they completed 44 moves, 720 marked echoes and 88 acknowledged updates.
The longest echo gap was 308.536 ms against a five-second limit.

| P09 variant | Moves | Marked echoes | Updates / ACKs | Longest gap (ms) | Result SHA-256 prefix |
|---|---:|---:|---:|---:|---|
| `MOVE-006/go-4` | 3 | 70 | 6 / 6 | 100.507 | `ebeb014821ec` |
| `MOVE-006/go-12` | 3 | 70 | 6 / 6 | 101.181 | `5ed239abf26f` |
| `MOVE-009/go-4` | 0 | 20 | 0 / 0 | 103.612 | `5336432d9f5a` |
| `MOVE-009/go-12` | 0 | 20 | 0 / 0 | 175.892 | `85d6faba2e3d` |

The overlap runs confirmed the ordered sets `[1,0]`, `[2,0,1]`,
`[3,0,1,2]`, `[3,1,2]`, `[3,2]` and `[3]`. Ten fresh echoes and both
endpoint queries followed every acknowledgement. Stationary runs
had two groups of ten markers separated by 20.043 seconds with 4-byte
nonces and 20.087 seconds with 12-byte nonces. Separate counts on the
fixed segment ruled out unanswered offers.

The [report](../nix/microvms/path_report.py) verified the plan, hashes,
five captures, marker order, path timing and socket queries. H15 also
tested eight changes at each nonce size on temporary copies of P08.
Replay rejected a missing locator, a marker on the previous path,
a changed cookie, reordered cuts, a missing query, a 19.999-second
interval, an incorrect ACK count and a mismatched artifact hash.

| P09 artifact | Location or SHA-256 |
|---|---|
| Results and captures | `/nix/store/72mrirjgq8mw47hnlvfiaiwqasx9hj8p-ilnp-paths-kvm` |
| Trace verifier | `/nix/store/hvi7sl4q20dlgbih5dp66nz0b5zd1vli-ilnp-trace-0.1.0-dev/bin/ilnp-trace` |
| `variants.json` | `09c21c04bf1866de25deb79f4b608f6f7b40783fc13ae7ba681a40c125340a8a` |

### Queued delivery evidence

Q01 captured the intentional drop and a second difference. The final
zero-payload TCP ACK left the router 40.805 or 50.581 ms after the last
request, after the server had stopped. Q02 kept the server running for
250 ms after pausing the client. Both calibrations then accounted for
74 deliveries from 75 packets. The expected total includes the ten clean
echoes after recovery, bringing it to 24.

Q03 ran [the serial delivery target](../nix/README.md#queued-delivery).
The queue logged the two marked requests as inputs 15 and 16. The
independent server capture showed them at positions 16 and 15 in the
forward direction in all four runs. The Go probes verified both records
in sequence. Both MOVE-012 runs then confirmed the two locator exchanges
and returned ten more echoes on link 1 after withdrawal of link 0.

| Q03 run | Packets at rs / s0 | Marked echoes | Queue delay (ms) | Longest gap (ms) | Result SHA-256 prefix |
|---|---:|---:|---:|---:|---|
| `T09-T01/go-4` | 67 / 66 | 24 | 25.246 | 215.845 | `fb6909c21775` |
| `T09-T01/go-12` | 67 / 66 | 24 | 25.095 | 216.013 | `3f1b4fed5db1` |
| `MOVE-012/go-4` | 163 / 163 | 23 | — | 101.220 | `518641c86154` |
| `MOVE-012/go-12` | 248 / 248 | 23 | — | 101.580 | `02afbd6902f5` |

Only MOVE-012 contributes to the variant count. Calibration exercised
hold, release, delay and one intentional loss on the forward path.
The [report](../nix/microvms/delivery_report.py) removed the drop record
from a copy of each calibration and required rejection. H16 also
changed the output time, ingress interface and delivery occurrence
individually, then substituted the router capture for the server's.
All four changes failed replay for every run. The return path remained
direct throughout Q01–Q03.

| Q03 artifact | Location or SHA-256 |
|---|---|
| Results and captures | `/nix/store/g7ksgdwjsp74a0b6sbzwkjm5hrq1n2nc-ilnp-delivery-kvm` |
| Trace verifier | `/nix/store/0pvpz4qzp1h7lc12zd6hp2k7q0f7m2qy-ilnp-trace-0.1.0-dev/bin/ilnp-trace` |
| `delivery.json` | `96f04f152234028c0902ef24be0d463f3074e565cf478adae7b286404e7c2814` |

### Locator recovery evidence

Q04 ran the ten [recovery schedules](../nix/README.md#locator-replies)
directly. Q05 repeated them with fresh guests after the two
calibrations and both MOVE-012 runs. The ten Q05 recovery cases
recorded 4,032 ILNP packets at rs, 274 marked echoes, 38 offers and
24 acknowledged locator exchanges. Each connection changed paths
once. The server capture at s0 included 14 more packets than rs,
exactly the replies scheduled for loss.

| Q05 run | Packets at rs | Marked echoes | Switch (s) | Longest gap (ms) | Result SHA-256 prefix |
|---|---:|---:|---:|---:|---|
| `MOVE-007/go-4` | 371 | 31 | 6.238 | 540.151 | `6c190b5c9c2c` |
| `MOVE-007/go-12` | 465 | 31 | 6.240 | 228.268 | `c039ef38535e` |
| `MOVE-007/c-4` | 411 | 31 | 7.975 | 473.184 | `a49acde611a8` |
| `MOVE-007/c-12` | 442 | 31 | 6.216 | 121.345 | `67ca7a159bb3` |
| `MOVE-008/go-4` | 286 | 22 | 7.227 | 114.426 | `2f8a20330335` |
| `MOVE-008/go-12` | 299 | 22 | 7.373 | 113.901 | `754fe800bade` |
| `MOVE-008/c-4` | 185 | 22 | 4.489 | 174.655 | `6f3f3659ff0a` |
| `MOVE-008/c-12` | 279 | 22 | 7.461 | 205.407 | `0c9a647496d1` |
| `MOVE-013/go-4` | 577 | 31 | 4.893 | 432.513 | `a2e7b3c62330` |
| `MOVE-013/go-12` | 717 | 31 | 9.107 | 140.909 | `3b2719a0beff` |

MOVE-007 held each reply for 50.139–95.230 ms. The reply reached
r0 after removal of B. Ten further echoes used A. The three
acknowledged exchanges include the cancelled offer. In MOVE-008
a fresh echo on A fell between the first dropped reply and the retry.

In MOVE-013 the controller observed the kernel timeout 5.163 s
and 5.152 s after the first dropped reply at 4 and 12 bytes
respectively. Both runs completed ten further echoes on A before
removing B. Switch times start when raising the link that ultimately
carried the flow.

Every periodic query agreed with a single move on the original
sockets. The [report](../nix/microvms/delivery_report.py) rejected
a copy missing one drop from each of the six recovery runs with
loss and both calibrations. H17 also changed the interface,
occurrence and output time independently in all ten recovery runs.
A fourth check per run changed the release or timeout timestamp
or added a query showing an extra switch. All were rejected.

| Q05 artifact | Location or SHA-256 |
|---|---|
| Results and captures | `/nix/store/mk5fpc2s928c2wv931x7x3g17fg51phs-ilnp-delivery-kvm` |
| Trace verifier | `/nix/store/j8rxv1swl67vzbrlz4w444mzxahl5fi3-ilnp-trace-0.1.0-dev/bin/ilnp-trace` |
| `delivery.json` | `0756e953cc47c75d521657997c046ebaf3ac4d8a8688831a03a539ac96be7511` |

### Link condition evidence

Q06 ran the [conditions matrix](../nix/README.md#link-conditions) directly.
Q07 repeated it after calibration, reordering and recovery. The eight
runs below delivered 188 marked echoes and 16 acknowledged exchanges
across 1,895 ILNP packets at rs. Each endpoint kept one socket
cookie and reported one path change.

| Q07 run | Packets at rs | Delayed packets | Minimum interval (ms) | Switch (s) | Longest echo gap (ms) | Result SHA-256 prefix |
|---|---:|---:|---:|---:|---:|---|
| `MOVE-010/go-4` | 355 | — | 2097.751 | 9.204 | 100.921 | `097a4c2b99e2` |
| `MOVE-010/go-12` | 356 | — | 2093.103 | 9.200 | 100.345 | `7c07609779ba` |
| `MOVE-011/go-4-25ms` | 173 | 6 | 25.079 | 4.160 | 589.683 | `766f3f188169` |
| `MOVE-011/go-4-100ms` | 257 | 11 | 100.113 | 6.714 | 532.079 | `fa0e02e1e4ee` |
| `MOVE-011/go-12-25ms` | 228 | 6 | 25.079 | 6.231 | 750.431 | `8e2a035137d1` |
| `MOVE-011/go-12-100ms` | 160 | 12 | 100.069 | 4.136 | 1013.752 | `e757f90739a3` |
| `MOVE-014/go-4` | 183 | 1 | 250.115 | 3.999 | 311.160 | `21094ab420ce` |
| `MOVE-014/go-12` | 183 | 1 | 250.117 | 3.997 | 338.690 | `769a38da4ca1` |

For MOVE-010 the interval is the time between two tentative address
observations. Ten echoes used A between them. Neither saved capture
prefix contained a locator update or reply. The address became preferred
before the first B marker. Each run returned 31 marked echoes.

For MOVE-011 the interval is the shortest measured hold per B packet.
The FIFO delayed the overlap request and the withdrawal, then resumed
normal forwarding. MOVE-014 held the first marked request after the
acknowledged withdrawal. The reverse path stayed open. Both captures
showed a retransmission of that request. The client confirmed one echo
255.922 ms after the hold started with 4-byte nonces and 256.998 ms
with 12-byte nonces. All six runs returned 21 marked echoes each.

H18 changed one echo in every transcript. For each readiness run it
also shortened the interval, marked the address as failed and extended
the prefix to include an update. For each queued run it removed an
event, changed a packet occurrence and shortened a hold by one
nanosecond below the minimum. Replay rejected each change separately.

| Q07 artifact | Location or SHA-256 |
|---|---|
| Results and captures | `/nix/store/aynzzwiicl7drjhgl2w17p4qnq9rm0l8-ilnp-delivery-kvm` |
| Trace verifier | `/nix/store/h1zknqqlfls584m42mj1js017fy0iqan-ilnp-trace-0.1.0-dev/bin/ilnp-trace` |
| `delivery.json` | `e9d28c7e10148071ed54c58b5bb4affe73c9d2fe5585316ee5f8e38748c72135` |

### Development test timings

Measured on the development host with one Nix job and prebuilt kernels.
The fast, extended and debug runs also used prebuilt guest images.
Each row includes Nix startup and report generation. Replay reads
the saved results without starting guests.

| Target | Run | Build time | Offline replay | Live work |
|---|---|---:|---:|---|
| [Fast](../nix/README.md#fast-handovers) | H28 | 1m36s | 0.29 s | Five fresh handovers |
| [Extended](#extended-target-evidence) | X07 | 18m45s | 1.19 s | 73 more labs plus the five H28 results |
| [Debug](#debug-kernel-evidence) | E13 | 6m19s | 0.57 s | 16 variants and four C controls |
| [Soak](#packaged-soak-evidence) | E11 | 21m58s | 1.44 s | 21m25s in the live campaign, including guest startup and teardown |

Running fast followed by extended took 20m21s for all 78 labs.
For a change to a report, start with offline replay. To reproduce
a timing failure, [run that variant in fresh guests](../nix/README.md#fast-handovers).

H22 ran [the fast target](../nix/README.md#fast-handovers) with
`--max-jobs 1` and prebuilt guest images. The five labs took 107.086 s
including Nix startup, guest boot, teardown and report generation.
Replay took 0.45 s. A report-only change rebuilt two derivations in
12.865 s with no guest boots and a byte-identical report. Truncating
each of the five results, the kernel manifest, a capture, the recovery
queue or a probe log in separate copies caused replay to fail.

For the same five scenarios in X01 and H22, time from starting
advertisements to address readiness fell from 76.9 to 55.4 s across
16 activations. Median readiness went from 5.24 to 3.34 s. All 16 H22
captures show one solicitation before the first advertisement.
The router skips duplicate address detection for its own fixed access
interfaces. The client still waits for a usable address. MOVE-010
retains the two-second tentative interval and checks for premature
locator updates.

H24 repeated the five runs in 132.980 s, including rebuilding the client
and server images. The combined client transcripts spanned 76.0 s,
down from 97.5 s in X01. The same 16 readiness intervals totaled
53.5 s, with a median of 3.17 s and one solicitation per activation.
The longest echo gap was 0.311 s. Offline verification took 0.42 s.
The [replay command](../nix/README.md#fast-handovers) reproduced
`fast.json` byte for byte.

| H24 evidence | Location or SHA-256 |
|---|---|
| Output | `/nix/store/wz70c7pgmdcm4rkls3cy7bxv53dx7lv8-ilnp-fast` |
| `fast.json` | `904f38edc96ce679e8cb9faf24aaa123f00158394a111903beba727c9d082538` |

H26 used prebuilt guest images and a second virtio port for commands.
It ran all five labs in 91.135 s with one job. The 225 markers and
22 exchanges matched H24. The five client transcripts spanned 70.8 s
and replay of the six flows took 0.30 s.

H28 repeated those five labs in 95.798 s. The six flows delivered
225 markers with a maximum gap of 0.101388 s. Address readiness
totaled 55.9 s across 16 activations. Replay matched in 0.29 s.

K12 took 165.811 s with one build job. On stock IPv6, the original
stream timed out after the cut and a new probe worked on each link.
All five strict replays matched the recorded verdicts. The TCP and
UDP markers agreed on both the access and fixed segments.

| K12 evidence | Location or SHA-256 |
|---|---|
| Output | `/nix/store/ljz50w3blhcpmkxiqp05acdbqngz6mq6-ilnp-handover-kvm` |
| Sorted 35-capture manifest | `ea5479135b1c10b811d81f9985457ff22c1b6a55951bed2181bc915459976346` |

### Review checks

D37 used `review36-20261226T231701Z` for focused development checks.
The [launcher tests](../nix/microvms/test_campaign.py) cover a failed
build, a second attempt, duplicate links and stale or missing run IDs.
Comparing the default build graph with two distinct IDs showed 95
unique live names per graph. Each ID changed all 95 live derivations
while preserving the six kernel builds. The five fast derivations are
shared with extended within each graph. The 77 extended derivations
produce 78 results because cancellation tests two interruptions.

The historical ping and TCP attempts each recorded four successful
client commands or greetings and seven server responses over ttyS1.
The router answered over virtio. In both attempts the Linux 4.9.52
client panicked after bringing up c0. No compatibility verdict is available.

E14 completed 228 moves, 3,702 marked echoes, 456 update exchanges and
100 namespace cycles. The largest echo gap was 1.305208 s. The original
output is `/nix/store/2982hiyp48cl0b9c1gh8zfrdxmppgswj-ilnp-soak-kvm`.
Its `variants.json` SHA-256 is
`b9abaa1ab62cc9ac5e30d0b1c04aae686c87d6a54447ae46f6dac0d3e19cc4fe`.

K13 ran all nine L11 checks while other builds were queued. The five
strict traces matched their saved results. Stock IPv6 lost its original
stream on the cut and a new probe worked on each link. All TCP and UDP
controls passed. The 35-capture manifest for
`/nix/store/ykm1rxwxqk08a0x9f6kh611d3nznrfzc-ilnp-handover-kvm`
has SHA-256 `3102ff965f5647d8e930a7508cc351b0be57a0a37d4a3c01ce09b02fb792f95b`.

H30 requested two Nix jobs during E14. Both waited until the soak
finished. Two fast handovers ran, then all seven K13 scenarios, then
the other three fast handovers. The 46 guest transcript intervals had
no overlap. The smallest gap between intervals was 2.205 s. The shared
lock limits contention. F018 was later reproduced with a controlled
post-ACK echo and corrected on C03; the historical two-job host load
was not repeated.

All five fast replays matched, covering six flows, 225 markers and 22
update exchanges. The `fast.json` SHA-256 for
`/nix/store/b3vv5f48zc2qp9jn1vql77crrmic8gsl-ilnp-fast` is
`488301bf004848f461762c963089867311fa912db3c71583ccc57d112c2bd152`.

### Extended target evidence

X01 combined [eight suites and two Go controls](../nix/README.md#extended-tests)
across 78 guest runs. The 185 P0 and 101 P1 variants required 319
observations across Go (77), KUnit (121), C (31), namespaces (26) and
KVM (64). Each of the 33 variants with two layers passed both.
Replay checked 1,654 artifact hashes and 68 strict traces with 124
flows, 3,245 marked echoes and 202 exchanges. The plan, patch manifest
and enabled kernel matched E08.

Replaying the saved output took 2.5 seconds on this host. Removing one
case from each suite in turn failed verification. Six further copies
changed the kernel hash, config, patch list, plan or one of the two Go
control transcripts. All six failed.

| X01 evidence | Location or SHA-256 |
|---|---|
| Output | `/nix/store/inz6x0rz1yhyj66ksp9lzkpfnl7mma2m-ilnp-extended-kvm` |
| `extended.json` | `00d66042e1ec97d4c870e4a5b0b4667e094101c4efc83bd061dbca20f7355282` |

X04 ran with `--max-jobs 2` and the same prebuilt kernels as H24.
It reused all five H24 results byte for byte and ran 73 more labs in
692.173 s including report generation. The 78 guest transcript spans
totaled 1087.0 s, down from 1336.9 s in X01. This sum counts concurrent
labs separately and excludes time outside the transcripts. The longest
recorded echo gap was 1.137214 s. Both 16-stream cases passed with
direct writes to the probe port. The maximum gaps were 0.407814 s
with 4-byte nonces and 0.762706 s with 12-byte nonces.

Replay took 5.05 s and checked 1,801 artifact hashes. All 68 strict
traces passed with the same counts of flows, markers and exchanges as
X01. The same 14 changes to copies of the output each failed verification.

| X04 evidence | Location or SHA-256 |
|---|---|
| Output | `/nix/store/z0v1scsh1y3yq0d9l9hg6nna3vy7rscv-ilnp-extended-kvm` |
| `extended.json` | `63cbe0e1258c37e390cea4012a90c549e6e054f1d4efb69889c04d561e76e03f` |

X05 stopped at `r3 markers and endpoint queries` in MOVE-004-go-12.
The last client query was frame 148 on link 2. The server received
frame 149 and sent its echo on link 2 after the Locator Update ACK.
The fixed-segment and link 2 captures both show the echo and its
retransmissions. The client timed out and sent a FIN over link 3.
R02 later isolated the post-ACK old-locator echo; patches 18–20 correct
its session and receive path. The original failed `result.json` has SHA-256
`fec255e7f77c44bd02958b89aab5a108684370a92f3cd049aa03b2fd0ec38d44`.
Copy failed output before retrying. Nix reuses the same output path.
To repeat the schedule in fresh guests, run
`nix run path:.#test-handover-vm -- --variant MOVE-004-go-12`.

X06 rebuilt the same extended derivation with `--max-jobs 1`. Nix
reused the other 77 labs. The fresh MOVE-004-go-12 run delivered 55
marked echoes through four moves. The longest gap was 0.101121 s.
The lab, path report and combined report took 77.795 s together.
All 286 cases passed and offline replay matched `extended.json`.
This result includes cached observations from X05.

X07 ran with one job after H28 and passed all 286 variants. The five
H28 results matched byte for byte. Both MOVE-004 cases passed with
all 55 markers and maximum gaps of 0.101117 s and 0.101537 s.
Across all 78 runs the transcript spans totaled 986.8 s, down from
1336.9 s in X01. The largest recorded echo gap was 1.020622 s.
Replay checked 1,801 artifact hashes and the same 68 strict traces,
124 flows, 3,245 markers and 202 exchanges as X01. It rejected the same
14 altered copies. The plan, patch series and enabled image matched E11.

| H28 and X07 evidence | Location or SHA-256 |
|---|---|
| Fast output | `/nix/store/8izx2mb0lrz5kbpf804ifcs9sxy89gb5-ilnp-fast` |
| `fast.json` | `770fdf4e65557f895d695bddc1d8c89a21282582d104bb299c762b7baaf2357f` |
| Extended output | `/nix/store/6lacjayhpgh7phnvnlxi7x4lcslmsck0-ilnp-extended-kvm` |
| `extended.json` | `3d5bb9d6421f3b068088dc3607024cfe4be323dc6c0138f1d95b2a5298cbde07` |

### Packaged soak evidence

E07 stopped during the first route. The live socket map used integer
port keys and JSON decoded them as strings. The [report](../nix/microvms/soak_report.py)
now emits string keys before comparison. The [round-trip test](../nix/microvms/test_extended.py)
checks that saving and reloading keeps the map unchanged. All 34 archived
cases matched after the change.

E08 restarted from move one with the [packaged command](../nix/README.md#endurance-and-seeded-handovers).
The three modes took 810.471, 1288.219 and 10.483 seconds including guest
startup and teardown. Replay checked their order against the serial
transcripts, 62 manifest entries and 827 per-run artifact hashes.

Across 261 link activations, the interval from the router's `advertise`
reply to the client's `ready` reply totaled 717.1 seconds for SOAK-001
and 831.5 seconds for SOAK-002. Together these intervals accounted for
73% of E08. On 78 activations the capture showed two router solicitations
before the first advertisement. The median interval from the first
solicitation to that advertisement was about 3.9 seconds in each mode.
These intervals include real network setup. Only a live comparison can
establish how much time a change to router startup saves. Offline
verification of all 34 saved variants took 5.0 seconds on this host.

| Run | Flows | Moves | Marked echoes | LU/ACK pairs | Checkpoints | Longest move | Maximum echo gap |
|---|---:|---:|---:|---:|---:|---:|---:|
| SOAK-001 | 1 | 100 | 1,110 | 200 | 402 | 8.440 s | 1.014802 s |
| SOAK-002, seeds 0–31 | 48 | 128 | 2,592 | 256 | 576 | 12.364 s | 1.433750 s |

The seeded runs delayed 1,581 packets. SOAK-003 completed 100 clean
cycles in one boot with 200 distinct namespace cookies and 100 echoes.
The packaged verifier reproduced all results after the output became
read-only. Separate replays of the long run and seed 31 matched the
closed traces. Copies with a shortened manifest, excess elapsed time,
a truncated capture, two changed results, a rehashed empty report or
a missing seed each failed verification.

| E08 evidence | Location or SHA-256 |
|---|---|
| Output | `/nix/store/pgv9b71bdawzfzrh5p8b84zjlxqf4cfa-ilnp-soak-kvm` |
| `variants.json` | `ad3e10c75bd243e2427e0df86c86f077f15e952e46cffc1d5bbce756adf91717` |
| `SHA256SUMS` | `2db5af9244d80ce371cb511e51f946e9a3085692a7cfcb6c82560de3617e9bcf` |

E11 ran the same 34 cases with the same enabled kernel in 1284.850 s,
39.1% less elapsed time than E08. Endurance took 419.404 s, the 32
seeded routes took 855.123 s and the namespace cycles took 10.323 s.
The entire Nix build took 1317.536 s. The combined address readiness
intervals fell from 1548.6 to 872.3 s. Two of the 261 activations needed
a second solicitation. The client still performed duplicate address
detection. The longest echo gap was 1.802393 s.

All 228 moves, 3,702 marked echoes, 456 update exchanges and 100
namespace cycles passed. Offline verification took 1.44 s and checked
62 manifest entries and 894 per-run hashes. The same seven alterations
as E08 failed verification.

| E11 evidence | Location or SHA-256 |
|---|---|
| Output | `/nix/store/gbi29qkq0q020j756v98ccbysh8app90-ilnp-soak-kvm` |
| `variants.json` | `14969332859148dc28cd9124785dd11a4398ec1213ad50b17106725656ceefe3` |
| `SHA256SUMS` | `5e8db77844b642cbada76b6f541cbb05f4487b69b43bb41c63a9944273adb234` |

### Debug kernel evidence

E10 kept the query stream separate from kernel messages. Both KASAN
MOVE-008 cases passed. In KCSAN the time from pausing the client to
receiving the last kernel log reached 5.573 s and 5.524 s at 4 and 12
bytes respectively. Both server probes reported a read timeout. Both
fixed-segment captures showed a FIN five seconds after the last echo.
The final trace check correctly rejected those runs.

A separate KCSAN stress boot reported a PS/2 driver race 1.205 s
after boot. The harness failed the run. The saved log is
`/nix/store/bgh67ir6vhv1z5jfqkj97jc3kcvk7kwa-ilnp-stress/client.kmsg`.
In E12 the same diagnostic occurred at record 388 during the 12-byte
KCSAN MOVE-008 boot. The time from pause to log collection was
0.280 s in this run and 0.318 s in the 4-byte run. D36 removes the
unused PS/2 device from both sanitizer endpoints. The driver issue
remains open. No diagnostic filter was added.


E13 passed all 16 debug cases with both nonces and all four C controls
in 379.494 s. All 28 endpoint boots used serial consoles with no
emulated PS/2 controller. All 12 routers retained the stock devices.
In the two KCSAN MOVE-008 cases, the controller received the final
log within 0.277 s of pausing the client. Replay checked 40 kernel
logs, reproduced the report in 0.57 s and rejected 26 altered copies.

| E13 evidence | Location or SHA-256 |
|---|---|
| Output | `/nix/store/gp6qpmdr4w9q1c98x3y0cw3230jpqnb4-ilnp-debug-kvm` |
| `debug.json` | `57f5dfa202ae39e4f8e566c4cd3455628ee7c5f8d72e09097df1b40aead8d9ee` |

E06 ran the [serial debug target](../nix/README.md#debug-kernel-regressions)
on both seventeen-patch kernels. Each build ran one namespace stress
guest, one TCP guest with 36 inputs, two C controls and four Go
recovery scenarios. All 14 endpoint boots per build passed 125 KUnit
checks each. All 40 guest logs, including the 12 stock router logs,
were contiguous from record zero through the end marker. There was
no kernel WARN trace, panic, lockdep violation or sanitizer finding.
The 40 boots shared the same five high-priority messages about the
host CPU feature combination, ACPI IRQs 3 and 4, the IRC conntrack
helper and missing regulatory.db. All appeared on the stock routers
as well. The 14 KCSAN endpoints also reported non-strict mode and
passed the three KCSAN startup selftests.

Each kernel carried 148 marked echoes over six connections. The C
controls moved from 0 to 1. The Go probes stayed on 0 after late
replies for a removed link, then moved to 2. Losing just the first
reply led to one move to 1. At both nonce sizes the namespace tests
reused interface index 42 twice and verified reset delivery with
no residual namespaces.

| Kernel | Longest move | Largest echo gap | Kernel image SHA-256 |
|---|---:|---:|---|
| KASAN | 7.789 s | 0.104743 s | `204678147ce8fdd0880739f7f74f353c78588f23fa891ba4a8af2780d95560bd` |
| KCSAN | 8.009 s | 0.319002 s | `5169f230ce94c679bdac501e3a0c1592696a53b33fabdc4782893d5d060ec656` |

Output `/nix/store/0zwk97c92vh29572zqp07bjnbkwf46k0-ilnp-debug-kvm` includes
`debug.json` with SHA-256 `137abd9ec4e0c8e26d65a25716bbdb3a9577a60d5ab7081e4a4fb3f320a4beaf`.
Two read-only replays matched byte for byte. H21 removed a plan row
or lockdep and changed 12 items separately on each build, including
a late warning, failed KUnit case, missing drop, truncated capture
and leftover namespace. All 26 copies failed replay. For changes to
run artifacts the check recomputed their hashes before replay.

### Unit target evidence

W04 ran [the unit target](../nix/README.md#go-and-kernel-unit-tests).
The 77 Go observations and 121 KUnit plan rows overlap on 28 IDs.
The report keeps NID-003's live handover and NETNS-001's namespace
check separate. See [wire evidence](#wire-and-identity-evidence)
and [session evidence](#session-and-routing-evidence) for those layers.

Output `/nix/store/r7nrgd6znwbsia6i2hl47vkx9sl2g01j-ilnp-unit` includes
`unit.json` with SHA-256 `3a23e87cedfa213af44565a30bc1f8b4c823de72623727d54ecf7ad17746b630`.
Two read-only replays matched. Removing one passing result at a
time for `WIRE-001/4`, `NID-001/local`, `TRACE-007` or `GO-004`
made replay exit nonzero and identify the missing case.

### Endurance and seeded evidence

E02 used the [endurance runner](../nix/README.md#endurance-and-seeded-handovers)
on the seventeen-patch Linux 7.4 kernel. One client and one server
kept their original cookies and application addresses through 25
circuits of links 0 → 1 → 2 → 3 → 0. The longest move took 9.042 s
and the largest echo gap was 1.033402 s. All 402 checkpoints replayed.
The closed captures contained 25,153 ILNP packets, one TCP handshake,
200 acknowledged locator changes and 1,110 marked echoes.

E03 started new guests for each seed. Each of the four starting links
ran with both nonce sizes, both flow counts and both delays. The router
recorded 43,266 ILNP packets and 256 acknowledged updates across
the 32 runs. The forward queue delayed 1,533 candidate packets during
moves 1 and 3. The server received all packets in the expected order.
No delay was scheduled on moves 2 and 4. The longest move took
12.154 s and the largest echo gap was 1.719062 s.

E04 read seed 31 from E03 without regenerating the route. In fresh
guests, each of the two connections delivered 54 marked echoes. None
of those markers occurred in the earlier run. A separate guest completed another 100 namespace
cycles in 7.617 s.

H20 replayed all 34 results twice with the final Nix verifier.
In separate copies it changed individual checkpoints, digests, capture
bounds, socket queries, timing, cuts and markers. On seeds 1 and 31 it
also changed delay durations, packet ordinals and schedules, or removed
a queue event. All 35 changes failed after recomputing the artifact
hashes. The N05, P09 and Q07 reports still matched. These were direct
development runs. The four-hour packaged acceptance target was still
open at H20; C03 completed it.

| Evidence | Location or SHA-256 |
|---|---|
| Final runner | `/nix/store/fkx92z9axxhk5994si4wllsxihy9n6sp-test-handover-vm/bin/test-handover-vm` |
| Final trace verifier | `/nix/store/9wyl2fzxyacdnaiw32qwzcsqj1h39qg1-ilnp-trace-0.1.0-dev/bin/ilnp-trace` |
| E02 `result.json` | `bd9858cb4c1ea4efad5e3530687760c58831532733146fe9c7ce4b98d893c2f8` |
| E02 `chunks.jsonl` | `13433e52478c4499e551dc7e48da112b9e86e89bf50be49823474ee60c0c6d80` |
| E03 sorted GNU SHA-256 manifest of `seed-*/result.json` | `34b7575d0970500989dcb0b755666a14b7e66cf49503be385b8f12475b626a5b` |
| E04 seed 31 `result.json` | `62db477b29586edd84c0d9a019b98a9140cf862b068d81fadab349dcb2bb9ff9` |
| E04 cycles `result.json` | `0ca3313207bafe47165a7880be3c8553302f1e84a5ba4bbd1939da4832d4520d` |
| Combined `variants.json` | `a2853b41f121d1ae5eeac3a48dd0c3ac9350dda61de38292d4086f2a1d5897e1` |

### Namespace cycling evidence

E01 used the [cycling runner](../nix/README.md#namespace-cycling) in
one boot. Each request created two namespaces with the original names,
addresses and ports. Both sockets reported the expected strict path
before and after echoing a fresh marker. Both directions reached EOF
before namespace removal.

All 100 requests finished in 7.538 seconds. The longest took 0.089
seconds. The transcript contains one boot ID, 50 connections per nonce
size, 100 distinct echoes and 200 distinct namespace cookies. After
every cycle the named namespace list was empty and PID 1 had no new
children. A separate stress run passed at both sizes.

H19 changed the last echo, nonce size, boot ID, namespace cookies,
close result, child list and namespace list individually. Replay
rejected all seven edits.

| E01 artifact | Location or SHA-256 |
|---|---|
| Runner | `/nix/store/w236d9bhq4xman1pcjw5d8bp7hndgl4d-test-handover-vm` |
| `result.json` | `97cf9164a3adf0d21557e8d895e0c7cba732da39dd04ca349dca339a8082f194` |
| `client.jsonl` | `940eb8af642b85b92dee840beec7ef7413b9a840b7b33ea4faeef2d354d72d12` |
| `client.log` | `af47adaeb31c3c68f951101f24993a25057a9d311cef600b959e38e02e5d4c43` |

### Scheduled listener evidence

P03 exercised scenario decoding, per-port accounting and replay.
Use the [two-flow example](../nix/microvms/scenarios/two.json) for the
first row. For the second change the ports and nonce size. Use the
[reverse example](../nix/microvms/scenarios/reverse.json) with port 1
for the third. The last uses MOVE-001 with the forward events, C probe,
port 9003 and 4-byte nonce. Each run used fresh guests.

| Directory | Case | Probe | Ports | Nonce | ILNP packets | Markers | Exchanges | Longest echo gap |
|---|---|---|---|---|---:|---:|---:|---:|
| two | MULTI-001 | Go | 9002, 9003 | 12 B | 1220 | 86 | 6 | 105.133 ms |
| custom | MULTI-001 | Go | 9016, 65535 | 4 B | 1412 | 86 | 6 | 127.307 ms |
| reverse | MOVE-002 | Go | 1 | 12 B | 575 | 43 | 6 | 113.270 ms |
| c | MOVE-001 | C | 9003 | 4 B | 676 | 43 | 6 | 237.027 ms |

Both probe journals used the declared listeners. Each endpoint retained
the original cookies through seven query barriers. All 43 markers per
listener were distinct. The verifier checked every stream against the
recorded port set. Each saved trace reproduced twice and the artifact
hashes matched. P03 covers T07 infrastructure. M02 supplies the T06
shared-session results.

The [archived V02 evidence](linux-ilnp-implementation-status.md#final-acceptance)
matched its recorded archive hash. Its five strict captures replayed
with the original port defaults. The twelve P02 captures replayed with
the port and starting link from each saved scenario. D13 also reproduced
the S08 wire, socket, locator and session reports from saved evidence
and replayed the S07 route repeat with 12-byte nonces. K06 ran the
unchanged L11 suite with the same verifier. Its five strict traces
matched both recorded reports and the ordinary controls passed.

| Evidence | Location or SHA-256 |
|---|---|
| Temporary P03 directories | `/tmp/ilnp-t07-ports/` |
| P03 runner | `/nix/store/z57zl2qycv06v577ldjyj9ylv73g4nak-test-handover-vm` |
| Trace verifier | `/nix/store/ca2c576xxrbgr7xsgdk4pm512v69vmxd-ilnp-trace-0.1.0-dev/bin/ilnp-trace` |
| K06 output | `/nix/store/axf24f3855n3d8vqmraxcnn07ixls3x2-ilnp-handover-kvm` |
| K06 capture manifest | `6139efc7ea230cf1e1de7858bbd1cb487f89b10ad87cd50578ed182a55fdbd0a` |

### Stream control evidence

The [calibration procedure](../nix/README.md#stream-controls-and-replay)
runs two streams on link 0 before introducing mobility. P04 recorded 45
marked echoes with each nonce size. Both endpoints reported sequence 12
while port 9003 was idle for 5.260 s. Record 13 echoed after 7.930 ms
with 4-byte nonces and 8.049 ms with 12-byte nonces. Port 9002 closed
at sequence 77. The survivor returned ten more markers. The two C
streams moved together and the peers agreed on 59 and 60 records.
All four directories are under `/tmp/ilnp-t07-control/`.

S09 retained the failed runs in `/tmp/ilnp-t07-final/failed-timeout`
and `failed-contract`. Unbuffered Python wrote each part of an
`ip -6 -o addr show` diagnostic separately. The client logged
`+stream cookie=1 records=34` during timeout. Two similar interruptions
occurred during handover. Inspection found all 102 and 55 records
respectively with identical running digests at both ends. Those runs
remain failed. The new guest writes each line in one call and the
parser still requires complete records.

K07 produced `/nix/store/aa8a3g0waf9h6bk2f2y6savbp3y7cjvz-ilnp-handover-kvm`.
Its capture manifest SHA-256 was
`c3e43601435b5a1e92f5ee3f4ed10365ca2eff826106aee6a71863fcc3904389`.

D15 used `/tmp/ilnp-t07-d15/` for direct runs. S10 passed both cases
affected by F006. K08 produced
`/nix/store/xmkpdx0whfi8bwcvwgfs71myfyz1wx68-ilnp-handover-kvm`.
Its capture manifest SHA-256 was
`02b73a56b9d2ae0fe51fe7408d2f139d80a9356d905da8b7a3551d74f5aeb71b`.
In M01 the idle stream resumed on link 1 before link 0 went down.
The first echo took 13.902 ms with 4-byte nonces and 10.310 ms with
12-byte nonces. In P05 the `c-two-4/client.log` transcript showed
a second race. One probe wrote its digest between two parts of
another probe's query. D16 gives each C probe its own pipe and
serializes complete lines on the console.

U02 failed at the ten-marker check after timeout. Both endpoints
agreed on the first 60 records. All 197 ILNP packets matched across
r0 and rs after normalizing the hop limit. The first transmission of
record 61 entered the router at 1798239457.495081 and left it at
1798239462.752770 in the same QEMU process. The 5.257689 s forwarding
delay alone exceeded the active budget. The normalized IPv6 packet
SHA-256 was `a704c7d1b3aefcce1ca7b125e773d9e17986ddf42ced7987e7851c68e79d75d4`.
For S11, Nix reused the other 13 outputs and rebuilt the same locator
derivation in isolation with `--max-jobs 1`. The maximum forward delay
fell to 1.397 ms and the longest echo gap was 105.544 ms. Both captures
had 385 ILNP packets. The original connection delivered ten more
markers after five unanswered offers. The five-second limit was unchanged.

### Shared session evidence

D16 used fresh guests under `/tmp/ilnp-t07-d16/`. Every directory passed
its artifact hash check and two independent replays. Packet totals include
timer ticks. The active echo gap excludes planned idle time.
P06 also repeated each c-two nonce size twice with fresh guests
in the directories ending in `-1` and `-2`. Across all six runs the
endpoints agreed on all 701 records and their running digests. The
final digests matched the reassembled TCP bytes.

| Directory | Nonce | ILNP packets | Markers | Exchanges | Longest active gap | Observation |
|---|---|---:|---:|---:|---:|---|
| c-two-4-1 | 4 B | 347 | 42 | 2 | 3305.268 ms | 59 and 52 records |
| c-two-4-2 | 4 B | 411 | 42 | 2 | 592.486 ms | 67 and 67 records |
| c-two-12-1 | 12 B | 326 | 42 | 2 | 518.381 ms | 57 and 55 records |
| c-two-12-2 | 12 B | 310 | 42 | 2 | 176.945 ms | 55 and 55 records |
| go-controls-4 | 4 B | 305 | 45 | 0 | 152.958 ms | Idle 5.301 s, first echo 42.433 ms, FIN after record 81 |
| go-controls-12 | 12 B | 309 | 45 | 0 | 113.367 ms | Idle 5.296 s, first echo 28.783 ms, FIN after record 82 |
| c-two-4 | 4 B | 346 | 42 | 2 | 124.189 ms | 61 and 61 records |
| c-two-12 | 12 B | 328 | 42 | 2 | 123.667 ms | 56 and 56 records |
| c-4 | 4 B | 26 | 10 | 0 | 8.159 ms | 10 records |
| c-12 | 12 B | 26 | 10 | 0 | 9.701 ms | 10 records |
| two | 12 B | 1320 | 86 | 6 | 109.853 ms | 43 echoes per listener, seven query barriers |
| close-4 | 4 B | 601 | 54 | 4 | 161.995 ms | FIN after record 76 |
| close-12 | 12 B | 677 | 54 | 4 | 114.605 ms | FIN after record 76 |
| idle-4 | 4 B | 314 | 43 | 2 | 209.597 ms | Idle 4.156 s, first echo 26.779 ms |
| idle-12 | 12 B | 381 | 43 | 2 | 112.314 ms | Idle 6.236 s, first echo 34.227 ms |
| go-ilnpnet | 4 B | 173 | 21 | 2 | 100.387 ms | One dial and accept, ConnInfo at both ends |
| go-ordinary | 4 B | 611 | 43 | 6 | 105.561 ms | Seven plain echoes on one fixed tuple |

In [close.json](../nix/microvms/scenarios/close.json) the first stream
closed after its 22nd marked echo. Both FINs preceded the second move.
The survivor delivered 32 markers in total. In
[idle.json](../nix/microvms/scenarios/idle.json) the active stream
echoed on link 1 while the second stream was still idle. Both endpoints
reported the original idle cookie and new locator at sequence 16.
Record 17 echoed before withdrawal. The two streams delivered 21
and 22 markers. All five M02 captures showed one
handshake per port, one nonce per direction and one LU and ACK per
expected exchange.

| Evidence | Location or SHA-256 |
|---|---|
| Direct runner | `/nix/store/rzl497iidqbmyf670wx67wl8wfx4ldag-test-handover-vm/bin/test-handover-vm` |
| Replay | `/nix/store/7fls8zc6pll69imc5xyx8csdfzch2dr1-ilnp-trace-0.1.0-dev/bin/ilnp-trace` |
| Fourteen-patch SHA256SUMS | `a817b180ea7442eb7fb53ae0ddf13bac03ac0ce39b7e462b80934cce03ab8827` |
| Sorted GNU SHA-256 manifest of the 17 relative result.json paths above | `12cd97dcebd03c25f29f2e6d4b52de3ae7eb32513d0888506ae0d42ed1baf37b` |
| S11 contract | `/nix/store/0sa8y5mcvjkq87b9y08rak9cyjfzvp6h-ilnp-contract-kvm` |
| S11 locators | `/nix/store/nq6xcj07f0ywngmy0d902kz5k6kbsdfg-ilnp-locators-kvm` |
| S11 sessions | `/nix/store/yzdk9dkqlfbll13ihi8nqjck23ys6qp2-ilnp-sessions-kvm` |
| K09 output | `/nix/store/y3rgw8jlbpwj656yvljf2cad5ff60p04-ilnp-handover-kvm` |
| K09 capture manifest | `99e7dd40a77bcfaaf91b4532c905ac7047d10f69fa73f3477fe25d78bdb37b3c` |

### TCP and MTU evidence

N01 used the fourteen-patch kernel. With an 8 KiB send buffer and
8 KiB receive buffer, the client filled its send queue while the
server paused reads for 500 ms. During the eight seconds after the
pause, the server read only 40 times the negotiated MSS at either nonce size.
The diagnostic repeat showed about 208 ms between segments, a
7,140-byte advertised window and zero retransmissions. The same
ordinary IPv6 transfer completed. The first failure and the diagnostic
logs are under `/tmp/ilnp-t06-3dUtYl/{tcp,compare2}/`.

Disabling offloads on the veth left TCP free to use software generic
segmentation offload (GSO). The ILNP transmit path rejects a multi-segment
buffer because the identifier-based checksum applies to each segment.
[Patch 15](../upstream/patches/linux/0015.patch) calls `sk_gso_disable`
on successful strict opt-in, before route setup. Accepted children inherit
the listener's setting. The transmit guard is unchanged.

N02 ran the [namespace matrix](../nix/README.md#tcp-and-mtu-tests) on
both the enabled and KUnit builds. Each guest used 36 fresh pairs and
72 distinct socket cookies. Every TCP-006 transfer went through a
zero window and a blocked write. Both directions delivered the exact
262,144 bytes, a subsequent echo and ordered EOFs. The eight-second
drain limit stayed in place. Times below start when reads resume.

| Nonce | Receiver | Bytes accepted by sender before drain | Blocked writes per run | Enabled drain (ms) | KUnit drain (ms) |
|---|---|---:|---:|---:|---:|
| IPv6 control | server | 28,560 | 16 | 0.818 | 0.827 |
| IPv6 control | client | 30,048 | 17 | 0.868 | 1.165 |
| 4 B | server | 18,460 | 26 | 1.720 | 1.047 |
| 4 B | client | 18,460 | 26 | 0.999 | 1.111 |
| 12 B | server | 18,356 | 26 | 1.000 | 1.108 |
| 12 B | client | 18,356 | 26 | 1.047 | 1.230 |

Both peers reported MSS changes of 1420 → 1200 and 1412 → 1192 bytes.
With timestamps negotiated and offloads disabled, MSS+1 produced a
full-size IPv6 packet followed by an 81- or 89-byte packet in each
direction. The [variant register](#t06-register) records each observed
length. The disabled kernel image was byte-identical to D16.

| D18 evidence | Location or SHA-256 |
|---|---|
| N02 output | `/nix/store/h23xm1gpiyk7pna8m6pd5mmpbds1f42k-ilnp-tcp-kvm` |
| N02 variants.json | `60646955f27b732489ec4cf7614ddd73805feaa4d848b1d594fb534646cde23b` |
| Fifteen-patch SHA256SUMS | `0dc192a2bde99673c0901454ecb7da83ec0e4b856933d54f2774acf97eb077bc` |
| S12 contract | `/nix/store/s4wch426n28jnxdvkmap4ngj8ihniiil-ilnp-contract-kvm` |
| S12 locators | `/nix/store/ydm1bszsza0snjzy0b4wlknn6a9iqfab-ilnp-locators-kvm` |
| S12 sessions | `/nix/store/m4yk3xih74r7hpdd2hi9cv19m9w600w8-ilnp-sessions-kvm` |
| K10 output | `/nix/store/6jvwim9n3p7lf1xd1k2hf6d6d0hsl0kr-ilnp-handover-kvm` |
| K10 capture manifest | `5bca8c2a93e525cb7a6f04398e01bcfc85ef7c7143ae0a3645857d99b0ebf5b3` |
| M03 runner | `/nix/store/nyiyhgczc4rbvx2cbkrkbhw27zcx19kh-test-handover-vm` |
| M03 sorted result.json manifest | `3915449e90538ac49613ba8809bd2ec220d7430e76c0b97ffd0446a2892af62f` |
| P07 sorted result.json manifest | `f27330c717456c3b602658375523ffc4f85beb245185b04589116b097c0fd449` |

### Routed MTU evidence

N03 ran the [routed matrix](../nix/README.md#tcp-and-mtu-tests) at
both nonce lengths on the enabled kernel. Each row used fresh guests.
The client and router had matching access MTUs. The server's route
to each usable prefix had the same MTU. This measures TCP behavior
after a route change with a known reverse MTU. It leaves ICMPv6
Packet Too Big discovery untested.

| Case | Active links | MSS at 4 B (bytes) | MSS at 12 B (bytes) | Largest IPv6 data packet per stage (bytes) | Marked echoes per run |
|---|---|---|---|---|---:|
| `MTU-003` | A → B → C | 1420 → 1200 → 1420 | 1412 → 1192 → 1412 | 1500 → 1280 → 1500 | 35 |
| `MTU-004/1279` | A → A | 1420 → 1420 | 1412 → 1412 | 1500 → 1500 | 22 |
| `MTU-004/1280` | A → B | 1420 → 1200 | 1412 → 1192 | 1500 → 1280 | 23 |
| `MTU-004/1281` | A → B | 1420 → 1201 | 1412 → 1193 | 1500 → 1281 | 23 |

The MSS and packet maxima agreed in both directions. Both endpoints
kept their original socket cookies. The eight runs completed eight
moves and 18 segmented echoes. The maximum gap between echoes was
308.048 ms. Two independent replays of each capture matched the
stored verification, including packet sizes and marker order.

The first 1279-byte trial rejected the address with `EINVAL`. The
guest had expected an extended netlink diagnostic. It now accepts
either diagnostic and checks that both devices are up with no IPv6
configuration, address or route. Both final runs recorded zero
Locator Updates and zero acknowledgements on A and the fixed link.

| D19 evidence | Location or SHA-256 |
|---|---|
| N03 output | `/nix/store/shxa8yxxhkfczrrf5nv3x3gl177mgxfa-ilnp-tcp-kvm` |
| N03 variants.json | `6876b8c80d20e93db3d249b633668039d5ddef0643e38cb18307aa9b69806cda` |
| Replay | `/nix/store/nadgsklljjpv8imzbv883gcxjxvpyg9j-ilnp-trace-0.1.0-dev/bin/ilnp-trace` |

### Stream and session evidence

N04 used the [C close command](../upstream/patches/linux/0016.patch)
on the tenth marked record. Both endpoints reached EOF at both nonce
sizes. In TCP-005 the client sent FIN with the last 1256 or 1272 data
bytes. The server queried `IPV6_ILNP_INFO` after entering CLOSE_WAIT.
The kernel reports negotiation only in ESTABLISHED, so the probe
exited with unread bytes and the client received a reset. D21 checks
both sockets during the preceding marked echoes. Replay counts FIN
after its payload, even when they share a segment.

With 16 active clients N04 verified the initial 160 markers and both
kernels reported 16 attached flows at overlap. Sampling the five
captures while all clients sent ticks failed to find a complete
snapshot in eight seconds. The saved captures matched across the
router but still contained incomplete exchanges. D21 waits for all
clients to finish their outstanding echoes before each live comparison.
Both guests continue running, and clients resume after the check.

A separate MTU-004/1281 trial stopped during the initial 4096-byte
echo on A. The client retransmitted its last 1272 bytes. The server
included a duplicate SACK with the timestamp, making the final reverse
packet 1372 bytes. The old verifier rejected the extra option. The
updated verifier accepted the same 39-packet prefix through record 76,
with all 11 markers intact. This diagnostic prefix does not count as a
completed move. N05 repeated the full test in fresh guests.

N05 ran [all T06 rows](../nix/README.md#tcp-and-mtu-tests). The 16
shutdown and shared-session labs delivered 1606 marked echoes and
40 acknowledged updates. The longest gap was 754.072 ms.
Every shared run used the KUnit build and both endpoints passed all 125
kernel cases. Each observed one session and zero pending negotiations.

| Scenario | Marked echoes per run | Updates per run | Result at both nonce sizes |
|---|---:|---:|---|
| `TCP-001` | 10 | 0 | C digests and record counts matched the capture. Both probes exited cleanly |
| `TCP-005` | 22 | 2 | After withdrawal, 64 records and EOF each way. Reverse data started after client FIN |
| `MULTI-001` | 86 | 6 | Two original streams through three moves |
| `MULTI-002` | 54 | 4 | Two attached flows on the first move, one on the second |
| `MULTI-003` | 43 | 2 | Both flows attached while one paused. Its next record echoed before the cut |
| `MULTI-004/4` | 84 | 2 | Four flows on ports 9002 through 9005 |
| `MULTI-004/8` | 168 | 2 | Eight flows on ports 9002 through 9009 |
| `MULTI-004/16` | 336 | 2 | Sixteen flows on ports 9002 through 9017 |

| D21 evidence | Location or SHA-256 |
|---|---|
| N05 output | `/nix/store/z4c9ddy9ik5hyswbd3rjkz5znn0hbi91-ilnp-tcp-kvm` |
| N05 variants.json | `532d9d0c44226170460c8605d027a20fb2fce8894ea662f391474cfd4cd1d438` |
| Seventeen-patch SHA256SUMS | `c6c86e988cff39e29efa9570f05ca18a8715e84afc8c6680d91a167f2ea5441c` |
| S13 contract | `/nix/store/karb6jbhfkfcmp8p2irfnddgz9jxb2bz-ilnp-contract-kvm` |
| S13 locators | `/nix/store/aaf41jck1hpg4lsa4fvrp2m8lv6ynb4m-ilnp-locators-kvm` |
| S13 sessions | `/nix/store/0rqdz72ai961n2q0l42swqv0ilj4x5ki-ilnp-sessions-kvm` |
| K11 output | `/nix/store/2i9w752x16s6474s6c2ahlvxhmp0mbkn-ilnp-handover-kvm` |
| Replay | `/nix/store/xjrwpf425v6nvp7d9b2d1r7r2s8pa808-ilnp-trace-0.1.0-dev/bin/ilnp-trace` |

### Blockers and decisions

| Task or finding | Blocker or decision | Owner and next action | Resolution and evidence |
|---|---|---|---|
| F008 | Concurrent labs exceeded the echo budget once | Compare r0 and rs timestamps on recurrence and record host scheduling data | Isolated S11 passed. The source of the forwarding delay is open |
| F017 | PS/2 race during two KCSAN boots | Track the driver independently | The debug guests use serial consoles |
| F018 | Echo timeout during parallel MOVE-004 | Compare isolated and concurrent runs | X05 failed on link 3. X06 and X07 passed serially |

### Limitations

The release profile covers a moving client and fixed server. The largest
group uses 16 ports on one NID pair. Session and flow counts are sampled
separately while the set of sockets is stable. No concurrent attach or
detach is inferred from those samples. The scale cases briefly stop sending
timer records for capture checks. The five-second echo deadline remains
active throughout.
The delay cases also drain outstanding echoes before live capture
checks. The 250 ms pause buffers traffic while the interface stays up.
The default non-strict KCSAN configuration samples accesses. A clean run covers the exercised schedules
and provides no guarantee about every possible interleaving.
C03 later passed acceptance on a single candidate.

### Implementation log

| UTC date | Task IDs | Change or reopened result | Evidence |
|---|---|---|---|
| 2026-12-25 | T00–T02, T07, T08 | Updated ABI boundaries, added named wire, identity and trace tables, KTAP reader, result snapshots and single-stream schedules | Inventory, H01, G00, G01 |
| 2026-12-25 | T01, T07, T08 | Fixed F001 and replayed all twelve scheduled runs | H02, H03, P01, P02 |
| 2026-12-25 | T01, T02 | Added 34 KUnit rows, KTAP version 2 reader and a per-variant report for the required layers | W01, H04 |
| 2026-12-25 | T02, T07-T03 | Repeated KVM and Nix checks, added offline drop matching and replayed earlier captures | W02, G02 |
| 2026-12-25 | T03 | Added C socket tables, mixed nonce queries and control checks, exported patch 11 and repeated L11 | A01, K03, H05, A02, K04 |
| 2026-12-25 | T04-T02, T10 | Verified timeout, ordinary coexistence, public Go API and named DNS, fallback and TLS cases | U01, G03, V03, H06 |
| 2026-12-25 | T04, T05-T02 | Verified 71 new kernel cases, two live scenarios, route withdrawal and prior regressions | W03, L01, A03, K05, H07 |
| 2026-12-25 | T05-T02, T05-T03 | Recreated a namespace pair during transfer and checked the original path on both sockets during interface reuse | NS01, L02 |
| 2026-12-25 | T05, T01-T02 | Added session and snapshot cases, enforced KTAP version 4, exercised route recovery and measured interrupted cleanup | S01–S08, F002–F004 |
| 2026-12-25 | T04 | Aligned timeout diagnostics with the closed capture and verified the regression | S06, F005, S08 |
| 2026-12-25 | T07 | Validated scheduled ports, verified two simultaneous flows and replayed V02 and P02 before closing the decoder task | H08, P03, K06 |
| 2026-12-25 | T07, T10, T06 | Verified stream controls and C digests, fixed interleaved diagnostics and exercised closure and idle across moves | H09–H11, S09–S11, F006–F008, U02, K07–K09, P04–P06, V05, M02 |
| 2026-12-26 | T06 | Added isolated TCP and MTU rows, reproduced slow bulk sends and disabled GSO on strict sockets | N01, F009, H12, N02, S12, K10, M03, P07 |
| 2026-12-26 | T06-T02 | Verified original sockets and segmented traffic across routed MTU changes and the IPv6 minimum | H13, N03 |
| 2026-12-26 | T06-T01 and T06-T03 | Checked orderly shutdown, moved half-close and shared session counts through 16 simultaneous flows | F010, F011, F012, N04, H14, N05, S13, K11 |
| 2026-12-26 | T08 | Verified four overlapping links and stationary traffic, then replayed all 16 variants | H15, P08, P09 |
| 2026-12-26 | T09-T01 and T09-T03 | Calibrated the private queue and verified handover after out-of-order delivery | F013, Q01–Q03, H16 |
| 2026-12-26 | T09-T02 | Verified late locator replies, first-reply loss and timeout recovery. All P0 rows have passing evidence | Q04, Q05, H17 |
| 2026-12-26 | T09-T03 | Verified the final eight P1 cases and repeated the full delivery suite | Q06, Q07, H18 |
| 2026-12-26 | T11-T02 | Verified 100 transfers and complete namespace teardown in one boot | E01, H19 |
| 2026-12-26 | T11-T01 | Verified incremental replay, one 100-move connection and all 32 seeded routes. Repeated seed 31 with fresh markers | E02–E04, H20 |
| 2026-12-26 | T11-T03 | Verified both debug builds with full kernel logs, namespace fixtures, C controls and Go recovery | E05, E06, H21 |
| 2026-12-26 | T12 | Packaged the Go and KUnit checks and replayed the unit and debug reports | W04, H21 |
| 2026-12-26 | T12 | Packaged the 34 endurance variants and verified offline replay | E07, E08 |
| 2026-12-26 | T12 | Verified the combined extended report and measured live address readiness and replay times. Debug repeat stopped on an interrupted query | X01, E08, E09, F014 |
| 2026-12-26 | T12 | Added the fast subset, reused individual runs and separated probe output from the console. Kept the client address checks and echo limits | H22–H25, X02, X03, F015 |
| 2026-12-26 | T12 | Moved modern guest commands to virtio and removed the PS/2 device from debug endpoints. Verified debug, endurance and L11 | H26, H27, E10–E13, K12, F016, F017 |
| 2026-12-26 | T12 | Reused the five fast results, retried one failed parallel run in isolation and timed the full serial suite | X04–X07, H28, F018 |
| 2026-12-26 | T12 | Serialized live labs, added fresh campaigns and waited for virtio registration. Rechecked the historical command path, soak, L11 and fast targets | H29, R01, E14, K13, H30 |

## Task and variant registers

Each group links to its plan table. **Baseline** records how the design
classified the parent template, with known variant exceptions. Partial
coverage requires inspection at T00. The implementation state and execution
verdict describe this campaign only.

## T00 register

[T00 Baseline and evidence](linux-ilnp-testing-implementation-plan.md#t00-baseline-and-evidence)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T00-T01 | Pin the candidate | Complete | 32bab24 | B01 | KVM builder, hashes and toolchain recorded |
| T00-T02 | Inventory the tests | Complete | — | Inventory | See the baseline inventory below |
| T00-T03 | Reproduce L11 | Complete | 32bab24 | B01 | All nine checks and five strict replays passed |

### Baseline inventory

The register maps each variant to the [catalogue](linux-ilnp-testing-design.md#case-catalogue)
by its ID before the slash. Use the **Baseline** column with this index.
**New** means a gap for that variant. **Partial** identifies the nearest
test below. The missing inputs or observations are required even when the
older suite passed. For mixed-layer variants, check each layer separately.
All six EXP observations are outside the baseline.

| Family | Tests in the nine-patch baseline and gaps | Class review |
|---|---|---|
| WIRE | [Nonce](../ilnpv6/nonce_test.go), [LU](../ilnpv6/update_test.go), TestPacketLocatorUpdate and ilnp_test_wire cover nonce lengths, one and two entries, short bodies and bad sums. Missing independent field and capacity sweeps. | All five classes |
| NID | TestVerifyChecksum, ExampleChecksum and ilnp_test_wire cover the moving source. ilnp_test_isolation changes a peer prefix. Missing peer checksum and full half-value matrices. | All five |
| ABI | ilnp_tcp main and query exercise 4, 12, retry from 8, UDP, late opt-in, both cookies and a 44-byte query. stress.py pair covers device binding. disabled and strict-errors cover controls. No short-query sweep. | All five |
| LOC | No direct collection or selection table. Live offers exercise two prefixes. | All five |
| LU | c-handover and c-timeout check exchanges and retry exhaustion. ilnp_test_ack varies preference, generation, attempt 6 and cleared state. ilnp_test_reordering tests delivery before a move. Missing remaining field and attempt combinations. | All five |
| TIME | ilnp_test_limit expires one entry. ilnp_test_reordering checks active and expired candidates. Neither controls the tick on both sides of a deadline. | Boundary rows include success and rejection. Wrap is a corner. |
| SESSION | ilnp_test_isolation checks duplicate begin and lookup. ilnp_test_limit fills 32, rejects 33, reaps and retries. Confirmed capacity, sharing and snapshots remain gaps. | All five |
| ROUTE | ilnp_test_isolation tests stale publication. stress.py wait_for_retry and exercise recycle index 42. go-handover checks both routes. Missing unreachable-source recovery. | Route states are categorical. |
| NETNS | ilnp_test_isolation and stress.py pair separate identical tuples. guest.py smoke exercises partial setup cleanup. Missing recreation during another flow. | Identity and teardown order are categorical. |
| TCP | c checks one handshake. stress.py retransmit and exercise check retries, FIN, TIME_WAIT, early bind and reset. Missing transfer sizes, backpressure and post-move close. | Negative bind and reset outcomes are part of close sequences. |
| MTU | stress.py lower_mtu and exchange check MSS, delivery and echo length. Missing per-packet cutover evidence and IPv6 minimum neighbors. | Boundary rows cover both usable and unusable sizes. |
| MULTI | go-two covers two ports and shared LUs. Planned close, idle and larger sets need new controls. | Single-flow minimum in TCP. No specified failure above 16 lab ports. |
| TRACE | TestHandoverProof checks reordered data, wrap, reconnect, marker order and packet multiplicities. Missing size sweep and event journal. | All five |
| MOVE | go-handover and go-reuse cover forward and delayed reuse with 4 bytes. go covers a short stationary interval. c-timeout ends before recovery. Other schedules need extensions. | All five |
| REG | ipv6, disabled and go-handover establish fresh connections. Missing a fixed plain stream kept open across cuts. | Control policies are categorical. |
| GO | TestDialContext, TestShare and TestHTTPTransport check candidate order, fallback, deadlines and TLS with test transports. Missing live Dialer handover. | Policy cases are categorical. Size bounds belong to ABI. |
| SOAK | No sustained schedule in the baseline. | Upper loads and interactions only. Short runs and refusals belong to the suites above. |

The [five registered KUnit names](../nix/microvms/testdata/ilnp-cache.ktap)
match the nine-patch baseline. The saved log tests the reader only. Each regression
will retain its original classification and link to a finding.

## T01 register

[T01 Table and result infrastructure](linux-ilnp-testing-implementation-plan.md#t01-table-and-result-infrastructure)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T01-T01 | Name and isolate each variant | Complete | b255458728b3 | W01, H04 | Named Go and KUnit rows with fresh fixtures and managed cleanup |
| T01-T02 | Parse KUnit results | Complete | — | H03, H04, W01 | Version 2 checks groups, individual IDs and totals on both endpoints |
| T01-T03 | Persist evidence | Complete | — | H02, K01, P02 | JSON snapshots, failure barriers and artifact hashes checked |

## T02 register

[T02 Wire formats and identity](linux-ilnp-testing-implementation-plan.md#t02-wire-formats-and-identity)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T02-T01 | Nonce construction and options | Complete | b255458728b3 | W01 | 8 Go and 2 KUnit variants passed |
| T02-T02 | Locator Update codec | Complete | b255458728b3 | W01 | 27 Go and 27 KUnit variants passed, 30 distinct rows |
| T02-T03 | Identifier and checksum behavior | Complete | b255458728b3 | W01 | 10 Go and 5 KUnit variants passed, NID-003 also verified live |

### [T02-T01 Nonce construction and options](linux-ilnp-testing-implementation-plan.md#t02-t01-nonce-construction-and-options)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| WIRE-001/4 | Positive | Construct and round-trip a nonce | Valid, length 4, identical bytes. TLV 6 B, header 8 B | Existing | Complete | Pass | W01 Go, KUnit |
| WIRE-001/12 | Positive | Construct and round-trip a nonce | Valid, length 12, identical bytes. TLV 14 B, header 16 B | Existing | Complete | Pass | W01 Go, KUnit |
| WIRE-002/0 | Negative | Reject an empty nonce | ErrNonceLength | Existing | Complete | Pass | W01 Go |
| WIRE-002/3 | Lower boundary | One below 4 | ErrNonceLength | Existing | Complete | Pass | W01 Go |
| WIRE-002/5 | Lower boundary | One above 4 | ErrNonceLength | Existing | Complete | Pass | W01 Go |
| WIRE-002/8 | Corner | Aligned unsupported size | ErrNonceLength | Existing | Complete | Pass | W01 Go |
| WIRE-002/11 | Upper boundary | One below 12 | ErrNonceLength | Existing | Complete | Pass | W01 Go |
| WIRE-002/13 | Upper boundary | One above 12 | ErrNonceLength | Existing | Complete | Pass | W01 Go |

### [T02-T02 Locator Update codec](linux-ilnp-testing-implementation-plan.md#t02-t02-locator-update-codec)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| WIRE-003/0 | Negative | Check LU entry count | ErrLocatorCount and kernel -EINVAL | Partial | Complete | Pass | W01 Go, KUnit |
| WIRE-003/1 | Lower boundary | Check LU entry count | 20 B, round-trip succeeds | Partial | Complete | Pass | W01 Go, KUnit |
| WIRE-003/2 | Positive | Check LU entry count | 32 B, round-trip succeeds | Partial | Complete | Pass | W01 Go, KUnit |
| WIRE-004/3 | Upper boundary | Check LU entry count | 44 B, round-trip succeeds | New | Complete | Pass | W01 Go, KUnit |
| WIRE-004/4 | Upper boundary | Check LU entry count | 56 B, round-trip succeeds | New | Complete | Pass | W01 Go, KUnit |
| WIRE-004/5 | Upper boundary | Check LU entry count | Go 68 B, kernel -EINVAL | New | Complete | Pass | W01 Go, KUnit |
| WIRE-005/254 | Upper boundary | Check LU entry count | 3056 B, round-trip succeeds | Partial | Complete | Pass | W01 Go |
| WIRE-005/255 | Upper boundary | Check LU entry count | 3068 B, round-trip succeeds | Partial | Complete | Pass | W01 Go |
| WIRE-005/256 | Upper boundary | Check LU entry count | ErrLocatorCount | Partial | Complete | Pass | W01 Go |
| WIRE-006/55 | Lower boundary | Check writer capacity | -EMSGSIZE | New | Complete | Pass | W01 KUnit |
| WIRE-006/56 | Positive | Check writer capacity | Return 56, first 56 B equal fixture | New | Complete | Pass | W01 KUnit |
| WIRE-006/57 | Corner | Check writer capacity | Return 56, first 56 B equal fixture | New | Complete | Pass | W01 KUnit |
| WIRE-007/preference-0 | Lower boundary | Round-trip preference | Wire 0x0000, decoded 0 | New | Complete | Pass | W01 Go, KUnit |
| WIRE-007/preference-1 | Lower boundary | Round-trip preference | Wire 0x0001, decoded 1 | New | Complete | Pass | W01 Go, KUnit |
| WIRE-007/preference-65534 | Upper boundary | Round-trip preference | Wire 0xfffe, decoded 65534 | New | Complete | Pass | W01 Go, KUnit |
| WIRE-007/preference-65535 | Upper boundary | Round-trip preference | Wire 0xffff, decoded 65535 | New | Complete | Pass | W01 Go, KUnit |
| WIRE-007/lifetime-0 | Lower boundary | Round-trip lifetime | Wire 0x0000, decoded 0 | New | Complete | Pass | W01 Go, KUnit |
| WIRE-007/lifetime-1 | Lower boundary | Round-trip lifetime | Wire 0x0001, decoded 1 | New | Complete | Pass | W01 Go, KUnit |
| WIRE-007/lifetime-65534 | Upper boundary | Round-trip lifetime | Wire 0xfffe, decoded 65534 | New | Complete | Pass | W01 Go, KUnit |
| WIRE-007/lifetime-65535 | Upper boundary | Round-trip lifetime | Wire 0xffff, decoded 65535 | New | Complete | Pass | W01 Go, KUnit |
| WIRE-008/0 | Negative | Decode LU operation | ErrOperation and kernel -EINVAL | Partial | Complete | Pass | W01 Go, KUnit |
| WIRE-008/1 | Positive | Decode LU operation | Advertisement | Partial | Complete | Pass | W01 Go, KUnit |
| WIRE-008/2 | Positive | Decode LU operation | Acknowledgement | Partial | Complete | Pass | W01 Go, KUnit |
| WIRE-008/3 | Negative | Decode LU operation | ErrOperation and kernel -EINVAL | Partial | Complete | Pass | W01 Go, KUnit |
| WIRE-008/255 | Negative | Decode LU operation | ErrOperation and kernel -EINVAL | Partial | Complete | Pass | W01 Go, KUnit |
| WIRE-009/valid | Positive | Separate structure and checksum | Go verifies, kernel returns 0 | Existing | Complete | Pass | W01 Go, KUnit |
| WIRE-009/short | Lower boundary | Separate structure and checksum | ErrLength and kernel -EINVAL | Existing | Complete | Pass | W01 Go, KUnit |
| WIRE-009/sum | Negative | Separate structure and checksum | Go parses then ErrChecksum, kernel -EBADMSG | Existing | Complete | Pass | W01 Go, KUnit |
| WIRE-010/write | Positive | Inspect reserved bytes | Bytes 6 and 7 zero | Partial | Complete | Pass | W01 Go, KUnit |
| WIRE-010/read | Corner | Read reserved bits | Go preserves 0x1234, kernel accepts | Partial | Complete | Pass | W01 Go, KUnit |

### [T02-T03 Identifier and checksum behavior](linux-ilnp-testing-implementation-plan.md#t02-t03-identifier-and-checksum-behavior)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| NID-001/local | Positive | Change only local locator | TCP sum unchanged, ICMPv6 matches full-address fixture | Partial | Complete | Pass | W01 Go, KUnit |
| NID-002/local | Negative | Reject different local NID | -EINVAL | New | Complete | Pass | W01 KUnit |
| NID-001/peer | Positive | Change only peer locator | TCP sum unchanged, ICMPv6 matches full-address fixture | Partial | Complete | Pass | W01 Go, KUnit |
| NID-002/peer | Negative | Reject different peer NID | -EINVAL | New | Complete | Pass | W01 KUnit |
| NID-003 | Corner | Publish peer prefix B | Miss then hit, A no longer exact | Existing | Complete | Pass | W01 KUnit, KVM |
| NID-004/locator-0 | Lower boundary | Assemble locator half | Extract 0000000000000000 in network order | New | Complete | Pass | W01 Go |
| NID-004/locator-1 | Lower boundary | Assemble locator half | Extract 0000000000000001 in network order | New | Complete | Pass | W01 Go |
| NID-004/locator-fffffffffffffffe | Upper boundary | Assemble locator half | Extract fffffffffffffffe in network order | New | Complete | Pass | W01 Go |
| NID-004/locator-ffffffffffffffff | Upper boundary | Assemble locator half | Extract ffffffffffffffff in network order | New | Complete | Pass | W01 Go |
| NID-004/identifier-0 | Lower boundary | Assemble identifier half | Extract 0000000000000000 in network order | New | Complete | Pass | W01 Go |
| NID-004/identifier-1 | Lower boundary | Assemble identifier half | Extract 0000000000000001 in network order | New | Complete | Pass | W01 Go |
| NID-004/identifier-fffffffffffffffe | Upper boundary | Assemble identifier half | Extract fffffffffffffffe in network order | New | Complete | Pass | W01 Go |
| NID-004/identifier-ffffffffffffffff | Upper boundary | Assemble identifier half | Extract ffffffffffffffff in network order | New | Complete | Pass | W01 Go |

## T03 register

[T03 Socket contract](linux-ilnp-testing-implementation-plan.md#t03-socket-contract)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T03-T01 | Strict opt-in | Complete | f5798d201315 | A01 | 15 fresh fixtures, including six successful retries after EINVAL |
| T03-T02 | Query and option lengths | Complete | f5798d201315 | A01 | 13 C cases plus both endpoints in the live C handover |
| T03-T03 | Control builds and plain peers | Complete | f5798d201315 | A01 | Disabled endpoints and plain listener checked between ordinary echoes |

### [T03-T01 Strict opt-in](linux-ilnp-testing-implementation-plan.md#t03-t01-strict-opt-in)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| ABI-001/4 | Lower boundary | Opt in before connect and listen | Success, both negotiated=1 and size=4 | Existing | Complete | Pass | A01, variants.json |
| ABI-002/12 | Upper boundary | Opt in before connect and listen | Success, both negotiated=1 and size=12 | Existing | Complete | Pass | A01, variants.json |
| ABI-003/0 | Negative | Retry after a bad size | EINVAL then success | New | Complete | Pass | A01, variants.json |
| ABI-003/3 | Lower boundary | Retry after a bad size | EINVAL then success | New | Complete | Pass | A01, variants.json |
| ABI-003/5 | Lower boundary | Retry after a bad size | EINVAL then success | New | Complete | Pass | A01, variants.json |
| ABI-003/8 | Negative | Retry after a bad size | EINVAL then success | Existing | Complete | Pass | A01, variants.json |
| ABI-003/11 | Upper boundary | Retry after a bad size | EINVAL then success | New | Complete | Pass | A01, variants.json |
| ABI-003/13 | Upper boundary | Retry after a bad size | EINVAL then success | New | Complete | Pass | A01, variants.json |
| ABI-004/UDP | Negative | Reject unsupported socket | EOPNOTSUPP | Existing | Complete | Pass | A01, variants.json |
| ABI-004/dual-stack | Negative | Reject unsupported socket | EOPNOTSUPP | New | Complete | Pass | A01, variants.json |
| ABI-004/device-bound | Negative | Reject unsupported socket | EOPNOTSUPP | Partial | Complete | Pass | A01, variants.json |
| ABI-004/reuseport | Negative | Reject unsupported socket | EOPNOTSUPP | New | Complete | Pass | A01, variants.json |
| ABI-005/unconnected | Corner | Repeat opt-in | EALREADY | New | Complete | Pass | A01, variants.json |
| ABI-005/connected | Corner | Repeat opt-in | EALREADY | Existing | Complete | Pass | A01, variants.json |
| ABI-005/listening | Corner | Repeat opt-in | EALREADY | Existing | Complete | Pass | A01, variants.json |

### [T03-T02 Query and option lengths](linux-ilnp-testing-implementation-plan.md#t03-t02-query-and-option-lengths)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| ABI-007 | Positive | Query client and accepted socket | Both negotiated=1 before and after | Existing | Complete | Pass | A01, variants.json |
| ABI-008/0 | Negative | Read IPV6_ILNP_INFO | EINVAL | New | Complete | Pass | A01, variants.json |
| ABI-008/39 | Lower boundary | Read IPV6_ILNP_INFO | EINVAL | New | Complete | Pass | A01, variants.json |
| ABI-008/40 | Negative | Read IPV6_ILNP_INFO | EINVAL | New | Complete | Pass | A01, variants.json |
| ABI-008/41 | Corner | Read IPV6_ILNP_INFO | EINVAL | New | Complete | Pass | A01, variants.json |
| ABI-008/43 | Lower boundary | Read IPV6_ILNP_INFO | EINVAL | New | Complete | Pass | A01, variants.json |
| ABI-008/44 | Positive | Read IPV6_ILNP_INFO | Length 44, fields equal reference | Partial | Complete | Pass | A01, variants.json |
| ABI-008/45 | Corner | Read IPV6_ILNP_INFO | Length 44, fields equal reference, spare byte intact | New | Complete | Pass | A01, variants.json |
| ABI-009/fresh | Corner | Query before establishment | Negotiated=0, addresses zero, peer size=0, size=0 | New | Complete | Pass | A01, variants.json |
| ABI-009/opted-in | Corner | Query before establishment | Negotiated=0, addresses zero, peer size=0, size=4 | New | Complete | Pass | A01, variants.json |
| ABI-009/listening | Corner | Query before establishment | Negotiated=0, addresses zero, peer size=0, size=4 | New | Complete | Pass | A01, variants.json |
| ABI-011/3 | Lower boundary | Set option length on x86_64 | EINVAL | New | Complete | Pass | A01, variants.json |
| ABI-011/4 | Positive | Set option length on x86_64 | Success | New | Complete | Pass | A01, variants.json |
| ABI-011/5 | Upper boundary | Set option length on x86_64 | EINVAL | New | Complete | Pass | A01, variants.json |

### [T03-T03 Control builds and plain peers](linux-ilnp-testing-implementation-plan.md#t03-t03-control-builds-and-plain-peers)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| ABI-006 | Negative | Check disabled endpoints | Both return ENOPROTOOPT | Existing | Complete | Pass | A01, variants.json |
| ABI-010 | Negative | Dial plain peer in strict mode | Strict negotiation fails, no downgrade | Existing | Complete | Pass | A01, variants.json |

## T04 register

[T04 Locators and time](linux-ilnp-testing-implementation-plan.md#t04-locators-and-time)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T04-T01 | Candidate collection and selection | Complete | `39f9baf31458` | L01 | 22 cases on fresh namespaces including removal of a fifth interface |
| T04-T02 | Pending updates and delivery | Complete | `39f9baf31458` | L01 | 19 kernel cases, a move with two publications and a timeout with none |
| T04-T03 | Deadline arithmetic | Complete | `39f9baf31458` | L01 | 30 tick cases, normal and wrapped clocks, plus live worker checks |

### [T04-T01 Candidate collection and selection](linux-ilnp-testing-implementation-plan.md#t04-t01-candidate-collection-and-selection)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| LOC-001/0 | Lower boundary | Collect distinct eligible prefixes | No candidate | New | Complete | Pass | L01, four KUnit logs |
| LOC-001/1 | Lower boundary | Collect distinct eligible prefixes | 1 entry, preference 10, lifetime 60 s | New | Complete | Pass | L01, four KUnit logs |
| LOC-002/3 | Upper boundary | Collect distinct eligible prefixes | 3 entries, newest first, preferences from 10, lifetime 60 s | New | Complete | Pass | L01, four KUnit logs |
| LOC-002/4 | Upper boundary | Collect distinct eligible prefixes | 4 entries, newest first, preferences from 10, lifetime 60 s | New | Complete | Pass | L01, four KUnit logs |
| LOC-002/5 | Upper boundary | Collect distinct eligible prefixes | Decline entire set | New | Complete | Pass | L01, four KUnit logs |
| LOC-002/recover | Corner | Resume after over-capacity | Collect all four again | New | Complete | Pass | L01, four KUnit logs |
| LOC-003/tentative | Negative | Exclude ineligible B | Only A collected | New | Complete | Pass | L01, four KUnit logs |
| LOC-003/DAD-failed | Negative | Exclude ineligible B | Only A collected | New | Complete | Pass | L01, four KUnit logs |
| LOC-003/deprecated | Negative | Exclude ineligible B | Only A collected | New | Complete | Pass | L01, four KUnit logs |
| LOC-003/temporary | Negative | Exclude ineligible B | Only A collected | New | Complete | Pass | L01, four KUnit logs |
| LOC-003/link-local | Negative | Exclude ineligible B | Only A collected | New | Complete | Pass | L01, four KUnit logs |
| LOC-003/prefix-63 | Negative | Exclude ineligible B | Only A collected | New | Complete | Pass | L01, four KUnit logs |
| LOC-003/prefix-65 | Negative | Exclude ineligible B | Only A collected | New | Complete | Pass | L01, four KUnit logs |
| LOC-003/different-NID | Negative | Exclude ineligible B | Only A collected | New | Complete | Pass | L01, four KUnit logs |
| LOC-004 | Corner | Deduplicate repeated A | Only B and A, preferences 10 then 11 | New | Complete | Pass | L01, four KUnit logs |
| LOC-005/zero-lifetime | Negative | Decline candidate set | Refuse set, no ACK | New | Complete | Pass | L01, four KUnit logs |
| LOC-005/duplicate-prefix | Negative | Decline candidate set | Refuse set, no ACK | New | Complete | Pass | L01, four KUnit logs |
| LOC-005/link-local | Negative | Decline candidate set | Refuse set, no ACK | New | Complete | Pass | L01, four KUnit logs |
| LOC-005/multicast | Negative | Decline candidate set | Refuse set, no ACK | New | Complete | Pass | L01, four KUnit logs |
| LOC-006/0-65535 | Positive | Select candidate by preference | Select B | New | Complete | Pass | L01, four KUnit logs |
| LOC-006/65535-0 | Positive | Select candidate by preference | Select C | New | Complete | Pass | L01, four KUnit logs |
| LOC-006/10-10 | Corner | Select candidate by preference | Select B | New | Complete | Pass | L01, four KUnit logs |

### [T04-T02 Pending updates and delivery](linux-ilnp-testing-implementation-plan.md#t04-t02-pending-updates-and-delivery)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| LU-001 | Positive | Publish B and withdraw A | Active path B, only B advertised, pending cleared, two complete exchanges | Existing | Complete | Pass | L01, two ACKs, pending 0 twice, 21 echoes |
| LU-002/order | Negative | Reject mismatched ACK | Match false | Partial | Complete | Pass | L01, four KUnit logs |
| LU-002/count | Negative | Reject mismatched ACK | Match false | Partial | Complete | Pass | L01, four KUnit logs |
| LU-002/prefix | Negative | Reject mismatched ACK | Match false | Partial | Complete | Pass | L01, four KUnit logs |
| LU-002/preference | Negative | Reject mismatched ACK | Match false | Partial | Complete | Pass | L01, four KUnit logs |
| LU-002/lifetime | Negative | Reject mismatched ACK | Match false | Partial | Complete | Pass | L01, four KUnit logs |
| LU-003 | Corner | Repeat identical offer and ACK | Both offers acknowledged, one publication | Partial | Complete | Pass | L01, four KUnit logs |
| LU-004 | Corner | Invalidate then re-offer | Old reply ignored, new matching ACK commits once | Partial | Complete | Pass | L01, four KUnit logs |
| LU-005 | Negative | Exhaust retries | Five transmissions, zero ACKs, retry timeout, ten additional A echoes | Existing | Complete | Pass | U01, L01, 5 updates, 0 ACKs, 20 markers |
| LU-006/1 | Lower boundary | Gate first matching ACK | Accept once | Partial | Complete | Pass | L01, four KUnit logs |
| LU-006/2 | Positive | Gate first matching ACK | Accept once | Partial | Complete | Pass | L01, four KUnit logs |
| LU-006/3 | Positive | Gate first matching ACK | Accept once | Partial | Complete | Pass | L01, four KUnit logs |
| LU-006/4 | Upper boundary | Gate first matching ACK | Accept once | Partial | Complete | Pass | L01, four KUnit logs |
| LU-006/5 | Upper boundary | Gate first matching ACK | Accept once | Partial | Complete | Pass | L01, four KUnit logs |
| LU-006/6 | Upper boundary | Gate first matching ACK | Reject late reply | Partial | Complete | Pass | L01, four KUnit logs |
| LU-007/before | Corner | Classify data from B | DELIVER | Existing | Complete | Pass | L01, four KUnit logs |
| LU-007/live | Positive | Classify data from B | MOVE | Existing | Complete | Pass | L01, four KUnit logs |
| LU-007/expired | Corner | Classify data from B | DELIVER | Existing | Complete | Pass | L01, four KUnit logs |
| LU-008/exact | Positive | Classify data without nonce | DELIVER | Existing | Complete | Pass | L01, four KUnit logs |
| LU-008/other-interface | Negative | Classify data without nonce | DROP | Existing | Complete | Pass | L01, four KUnit logs |
| LU-008/changed-prefix | Negative | Classify data without nonce | DROP | Existing | Complete | Pass | L01, four KUnit logs |

### [T04-T03 Deadline arithmetic](linux-ilnp-testing-implementation-plan.md#t04-t03-deadline-arithmetic)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| TIME-001/before | Lower boundary | Confirm pending session | Return 0 | Partial | Complete | Pass | L01, four KUnit logs |
| TIME-001/exact | Lower boundary | Confirm pending session | -ETIMEDOUT | Partial | Complete | Pass | L01, four KUnit logs |
| TIME-001/after | Lower boundary | Confirm pending session | -ETIMEDOUT | Partial | Complete | Pass | L01, four KUnit logs |
| TIME-002/1s-before | Upper boundary | Evaluate live candidate | Eligible | Partial | Complete | Pass | L01, four KUnit logs |
| TIME-002/1s-exact | Upper boundary | Evaluate live candidate | Expired | Partial | Complete | Pass | L01, four KUnit logs |
| TIME-002/1s-after | Upper boundary | Evaluate live candidate | Expired | Partial | Complete | Pass | L01, four KUnit logs |
| TIME-002/60s-before | Upper boundary | Evaluate live candidate | Eligible | Partial | Complete | Pass | L01, four KUnit logs |
| TIME-002/60s-exact | Upper boundary | Evaluate live candidate | Expired | Partial | Complete | Pass | L01, four KUnit logs |
| TIME-002/60s-after | Upper boundary | Evaluate live candidate | Expired | Partial | Complete | Pass | L01, four KUnit logs |
| TIME-002/65535s-before | Upper boundary | Evaluate live candidate | Eligible | Partial | Complete | Pass | L01, four KUnit logs |
| TIME-002/65535s-exact | Upper boundary | Evaluate live candidate | Expired | Partial | Complete | Pass | L01, four KUnit logs |
| TIME-002/65535s-after | Upper boundary | Evaluate live candidate | Expired | Partial | Complete | Pass | L01, four KUnit logs |
| TIME-003/before | Corner | Poll pending update | No send | New | Complete | Pass | L01, four KUnit logs |
| TIME-003/exact | Corner | Poll pending update | One send | New | Complete | Pass | L01, four KUnit logs |
| TIME-003/after | Corner | Poll pending update | No second send | New | Complete | Pass | L01, four KUnit logs |
| TIME-004/confirm-before | Corner | Confirm pending session | Return 0 | New | Complete | Pass | L01, four KUnit logs |
| TIME-004/confirm-exact | Corner | Confirm pending session | -ETIMEDOUT | New | Complete | Pass | L01, four KUnit logs |
| TIME-004/confirm-after | Corner | Confirm pending session | -ETIMEDOUT | New | Complete | Pass | L01, four KUnit logs |
| TIME-004/candidate-1s-before | Corner | Evaluate live candidate | Eligible | New | Complete | Pass | L01, four KUnit logs |
| TIME-004/candidate-1s-exact | Corner | Evaluate live candidate | Expired | New | Complete | Pass | L01, four KUnit logs |
| TIME-004/candidate-1s-after | Corner | Evaluate live candidate | Expired | New | Complete | Pass | L01, four KUnit logs |
| TIME-004/candidate-60s-before | Corner | Evaluate live candidate | Eligible | New | Complete | Pass | L01, four KUnit logs |
| TIME-004/candidate-60s-exact | Corner | Evaluate live candidate | Expired | New | Complete | Pass | L01, four KUnit logs |
| TIME-004/candidate-60s-after | Corner | Evaluate live candidate | Expired | New | Complete | Pass | L01, four KUnit logs |
| TIME-004/candidate-65535s-before | Corner | Evaluate live candidate | Eligible | New | Complete | Pass | L01, four KUnit logs |
| TIME-004/candidate-65535s-exact | Corner | Evaluate live candidate | Expired | New | Complete | Pass | L01, four KUnit logs |
| TIME-004/candidate-65535s-after | Corner | Evaluate live candidate | Expired | New | Complete | Pass | L01, four KUnit logs |
| TIME-004/retry-before | Corner | Poll pending update | No send | New | Complete | Pass | L01, four KUnit logs |
| TIME-004/retry-exact | Corner | Poll pending update | One send | New | Complete | Pass | L01, four KUnit logs |
| TIME-004/retry-after | Corner | Poll pending update | No second send | New | Complete | Pass | L01, four KUnit logs |

## T05 register

[T05 Session ownership and isolation](linux-ilnp-testing-implementation-plan.md#t05-session-ownership-and-isolation)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T05-T01 | Session lifecycle and capacity | Complete | `4828221becb5` | S01, S06 | 13 session rows, counters and list empty after cleanup |
| T05-T02 | Snapshots and routing | Complete | `4828221becb5` and [#28](https://github.com/randomizedcoder/ilnp-go/pull/28) | S01, S06, S07 | All generations observed, stale writes rejected and same flow moved after route restoration |
| T05-T03 | Namespace teardown | Complete | [#28](https://github.com/randomizedcoder/ilnp-go/pull/28) | NS01, S03, S06 | Isolated payloads, namespace recreation and two controller interruptions verified |

### [T05-T01 Session lifecycle and capacity](linux-ilnp-testing-implementation-plan.md#t05-t01-session-lifecycle-and-capacity)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| SESSION-001/empty | Lower boundary | Read empty table | Miss, counts (0,0) | Partial | Complete | Pass | S06, lookup missed at (0,0) |
| SESSION-001/first | Positive | Begin then confirm | Miss at (1,1), hit at (1,0) | Partial | Complete | Pass | S06, miss at (1,1), hit at (1,0) |
| SESSION-002/begin | Negative | Reject duplicate begin | -EEXIST | Partial | Complete | Pass | S06, -EEXIST at (1,1) |
| SESSION-002/confirm | Negative | Reject duplicate confirm | -EALREADY | Partial | Complete | Pass | S06, -EALREADY, original nonce retained |
| SESSION-003/31 | Upper boundary | Check pending capacity | Success | Existing | Complete | Pass | S06, 31 pending |
| SESSION-003/32 | Upper boundary | Check pending capacity | Success | Existing | Complete | Pass | S06, 32 pending |
| SESSION-003/33 | Upper boundary | Check pending capacity | -ENOSPC | Existing | Complete | Pass | S06, -ENOSPC, still 32 pending |
| SESSION-003/recovery | Corner | Recover one slot | One new begin succeeds | Existing | Complete | Pass | S06, 32 → 31 → 32, expired handle rejected |
| SESSION-004/255 | Upper boundary | Check confirmed capacity | Success | New | Complete | Pass | S06, 255 confirmed |
| SESSION-004/256 | Upper boundary | Check confirmed capacity | Success | New | Complete | Pass | S06, 256 confirmed |
| SESSION-004/257 | Upper boundary | Check confirmed capacity | -ENOSPC | New | Complete | Pass | S06, -ENOSPC, still 256 confirmed |
| SESSION-004/recovery | Corner | Recover one slot | One new begin succeeds and confirms | New | Complete | Pass | S06, 256 → 255 → 256, zero pending |
| SESSION-005 | Corner | Detach shared flows | First detach preserves second flow and lookup, last release allows removal. Counts return to zero | New | Complete | Pass | S06, four refs, then three and two, empty after reap |

### [T05-T02 Snapshots and routing](linux-ilnp-testing-implementation-plan.md#t05-t02-snapshots-and-routing)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| SESSION-006 | Corner | Read concurrent snapshots | Each read matches one complete generation, no mixed interface/address pair, each reader sees nondecreasing generations | New | Complete | Pass | S06, two readers saw generations 1–101 |
| ROUTE-001 | Corner | Reject stale publication | First succeeds at generation 2, stale write returns -EAGAIN, generation stays 2 | Existing | Complete | Pass | S06, -EAGAIN, retained path 2 |
| ROUTE-002 | Negative | Recover source-specific lookup | Stay on A, no B offer while lookup fails. Move after restoration | New | Complete | Pass | S06 and S07, no updates on A while blocked, then 31 total echoes |
| ROUTE-003 | Corner | Recreate candidate during retries | Observe a new offer and retry, A echoes during each cycle, close delivers reset | Existing | Complete | Pass | NS01, S06, both cycles on A then reset |
| ROUTE-004 | Positive | Refresh cached A route | New traffic uses B in both directions, old return route absent, both queries show B | Existing | Complete | Pass | L01, K05, S06, exact route absent, ten B echoes |

### [T05-T03 Namespace teardown](linux-ilnp-testing-implementation-plan.md#t05-t03-namespace-teardown)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| NETNS-001 | Positive | Isolate identical tuples | Distinct payloads return only to their senders, lookups remain local | Existing | Complete | Pass | NS01, S06, isolated lookups and distinct echoes |
| NETNS-002 | Corner | Recreate a namespace pair | Surviving pair returns ten fresh echoes, recreated pair negotiates independently, no residual namespaces | New | Complete | Pass | NS01, S06, six namespaces, ten echoes per pair |
| NETNS-003/setup | Negative | Interrupt guest controller | Failure reported, all owned guests, namespace names and control sockets removed | Existing | Complete | Pass | S06, two links ready, original inventory restored |
| NETNS-003/operation | Negative | Interrupt guest controller | Failure reported, all owned guests, namespace names and control sockets removed | Existing | Complete | Pass | S06, five pings passed, original inventory restored |

## T06 register

[T06 TCP and MTU](linux-ilnp-testing-implementation-plan.md#t06-tcp-and-mtu)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T06-T01 | Stream behavior | Complete | Working tree | N02, N04, N05 | All 12 rows passed including C shutdown and the moved half-close |
| T06-T02 | Path MTU | Complete | Working tree | N02, N03 | All 14 namespace and four routed rows passed |
| T06-T03 | Shared sessions | Complete | Working tree | M02, N04, N05 | Six rows at both nonce sizes with direct counts on both peers |

### [T06-T01 Stream behavior](linux-ilnp-testing-implementation-plan.md#t06-t01-stream-behavior)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| TCP-001/4 | Positive | Negotiate and echo | Ten exact marked echoes and one handshake per run | Existing | Complete | Pass | N05, Ten markers, matching counts and digests, both EOFs |
| TCP-001/12 | Positive | Negotiate and echo | Ten exact marked echoes and one handshake per run | Existing | Complete | Pass | N05, Ten markers, matching counts and digests, both EOFs |
| TCP-002/0 | Lower boundary | Check record length | Exactly 0 data bytes before delimiter, no EOF | New | Complete | Pass | N02, 0 B, delimiter and both EOFs |
| TCP-002/1 | Lower boundary | Check record length | Exactly 1 data bytes before delimiter, no EOF | New | Complete | Pass | N02, 1 B, delimiter and both EOFs |
| TCP-002/63 | Corner | Check record length | Exactly 63 data bytes before delimiter, no EOF | New | Complete | Pass | N02, 63 B, delimiter and both EOFs |
| TCP-002/64 | Positive | Check record length | Exactly 64 data bytes before delimiter, no EOF | New | Complete | Pass | N02, 64 B, delimiter and both EOFs |
| TCP-002/65 | Corner | Check record length | Exactly 65 data bytes before delimiter, no EOF | New | Complete | Pass | N02, 65 B, delimiter and both EOFs |
| TCP-003 | Corner | Recover retransmission | TCP_INFO total retransmits increases, server reads `retry` once, client reads `echo`, next exchange succeeds | Existing | Complete | Pass | N02, 0 → 1 retransmits, retry once, echo and next |
| TCP-004 | Corner | Retain closed tuple | Ordered EOFs, TIME_WAIT present, early bind returns EADDRINUSE | Existing | Complete | Pass | N02, Both EOFs, TIME_WAIT, EADDRINUSE |
| TCP-005 | Corner | Half-close after a move | All queued bytes arrive before EOF, final reverse record arrives once, no unexpected reset | New | Complete | Pass | N05, Both sizes, 4096 bytes and client FIN before the reply on B |
| TCP-006 | Upper boundary | Resume after backpressure | Sender resumes, exact stream digest and byte count, next exchange succeeds. Record window and blocked writes | New | Complete | Pass | N02, F009 fixed, 256 KiB both ways and fresh echo |
| TCP-007 | Corner | Reset during pending LU | Peer observes reset, teardown completes, no remaining fixture namespaces | Existing | Complete | Pass | N02, Two matching offers, reset, no namespaces |

### [T06-T02 Path MTU](linux-ilnp-testing-implementation-plan.md#t06-t02-path-mtu)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| MTU-001/4 | Lower boundary | Resynchronize MSS | TCP_MAXSEG 1420 → 1200 B | Existing | Complete | Pass | N02, 1420 → 1200 B on both ends |
| MTU-002/4-1500-1419 | Upper boundary | Check effective MSS boundary | Exactly 1419 bytes echoed once in order | Partial | Complete | Pass | N02, 1499 B IPv6 each way |
| MTU-002/4-1500-1420 | Upper boundary | Check effective MSS boundary | Exactly 1420 bytes echoed once in order | Partial | Complete | Pass | N02, 1500 B IPv6 each way |
| MTU-002/4-1500-1421 | Upper boundary | Check effective MSS boundary | Exactly 1421 bytes echoed once in order | Partial | Complete | Pass | N02, 1500 + 81 B IPv6 each way |
| MTU-002/4-1280-1199 | Upper boundary | Check effective MSS boundary | Exactly 1199 bytes echoed once in order | Partial | Complete | Pass | N02, 1279 B IPv6 each way |
| MTU-002/4-1280-1200 | Upper boundary | Check effective MSS boundary | Exactly 1200 bytes echoed once in order | Partial | Complete | Pass | N02, 1280 B IPv6 each way |
| MTU-002/4-1280-1201 | Upper boundary | Check effective MSS boundary | Exactly 1201 bytes echoed once in order | Partial | Complete | Pass | N02, 1280 + 81 B IPv6 each way |
| MTU-001/12 | Lower boundary | Resynchronize MSS | TCP_MAXSEG 1412 → 1192 B | Existing | Complete | Pass | N02, 1412 → 1192 B on both ends |
| MTU-002/12-1500-1411 | Upper boundary | Check effective MSS boundary | Exactly 1411 bytes echoed once in order | Partial | Complete | Pass | N02, 1499 B IPv6 each way |
| MTU-002/12-1500-1412 | Upper boundary | Check effective MSS boundary | Exactly 1412 bytes echoed once in order | Partial | Complete | Pass | N02, 1500 B IPv6 each way |
| MTU-002/12-1500-1413 | Upper boundary | Check effective MSS boundary | Exactly 1413 bytes echoed once in order | Partial | Complete | Pass | N02, 1500 + 89 B IPv6 each way |
| MTU-002/12-1280-1191 | Upper boundary | Check effective MSS boundary | Exactly 1191 bytes echoed once in order | Partial | Complete | Pass | N02, 1279 B IPv6 each way |
| MTU-002/12-1280-1192 | Upper boundary | Check effective MSS boundary | Exactly 1192 bytes echoed once in order | Partial | Complete | Pass | N02, 1280 B IPv6 each way |
| MTU-002/12-1280-1193 | Upper boundary | Check effective MSS boundary | Exactly 1193 bytes echoed once in order | Partial | Complete | Pass | N02, 1280 + 89 B IPv6 each way |
| MTU-003 | Corner | Reduce and restore path MTU | Move twice, each data packet fits the selected MTU, smaller effective MSS on B. Record any conservative MSS retained on C | New | Complete | Pass | N03, both peers restored MSS on C, 35 marked echoes |
| MTU-004/1279 | Lower boundary | Check IPv6 minimum | B unusable for IPv6 | New | Complete | Pass | N03, IPv6 assignment rejected at both ends, zero updates, 22 marked echoes on A |
| MTU-004/1280 | Lower boundary | Check IPv6 minimum | IPv6 ready, Move succeeds | New | Complete | Pass | N03, MSS 1200 or 1192 B, 23 marked echoes |
| MTU-004/1281 | Lower boundary | Check IPv6 minimum | IPv6 ready, Move succeeds | New | Complete | Pass | N03, MSS 1201 or 1193 B, 23 marked echoes |

### [T06-T03 Shared sessions](linux-ilnp-testing-implementation-plan.md#t06-t03-shared-sessions)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| MULTI-001 | Positive | Share updates across ports | Both move with distinct cookies and payloads, one shared update sequence and nonce per direction, 86 marked echoes | Existing | Complete | Pass | M02, 86 echoes, six shared exchanges |
| MULTI-002 | Corner | Detach one stream | Closed flow ends at planned barrier, surviving flow retains its cookie and moves without reconnect | New | Complete | Pass | M02, 22 and 32 markers, two FINs before second move |
| MULTI-003 | Corner | Resume idle stream | Active stream moves, idle stream resumes on B with next sequence and original cookie before cut | New | Complete | Pass | M02, 21 and 22 markers, next record on B before cut |
| MULTI-004/4 | Upper boundary | Scale one session | 4 distinct streams each echo 21 markers, one session | New | Complete | Pass | N05, One session, 4 flows and 84 markers at each size |
| MULTI-004/8 | Upper boundary | Scale one session | 8 distinct streams each echo 21 markers, one session | New | Complete | Pass | N05, One session, 8 flows and 168 markers at each size |
| MULTI-004/16 | Upper boundary | Scale one session | 16 distinct streams each echo 21 markers, one session | New | Complete | Pass | N05, One session, 16 flows and 336 markers at each size |

## T07 register

[T07 Scenario runner and trace proof](linux-ilnp-testing-implementation-plan.md#t07-scenario-runner-and-trace-proof)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T07-T01 | Decode scenarios | Complete | [#28](https://github.com/randomizedcoder/ilnp-go/pull/28) | H01, H08, P03 | Version 1 validates MOVE-001 through MOVE-005 and MULTI-001 and records resolved inputs before boot |
| T07-T02 | Generalize the lab | Complete | [#29](https://github.com/randomizedcoder/ilnp-go/pull/29) | H11, K09, P03–P06 | C counts and digests match replay, original cookies, idle, resume, close and pipeline verified |
| T07-T03 | Verify lossless and recorded runs | Complete | — | G01, G02 | All 20 rows passed, including synthetic drops and deterministic replay |

### [T07-T03 Verify lossless and recorded runs](linux-ilnp-testing-implementation-plan.md#t07-t03-verify-lossless-and-recorded-runs)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| TRACE-001 | Positive | Reassemble sequence wrap | One complete reassembled flow and marker accepted | Existing | Complete | Pass | G01 |
| TRACE-002/reconnect | Negative | Reject broken continuity proof | Reject with “new handshake” | Existing | Complete | Pass | G01 |
| TRACE-002/stale-marker | Negative | Reject broken continuity proof | Reject with “unknown flow or stale marker” | Existing | Complete | Pass | G01 |
| TRACE-002/wrong-link | Negative | Reject broken continuity proof | Reject with “marker out of order or on wrong link” | Existing | Complete | Pass | G01 |
| TRACE-002/missing-LU | Negative | Reject broken continuity proof | Reject with “missing update and acknowledgement for [1 0] via r0” | Existing | Complete | Pass | G01 |
| TRACE-002/changed-port | Negative | Reject broken continuity proof | Reject with “changed client port” | Existing | Complete | Pass | G01 |
| TRACE-002/conflict | Negative | Reject broken continuity proof | Reject with “conflicting retransmission” | Existing | Complete | Pass | G01 |
| TRACE-003/access | Negative | Detect incomplete capture | Reject with “missing access packet” | Existing | Complete | Pass | G01 |
| TRACE-003/fixed | Negative | Detect incomplete capture | Reject with “missing fixed packet” | Existing | Complete | Pass | G01 |
| TRACE-004/4194303 | Upper boundary | Check reassembly budget | Accept range | New | Complete | Pass | G01 |
| TRACE-004/4194304 | Upper boundary | Check reassembly budget | Accept range | New | Complete | Pass | G01 |
| TRACE-004/4194305 | Upper boundary | Check reassembly budget | Reject with “sequence range outside lab budget” | New | Complete | Pass | G01 |
| TRACE-005/31 | Lower boundary | Check marker length | Reject with “unknown flow or stale marker” | Partial | Complete | Pass | G01 |
| TRACE-005/32 | Positive | Check marker length | One marker accepted | Partial | Complete | Pass | G01 |
| TRACE-005/33 | Upper boundary | Check marker length | Reject with “unknown flow or stale marker” | Partial | Complete | Pass | G01 |
| TRACE-005/split | Corner | Check marker length | One marker accepted | Partial | Complete | Pass | G01 |
| TRACE-006/missing | Negative | Require exact event accounting | Reject for unexplained packet loss | New | Complete | Pass | G02 Missing event rejected |
| TRACE-006/extra | Negative | Require exact event accounting | Reject for unused event | New | Complete | Pass | G02 Unused event rejected |
| TRACE-006/wrong | Negative | Require exact event accounting | Reject for packet identity mismatch | New | Complete | Pass | G02 Different nonce rejected |
| TRACE-007 | Positive | Verify deterministic replay | Identical verdict, ordered IDs, byte and event counts | New | Complete | Pass | G02 Twice, 1 flow, 4 packets, 32 B each way, zero drops |

## T08 register

[T08 Repeated and overlapping moves](linux-ilnp-testing-implementation-plan.md#t08-repeated-and-overlapping-moves)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T08-T01 | Forward, reverse and reuse | Complete | — | P02, P07, P09 | Twelve live schedules passed with independent replay |
| T08-T02 | Overlapping and stationary paths | Complete | — | P08, P09 | Six complete replacement sets or 20 seconds without an update, both nonce sizes |

### [T08-T01 Forward, reverse and reuse](linux-ilnp-testing-implementation-plan.md#t08-t01-forward-reverse-and-reuse)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| MOVE-001/go-4 | Positive | Forward traversal | Three moves, 43 marked echoes per flow, six LU/ACK exchanges without impairment | Existing | Complete | Pass | P02, 243 records, result `fab8b2c63569` |
| MOVE-001/go-12 | Positive | Forward traversal | Three moves, 43 marked echoes per flow, six LU/ACK exchanges without impairment | New | Complete | Pass | P02, 242 records, result `6753b58e3c94` |
| MOVE-001/c-4 | Positive | Forward traversal | Three moves, 43 marked echoes per flow, six LU/ACK exchanges without impairment | New | Complete | Pass | P02, 188 records, result `461d8b9840d6` |
| MOVE-001/c-12 | Positive | Forward traversal | Three moves, 43 marked echoes per flow, six LU/ACK exchanges without impairment | New | Complete | Pass | P02, 206 records, result `3468d4f9363f` |
| MOVE-002/go-4 | Positive | Reverse traversal | Three moves, handshake only on 3, final queries show 0 | New | Complete | Pass | P02, 188 records, result `e6e090b596db` |
| MOVE-002/go-12 | Positive | Reverse traversal | Three moves, handshake only on 3, final queries show 0 | New | Complete | Pass | P02, 221 records, result `fbfdf39f0128` |
| MOVE-003/go-4 | Corner | Immediate reuse | Three moves, fresh address readiness and markers on each return, no retired route reused | New | Complete | Pass | P02, 268 records, result `130b07673193` |
| MOVE-003/go-12 | Corner | Immediate reuse | Three moves, fresh address readiness and markers on each return, no retired route reused | New | Complete | Pass | P02, 266 records, result `7aa0696d669b` |
| MOVE-004/go-4 | Corner | Reuse after expiry | Four moves, eight exchanges, 55 marked echoes and original sockets | Existing | Complete | Pass | P02, 791 records, result `53a3bdc88ce2` |
| MOVE-004/go-12 | Corner | Reuse after expiry | Four moves, eight exchanges, 55 marked echoes and original sockets | New | Complete | Pass | P02, 766 records, result `e3103936e48a` |
| MOVE-005/go-4 | Positive | Non-sequential traversal | Three moves in exactly that order, no traffic on an unconfigured link | New | Complete | Pass | P02, 224 records, result `85000c70689b` |
| MOVE-005/go-12 | Positive | Non-sequential traversal | Three moves in exactly that order, no traffic on an unconfigured link | New | Complete | Pass | P02, 181 records, result `30fbdb2a953c` |

### [T08-T02 Overlapping and stationary paths](linux-ilnp-testing-implementation-plan.md#t08-t02-overlapping-and-stationary-paths)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| MOVE-006/go-4 | Upper boundary | Four links overlap | Each newest eligible link leads its full set, confirm sets of sizes 2,3,4,3,2,1 with fresh echoes after each, finally only 3 | New | Complete | Pass | P09, 70 echoes, result `ebeb014821ec` |
| MOVE-006/go-12 | Upper boundary | Four links overlap | Each newest eligible link leads its full set, confirm sets of sizes 2,3,4,3,2,1 with fresh echoes after each, finally only 3 | New | Complete | Pass | P09, 70 echoes, result `5ed239abf26f` |
| MOVE-009/go-4 | Lower boundary | Remain stationary | No LU, unchanged queries and ten additional fresh echoes | Partial | Complete | Pass | P09, 20 echoes, result `5336432d9f5a` |
| MOVE-009/go-12 | Lower boundary | Remain stationary | No LU, unchanged queries and ten additional fresh echoes | Partial | Complete | Pass | P09, 20 echoes, result `85d6faba2e3d` |

## T09 register

[T09 Controlled changes and recovery](linux-ilnp-testing-implementation-plan.md#t09-controlled-changes-and-recovery)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T09-T01 | Calibrate impairment evidence | Complete | — | Q02, Q03, H16 | Six captures, measured delay, explicit loss and recovery, missing record rejected |
| T09-T02 | Cancel and retry updates | Complete | — | Q04, Q05, H17 | Ten runs across both nonce sizes, one path change per connection |
| T09-T03 | Delay and reorder data | Complete | — | Q03, Q06, Q07, H18 | Ten data and readiness cases at both nonce sizes |

### [T09-T02 Cancel and retry updates](linux-ilnp-testing-implementation-plan.md#t09-t02-cancel-and-retry-updates)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| MOVE-007/go-4 | Negative | Cancel pending offer | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | New | Complete | Pass | Q05, 31 echoes, result `6c190b5c9c2c` |
| MOVE-007/go-12 | Negative | Cancel pending offer | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | New | Complete | Pass | Q05, 31 echoes, result `c039ef38535e` |
| MOVE-007/c-4 | Negative | Cancel pending offer | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | New | Complete | Pass | Q05, 31 echoes, result `a49acde611a8` |
| MOVE-007/c-12 | Negative | Cancel pending offer | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | New | Complete | Pass | Q05, 31 echoes, result `67ca7a159bb3` |
| MOVE-008/go-4 | Corner | Lose first LU reply | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | New | Complete | Pass | Q05, 22 echoes, result `2f8a20330335` |
| MOVE-008/go-12 | Corner | Lose first LU reply | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | New | Complete | Pass | Q05, 22 echoes, result `754fe800bade` |
| MOVE-008/c-4 | Corner | Lose first LU reply | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | New | Complete | Pass | Q05, 22 echoes, result `6f3f3659ff0a` |
| MOVE-008/c-12 | Corner | Lose first LU reply | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | New | Complete | Pass | Q05, 22 echoes, result `0c9a647496d1` |
| MOVE-013/go-4 | Negative | Recover after timeout | LU-005 then Move A → C, old timed-out offer does not commit | Partial | Complete | Pass | Q05, 31 echoes, result `a2e7b3c62330` |
| MOVE-013/go-12 | Negative | Recover after timeout | LU-005 then Move A → C, old timed-out offer does not commit | Partial | Complete | Pass | Q05, 31 echoes, result `3b2719a0beff` |

### [T09-T03 Delay and reorder data](linux-ilnp-testing-implementation-plan.md#t09-t03-delay-and-reorder-data)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| MOVE-010/go-4 | Corner | Wait for preferred address | No early B selection, Stay while tentative, Move after readiness | New | Complete | Pass | Q07, 2097.751 ms, result `097a4c2b99e2` |
| MOVE-010/go-12 | Corner | Wait for preferred address | No early B selection, Stay while tentative, Move after readiness | New | Complete | Pass | Q07, 2093.103 ms, result `7c07609779ba` |
| MOVE-011/go-4-25ms | Corner | Delay candidate traffic | Move within lab budgets, measured delay present, post-cut echoes continue after restoration | New | Complete | Pass | Q07, 25.079 ms, result `766f3f188169` |
| MOVE-011/go-4-100ms | Corner | Delay candidate traffic | Move within lab budgets, measured delay present, post-cut echoes continue after restoration | New | Complete | Pass | Q07, 100.113 ms, result `fa0e02e1e4ee` |
| MOVE-011/go-12-25ms | Corner | Delay candidate traffic | Move within lab budgets, measured delay present, post-cut echoes continue after restoration | New | Complete | Pass | Q07, 25.079 ms, result `8e2a035137d1` |
| MOVE-011/go-12-100ms | Corner | Delay candidate traffic | Move within lab budgets, measured delay present, post-cut echoes continue after restoration | New | Complete | Pass | Q07, 100.069 ms, result `e757f90739a3` |
| MOVE-012/go-4 | Corner | Reorder two data segments | Observed reordering, exact ordered application delivery, subsequent Move succeeds | New | Complete | Pass | Q03, 23 echoes, result `518641c86154` |
| MOVE-012/go-12 | Corner | Reorder two data segments | Observed reordering, exact ordered application delivery, subsequent Move succeeds | New | Complete | Pass | Q03, 23 echoes, result `02afbd6902f5` |
| MOVE-014/go-4 | Corner | Interrupt new path briefly | First post-cut marker eventually echoed on B within five seconds, original sockets and payload intact | New | Complete | Pass | Q07, 250.115 ms, result `21094ab420ce` |
| MOVE-014/go-12 | Corner | Interrupt new path briefly | First post-cut marker eventually echoed on B within five seconds, original sockets and payload intact | New | Complete | Pass | Q07, 250.117 ms, result `769a38da4ca1` |

## T10 register

[T10 Ordinary IPv6 and Go clients](linux-ilnp-testing-implementation-plan.md#t10-ordinary-ipv6-and-go-clients)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T10-T01 | Ordinary reachability | Complete | — | K03, V03, K09, V05 | Stock loss, disabled and enabled controls and fixed-stream continuity verified |
| T10-T02 | Go resolver and dialer | Complete | — | G03, V03, H09, V05 | 12 named Go tests plus the real public API connection |

### [T10-T01 Ordinary reachability](linux-ilnp-testing-implementation-plan.md#t10-t01-ordinary-reachability)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| REG-001 | Negative | Lose original stock route | Original stream stops, new probes work on each route | Existing | Complete | Pass | K03, K04, ipv6 |
| REG-002/disabled | Positive | Ordinary TCP and UDP echo | Exact echoes on every requested path | Existing | Complete | Pass | K03, K04, disabled |
| REG-002/enabled | Positive | Ordinary TCP and UDP echo | Exact echoes on every requested path | Existing | Complete | Pass | V03, four client and seven fixed TCP/UDP probes |
| REG-003 | Corner | Retain fixed plain flow | Original plain socket stays connected, independent numbered echoes continue without ILNP options | New | Complete | Pass | V03, seven plain echoes on one tuple |

### [T10-T02 Go resolver and dialer](linux-ilnp-testing-implementation-plan.md#t10-t02-go-resolver-and-dialer)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| GO-001/nid | Positive | Try next L64 for the same NID | Attempts follow preference order within one dial deadline, second succeeds | Existing | Complete | Pass | G03, TestDialContext |
| GO-001/lp | Positive | Try next LP candidate | Attempts follow preference order within one dial deadline, second succeeds | Existing | Complete | Pass | G03, TestDialContext |
| GO-002/refused | Negative | Exhaust strict attempts | Both attempts return the refusal sentinel | Existing | Complete | Pass | G03, TestDialContext |
| GO-002/size | Negative | Exhaust strict attempts | ErrNotNegotiated | Existing | Complete | Pass | G03, TestDialContext |
| GO-003/negative-DNS-default | Negative | Apply fallback policy | ErrNotILNP | Existing | Complete | Pass | G03, TestDialContext |
| GO-003/negative-DNS-fallback | Corner | Apply fallback policy | Connect using original address | Existing | Complete | Pass | G03, TestDialContext |
| GO-003/unsupported-default | Negative | Apply fallback policy | ErrUnsupported | Existing | Complete | Pass | G03, TestDialContext |
| GO-003/unsupported-fallback | Corner | Apply fallback policy | Connect using original address | Existing | Complete | Pass | G03, TestDialContext |
| GO-004 | Negative | Preserve DNS server failure | Server failure remains visible, no fallback | Existing | Complete | Pass | G03, TestDialContext |
| GO-005/correct | Positive | Verify original TLS hostname | Original SNI and Host, HTTP succeeds | Existing | Complete | Pass | G03, TestHTTPTransport |
| GO-005/wrong-name | Negative | Verify original TLS hostname | Original SNI, x509.HostnameError, no HTTP request | Existing | Complete | Pass | G03, TestHTTPTransport |
| GO-005/address-only | Negative | Verify original TLS hostname | Original SNI, x509.HostnameError, no HTTP request | Existing | Complete | Pass | G03, TestHTTPTransport |
| GO-006 | Corner | Exercise guest Dialer | Single connection, ConnInfo follows new locator, original socket identity and full marker proof | New | Complete | Pass | V03, 21 marked echoes and two exchanges |

## T11 register

[T11 Endurance and debug kernels](linux-ilnp-testing-implementation-plan.md#t11-endurance-and-debug-kernels)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T11-T01 | Long-lived and seeded flows | Complete | — | E02–E04, H20 | Full and incremental replay agreed on 100 moves and all 32 seeded schedules |
| T11-T02 | Namespace cycling | Complete | — | E01, H19, E04, H20 | 100 cycles, 200 fresh namespaces, no residual test processes |
| T11-T03 | Debug builds | Complete | — | E05, E06, H21 | All 16 cases passed, 40 guest logs checked |

### [T11-T01 Long-lived and seeded flows](linux-ilnp-testing-implementation-plan.md#t11-t01-long-lived-and-seeded-flows)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| SOAK-001 | Upper boundary | Keep original connection for 100 moves | Exactly 100 completed moves, 1110 distinct marked echoes, original cookie pair and one handshake | New | Complete | Pass | E02, 1,110 marked echoes, 402 checkpoints, 200 updates |
| SOAK-002/seed-00 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Complete | Pass | E03, 0 → 2 → 1 → 2 → 3, 54 echoes, 13 delayed packets |
| SOAK-002/seed-01 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Complete | Pass | E03, 0 → 1 → 0 → 2 → 0, 108 echoes, 38 delayed packets |
| SOAK-002/seed-02 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Complete | Pass | E03, 0 → 1 → 2 → 1 → 3, 54 echoes, 10 delayed packets |
| SOAK-002/seed-03 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Complete | Pass | E03, 0 → 1 → 3 → 2 → 1, 108 echoes, 45 delayed packets |
| SOAK-002/seed-04 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Complete | Pass | E03, 1 → 0 → 3 → 0 → 1, 54 echoes, 11 delayed packets |
| SOAK-002/seed-05 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Complete | Pass | E03, 1 → 3 → 2 → 0 → 1, 108 echoes, 50 delayed packets |
| SOAK-002/seed-06 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Complete | Pass | E03, 1 → 3 → 1 → 0 → 2, 54 echoes, 21 delayed packets |
| SOAK-002/seed-07 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Complete | Pass | E03, 1 → 2 → 3 → 2 → 3, 108 echoes, 57 delayed packets |
| SOAK-002/seed-08 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Complete | Pass | E03, 2 → 0 → 1 → 0 → 3, 54 echoes, 18 delayed packets |
| SOAK-002/seed-09 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Complete | Pass | E03, 2 → 1 → 0 → 2 → 1, 108 echoes, 64 delayed packets |
| SOAK-002/seed-10 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Complete | Pass | E03, 2 → 3 → 1 → 2 → 3, 54 echoes, 18 delayed packets |
| SOAK-002/seed-11 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Complete | Pass | E03, 2 → 1 → 3 → 2 → 0, 108 echoes, 44 delayed packets |
| SOAK-002/seed-12 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Complete | Pass | E03, 3 → 1 → 0 → 2 → 3, 54 echoes, 13 delayed packets |
| SOAK-002/seed-13 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Complete | Pass | E03, 3 → 1 → 3 → 0 → 1, 108 echoes, 41 delayed packets |
| SOAK-002/seed-14 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Complete | Pass | E03, 3 → 0 → 3 → 2 → 1, 54 echoes, 12 delayed packets |
| SOAK-002/seed-15 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Complete | Pass | E03, 3 → 0 → 1 → 0 → 1, 108 echoes, 48 delayed packets |
| SOAK-002/seed-16 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Complete | Pass | E03, 0 → 2 → 1 → 2 → 3, 54 echoes, 25 delayed packets |
| SOAK-002/seed-17 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Complete | Pass | E03, 0 → 3 → 1 → 3 → 0, 108 echoes, 112 delayed packets |
| SOAK-002/seed-18 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Complete | Pass | E03, 0 → 1 → 2 → 1 → 2, 54 echoes, 20 delayed packets |
| SOAK-002/seed-19 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Complete | Pass | E03, 0 → 3 → 2 → 1 → 3, 108 echoes, 101 delayed packets |
| SOAK-002/seed-20 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Complete | Pass | E03, 1 → 3 → 2 → 3 → 1, 54 echoes, 26 delayed packets |
| SOAK-002/seed-21 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Complete | Pass | E03, 1 → 0 → 3 → 0 → 3, 108 echoes, 101 delayed packets |
| SOAK-002/seed-22 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Complete | Pass | E03, 1 → 0 → 3 → 2 → 0, 54 echoes, 26 delayed packets |
| SOAK-002/seed-23 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Complete | Pass | E03, 1 → 2 → 3 → 1 → 3, 108 echoes, 109 delayed packets |
| SOAK-002/seed-24 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Complete | Pass | E03, 2 → 3 → 0 → 1 → 3, 54 echoes, 27 delayed packets |
| SOAK-002/seed-25 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Complete | Pass | E03, 2 → 1 → 2 → 1 → 3, 108 echoes, 105 delayed packets |
| SOAK-002/seed-26 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Complete | Pass | E03, 2 → 3 → 1 → 2 → 3, 54 echoes, 23 delayed packets |
| SOAK-002/seed-27 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Complete | Pass | E03, 2 → 3 → 1 → 0 → 2, 108 echoes, 103 delayed packets |
| SOAK-002/seed-28 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Complete | Pass | E03, 3 → 0 → 1 → 2 → 0, 54 echoes, 28 delayed packets |
| SOAK-002/seed-29 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Complete | Pass | E03, 3 → 2 → 3 → 2 → 1, 108 echoes, 107 delayed packets |
| SOAK-002/seed-30 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Complete | Pass | E03, 3 → 2 → 3 → 0 → 3, 54 echoes, 19 delayed packets |
| SOAK-002/seed-31 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Complete | Pass | E03, 3 → 0 → 2 → 0 → 3, 108 echoes, 98 delayed packets |

### [T11-T02 Namespace cycling](linux-ilnp-testing-implementation-plan.md#t11-t02-namespace-cycling)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| SOAK-003 | Upper boundary | Check repeated teardown | Correct data every cycle, empty namespace inventory between cycles, no surviving test processes | New | Complete | Pass | E01 and E04, 50 per size in each run |

### [T11-T03 Debug builds](linux-ilnp-testing-implementation-plan.md#t11-t03-debug-builds)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| SOAK-004/kasan-4-move-007 | Corner | Repeat MOVE-007 with lockdep | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | New | Complete | Pass | [E06](#debug-kernel-evidence) |
| SOAK-004/kasan-4-move-008 | Corner | Repeat MOVE-008 with lockdep | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | New | Complete | Pass | [E06](#debug-kernel-evidence) |
| SOAK-004/kasan-4-route-003 | Corner | Repeat ROUTE-003 with lockdep | Observe a new offer and retry, A echoes during each cycle, close delivers reset | New | Complete | Pass | [E06](#debug-kernel-evidence) |
| SOAK-004/kasan-4-tcp-007 | Corner | Repeat TCP-007 with lockdep | Peer observes reset, teardown completes, no remaining fixture namespaces | New | Complete | Pass | [E06](#debug-kernel-evidence) |
| SOAK-004/kasan-12-move-007 | Corner | Repeat MOVE-007 with lockdep | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | New | Complete | Pass | [E06](#debug-kernel-evidence) |
| SOAK-004/kasan-12-move-008 | Corner | Repeat MOVE-008 with lockdep | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | New | Complete | Pass | [E06](#debug-kernel-evidence) |
| SOAK-004/kasan-12-route-003 | Corner | Repeat ROUTE-003 with lockdep | Observe a new offer and retry, A echoes during each cycle, close delivers reset | New | Complete | Pass | [E06](#debug-kernel-evidence) |
| SOAK-004/kasan-12-tcp-007 | Corner | Repeat TCP-007 with lockdep | Peer observes reset, teardown completes, no remaining fixture namespaces | New | Complete | Pass | [E06](#debug-kernel-evidence) |
| SOAK-004/kcsan-4-move-007 | Corner | Repeat MOVE-007 with lockdep | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | New | Complete | Pass | [E06](#debug-kernel-evidence) |
| SOAK-004/kcsan-4-move-008 | Corner | Repeat MOVE-008 with lockdep | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | New | Complete | Pass | [E06](#debug-kernel-evidence) |
| SOAK-004/kcsan-4-route-003 | Corner | Repeat ROUTE-003 with lockdep | Observe a new offer and retry, A echoes during each cycle, close delivers reset | New | Complete | Pass | [E06](#debug-kernel-evidence) |
| SOAK-004/kcsan-4-tcp-007 | Corner | Repeat TCP-007 with lockdep | Peer observes reset, teardown completes, no remaining fixture namespaces | New | Complete | Pass | [E06](#debug-kernel-evidence) |
| SOAK-004/kcsan-12-move-007 | Corner | Repeat MOVE-007 with lockdep | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | New | Complete | Pass | [E06](#debug-kernel-evidence) |
| SOAK-004/kcsan-12-move-008 | Corner | Repeat MOVE-008 with lockdep | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | New | Complete | Pass | [E06](#debug-kernel-evidence) |
| SOAK-004/kcsan-12-route-003 | Corner | Repeat ROUTE-003 with lockdep | Observe a new offer and retry, A echoes during each cycle, close delivers reset | New | Complete | Pass | [E06](#debug-kernel-evidence) |
| SOAK-004/kcsan-12-tcp-007 | Corner | Repeat TCP-007 with lockdep | Peer observes reset, teardown completes, no remaining fixture namespaces | New | Complete | Pass | [E06](#debug-kernel-evidence) |

## T12 register

[T12 Nix packaging](linux-ilnp-testing-implementation-plan.md#t12-nix-packaging)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T12-T01 | Package the runners | Complete | — | X07, E11, K12, E13 | All six targets passed on development builds. The five-case fast subset is optional |
| T12-T02 | Check artifacts and replay | Complete | — | H27, H28, X07, E11, E13, K12 | Replayed short and long runs. Missing evidence failed verification. Ordinary checks ran without KVM |

## T13 register

[T13 Acceptance and follow-up](linux-ilnp-testing-implementation-plan.md#t13-acceptance-and-follow-up)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T13-T01 | Run acceptance | Complete | 3560ace | C03 | All six targets passed with one run ID, 336 scheduled variants and nine unchanged L11 checks. Offline replays matched |
| T13-T02 | Resolve regressions | Complete | 3560ace | R02–R04, C03 | F018 reproduced with a delayed echo crossing the ACK. Patches 18–20 pass the packaged regression, original MOVE-004 at both sizes and full C03 campaign |
| T13-T03 | Record exploratory observations | Complete | — | Six explicit deferrals below | Optional work is outside required acceptance |

### [T13-T03 Record exploratory observations](linux-ilnp-testing-implementation-plan.md#t13-t03-record-exploratory-observations)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| EXP-001 | Exploratory | Break before make | Record recovery time, final path or close reason | New | Not started | Skipped | A dedicated break-before-make recovery schedule and elapsed-time capture are needed. |
| EXP-002 | Exploratory | Silent expiry | Record active and candidate expiry separately | New | Not started | Skipped | The lab needs separate active and candidate expiry observations during a 61 s silent interval. |
| EXP-003 | Exploratory | Both peers move | Record initiator and both last agreed paths | New | Not started | Skipped | The current topology has one mobile endpoint. A second mobile access topology is needed. |
| EXP-004 | Exploratory | Movement during TIME_WAIT | Record TCP state and original tuple bind result | New | Not started | Skipped | The current TIME_WAIT control does not change locators after FIN. A combined lifecycle schedule is needed. |
| EXP-005/early | Exploratory | Independent sender | Record delivery and return path against LU-007 and LU-008 | New | Not started | Skipped | The queue controls known probe traffic. An independent sender and return-path recorder are needed. |
| EXP-005/no-option | Exploratory | Independent sender | Record delivery and return path against LU-007 and LU-008 | New | Not started | Skipped | The queue controls known probe traffic. An independent no-option sender and return-path recorder are needed. |
