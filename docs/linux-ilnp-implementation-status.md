# Linux ILNPv6 implementation status

**15 of 43 tasks complete · 5 of 12 phases complete · final integration not run**

Start with [L00](linux-ilnp-implementation-plan.md#l00-baselines). The
[implementation plan](linux-ilnp-implementation-plan.md) defines the work and
pass criteria. This tracker starts at [ilnp-go PR #7](https://github.com/randomizedcoder/ilnp-go/pull/7),
which delivered the [port design](linux-ilnp-port.md), historical source
inspection, [handover design](ilnp-handover-test.md) and [RFC archive](rfc/README.md).
Those are design inputs. The stock kernel builds. Final acceptance is pending.

## Progress

| Phase and plan | Complete | State |
|---|---:|---|
| [L00 Baselines](linux-ilnp-implementation-plan.md#l00-baselines) | 3/3 | Complete |
| [L01 Stock test lab](linux-ilnp-implementation-plan.md#l01-stock-test-lab) | 3/3 | Complete |
| [L02 Historical experiment](linux-ilnp-implementation-plan.md#l02-historical-experiment) | 3/3 | Complete |
| [L03 Namespace and session state](linux-ilnp-implementation-plan.md#l03-namespace-and-session-state) | 3/3 | Complete |
| [L04 Wire helpers and independent fixtures](linux-ilnp-implementation-plan.md#l04-wire-helpers-and-independent-fixtures) | 3/3 | Complete |
| [L05 Strict sockets and one-link TCP](linux-ilnp-implementation-plan.md#l05-strict-sockets-and-one-link-tcp) | 0/3 | In progress |
| [L06 Stable flow identity and routing](linux-ilnp-implementation-plan.md#l06-stable-flow-identity-and-routing) | 0/3 | Not started |
| [L07 Live C handover](linux-ilnp-implementation-plan.md#l07-live-c-handover) | 0/3 | Not started |
| [L08 Concurrency and regression tests](linux-ilnp-implementation-plan.md#l08-concurrency-and-regression-tests) | 0/3 | Not started |
| [L09 Reproducible patch series](linux-ilnp-implementation-plan.md#l09-reproducible-patch-series) | 0/3 | Not started |
| [L10 Go probe and trace verification](linux-ilnp-implementation-plan.md#l10-go-probe-and-trace-verification) | 0/4 | Not started |
| [L11 Final integration tests](linux-ilnp-implementation-plan.md#l11-final-integration-tests) | 0/9 | Not started |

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
| L05-T01 | Implement and document strict socket options | In progress | — | — | — |
| L05-T02 | Negotiate TCP and transfer session ownership | In progress | — | — | — |
| L05-T03 | Pass C echo, strict errors and ordinary IPv6 tests | In progress | — | — | — |

### L06 Stable flow identity and routing

| Task | Deliverable | State | Commit / PR | Verification | Notes |
|---|---|---|---|---|---|
| L06-T01 | Map validated packets to original sockets | Not started | — | — | — |
| L06-T02 | Refresh transmit routes and MTU on path changes | Not started | — | — | — |
| L06-T03 | Exercise retransmit, teardown and tuple reuse | Not started | — | — | — |

### L07 Live C handover

| Task | Deliverable | State | Commit / PR | Verification | Notes |
|---|---|---|---|---|---|
| L07-T01 | Track eligible addresses and interface lifetimes | Not started | — | — | — |
| L07-T02 | Handle full locator sets, retries and withdrawal | Not started | — | — | — |
| L07-T03 | Prove C handover, two flows and timeout behavior | Not started | — | — | — |

### L08 Concurrency and regression tests

| Task | Deliverable | State | Commit / PR | Verification | Notes |
|---|---|---|---|---|---|
| L08-T01 | Stress namespaces, interface reuse and close | Not started | — | — | — |
| L08-T02 | Exercise delayed updates and locator reuse | Not started | — | — | — |
| L08-T03 | Run lockdep, KASAN, KCSAN and ordinary IPv6 tests | Not started | — | — | — |

### L09 Reproducible patch series

| Task | Deliverable | State | Commit / PR | Verification | Notes |
|---|---|---|---|---|---|
| L09-T01 | Export reviewed patches with hashes and ordering | Not started | — | — | — |
| L09-T02 | Build stock, disabled and enabled kernels | Not started | — | — | — |
| L09-T03 | Verify clean builds and rerun controls and C handover | Not started | — | — | — |

### L10 Go probe and trace verification

| Task | Deliverable | State | Commit / PR | Verification | Notes |
|---|---|---|---|---|---|
| L10-T01 | Implement strict Go client and listener | Not started | — | — | — |
| L10-T02 | Record socket identity and exchange marked frames | Not started | — | — | — |
| L10-T03 | Verify reassembled traces independently | Not started | — | — | — |
| L10-T04 | Package shared manual and KVM runs | Not started | — | — | — |

## Final acceptance

Use the [L11 procedure](linux-ilnp-implementation-plan.md#l11-final-integration-tests)
on one recorded candidate. Each verification cell must identify a passing
run and its artifacts. An expected failure of the original stock stream
counts as a pass only with successful independent connectivity.

| Task | Deliverable | State | Commit / PR | Verification | Notes |
|---|---|---|---|---|---|
| L11-T01 | Stock stream fails after cut while fresh probes work | Not started | — | — | — |
| L11-T02 | Disabled kernel rejects strict mode and passes IPv6 | Not started | — | — | — |
| L11-T03 | Enabled Go endpoints negotiate and echo on link 0 | Not started | — | — | — |
| L11-T04 | C stream survives 0 → 1 | Not started | — | — | — |
| L11-T05 | One Go stream survives 0 → 1 → 2 → 3 | Not started | — | — | — |
| L11-T06 | Go stream returns to link 0 after expiry | Not started | — | — | — |
| L11-T07 | Two streams move with one session | Not started | — | — | — |
| L11-T08 | Ordinary TCP and UDP remain usable | Not started | — | — | — |
| L11-T09 | Independent traces confirm all strict runs | Not started | — | — | — |

- [ ] All prerequisite phases L00–L10 are complete.
- [ ] All nine L11 cases pass on the same candidate, with fresh markers
  before and after each cut and unchanged socket identities.
- [ ] The run history links the build manifest, logs, packet captures,
  verifier results and KVM output. Any historical limitations are recorded.

**Verdict** — Not run. Record the accepted candidate, date and review link here.

## Candidate builds

Assign an ID per distinct input set. Link a manifest containing source and
patch hashes, the ordered series, Nix lock revision, toolchain and effective
configs for each variant. Record debug and historical builds separately.

| Candidate | Linux base → tip | ilnp-go commit | Variants | Manifest |
|---|---|---|---|---|
| — | — | — | — | — |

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

## Blockers and decisions

No implementation blockers recorded. Track dependencies by task ID. Keep
resolved entries with the decision and the commit or run that cleared them.

| Task | Dependency or open question | Next action / owner | Resolution |
|---|---|---|---|
| — | — | — | — |

## Limitations and interoperability

The target profile is unicast ILNPv6 TCP with one moving client. Historical
compatibility is unverified. Compare observed differences with the
[wire criteria](linux-ilnp-port.md#wire-compatibility-needs-an-independent-test)
and keep cross-version results separate from port-to-port acceptance.

| Build pair | Observed deviation or limitation | Impact | Run / follow-up |
|---|---|---|---|
| — | — | — | — |

## Implementation log

| Date (UTC) | Milestone | Evidence |
|---|---|---|
| 2026-12-24 | Port and handover designs merged. Implementation baseline established. | [PR #7](https://github.com/randomizedcoder/ilnp-go/pull/7) |
| 2026-12-25 | Created local Linux branch `ilnp/v7.4` at `87b69755cfd30f028f8f8822a7f1ea88036f7d88`. Verified inputs and historical differences. | B01 |
| 2026-12-25 | Stock kernel `aci40a6gmqi1gwj2fxqzh8s55pqhc459-linux-7.4` booted under KVM. Router captures taken with QEMU filter-dump. | S01–S03 |
| 2026-12-25 | Investigated reference reproduction separately. Tested namespace isolation, expiry, path publication and independent wire fixtures. | H01–H03, K01 |
