# Docker ILNP DNS implementation status

**0 of 23 tasks complete · 0 of 9 phases complete · 0 of 67 cases verified**

Nothing is implemented yet. The [design](docker-ilnp-dns-design.md)
passed review on 27 December 2026, after one finding (F001) changed how
the option is validated. The next task is
[M00-T01](docker-ilnp-dns-implementation-plan.md#m00-baseline-and-decisions): five decisions are open below.

The [plan](docker-ilnp-dns-implementation-plan.md) defines the tasks. The design's
[catalogue](docker-ilnp-dns-design.md#test-case-catalogue) defines the
cases. This record holds their state and the evidence.

## Progress

| Inventory | Count |
|---|---:|
| Tasks complete | 0 of 23 |
| Cases asserted / observed only | 65 / 2 |
| Cases implemented / passed / failed / inconclusive | 0 / 0 / 0 / 0 |
| Cases not run | 67 |
| Open decisions | 5 |
| Open findings | 0 |

### Coverage by test class

| Class | Planned | Implemented | Passed | Failed |
|---|---:|---:|---:|---:|
| Positive | 14 | 0 | 0 | 0 |
| Negative | 19 | 0 | 0 | 0 |
| Boundary | 14 | 0 | 0 | 0 |
| Corner | 20 | 0 | 0 | 0 |
| Total | 67 | 0 | 0 | 0 |

The two observed cases, DDNS-094 (Boundary) and DDNS-096 (Corner), are
counted as planned and can never count as passed.

### Phase progress

| Phase and plan | Tasks complete | Cases passed | State |
|---|---|---|---|
| [M00 Baseline and decisions](docker-ilnp-dns-implementation-plan.md#m00-baseline-and-decisions) | [0/3](#m00-register) | — | Not started |
| [M01 Record derivation](docker-ilnp-dns-implementation-plan.md#m01-record-derivation) | [0/1](#m01-register) | 0/10 | Not started |
| [M02 Option and validation](docker-ilnp-dns-implementation-plan.md#m02-option-and-validation) | [0/3](#m02-register) | 0/19 | Not started |
| [M03 Backend and replies](docker-ilnp-dns-implementation-plan.md#m03-backend-and-replies) | [0/3](#m03-register) | 0/26 | Not started |
| [M04 Spec and integration tests](docker-ilnp-dns-implementation-plan.md#m04-spec-and-integration-tests) | [0/2](#m04-register) | 0/5 | Not started |
| [M05 Fork pull request](docker-ilnp-dns-implementation-plan.md#m05-fork-pull-request) | [0/2](#m05-register) | — | Not started |
| [M06 Pin, patches and Nix build](docker-ilnp-dns-implementation-plan.md#m06-pin-patches-and-nix-build) | [0/3](#m06-register) | — | Not started |
| [M07 Probe, kernel and guest](docker-ilnp-dns-implementation-plan.md#m07-probe-kernel-and-guest) | [0/3](#m07-register) | — | Not started |
| [M08 End to end and acceptance](docker-ilnp-dns-implementation-plan.md#m08-end-to-end-and-acceptance) | [0/3](#m08-register) | 0/7 | Not started |

## Updating this record

1. Update the task and its cases in the same pull request as the change.
   The plan owns the task IDs, the design owns the case IDs and expected
   outcomes. If a case changes, change the design first, then regenerate
   the row here.
2. Task and implementation states are **Not started**, **In progress**,
   **Blocked**, **Ready for verification** and **Complete**. A case's
   implementation is complete when its row exists in a test table and
   has been reviewed. A reviewed test that fails is still a complete
   implementation with a failed execution.
3. Execution starts at **Not run**. Record **Pass**, **Fail**,
   **Inconclusive** or **Skipped** with a run ID from the
   [execution history](#execution-history). A negative case passes only
   on its specified rejection. Record **Observed** for DDNS-094 and
   DDNS-096.
4. A case that runs at two layers counts once and needs a pass at both.
   Recalculate the counts above from the rows. Complete a task only with
   a verification reference, and a phase only when its exit check passes.
5. Never overwrite a failure with a retry. Record both runs and link a
   finding. When the candidate changes, keep the old runs, clear the
   verdicts that depended on it and run again.

## Candidates

| Candidate | moby commit | Patch set | ilnp-go commit | Toolchain | Notes |
|---|---|---|---|---|---|
| C00 | `02a6a8329638181e54b7e3d9afbcd70a99bba381` (`master`) | None | `77df0a8` | To record in M00-T02 | The unpatched pin the design was written against |

## Decisions

| ID | Question | Proposal | State | Answer |
|---|---|---|---|---|
| Q1 | Option name | `com.docker.network.ilnp` | Open | — |
| Q2 | Base of the branch: `master`, or on top of `libnet-resolver-metrics` | `master` | Open | — |
| Q3 | L64 TTL | 600 seconds, as AAAA | Open | — |
| Q4 | Empty replies for Docker names on every network, or only on ILNP networks | Every network | Open | — |
| Q5 | Git author of the moby commits: the sign-off identity, or the fork's account | The sign-off identity | Open | — |
| Q6 | Sign-off identity for the moby commits | — | Decided 2026-12-27 | Dave Seddon |

The push of the branch and the fork pull request need a separate
go-ahead when [M05-T02](docker-ilnp-dns-implementation-plan.md#m05-fork-pull-request) is reached.

## Unknowns

Facts the design could not establish. Each is settled by a task, and the
answer is recorded here and in the design.

| Unknown | Design reference | Settled by | Result |
|---|---|---|---|
| Which resolver tests run without root | [Tests](docker-ilnp-dns-design.md#tests) | M00-T02 | — |
| Whether the nixpkgs Docker recipe builds the fork's `master` | [Nix build and checks](docker-ilnp-dns-design.md#nix-build-and-checks) | M06-T01 | — |
| Which kernel options Docker needs beyond the `ilnp-vm` kernel | R5 | M07-T02 | — |
| Whether a container must turn `tx off` on `eth0`, and whether the host end matters | R3 | M08-T02 | — |
| Whether connection tracking drops ILNP packets | R4 | M08-T02 | — |
| Whether an outside name's NID reply is relayed unchanged | [What works today](docker-ilnp-dns-design.md#dns-for-outside-names-probably) | M03-T03, DDNS-025 | — |
| Whether ILNP sockets work in a container at all | [What works today](docker-ilnp-dns-design.md#sockets-probably-untested) | M08-T01, DDNS-090 | — |

## Findings

| ID | Found in | Finding | State | Resolution and evidence |
|---|---|---|---|---|
| F001 | Design review | The /64 check sat in `validateConfiguration`, which runs before IPAM allocates a subnet, so a default pool that is not a /64 could not be rejected | Closed | Validation split into three stages. Checking it found the same ordering problem for `--config-from` networks and the Swarm redirect. Design commit `cf07a88`, DDNS-073 to 078 |

## Execution history

No runs yet. Each run gets an ID, the candidate, the command, the result
and where its output is kept.

| Run | UTC date | Candidate | Command | Result | Evidence |
|---|---|---|---|---|---|

## Implementation log

| UTC date | Task IDs | Change | Evidence |
|---|---|---|---|
| 2026-12-27 | — | Design written and reviewed. One finding fixed | F001 |
| 2026-12-27 | — | Plan and this record written | — |

## Registers

Each phase has its tasks and, where it owns cases, their rows. The case
rows are generated from the design's catalogue: the ID, class,
description and expected outcome are the design's words.

### M00 register

[M00 Baseline and decisions](docker-ilnp-dns-implementation-plan.md#m00-baseline-and-decisions)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| M00-T01 | Close the open questions | Not started | — | — | — |
| M00-T02 | Make the worktree and the baseline | Not started | — | — | — |
| M00-T03 | Record today's behaviour as a test | Not started | — | — | — |

### M01 register

[M01 Record derivation](docker-ilnp-dns-implementation-plan.md#m01-record-derivation)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| M01-T01 | Derive NID and L64 from addresses | Not started | — | — | — |

| Test ID | Class | Description | Expected test outcome | Task | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| DDNS-001 | Positive | `2001:db8:1140:1000:14:4fff:ff20:ee64` | L64 `2001:0db8:1140:1000`, NID `0014:4fff:ff20:ee64` | M01-T01 | Not started | Not run | — |
| DDNS-002 | Positive | A ULA address from Docker's default pool | L64 is the pool's /64, NID the low 64 bits | M01-T01 | Not started | Not run | — |
| DDNS-003 | Negative | An IPv4 address | No record | M01-T01 | Not started | Not run | — |
| DDNS-004 | Negative | IPv4-mapped `::ffff:192.0.2.1` | No record | M01-T01 | Not started | Not run | — |
| DDNS-005 | Negative | The zero `netip.Addr` | No record | M01-T01 | Not started | Not run | — |
| DDNS-006 | Boundary | Low 64 bits all ones | NID `ffff:ffff:ffff:ffff`, exact | M01-T01 | Not started | Not run | — |
| DDNS-007 | Boundary | Low 64 bits `::1` | NID `0000:0000:0000:0001` | M01-T01 | Not started | Not run | — |
| DDNS-008 | Boundary | Low 64 bits zero (subnet-router anycast) | No record | M01-T01 | Not started | Not run | — |
| DDNS-009 | Corner | A link-local `fe80::/64` address | No record | M01-T01 | Not started | Not run | — |
| DDNS-010 | Corner | An address with a zone, `%eth0` | Zone ignored, records as DDNS-001 | M01-T01 | Not started | Not run | — |

### M02 register

[M02 Option and validation](docker-ilnp-dns-implementation-plan.md#m02-option-and-validation)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| M02-T01 | Add the option and stage 1 | Not started | — | — | — |
| M02-T02 | Add stages 2 and 3 to `Controller.NewNetwork` | Not started | — | — | — |
| M02-T03 | Test network create | Not started | — | — | — |

| Test ID | Class | Description | Expected test outcome | Task | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| DDNS-060 | Positive | Option `true`, IPv6 on, one /64 subnet | Created, records published | M02-T03 | Not started | Not run | — |
| DDNS-061 | Positive | Option `1` | As DDNS-060 | M02-T03 | Not started | Not run | — |
| DDNS-062 | Negative | Option `true`, IPv6 off | Create fails at stage 2 | M02-T03 | Not started | Not run | — |
| DDNS-063 | Negative | Option `yes`, not a Go bool | Create fails at stage 1 | M02-T03 | Not started | Not run | — |
| DDNS-064 | Negative | Option `true`, bridge driver, scope Swarm | Create fails at stage 2, before the Swarm redirect and the "swarm is not active" error | M02-T03 | Not started | Not run | — |
| DDNS-065 | Boundary | IPv6 subnet /64 | Created | M02-T03 | Not started | Not run | — |
| DDNS-066 | Boundary | IPv6 subnet /63 | Create fails at stage 2 | M02-T03 | Not started | Not run | — |
| DDNS-067 | Boundary | IPv6 subnet /65 | Create fails at stage 2 | M02-T03 | Not started | Not run | — |
| DDNS-068 | Boundary | Two IPv6 subnets, a /64 and an /80 | Create fails at stage 2 | M02-T03 | Not started | Not run | — |
| DDNS-069 | Corner | Option `false`, a /80 subnet | Created, no records | M02-T03 | Not started | Not run | — |
| DDNS-070 | Corner | Option absent | Created, no records, replies as DDNS-026 | M02-T03 | Not started | Not run | — |
| DDNS-071 | Corner | Option `true`, IPv4 off | Created, records published | M02-T03 | Not started | Not run | — |
| DDNS-072 | Corner | Option `true`, no subnet given, default pool of /64s (`daemon/daemon.go:1825-1834`) | Created: stage 3 passes. Records published | M02-T03 | Not started | Not run | — |
| DDNS-073 | Corner | Option `true`, no subnet given, the only default IPv6 pool is one /80 | Stages 1 and 2 pass. Create fails at stage 3 | M02-T03 | Not started | Not run | — |
| DDNS-074 | Corner | After DDNS-073 fails, a create on the same controller without the option | Created with that /80. The failed create released its IPv4 and IPv6 pools | M02-T03 | Not started | Not run | — |
| DDNS-075 | Positive | A `--config-from` network. Its config-only network has option `true`, IPv6 on and a /64 | Both created, records published | M02-T03 | Not started | Not run | — |
| DDNS-076 | Negative | A config-only network with option `yes` | Create of the config-only network fails at stage 1 | M02-T03 | Not started | Not run | — |
| DDNS-077 | Negative | A `--config-from` network. Its config-only network has option `true` and an /80 | The config-only network is created. The network made from it fails at stage 2 | M02-T03 | Not started | Not run | — |
| DDNS-078 | Negative | Option `true`, overlay driver, whose data scope is global | Create fails at stage 2 | M02-T03 | Not started | Not run | — |

### M03 register

[M03 Backend and replies](docker-ilnp-dns-implementation-plan.md#m03-backend-and-replies)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| M03-T01 | Add `ResolveILNP` to `DNSBackend` | Not started | — | — | — |
| M03-T02 | Add `handleILNPQuery` | Not started | — | — | — |
| M03-T03 | Test the replies | Not started | — | — | — |

DDNS-042 is written in M00-T03 and must fail there. DDNS-040 and
DDNS-041 run at two layers: the reply table and a real `Sandbox`.

| Test ID | Class | Description | Expected test outcome | Task | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| DDNS-020 | Positive | NID query | NOERROR, 1 NID answer, preference 10, TTL 600, 1 L64 additional, forwarded 0 | M03-T03 | Not started | Not run | — |
| DDNS-021 | Positive | L64 query | NOERROR, 1 L64 answer, 1 NID additional, forwarded 0 | M03-T03 | Not started | Not run | — |
| DDNS-022 | Positive | NID query over TCP | Records as DDNS-020 | M03-T03 | Not started | Not run | — |
| DDNS-023 | Positive | NID query for `<name>.<network>` | As DDNS-020 | M03-T03 | Not started | Not run | — |
| DDNS-024 | Positive | NID query for a network alias | As DDNS-020 | M03-T03 | Not started | Not run | — |
| DDNS-025 | Positive | NID query, name not Docker's, upstream answers NID with L64 additional | Upstream's answer and additional relayed, forwarded 1 | M03-T03 | Not started | Not run | — |
| DDNS-026 | Negative | NID query, Docker name on a network without the option | Empty NOERROR, forwarded 0 | M03-T03 | Not started | Not run | — |
| DDNS-027 | Negative | L32 query | Empty NOERROR, forwarded 0 | M03-T03 | Not started | Not run | — |
| DDNS-028 | Negative | LP query | Empty NOERROR, forwarded 0 | M03-T03 | Not started | Not run | — |
| DDNS-029 | Negative | NID query, the name has an IPv4 address only | Empty NOERROR, forwarded 0 | M03-T03 | Not started | Not run | — |
| DDNS-030 | Negative | NID query, name not Docker's, upstream answers NXDOMAIN | NXDOMAIN relayed, forwarded 1 | M03-T03 | Not started | Not run | — |
| DDNS-031 | Negative | AAAA query | AAAA answer as today, no ILNP record in additional | M03-T03 | Not started | Not run | — |
| DDNS-032 | Negative | A query | A answer as today, no ILNP record in additional | M03-T03 | Not started | Not run | — |
| DDNS-033 | Boundary | NID query, the answers fit in 512 bytes and the additional records do not | Every NID answer, additional empty, TC clear | M03-T03 | Not started | Not run | — |
| DDNS-034 | Boundary | NID query, the answers alone exceed 512 bytes | Truncated answer, TC set | M03-T03 | Not started | Not run | — |
| DDNS-035 | Boundary | As DDNS-034 with an EDNS buffer of 1232 | Every answer, TC clear | M03-T03 | Not started | Not run | — |
| DDNS-036 | Boundary | As DDNS-034 over TCP | Every answer and additional record | M03-T03 | Not started | Not run | — |
| DDNS-037 | Boundary | A reply that is exactly 512 bytes, and one a byte longer | Whole reply. Additional dropped, TC clear | M03-T03 | Not started | Not run | — |
| DDNS-038 | Corner | NID query, an alias shared by three containers on one /64 | 3 NID answers, 1 L64 additional | M03-T03 | Not started | Not run | — |
| DDNS-039 | Corner | L64 query for the same alias | 1 L64 answer, 3 NID additional | M03-T03 | Not started | Not run | — |
| DDNS-040 | Corner | Name on two of the client's networks, the first with the option | Records from the first network only | M03-T03 | Not started | Not run | — |
| DDNS-041 | Corner | As DDNS-040, the first network without the option | Empty NOERROR: the first network decides, as for AAAA | M03-T03 | Not started | Not run | — |
| DDNS-042 | Corner | NID query for a Docker name, no upstream configured and forwarding off | Records as DDNS-020, never SERVFAIL | M03-T03 | Not started | Not run | — |
| DDNS-043 | Corner | NID query, the name in mixed case | Same reply as lower case | M03-T03 | Not started | Not run | — |
| DDNS-044 | Corner | NID query for a single-label name not Docker's, `ndots` set | Forwarded 1, as other types are today | M03-T03 | Not started | Not run | — |
| DDNS-045 | Corner | The backend returns a good address and one that fails derivation | Records for the good address only | M03-T03 | Not started | Not run | — |

### M04 register

[M04 Spec and integration tests](docker-ilnp-dns-implementation-plan.md#m04-spec-and-integration-tests)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| M04-T01 | Update the documents | Not started | — | — | — |
| M04-T02 | Add the integration tests | Not started | — | — | — |

| Test ID | Class | Description | Expected test outcome | Task | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| DDNS-080 | Positive | A container queries NID and L64 for another on an ILNP network | The other's address, split as in D2 | M04-T02 | Not started | Not run | — |
| DDNS-081 | Negative | The same on a network without the option | Empty NOERROR for NID, AAAA still answers | M04-T02 | Not started | Not run | — |
| DDNS-082 | Boundary | An `--internal`, IPv6-only ILNP network | Records as DDNS-080, no SERVFAIL | M04-T02 | Not started | Not run | — |
| DDNS-083 | Corner | The named container is stopped, then started with a new address | No records while stopped, then the new address | M04-T02 | Not started | Not run | — |
| DDNS-084 | Corner | An ILNP network with no subnet given, then the daemon is restarted | The network is still there with the same subnet, records as DDNS-080 | M04-T02 | Not started | Not run | — |

### M05 register

[M05 Fork pull request](docker-ilnp-dns-implementation-plan.md#m05-fork-pull-request)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| M05-T01 | Shape the series | Not started | — | — | — |
| M05-T02 | Open the pull request | Not started | — | — | — |

### M06 register

[M06 Pin, patches and Nix build](docker-ilnp-dns-implementation-plan.md#m06-pin-patches-and-nix-build)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| M06-T01 | Find the build | Not started | — | — | — |
| M06-T02 | Pin and copy | Not started | — | — | — |
| M06-T03 | Add `checks.test-upstream-moby` | Not started | — | — | — |

### M07 register

[M07 Probe, kernel and guest](docker-ilnp-dns-implementation-plan.md#m07-probe-kernel-and-guest)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| M07-T01 | Let `ilnp-probe` take its DNS server and name | Not started | — | — | — |
| M07-T02 | Add a Docker-capable kernel | Not started | — | — | — |
| M07-T03 | Add the guest | Not started | — | — | — |

The `PROBE-NNN` rows are written in M07-T01 and added here then.
They are not part of the 67.

### M08 register

[M08 End to end and acceptance](docker-ilnp-dns-implementation-plan.md#m08-end-to-end-and-acceptance)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| M08-T01 | Assert the connections | Not started | — | — | — |
| M08-T02 | Record the two observations | Not started | — | — | — |
| M08-T03 | Accept | Not started | — | — | — |

| Test ID | Class | Description | Expected test outcome | Task | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| DDNS-090 | Positive | A client connects to `server` by name with no fallback, 4-byte nonce | Connected, `IPV6_ILNP_INFO` reports negotiated on both ends, bytes echoed | M08-T01 | Not started | Not run | — |
| DDNS-091 | Positive | The same with a 12-byte nonce | As DDNS-090 | M08-T01 | Not started | Not run | — |
| DDNS-092 | Negative | The same client on a network without the option, no fallback | `ErrNotILNP`, no SYN with a Nonce option | M08-T01 | Not started | Not run | — |
| DDNS-093 | Negative | A strict client to a plain listener on an ILNP network | Connection fails. This is the cost recorded under D1 | M08-T01 | Not started | Not run | — |
| DDNS-094 | Boundary | DDNS-090 without `tx off` on `eth0` | Observed, not asserted: settles R3 | M08-T02 | Not started | Not run | — |
| DDNS-095 | Corner | DDNS-092 with a fallback dialer | Ordinary IPv6 connection by AAAA | M08-T01 | Not started | Not run | — |
| DDNS-096 | Corner | DDNS-090 with `nf_conntrack_checksum` on, then off | Observed, not asserted: settles R4 | M08-T02 | Not started | Not run | — |
