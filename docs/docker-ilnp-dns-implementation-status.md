# Docker ILNP DNS implementation status

**8 of 23 tasks complete · 3 of 9 phases complete · 29 of 67 cases verified**

M00, M01 and M02 are complete. The six decisions are taken. The
untouched resolver tests pass at the pin, and DDNS-042 fails there with
SERVFAIL, as the design says it must until the resolver answers ILNP
queries. The record derivation and the network option are written and
their 29 cases pass.

The moby work is on the local branch `libnet-ilnp-dns`. Its commits are
work commits until
[M05-T01](docker-ilnp-dns-implementation-plan.md#m05-fork-pull-request)
shapes the series, so the hashes below will change. Nothing is pushed to
the fork.

The [plan](docker-ilnp-dns-implementation-plan.md) defines the tasks. The design's
[catalogue](docker-ilnp-dns-design.md#test-case-catalogue) defines the
cases. This record holds their state and the evidence.

## Progress

| Inventory | Count |
|---|---:|
| Tasks complete | 8 of 23 |
| Cases asserted / observed only | 65 / 2 |
| Cases observed | 0 of 2 |
| Cases implemented / passed / failed / inconclusive | 30 / 29 / 1 / 0 |
| Cases not run | 37 |
| Open decisions | 0 |
| Open findings | 0 |

### Coverage by test class

| Class | Planned | Implemented | Passed | Failed |
|---|---:|---:|---:|---:|
| Positive | 14 | 5 | 5 | 0 |
| Negative | 19 | 9 | 9 | 0 |
| Boundary | 14 | 7 | 7 | 0 |
| Corner | 20 | 9 | 8 | 1 |
| Total | 67 | 30 | 29 | 1 |

The two observed cases, DDNS-094 (Boundary) and DDNS-096 (Corner), are
counted as planned and can never count as passed.

### Phase progress

| Phase and plan | Tasks complete | Cases passed | State |
|---|---|---|---|
| [M00 Baseline and decisions](docker-ilnp-dns-implementation-plan.md#m00-baseline-and-decisions) | [3/3](#m00-register) | — | Complete |
| [M01 Record derivation](docker-ilnp-dns-implementation-plan.md#m01-record-derivation) | [1/1](#m01-register) | 10/10 | Complete |
| [M02 Option and validation](docker-ilnp-dns-implementation-plan.md#m02-option-and-validation) | [3/3](#m02-register) | 19/19 | Complete |
| [M03 Backend and replies](docker-ilnp-dns-implementation-plan.md#m03-backend-and-replies) | [0/3](#m03-register) | 0/26 | Not started |
| [M04 Spec and integration tests](docker-ilnp-dns-implementation-plan.md#m04-spec-and-integration-tests) | [0/2](#m04-register) | 0/5 | Not started |
| [M05 Fork pull request](docker-ilnp-dns-implementation-plan.md#m05-fork-pull-request) | [0/2](#m05-register) | — | Not started |
| [M06 Pin, patches and Nix build](docker-ilnp-dns-implementation-plan.md#m06-pin-patches-and-nix-build) | [1/3](#m06-register) | — | In progress |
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
   its expected value has been checked against the catalogue row. A reviewed test that fails is still a complete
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
6. A recorded run uses a clean checkout of the commit under test, never
   the working tree. "Cases verified" in the first line counts cases
   with a pass or a recorded observation.

## Candidates

| Candidate | moby commit | Patch set | ilnp-go commit | Toolchain | Notes |
|---|---|---|---|---|---|
| C00 | `02a6a8329638181e54b7e3d9afbcd70a99bba381` (`master`) | None | `77df0a8` | Go 1.27.4 on the host. Go 1.27.5 in moby's development container (`Dockerfile:3`) | The unpatched pin the design was written against |
| W01 | `de75c22c48`, a work commit on `libnet-ilnp-dns` | None | — | The same | The pin plus the DDNS-042 test. Local only |
| W02 | `637a21e4e7`, a work commit on `libnet-ilnp-dns` | None | — | The same | W01 plus the derivation and its table. Local only |
| W03 | `009c638379`, a work commit on `libnet-ilnp-dns` | None | — | The same | W02 plus the option, its three validation stages and their table. Local only |

## Decisions

| ID | Question | Proposal | State | Answer |
|---|---|---|---|---|
| Q1 | Option name | `com.docker.network.ilnp` | Decided 2026-12-27 | `com.docker.network.ilnp` |
| Q2 | Base of the branch: `master`, or on top of `libnet-resolver-metrics` | `master` | Decided 2026-12-27 | `master`, at the pin |
| Q3 | L64 TTL | 600 seconds, as AAAA | Decided 2026-12-27 | 600 seconds |
| Q4 | Empty replies for Docker names on every network, or only on ILNP networks | Every network | Decided 2026-12-27 | Every network |
| Q5 | Git author of the moby commits: the sign-off identity, or the fork's account | The sign-off identity | Decided 2026-12-27 | The sign-off identity, as author and committer |
| Q6 | Sign-off identity for the moby commits | — | Decided 2026-12-27 | Dave Seddon |

The push of the branch and the fork pull request need a separate
go-ahead when [M05-T02](docker-ilnp-dns-implementation-plan.md#m05-fork-pull-request) is reached. The owner chose to be asked then, and for the
ilnp-go phases to carry on from the local branch meanwhile. The
ilnp-go side is one pull request, one commit per increment.

## Unknowns

Facts the design could not establish. Each is settled by a task, and the
answer is recorded here and in the design.

| Unknown | Design reference | Settled by | Result |
|---|---|---|---|
| Which resolver tests run without root | [Tests](docker-ilnp-dns-design.md#tests) | M00-T02 | The five tests of `resolver_test.go` do. The two of `resolver_unix_test.go` need root: `TestDNSIPQuery` fails entering a network namespace, and `TestDNSProxyServFail` then waits on a lock it never gets, until the 10 minute timeout. Runs R001, R002 |
| Whether the nixpkgs Docker recipe builds the fork's `master` | [Nix build and checks](docker-ilnp-dns-design.md#nix-build-and-checks) | M06-T01 | It does, unpatched, in 58 seconds. Run R005, [build spike](#build-spike-evidence) |
| Which kernel options Docker needs beyond the `ilnp-vm` kernel | R5 | M07-T02 | — |
| Whether a container must turn `tx off` on `eth0`, and whether the host end matters | R3 | M08-T02 | — |
| Whether connection tracking drops ILNP packets | R4 | M08-T02 | — |
| Whether an outside name's NID reply is relayed unchanged | [What works today](docker-ilnp-dns-design.md#dns-for-outside-names-probably) | M03-T03, DDNS-025 | — |
| Whether ILNP sockets work in a container at all | [What works today](docker-ilnp-dns-design.md#sockets-probably-untested) | M08-T01, DDNS-090 | — |

## Findings

| ID | Found in | Finding | State | Resolution and evidence |
|---|---|---|---|---|
| F001 | Design review | The /64 check sat in `validateConfiguration`, which runs before IPAM allocates a subnet, so a default pool that is not a /64 could not be rejected | Closed | Validation split into three stages. Checking it found the same ordering problem for `--config-from` networks and the Swarm redirect. Design commit `cf07a88`, DDNS-073 to 078 |
| F002 | M00-T02 | The plan's path rule made `docs/…` paths relative to the moby root, so `docs/spec/container-dns.md` named a file that does not exist. The spec is `daemon/libnetwork/docs/spec/container-dns.md` | Closed | Rule corrected in the plan |
| F003 | M00-T02 | The first baseline, R003, ran in the working tree while files were being added to it. The development container mounts that directory, so the run tested a tree that matched no commit | Closed | R003 is void. R007 repeats it on a clean checkout of the pin. Recorded runs now use a clean checkout: rule 6 above, and the plan's rules |

## Execution history

Each run has an ID, the candidate, the command, the result and the
section that holds its deciding lines. Runs in the working tree are
listed too. They are marked, and no verdict rests on one.

| Run | UTC date | Candidate | Command | Result | Evidence |
|---|---|---|---|---|---|
| R001 | 2026-12-28 | C00 | `go test -count=1 -run 'TestReplySERVFAIL\|TestProxyNXDOMAIN' ./daemon/libnetwork`, no root | Pass | [Baseline](#baseline-evidence) |
| R002 | 2026-12-28 | C00 | `go test -count=1 -v -run 'TestOversizedDNSReply\|TestReplySERVFAIL\|TestProxyNXDOMAIN\|TestProxyFiltersEDNSOptions\|TestInvalidReverseDNS\|TestDNS' ./daemon/libnetwork`, no root | 5 pass, `TestDNSIPQuery` fails, `TestDNSProxyServFail` times out at 10 minutes. Expected without root | [Baseline](#baseline-evidence) |
| R003 | 2026-12-28 | Working tree, matching no commit | `BIND_GIT=1 make DOCKER_IMAGE=docker-dev-ilnp test-unit TESTDIRS=./daemon/libnetwork` | Void: F003 | — |
| R004 | 2026-12-28 | Working tree at W01 | `go test -count=1 -v -run TestILNPReplies ./daemon/libnetwork`, no root | Fail, SERVFAIL. Repeated on a clean checkout as R012 | — |
| R005 | 2026-12-28 | C00 | `nix build --impure -f moby-spike.nix`: the `docker_29.moby` recipe of the flake's nixpkgs with `src` set to the pin | Pass: built in 58 seconds | [Build spike](#build-spike-evidence) |
| R006 | 2026-12-28 | Working tree at W02 | `go test -count=1 -v -run TestILNPRecords ./daemon/libnetwork`, no root | Pass. Repeated on a clean checkout as R013 | — |
| R007 | 2026-12-28 | C00 | `BIND_GIT=1 make DOCKER_IMAGE=docker-dev-ilnp test-unit TESTDIRS=./daemon/libnetwork` | Pass: 190 tests, 0 failures | [Baseline](#baseline-evidence) |
| R008 | 2026-12-28 | Working tree at W03 | `BIND_GIT=1 make DOCKER_IMAGE=docker-dev-ilnp test-unit TESTDIRS=./daemon/libnetwork TESTFLAGS='-test.run TestILNPNetworkOption'` | Pass, 19 rows. Repeated on a clean checkout as R011 | — |
| R009 | 2026-12-28 | Working tree at W03, one mutation at a time | The R008 command after each of four changes | Every mutation fails at least one row. Repeated on a clean checkout, with more mutations, as R015 | — |
| R010 | 2026-12-28 | W03 | `go test -count=1 -v -run TestILNPRecords ./daemon/libnetwork`, no root | Pass: DDNS-001 to 010 still pass | — |
| R011 | 2026-12-28 | W03 | `BIND_GIT=1 make DOCKER_IMAGE=docker-dev-ilnp test-unit TESTDIRS=./daemon/libnetwork` | 223 tests, 2 failures: DDNS-042 and its parent test, wanted until M03-T02. DDNS-060 to 078 pass. The 190 baseline tests pass | [Option validation](#option-validation-evidence) |
| R012 | 2026-12-28 | W01 | `go test -count=1 -v -run TestILNPReplies ./daemon/libnetwork`, no root | Fail, SERVFAIL: the failure M00-T03 wants | [Baseline](#baseline-evidence) |
| R013 | 2026-12-28 | W02 | `go test -count=1 -v -run TestILNPRecords ./daemon/libnetwork`, no root | Pass: DDNS-001 to 010 | [Derivation](#derivation-evidence) |
| R014 | 2026-12-28 | W02, one mutation at a time | The R013 command after each of eight changes to `resolver_ilnp.go` | Every mutation fails at least one row | [Derivation](#derivation-evidence) |
| R015 | 2026-12-28 | W03, one mutation at a time | The R008 command after each of ten changes to the validation | Every mutation fails at least one row | [Option validation](#option-validation-evidence) |

Run IDs are given when a run starts, so they are not in time order
where runs overlapped. The IDs missing from this table belong to tasks
that are not yet recorded.

### Baseline evidence

R002, the resolver tests at the pin without root:

```text
--- PASS: TestOversizedDNSReply (0.00s)
--- PASS: TestReplySERVFAIL (0.00s)
--- PASS: TestProxyNXDOMAIN (0.00s)
--- PASS: TestProxyFiltersEDNSOptions (0.00s)
--- PASS: TestInvalidReverseDNS (0.00s)
=== RUN   TestDNSIPQuery
    context_unix.go:94: Failed to enter netns: operation not permitted
--- FAIL: TestDNSIPQuery (0.00s)
=== RUN   TestDNSProxyServFail
panic: test timed out after 10m0s
```

So a run without root names its tests with `-run`, and never uses a
pattern that takes in `TestDNSIPQuery` or `TestDNSProxyServFail`.

R007, the whole `./daemon/libnetwork` unit suite at the pin, in moby's
development container, on a clean checkout:

```text
02a6a8329638181e54b7e3d9afbcd70a99bba381
PASS daemon/libnetwork (coverage: 54.1% of statements)
DONE 190 tests in 38.933s
exit=0
```

This is the number later runs are compared with: 190 tests, none
failing, none skipped.

R012, DDNS-042 at `de75c22c48`, on a clean checkout:

```text
;; opcode: QUERY, status: SERVFAIL, id: 25436
;; flags: qr rd; QUERY: 1, ANSWER: 0, AUTHORITY: 0, ADDITIONAL: 0
- 	rcode:      "SERVFAIL",
+ 	rcode:      "NOERROR",
- 	answer:     []string{},
+ 	answer:     []string{"server. NID 600 10 00144fffff20ee64"},
- 	additional: []string{},
+ 	additional: []string{"server. L64 600 10 20010db811401000"},
--- FAIL: TestILNPReplies/DDNS-042_NID_query_for_a_Docker_name,_no_upstream_configured_and_forwarding_off (0.00s)
```

The test's backend knows the name `server` and its IPv6 address. Today's
resolver does not ask it: an NID query goes to the forwarder, which has
no upstream, and the client gets SERVFAIL.

The main checkout at `~/Downloads/moby` is unchanged by the work:
`git status -sb` printed the same four lines before and after, the
branch line and three untracked paths that are not part of this work.

### Build spike evidence

R005 answers M06-T01: the nixpkgs recipe builds the fork's `master`. The
spike took `docker_29.moby` from the flake's nixpkgs (`23bf3288d87f`),
replaced `src` with the pin and changed nothing else.

```text
moby-spike> Created binary: bundles/dynbinary-daemon/docker-proxy
moby-spike> buildPhase completed in 46 seconds
/nix/store/wr0igp4g8gvblj5jmh7hx3al1vzbmz1w-moby-spike-29.10.1
exit=0
```

The output has what the NixOS Docker module starts and what `dockerd`
calls:

```text
bin/dockerd  bin/dockerd-rootless
libexec/docker/{dockerd,docker-proxy,containerd,containerd-shim-runc-v2,runc,docker-init}
etc/systemd/system/docker.{service,socket}
```

| Point | Finding | Follow-up |
|---|---|---|
| Source hash | `sha256-FKWEe0MdorWZwfFxUZ9XelEMjtAa/kf1+PBfBPi6sj8=` for the pin, from `nix flake prefetch` | Goes into `upstream/pins.json` in M06-T02 |
| Go version | Built with Go 1.27.4, the nixpkgs default. moby's `go.mod` asks for 1.26.8 or later, its `Dockerfile` uses 1.27.5 | None needed. The flake can pin another Go for this one package if a later step shows a difference |
| Version string | `dockerd --version` prints `Docker version 29.10.1, build v29.10.1`: the recipe writes its own version and the docker CLI's revision into the build | M06-T02 sets a version that names the fork commit |
| Check phase | The recipe's check phase runs no tests (`getGoDirs: command not found`, then it carries on) | The tests run in their own derivation, `checks.test-upstream-moby`, M06-T03 |
| `virtualisation.docker.package` | Read, not built. The module wants one package with `bin/dockerd`, the systemd units, a `version`, and the `docker` client on the path. The nixpkgs `docker` derivation takes its `moby` from a `let`, so the patched daemon cannot be passed in by `override` | M07-T03 joins the patched daemon with a client-only `docker_29` and proves it by booting the guest |

### Derivation evidence

R013, the derivation table at `637a21e4e7`, on a clean checkout, without
root:

```text
637a21e4e78c84d98c4d57c552c0893a8abb81e1
--- PASS: TestILNPRecords (0.00s)
    --- PASS: TestILNPRecords/DDNS-001_a_global_unicast_address (0.00s)
    --- PASS: TestILNPRecords/DDNS-002_a_ULA_address_from_Docker's_default_pool (0.00s)
    --- PASS: TestILNPRecords/DDNS-003_an_IPv4_address (0.00s)
    --- PASS: TestILNPRecords/DDNS-004_an_IPv4-mapped_IPv6_address (0.00s)
    --- PASS: TestILNPRecords/DDNS-005_the_zero_netip.Addr (0.00s)
    --- PASS: TestILNPRecords/DDNS-006_low_64_bits_all_ones (0.00s)
    --- PASS: TestILNPRecords/DDNS-007_low_64_bits_one,_the_smallest_Node_Identifier (0.00s)
    --- PASS: TestILNPRecords/DDNS-008_low_64_bits_zero,_the_subnet-router_anycast_address (0.00s)
    --- PASS: TestILNPRecords/DDNS-009_a_link-local_address (0.00s)
    --- PASS: TestILNPRecords/DDNS-010_an_address_with_a_zone (0.00s)
ok  	github.com/moby/moby/v2/daemon/libnetwork	0.007s
```

Each row also passes its address twice to `ilnpValueSets` and expects
each value once. That is the rule DDNS-038 and DDNS-039 rest on.

R014 checks that the rows can fail. Each line is one change to the
code, and the rows that then fail:

| Mutation | Rows that fail |
|---|---|
| Accept an address that is not IPv6 | DDNS-003 |
| Accept an IPv4-mapped address | DDNS-004 |
| Accept a link-local address | DDNS-009 |
| Accept a zero Node Identifier | DDNS-008 |
| Read the Locator from the low half | DDNS-001, 002, 006, 007, 010 |
| Read the Node Identifier little-endian | DDNS-001, 002, 007, 010 |
| Do not deduplicate Node Identifiers | DDNS-001, 002, 006, 007, 010 |
| Do not deduplicate Locators | DDNS-001, 002, 006, 007, 010 |

No single mutation fails DDNS-005. The zero `netip.Addr` is refused
twice, as not IPv6 and as a zero Node Identifier, so one check can go
and the row still passes.

### Option validation evidence

R011, the whole `./daemon/libnetwork` unit suite at `009c638379`, in
moby's development container, on a clean checkout:

```text
PASS daemon/libnetwork.TestILNPNetworkOption/DDNS-060_option_true,_IPv6_on,_one_/64_subnet (0.02s)
PASS daemon/libnetwork.TestILNPNetworkOption/DDNS-061_option_1 (0.01s)
PASS daemon/libnetwork.TestILNPNetworkOption/DDNS-062_option_true,_IPv6_off (0.00s)
PASS daemon/libnetwork.TestILNPNetworkOption/DDNS-063_option_yes,_not_a_Go_bool (0.00s)
PASS daemon/libnetwork.TestILNPNetworkOption/DDNS-064_option_true,_bridge_driver,_scope_Swarm,_on_a_node_that_is_not_in_a_Swarm (0.02s)
PASS daemon/libnetwork.TestILNPNetworkOption/DDNS-065_IPv6_subnet_/64 (0.01s)
PASS daemon/libnetwork.TestILNPNetworkOption/DDNS-066_IPv6_subnet_/63 (0.00s)
PASS daemon/libnetwork.TestILNPNetworkOption/DDNS-067_IPv6_subnet_/65 (0.00s)
PASS daemon/libnetwork.TestILNPNetworkOption/DDNS-068_two_IPv6_subnets,_a_/64_and_an_/80 (0.00s)
PASS daemon/libnetwork.TestILNPNetworkOption/DDNS-069_option_false,_an_/80_subnet (0.05s)
PASS daemon/libnetwork.TestILNPNetworkOption/DDNS-070_option_absent (0.05s)
PASS daemon/libnetwork.TestILNPNetworkOption/DDNS-071_option_true,_IPv4_off (0.04s)
PASS daemon/libnetwork.TestILNPNetworkOption/DDNS-072_option_true,_no_subnet_given,_default_pool_of_/64s (0.02s)
PASS daemon/libnetwork.TestILNPNetworkOption/DDNS-073_option_true,_no_subnet_given,_the_only_default_IPv6_pool_is_one_/80 (0.02s)
PASS daemon/libnetwork.TestILNPNetworkOption/DDNS-074_after_DDNS-073_fails,_a_create_on_the_same_controller_without_the_option (0.02s)
PASS daemon/libnetwork.TestILNPNetworkOption/DDNS-075_a_network_from_a_configuration_network_that_has_option_true,_IPv6_on_and_a_/64 (0.21s)
PASS daemon/libnetwork.TestILNPNetworkOption/DDNS-076_a_configuration_network_with_option_yes (0.03s)
PASS daemon/libnetwork.TestILNPNetworkOption/DDNS-077_a_network_from_a_configuration_network_that_has_option_true_and_an_/80 (0.01s)
PASS daemon/libnetwork.TestILNPNetworkOption/DDNS-078_option_true,_overlay_driver,_whose_data_scope_is_global (0.05s)
FAIL daemon/libnetwork.TestILNPReplies/DDNS-042_NID_query_for_a_Docker_name,_no_upstream_configured_and_forwarding_off (0.00s)
FAIL daemon/libnetwork.TestILNPReplies (0.00s)
DONE 223 tests, 2 failures in 39.659s
```

223 is the baseline's 190, the 20 of `TestILNPNetworkOption`, the 11 of
`TestILNPRecords` and the 2 of `TestILNPReplies`. The two failures are
the DDNS-042 row and its parent, which stay red until M03-T02.

How each row is checked:

- Every row goes through `Controller.NewNetwork` on its own controller,
  in its own network namespace.
- A row that must fail compares the stage with the one the catalogue
  names. The stage is read from the error text, and the error must be
  an invalid-parameter error that names the option.
- "Records published" is checked here as the network's own answer,
  `ilnpEnabled()`. The records themselves are checked in M03 on a real
  sandbox and in M04 with containers.
- DDNS-064 runs on a node that is not in a Swarm, so without stage 2 it
  would fail with "swarm is not active" instead.
- DDNS-074 expects the second network to get the one IPv4 /24 and the
  one IPv6 /80 that the controller has. It can only if the failed
  create gave them back.

R015 checks that the rows can fail. Each line is one change to the
code, and the rows that then fail:

| Mutation | Rows that fail |
|---|---|
| Skip stage 1 | DDNS-076 |
| Skip stage 2 | DDNS-062, 064, 066, 067, 068, 077, 078 |
| Skip stage 3 | DDNS-073, 074 |
| Do not release the pools when create fails | DDNS-074 |
| Accept any option value | DDNS-063, 076 |
| Do not require IPv6 | DDNS-062 |
| Allow a driver with global data scope | DDNS-078 |
| Allow a Swarm scoped network | DDNS-064 |
| Accept a prefix shorter than /64 | DDNS-066 |
| Accept a prefix longer than /64 | DDNS-067, 068, 073, 074, 077 |

Stage 1 is pinned by DDNS-076 alone. Without stage 1, DDNS-063 is still
rejected, by stage 2 with the same message, and the row passes. A
config-only network never reaches stage 2, so DDNS-076 has no second
net.

## Implementation log

| UTC date | Task IDs | Change | Evidence |
|---|---|---|---|
| 2026-12-27 | — | Design written and reviewed. One finding fixed | F001 |
| 2026-12-27 | — | Plan and this record written | — |
| 2026-12-28 | M00-T01, M00-T02, M00-T03 | Decisions recorded. Branch and worktrees made. Baseline taken. DDNS-042 written and seen to fail | R002, R007, R012, F002, F003 |
| 2026-12-28 | M06-T01 | Build spike: the nixpkgs recipe builds the pin | R005 |
| 2026-12-28 | M01-T01 | `ilnpFromAddr` and `ilnpValueSets`, with their table | R013, R014 |
| 2026-12-28 | M02-T01, M02-T02, M02-T03 | The option, its three validation stages, and their table | R011, R015 |

## Registers

Each phase has its tasks and, where it owns cases, their rows. The case
rows are generated from the design's catalogue: the ID, class,
description and expected outcome are the design's words.

### M00 register

[M00 Baseline and decisions](docker-ilnp-dns-implementation-plan.md#m00-baseline-and-decisions)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| M00-T01 | Close the open questions | Complete | — | Decisions Q1 to Q6 below, and the design | All six decided 2026-12-27 |
| M00-T02 | Make the worktree and the baseline | Complete | Branch `libnet-ilnp-dns` at the pin | R002, R007 | Worktrees in the scratchpad, one for edits and a clean one for runs. F002, F003 |
| M00-T03 | Record today's behaviour as a test | Complete | `de75c22c48` | R012 fails with SERVFAIL | The test stays red until M03-T02 |

### M01 register

[M01 Record derivation](docker-ilnp-dns-implementation-plan.md#m01-record-derivation)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| M01-T01 | Derive NID and L64 from addresses | Complete | `637a21e4e7` | R013, R014 | No root needed. The preference constant comes with its first use, in M03 |

| Test ID | Class | Description | Expected test outcome | Task | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| DDNS-001 | Positive | `2001:db8:1140:1000:14:4fff:ff20:ee64` | L64 `2001:0db8:1140:1000`, NID `0014:4fff:ff20:ee64` | M01-T01 | Complete | Pass R013 | [Derivation](#derivation-evidence) |
| DDNS-002 | Positive | A ULA address from Docker's default pool | L64 is the pool's /64, NID the low 64 bits | M01-T01 | Complete | Pass R013 | [Derivation](#derivation-evidence) |
| DDNS-003 | Negative | An IPv4 address | No record | M01-T01 | Complete | Pass R013 | [Derivation](#derivation-evidence) |
| DDNS-004 | Negative | IPv4-mapped `::ffff:192.0.2.1` | No record | M01-T01 | Complete | Pass R013 | [Derivation](#derivation-evidence) |
| DDNS-005 | Negative | The zero `netip.Addr` | No record | M01-T01 | Complete | Pass R013 | [Derivation](#derivation-evidence) |
| DDNS-006 | Boundary | Low 64 bits all ones | NID `ffff:ffff:ffff:ffff`, exact | M01-T01 | Complete | Pass R013 | [Derivation](#derivation-evidence) |
| DDNS-007 | Boundary | Low 64 bits `::1` | NID `0000:0000:0000:0001` | M01-T01 | Complete | Pass R013 | [Derivation](#derivation-evidence) |
| DDNS-008 | Boundary | Low 64 bits zero (subnet-router anycast) | No record | M01-T01 | Complete | Pass R013 | [Derivation](#derivation-evidence) |
| DDNS-009 | Corner | A link-local `fe80::/64` address | No record | M01-T01 | Complete | Pass R013 | [Derivation](#derivation-evidence) |
| DDNS-010 | Corner | An address with a zone, `%eth0` | Zone ignored, records as DDNS-001 | M01-T01 | Complete | Pass R013 | [Derivation](#derivation-evidence) |

### M02 register

[M02 Option and validation](docker-ilnp-dns-implementation-plan.md#m02-option-and-validation)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| M02-T01 | Add the option and stage 1 | Complete | `009c638379` | R011, R015 | Label `netlabel.ILNP`. On Windows the option set to true is rejected |
| M02-T02 | Add stages 2 and 3 to `Controller.NewNetwork` | Complete | `009c638379` | R011, R015 | Stage 2 before the Swarm redirect, stage 3 after the IPAM release is deferred |
| M02-T03 | Test network create | Complete | `009c638379` | R011, R015 | Needs root: `make test-unit` only |

| Test ID | Class | Description | Expected test outcome | Task | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| DDNS-060 | Positive | Option `true`, IPv6 on, one /64 subnet | Created, records published | M02-T03 | Complete | Pass R011 | [Option validation](#option-validation-evidence) |
| DDNS-061 | Positive | Option `1` | As DDNS-060 | M02-T03 | Complete | Pass R011 | [Option validation](#option-validation-evidence) |
| DDNS-062 | Negative | Option `true`, IPv6 off | Create fails at stage 2 | M02-T03 | Complete | Pass R011 | [Option validation](#option-validation-evidence) |
| DDNS-063 | Negative | Option `yes`, not a Go bool | Create fails at stage 1 | M02-T03 | Complete | Pass R011 | [Option validation](#option-validation-evidence) |
| DDNS-064 | Negative | Option `true`, bridge driver, scope Swarm | Create fails at stage 2, before the Swarm redirect and the "swarm is not active" error | M02-T03 | Complete | Pass R011 | [Option validation](#option-validation-evidence) |
| DDNS-065 | Boundary | IPv6 subnet /64 | Created | M02-T03 | Complete | Pass R011 | [Option validation](#option-validation-evidence) |
| DDNS-066 | Boundary | IPv6 subnet /63 | Create fails at stage 2 | M02-T03 | Complete | Pass R011 | [Option validation](#option-validation-evidence) |
| DDNS-067 | Boundary | IPv6 subnet /65 | Create fails at stage 2 | M02-T03 | Complete | Pass R011 | [Option validation](#option-validation-evidence) |
| DDNS-068 | Boundary | Two IPv6 subnets, a /64 and an /80 | Create fails at stage 2 | M02-T03 | Complete | Pass R011 | [Option validation](#option-validation-evidence) |
| DDNS-069 | Corner | Option `false`, a /80 subnet | Created, no records | M02-T03 | Complete | Pass R011 | [Option validation](#option-validation-evidence) |
| DDNS-070 | Corner | Option absent | Created, no records, replies as DDNS-026 | M02-T03 | Complete | Pass R011 | [Option validation](#option-validation-evidence) |
| DDNS-071 | Corner | Option `true`, IPv4 off | Created, records published | M02-T03 | Complete | Pass R011 | [Option validation](#option-validation-evidence) |
| DDNS-072 | Corner | Option `true`, no subnet given, default pool of /64s (`daemon/daemon.go:1825-1834`) | Created: stage 3 passes. Records published | M02-T03 | Complete | Pass R011 | [Option validation](#option-validation-evidence) |
| DDNS-073 | Corner | Option `true`, no subnet given, the only default IPv6 pool is one /80 | Stages 1 and 2 pass. Create fails at stage 3 | M02-T03 | Complete | Pass R011 | [Option validation](#option-validation-evidence) |
| DDNS-074 | Corner | After DDNS-073 fails, a create on the same controller without the option | Created with that /80. The failed create released its IPv4 and IPv6 pools | M02-T03 | Complete | Pass R011 | [Option validation](#option-validation-evidence) |
| DDNS-075 | Positive | A `--config-from` network. Its config-only network has option `true`, IPv6 on and a /64 | Both created, records published | M02-T03 | Complete | Pass R011 | [Option validation](#option-validation-evidence) |
| DDNS-076 | Negative | A config-only network with option `yes` | Create of the config-only network fails at stage 1 | M02-T03 | Complete | Pass R011 | [Option validation](#option-validation-evidence) |
| DDNS-077 | Negative | A `--config-from` network. Its config-only network has option `true` and an /80 | The config-only network is created. The network made from it fails at stage 2 | M02-T03 | Complete | Pass R011 | [Option validation](#option-validation-evidence) |
| DDNS-078 | Negative | Option `true`, overlay driver, whose data scope is global | Create fails at stage 2 | M02-T03 | Complete | Pass R011 | [Option validation](#option-validation-evidence) |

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
| DDNS-042 | Corner | NID query for a Docker name, no upstream configured and forwarding off | Records as DDNS-020, never SERVFAIL | M03-T03 | Complete | Fail R012, wanted until M03-T02 | [Baseline](#baseline-evidence) |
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
| M06-T01 | Find the build | Complete | — | R005 | The nixpkgs `docker_29.moby` recipe with the source replaced. The plain `buildGoModule` fallback is not needed |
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
