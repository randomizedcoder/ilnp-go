# Linux ILNPv6 implementation status

**24 of 43 tasks complete · 6 of 12 phases complete · revalidating patch 8**

The [seven-patch build](https://github.com/randomizedcoder/ilnp-go/pull/12)
passed all nine KVM cases in A01. The [eighth patch](../upstream/patches/linux/0008.patch)
changes the receive decision for data arriving before an update. Its affected
checks are reopened below. The [implementation plan](linux-ilnp-implementation-plan.md)
defines the completion criteria. The original designs and
[RFC archive](rfc/README.md) came from [PR #7](https://github.com/randomizedcoder/ilnp-go/pull/7).

## Progress

| Phase and plan | Complete | State |
|---|---:|---|
| [L00 Baselines](linux-ilnp-implementation-plan.md#l00-baselines) | 3/3 | Complete |
| [L01 Stock test lab](linux-ilnp-implementation-plan.md#l01-stock-test-lab) | 3/3 | Complete |
| [L02 Historical experiment](linux-ilnp-implementation-plan.md#l02-historical-experiment) | 3/3 | Complete |
| [L03 Namespace and session state](linux-ilnp-implementation-plan.md#l03-namespace-and-session-state) | 3/3 | Complete |
| [L04 Wire helpers and independent fixtures](linux-ilnp-implementation-plan.md#l04-wire-helpers-and-independent-fixtures) | 3/3 | Complete |
| [L05 Strict sockets and one-link TCP](linux-ilnp-implementation-plan.md#l05-strict-sockets-and-one-link-tcp) | 2/3 | Ready for verification |
| [L06 Stable flow identity and routing](linux-ilnp-implementation-plan.md#l06-stable-flow-identity-and-routing) | 1/3 | Ready for verification |
| [L07 Live C handover](linux-ilnp-implementation-plan.md#l07-live-c-handover) | 1/3 | Ready for verification |
| [L08 Concurrency and regression tests](linux-ilnp-implementation-plan.md#l08-concurrency-and-regression-tests) | 0/3 | Ready for verification |
| [L09 Reproducible patch series](linux-ilnp-implementation-plan.md#l09-reproducible-patch-series) | 1/3 | Ready for verification |
| [L10 Go probe and trace verification](linux-ilnp-implementation-plan.md#l10-go-probe-and-trace-verification) | 4/4 | Complete |
| [L11 Final integration tests](linux-ilnp-implementation-plan.md#l11-final-integration-tests) | 0/9 | Ready for verification |

### Updating this record

1. Change the task row in the same PR as the work. Use **Not started**,
   **In progress**, **Blocked**, **Ready for verification** or **Complete**.
   Link the Linux commit and ilnp-go PR where applicable.
2. Put a run ID or review link in Verification. A task is complete when its
   required result has evidence. Mark a failed check Blocked and record
   the next action. For L02 record the quality of the investigation here
   and the actual reproduction result in the run history.
3. Update the counts and phase state. A phase is Complete when all its rows
   are complete and its phase checks pass. Record blockers first, otherwise
   use Ready for verification when only checks remain. Add a dated log entry
   for each milestone or reopened result.
4. On a candidate change, preserve earlier runs, reopen affected rows and
   reset final acceptance until the new candidate passes the full suite.

## Task register

### L00 Baselines

| Task | Deliverable | State | Commit / PR | Verification | Notes |
|---|---|---|---|---|---|
| L00-T01 | Confirm upstream status and branch at v7.4 | Complete | — | B01 | [Baseline report](linux-ilnp-port.md#baseline-verification-l00) |
| L00-T02 | Pin and verify kernel and libc inputs | Complete | 73c6a2e | B01 | [Baseline report](linux-ilnp-port.md#baseline-verification-l00) |
| L00-T03 | Reproduce and classify the historical delta | Complete | — | B01 | [Baseline report](linux-ilnp-port.md#baseline-verification-l00) |

### L01 Stock test lab

| Task | Deliverable | State | Commit / PR | Verification | Notes |
|---|---|---|---|---|---|
| L01-T01 | Build stock kernel and namespace smoke test | Complete | d615ab1 | S01–S03 | [Stock lab](../nix/README.md#linux-handover-lab) |
| L01-T02 | Boot three guests and verify routing | Complete | d615ab1 | S01–S03 | [Stock lab](../nix/README.md#linux-handover-lab) |
| L01-T03 | Package the runner and stock control | Complete | d615ab1 | S01–S03 | [Stock lab](../nix/README.md#linux-handover-lab) |

### L02 Historical experiment

| Task | Deliverable | State | Commit / PR | Verification | Notes |
|---|---|---|---|---|---|
| L02-T01 | Build isolated historical guests | Complete | — | H01–H03 | [Investigation complete, reproduction failed](../nix/README.md#reference-experiment) |
| L02-T02 | Capture ping and C TCP handover | Complete | — | H01–H03 | [Investigation complete, reproduction failed](../nix/README.md#reference-experiment) |
| L02-T03 | Report observed wire differences or reproduction failure | Complete | — | H01–H03 | [Investigation complete, reproduction failed](../nix/README.md#reference-experiment) |

### L03 Namespace and session state

| Task | Deliverable | State | Commit / PR | Verification | Notes |
|---|---|---|---|---|---|
| L03-T01 | Add default-off configuration and per-net lifecycle | Complete | aab3345eb28b | K01 | Bounded cache and generation checks |
| L03-T02 | Implement session lookup, ownership and expiry | Complete | 472becedc450 | K01 | Bounded cache and generation checks |
| L03-T03 | Test snapshot publication and teardown | Complete | 472becedc450 | K01 | Bounded cache and generation checks |

### L04 Wire helpers and independent fixtures

| Task | Deliverable | State | Commit / PR | Verification | Notes |
|---|---|---|---|---|---|
| L04-T01 | Parse and emit both Nonce sizes | Complete | b354d4aedf51 / bfb2a73 | K01 | Kernel and Go fixtures |
| L04-T02 | Encode and validate Locator Updates | Complete | b354d4aedf51 / bfb2a73 | K01 | Kernel and Go fixtures |
| L04-T03 | Check both checksum rules with independent fixtures | Complete | b354d4aedf51 / bfb2a73 | K01 | Kernel and Go fixtures |

### L05 Strict sockets and one-link TCP

| Task | Deliverable | State | Commit / PR | Verification | Notes |
|---|---|---|---|---|---|
| L05-T01 | Implement and document strict socket options | Complete | c9e574b2945c | C01 | [Socket ABI](../upstream/patches/linux/README.md#socket-contract) |
| L05-T02 | Negotiate TCP and transfer session ownership | Ready for verification | c9e574b2945c | C01, R01 | Both lengths, pending handshake and accepted child |
| L05-T03 | Pass C echo, strict errors and ordinary IPv6 tests | Complete | 469cff2 | C01, E01 | UDP, bad size, late opt-in and plain peer |

### L06 Stable flow identity and routing

| Task | Deliverable | State | Commit / PR | Verification | Notes |
|---|---|---|---|---|---|
| L06-T01 | Map validated packets to original sockets | Ready for verification | 45585cadd2c8, fb96d9b5bed4 | A01 | Original tuple and per-flow lookup |
| L06-T02 | Refresh transmit routes and MTU on path changes | Complete | 45585cadd2c8 | R01 | Route generation and 1500 → 1280 MTU |
| L06-T03 | Exercise retransmit, teardown and tuple reuse | Ready for verification | stress.py | R01 | Forced retransmission, close and early bind refusal |

### L07 Live C handover

| Task | Deliverable | State | Commit / PR | Verification | Notes |
|---|---|---|---|---|---|
| L07-T01 | Track eligible addresses and interface lifetimes | Complete | fc4c389a6a46 | A01 | Address notifier, generation and route checks |
| L07-T02 | Handle full locator sets, retries and withdrawal | Ready for verification | fc4c389a6a46, fb96d9b5bed4 | E01 | Early data, retries and complete sets |
| L07-T03 | Prove C handover, two flows and timeout behavior | Ready for verification | 7c5a08e | E01, A01 | One and two C flows with ordinary traffic |

### L08 Concurrency and regression tests

| Task | Deliverable | State | Commit / PR | Verification | Notes |
|---|---|---|---|---|---|
| L08-T01 | Stress namespaces, interface reuse and close | Ready for verification | stress.py | R01 | Disjoint tuples, repeated ifindex 42, FIN and RST |
| L08-T02 | Exercise delayed updates and locator reuse | Ready for verification | fc4c389a6a46 | K02, A01 | KUnit acknowledgement checks and return to link 0 |
| L08-T03 | Run lockdep, KASAN, KCSAN and ordinary IPv6 tests | Ready for verification | b5e2470 | K02 | Separate sanitizer kernels with lockdep |

### L09 Reproducible patch series

| Task | Deliverable | State | Commit / PR | Verification | Notes |
|---|---|---|---|---|---|
| L09-T01 | Export reviewed patches with hashes and ordering | Complete | 4e60978, fb96d9b5bed4 | P01 | [Ordered series and manifests](../upstream/patches/linux/README.md) |
| L09-T02 | Build stock, disabled and enabled kernels | Ready for verification | 4e60978 | P01 | One upstream source and one feature toggle |
| L09-T03 | Verify clean builds and rerun controls and C handover | Ready for verification | kvm.nix | A01 | Compare effective configs and rerun from packaged sources |

### L10 Go probe and trace verification

| Task | Deliverable | State | Commit / PR | Verification | Notes |
|---|---|---|---|---|---|
| L10-T01 | Implement strict Go client and listener | Complete | 7c5a08e | A01 | Knot, numeric tcp6 dial and one accept per stream |
| L10-T02 | Record socket identity and exchange marked frames | Complete | 7c5a08e | A01 | Cookies, application tuple, current path and markers |
| L10-T03 | Verify reassembled traces independently | Complete | b5e2470 | A01 | Sequence reassembly and negative Go fixtures |
| L10-T04 | Package shared manual and KVM runs | Complete | b5e2470 | A01 | [Runner and replay](../nix/README.md#strict-handover-and-replay) |

## Final acceptance

Use the [L11 procedure](linux-ilnp-implementation-plan.md#l11-final-integration-tests)
on one recorded candidate. Each verification cell must identify a passing
run and its artifacts. An expected failure of the original stock stream
counts as a pass only with successful independent connectivity.

| Task | Deliverable | State | Commit / PR | Verification | Notes |
|---|---|---|---|---|---|
| L11-T01 | Stock stream fails after cut while fresh probes work | Ready for verification | b5e2470 | A01 | ipv6 |
| L11-T02 | Disabled kernel rejects strict mode and passes IPv6 | Ready for verification | b5e2470 | A01 | ilnp/disabled |
| L11-T03 | Enabled Go endpoints negotiate and echo on link 0 | Ready for verification | b5e2470 | A01 | ilnp/go |
| L11-T04 | C stream survives 0 → 1 | Ready for verification | b5e2470 | A01 | ilnp/c-handover |
| L11-T05 | One Go stream survives 0 → 1 → 2 → 3 | Ready for verification | b5e2470 | A01 | ilnp/go-handover |
| L11-T06 | Go stream returns to link 0 after expiry | Ready for verification | b5e2470 | A01 | ilnp/go-reuse |
| L11-T07 | Two streams move with one session | Ready for verification | b5e2470 | A01 | ilnp/go-two |
| L11-T08 | Ordinary TCP and UDP remain usable | Ready for verification | b5e2470 | A01 | Fixed and new access links |
| L11-T09 | Independent traces confirm all strict runs | Ready for verification | b5e2470 | A01 | All five strict directories |

- [ ] All prerequisite phases L00–L10 are complete.
- [ ] All nine L11 cases pass on the same candidate, with fresh markers
  before and after each cut and unchanged socket identities.
- [ ] The run history links the build manifest, logs, packet captures,
  verifier results and KVM output. Any historical limitations are recorded.

**Verdict** — A01 passed the nine scenarios. Recheck after patch 8 before accepting the new candidate.

## Candidate builds

Assign an ID per distinct input set. Link a manifest containing source and
patch hashes, the ordered series, Nix lock revision, toolchain and effective
configs for each variant. Record debug and historical builds separately.

| Candidate | Linux base → tip | ilnp-go commit | Variants | Manifest |
|---|---|---|---|---|
| A | 87b69755cfd3 → 1c33a772274a | b5e2470 | stock, disabled, enabled | A01 below |
| A-debug | Same as A | b5e2470 | KASAN and KCSAN with lockdep | K02 below |
| B | 87b69755cfd3 → fb96d9b5bed4 | Pending | Same three release variants plus separate debug runs | [Patches](../upstream/patches/linux/commits) |

The [source pins](../upstream/pins.json), [patch hashes](../upstream/patches/linux/SHA256SUMS)
and [source file hashes](../upstream/patches/linux/files.sha256) identify the
inputs. The run IDs below use local evidence paths. Temporary directories
and unrooted Nix outputs can be collected. To regenerate an output, use
the [lab commands](../nix/README.md#strict-handover-and-replay) at its revision.
The exact paths and results are specific to the machine that ran the tests.

## Run history

Append a row for every attempt, including failures. Use Pass, Fail or
Blocked. Link durable artifacts including exact commands, guest settings,
serial and kernel logs, routes, captures, TAP or JSON results and any
failure diagnostics. For handovers record switch latency per move, maximum
echo gap and the failing transition if applicable.

| Run / date (UTC) | Candidate | Tasks / scenario | Result | Timing or failure | Evidence |
|---|---|---|---|---|---|
| B01 / 2026-12-25 | v7.4 | L00 | Pass | 28 files, +2851 / −68 | `nix build path:.#handover-baselines` → `7cb8ghlpnbrizdfk6p8n1djaxsr6ly0g-ilnp-baselines` |
| S01 / 2026-12-25 | stock v7.4 | L01 smoke | Pass | Partial and full namespace cleanup | Local `/tmp/ilnp-a-smoke` |
| S02 / 2026-12-25 | stock v7.4 | L01 ipv6 | Pass | Bound stream timed out after cut, fresh echoes on all four links | Local `/tmp/ilnp-a-ipv6` |
| S03 / 2026-12-25 | stock v7.4 | L01 interruption | Pass | Expected failed run on SIGTERM. All three children and socket directory removed. | Local `/tmp/ilnp-interrupted` |
| H01 / 2026-12-25 | reference | L02 linker | Fail | Shipped library names contain -ilnp-1.3. Corrected in H02. | Local `/tmp/ilnp-ref.log` |
| H02 / 2026-12-25 | reference | L02 setup | Fail | Old kernel rejected gateway before address setup. Moved route installation after DAD. | Local `/tmp/ilnp-b-reference` |
| S04 / 2026-12-25 | stock v7.4 | L01 route ordering | Pass | All four links | Local `/tmp/ilnp-c-ipv6` |
| H03 / 2026-12-25 | reference | L02 ping and TCP | Fail | Client panic before first address ready in both fresh guests. No updates or TCP data to compare. | Local `/tmp/ilnp-c-reference` |
| K01 / 2026-12-25 | b354d4aedf51 | L03–L04 | Pass | KUnit 3/3, Go decoder tests passed. Enabled and disabled builds at 472becedc450. | Local `/tmp/ilnp-kunit.log`, `/tmp/ilnp-cache.log` |
| C01 / 2026-12-25 | c9e574b2945c, 45585cadd2c8 | C single link | Pass | 4 and 12 byte nonces, 10 echoes each | `/tmp/ilnp-{d,e}-{4,12}` |
| D01 / 2026-12-25 | development | C 0 → 1 | Pass | 4-byte nonce, 4.06 s switch, 4.067 s gap | `/tmp/ilnp-f-4` |
| D02 / 2026-12-25 | development | C 0 → 1 | Fail | 6.129 s gap during address setup. Added continuous frames. | `/tmp/ilnp-f-12` |
| D03 / 2026-12-25 | development | C, C two, Go single and Go moves | Pass | C 6.064 s, two C 5.984 s, Go 6.174/5.957/6.092 s. Worst gap 0.296 s. | `/tmp/ilnp-g-{c-handover.12,c-two.4,go.4,go-handover.4}` |
| D04 / 2026-12-25 | development | Go two | Fail | 2 → 3, delayed traffic triggered ordinary reset. Fixed in 1c33a772274a. | `/tmp/ilnp-g-go-two.12` |
| E01 / 2026-12-25 | A | C timeout, strict errors, two C | Pass | Five transmissions without ACK, 10 more old-path echoes. Two C streams moved in 4.038 s, 0.109 s gap. | `/tmp/ilnp-h-1-{c-timeout,strict-errors,c-two}` |
| E02 / 2026-12-25 | A | Go two and reuse | Pass | 6.136/8.043/4.115 s and 4.036/8.026/8.001/4.777 s, worst gap 0.120 s | `/tmp/ilnp-h-1-{go-two,go-reuse}` |
| K02 / 2026-12-25 | A-debug | KASAN, KCSAN | Pass | KUnit 4/4 on both endpoints. One C move per build in 6.121 and 3.959 s. Gaps 0.118 and 0.109 s. | `/tmp/ilnp-h-{2,3}-c-handover` |
| A01 / 2026-12-25 | A | L11 | Pass | Nine checks, timings below. Only CONFIG_IPV6_ILNP differed. | `/nix/store/d0jssw369h105d0hzfd5klqwxi28g7zi-ilnp-handover-kvm` |
| R00 / 2026-12-25 | A | Namespace fixture | Fail | iproute2 parsed a short veth name as an option. Used explicit names. | `/tmp/ilnp-j-stress-1` |
| R01 / 2026-12-25 | A, A-debug | Namespace and TCP stress | Pass | Both nonce sizes per guest. Added loss and MTU in second round. MSS 1420 → 1200 and 1412 → 1192. | `/tmp/ilnp-{k,l}-stress-{1,2,3}` |
| P01 / 2026-12-25 | B | Series verification | Pass | All 8 commit IDs and patch hashes match. All 17 source files match the Linux checkout. | [Manifest](../upstream/patches/linux/files.sha256) |

### Handover measurements

Times are seconds in traversal order. Counts come from the capture verifier.

| Run | Scenario | Switch times | Max echo gap | Markers | LU pairs |
|---|---|---|---:|---:|---:|
| A01 | go | — | 0.033 | 10 | 0 |
| A01 | c-handover | 3.437 | 0.106 | 21 | 2 |
| A01 | go-handover | 6.173 / 7.081 / 5.170 | 0.102 | 43 | 6 |
| A01 | go-reuse | 6.200 / 6.111 / 6.098 / 6.198 | 0.237 | 55 | 8 |
| A01 | go-two | 3.679 / 7.169 / 7.967 | 0.415 | 86 | 6 |

## Blockers and decisions

No implementation blockers recorded. Track dependencies by task ID. Keep
resolved entries with the decision and the commit or run that cleared them.

| Task | Dependency or open question | Next action / owner | Resolution |
|---|---|---|---|
| L07 | Delayed data caused an ordinary reset | Suppress the unmatched nonce-bearing reply | D04 → E02, A01 |

## Limitations and interoperability

The target profile is unicast ILNPv6 TCP with one moving client. Historical
compatibility is unverified. Compare observed differences with the
[wire criteria](linux-ilnp-port.md#wire-compatibility-needs-an-independent-test)
and keep cross-version results separate from port-to-port acceptance.

| Build pair | Observed deviation or limitation | Impact | Run / follow-up |
|---|---|---|---|
| 4.9.52 reference | Guest panic during initial address configuration | No historical handover verdict | H03 |
| 7.4 ↔ 7.4 | Lab disables segmentation and checksum offloads, Fast Open, syncookies and reuseport | No general offload or multihoming claim | A01 |
| 7.4 ↔ 7.4 | Reuse waits 61 s after acknowledged withdrawal. TIME_WAIT is checked on an unmoved tuple. | No test of silent expiry of the active peer or movement while in TIME_WAIT | A01, R01 |

## Implementation log

| Date (UTC) | Milestone | Evidence |
|---|---|---|
| 2026-12-24 | Port and handover designs merged. Implementation baseline established. | [PR #7](https://github.com/randomizedcoder/ilnp-go/pull/7) |
| 2026-12-25 | Created local Linux branch `ilnp/v7.4` at `87b69755cfd30f028f8f8822a7f1ea88036f7d88`. Verified inputs and historical differences. | B01 |
| 2026-12-25 | Stock kernel `aci40a6gmqi1gwj2fxqzh8s55pqhc459-linux-7.4` booted under KVM. Router captures taken with QEMU filter-dump. | S01–S03 |
| 2026-12-25 | Investigated reference reproduction separately. Tested namespace isolation, expiry, path publication and independent wire fixtures. | H01–H03, K01 |
| 2026-12-25 | Packaged strict C and Go sockets, verified the stock control, handovers, locator reuse and two-flow captures. | [PR #12](https://github.com/randomizedcoder/ilnp-go/pull/12), A01 |
| 2026-12-25 | Exercised namespace isolation, MTU, retransmission and close. Reopened integration after changing early data handling. | R01, P01 |
