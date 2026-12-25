# Linux ILNPv6 testing implementation status

**16 of 39 tasks complete · 4 of 14 phases complete · 132 of 336 variants verified**

All [31 socket contract variants](#socket-contract-evidence) and all
nine L11 regression checks passed on the eleven-patch series.
All [17 ordinary IPv6 and Go variants](#go-and-ordinary-ipv6-evidence)
passed. After [five unanswered updates](#timeout-evidence) the C
connection still delivered ten fresh echoes on its original path.

All **51 wire and identity variants** passed on the [KUnit build](#wire-and-identity-evidence).
Both endpoints passed all 39 kernel cases and the C stream moved from
link 0 to link 1 with its original application tuple. All 20 trace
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
| Variant implementation verified / passed / failed / inconclusive / skipped | 132 / 132 / 0 / 0 / 0 |
| Required P0 and P1 variants awaiting results | 154 |
| Scheduled P2 variants awaiting results | 50 |
| Open findings | 0 |

### Coverage by test class

Count each variant under its primary class. Link regression findings to
the original rows so they retain their boundary or behavior classification.

| Class | Planned | Implemented | Passed | Failed |
|---|---:|---:|---:|---:|
| Positive | 43 | 29 | 29 | 0 |
| Negative | 68 | 38 | 38 | 0 |
| Lower boundary | 36 | 20 | 20 | 0 |
| Upper boundary | 65 | 24 | 24 | 0 |
| Corner | 124 | 21 | 21 | 0 |
| Total | 336 | 132 | 132 | 0 |

### Phase progress

Phase links open the plan. Counts link to the local task and variant
registers. The six optional observations are listed under T13.
T10 passed its own checks early. Keep it open until its T07 prerequisite
is complete.

| Phase and plan | Tasks complete | Variants passed | State |
|---|---|---|---|
| [T00 Baseline and evidence](linux-ilnp-testing-implementation-plan.md#t00-baseline-and-evidence) | [3/3](#t00-register) | — | Complete |
| [T01 Table and result infrastructure](linux-ilnp-testing-implementation-plan.md#t01-table-and-result-infrastructure) | [3/3](#t01-register) | — | Complete |
| [T02 Wire formats and identity](linux-ilnp-testing-implementation-plan.md#t02-wire-formats-and-identity) | [3/3](#t02-register) | 51/51 | Complete |
| [T03 Socket contract](linux-ilnp-testing-implementation-plan.md#t03-socket-contract) | [3/3](#t03-register) | 31/31 | Complete |
| [T04 Locators and time](linux-ilnp-testing-implementation-plan.md#t04-locators-and-time) | [0/3](#t04-register) | 1/73 | In progress |
| [T05 Session ownership and isolation](linux-ilnp-testing-implementation-plan.md#t05-session-ownership-and-isolation) | [0/3](#t05-register) | 0/22 | Not started |
| [T06 TCP and MTU](linux-ilnp-testing-implementation-plan.md#t06-tcp-and-mtu) | [0/3](#t06-register) | 0/36 | Not started |
| [T07 Scenario runner and trace proof](linux-ilnp-testing-implementation-plan.md#t07-scenario-runner-and-trace-proof) | [1/3](#t07-register) | 20/20 | In progress |
| [T08 Repeated and overlapping moves](linux-ilnp-testing-implementation-plan.md#t08-repeated-and-overlapping-moves) | [1/2](#t08-register) | 12/16 | In progress |
| [T09 Controlled changes and recovery](linux-ilnp-testing-implementation-plan.md#t09-controlled-changes-and-recovery) | [0/3](#t09-register) | 0/20 | Not started |
| [T10 Ordinary IPv6 and Go clients](linux-ilnp-testing-implementation-plan.md#t10-ordinary-ipv6-and-go-clients) | [2/2](#t10-register) | 17/17 | In progress |
| [T11 Endurance and debug kernels](linux-ilnp-testing-implementation-plan.md#t11-endurance-and-debug-kernels) | [0/3](#t11-register) | 0/50 | Not started |
| [T12 Nix packaging](linux-ilnp-testing-implementation-plan.md#t12-nix-packaging) | [0/2](#t12-register) | — | Not started |
| [T13 Acceptance and follow-up](linux-ilnp-testing-implementation-plan.md#t13-acceptance-and-follow-up) | [0/3](#t13-register) | — | Not started |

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
| `test-ilnp-unit` | All selected Go rows and TAP names pass with no skips | Not run | — |
| `test-ilnp-contract` | Expected errors, negotiated state and ordinary reachability agree | Not run | — |
| `test-handover-kvm` | Nine checks and independent replay of all strict traces | Pass on development build | K02 |
| `test-ilnp-extended` | Every required flow and scheduled event accounted for, clean teardown | Not run | — |
| `test-ilnp-soak` | 100 continuous moves, 32 schedules, 100 clean cycles within four hours | Not run | — |
| `test-ilnp-debug` | All required KUnit, stress, C handover and SOAK-004 cases pass without diagnostics | Not run | — |

## Findings and regressions

Use IDs F001 onward. Record severity, exact variant, candidate, expected
and observed outcomes and the smallest reproducible schedule. Link the
original run even after resolution. Reopen on recurrence.

| Finding | Severity and state | Variant and candidate | Expected | Actual | Run and reproduction | Issue and fix | Regression and verification |
|---|---|---|---|---|---|---|---|
| F001 | Medium, harness, fixed | K01 go-reuse | Complete client peer address | Serial read stopped after `2001:db8:1140:1000:` on r2. The completed log and marker showed the correct path. | K01 frame 142 and P01 MOVE-001/go-4. H02 splits a line during a read | Require fresh complete lines for each cookie | [EndpointTest](../nix/microvms/test_runner.py), P02 |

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
P02 builds. These release guests do not enable KUnit. New debug-kernel
runs and final T13 acceptance remain outstanding.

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
matched the plan. T10 has live evidence for every row. Its final
acceptance depends on the remaining T07 runner work.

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
The live queue, delay and reorder controls are T09 work.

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
stream digests, switch times, full result hashes and verifier output. The planned
in-probe digest and explicit resource counters remain outstanding.
These runs exercise the single-stream recipes early. T04 and T06 still
gate completion of the full T08 phase.

### Blockers and decisions

| Task or finding | Blocker or decision | Owner and next action | Resolution and evidence |
|---|---|---|---|

### Limitations

The release profile covers a moving client and fixed server. D02 runs
one scheduled flow at a time on port 9002. Multiple streams are available
in the existing named modes. The locator and session tables,
controlled disruptions, sustained runs and debug acceptance are pending.

### Implementation log

| UTC date | Task IDs | Change or reopened result | Evidence |
|---|---|---|---|
| 2026-12-25 | T00–T02, T07, T08 | Updated ABI boundaries, added named wire, identity and trace tables, KTAP reader, result snapshots and single-stream schedules | Inventory, H01, G00, G01 |
| 2026-12-25 | T01, T07, T08 | Fixed F001 and replayed all twelve scheduled runs | H02, H03, P01, P02 |
| 2026-12-25 | T01, T02 | Added 34 KUnit rows, KTAP version 2 reader and a per-variant report for the required layers | W01, H04 |
| 2026-12-25 | T02, T07-T03 | Repeated KVM and Nix checks, added offline drop matching and replayed earlier captures | W02, G02 |
| 2026-12-25 | T03 | Added C socket tables, mixed nonce queries and control checks, exported patch 11 and repeated L11 | A01, K03, H05, A02, K04 |
| 2026-12-25 | T04-T02, T10 | Verified timeout, ordinary coexistence, public Go API and named DNS, fallback and TLS cases | U01, G03, V03, H06 |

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
| T04-T01 | Candidate collection and selection | Not started | — | — | — |
| T04-T02 | Pending updates and delivery | In progress | — | U01, A01 | Timeout verified. Handover trace available, pending-state and publication assertions still needed |
| T04-T03 | Deadline arithmetic | Not started | — | — | — |

### [T04-T01 Candidate collection and selection](linux-ilnp-testing-implementation-plan.md#t04-t01-candidate-collection-and-selection)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| LOC-001/0 | Lower boundary | Collect distinct eligible prefixes | No candidate | New | Not started | Not run | — |
| LOC-001/1 | Lower boundary | Collect distinct eligible prefixes | 1 entry, preference 10, lifetime 60 s | New | Not started | Not run | — |
| LOC-002/3 | Upper boundary | Collect distinct eligible prefixes | 3 entries, newest first, preferences from 10, lifetime 60 s | New | Not started | Not run | — |
| LOC-002/4 | Upper boundary | Collect distinct eligible prefixes | 4 entries, newest first, preferences from 10, lifetime 60 s | New | Not started | Not run | — |
| LOC-002/5 | Upper boundary | Collect distinct eligible prefixes | Decline entire set | New | Not started | Not run | — |
| LOC-002/recover | Corner | Resume after over-capacity | Collect all four again | New | Not started | Not run | — |
| LOC-003/tentative | Negative | Exclude ineligible B | Only A collected | New | Not started | Not run | — |
| LOC-003/DAD-failed | Negative | Exclude ineligible B | Only A collected | New | Not started | Not run | — |
| LOC-003/deprecated | Negative | Exclude ineligible B | Only A collected | New | Not started | Not run | — |
| LOC-003/temporary | Negative | Exclude ineligible B | Only A collected | New | Not started | Not run | — |
| LOC-003/link-local | Negative | Exclude ineligible B | Only A collected | New | Not started | Not run | — |
| LOC-003/prefix-63 | Negative | Exclude ineligible B | Only A collected | New | Not started | Not run | — |
| LOC-003/prefix-65 | Negative | Exclude ineligible B | Only A collected | New | Not started | Not run | — |
| LOC-003/different-NID | Negative | Exclude ineligible B | Only A collected | New | Not started | Not run | — |
| LOC-004 | Corner | Deduplicate repeated A | Only B and A, preferences 10 then 11 | New | Not started | Not run | — |
| LOC-005/zero-lifetime | Negative | Decline candidate set | Refuse set, no ACK | New | Not started | Not run | — |
| LOC-005/duplicate-prefix | Negative | Decline candidate set | Refuse set, no ACK | New | Not started | Not run | — |
| LOC-005/link-local | Negative | Decline candidate set | Refuse set, no ACK | New | Not started | Not run | — |
| LOC-005/multicast | Negative | Decline candidate set | Refuse set, no ACK | New | Not started | Not run | — |
| LOC-006/0-65535 | Positive | Select candidate by preference | Select B | New | Not started | Not run | — |
| LOC-006/65535-0 | Positive | Select candidate by preference | Select C | New | Not started | Not run | — |
| LOC-006/10-10 | Corner | Select candidate by preference | Select B | New | Not started | Not run | — |

### [T04-T02 Pending updates and delivery](linux-ilnp-testing-implementation-plan.md#t04-t02-pending-updates-and-delivery)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| LU-001 | Positive | Publish B and withdraw A | Active path B, only B advertised, pending cleared, two complete exchanges | Existing | Not started | Not run | — |
| LU-002/order | Negative | Reject mismatched ACK | Match false | Partial | Not started | Not run | — |
| LU-002/count | Negative | Reject mismatched ACK | Match false | Partial | Not started | Not run | — |
| LU-002/prefix | Negative | Reject mismatched ACK | Match false | Partial | Not started | Not run | — |
| LU-002/preference | Negative | Reject mismatched ACK | Match false | Partial | Not started | Not run | — |
| LU-002/lifetime | Negative | Reject mismatched ACK | Match false | Partial | Not started | Not run | — |
| LU-003 | Corner | Repeat identical offer and ACK | Both offers acknowledged, one publication | Partial | Not started | Not run | — |
| LU-004 | Corner | Invalidate then re-offer | Old reply ignored, new matching ACK commits once | Partial | Not started | Not run | — |
| LU-005 | Negative | Exhaust retries | Five transmissions, zero ACKs, retry timeout, ten additional A echoes | Existing | Complete | Pass | U01, 5 updates, 0 ACKs, 20 markers |
| LU-006/1 | Lower boundary | Gate first matching ACK | Accept once | Partial | Not started | Not run | — |
| LU-006/2 | Positive | Gate first matching ACK | Accept once | Partial | Not started | Not run | — |
| LU-006/3 | Positive | Gate first matching ACK | Accept once | Partial | Not started | Not run | — |
| LU-006/4 | Upper boundary | Gate first matching ACK | Accept once | Partial | Not started | Not run | — |
| LU-006/5 | Upper boundary | Gate first matching ACK | Accept once | Partial | Not started | Not run | — |
| LU-006/6 | Upper boundary | Gate first matching ACK | Reject late reply | Partial | Not started | Not run | — |
| LU-007/before | Corner | Classify data from B | DELIVER | Existing | Not started | Not run | — |
| LU-007/live | Positive | Classify data from B | MOVE | Existing | Not started | Not run | — |
| LU-007/expired | Corner | Classify data from B | DELIVER | Existing | Not started | Not run | — |
| LU-008/exact | Positive | Classify data without nonce | DELIVER | Existing | Not started | Not run | — |
| LU-008/other-interface | Negative | Classify data without nonce | DROP | Existing | Not started | Not run | — |
| LU-008/changed-prefix | Negative | Classify data without nonce | DROP | Existing | Not started | Not run | — |

### [T04-T03 Deadline arithmetic](linux-ilnp-testing-implementation-plan.md#t04-t03-deadline-arithmetic)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| TIME-001/before | Lower boundary | Confirm pending session | Return 0 | Partial | Not started | Not run | — |
| TIME-001/exact | Lower boundary | Confirm pending session | -ETIMEDOUT | Partial | Not started | Not run | — |
| TIME-001/after | Lower boundary | Confirm pending session | -ETIMEDOUT | Partial | Not started | Not run | — |
| TIME-002/1s-before | Upper boundary | Evaluate live candidate | Eligible | Partial | Not started | Not run | — |
| TIME-002/1s-exact | Upper boundary | Evaluate live candidate | Expired | Partial | Not started | Not run | — |
| TIME-002/1s-after | Upper boundary | Evaluate live candidate | Expired | Partial | Not started | Not run | — |
| TIME-002/60s-before | Upper boundary | Evaluate live candidate | Eligible | Partial | Not started | Not run | — |
| TIME-002/60s-exact | Upper boundary | Evaluate live candidate | Expired | Partial | Not started | Not run | — |
| TIME-002/60s-after | Upper boundary | Evaluate live candidate | Expired | Partial | Not started | Not run | — |
| TIME-002/65535s-before | Upper boundary | Evaluate live candidate | Eligible | Partial | Not started | Not run | — |
| TIME-002/65535s-exact | Upper boundary | Evaluate live candidate | Expired | Partial | Not started | Not run | — |
| TIME-002/65535s-after | Upper boundary | Evaluate live candidate | Expired | Partial | Not started | Not run | — |
| TIME-003/before | Corner | Poll pending update | No send | New | Not started | Not run | — |
| TIME-003/exact | Corner | Poll pending update | One send | New | Not started | Not run | — |
| TIME-003/after | Corner | Poll pending update | No second send | New | Not started | Not run | — |
| TIME-004/confirm-before | Corner | Confirm pending session | Return 0 | New | Not started | Not run | — |
| TIME-004/confirm-exact | Corner | Confirm pending session | -ETIMEDOUT | New | Not started | Not run | — |
| TIME-004/confirm-after | Corner | Confirm pending session | -ETIMEDOUT | New | Not started | Not run | — |
| TIME-004/candidate-1s-before | Corner | Evaluate live candidate | Eligible | New | Not started | Not run | — |
| TIME-004/candidate-1s-exact | Corner | Evaluate live candidate | Expired | New | Not started | Not run | — |
| TIME-004/candidate-1s-after | Corner | Evaluate live candidate | Expired | New | Not started | Not run | — |
| TIME-004/candidate-60s-before | Corner | Evaluate live candidate | Eligible | New | Not started | Not run | — |
| TIME-004/candidate-60s-exact | Corner | Evaluate live candidate | Expired | New | Not started | Not run | — |
| TIME-004/candidate-60s-after | Corner | Evaluate live candidate | Expired | New | Not started | Not run | — |
| TIME-004/candidate-65535s-before | Corner | Evaluate live candidate | Eligible | New | Not started | Not run | — |
| TIME-004/candidate-65535s-exact | Corner | Evaluate live candidate | Expired | New | Not started | Not run | — |
| TIME-004/candidate-65535s-after | Corner | Evaluate live candidate | Expired | New | Not started | Not run | — |
| TIME-004/retry-before | Corner | Poll pending update | No send | New | Not started | Not run | — |
| TIME-004/retry-exact | Corner | Poll pending update | One send | New | Not started | Not run | — |
| TIME-004/retry-after | Corner | Poll pending update | No second send | New | Not started | Not run | — |

## T05 register

[T05 Session ownership and isolation](linux-ilnp-testing-implementation-plan.md#t05-session-ownership-and-isolation)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T05-T01 | Session lifecycle and capacity | Not started | — | — | — |
| T05-T02 | Snapshots and routing | Not started | — | — | — |
| T05-T03 | Namespace teardown | Not started | — | — | — |

### [T05-T01 Session lifecycle and capacity](linux-ilnp-testing-implementation-plan.md#t05-t01-session-lifecycle-and-capacity)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| SESSION-001/empty | Lower boundary | Read empty table | Miss, counts (0,0) | Partial | Not started | Not run | — |
| SESSION-001/first | Positive | Begin then confirm | Miss at (1,1), hit at (1,0) | Partial | Not started | Not run | — |
| SESSION-002/begin | Negative | Reject duplicate begin | -EEXIST | Partial | Not started | Not run | — |
| SESSION-002/confirm | Negative | Reject duplicate confirm | -EALREADY | Partial | Not started | Not run | — |
| SESSION-003/31 | Upper boundary | Check pending capacity | Success | Existing | Not started | Not run | — |
| SESSION-003/32 | Upper boundary | Check pending capacity | Success | Existing | Not started | Not run | — |
| SESSION-003/33 | Upper boundary | Check pending capacity | -ENOSPC | Existing | Not started | Not run | — |
| SESSION-003/recovery | Corner | Recover one slot | One new begin succeeds | Existing | Not started | Not run | — |
| SESSION-004/255 | Upper boundary | Check confirmed capacity | Success | New | Not started | Not run | — |
| SESSION-004/256 | Upper boundary | Check confirmed capacity | Success | New | Not started | Not run | — |
| SESSION-004/257 | Upper boundary | Check confirmed capacity | -ENOSPC | New | Not started | Not run | — |
| SESSION-004/recovery | Corner | Recover one slot | One new begin succeeds and confirms | New | Not started | Not run | — |
| SESSION-005 | Corner | Detach shared flows | First detach preserves second flow and lookup, last release allows removal. Counts return to zero | New | Not started | Not run | — |

### [T05-T02 Snapshots and routing](linux-ilnp-testing-implementation-plan.md#t05-t02-snapshots-and-routing)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| SESSION-006 | Corner | Read concurrent snapshots | Each read matches one complete generation, no mixed interface/address pair, each reader sees nondecreasing generations | New | Not started | Not run | — |
| ROUTE-001 | Corner | Reject stale publication | First succeeds at generation 2, stale write returns -EAGAIN, generation stays 2 | Existing | Not started | Not run | — |
| ROUTE-002 | Negative | Recover source-specific lookup | Stay on A, no B offer while lookup fails. Move after restoration | New | Not started | Not run | — |
| ROUTE-003 | Corner | Recreate candidate during retries | Observe a new offer and retry, A echoes during each cycle, close delivers reset | Existing | Not started | Not run | — |
| ROUTE-004 | Positive | Refresh cached A route | New traffic uses B in both directions, old return route absent, both queries show B | Existing | Not started | Not run | — |

### [T05-T03 Namespace teardown](linux-ilnp-testing-implementation-plan.md#t05-t03-namespace-teardown)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| NETNS-001 | Positive | Isolate identical tuples | Distinct payloads return only to their senders, lookups remain local | Existing | Not started | Not run | — |
| NETNS-002 | Corner | Recreate a namespace pair | Surviving pair returns ten fresh echoes, recreated pair negotiates independently, no residual namespaces | New | Not started | Not run | — |
| NETNS-003/setup | Negative | Interrupt guest controller | Failure reported, all owned guests, namespace names and control sockets removed | Existing | Not started | Not run | — |
| NETNS-003/operation | Negative | Interrupt guest controller | Failure reported, all owned guests, namespace names and control sockets removed | Existing | Not started | Not run | — |

## T06 register

[T06 TCP and MTU](linux-ilnp-testing-implementation-plan.md#t06-tcp-and-mtu)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T06-T01 | Stream behavior | Not started | — | — | — |
| T06-T02 | Path MTU | Not started | — | — | — |
| T06-T03 | Shared sessions | Not started | — | — | — |

### [T06-T01 Stream behavior](linux-ilnp-testing-implementation-plan.md#t06-t01-stream-behavior)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| TCP-001/4 | Positive | Negotiate and echo | Ten exact marked echoes and one handshake per run | Existing | Not started | Not run | — |
| TCP-001/12 | Positive | Negotiate and echo | Ten exact marked echoes and one handshake per run | Existing | Not started | Not run | — |
| TCP-002/0 | Lower boundary | Check record length | Exactly 0 data bytes before delimiter, no EOF | New | Not started | Not run | — |
| TCP-002/1 | Lower boundary | Check record length | Exactly 1 data bytes before delimiter, no EOF | New | Not started | Not run | — |
| TCP-002/63 | Corner | Check record length | Exactly 63 data bytes before delimiter, no EOF | New | Not started | Not run | — |
| TCP-002/64 | Positive | Check record length | Exactly 64 data bytes before delimiter, no EOF | New | Not started | Not run | — |
| TCP-002/65 | Corner | Check record length | Exactly 65 data bytes before delimiter, no EOF | New | Not started | Not run | — |
| TCP-003 | Corner | Recover retransmission | TCP_INFO total retransmits increases, server reads `retry` once, client reads `echo`, next exchange succeeds | Existing | Not started | Not run | — |
| TCP-004 | Corner | Retain closed tuple | Ordered EOFs, TIME_WAIT present, early bind returns EADDRINUSE | Existing | Not started | Not run | — |
| TCP-005 | Corner | Half-close after a move | All queued bytes arrive before EOF, final reverse record arrives once, no unexpected reset | New | Not started | Not run | — |
| TCP-006 | Upper boundary | Resume after backpressure | Sender resumes, exact stream digest and byte count, next exchange succeeds. Record window and blocked writes | New | Not started | Not run | — |
| TCP-007 | Corner | Reset during pending LU | Peer observes reset, teardown completes, no remaining fixture namespaces | Existing | Not started | Not run | — |

### [T06-T02 Path MTU](linux-ilnp-testing-implementation-plan.md#t06-t02-path-mtu)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| MTU-001/4 | Lower boundary | Resynchronize MSS | TCP_MAXSEG 1420 → 1200 B | Existing | Not started | Not run | — |
| MTU-002/4-1500-1419 | Upper boundary | Check effective MSS boundary | Exactly 1419 bytes echoed once in order | Partial | Not started | Not run | — |
| MTU-002/4-1500-1420 | Upper boundary | Check effective MSS boundary | Exactly 1420 bytes echoed once in order | Partial | Not started | Not run | — |
| MTU-002/4-1500-1421 | Upper boundary | Check effective MSS boundary | Exactly 1421 bytes echoed once in order | Partial | Not started | Not run | — |
| MTU-002/4-1280-1199 | Upper boundary | Check effective MSS boundary | Exactly 1199 bytes echoed once in order | Partial | Not started | Not run | — |
| MTU-002/4-1280-1200 | Upper boundary | Check effective MSS boundary | Exactly 1200 bytes echoed once in order | Partial | Not started | Not run | — |
| MTU-002/4-1280-1201 | Upper boundary | Check effective MSS boundary | Exactly 1201 bytes echoed once in order | Partial | Not started | Not run | — |
| MTU-001/12 | Lower boundary | Resynchronize MSS | TCP_MAXSEG 1412 → 1192 B | Existing | Not started | Not run | — |
| MTU-002/12-1500-1411 | Upper boundary | Check effective MSS boundary | Exactly 1411 bytes echoed once in order | Partial | Not started | Not run | — |
| MTU-002/12-1500-1412 | Upper boundary | Check effective MSS boundary | Exactly 1412 bytes echoed once in order | Partial | Not started | Not run | — |
| MTU-002/12-1500-1413 | Upper boundary | Check effective MSS boundary | Exactly 1413 bytes echoed once in order | Partial | Not started | Not run | — |
| MTU-002/12-1280-1191 | Upper boundary | Check effective MSS boundary | Exactly 1191 bytes echoed once in order | Partial | Not started | Not run | — |
| MTU-002/12-1280-1192 | Upper boundary | Check effective MSS boundary | Exactly 1192 bytes echoed once in order | Partial | Not started | Not run | — |
| MTU-002/12-1280-1193 | Upper boundary | Check effective MSS boundary | Exactly 1193 bytes echoed once in order | Partial | Not started | Not run | — |
| MTU-003 | Corner | Reduce and restore path MTU | Move twice, each data packet fits the selected MTU, smaller effective MSS on B. Record any conservative MSS retained on C | New | Not started | Not run | — |
| MTU-004/1279 | Lower boundary | Check IPv6 minimum | B unusable for IPv6 | New | Not started | Not run | — |
| MTU-004/1280 | Lower boundary | Check IPv6 minimum | IPv6 ready, Move succeeds | New | Not started | Not run | — |
| MTU-004/1281 | Lower boundary | Check IPv6 minimum | IPv6 ready, Move succeeds | New | Not started | Not run | — |

### [T06-T03 Shared sessions](linux-ilnp-testing-implementation-plan.md#t06-t03-shared-sessions)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| MULTI-001 | Positive | Share updates across ports | Both move with distinct cookies and payloads, one shared update sequence and nonce per direction, 86 marked echoes | Existing | Not started | Not run | — |
| MULTI-002 | Corner | Detach one stream | Closed flow ends at planned barrier, surviving flow retains its cookie and moves without reconnect | New | Not started | Not run | — |
| MULTI-003 | Corner | Resume idle stream | Active stream moves, idle stream resumes on B with next sequence and original cookie before cut | New | Not started | Not run | — |
| MULTI-004/4 | Upper boundary | Scale one session | 4 distinct streams each echo 21 markers, one session | New | Not started | Not run | — |
| MULTI-004/8 | Upper boundary | Scale one session | 8 distinct streams each echo 21 markers, one session | New | Not started | Not run | — |
| MULTI-004/16 | Upper boundary | Scale one session | 16 distinct streams each echo 21 markers, one session | New | Not started | Not run | — |

## T07 register

[T07 Scenario runner and trace proof](linux-ilnp-testing-implementation-plan.md#t07-scenario-runner-and-trace-proof)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T07-T01 | Decode scenarios | In progress | — | H01 | Version 1 accepts MOVE-001 through MOVE-005 on port 9002 |
| T07-T02 | Generalize the lab | In progress | — | G01 | Declared initial link, both SYN directions and repeatable link setup. C counters and multi-flow controls pending |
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
| T08-T01 | Forward, reverse and reuse | Complete | — | P02 | Twelve live schedules passed with independent replay |
| T08-T02 | Overlapping and stationary paths | Not started | — | — | — |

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
| MOVE-006/go-4 | Upper boundary | Four links overlap | Each newest eligible link leads its full set, confirm sets of sizes 2,3,4,3,2,1 with fresh echoes after each, finally only 3 | New | Not started | Not run | — |
| MOVE-006/go-12 | Upper boundary | Four links overlap | Each newest eligible link leads its full set, confirm sets of sizes 2,3,4,3,2,1 with fresh echoes after each, finally only 3 | New | Not started | Not run | — |
| MOVE-009/go-4 | Lower boundary | Remain stationary | No LU, unchanged queries and ten additional fresh echoes | Partial | Not started | Not run | — |
| MOVE-009/go-12 | Lower boundary | Remain stationary | No LU, unchanged queries and ten additional fresh echoes | Partial | Not started | Not run | — |

## T09 register

[T09 Controlled changes and recovery](linux-ilnp-testing-implementation-plan.md#t09-controlled-changes-and-recovery)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T09-T01 | Calibrate impairment evidence | Not started | — | — | — |
| T09-T02 | Cancel and retry updates | Not started | — | — | — |
| T09-T03 | Delay and reorder data | Not started | — | — | — |

### [T09-T02 Cancel and retry updates](linux-ilnp-testing-implementation-plan.md#t09-t02-cancel-and-retry-updates)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| MOVE-007/go-4 | Negative | Cancel pending offer | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | New | Not started | Not run | — |
| MOVE-007/go-12 | Negative | Cancel pending offer | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | New | Not started | Not run | — |
| MOVE-007/c-4 | Negative | Cancel pending offer | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | New | Not started | Not run | — |
| MOVE-007/c-12 | Negative | Cancel pending offer | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | New | Not started | Not run | — |
| MOVE-008/go-4 | Corner | Lose first LU reply | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | New | Not started | Not run | — |
| MOVE-008/go-12 | Corner | Lose first LU reply | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | New | Not started | Not run | — |
| MOVE-008/c-4 | Corner | Lose first LU reply | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | New | Not started | Not run | — |
| MOVE-008/c-12 | Corner | Lose first LU reply | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | New | Not started | Not run | — |
| MOVE-013/go-4 | Negative | Recover after timeout | LU-005 then Move A → C, old timed-out offer does not commit | Partial | Not started | Not run | — |
| MOVE-013/go-12 | Negative | Recover after timeout | LU-005 then Move A → C, old timed-out offer does not commit | Partial | Not started | Not run | — |

### [T09-T03 Delay and reorder data](linux-ilnp-testing-implementation-plan.md#t09-t03-delay-and-reorder-data)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| MOVE-010/go-4 | Corner | Wait for preferred address | No early B selection, Stay while tentative, Move after readiness | New | Not started | Not run | — |
| MOVE-010/go-12 | Corner | Wait for preferred address | No early B selection, Stay while tentative, Move after readiness | New | Not started | Not run | — |
| MOVE-011/go-4-25ms | Corner | Delay candidate traffic | Move within lab budgets, measured delay present, post-cut echoes continue after restoration | New | Not started | Not run | — |
| MOVE-011/go-4-100ms | Corner | Delay candidate traffic | Move within lab budgets, measured delay present, post-cut echoes continue after restoration | New | Not started | Not run | — |
| MOVE-011/go-12-25ms | Corner | Delay candidate traffic | Move within lab budgets, measured delay present, post-cut echoes continue after restoration | New | Not started | Not run | — |
| MOVE-011/go-12-100ms | Corner | Delay candidate traffic | Move within lab budgets, measured delay present, post-cut echoes continue after restoration | New | Not started | Not run | — |
| MOVE-012/go-4 | Corner | Reorder two data segments | Observed reordering, exact ordered application delivery, subsequent Move succeeds | New | Not started | Not run | — |
| MOVE-012/go-12 | Corner | Reorder two data segments | Observed reordering, exact ordered application delivery, subsequent Move succeeds | New | Not started | Not run | — |
| MOVE-014/go-4 | Corner | Interrupt new path briefly | First post-cut marker eventually echoed on B within five seconds, original sockets and payload intact | New | Not started | Not run | — |
| MOVE-014/go-12 | Corner | Interrupt new path briefly | First post-cut marker eventually echoed on B within five seconds, original sockets and payload intact | New | Not started | Not run | — |

## T10 register

[T10 Ordinary IPv6 and Go clients](linux-ilnp-testing-implementation-plan.md#t10-ordinary-ipv6-and-go-clients)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T10-T01 | Ordinary reachability | Complete | — | K03, V03 | Stock loss, disabled and enabled controls and fixed-stream continuity verified |
| T10-T02 | Go resolver and dialer | Complete | — | G03, V03 | 12 named Go tests plus the real public API connection |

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
| T11-T01 | Long-lived and seeded flows | Not started | — | — | — |
| T11-T02 | Namespace cycling | Not started | — | — | — |
| T11-T03 | Debug builds | Not started | — | — | — |

### [T11-T01 Long-lived and seeded flows](linux-ilnp-testing-implementation-plan.md#t11-t01-long-lived-and-seeded-flows)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| SOAK-001 | Upper boundary | Keep original connection for 100 moves | Exactly 100 completed moves, 1110 distinct marked echoes, original cookie pair and one handshake | New | Not started | Not run | — |
| SOAK-002/seed-00 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-01 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-02 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-03 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-04 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-05 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-06 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-07 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-08 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-09 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-10 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-11 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-12 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-13 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-14 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-15 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-16 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-17 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-18 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-19 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-20 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-21 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-22 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-23 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-24 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-25 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-26 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-27 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-28 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-29 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-30 | Corner | Repeat seeded changes | Four moves, 54 marked echoes, one handshake per flow | New | Not started | Not run | — |
| SOAK-002/seed-31 | Corner | Repeat seeded changes | Four moves, 108 marked echoes, one handshake per flow | New | Not started | Not run | — |

### [T11-T02 Namespace cycling](linux-ilnp-testing-implementation-plan.md#t11-t02-namespace-cycling)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| SOAK-003 | Upper boundary | Check repeated teardown | Correct data every cycle, empty namespace inventory between cycles, no surviving test processes | New | Not started | Not run | — |

### [T11-T03 Debug builds](linux-ilnp-testing-implementation-plan.md#t11-t03-debug-builds)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| SOAK-004/kasan-4-move-007 | Corner | Repeat MOVE-007 with lockdep | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | New | Not started | Not run | — |
| SOAK-004/kasan-4-move-008 | Corner | Repeat MOVE-008 with lockdep | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | New | Not started | Not run | — |
| SOAK-004/kasan-4-route-003 | Corner | Repeat ROUTE-003 with lockdep | Observe a new offer and retry, A echoes during each cycle, close delivers reset | New | Not started | Not run | — |
| SOAK-004/kasan-4-tcp-007 | Corner | Repeat TCP-007 with lockdep | Peer observes reset, teardown completes, no remaining fixture namespaces | New | Not started | Not run | — |
| SOAK-004/kasan-12-move-007 | Corner | Repeat MOVE-007 with lockdep | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | New | Not started | Not run | — |
| SOAK-004/kasan-12-move-008 | Corner | Repeat MOVE-008 with lockdep | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | New | Not started | Not run | — |
| SOAK-004/kasan-12-route-003 | Corner | Repeat ROUTE-003 with lockdep | Observe a new offer and retry, A echoes during each cycle, close delivers reset | New | Not started | Not run | — |
| SOAK-004/kasan-12-tcp-007 | Corner | Repeat TCP-007 with lockdep | Peer observes reset, teardown completes, no remaining fixture namespaces | New | Not started | Not run | — |
| SOAK-004/kcsan-4-move-007 | Corner | Repeat MOVE-007 with lockdep | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | New | Not started | Not run | — |
| SOAK-004/kcsan-4-move-008 | Corner | Repeat MOVE-008 with lockdep | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | New | Not started | Not run | — |
| SOAK-004/kcsan-4-route-003 | Corner | Repeat ROUTE-003 with lockdep | Observe a new offer and retry, A echoes during each cycle, close delivers reset | New | Not started | Not run | — |
| SOAK-004/kcsan-4-tcp-007 | Corner | Repeat TCP-007 with lockdep | Peer observes reset, teardown completes, no remaining fixture namespaces | New | Not started | Not run | — |
| SOAK-004/kcsan-12-move-007 | Corner | Repeat MOVE-007 with lockdep | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | New | Not started | Not run | — |
| SOAK-004/kcsan-12-move-008 | Corner | Repeat MOVE-008 with lockdep | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | New | Not started | Not run | — |
| SOAK-004/kcsan-12-route-003 | Corner | Repeat ROUTE-003 with lockdep | Observe a new offer and retry, A echoes during each cycle, close delivers reset | New | Not started | Not run | — |
| SOAK-004/kcsan-12-tcp-007 | Corner | Repeat TCP-007 with lockdep | Peer observes reset, teardown completes, no remaining fixture namespaces | New | Not started | Not run | — |

## T12 register

[T12 Nix packaging](linux-ilnp-testing-implementation-plan.md#t12-nix-packaging)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T12-T01 | Package the runners | Not started | — | — | — |
| T12-T02 | Check artifacts and replay | Not started | — | — | — |

## T13 register

[T13 Acceptance and follow-up](linux-ilnp-testing-implementation-plan.md#t13-acceptance-and-follow-up)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| T13-T01 | Run acceptance | Not started | — | — | — |
| T13-T02 | Resolve regressions | Not started | — | — | — |
| T13-T03 | Record exploratory observations | Not started | — | — | — |

### [T13-T03 Record exploratory observations](linux-ilnp-testing-implementation-plan.md#t13-t03-record-exploratory-observations)

| Test ID | Class | Description | Expected test outcome | Baseline | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| EXP-001 | Exploratory | Break before make | Record recovery time, final path or close reason | New | Not started | Not run | — |
| EXP-002 | Exploratory | Silent expiry | Record active and candidate expiry separately | New | Not started | Not run | — |
| EXP-003 | Exploratory | Both peers move | Record initiator and both last agreed paths | New | Not started | Not run | — |
| EXP-004 | Exploratory | Movement during TIME_WAIT | Record TCP state and original tuple bind result | New | Not started | Not run | — |
| EXP-005/early | Exploratory | Independent sender | Record delivery and return path against LU-007 and LU-008 | New | Not started | Not run | — |
| EXP-005/no-option | Exploratory | Independent sender | Record delivery and return path against LU-007 and LU-008 | New | Not started | Not run | — |
