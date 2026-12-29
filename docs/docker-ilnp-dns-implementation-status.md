# Docker ILNP DNS implementation status

**23 of 23 tasks complete · 9 of 9 phases complete · 81 of 81 cases verified**

The work is accepted. Every phase is complete, and every target of the
plan's matrix passes on one candidate: moby C02, its patch files, and
ilnp-go `14ba04f`. The moby targets ran on C02 with ilnp-go `920ba2f`:
the [self-review evidence](#self-review-evidence). The ilnp-go targets
ran again on `14ba04f`: the
[second review evidence](#second-review-evidence). C02 follows C01,
which was accepted with ilnp-go `12715f3`: the
[acceptance evidence](#acceptance-evidence).

The six decisions are taken. The resolver
answers NID and L64 queries for the names of a network that has the
option, and gives an empty reply, never SERVFAIL, for the other names
Docker owns. The 69 unit cases pass on a clean checkout, with the
untouched tests of the baseline. The five integration cases pass
with real containers on a daemon built from the branch, moby's
specification has the new rows, and `make validate` passes. The branch is on
the fork as its pull request 4. The series is also
here as patch files, and Nix builds the patched daemon from them.

A NixOS guest on the ILNP kernel runs that daemon: `ilnp-docker-vm`. In
it two containers hold a strict ILNP session, the client finding the
server by its name in Docker's DNS. All 81 cases have a verdict: 79
pass, and the two that are only observed are recorded. The guest runs
on x86_64 Linux and, as an observation, on an Apple silicon Mac.

The moby work is the branch `libnet-ilnp-dns`: four signed-off
commits on the pin, candidate C02. Each commit that changes the daemon
builds and passes its tests on its own, and the 74 moby cases pass on
the tip. On the owner's word of 2026-12-28 the branch was pushed to
the fork, and it is
[pull request 4](https://github.com/randomizedcoder/moby/pull/4) into
the fork's `master`:
[M05-T02](docker-ilnp-dns-implementation-plan.md#m05-fork-pull-request).
Nothing is proposed to `moby/moby`.

A review of pull request 46 found a fault in the guest's kernel step,
which could end the check without a word: F009, closed. The step is
now a command with a table of its own. See the
[review evidence](#review-evidence).

A self review followed: three independent reads, every linter, and a
mutation run of each table. It found no fault in a published record. It
found checks that could pass for the wrong reason, input that was not
checked, and tables that compared less than they seemed to: F010 to
F016, all closed. The catalogue grew from 67 cases to 81. The changes
to moby made candidate C02, so every case ran again: R081 to R094. See
the [self-review evidence](#self-review-evidence).

A second review found that the command which boots a guest passed for
a guest that printed its verdict and then hung: F017, closed. The
command now needs the verdict and a guest that ends by itself, and has
a table of its own. See the
[second review evidence](#second-review-evidence).

The [plan](docker-ilnp-dns-implementation-plan.md) defines the tasks. The design's
[catalogue](docker-ilnp-dns-design.md#test-case-catalogue) defines the
cases. This record holds their state and the evidence.

## Progress

| Inventory | Count |
|---|---:|
| Tasks complete | 23 of 23 |
| Cases asserted / observed only | 79 / 2 |
| Cases observed | 2 of 2 |
| Cases implemented / passed / failed / inconclusive | 81 / 79 / 0 / 0 |
| Cases not run | 0 |
| Open decisions | 0 |
| Open findings | 1 |

### Coverage by test class

| Class | Planned | Implemented | Passed | Failed |
|---|---:|---:|---:|---:|
| Positive | 14 | 14 | 14 | 0 |
| Negative | 24 | 24 | 24 | 0 |
| Boundary | 21 | 21 | 20 | 0 |
| Corner | 22 | 22 | 21 | 0 |
| Total | 81 | 81 | 79 | 0 |

The two observed cases, DDNS-094 (Boundary) and DDNS-096 (Corner), are
counted as planned and can never count as passed.

### Phase progress

| Phase and plan | Tasks complete | Cases passed | State |
|---|---|---|---|
| [M00 Baseline and decisions](docker-ilnp-dns-implementation-plan.md#m00-baseline-and-decisions) | [3/3](#m00-register) | — | Complete |
| [M01 Record derivation](docker-ilnp-dns-implementation-plan.md#m01-record-derivation) | [1/1](#m01-register) | 16/16 | Complete |
| [M02 Option and validation](docker-ilnp-dns-implementation-plan.md#m02-option-and-validation) | [3/3](#m02-register) | 20/20 | Complete |
| [M03 Backend and replies](docker-ilnp-dns-implementation-plan.md#m03-backend-and-replies) | [3/3](#m03-register) | 33/33 | Complete |
| [M04 Spec and integration tests](docker-ilnp-dns-implementation-plan.md#m04-spec-and-integration-tests) | [2/2](#m04-register) | 5/5 | Complete |
| [M05 Fork pull request](docker-ilnp-dns-implementation-plan.md#m05-fork-pull-request) | [2/2](#m05-register) | — | Complete |
| [M06 Pin, patches and Nix build](docker-ilnp-dns-implementation-plan.md#m06-pin-patches-and-nix-build) | [3/3](#m06-register) | — | Complete |
| [M07 Probe, kernel and guest](docker-ilnp-dns-implementation-plan.md#m07-probe-kernel-and-guest) | [3/3](#m07-register) | — | Complete |
| [M08 End to end and acceptance](docker-ilnp-dns-implementation-plan.md#m08-end-to-end-and-acceptance) | [3/3](#m08-register) | 5/7 | Complete |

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
| W04 | `457f86eb77`, a work commit on `libnet-ilnp-dns` | None | — | The same | W03 plus the backend, the handler and both tables. Superseded by W05, which adds a row to DDNS-037. Local only |
| W05 | `156feb753d`, a work commit on `libnet-ilnp-dns`. Its parent `8db762c96e` has the code and the reply table | None | — | The same | W04 with a third row for DDNS-037. Local only |
| W06 | `36088b5718`, a work commit on `libnet-ilnp-dns`. Its parent `d35745801f` has the specification rows | None | — | The same | W05 plus two specification files and the integration test. No daemon code differs from W05. Local only |
| C01 | `a9ce03cfc6`, the tip of `libnet-ilnp-dns`: four commits, `b25e659c05`, `1d0e746829`, `11ff0fa091`, `a9ce03cfc6` | `upstream/patches/moby/0001` to `0004`, the same bytes as `git format-patch` of the tip: R039 | Increment 8 of pull request 46 | The same | The series as shaped for the fork pull request. The same tree as W06. Local only. The work commits W01 to W06 stayed on the local branch `libnet-ilnp-dns-work` until 2026-12-29, when that branch was deleted on the owner's word: W01 to W05 are no longer kept, and W06 has the same tree as C01 |
| C02 | `7004263cb5`, the tip of `libnet-ilnp-dns`: four commits, `a2cc9c526a`, `1560889456`, `451235ff9f`, `7004263cb5` | `upstream/patches/moby/0001` to `0004`, the same bytes as `git format-patch` of the tip: R085 | `920ba2f`. `14ba04f` for the ilnp-go targets, after F017: R116 to R120 | The same | C01 with the changes of the self review, F016, folded into its four commits. Pushed to the fork on 2026-12-28, as the head of its pull request 4. C01's tip was kept as the local branch `libnet-ilnp-dns-c01` until 2026-12-29, when that branch was deleted on the owner's word. C01's four patch files are in this repository at `dc53bbe` |

## Decisions

| ID | Question | Proposal | State | Answer |
|---|---|---|---|---|
| Q1 | Option name | `com.docker.network.ilnp` | Decided 2026-12-27 | `com.docker.network.ilnp` |
| Q2 | Base of the branch: `master`, or on top of `libnet-resolver-metrics` | `master` | Decided 2026-12-27 | `master`, at the pin |
| Q3 | L64 TTL | 600 seconds, as AAAA | Decided 2026-12-27 | 600 seconds |
| Q4 | Empty replies for Docker names on every network, or only on ILNP networks | Every network | Decided 2026-12-27 | Every network |
| Q5 | Git author of the moby commits: the sign-off identity, or the fork's account | The sign-off identity | Decided 2026-12-27 | The sign-off identity, as author and committer |
| Q6 | Sign-off identity for the moby commits | — | Decided 2026-12-27 | Dave Seddon |

The push of the branch and the fork pull request needed a separate
go-ahead at [M05-T02](docker-ilnp-dns-implementation-plan.md#m05-fork-pull-request). The owner chose to be asked then, and for the
ilnp-go phases to carry on from the local branch meanwhile. The owner
gave it on 2026-12-28, after the self review. The
ilnp-go side is one pull request, one commit per increment.

## Unknowns

Facts the design could not establish. Each is settled by a task, and the
answer is recorded here and in the design.

| Unknown | Design reference | Settled by | Result |
|---|---|---|---|
| Which resolver tests run without root | [Tests](docker-ilnp-dns-design.md#tests) | M00-T02 | The five tests of `resolver_test.go` do. The two of `resolver_unix_test.go` need root: `TestDNSIPQuery` fails entering a network namespace, and `TestDNSProxyServFail` then waits on a lock it never gets, until the 10 minute timeout. Runs R001, R002 |
| Whether the nixpkgs Docker recipe builds the fork's `master` | [Nix build and checks](docker-ilnp-dns-design.md#nix-build-and-checks) | M06-T01 | It does, unpatched, in 58 seconds. Run R005, [build spike](#build-spike-evidence) |
| Which kernel options Docker needs beyond the `ilnp-vm` kernel | R5 | M07-T02 | The memory controller, the bridge with netfilter, and most of netfilter's NAT and matches: 14 of the 34 options moby's check requires. Runs R047 and R049, [kernel](#kernel-evidence) |
| Whether a container must turn `tx off` on `eth0`, and whether the host end matters | R3 | M08-T02 | Both containers must. The host end does not matter. Run R057, DDNS-094, [end to end](#end-to-end-evidence) |
| Whether connection tracking drops ILNP packets | R4 | M08-T02 | It does not follow them, and on one network nothing drops them. With `nf_conntrack_checksum` at 1 no packet of the session counts as established. With 0, 11 do. Run R057, DDNS-096, [end to end](#end-to-end-evidence) |
| Whether an outside name's NID reply is relayed unchanged | [What works today](docker-ilnp-dns-design.md#dns-for-outside-names-yes) | M03-T03, DDNS-025 | It is: the answer and the additional L64 record come back with the upstream's TTL and preference. Run R023, [reply](#reply-evidence) |
| Whether ILNP sockets work in a container at all | [What works today](docker-ilnp-dns-design.md#sockets-yes-with-checksum-offload-off) | M08-T01, DDNS-090 | They do, with 4-byte and 12-byte nonces, through `ilnpnet` and through the socket options. Run R057, [end to end](#end-to-end-evidence) |

## Findings

| ID | Found in | Finding | State | Resolution and evidence |
|---|---|---|---|---|
| F001 | Design review | The /64 check sat in `validateConfiguration`, which runs before IPAM allocates a subnet, so a default pool that is not a /64 could not be rejected | Closed | Validation split into three stages. Checking it found the same ordering problem for `--config-from` networks and the Swarm redirect. Design commit `cf07a88`, DDNS-073 to 078 |
| F002 | M00-T02 | The plan's path rule made `docs/…` paths relative to the moby root, so `docs/spec/container-dns.md` named a file that does not exist. The spec is `daemon/libnetwork/docs/spec/container-dns.md` | Closed | Rule corrected in the plan |
| F003 | M00-T02 | The first baseline, R003, ran in the working tree while files were being added to it. The development container mounts that directory, so the run tested a tree that matched no commit | Closed | R003 is void. R007 repeats it on a clean checkout of the pin. Recorded runs now use a clean checkout: rule 6 above, and the plan's rules |
| F004 | M03-T03 | The first mutation run, R021, showed two faults. In the script: two mutations did not compile, and counted as caught, and one changed another line than its label said. In the table: no row could catch a size limit one byte too small, because the DNS library treats a limit under 512 as 512, so at 512 that mutation changes nothing | Closed | DDNS-037 has a third row, at an EDNS buffer of 513, in the design and in the table. The script now refuses a text that is not there exactly once and reports a change that does not compile as invalid. R024 and R025 repeat the run: 23 mutations, each fails a row |
| F005 | M04-T01 | The design said to document the option "beside the other `com.docker.network.*` options". moby has no such list: those options are described in its specifications and in `netlabel/labels.go`, and for users in other repositories | Closed | The option's rows for network create are in `network-common.md` §1, and D6 of the design says so. Design commit of increment 6 |
| F006 | M08-T01 | The server of `ilnp-probe` can end with `ILNPv6 not negotiated` after a complete exchange: in 2 of 15 sessions of R051 and R052. It checks `IPV6_ILNP_INFO` once more after it has echoed the closing frame. The client closes on that echo, and the kernel reports a session only while the socket is established (`net/ipv6/ipv6_sockglue.c`, `sk_state == TCP_ESTABLISHED`), so a FIN that arrives first turns the answer to no. Between two machines the delay hides it. Between two containers on one bridge it shows | Open | The guest's check does not use the server's exit status: it reads the server's `frame=1` line, which is written after a check that cannot race. Not changed: the probe, which the handover lab runs. A fix there would check before the echo of a closing frame, and needs a lab run |
| F007 | M08-T03 | The `docker` kernel variant did not configure for arm64, which the macOS guest needs. arm64's `defconfig` has the bridge and most of netfilter as modules. Kconfig asks about `BRIDGE_NETFILTER`, `NFT_COMPAT` and the `ipvs` match before it asks about what each depends on, so "built in" is not an answer it accepts there, and the nixpkgs configuration script stops on the repeated question | Closed | An arm64-only block sets the dependencies to built in and those three to modules. The x86_64 kernels keep their derivations. The arm64 guest then builds on a Mac's Linux builder and passes its check there: R059. moby's check reports `BRIDGE_NETFILTER` and the `ipvs` match as modules, and the daemon loads what it needs |
| F008 | M08-T03 | In R066 the guest stalled for 21 minutes with RCU stall warnings, between the creation of the networks and the first container. The check passed all the same. The kernel thread was ready to run and got no processor, and the host's 15-minute load average was 347 on 24 processors, from other work | Closed | Put down to the host: R067, the same guest right after with the load at 40, has the same results and no warning, and so have the six guest runs before. Not ruled out by more than that: a stall on a quiet host would need a kernel finding of its own. [Acceptance](#acceptance-evidence) |
| F009 | Review of pull request 46 | The guest's check ran `check-config.sh` in a pipeline under `errexit` and `pipefail`, so a status of 1 from the script ended the check before the "Generally Necessary" section was printed or read. At the pin that status is 1 for a required feature that is missing, for a key limit that is too low, and when the script finds no kernel configuration. So a low limit alone failed the guest, and whatever the cause, the guest stopped without a word. The test that followed, the word `missing` in the section, also passed a section without one kernel option, and any wording it did not know, such as the `nonexistent??` the script prints with status 0 for a controller file it cannot find | Closed | The step is now `ilnp-docker-kernel-check`: it keeps the script's status apart from its output and reads the section line by line. 27 `KCHK` rows, run as the flake check `test-docker-kernel-check`: 22 of them fail against the old step, R070. The guest passes with it on Linux and on a Mac. [Review](#review-evidence) |
| F010 | Self review of pull request 46 | `ilnp-probe -ilnpnet -fallback` decided that a connection was ordinary by asking the socket for its ILNP state. The kernel says "none" for a session too, once the socket has left the established state: F006. So the client could print `ordinary` for a session whose peer had just closed. On that path it also did not compare the address it reached with the one on its command line, as it does for a session | Closed | The fallback dialer says that it ran, through its control hook, and the probe reads that. The address is compared on both paths. PROBE-080 to 091, R095, R097 |
| F011 | Self review of pull request 46 | The probe took `-name` and `-dns` as written. An address, a name in brackets or with a zone, the unspecified address, a multicast address and port 0 all got as far as a lookup. Every refusal had the usage text as its error. With a named server the fallback dialer looked the name up through the search list | Closed | `parse` refuses each, with an error value per reason. With a named server the name is made absolute. PROBE-031 to 047, R095 |
| F012 | Self review of pull request 46 | DDNS-093 passed whatever made the client fail. The check counted the SYN segments at the server and those with a Nonce, printed both and asked nothing of them | Closed | It fails unless a SYN arrived and every SYN carried a Nonce. The design's row says so. R092 |
| F013 | Self review of pull request 46 | The guest's check could run once per boot: it left its networks behind, and after a failure its containers and the `nf_conntrack_checksum` of its last case. A failing case left one line and no evidence. Neither the unit that runs a check nor the command that boots a guest had a time limit, so a guest that hung held its terminal. Both guests had a copy of the unit | Closed | The check removes what it made on any exit, and restores the setting. A failure prints the end of every file of the case. The unit is `nix/vm/self-check.nix` for both guests, with a limit, and the command has one. R092, R093, R098 |
| F014 | Self review of pull request 46 | `ilnp-docker-kernel-check` ended the section at the first blank line, so a verdict after one was not read. A status over 1, from a script that was killed or did not finish, passed if the section so far was good. The script ran as `bash "$@"`, so a name starting with a dash was an option of the shell. Ten of the 27 rows of the table expected only text that the check echoes from the script, so they tested the status and little else | Closed | The section runs to the next heading. A status over 1 fails. `bash --`. 39 rows, each with what stdout and stderr must hold. R089: 26 of 26 changes caught, five of them only by new rows |
| F015 | Self review of pull request 46 | `moby-patched` applied the patch files with the fuzz that `patch` allows by default, so the package could build from a series that `test-upstream-moby` refuses. That check passed if its `-run` pattern matched no test, and ran without the race detector | Closed | `--fuzz=0` for the package. The check names four tests, fails unless each printed its `PASS` line, and runs with `-race`. R091 |
| F016 | Self review of pull request 46 | moby C01. The reply table compared the code, the three sections and TC, and not the flags, the question or the class: a reply without RA, one with AA, and records of the wrong class all passed it, and so did a resolver that never shuffles: R096. No row asked for L64 at the size limit, for an EDNS buffer under 512, or for the values of the option without a network. `ilnpFromAddr` refused link-local addresses only, so a loopback or multicast address gave records. Every reply with additional records was copied and packed to learn whether it fitted | Closed | Candidate C02. 14 new cases, DDNS-011 to 016, 046 to 052 and 079, in the design first. R081 to R087 |
| F017 | Second review of pull request 46 | `ilnp-vm-check` and `ilnp-docker-vm-check` looked for the verdict on the console before they read the status of `timeout`. A guest that printed its PASS line and then hung was stopped at the limit, and the command exited 0. So did one whose runner failed or was killed after the line: R105 | Closed | The decision is `ilnp-guest-check`, `nix/vm/guest-check.sh`: a pass needs the verdict and a runner that ends by itself with status 0 within the limit. 30 rows, the flake check `test-guest-check`. On a real guest that reports and does not end: status 1 after its limit, on QEMU and on vfkit, R119 and R120. R115: 26 of 27 changes caught |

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
| R016 | 2026-12-28 | Working tree at W03 plus the reply table, before the handler | `go test -count=1 -v -run TestILNPReplies ./daemon/libnetwork`, no root | 5 rows pass: DDNS-025, 030, 031, 032, 044, which describe what the resolver already did. The rest fail, as wanted | — |
| R017 | 2026-12-28 | Working tree with the handler | The R016 command with the other tests of `resolver_test.go` | 1 failure: DDNS-033 pinned a reply of 354 bytes and got 444. The row was wrong, not the code: see [Reply](#reply-evidence) | — |
| R018 | 2026-12-28 | Working tree with the sandbox table | `BIND_GIT=1 make DOCKER_IMAGE=docker-dev-ilnp test-unit TESTDIRS=./daemon/libnetwork TESTFLAGS='-test.run TestILNPSandboxResolve'` | Pass, 16 rows. Repeated on a clean checkout as R023 | — |
| R019 | 2026-12-28 | W04 | `go test -count=1 -v -run 'TestILNPReplies\|TestILNPRecords' ./daemon/libnetwork`, no root | Pass, 37 rows. Superseded with W04 | — |
| R020 | 2026-12-28 | W04 | `BIND_GIT=1 make DOCKER_IMAGE=docker-dev-ilnp test-unit TESTDIRS=./daemon/libnetwork` | Pass: 266 tests, 0 failures. Superseded with W04 | — |
| R021 | 2026-12-28 | W04, one mutation at a time | The reply table, or the R018 command, after each of 21 changes | Void in part: F004. Of the 21, 2 did not compile and 1 changed another line than meant. 1 real survivor: a size limit one byte too small | — |
| R022 | 2026-12-28 | W05 | The R019 command | Pass, 38 rows: DDNS-001 to 010 and the 28 reply rows | — |
| R023 | 2026-12-28 | W05 | `BIND_GIT=1 make DOCKER_IMAGE=docker-dev-ilnp test-unit TESTDIRS=./daemon/libnetwork` | Pass: 267 tests, 0 failures, none skipped. DDNS-020 to 045 pass at both layers. DDNS-001 to 010 and 060 to 078 pass again. The 190 baseline tests pass | [Reply](#reply-evidence) |
| R024 | 2026-12-28 | W05, one mutation at a time | The reply table, no root, after each of 18 changes. The R018 command after each of 4 | Every mutation fails at least one row. The script then stopped at a 23rd before changing anything: its text to replace was not unique. Tree clean after | [Reply](#reply-evidence) |
| R025 | 2026-12-28 | W05, one mutation | The R018 command after the 23rd change, restated | The mutation fails 3 rows | [Reply](#reply-evidence) |
| R026 | 2026-12-28 | W05 | `go vet .` and `GOOS=windows go vet .` in `daemon/libnetwork`, and `gofmt -l .` | Pass, and no file to reformat. The Windows backend compiles | — |
| R027 | 2026-12-28 | Working tree at W05 plus the DNS integration table | `BIND_GIT=1 make DOCKER_IMAGE=docker-dev-ilnp test-integration TEST_FILTER=TestILNPDNS` | Pass, 5 rows. Repeated on a clean checkout as R030 | — |
| R028 | 2026-12-28 | Working tree with the API table too | The R027 command with `TEST_FILTER=TestILNP` | 5 DNS rows pass. 6 of the 8 API rows fail: each got the status and the message expected, with the client's `Error response from daemon: ` before it. The test now removes those words | — |
| R029 | 2026-12-28 | Working tree | The R028 command | Pass, 13 rows. Repeated on a clean checkout as R030 | — |
| R030 | 2026-12-28 | W06 | `BIND_GIT=1 make DOCKER_IMAGE=docker-dev-ilnp test-integration TEST_FILTER=TestILNP` | Pass: 15 tests, 0 failures. DDNS-080 to 084, and 8 option cases through the API | [Integration](#integration-evidence) |
| R031 | 2026-12-28 | W06 | `BIND_GIT=1 VALIDATE_ORIGIN_BRANCH=02a6a8329638 make DOCKER_IMAGE=docker-dev-ilnp validate` | Pass: golangci-lint finds 0 issues in each of 5 modules. The import, shell format and vendoring checks pass | [Integration](#integration-evidence) |
| R032 | 2026-12-28 | W06, one mutation at a time | The R030 command after each of 4 changes to the daemon | 3 mutations fail at least one row. The 4th, "every network publishes", did not compile, and the script counted it as caught: the same fault as F004, in a new script | [Integration](#integration-evidence) |
| R033 | 2026-12-28 | W06, one mutation | The R030 command after the 4th change, restated so that it compiles | The mutation fails 3 rows. The script now counts a mutation as caught only if a row fails | [Integration](#integration-evidence) |
| R035 | 2026-12-28 | Working tree of increment 8 | `nix build path:.#checks.x86_64-linux.test-upstream-moby -L` | Fail: the check named the patch files by their path in the flake's source, which the sandbox does not have. The pin's source fetched with the hash expected. The check now copies each patch into the store | — |
| R036 | 2026-12-28 | Working tree of increment 8, patches of C01 | The R035 command | Pass: four patches apply exactly, 38 rows pass | [Nix build](#nix-build-evidence) |
| R037 | 2026-12-28 | Working tree of increment 8, patches of C01 | `nix build path:.#moby-patched --no-link --print-out-paths -L` | Pass. `dockerd --version` prints `29.10.1-ilnp-02a6a8329638` | [Nix build](#nix-build-evidence) |
| R038 | 2026-12-28 | Tree of increment 8, before this record was updated | `nix flake check path:. -L` | Pass: `all checks passed!` on x86_64-linux. Repeated on the tree as committed, R042 | [Nix build](#nix-build-evidence) |
| R039 | 2026-12-28 | C01 | `git format-patch 02a6a8329638..libnet-ilnp-dns` into an empty directory, then `diff -r` with `upstream/patches/moby` | No difference in the four files | [Nix build](#nix-build-evidence) |
| R034 | 2026-12-28 | C01, each of its four commits in turn | For each commit that changes code: `go vet` for Linux and Windows, `gofmt -l`, `make dynbinary`, and the R023 command. At the tip: the R022, R030 and R031 commands | Every step passes. First commit: 210 tests. Tip: 15 integration tests, `validate` clean. Two of the three unit suites came from Go's test cache: see R040, R041 | [Series](#series-evidence) |
| R040 | 2026-12-28 | `1d0e746829`, the second commit of C01 | The R023 command with `TESTFLAGS='-count=1'` | Pass: 267 tests, 0 failures, none skipped | [Series](#series-evidence) |
| R041 | 2026-12-28 | C01 | The R023 command with `TESTFLAGS='-count=1'` | Pass: 267 tests, 0 failures, none skipped. DDNS-001 to 010, 020 to 045 and 060 to 078 | [Series](#series-evidence) |
| R042 | 2026-12-28 | Tree of increment 8 as committed | `nix flake check path:. -L` | Pass: `all checks passed!` on x86_64-linux | [Nix build](#nix-build-evidence) |
| R043 | 2026-12-28 | Working tree of increment 9 | 14 changes to `cmd/ilnp-probe/main_linux.go`, one at a time, each followed by `go test -count=1 -v ./cmd/ilnp-probe` | All 14 caught by a `PROBE` row | [Probe](#probe-evidence) |
| R044 | 2026-12-28 | Working tree of increment 9 | `go test -count=1 -v ./cmd/ilnp-probe` | Pass: 46 `PROBE` rows, and the package's other tests | [Probe](#probe-evidence) |
| R045 | 2026-12-28 | Tree of increment 9, before this record was updated | `nix flake check path:. -L` | Pass: `all checks passed!` on x86_64-linux | [Probe](#probe-evidence) |
| R046 | 2026-12-28 | Working tree of increment 10 | `nix build path:.#ilnp-docker-kernel --no-link --print-out-paths -L` | Pass: the kernel builds. A first attempt was cut off by the session's time limit, not by an error | [Kernel](#kernel-evidence) |
| R047 | 2026-12-28 | The kernel of R046 | moby's `contrib/check-config.sh`, from the pin, on the kernel's configuration file | "Generally Necessary": 34 flags enabled, none missing, none as a module | [Kernel](#kernel-evidence) |
| R048 | 2026-12-28 | Working tree of increment 10, and the tree of increment 9 | `nix eval --raw path:<tree>#<kernel>.outPath` for `ilnp-vm-kernel`, `handover-enabled`, `handover-stock`, `handover-kunit` | The same paths in both trees. `ilnp-vm-kernel` is also the path it had on `main` | [Kernel](#kernel-evidence) |
| R049 | 2026-12-28 | Working tree of increment 11: the kernel of R046, the daemon of R037 | `nix run path:.#ilnp-docker-vm-check` | Pass, exit 0: `check-config.sh` in the guest finds nothing missing, the daemon reports `29.10.1-ilnp-02a6a8329638`, a container from the loaded image runs | [Guest](#guest-evidence) |
| R050 | 2026-12-28 | Working tree of increment 11 | `nix flake check path:. -L` | Pass: `all checks passed!` on x86_64-linux | [Guest](#guest-evidence) |
| R051 | 2026-12-28 | Working tree of increment 12, a script that only prints | `nix run path:.#ilnp-docker-vm-check` | A strict session by name forms with `tx off` in both containers, and times out without. One server of four ended with `ILNPv6 not negotiated` after a complete exchange. The packet counts of this run are void: the capture filter missed segments behind a destination option | [End to end](#end-to-end-evidence) |
| R052 | 2026-12-28 | The same, repeating the connection | `timeout 570 nix run path:.#ilnp-docker-vm-check` | Cut off by the time limit after 11 sessions. All 11 clients succeeded. One server ended with `ILNPv6 not negotiated`: F006 | [End to end](#end-to-end-evidence) |
| R053 | 2026-12-28 | The same, with the server's wait bounded | `timeout 400 nix run path:.#ilnp-docker-vm-check` | Cut off by the time limit before the first case: the guest needed 310 seconds to reach the check, on a host loaded by other work. No verdict | [End to end](#end-to-end-evidence) |
| R054 | 2026-12-28 | Working tree of increment 12 | 8 changes to the fallback code of `cmd/ilnp-probe/main_linux.go`, one at a time, each followed by `go test -count=1 -v ./cmd/ilnp-probe` | 7 caught by a `PROBE` row. 1 did not compile: see R055 | [End to end](#end-to-end-evidence) |
| R055 | 2026-12-28 | Working tree of increment 12 | The change of R054 that did not compile, restated | Caught by PROBE-080 | [End to end](#end-to-end-evidence) |
| R056 | 2026-12-28 | Working tree of increment 12 | `go test -count=1 -v ./cmd/ilnp-probe` | Pass: 60 `PROBE` rows, and the package's other tests | [End to end](#end-to-end-evidence) |
| R057 | 2026-12-28 | Working tree of increment 12: the kernel of R046, the daemon of R037, patches of C01 | `timeout 2400 nix run path:.#ilnp-docker-vm-check` | Pass, exit 0. DDNS-090, 091, 092, 093 and 095 pass. DDNS-094 and 096 observed | [End to end](#end-to-end-evidence) |
| R058 | 2026-12-28 | Tree of increment 12, before this record was updated | `nix flake check path:. -L` | Pass: `all checks passed!` on x86_64-linux | [End to end](#end-to-end-evidence) |
| R059 | 2026-12-28 | Working tree of increment 12, synced to an Apple silicon Mac, macOS 27.3.1 | `nix run path:.#ilnp-docker-vm-check`, over `ssh` | Pass, exit 0, on an arm64 guest under vfkit: the same five cases pass and the two observations agree with R057. 64 seconds of guest time | [End to end](#end-to-end-evidence) |
| R060 | 2026-12-28 | C01 in a clean checkout | `go test -count=1 -v -run '^(TestILNPRecords\|TestILNPReplies)$' .` in `daemon/libnetwork` | Pass: 38 rows, 0 failed, 0 skipped | [Acceptance](#acceptance-evidence) |
| R061 | 2026-12-28 | C01 in a clean checkout | The R023 command with `TESTFLAGS=-count=1` | Pass: 267 tests, 0 failures, none skipped, 73 ILNP rows. DDNS-001 to 010, 020 to 045 and 060 to 078 | [Acceptance](#acceptance-evidence) |
| R062 | 2026-12-28 | C01 in a clean checkout | The R030 command | Pass: 15 tests, 0 failures, none skipped. DDNS-080 to 084, and eight option cases through the API | [Acceptance](#acceptance-evidence) |
| R063 | 2026-12-28 | C01 in a clean checkout | The R031 command | Pass: 5 modules, 0 issues. The checkout is clean afterwards | [Acceptance](#acceptance-evidence) |
| R064 | 2026-12-28 | ilnp-go `12715f3`, unpacked from `git archive`, patches of C01 | `nix build path:.#checks.x86_64-linux.test-upstream-moby --rebuild --keep-failed -L` | The check ran again and passes: four patches apply exactly, 38 rows. Nix exits 1 on the comparison of the two logs, which differ in times and query IDs | [Acceptance](#acceptance-evidence) |
| R065 | 2026-12-28 | ilnp-go `12715f3`, unpacked from `git archive` | `nix flake check path:. -L` | Pass: `all checks passed!` on x86_64-linux | [Acceptance](#acceptance-evidence) |
| R066 | 2026-12-28 | ilnp-go `12715f3`, unpacked from `git archive`: the guest with the daemon of C01's patches | `timeout 2400 nix run path:.#ilnp-docker-vm-check` | Pass, exit 0: DDNS-090 to 093 and 095 pass, DDNS-094 and 096 observed. The guest's processors were starved by the host for 21 minutes, with RCU stall warnings: F008 | [Acceptance](#acceptance-evidence) |
| R067 | 2026-12-28 | The same as R066, with the host's load at 40 and falling | The R066 command | Pass, exit 0, with the same results. No stall warning. 255 seconds of guest time | [Acceptance](#acceptance-evidence) |
| R068 | 2026-12-28 | Tree of increment 13, before this row was written: `12715f3` with documents changed only | `nix flake check path:. -L` | Pass: `all checks passed!` on x86_64-linux | [Acceptance](#acceptance-evidence) |
| R069 | 2026-12-28 | `1630124`: the kernel step of `nix/vm/docker-check.sh`, copied out, with a stand-in for `check-config.sh` that prints a good section and a low limit and ends with 1 | `bash` on that step, with `errexit`, `nounset` and `pipefail` as `writeShellApplication` sets them | Fail, as the review says: status 1 and no output at all. F009 | [Review](#review-evidence) |
| R070 | 2026-12-28 | The step of R069 as a command, under the table of the working tree | `ilnp-docker-kernel-check-test`, with the old step as `ilnp-docker-kernel-check` | Fail: 22 of 27 rows. F009 | [Review](#review-evidence) |
| R071 | 2026-12-28 | Working tree of the review fix | `nix build path:.#checks.x86_64-linux.test-docker-kernel-check -L` | Pass: 27 rows, 0 failed | [Review](#review-evidence) |
| R072 | 2026-12-28 | Working tree of the review fix | 26 changes to `docker-kernel-check.sh`, one at a time, each under the table | Void. All 26 were caught, but one, a call without an argument that goes unnoticed, left `bash` reading a script from the run's own input, and the run stood still until that one process was stopped | [Review](#review-evidence) |
| R073 | 2026-12-28 | The same, after the table's row without an argument got an empty input | The R072 run, under `timeout 300` with its input from `/dev/null` | Pass: 26 of 26 changes caught, the file restored | [Review](#review-evidence) |
| R074 | 2026-12-28 | Working tree of the review fix, with `contrib/check-config.sh` of the pin | `ilnp-docker-kernel-check check-config.sh <kernel configuration>`, three times | As expected. The Docker kernel passes: 34 options, script status 0. The `ilnp-vm` kernel fails with 14 options named. The kernel of this machine, 7.3.5, fails with 10 named | [Review](#review-evidence) |
| R075 | 2026-12-28 | Working tree of the review fix: the kernel of R046, the daemon of R037, patches of C01 | `timeout 2400 nix run path:.#ilnp-docker-vm-check` | Pass, exit 0: the kernel check accepts 34 options, DDNS-090 to 093 and 095 pass, DDNS-094 and 096 observed as before. 309 seconds of guest time, no stall warning | [Review](#review-evidence) |
| R076 | 2026-12-28 | Working tree of the review fix, synced to the Mac of R059 | `nix build path:.#checks.aarch64-darwin.test-docker-kernel-check`, then `nix run path:.#ilnp-docker-vm-check`, over `ssh` | Pass. The table's check builds on macOS. The arm64 guest exits 0 with the same results as R075, in 64 seconds | [Review](#review-evidence) |
| R077 | 2026-12-28 | Working tree of the review fix, before this record was updated | `nix flake check path:. -L` | Pass: `all checks passed!` on x86_64-linux, 26 checks | [Review](#review-evidence) |
| R078 | 2026-12-28 | ilnp-go `9586a06`, the commit with the review fix, unpacked from `git archive`: the guest with the daemon of C01's patches | `timeout 2400 nix run path:.#ilnp-docker-vm-check` | Pass, exit 0: the kernel check accepts 34 options, DDNS-090 to 093 and 095 pass, DDNS-094 and 096 observed as before. 164 seconds of guest time, no stall warning | [Review](#review-evidence) |
| R079 | 2026-12-28 | ilnp-go `9586a06`, unpacked from `git archive` | `nix flake check path:. -L` | Pass: `all checks passed!` on x86_64-linux, 26 checks | [Review](#review-evidence) |
| R080 | 2026-12-28 | Working tree of the self-review fixes | `mut-probe-review.sh`: 25 changes to `cmd/ilnp-probe/main_linux.go`, one at a time, each under `go test ./cmd/ilnp-probe` | 22 caught by `PROBE` rows. One survived, "every connection counts as ordinary". One did not compile and one was caught by a row of `TestParse`, which has no `PROBE` name: both are faults of the script, fixed before R088 | [Self review](#self-review-evidence) |
| R081 | 2026-12-28 | moby C02, a clean checkout | `BIND_GIT=1 make DOCKER_IMAGE=docker-dev-ilnp test-unit TESTDIRS=./daemon/libnetwork TESTFLAGS=-count=1` | Pass, exit 0: 299 tests, no failure, none skipped. 103 ILNP rows, DDNS-001 to 016, 020 to 052 and 060 to 079 | [Self review](#self-review-evidence) |
| R082 | 2026-12-28 | moby C02, the same checkout | `BIND_GIT=1 make DOCKER_IMAGE=docker-dev-ilnp test-integration TEST_FILTER=TestILNP` | Pass, exit 0: 15 tests, no failure, none skipped. DDNS-080 to 084, and eight option cases through the API | [Self review](#self-review-evidence) |
| R083 | 2026-12-28 | moby C02, the same checkout | `BIND_GIT=1 VALIDATE_ORIGIN_BRANCH=02a6a8329638 make DOCKER_IMAGE=docker-dev-ilnp validate` | Pass, exit 0: `0 issues.` for each of the five modules. The checkout is clean after the three runs | [Self review](#self-review-evidence) |
| R084 | 2026-12-28 | moby `a2cc9c526a` and `1560889456`, the two commits of C02 that change daemon code, each checked out alone | `gofmt -l`, `go vet` for Linux and for Windows, `make dynbinary`, and the command of R081 | Pass: every step exits 0 on both. 225 tests on the first, 299 on the second | [Self review](#self-review-evidence) |
| R085 | 2026-12-28 | moby C02 and the working tree of the self-review fixes | `git format-patch 02a6a8329638..libnet-ilnp-dns` into an empty directory, then `diff -r` with `upstream/patches/moby` | No difference in the four files. They are the files of `920ba2f` | [Self review](#self-review-evidence) |
| R086 | 2026-12-28 | moby C02, a clean checkout | `mut-moby-review.sh`: 27 changes to `resolver_ilnp.go` and `resolver.go`, one at a time, each under `go test -run '^TestILNP(Records\|Replies\|ReplyOrder)$'` | 24 caught. Three survive, and none of the three changes a reply. The checkout is clean after it | [Self review](#self-review-evidence) |
| R087 | 2026-12-28 | moby C02, a clean checkout, and the same with the reply copied for every query as in C01 | `go test -run '^$' -bench BenchmarkILNPReplies -benchtime 2s -count 3 ./daemon/libnetwork` | NID or L64 with one address: 65 allocations per query, 69 with the copy. NID with ten addresses: 162, 175 with the copy. AAAA 49 and L32 40, the same in both | [Self review](#self-review-evidence) |
| R088 | 2026-12-28 | ilnp-go `920ba2f`, unpacked from `git archive` | `mut-probe-review.sh`, as R080 | No verdict: 23 caught, and two changes did not compile, by a fault in two lines of the script. R095 repeats it | [Self review](#self-review-evidence) |
| R089 | 2026-12-28 | ilnp-go `920ba2f`, unpacked from `git archive` | `mut-kcheck-review.sh`: 26 changes to `nix/vm/docker-kernel-check.sh`, one at a time, each under the table | The unchanged script passes its 39 rows. All 26 changes are caught | [Self review](#self-review-evidence) |
| R090 | 2026-12-28 | ilnp-go `920ba2f`, a clean worktree | `go vet ./...`, `staticcheck -checks all ./cmd/ilnp-probe/...`, `golangci-lint run ./...`, `go test -race -count=20 ./cmd/ilnp-probe`, `govulncheck ./...`, and the probe's coverage | The first four pass with nothing reported. govulncheck reports GO-2026-7038 in `encoding/json` of Go 1.27.4, reached from `cmd/ilnp-trace`, which this work does not change. Coverage 67.5% of the package, 100% of the parsing | [Self review](#self-review-evidence) |
| R091 | 2026-12-28 | ilnp-go `920ba2f`, unpacked from `git archive` | `nix flake check path:. -L` | Pass: `all checks passed!` on x86_64-linux, 26 checks. `test-upstream-moby` applies the four patches exactly and runs four tests, 68 rows, under the race detector. `test-docker-kernel-check`: 39 rows, 0 failed | [Self review](#self-review-evidence) |
| R092 | 2026-12-28 | ilnp-go `920ba2f`, unpacked from `git archive`: the guest with the daemon of C02's patches | `timeout 5400 nix run path:.#ilnp-docker-vm-check` | Pass, exit 0: the kernel check accepts 34 options, DDNS-090 to 093 and 095 pass, DDNS-094 and 096 observed as before. In DDNS-093 seven of seven SYN segments carried a Nonce. 142 seconds of guest time, no stall warning | [Self review](#self-review-evidence) |
| R093 | 2026-12-28 | ilnp-go `920ba2f`, unpacked from `git archive` | `timeout 2700 nix run path:.#ilnp-vm-check` | Pass, exit 0: 28 socket cases, and the namespace runs with 4-byte and 12-byte nonces. 48 seconds of guest time. This guest now shares its check unit with the Docker guest | [Self review](#self-review-evidence) |
| R094 | 2026-12-28 | ilnp-go `920ba2f`, synced to the Mac of R059 | `nix build path:.#checks.aarch64-darwin.test-docker-kernel-check`, then `nix run path:.#ilnp-docker-vm-check` and `nix run path:.#ilnp-vm-check`, over `ssh` | Pass. The table's check builds on macOS. The arm64 Docker guest exits 0 with the results of R092, in 64 seconds of guest time. The arm64 `ilnp-vm` guest exits 0 with 28 socket cases, in 14 seconds. The command's time limit works there too | [Self review](#self-review-evidence) |
| R095 | 2026-12-28 | ilnp-go `920ba2f`, unpacked from `git archive` | `mut-probe-review.sh`, with its two lines corrected | The unchanged probe passes its 86 rows. 24 of 25 changes are caught. "Every connection counts as ordinary" survives: it needs a kernel with ILNP, and R097 catches it | [Self review](#self-review-evidence) |
| R096 | 2026-12-28 | moby C01, a clean checkout, with C01's own tables | Five of the changes of R086: both record classes, the two header flags, and the shuffle | All five pass C01's 38 rows. C02's tables catch each of them: R086 | [Self review](#self-review-evidence) |
| R097 | 2026-12-28 | ilnp-go `920ba2f`, unpacked from `git archive`, with the change that survived R095 made to the probe | `timeout 3600 nix run path:.#ilnp-docker-vm-check` | Fail, exit 1, as it should: `DDNS-090-ilnpnet: the client ended with status 0 and said 'ordinary …'`. The guest catches the change that no table on a kernel without ILNP can. The failure prints the end of each file of the case | [Self review](#self-review-evidence) |
| R098 | 2026-12-28 | ilnp-go `920ba2f`, unpacked from `git archive`, with the check's unit changed to run the check twice | `timeout 3600 nix run path:.#ilnp-docker-vm-check` | Pass, exit 0: `ilnp-docker-check: PASS` twice in one boot, at 163 and at 305 seconds of guest time | [Self review](#self-review-evidence) |
| R099 | 2026-12-28 | Working tree of the self-review fixes | `mut-kcheck-review.sh`, as R089 | All 26 changes caught | [Self review](#self-review-evidence) |
| R100 | 2026-12-28 | Working tree of the self-review fixes, with the daemon of C02's patches | `timeout 5400 nix run path:.#ilnp-docker-vm-check` | Pass, exit 0, with the results of R092. 163 seconds of guest time | [Self review](#self-review-evidence) |
| R101 | 2026-12-28 | Working tree of the self-review fixes, with a limit of 10 minutes on the check's unit | `nix run path:.#ilnp-vm-check` | Pass, exit 0, but 389 seconds of guest time and 12 minutes 36 seconds in all, on a host busy with other work. The limits were widened after it: 30 and 60 minutes in the guests, 45 and 90 for the commands | [Self review](#self-review-evidence) |
| R102 | 2026-12-28 | Working tree of the self-review fixes, as committed in `920ba2f` | `nix flake check path:. -L` | Pass: `all checks passed!` on x86_64-linux, 26 checks | [Self review](#self-review-evidence) |
| R103 | 2026-12-28 | Working tree of the self review's status record, as committed in `63e5d37` | `nix flake check path:. -L` | Pass: `all checks passed!` on x86_64-linux | [Self review](#self-review-evidence) |
| R104 | 2026-12-28 | Working tree of the record of M05-T02, as committed in `55d1f20` | `nix flake check path:. -L` | Pass: `all checks passed!` on x86_64-linux | — |
| R105 | 2026-12-28 | Working tree of the fix for F017: the 30 rows of `guest-check-test.sh` against the logic of `55d1f20`, copied into a script that takes its three values as arguments | The table, outside the build sandbox | 22 of 30 rows fail. For seven that report a pass and end badly the old logic exits 0: GCHK-020, 022 to 025, 027, 042 | [Second review](#second-review-evidence) |
| R106 | 2026-12-28 | Working tree of the fix for F017 | The same rows against `nix/vm/guest-check.sh`, outside the build sandbox | Pass: 30 rows, 0 failed. GCHK-035 failed first, against the script without `--` before the limit, and passes with it | [Second review](#second-review-evidence) |
| R107 | 2026-12-28 | Working tree of the fix for F017, with the table at 27 rows | `nix build path:.#checks.x86_64-linux.test-guest-check` | The first build failed: shellcheck SC2016 for a stand-in in single quotes. Written with double quotes, no rule turned off. Then pass: 27 rows, 0 failed | [Second review](#second-review-evidence) |
| R108 | 2026-12-28 | Working tree of the fix for F017 | `ilnp-vm-check` | Pass, exit 0, 48 seconds in all: the runner of a healthy guest ends with status 0 on QEMU | [Second review](#second-review-evidence) |
| R109 | 2026-12-28 | Working tree of the fix for F017 | `ilnp-guest-check ilnp-vm-check 'Linux version' 40s` and the runner of `ilnp-vm`, a guest that prints that text and does not end | Status 1 after 40 seconds: `the guest reported 'Linux version', and had to be stopped: no end within 40s`. No QEMU left | [Second review](#second-review-evidence) |
| R110 | 2026-12-28 | Working tree of the fix for F017, synced to the Mac of R059, with the table at 27 rows | `nix build path:.#checks.aarch64-darwin.test-guest-check`, `nix run path:.#ilnp-vm-check`, `nix run path:.#ilnp-docker-vm-check`, over `ssh` | Pass: 27 rows, 0 failed. Both guests exit 0, in 21 and 73 seconds in all: the runner ends with status 0 on vfkit under `script(1)` too | [Second review](#second-review-evidence) |
| R111 | 2026-12-28 | Working tree of the fix for F017 | `ilnp-docker-vm-check` | Pass, exit 0, with the results of R092. 136 seconds in all | [Second review](#second-review-evidence) |
| R112 | 2026-12-28 | Working tree of the fix for F017, on the Mac of R059 | The command of R109 under `script(1)`. The vfkit console does not print that text | Status 1 after 40 seconds: `the guest did not report 'Linux version', and had to be stopped: no end within 40s`. No guest of the run left | [Second review](#second-review-evidence) |
| R113 | 2026-12-28 | Working tree of the fix for F017, on the Mac of R059 | The same with `root@ilnp-vm`, which that console prints | Status 1 after 40 seconds: `the guest reported 'root@ilnp-vm', and had to be stopped: no end within 40s`. No guest of the run left | [Second review](#second-review-evidence) |
| R114 | 2026-12-28 | Working tree of the fix for F017, with the table at 29 rows | `mut-gcheck.sh`: 26 changes to `guest-check.sh`, one at a time, each under the table | 25 caught. One survives: without `--foreground`, which only a terminal shows. A first start was stopped after six changes, when "the verdict may be an option of grep" survived: grep read `-check: PASS` as options that happen to find the text. GCHK-006 now uses `--check: PASS` | [Second review](#second-review-evidence) |
| R115 | 2026-12-28 | ilnp-go `14ba04f`, unpacked from `git archive` | `mut-gcheck.sh`: 27 changes to `guest-check.sh`, one at a time, each under the table | 26 caught. One survives: without `--foreground`, which only a terminal shows | [Second review](#second-review-evidence) |
| R116 | 2026-12-28 | ilnp-go `14ba04f`, unpacked from `git archive` | `nix flake check path:. -L` | Pass: `all checks passed!` on x86_64-linux, 27 checks. `test-guest-check`: 30 rows, 0 failed. `test-docker-kernel-check`: 39 rows, 0 failed | [Second review](#second-review-evidence) |
| R117 | 2026-12-28 | ilnp-go `14ba04f`, unpacked from `git archive`: the guest with the daemon of C02's patches | `timeout 5400 nix run path:.#ilnp-docker-vm-check` | Pass, exit 0: the kernel check accepts 34 options, DDNS-090 to 093 and 095 pass, DDNS-094 and 096 observed as before. In DDNS-093 seven of seven SYN segments carried a Nonce. 445 seconds of guest time on a host with a load average over 25, no stall warning | [Second review](#second-review-evidence) |
| R118 | 2026-12-28 | ilnp-go `14ba04f`, unpacked from `git archive` | `timeout 2700 nix run path:.#ilnp-vm-check` | Pass, exit 0: 28 socket cases, and the namespace runs with 4-byte and 12-byte nonces. 46 seconds of guest time | [Second review](#second-review-evidence) |
| R119 | 2026-12-28 | ilnp-go `14ba04f`, unpacked from `git archive` | The command of R109, with the `ilnp-guest-check` and the runner that this tree builds | Status 1 after 40 seconds, with the line of R109. No QEMU left | [Second review](#second-review-evidence) |
| R120 | 2026-12-28 | ilnp-go `14ba04f`, synced to the Mac of R059 | `nix build` of `test-guest-check` and `test-docker-kernel-check` for aarch64-darwin, `nix run path:.#ilnp-docker-vm-check`, `nix run path:.#ilnp-vm-check`, and the command of R113, over `ssh` | Pass: 30 rows and 39 rows, 0 failed. The arm64 Docker guest exits 0 with the results of R117, in 64 seconds of guest time. The arm64 `ilnp-vm` guest exits 0 in 13. The guest that does not end: status 1 after 40 seconds, with the line of R113 | [Second review](#second-review-evidence) |

Run IDs are given when a run starts, so they are not in time order
where runs overlapped.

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

### Reply evidence

R023, the whole `./daemon/libnetwork` unit suite at `156feb753d`, in
moby's development container, on a clean checkout:

```text
PASS daemon/libnetwork.TestILNPReplies/DDNS-020_NID_query (0.00s)
PASS daemon/libnetwork.TestILNPReplies/DDNS-025_NID_query,_name_not_Docker's,_upstream_answers_NID_with_L64_additional (0.00s)
PASS daemon/libnetwork.TestILNPReplies/DDNS-037_a_reply_that_is_exactly_512_bytes (0.00s)
PASS daemon/libnetwork.TestILNPReplies/DDNS-037_a_reply_that_would_be_one_byte_longer_than_512_bytes (0.00s)
PASS daemon/libnetwork.TestILNPReplies/DDNS-037_a_reply_that_is_exactly_an_EDNS_buffer_of_513_bytes (0.00s)
PASS daemon/libnetwork.TestILNPReplies/DDNS-042_NID_query_for_a_Docker_name,_no_upstream_configured_and_forwarding_off (0.00s)
PASS daemon/libnetwork.TestILNPReplies (0.01s)
PASS daemon/libnetwork.TestILNPSandboxResolve/DDNS-040_name_on_two_of_the_client's_networks,_the_first_with_the_option (0.18s)
PASS daemon/libnetwork.TestILNPSandboxResolve/DDNS-041_as_DDNS-040,_the_first_network_without_the_option (0.19s)
PASS daemon/libnetwork.TestILNPSandboxResolve (3.09s)
DONE 267 tests in 41.353s
```

The run has no failure and no skipped test. 267 is the baseline's 190,
the 11 of `TestILNPRecords`, the 20 of `TestILNPNetworkOption`, the 29
of `TestILNPReplies` and the 17 of `TestILNPSandboxResolve`. DDNS-042,
red since M00-T03, passes. The excerpt shows 10 of the 46 lines of the
two new tests.

The cases run at two layers:

| Layer | Test | Rows | Needs root | What it uses |
|---|---|---:|---|---|
| Replies | `TestILNPReplies` | 28 | No | The resolver, a backend with fixed networks, and an upstream server on the loopback that counts its queries |
| Backend | `TestILNPSandboxResolve` | 16 | Yes | A controller, four bridge networks, nine containers' endpoints, and a client sandbox per row |

How the reply rows are checked:

- Every row compares the whole reply: the response code, both record
  sections, the TC flag and the number of queries the upstream got.
  Records are compared as a set, since the resolver shuffles them.
- The rows with many records compare a count per type, TTL and
  preference, and check that no record repeats and that each belongs to
  the name. The boundary rows also pin the size of the packed reply.
- DDNS-037 is three rows. Two names with 21 addresses differ by one
  letter, so the full reply is 512 bytes for one and 513 for the other.
  The third row asks for the longer name with an EDNS buffer of 513.
- DDNS-033 pins 444 bytes: once the additional records are left out,
  the 15 answers fit with their names written in full, and the DNS
  library then sends them uncompressed.
- DDNS-043 expects the records of DDNS-020 under the name as the client
  spelt it, `SeRvEr.`
- DDNS-044 sets `ndots`. The query is still forwarded: that rule covers
  A and AAAA only (`resolver.go:484-485`).
- DDNS-045 gives the backend three addresses: one good, one link-local
  and one with a zero Node Identifier.

How the backend rows are checked:

- A row names the client's networks and their priorities. The sandbox
  searches them from the highest priority down.
- DDNS-040 is three rows: the second network without the option, both
  with it, and both with it and the priorities swapped. The last two
  expect different addresses, so the order decides and nothing else.
- DDNS-029 uses a network without IPv6. A network with the option
  always has IPv6, so the reply table covers that half with its fake
  backend.
- The rows named DDNS-030 expect "not found", which is what makes the
  resolver forward.

R024 and R025 check that the rows can fail. Each line is one change to
the code, and the cases that then fail:

| Mutation | Table | Cases that fail |
|---|---|---|
| Forward the four ILNP types | Replies | DDNS-020 to 024, 026 to 029, 033 to 043, 045 |
| Forward L32 and LP | Replies | DDNS-027, 028 |
| Forward a Docker name that has no records | Replies | DDNS-026, 029, 041 |
| Answer L32 as NID | Replies | DDNS-027 |
| Answer LP as L64 | Replies | DDNS-028 |
| Answer NID with L64 records | Replies | DDNS-020, 022 to 024, 033 to 038, 040, 042, 043, 045 |
| No additional records in an NID reply | Replies | DDNS-020, 022 to 024, 035 to 038, 040, 042, 043, 045 |
| No additional records in an L64 reply | Replies | DDNS-021, 039 |
| Keep the additional records that do not fit | Replies | DDNS-033, 037 |
| Always drop the additional records | Replies | DDNS-020 to 024, 035 to 040, 042, 043, 045 |
| Drop the additional records only if none fits | Replies | DDNS-033 |
| Size limit one byte too large | Replies | DDNS-037 |
| Size limit one byte too small | Replies | DDNS-037 |
| Ignore the EDNS buffer size | Replies | DDNS-035, 037 |
| Limit TCP to 512 bytes | Replies | DDNS-036 |
| Preference 11 | Replies | DDNS-020 to 024, 033 to 040, 042, 043, 045 |
| NID TTL one second longer | Replies | DDNS-020 to 024, 033 to 040, 042, 043, 045 |
| L64 TTL one second longer | Replies | DDNS-020 to 024, 035 to 040, 042, 043, 045 |
| Ignore the option | Backend | DDNS-026, 041 |
| Forward a name whose network lacks the option | Backend | DDNS-026, 029, 041 |
| Look up the IPv4 addresses | Backend | DDNS-020, 023, 024, 038, 040, 043 |
| Report the first network, not the one with the name | Backend | DDNS-023, 026 |
| Search only the first network for the name | Backend | DDNS-023, 026, 029 |

No mutation removes the shuffle: the tables compare sets, so they
cannot see the order. DDNS-025, 030, 031, 032 and 044 fail under no
mutation, and should not: they describe what the resolver did before
this change, and it must go on doing it. R016 ran the table before the
handler existed, in the working tree, and those five rows were the ones
that passed.

### Integration evidence

R030, moby's integration suite filtered to the ILNP tests, at
`36088b5718`, in the development container, on a clean checkout. The
suite starts a daemon built from that commit and runs busybox
containers on it:

```text
PASS amd64.integration.networking.TestILNPDNS/DDNS-080_a_container_queries_NID_and_L64_for_another_on_an_ILNP_network (7.40s)
PASS amd64.integration.networking.TestILNPDNS/DDNS-081_the_same_on_a_network_without_the_option (7.33s)
PASS amd64.integration.networking.TestILNPDNS/DDNS-082_an_internal,_IPv6-only_ILNP_network (7.13s)
PASS amd64.integration.networking.TestILNPDNS/DDNS-083_the_named_container_is_stopped,_then_started_with_a_new_address (14.23s)
PASS amd64.integration.networking.TestILNPDNS/DDNS-084_an_ILNP_network_with_no_subnet_given,_then_the_daemon_is_restarted (8.91s)
PASS amd64.integration.networking.TestILNPDNS (45.97s)
PASS amd64.integration.networking.TestILNPNetworkCreate/DDNS-060_option_true,_IPv6_on,_one_/64_subnet (0.25s)
PASS amd64.integration.networking.TestILNPNetworkCreate/DDNS-062_option_true,_IPv6_off (0.00s)
PASS amd64.integration.networking.TestILNPNetworkCreate/DDNS-063_option_yes,_not_a_Go_bool (0.00s)
PASS amd64.integration.networking.TestILNPNetworkCreate/DDNS-064_option_true,_bridge_driver,_scope_Swarm,_on_a_node_that_is_not_in_a_Swarm (0.00s)
PASS amd64.integration.networking.TestILNPNetworkCreate/DDNS-067_IPv6_subnet_/65 (0.00s)
PASS amd64.integration.networking.TestILNPNetworkCreate/DDNS-069_option_false,_an_/80_subnet (0.24s)
PASS amd64.integration.networking.TestILNPNetworkCreate/DDNS-073_option_true,_no_subnet_given,_the_only_default_IPv6_pool_is_one_/80 (0.83s)
PASS amd64.integration.networking.TestILNPNetworkCreate/DDNS-074_after_DDNS-073_fails,_a_create_on_the_same_daemon_without_the_option (0.23s)
PASS amd64.integration.networking.TestILNPNetworkCreate (2.52s)
DONE 15 tests in 50.176s
```

How the DNS rows are checked:

- Each row has a network of its own, a container named `server` and a
  client container. The client asks the embedded DNS server for the
  server's NID, L64 and AAAA records.
- The `nslookup` of the busybox image knows no ILNP record type. The
  test packs the query itself and sends the bytes with
  `nc -u 127.0.0.11 53`, and `od` prints the reply for the test to
  parse.
- A row's expected replies are fixed text. The test replaces what the
  server's address must give, its low 64 bits, its high 64 bits and the
  address, with `<nid>`, `<l64>` and `<addr>`. Any other value stays as
  it is, and the comparison fails. The address is read from
  `docker inspect`, not from DNS.
- The daemon forwards to a DNS server that the test starts on the
  loopback address, which answers NXDOMAIN to everything. So no query
  leaves the machine, and a forwarded query has a known reply.
- DDNS-083 stops the server and expects NXDOMAIN: the name is no
  container's then, so the query is forwarded. It gives the server's old
  address to another container before the start, so the server must get
  a new one, and the row checks that it did.
- DDNS-084 restarts the daemon and compares the network's IPv6 subnet
  before and after.

The API rows, `TestILNPNetworkCreate`, send `POST /networks/create`
through the client. A refused request must be an invalid-parameter
error, which is HTTP 400, with the daemon's exact message, and the
network must not exist afterwards. DDNS-073 and DDNS-074 restart the
daemon with one IPv6 default pool of a single /80.

R032 and R033 check that the rows can fail. Each line is one change to
the daemon's code, and the cases that then fail:

| Mutation | DNS rows that fail | API rows that fail |
|---|---|---|
| No network publishes ILNP records | DDNS-080, 082, 083, 084 | DDNS-073, 074 |
| Every network publishes ILNP records | DDNS-081 | DDNS-069, 074 |
| Forward the four ILNP types | DDNS-080 to 084 | — |
| Do not release the pools when create fails | — | DDNS-074 |

R031 is moby's `make validate` at the same commit, with the pin as the
base to compare with:

```text
Congratulations!  Packages in "./pkg/..." are safely isolated from internal code.
Congratulations!  No new tests were added to integration-cli.
0 issues.
Congratulations! The shell scripts are properly formatted.
PASS: Vendoring has been performed correctly!
```

`0 issues.` is golangci-lint, which prints it once for each of the
five modules it checks. The branch adds no lint exclusion.

What the specification says and what backs it:

| Specification rows | Backed by |
|---|---|
| `container-dns.md` §2: the records, the additional section, the shared alias | DDNS-020, 021, 038, 039 in the unit tables. DDNS-080 with containers |
| §2: never forwarded for a name with records, empty replies | DDNS-026 to 029, 042. DDNS-081, 082 with containers |
| §2: forwarded for a name without records, `ndots` or not | DDNS-030, 044. DDNS-083 while the server is stopped |
| §2: the first network decides | DDNS-040, 041 on a real sandbox |
| §2: size, TTL and preference | DDNS-033 to 037. TTL and preference in every row with records |
| `network-common.md` §1: the requests that make an ILNP network and the ones refused | The API rows above |
| `container-dns.md` §5: Windows | Nothing was run on Windows. The row says what the code does: `GOOS=windows go vet` passes, R026 |

### Series evidence

The seven work commits became four, in the order the plan gives. The
tree at the tip is the same, byte for byte, as at W06:
`git diff 36088b5718 a9ce03cfc6` prints nothing.

```text
b25e659c05 libnetwork: add the com.docker.network.ilnp network option
           Signed-off-by: Dave Seddon
1d0e746829 libnetwork: answer NID and L64 queries in the embedded DNS
           Signed-off-by: Dave Seddon
11ff0fa091 libnetwork: specify ILNP records in the embedded DNS
           Signed-off-by: Dave Seddon
a9ce03cfc6 integration/networking: test ILNP records in the embedded DNS
           Signed-off-by: Dave Seddon
```

Each commit has the sign-off identity as author and as committer, one
`Signed-off-by` trailer, no other trailer, and no reference to an issue
or a pull request.

R034 checks each commit on its own, in a clean checkout, oldest first.
"Documents only" is a commit that changes no file but Markdown:

```text
== b25e659c05 libnetwork: add the com.docker.network.ilnp network option
vet linux: pass
vet windows: pass
gofmt: []
daemon build: pass
unit suite: pass
  DONE 210 tests in 38.717s, ILNP rows passed: 19
== 1d0e746829 libnetwork: answer NID and L64 queries in the embedded DNS
vet linux: pass
vet windows: pass
gofmt: []
daemon build: pass
unit suite: pass
  DONE 267 tests in 0.048s, ILNP rows passed: 73
== 11ff0fa091 libnetwork: specify ILNP records in the embedded DNS
documents only: nothing to build or run
== a9ce03cfc6 integration/networking: test ILNP records in the embedded DNS
vet linux: pass
vet windows: pass
gofmt: []
daemon build: pass
unit suite: pass
  DONE 267 tests in 0.055s, ILNP rows passed: 73
== at the tip a9ce03cfc6
no-root tables: pass
  38 rows passed
integration: pass
  DONE 15 tests in 87.547s
validate: pass
  5 modules with 0 issues
tree clean
```

- The first commit alone passes 210 tests: the baseline's 190 and the
  20 of `TestILNPNetworkOption`.
- The two suites that R034 reports in 0.05 seconds did not run. Go had
  the result of the same files in its cache, from an earlier run. R040
  and R041
  run them again with `-count=1`:

```text
1d0e746829: DONE 267 tests in 41.454s
a9ce03cfc6: DONE 267 tests in 49.668s
```

- R041 and the integration run of R034 are the verdicts of the 60 moby
  cases on C01. The mutation runs, R014, R015, R024, R025, R032 and
  R033, are not repeated: they ask whether the tests can fail, and the
  tests and the code are the same bytes as when they ran.

### Nix build evidence

R037, the patched daemon, built in the Nix sandbox from the pin and the
four patch files:

```text
$ nix build path:.#moby-patched --no-link --print-out-paths -L
moby-ilnp> applying patch 0001-libnetwork-add-the-com.docker.network.ilnp-network-o.patch
moby-ilnp> applying patch 0002-libnetwork-answer-NID-and-L64-queries-in-the-embedde.patch
moby-ilnp> applying patch 0003-libnetwork-specify-ILNP-records-in-the-embedded-DNS.patch
moby-ilnp> applying patch 0004-integration-networking-test-ILNP-records-in-the-embe.patch
/nix/store/x83bmjly0jjlw7lq5ya26k0v5za71xzh-moby-ilnp-29.10.1-ilnp-02a6a8329638
$ result/bin/dockerd --version
Docker version 29.10.1-ilnp-02a6a8329638, build 02a6a8329638
```

The binary holds the option's name and its error texts. The source is
fetched with `fetchgit` at the pin's `rev`: the hash of the build spike,
which used the GitHub tarball, is the same tree.

R036, `checks.test-upstream-moby`. It applies each patch with
`patch -p1 --fuzz=0` and fails on the word `offset` or `fuzz` in the
output, then runs gofmt, vet and the two tables that need no root:

```text
=== 0001-libnetwork-add-the-com.docker.network.ilnp-network-o.patch
=== 0002-libnetwork-answer-NID-and-L64-queries-in-the-embedde.patch
=== 0003-libnetwork-specify-ILNP-records-in-the-embedded-DNS.patch
=== 0004-integration-networking-test-ILNP-records-in-the-embe.patch
--- PASS: TestILNPReplies (0.03s)
--- PASS: TestILNPRecords (0.00s)
ok  	github.com/moby/moby/v2/daemon/libnetwork	0.054s
rows passed: 38, failed: 0
```

R039 compares the patch files with a fresh
`git format-patch 02a6a8329638..libnet-ilnp-dns` at C01: `diff -r`
finds no difference in the four files.

R042 is `nix flake check path:. -L` on the tree of this increment, on
x86_64-linux: `all checks passed!`. It builds the new check with the
others.

Not checked in the sandbox: the tests that need a network namespace or
a daemon. Those are R041 and R034, in moby's development container.
`moby-patched` and the check are Linux outputs. They were built on
x86_64 only.

### Probe evidence

`ilnp-probe` takes `-dns` and `-name`. The design has the
[flags and the cases](docker-ilnp-dns-design.md#probe-flags). R044, on
the tree of increment 9:

```text
$ go test -count=1 -v ./cmd/ilnp-probe
TestParseDNS: 29 rows pass, 0 fail
TestLookups: 4 rows pass, 0 fail
TestTarget: 10 rows pass, 0 fail
TestILNPNetLookup: 3 rows pass, 0 fail
all tests of the package: 139 rows pass, 0 fail
ok  	github.com/randomizedcoder/ilnp-go/cmd/ilnp-probe	0.082s
```

The 20 rows of `TestParse`, which were there before, pass unchanged but
for the default server and name that each now expects. The lab's
command lines are the same: the probe is called with no new flag.

R043 changes the code 14 times, one change at a time, and runs the
package. A change counts as caught only if it compiles and a `PROBE`
row fails:

```text
killed: the raw client looks the lab name up: PROBE-051 PROBE-052 PROBE-053 PROBE-054 PROBE-055 PROBE-056 PROBE-057 PROBE-058 PROBE-059
killed: the ilnpnet client dials the lab name: PROBE-061 PROBE-062
killed: the resolver keeps the lab server: PROBE-041 PROBE-042 PROBE-050 PROBE-051 PROBE-052 PROBE-053 PROBE-054 PROBE-056 PROBE-057 PROBE-059 PROBE-060 PROBE-061 PROBE-062
killed: system is treated as a named server: PROBE-043
killed: every server is taken from resolv.conf: PROBE-040 PROBE-041 PROBE-042 PROBE-050 PROBE-051 PROBE-052 PROBE-053 PROBE-054 PROBE-056 PROBE-057 PROBE-059 PROBE-060 PROBE-061 PROBE-062
killed: two attempts: PROBE-040 PROBE-041 PROBE-042
killed: server port 0 accepted: PROBE-012
killed: the server is not checked: PROBE-012 PROBE-013 PROBE-016 PROBE-017 PROBE-018 PROBE-019 PROBE-020 PROBE-021 PROBE-022
killed: the server is kept as written: PROBE-022
killed: an empty name accepted: PROBE-015
killed: the default server is another: PROBE-001 PROBE-006 PROBE-014 PROBE-028 PROBE-029 PROBE-040
killed: the default name is another: PROBE-001 PROBE-003 PROBE-005 PROBE-010 PROBE-011 PROBE-022 PROBE-023 PROBE-024
killed: the name is ignored by the flag: PROBE-001 PROBE-002 PROBE-003 PROBE-004 PROBE-005 PROBE-006 PROBE-007 PROBE-008 PROBE-009 PROBE-010 PROBE-011 PROBE-014 PROBE-022 PROBE-023 PROBE-024 PROBE-028 PROBE-029
killed: pick is skipped: PROBE-054 PROBE-056
file restored
```

R045 is `nix flake check path:. -L`: `all checks passed!`. The package
runs there natively, under the race detector, and emulated on arm64,
riscv64 and big-endian s390x.

Not checked here: a lookup with `-dns system` against a real
`/etc/resolv.conf`. That is DDNS-090, in the guest.

### Kernel evidence

The Docker guest needs a kernel with what the daemon uses. It is a new
variant, `docker`: the `vm` kernel plus the memory controller, the
bridge with netfilter, the matches and targets of the daemon's rules,
nf_tables behind NixOS's `iptables`, and the older tables that moby's
check asks for. All are built in. Package `ilnp-docker-kernel`, R046.

R047 runs moby's `contrib/check-config.sh` on the configuration file of
the built kernel:

```text
config: …-linux-config-7.4
flags under "Generally Necessary": 34, enabled: 34, missing: 0, as a module: 0
```

The `vm` kernel fails the same check on 14 of the 34 flags, so
`ilnp-vm` could not run Docker. The script's cgroup lines describe the
machine it runs on, so they count only in the guest: that run is in
increment 11.

R048: the kernels that were there keep their derivations, so nothing
that used them is rebuilt.

```text
before (main, 1b9d013):  /nix/store/vcj71295wfprbpsdc1n4silp5h8533m2-linux-7.4
HEAD 35361c5:            /nix/store/vcj71295wfprbpsdc1n4silp5h8533m2-linux-7.4
tree of increment 10:    /nix/store/vcj71295wfprbpsdc1n4silp5h8533m2-linux-7.4
ilnp-docker-kernel:      /nix/store/5kq8zbik0ygvc7wvbmf7szcgkhr9k7ld-linux-7.4
handover-enabled: /nix/store/10r3rz0ff3ykay3gd93v7hxj15lshm8r-linux-7.4 / /nix/store/10r3rz0ff3ykay3gd93v7hxj15lshm8r-linux-7.4
handover-stock: /nix/store/aci40a6gmqi1gwj2fxqzh8s55pqhc459-linux-7.4 / /nix/store/aci40a6gmqi1gwj2fxqzh8s55pqhc459-linux-7.4
handover-kunit: /nix/store/pbman4cl1ysm9fxjl6f81cikyzjfib70-linux-7.4 / /nix/store/pbman4cl1ysm9fxjl6f81cikyzjfib70-linux-7.4
```

Optional features that the script lists and this kernel leaves out:
user namespaces, CFS bandwidth, IPVS schedulers, VXLAN, macvlan and
ipvlan, the nf_tables `fib` and `redir` expressions. The daemon starts
and runs containers without them (increment 11). A swarm overlay or the
daemon's own nftables back end would.

### Guest evidence

`ilnp-docker-vm` is the `ilnp-vm` guest with three additions: the kernel
of R046, NixOS's `virtualisation.docker` with the patched daemon, and an
image built by `dockerTools` and loaded at boot. R049 boots it under
QEMU with KVM, with no network device, and runs `ilnp-docker-check` in
it. The 34 flag lines of the output are folded into one here:

```text
$ nix run path:.#ilnp-docker-vm-check
Linux 7.4.0 x86_64
CONFIG_IPV6_ILNP=y
Generally Necessary:
- cgroup hierarchy: cgroupv2
  Controllers:
  - cpu: available
  - cpuset: available
  - io: available
  - memory: available
  - pids: available
- 34 CONFIG flags: all enabled
daemon 29.10.1-ilnp-02a6a8329638, client 29.10.1
storage overlayfs, cgroup systemd v2, kernel 7.4.0
image ilnp-test:latest
container: kernel 7.4.0
ilnp-docker-check: PASS (kernel accepted by check-config.sh, daemon 29.10.1-ilnp-02a6a8329638, a container ran)
exit status 0
```

- The check reads the "Generally Necessary" section of moby's
  `contrib/check-config.sh` and fails on the word `missing`. Here the
  cgroup lines are the guest's own.
- The daemon is the patched one: its version names the pin. The client
  is the nixpkgs build, joined to it in one package, which is what
  `virtualisation.docker.package` wants.
- The container ran from `ilnp-test:latest` with `--network none` and
  reported the guest's kernel.
- From power on to the verdict: 34 seconds of guest time.

The guests that were there are unchanged: `ilnp-vm` and `ilnp-vm-check`
evaluate to the same store paths on this tree as on the tree of
increment 9.

R050 is `nix flake check path:. -L` with the kernel variant and the
guest in the tree: `all checks passed!`.

Not checked: the guest on macOS and on arm64 Linux. The one macOS run
is in M08-T03.

### End-to-end evidence

R057 boots `ilnp-docker-vm` and runs `ilnp-docker-check`: the kernel and
daemon checks of [R049](#guest-evidence), then DDNS-090 to DDNS-096 with
two containers, `client` and `server`, made new for each connection.
The client is `ilnp-probe -dns system -name server`: it asks the
server that Docker wrote into `/etc/resolv.conf`. The lines are folded
to fit, and three long log lines are cut at `…`:

```text
$ nix run path:.#ilnp-docker-vm-check
daemon 29.10.1-ilnp-02a6a8329638, client 29.10.1
network ilnpa: 2001:db8:1140:a000::/64 172.18.0.0/16 options
map[com.docker.network.ilnp:true]
network plain: 2001:db8:1140:b000::/64 172.19.0.0/16 options map[]
DNS, as a container on ilnpa sees it (nameserver 127.0.0.11):
  server. 600 NID 10 0014:4fff:ff20:ee64
  server. 600 L64 10 2001:0db8:1140:a000

  ;; ILNPv6 candidates for server.
  2001:db8:1140:a000:14:4fff:ff20:ee64	; L64 10, NID 10
DDNS-090: PASS (4-byte nonce: negotiated on both ends, marker echoed, with
ilnpnet and with the socket options)
DDNS-091: PASS (12-byte nonce: negotiated on both ends, marker echoed, with
ilnpnet and with the socket options)
DDNS-092: PASS (no records on a network without the option: 'not an ILNPv6
host', and no SYN sent)
DDNS-093: PASS (strict client refused by an ordinary listener: status 1,
said '', last log line 'dial tcp6 …: i/o timeout'. 7 of 7 SYN segments
carried a destination option. An ordinary client connects)
DDNS-095: PASS (with a fallback dialer: an ordinary IPv6 connection to the
address in the AAAA record)
DDNS-094: observed, tx off at 'none': status 1, said '', last log line
'dial tcp6 …: i/o timeout'. SYN segments at the server: 7
DDNS-094: observed, tx off at 'client': status 1, said '', last log line
'dial tcp6 …: i/o timeout'. SYN segments at the server: 7
DDNS-094: observed, tx off at 'server': status 1, said '', last log line
'dial tcp6 …: i/o timeout'. SYN segments at the server: 7
DDNS-096: observed, nf_conntrack_checksum=1 in the guest and both
containers: status 0, said 'connected 11112222333344445555666677778888
closed 2', last log line 'frame=2 … api=ilnpnet'. Packets matched as an
established connection on the bridge: 0
DDNS-096: observed, nf_conntrack_checksum=0 in the guest and both
containers: status 0, said 'connected 11112222333344445555666677778888
closed 2', last log line 'frame=2 … api=ilnpnet'. Packets matched as an
established connection on the bridge: 11
ilnp-docker-check: PASS (DDNS-090 to 093 and 095 asserted, DDNS-094 and 096
observed)
exit status 0
```

What the asserted cases require:

| DDNS case | Required |
|---|---|
| 090, 091 | Client status 0 and exactly `connected`, the marker, `closed 2`. A `frame=0` line of the client with the nonce size and the server's address as peer. A `frame=1` line of the server with the nonce size. A SYN behind a destination option at the server's `eth0`. All of it twice: with `-ilnpnet`, and with the socket options |
| 092 | Client status not 0, the text `not an ILNPv6 host`, and no SYN at all at the server, which listens as in DDNS-090 |
| 093 | Client status not 0 and no `connected`. Then an ordinary client must reach the same listener |
| 095 | Client status 0 and exactly `ordinary [2001:db8:1140:b000:14:4fff:ff20:ee64]:9002` |

DDNS-092 is also the control for DDNS-090: the same client, the same
server and the same addresses fail when only the network's option is
missing. DDNS-092 and DDNS-095 rest on decision Q4 as well: Docker
answers the NID query for a container on a plain network with an empty
reply. A forwarded query that failed would not be `ErrNotILNP`, and the
dialer does not fall back on a failed lookup.

What the observed cases show:

- **DDNS-094, R3.** With transmit checksum offload left on at either
  end, the SYN segments reach the server, seven of them before the
  client gives up after eight seconds, and no session forms. Both
  containers must turn it off on
  `eth0`. The host ends of the veth pairs and the bridge need no
  change: DDNS-090 leaves them alone.
- **DDNS-096, R4.** The session works with `nf_conntrack_checksum` at 1
  and at 0. At 1, the default, none of its packets matches Docker's
  rule for established connections on the bridge. At 0, 11 match. So
  connection tracking does not follow an ILNP session unless it stops
  validating checksums. Two containers on one network work all the
  same, because Docker accepts what comes from the network's own
  bridge whatever its state. A published port, a connection between
  networks, and a rule that drops invalid packets were not tried.
- **DDNS-093.** The strict client's SYN segments, each behind a
  destination option, reach the plain listener's container. No reply
  comes, and the client gives up at its deadline.

R051 to R053 are the runs that came first, with a script that only
printed what it saw:

- R051 tried the connection with offload off nowhere, in the
  containers, and at the host ends as well. Its packet counts are void:
  its capture filter, `tcp port`, does not match a segment behind a
  destination option. The check filters on `ip6 and not icmp6`.
- R052 repeated the connection. In 1 of 11 sessions the server ended
  with `ILNPv6 not negotiated` after a complete exchange, and R051 has
  one more: finding F006. R052 was cut off by its time limit of 570
  seconds, as was R053 before its first case: in R053 the guest took 310
  seconds to reach the check, on a host with a load of 40 from other
  work. R057 had 2400 seconds and needed 718 of guest time.

The `-fallback` flag of DDNS-095 is new in `ilnp-probe`. R056:

```text
$ go test -count=1 -v ./cmd/ilnp-probe
TestParseDNS: 29 rows pass, 0 fail
TestLookups: 4 rows pass, 0 fail
TestTarget: 10 rows pass, 0 fail
TestILNPNetLookup: 3 rows pass, 0 fail
TestParseFallback: 9 rows pass, 0 fail
TestFallback: 5 rows pass, 0 fail
ok  	github.com/randomizedcoder/ilnp-go/cmd/ilnp-probe	0.080s
```

R054 changes the fallback code eight times. One change did not
compile, and R055 restates it:

```text
killed: the fallback is never set: PROBE-080 PROBE-083
killed: the fallback is always set: PROBE-061 PROBE-062 PROBE-081
killed: the fallback asks the lab server for the address: PROBE-080 PROBE-082 PROBE-083
killed: an ordinary connection is checked as an ILNP one: PROBE-080
killed: -fallback is accepted without -ilnpnet: PROBE-072 PROBE-073
killed: -fallback is refused with -ilnpnet: PROBE-070 PROBE-071 PROBE-076 PROBE-077
killed: the flag sets nothing: PROBE-070 PROBE-071 PROBE-072 PROBE-073 PROBE-076 PROBE-077
INVALID, does not compile: no connection counts as ordinary
killed: no connection counts as ordinary: PROBE-080
```

One row of `TestParse` changed: "unknown flag" used `-fallback`, which
is a flag now, and uses `-strict`.

R059 is the same check on an Apple silicon Mac: an arm64 Linux guest
under vfkit, built by the Mac's Linux builder, started over `ssh`. It
is the first run of any of this on arm64.

```text
Linux 7.4.0 aarch64
- CONFIG_BRIDGE_NETFILTER: enabled (as module)
- CONFIG_NETFILTER_XT_MATCH_IPVS: enabled (as module)
daemon 29.10.1-ilnp-02a6a8329638, client 29.10.1
DDNS-090: PASS …   DDNS-091: PASS …   DDNS-092: PASS …
DDNS-093: PASS …   DDNS-095: PASS …
DDNS-094: observed: status 1 with tx off at 'none', 'client' and 'server'
DDNS-096: observed: 0 packets matched as established at 1, 11 at 0
ilnp-docker-check: PASS (DDNS-090 to 093 and 095 asserted, DDNS-094 and 096 observed)
```

The block is a digest of the console, not a copy: the full lines are as
in R057. The other 32 required options are built in. From power on to
the verdict the guest took 64 seconds, of which the three timeouts of
DDNS-094 and the one of DDNS-093 are about 40. No `vmnet` interface
appeared on the Mac: the guest has no network device.

R058 is `nix flake check path:. -L` on the tree of this increment:
`all checks passed!`.

Not checked: the guest's cases with a daemon that lacks the patches.
The moby mutation runs R032 and R033 cover that side. And nothing here
moves a container between networks: that is R2 of the design, out of
scope.

### Acceptance evidence

Every target of the plan's
[matrix](docker-ilnp-dns-implementation-plan.md#target-matrix) run again
on one candidate:

| Part | Identifier |
|---|---|
| moby commit | C01, `a9ce03cfc61c99958c10d8392202b91aee1e1da7`, tree `37b2ba227573189ef47be5de8474d85a522d5d53`, in a clean checkout |
| Patch set | `upstream/patches/moby/0001` to `0004`, the same bytes as `git format-patch` of C01: R039, and unchanged since |
| ilnp-go commit | `12715f3`, increment 12, unpacked with `git archive` into an empty directory |

| Run | Target | Result | Cases |
|---|---|---|---|
| R060 | `go test -count=1 -v -run '^(TestILNPRecords\|TestILNPReplies)$' .` in `daemon/libnetwork` | 38 rows pass, 0 fail, 0 skipped | The derivation and reply tables, without root |
| R061 | `make test-unit TESTDIRS=./daemon/libnetwork TESTFLAGS=-count=1` | 267 tests, 0 failures, 0 skipped, 73 ILNP rows | DDNS-001 to 010, 020 to 045, 060 to 078: 55 cases |
| R062 | `make test-integration TEST_FILTER=TestILNP` | 15 tests, 0 failures, 0 skipped | DDNS-080 to 084, and the second layer of DDNS-060, 062, 063, 064, 067, 069, 073 and 074 |
| R063 | `VALIDATE_ORIGIN_BRANCH=02a6a8329638 make validate` | 5 modules, 0 issues | — |
| R064 | `nix build path:.#checks.x86_64-linux.test-upstream-moby --rebuild --keep-failed -L` | The check ran again: four patches apply with no offset and no fuzz, 38 rows pass | The patch copy |
| R065 | `nix flake check path:. -L` | `all checks passed!` | — |
| R066, R067 | `timeout 2400 nix run path:.#ilnp-docker-vm-check`, twice | Exit 0 both times | DDNS-090 to 093 and 095 pass, DDNS-094 and 096 observed |

55, 5 and 7 cases make the 67. The `make` targets carry
`BIND_GIT=1 DOCKER_IMAGE=docker-dev-ilnp`, as in the earlier runs. After
them the checkout is clean, and `git status` in the owner's moby
checkout shows what it showed before the work: `master`, and three
untracked paths that are not part of this.

About R064: `--rebuild` makes Nix run a check whose result it already
has, and then compare the two results. This check's result is its own
log, with times and query IDs in it, so Nix reports a difference and
exits 1. That is the comparison, not the check: the new log is kept
beside the old one, and it is the one read here.

```text
17 files patched, no line with "offset" or "fuzz"
PASS
ok  	github.com/moby/moby/v2/daemon/libnetwork	0.044s
```

R066 and R067 boot the guest that `12715f3` evaluates to:
`a9grl5sqxdyrh70x5pafqlfzr3ciq3jh-ilnp-docker-vm-check.drv`.

```text
$ nix run path:.#ilnp-docker-vm-check
Linux 7.4.0 x86_64
daemon 29.10.1-ilnp-02a6a8329638, client 29.10.1
DDNS-090: PASS (4-byte nonce: negotiated on both ends, marker echoed, with
ilnpnet and with the socket options)
DDNS-091: PASS (12-byte nonce: negotiated on both ends, marker echoed, with
ilnpnet and with the socket options)
DDNS-092: PASS (no records on a network without the option: 'not an ILNPv6
host', and no SYN sent)
DDNS-093: PASS (strict client refused by an ordinary listener: status 1,
said '', last log line 'dial tcp6 …: i/o timeout'. 7 of 7 SYN segments
carried a destination option. An ordinary client connects)
DDNS-095: PASS (with a fallback dialer: an ordinary IPv6 connection to the
address in the AAAA record)
DDNS-094: observed, tx off at 'none': status 1, said '', last log line
'dial tcp6 …: i/o timeout'. SYN segments at the server: 7
DDNS-094: observed, tx off at 'client': status 1, said '', last log line
'dial tcp6 …: i/o timeout'. SYN segments at the server: 7
DDNS-094: observed, tx off at 'server': status 1, said '', last log line
'dial tcp6 …: i/o timeout'. SYN segments at the server: 7
DDNS-096: observed, nf_conntrack_checksum=1 in the guest and both
containers: status 0, said 'connected 11112222333344445555666677778888
closed 2', last log line 'frame=2 … api=ilnpnet'. Packets matched as an
established connection on the bridge: 0
DDNS-096: observed, nf_conntrack_checksum=0 in the guest and both
containers: status 0, said 'connected 11112222333344445555666677778888
closed 2', last log line 'frame=2 … api=ilnpnet'. Packets matched as an
established connection on the bridge: 11
ilnp-docker-check: PASS (DDNS-090 to 093 and 095 asserted, DDNS-094 and 096
observed)
exit status 0
```

R066 needed 1827 seconds of guest time, against a limit of 2400. For
21 minutes, between the creation of the networks and the first
container, the guest printed RCU stall warnings, 21 lines of them:

```text
rcu: INFO: rcu_preempt detected stalls on CPUs/tasks:
rcu: rcu_preempt kthread starved for 127352 jiffies! … ->state=R ->cpu=0
rcu: Unless rcu_preempt kthread gets sufficient CPU time, OOM is now expected behavior.
```

The kernel thread was ready to run and did not get a processor. The
host, with 24 processors, had a 15-minute load average of 347 from
other work when the run ended. R067 is the same command on the same
guest right after, with the load at 40 and falling: the same results,
no stall warning, 255 seconds. None of the six earlier guest runs has
a stall warning either. So the stall is put down to the host, and
recorded as F008 because a guest that stalls on a healthy host would be
a kernel fault. On the idle Mac of R059 the check took 64 seconds.

The macOS observation is R059: it ran the guest that `12715f3` evaluates
to on that Mac, `2z024izq3yclbdj7qsv9f33l1yhwihsr-ilnp-docker-vm-check`,
and the five asserted cases passed there. It is recorded as an
observation, and no case's verdict rests on it.

The commit that adds this section changes documents only. The checks
and the guest evaluate to the same derivations before and after it:
the guest, the patched daemon, the Docker kernel and 20 of the 25 checks,
compared by derivation path. The other five checks read the whole
tree, documents included (`deadnix`, `statix`, `nix-fmt`,
`python-types`, `handover-runner`), and R068 runs them on the final
tree.

What acceptance does not cover:

- The fork pull request, M05-T02. The branch was local then, and the
  patch files are its durable form. It was opened later, for C02: see
  the [M05 register](#m05-register).
- A daemon on a kernel without ILNP, beyond the integration suite, which
  runs on the development machine's kernel and tests the records only.
- F006, which is open: the probe's server can report a failure after a
  complete exchange. No verdict here uses the server's exit status.

### Review evidence

The review of pull request 46 found that the guest's check could stop
at its kernel step: F009. The step, as of `1630124`:

```bash
necessary=$(bash "$CHECK_CONFIG" 2>&1 | sed 's/\x1b\[[0-9;]*m//g' |
  sed -n '/^Generally Necessary:/,/^$/p')
echo "$necessary"
if grep -q 'missing' <<<"$necessary"; then
  fail "the kernel lacks something Docker needs"
fi
```

`writeShellApplication` sets `errexit` and `pipefail`. A status of 1
from the script is then the status of the assignment, and the check
ends there, before the section is printed or read. R069 shows it with
a stand-in script that prints a good section and a low limit and ends
with 1: status 1, and no output.

What the status of `contrib/check-config.sh` means at the pin:

| Status | Cause | Lines |
|---|---|---|
| 1 | A required option is missing, no cgroup hierarchy is mounted, or apparmor is on without its tools | `:102`, `:190`, `:209`, kept over the optional features at `:248` and `:366` |
| 1 | `root_maxkeys` is 10000 or less: a limit, outside the section | `:424` |
| 1 | No kernel configuration is found. No section is printed | `:153` |
| 0 | An optional feature is missing: the count is reset | `:249` |
| 0 | A cgroup v2 controller is missing, or the file that lists them, inside the section | `:172`, `:176`: no status set |

So the review's finding holds for the limit and for a missing
configuration. Optional features do not change the status at this pin.
A required option that is missing did fail the old step, as it should,
but without a line to say which.

The new step is `ilnp-docker-kernel-check`, described in the design's
[kernel check](docker-ilnp-dns-design.md#kernel-check). Its table has
27 rows, `KCHK-001` to `KCHK-040`. They are not among the 67 cases.

R070 runs the table against the old step: 22 of 27 rows fail.

| Rows | How the old step fails them |
|---|---|
| KCHK-003, 004 | A low limit with a good section: status 1 where 0 is expected |
| KCHK-025, 031, 032 | No kernel option, an unknown verdict, a verdict that only starts well: status 0 where 1 is expected |
| KCHK-033, 040 | No such script, no argument: status 127 |
| KCHK-010, 011, 013, 016, 020, 021, 023 | The right status, and nothing printed: no section, no reason |
| KCHK-022 | The right status for another reason: `no cgroup v2 hierarchy`, for a script that printed nothing |
| KCHK-001, 002, 005, 006, 007, 026, 030 | The right status. Fail only on the closing `ok` line, which the old step did not have |

KCHK-012, 014, 015, 024 and 034 pass against the old step.

R071 runs the table against the new step, as the flake check. R077,
the whole flake check, has it on the final table:

```text
$ nix build path:.#checks.x86_64-linux.test-docker-kernel-check -L
PASS KCHK-003 Positive: a limit is too low, so the script ends with 1, and
nothing required is missing
PASS KCHK-010 Negative: a required feature is missing, the script ends with 1
PASS KCHK-012 Negative: a required feature is missing and the script still
ends with 0
PASS KCHK-015 Negative: a cgroup controller is missing, which the script
does not count
PASS KCHK-020 Boundary: the script finds no kernel configuration and prints
no section
PASS KCHK-023 Boundary: the script stops inside the section, every line so
far is good
PASS KCHK-031 Corner: a verdict this check does not know is refused
27 rows, 0 failed
```

R073 changes the new step 26 times, one fault at a time, and runs the
table on each: every change fails at least one row. Among them: the
exit status ends the check as before the fix (10 rows fail), a status
that is not 0 fails the kernel (KCHK-003, 004), a status of 0 passes
whatever the section says (5 rows), and a section cut short is
accepted (KCHK-023). R072 is the same run and is void: one change left
the check waiting on the run's input. The row for a call without an
argument now gives the check an empty input, and R073 ran under a time
limit.

R074 is the new step with moby's own script on three kernel
configurations:

```text
== the configuration of ilnp-docker-kernel
ilnp-docker-kernel-check: ok (34 kernel options, check-config.sh status 0)
exit status 0
== the configuration of ilnp-vm-kernel
ilnp-docker-kernel-check: FAIL (the kernel lacks something Docker needs:
- CONFIG_MEMCG: missing; - CONFIG_BRIDGE: missing; … 14 options)
exit status 1
== this machine's kernel, 7.3.5
ilnp-docker-kernel-check: FAIL (the kernel lacks something Docker needs:
- CONFIG_IP_NF_FILTER: missing; - CONFIG_IP_NF_MANGLE: missing; … 10 options)
exit status 1
```

The 14 are the options the `docker` kernel variant adds: the
[kernel evidence](#kernel-evidence).

R075 is the guest with the new step, on x86_64 Linux, and R076 on the
Mac of R059. The cases DDNS-090 to 096 are not changed by the fix, and
their results are those of R066 and R067:

```text
$ nix run path:.#ilnp-docker-vm-check
ilnp-docker-kernel-check: ok (34 kernel options, check-config.sh status 0)
DDNS-090: PASS …
DDNS-091: PASS …
DDNS-092: PASS …
DDNS-093: PASS …
DDNS-095: PASS …
DDNS-094: observed, tx off at 'none': status 1 …
DDNS-096: observed, nf_conntrack_checksum=1 …: status 0 … established connection on the bridge: 0
DDNS-096: observed, nf_conntrack_checksum=0 …: status 0 … established connection on the bridge: 11
ilnp-docker-check: PASS (DDNS-090 to 093 and 095 asserted, DDNS-094 and 096
observed)
exit status 0
```

R075 took 309 seconds of guest time with no stall warning, R076 64
seconds.

R075 to R077 ran in the working tree. R078 and R079 repeat the guest
and the flake check on the commit with the fix, `9586a06`, unpacked
with `git archive` into an empty directory. The guest there is the
derivation R075 ran, `3halv87c3prvp9jwgmv0vm8g3ig3xcf6-ilnp-docker-vm-check.drv`.
The results are the same: the five asserted cases pass, the two
observations agree, 164 seconds, no stall warning. The verdicts of
DDNS-090 to 096 now rest on R078 as well as on R066 and R067.

The moby targets of the [acceptance](#acceptance-evidence), R060 to
R064, are not run again: the fix changes no file of moby and no patch
file, and `moby-patched` and `test-upstream-moby` keep their
derivations.

### Self-review evidence

A second review of pull request 46, by its author, after F009. Its
method, so that it can be repeated:

- three independent reads of the diff, one each for the probe, the moby
  series, and the Nix and shell files. Each reader was told to look for
  faults and to say how it checked each one
- every linter on: golangci-lint with all of them, staticcheck with
  every check, shellcheck with every optional check, statix, deadnix
- a mutation run of every table, old and new
- the race detector, coverage of the probe, and a benchmark of the
  resolver

It found no fault in a published record and none in a session that the
earlier runs reported. It found checks that could pass for the wrong
reason, input that was not checked, and tables that did not compare
what they seemed to: F010 to F016, all closed. The moby changes make a
new candidate, C02, so every moby case ran again.

#### What the readers found, and what was done

| What was found | Finding | Fixed in |
|---|---|---|
| The probe decided "ordinary" by asking the socket, and did not compare the address of a fallback connection | F010 | `cmd/ilnp-probe/main_linux.go`: `ordinary`, `dialILNPNet`, `reached` |
| The probe took `-name` and `-dns` as written | F011 | `dnsServer`, `lookupName`, `host`, and an error value per reason |
| DDNS-093 passed on any failure of the client | F012 | `plain_listener` in `nix/vm/docker-check.sh` |
| The guest's check ran once per boot, left no evidence, and had no time limit | F013 | `cleanup`, `fail`, `await` in the same file, `nix/vm/self-check.nix`, `commands` in `nix/vm/default.nix` |
| The kernel check ended its section at a blank line, and ten rows of its table expected only text that it echoes | F014 | `nix/vm/docker-kernel-check.sh` and its table |
| `moby-patched` allowed fuzz, and the check could pass with no test run | F015 | `nix/upstream/moby.nix` |
| The reply table did not compare the header, and two kinds of address gave records they should not | F016 | moby C02 |

Read, and left as they are:

- Several IPv6 subnets on one ILNP network give Node Identifiers and
  Locators that do not all pair up. That is R1 of the design, which
  keeps the tests to one subnet.
- A configuration-only network is not checked beyond the value of the
  option. The network made from it is: DDNS-077.
- The resolver ignores the class of a question, answers without an OPT
  record, and sends no SOA with an empty reply. It does all three for A
  and AAAA today, and the ILNP replies follow.
- Four of the kernel options of the `docker` variant are selected by
  others. They do no harm, and taking them out would change the
  derivation of the kernel that every guest run here used.
- What the strictest settings still report, with the repository's own
  configuration reporting nothing. Layout: braces round every shell
  variable, and in Go a blank line before each return, every field of
  a struct named, line length, the length of a name. Limits that a
  test table is over: the length of a function, a repeated string.
  Rules that do not fit a command: `fmt.Println` for its output, an
  error passed on as it is. And one unchecked `Close` of a listener, in
  lines that were moved and not written here.
- govulncheck reports GO-2026-7038, in `encoding/json` of Go 1.27.4,
  reached from `cmd/ilnp-trace`. This pull request does not touch that
  command. The fix is Go 1.27.5.
- The handover lab was not run with the changed probe:
  `test-ilnp-extended` would build four kernels and about a hundred
  runs under the lab lock. The lab calls the probe with `-ilnpnet` or
  with no flag. PROBE-001 holds what that parses to, and the same
  client and server, with a DNS server and a name given, are DDNS-090.

#### The probe

`ilnp-probe -ilnpnet -fallback` printed `ordinary` when
`ilnpnet.ConnInfo` said the connection had no ILNP session. The kernel
says that for a session too, once the socket has left the established
state: F006. So the word could be printed for a session whose peer had
just closed. The fallback dialer now says so itself, through its
control hook, which runs for an ordinary attempt and for nothing else.

R095, on a clean copy of `920ba2f`: 25 changes to `main_linux.go`, one
at a time.

```text
unmutated: 86 PROBE rows pass
killed: an IP address is accepted as the name: PROBE-031
killed: the server is kept as written: PROBE-022 PROBE-045
killed: the name is never made absolute: PROBE-040 PROBE-041 PROBE-042 PROBE-044
killed: the fallback dialer does not say it was used: PROBE-080 PROBE-084 PROBE-088 PROBE-090
SURVIVED: every connection counts as ordinary
killed: the address reached is not compared: PROBE-088
killed: an ordinary connection prints nothing: PROBE-090
```

24 are caught. The one that survives calls an ILNP session ordinary.
No table on this machine can hold a session: its kernel has no ILNP.
R097 makes that change in a copy of `920ba2f` and boots the guest from
it. DDNS-090 catches it:

```text
ilnp-docker-check: FAIL (DDNS-090-ilnpnet: the client ended with status 0 and said 'ordinary [2001:db8:1140:a000:14:4fff:ff20:ee64]:9002 ')
```

R088 is the same run with a fault in two lines of the script, which
did not compile. It is kept, and no verdict rests on it.

The rows went from 60 to 86. A recorder now keeps the type of every
query, so a row says which records were asked for: all four for a
node, NID alone for a name that is not one. New rows: a server that
answers SERVFAIL, does not answer, or is down, a label of 63 and of 64
bytes, a name of 253 and of 254, and what the client prints.

R090, on `920ba2f`: `go vet`, staticcheck with every check and the
repository's golangci-lint are clean, and `go test -race -count=20`
passes. `parse`, `dnsServer`, `lookupName`, `host`, `ordinary`,
`lookups` and `target` are covered in full, `dialILNPNet` at 94.7%.
The server side, `acceptILNPNet`, needs an ILNP kernel and is covered
by the guest.

#### The guest's check

DDNS-093 as it was:

```bash
if ((status == 0)) || grep -q connected "$work/DDNS-093.client.out"; then
  fail "DDNS-093: a strict client connected to an ordinary listener"
fi
read -r all nonce < <(syns DDNS-093)
```

The two counts were printed and nothing was asked of them. A client
that failed for any reason passed. It now needs at least one SYN at
the server, and a Nonce on every one.

R092 has the line it prints now:

```text
DDNS-093: PASS (strict client refused by an ordinary listener: status 1, said '', last log line 'dial tcp6: [2001:db8:1140:a000:14:4fff:ff20:ee64]:9002: dial tcp6 [2001:db8:1140:a000:14:4fff:ff20:ee64]:9002: i/o timeout'. 7 of 7 SYN segments carried a destination option. …)
```

The check left its two networks behind, and a second run in the same
guest starts by creating them. One that failed part way left its
containers too, and the value of `nf_conntrack_checksum` its last case
had set. It now removes what it made on any exit and before it starts,
and puts the setting back. R098 is `920ba2f` with the unit changed to
run the check twice in one boot:

```text
[  162.897541] ilnp-docker-check[619]: ilnp-docker-check: PASS (DDNS-090 to 093 and 095 asserted, DDNS-094 and 096 observed)
[  305.377271] ilnp-docker-check[6695]: ilnp-docker-check: PASS (DDNS-090 to 093 and 095 asserted, DDNS-094 and 096 observed)
```

A case that fails now prints the end of each file it recorded: the
client's and the server's output and log, and the capture. R097 shows
it, before the verdict:

```text
--- DDNS-090-ilnpnet.server.err, its last lines:
19:19:11.783697 accepted
19:19:11.783747 frame=0 cookie=4129 socket=[2001:db8:1140:a000:14:4fff:ff20:ee64]:9002 remote=[2001:db8:1140:a000::2]:47538 nonce_size=4 …
19:19:11.783931 EOF
--- DDNS-090-ilnpnet.server.out, its last lines:
listening
```

Time limits, which there were none of. F008 was a guest that stalled
for 21 minutes and then passed, so they are wide:

| Guest | The check's unit | The command that boots it |
|---|---|---|
| `ilnp-vm` | 30 minutes | 45 minutes |
| `ilnp-docker-vm` | 60 minutes | 90 minutes |

At the unit's limit the guest reports a failure and powers off. The
command's limit is for a guest that never gets that far. R101 is why
they are not tighter: a pass that took 12 minutes 36 seconds on a busy
host. The unit is one function, `nix/vm/self-check.nix`, for both
guests. R093 is the first guest on it, R092 the second.

#### The kernel check

R089, on a clean copy of `920ba2f`: 26 changes to
`docker-kernel-check.sh`, one at a time, each under the table of 39
rows. All 26 are caught. Five are caught only by rows that the review
added:

```text
killed: the first argument may be an option of the shell: KCHK-043
killed: only the script is passed on, not the kernel configuration: KCHK-041
killed: a colour code with a semicolon is kept: KCHK-008
killed: the section ends at a blank line: KCHK-035
killed: any status passes with a good section: KCHK-027 KCHK-028
```

The pinned `check-config.sh` prints no blank line inside its section,
so the blank-line fault could not show today. It would at a later pin.

#### moby, candidate C02

C02 is C01 with the changes below folded into its four commits. The
tree differs in four files, one of them new:

| File | Change |
|---|---|
| `resolver_ilnp.go` | No record for an address that is not a unicast address with more than link scope. A reply that fits as it is, is not copied |
| `resolver_ilnp_test.go` | Flags, question, class and authority compared in every row. Rows DDNS-011 to 016 and 046 to 052. `BenchmarkILNPReplies` |
| `network_ilnp_test.go` | New: DDNS-079, the values of the option, 14 rows that need no root |
| `integration/networking/ilnp_linux_test.go` | A tracing span per row, as the tests beside it have. No image where no container runs |

R086, on a clean checkout of C02: 27 changes to `resolver_ilnp.go` and
`resolver.go`, one at a time.

```text
unmutated: 54 DDNS rows pass
killed: only link-local addresses are refused, as before: DDNS-014 DDNS-015
killed: no record is shuffled: DDNS-052a DDNS-052b DDNS-052c
killed: a reply up to twice the limit is taken to fit: DDNS-033 DDNS-046
SURVIVED: additional records are dropped from a reply of exactly the limit
SURVIVED: additional records are dropped one byte early
SURVIVED: an EDNS buffer below 512 is used as it is
```

24 are caught. A reply that does not offer recursion and one that
claims authority are each caught by 29 rows, and records of the wrong
class by 18 or more. R096 makes those changes, and the one to the
shuffle, to C01 under C01's own tables: all five pass there. The three that survive
R086 change no reply:

- the first two only send more replies down the slow path, which is
  the reference: it asks `Msg.Truncate` on a copy, as C01 did for every
  reply
- the third is undone by the DNS library, which reads a limit under 512
  as 512. DDNS-048 shows the result: a 512-byte reply to a client that
  offered 100

R087, the benchmark on C02, and on C02 with the copy made for every
reply as in C01. Allocations per query, which do not vary between
runs. The times do, on a machine that was busy with other work:

| Query | C01's way | C02 |
|---|---:|---:|
| AAAA, one address | 49 | 49 |
| NID or L64, one address | 69 | 65 |
| NID, ten addresses | 175 | 162 |
| L32, an empty reply | 40 | 40 |

R081 to R085, each on a clean checkout of C02:

| Run | Command | Result |
|---|---|---|
| R081 | `make test-unit TESTDIRS=./daemon/libnetwork TESTFLAGS=-count=1` | 299 tests, 0 failures, 0 skipped, 103 ILNP rows: DDNS-001 to 016, 020 to 052, 060 to 079, 69 cases |
| R082 | `make test-integration TEST_FILTER=TestILNP` | 15 tests, 0 failures, 0 skipped: DDNS-080 to 084, and the second layer of the eight option cases |
| R083 | `VALIDATE_ORIGIN_BRANCH=02a6a8329638 make validate` | 5 modules, 0 issues |
| R084 | The first two commits, each alone: `gofmt -l`, `go vet` for Linux and Windows, `make dynbinary`, the R081 command | Every step passes: 225 tests on the first, 299 on the second. The other two commits change no daemon code, and the tip is R081 to R083 |
| R085 | `git format-patch 02a6a8329638..libnet-ilnp-dns` into an empty directory, then `diff -r` with `upstream/patches/moby` | No difference in the four files |

The 103 rows by table: 19 in `TestILNPNetworkOption`, 14 in
`TestILNPOptionValues`, 16 in `TestILNPRecords`, 34 in
`TestILNPReplies`, 4 in `TestILNPReplyOrder`, 16 in
`TestILNPSandboxResolve`.

Each of the four commits has one `Signed-off-by` line and no other
trailer. The owner's moby checkout is as it was: `master`, and the
three untracked paths that are not part of this.

#### On one candidate

moby C02, its patch files, and ilnp-go `920ba2f`, unpacked from
`git archive`. The runs used that commit's tree, `6311fe994074`, from
an earlier commit of the same files, `7860b8b`, whose message had a
wrong count in it:

| Run | Command | Result | Cases |
|---|---|---|---|
| R081 | `make test-unit`, as above | 299 tests pass | 69 |
| R082 | `make test-integration`, as above | 15 tests pass | 5 |
| R091 | `nix flake check path:. -L` | `all checks passed!`, 26 checks. `test-upstream-moby`: four patches apply exactly, four tests ran under the race detector, 68 rows. `test-docker-kernel-check`: 39 rows | — |
| R092 | `timeout 5400 nix run path:.#ilnp-docker-vm-check` | Pass, exit 0: DDNS-090 to 093 and 095 pass, DDNS-094 and 096 observed. 142 seconds of guest time | 7 |
| R093 | `timeout 2700 nix run path:.#ilnp-vm-check` | Pass, exit 0: 28 socket cases and both namespace runs. Not a target of the matrix: it is here because its check unit changed | — |
| R094 | The same tree on the Mac of R059: the table's check, then both guests | Pass. The table's check builds on macOS. The arm64 Docker guest exits 0 with the results of R092, in 64 seconds of guest time. The arm64 `ilnp-vm` guest exits 0 in 14. An observation, as R059 was | — |

69, 5 and 7 cases make the 81.

### Second review evidence

A second review of pull request 46 found that the command which boots
a guest could pass for a guest that never ended: F017. The end of
`ilnp-vm-check` and `ilnp-docker-vm-check`, as of `55d1f20`
(`nix/vm/default.nix`):

```bash
status=0
timeout --foreground --kill-after=30 90m "${run[@]}" | tee "$log" || status=$?
if grep -qF 'ilnp-docker-check: PASS' "$log"; then
  exit 0
fi
if ((status == 124 || status == 137)); then
  echo "ilnp-docker-vm-check: stopped the guest after 90 minutes" >&2
fi
```

The verdict was looked for first, so the status of `timeout` was read
only when the verdict was missing. A guest that printed its PASS line
and then hung was stopped at the limit, and the command exited 0.

The decision is now a command of its own, `ilnp-guest-check`
(`nix/vm/guest-check.sh`), so that it has a table. A guest passes only
if its console has the verdict and its runner then ends by itself, with
status 0, within the limit. R108, R110 and R111 show that a healthy
guest's runner does end with 0, on QEMU and on vfkit under `script(1)`.

R105 runs the table against the old logic, copied into a script that
takes its three values as arguments. 22 of the 30 rows fail. Eleven
fail only on the wording of the line on stderr. Four ask for something
the Nix string could not be asked: a verdict of the caller's, GCHK-006,
and a call with too few arguments, GCHK-032 to 034. The other seven
report a pass and end badly, and the old logic exits 0 for each:

| Row | The stand-in prints the verdict, and then | Old status | Now |
|---|---|---:|---|
| GCHK-020, 042 | Does not end within a limit of one second | 0 | 1: `the guest reported '…', and had to be stopped: no end within 1s` |
| GCHK-022 | Ends with status 1 | 0 | 1: `… and its runner ended with status 1` |
| GCHK-023 | Ends with status 255 | 0 | 1: `… ended with status 255` |
| GCHK-024 | Is killed | 0 | 1: `… and its runner was killed` |
| GCHK-025 | Ends with status 124 itself | 0 | 1: read as a stop |
| GCHK-027 | Ignores the stop, and is killed 30 seconds later | 0 | 1: `… and its runner was killed` |

The 30 rows by class: 1 positive, 10 negative, 8 boundary, 11 corner.
The design has what each [checks](docker-ilnp-dns-design.md#guest-check).
R116 runs them as the flake check `test-guest-check`, and R120 on
macOS: `30 rows, 0 failed`.

The fault on a real guest, R119 on QEMU and R120 on vfkit: `ilnp-vm`
boots to a shell and does not end, and the check is asked for a text
that its console prints at boot. Each ends after its 40 seconds with
status 1, and no guest is left running:

```text
$ ilnp-guest-check ilnp-vm-check 'Linux version' 40s …/microvm-qemu-ilnp-vm/bin/microvm-run
ilnp-vm-check: FAIL (the guest reported 'Linux version', and had to be stopped: no end within 40s)
exit status 1

$ ilnp-guest-check ilnp-vm-check 'root@ilnp-vm' 40s /usr/bin/script -q /dev/null …/microvm-vfkit-ilnp-vm/bin/microvm-run
ilnp-vm-check: FAIL (the guest reported 'root@ilnp-vm', and had to be stopped: no end within 40s)
exit status 1
```

R115, on the commit: 27 changes to `guest-check.sh`, one at a time,
each under the table. 26 are caught. One survives: without
`--foreground` no row sees a difference, because none has a terminal.
Seven of the 26 are caught by one row only: the verdict read as a
pattern (GCHK-013), a verdict and a limit read as an option (GCHK-006,
035), three arguments (GCHK-032), an empty verdict (GCHK-034), and a
runner that ignores the stop, with no kill and with a kill after 300
seconds (GCHK-027).


Two table tests now share their helpers, `nix/vm/table-test.sh`. The
kernel check's table is the same rows after it: 39 rows, 0 failed, in
R116 and R120.

The runs on the commit with the fix, `14ba04f`, unpacked with
`git archive` into an empty directory:

| Run | Command | Result |
|---|---|---|
| R115 | `mut-gcheck.sh`: 27 changes to `guest-check.sh`, each under the table | 26 caught. One survives: without `--foreground`, which only a terminal shows |
| R116 | `nix flake check path:. -L` | `all checks passed!`, 27 checks. `test-guest-check`: 30 rows, 0 failed. `test-docker-kernel-check`: 39 rows, 0 failed |
| R117 | `timeout 5400 nix run path:.#ilnp-docker-vm-check` | Pass, exit 0: the kernel check accepts 34 options, DDNS-090 to 093 and 095 pass, DDNS-094 and 096 observed as before, seven of seven SYN segments carried a Nonce. 445 seconds of guest time on a host with a load average over 25, no stall warning |
| R118 | `timeout 2700 nix run path:.#ilnp-vm-check` | Pass, exit 0: 28 socket cases and both namespace runs. 46 seconds of guest time |
| R119 | A guest that reports and does not end, on QEMU | Status 1 after 40 seconds, as above |
| R120 | The same tree on the Mac of R059: both table checks, both guests, and the guest of R119 on vfkit | 30 rows and 39 rows, 0 failed. The arm64 Docker guest exits 0 with the results of R117, in 64 seconds of guest time. The arm64 `ilnp-vm` guest exits 0 in 13. The guest that does not end: status 1 after 40 seconds |

The verdicts of DDNS-090 to 096 now rest on R117, and on R120 for
macOS: the command that reads them changed. The moby targets, R081 to
R087, are not run again: the fix changes no file of moby and no patch
file, and `moby-patched` and `test-upstream-moby` keep their
derivations.

What the fix does not cover:

- `timeout --foreground` stops the runner alone. A runner that left a
  child holding the console open would keep the command waiting for
  that child. QEMU is one process, and vfkit ended with `script(1)` in
  R113 and R120.
- The verdict is still any line of the console with that text. The
  guest prints it once, from the unit that runs the check.

## Implementation log

| UTC date | Task IDs | Change | Evidence |
|---|---|---|---|
| 2026-12-27 | — | Design written and reviewed. One finding fixed | F001 |
| 2026-12-27 | — | Plan and this record written | — |
| 2026-12-28 | M00-T01, M00-T02, M00-T03 | Decisions recorded. Branch and worktrees made. Baseline taken. DDNS-042 written and seen to fail | R002, R007, R012, F002, F003 |
| 2026-12-28 | M06-T01 | Build spike: the nixpkgs recipe builds the pin | R005 |
| 2026-12-28 | M01-T01 | `ilnpFromAddr` and `ilnpValueSets`, with their table | R013, R014 |
| 2026-12-28 | M02-T01, M02-T02, M02-T03 | The option, its three validation stages, and their table | R011, R015 |
| 2026-12-28 | M03-T01, M03-T02, M03-T03 | `ResolveILNP` on the backends, `handleILNPQuery`, the reply table and the sandbox table. The three tasks are two work commits: the interface, the handler and the reply table do not build apart | R023, R024, R025, R026, F004 |
| 2026-12-28 | M04-T01, M04-T02 | Rows in `container-dns.md` and `network-common.md`. `TestILNPDNS` with containers, and `TestILNPNetworkCreate` through the API | R030, R031, R032, R033, F005 |
| 2026-12-28 | M05-T01 | The series shaped into four signed-off commits. Each checked on its own. Every moby case run again on the tip, C01 | R034, R040, R041 |
| 2026-12-28 | M06-T02, M06-T03 | Pin `moby` in `upstream/pins.json`, the four patch files, `nix/upstream/moby.nix`, package `moby-patched`, check `test-upstream-moby`, and the Docker section of `upstream/README.md` | R036, R037, R038, R039 |
| 2026-12-28 | M07-T01 | `ilnp-probe` flags `-dns` and `-name`, with the lab's values as defaults. Four tables, 46 rows | R043, R044, R045 |
| 2026-12-28 | M07-T02 | Kernel variant `docker` and package `ilnp-docker-kernel`. The other kernels keep their derivations | R046, R047, R048 |
| 2026-12-28 | M07-T03 | Guest `ilnp-docker-vm` and its check: the patched daemon under NixOS's Docker module, an image from `dockerTools`. The kernel is accepted in the guest, which completes M07-T02 | R049, R050 |
| 2026-12-28 | M08-T01, M08-T02 | The guest's check runs DDNS-090 to 096. `ilnp-probe` gains `-fallback` for DDNS-095. R3 and R4 are written into the design. An arm64-only block in the kernel variant, F007 | R051 to R058 |
| 2026-12-28 | M08-T03 | Acceptance: every target of the matrix run again on C01 and ilnp-go `12715f3`, all 67 cases reconciled. Docker in the root README, limits in `upstream/README.md`. The macOS observation is R059 | R060 to R068 |
| 2026-12-28 | M07-T03 | Review of pull request 46, F009: the guest's kernel step becomes `ilnp-docker-kernel-check`, which reads the verdicts of `check-config.sh` and not its exit status. Its table of 27 rows is the flake check `test-docker-kernel-check` | R069 to R079 |
| 2026-12-28 | M01-T01, M02-T01, M03-T02, M03-T03, M04-T02, M05-T01, M06-T02, M06-T03, M07-T01, M07-T03, M08-T01, M08-T03 | Self review of pull request 46, F010 to F016. The probe's fallback and its input checks. The guest's check: DDNS-093, cleanup, evidence, time limits. The kernel check and its table. `moby-patched` without fuzz. moby candidate C02: two changes to the resolver, stronger tables, a benchmark. 14 new cases, 81 in all, each run on C02 and ilnp-go `920ba2f` | R080 to R102 |
| 2026-12-28 | M05-T02 | On the owner's word, `libnet-ilnp-dns` at C02 is pushed to the fork and opened there as [pull request 4](https://github.com/randomizedcoder/moby/pull/4) into `master`. No code changed, so no case ran again | The fork's branch is `7004263cb55a` |
| 2026-12-28 | M07-T03, M08-T03 | Second review of pull request 46, F017: the commands that boot a guest hand its runner to `ilnp-guest-check`, which fails a guest that reports a pass and does not end. Its table of 30 rows is the flake check `test-guest-check`. The two table tests share `nix/vm/table-test.sh`. The ilnp-go targets ran again on `14ba04f` | R105 to R120 |
| 2026-12-29 | M05-T01 | Pull request 46 is merged. On the owner's word the local moby branches `libnet-ilnp-dns-work` and `libnet-ilnp-dns-c01` are deleted. `libnet-ilnp-dns` stays, as the head of the fork's pull request 4. No code changed, so no case ran again | C01's patch files are at `dc53bbe`, C02's at the tip |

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
| M01-T01 | Derive NID and L64 from addresses | Complete | `637a21e4e7`, in C02 `1560889456` | R013, R014, R081 | No root needed. The preference constant comes with its first use, in M03. Since F016 no record for an address that is not unicast with more than link scope |

| Test ID | Class | Description | Expected test outcome | Task | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| DDNS-001 | Positive | `2001:db8:1140:1000:14:4fff:ff20:ee64` | L64 `2001:0db8:1140:1000`, NID `0014:4fff:ff20:ee64` | M01-T01 | Complete | Pass R081 | [Derivation](#derivation-evidence), [self review](#self-review-evidence) |
| DDNS-002 | Positive | A ULA address from Docker's default pool | L64 is the pool's /64, NID the low 64 bits | M01-T01 | Complete | Pass R081 | [Derivation](#derivation-evidence), [self review](#self-review-evidence) |
| DDNS-003 | Negative | An IPv4 address | No record | M01-T01 | Complete | Pass R081 | [Derivation](#derivation-evidence), [self review](#self-review-evidence) |
| DDNS-004 | Negative | IPv4-mapped `::ffff:192.0.2.1` | No record | M01-T01 | Complete | Pass R081 | [Derivation](#derivation-evidence), [self review](#self-review-evidence) |
| DDNS-005 | Negative | The zero `netip.Addr` | No record | M01-T01 | Complete | Pass R081 | [Derivation](#derivation-evidence), [self review](#self-review-evidence) |
| DDNS-006 | Boundary | Low 64 bits all ones | NID `ffff:ffff:ffff:ffff`, exact | M01-T01 | Complete | Pass R081 | [Derivation](#derivation-evidence), [self review](#self-review-evidence) |
| DDNS-007 | Boundary | Low 64 bits `::1` | NID `0000:0000:0000:0001` | M01-T01 | Complete | Pass R081 | [Derivation](#derivation-evidence), [self review](#self-review-evidence) |
| DDNS-008 | Boundary | Low 64 bits zero (subnet-router anycast) | No record | M01-T01 | Complete | Pass R081 | [Derivation](#derivation-evidence), [self review](#self-review-evidence) |
| DDNS-009 | Corner | A link-local `fe80::/64` address | No record | M01-T01 | Complete | Pass R081 | [Derivation](#derivation-evidence), [self review](#self-review-evidence) |
| DDNS-010 | Corner | An address with a zone, `%eth0` | Zone ignored, records as DDNS-001 | M01-T01 | Complete | Pass R081 | [Derivation](#derivation-evidence), [self review](#self-review-evidence) |
| DDNS-011 | Boundary | `fe7f:ffff:ffff:ffff:ffff:ffff:ffff:ffff`, the last address before the link-local range | L64 `fe7f:ffff:ffff:ffff`, NID `ffff:ffff:ffff:ffff` | M01-T01 | Complete | Pass R081 | [Derivation](#derivation-evidence), [self review](#self-review-evidence) |
| DDNS-012 | Boundary | `febf:ffff:ffff:ffff:ffff:ffff:ffff:ffff`, the last address of `fe80::/10` | No record | M01-T01 | Complete | Pass R081 | [Derivation](#derivation-evidence), [self review](#self-review-evidence) |
| DDNS-013 | Boundary | `fec0::1`, the first address after the range | L64 `fec0:0000:0000:0000`, NID `0000:0000:0000:0001` | M01-T01 | Complete | Pass R081 | [Derivation](#derivation-evidence), [self review](#self-review-evidence) |
| DDNS-014 | Negative | The loopback address `::1` | No record | M01-T01 | Complete | Pass R081 | [Derivation](#derivation-evidence), [self review](#self-review-evidence) |
| DDNS-015 | Negative | A multicast address, `ff02::1` | No record | M01-T01 | Complete | Pass R081 | [Derivation](#derivation-evidence), [self review](#self-review-evidence) |
| DDNS-016 | Negative | The unspecified address `::` | No record | M01-T01 | Complete | Pass R081 | [Derivation](#derivation-evidence), [self review](#self-review-evidence) |

### M02 register

[M02 Option and validation](docker-ilnp-dns-implementation-plan.md#m02-option-and-validation)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| M02-T01 | Add the option and stage 1 | Complete | `009c638379`, in C02 `a2cc9c526a` | R011, R015, R081 | Label `netlabel.ILNP`. On Windows the option set to true is rejected. DDNS-079, the values alone, needs no root |
| M02-T02 | Add stages 2 and 3 to `Controller.NewNetwork` | Complete | `009c638379`, in C02 `a2cc9c526a` | R011, R015, R081 | Stage 2 before the Swarm redirect, stage 3 after the IPAM release is deferred |
| M02-T03 | Test network create | Complete | `009c638379`, in C02 `a2cc9c526a` | R011, R015, R081 | Needs root: `make test-unit` only |

| Test ID | Class | Description | Expected test outcome | Task | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| DDNS-060 | Positive | Option `true`, IPv6 on, one /64 subnet | Created, records published | M02-T03 | Complete | Pass R081, and R082 through the API | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |
| DDNS-061 | Positive | Option `1` | As DDNS-060 | M02-T03 | Complete | Pass R081 | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |
| DDNS-062 | Negative | Option `true`, IPv6 off | Create fails at stage 2 | M02-T03 | Complete | Pass R081, and R082 through the API | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |
| DDNS-063 | Negative | Option `yes`, not a Go bool | Create fails at stage 1 | M02-T03 | Complete | Pass R081, and R082 through the API | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |
| DDNS-064 | Negative | Option `true`, bridge driver, scope Swarm | Create fails at stage 2, before the Swarm redirect and the "swarm is not active" error | M02-T03 | Complete | Pass R081, and R082 through the API | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |
| DDNS-065 | Boundary | IPv6 subnet /64 | Created | M02-T03 | Complete | Pass R081 | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |
| DDNS-066 | Boundary | IPv6 subnet /63 | Create fails at stage 2 | M02-T03 | Complete | Pass R081 | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |
| DDNS-067 | Boundary | IPv6 subnet /65 | Create fails at stage 2 | M02-T03 | Complete | Pass R081, and R082 through the API | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |
| DDNS-068 | Boundary | Two IPv6 subnets, a /64 and an /80 | Create fails at stage 2 | M02-T03 | Complete | Pass R081 | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |
| DDNS-069 | Corner | Option `false`, a /80 subnet | Created, no records | M02-T03 | Complete | Pass R081, and R082 through the API | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |
| DDNS-070 | Corner | Option absent | Created, no records, replies as DDNS-026 | M02-T03 | Complete | Pass R081 | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |
| DDNS-071 | Corner | Option `true`, IPv4 off | Created, records published | M02-T03 | Complete | Pass R081 | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |
| DDNS-072 | Corner | Option `true`, no subnet given, default pool of /64s (`daemon/daemon.go:1825-1834`) | Created: stage 3 passes. Records published | M02-T03 | Complete | Pass R081 | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |
| DDNS-073 | Corner | Option `true`, no subnet given, the only default IPv6 pool is one /80 | Stages 1 and 2 pass. Create fails at stage 3 | M02-T03 | Complete | Pass R081, and R082 through the API | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |
| DDNS-074 | Corner | After DDNS-073 fails, a create on the same controller without the option | Created with that /80. The failed create released its IPv4 and IPv6 pools | M02-T03 | Complete | Pass R081, and R082 through the API | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |
| DDNS-075 | Positive | A `--config-from` network. Its config-only network has option `true`, IPv6 on and a /64 | Both created, records published | M02-T03 | Complete | Pass R081 | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |
| DDNS-076 | Negative | A config-only network with option `yes` | Create of the config-only network fails at stage 1 | M02-T03 | Complete | Pass R081 | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |
| DDNS-077 | Negative | A `--config-from` network. Its config-only network has option `true` and an /80 | The config-only network is created. The network made from it fails at stage 2 | M02-T03 | Complete | Pass R081 | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |
| DDNS-078 | Negative | Option `true`, overlay driver, whose data scope is global | Create fails at stage 2 | M02-T03 | Complete | Pass R081 | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |
| DDNS-079 | Boundary | The value of the option alone, 14 rows a to n: `true`, `false`, `TRUE`, `t`, `0`; `on`, `2`, `tRuE`; the empty string, no options, other options only; a leading space, a trailing newline, a quote | On, off, or refused with "must be a boolean" and the value quoted, as `strconv.ParseBool` reads it | M02-T01 | Complete | Pass R081 | [Option validation](#option-validation-evidence), [self review](#self-review-evidence) |

### M03 register

[M03 Backend and replies](docker-ilnp-dns-implementation-plan.md#m03-backend-and-replies)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| M03-T01 | Add `ResolveILNP` to `DNSBackend` | Complete | `8db762c96e`, in C02 `1560889456` | R023, R026, R081 | On `*Sandbox` through a new `lookupName`, which also returns the network. On the Windows `*Network` it returns no address |
| M03-T02 | Add `handleILNPQuery` | Complete | `8db762c96e`, in C02 `1560889456` | R023, R024, R081, R087 | The size rule asks `Msg.Truncate` on a copy of the reply, and since F016 only for a reply that may not fit |
| M03-T03 | Test the replies | Complete | `8db762c96e`, `156feb753d`, in C02 `1560889456` | R023, R024, R025, R081, R086 | 34 reply rows, 4 on the order of the records, and 16 rows on a real sandbox. Every reply row compares the flags, the question, the class and the authority section. F004, F016 |

DDNS-042 was written in M00-T03 and failed there, as it had to. It
passes since M03-T02. Every case runs in the reply table. The cases
that depend on which network answers also run on a real `Sandbox`:
DDNS-040 and DDNS-041, as the plan asks, and DDNS-020, 023, 024, 026,
029, 030, 038 and 043.

| Test ID | Class | Description | Expected test outcome | Task | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| DDNS-020 | Positive | NID query | NOERROR, 1 NID answer, preference 10, TTL 600, 1 L64 additional, forwarded 0 | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-021 | Positive | L64 query | NOERROR, 1 L64 answer, 1 NID additional, forwarded 0 | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-022 | Positive | NID query over TCP | Records as DDNS-020 | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-023 | Positive | NID query for `<name>.<network>` | As DDNS-020 | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-024 | Positive | NID query for a network alias | As DDNS-020 | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-025 | Positive | NID query, name not Docker's, upstream answers NID with L64 additional | Upstream's answer and additional relayed, forwarded 1 | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-026 | Negative | NID query, Docker name on a network without the option | Empty NOERROR, forwarded 0 | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-027 | Negative | L32 query | Empty NOERROR, forwarded 0 | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-028 | Negative | LP query | Empty NOERROR, forwarded 0 | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-029 | Negative | NID query, the name has an IPv4 address only | Empty NOERROR, forwarded 0 | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-030 | Negative | NID query, name not Docker's, upstream answers NXDOMAIN | NXDOMAIN relayed, forwarded 1 | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-031 | Negative | AAAA query | AAAA answer as today, no ILNP record in additional | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-032 | Negative | A query | A answer as today, no ILNP record in additional | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-033 | Boundary | NID query, the answers fit in 512 bytes and the additional records do not | Every NID answer, additional empty, TC clear | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-034 | Boundary | NID query, the answers alone exceed 512 bytes | Truncated answer, TC set | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-035 | Boundary | As DDNS-034 with an EDNS buffer of 1232 | Every answer, TC clear | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-036 | Boundary | As DDNS-034 over TCP | Every answer and additional record | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-037 | Boundary | A reply that is exactly the size limit, and one a byte longer. At 512 bytes (rows a and b), and at an EDNS buffer of 513 (row c) | Whole reply at the limit. A byte over: additional dropped, TC clear | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-046 | Boundary | L64 query, the answers fit in 512 bytes and the additional records do not | Every L64 answer, additional empty, TC clear | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-047 | Boundary | L64 query, the answers alone exceed 512 bytes | Truncated answer, TC set | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-048 | Boundary | The 512-byte reply of DDNS-037, asked with an EDNS buffer of 100 | As DDNS-037a: 512 bytes is the least limit, the additional record stays | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-038 | Corner | NID query, an alias shared by three containers on one /64 | 3 NID answers, 1 L64 additional | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-039 | Corner | L64 query for the same alias | 1 L64 answer, 3 NID additional | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-040 | Corner | Name on two of the client's networks, the first with the option | Records from the first network only | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-041 | Corner | As DDNS-040, the first network without the option | Empty NOERROR: the first network decides, as for AAAA | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-042 | Corner | NID query for a Docker name, no upstream configured and forwarding off | Records as DDNS-020, never SERVFAIL | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-043 | Corner | NID query, the name in mixed case | Same reply as lower case | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-044 | Corner | NID query for a single-label name not Docker's, `ndots` set | Forwarded 1, as other types are today | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-045 | Corner | The backend returns a good address and two that fail derivation | Records for the good address only | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-049 | Negative | L32 query, name not Docker's, upstream answers NXDOMAIN | NXDOMAIN relayed, forwarded 1 | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-050 | Negative | NID query, name not Docker's, no upstream configured and forwarding off | SERVFAIL, as for every other type today | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-051 | Corner | NID query, the only address of the name is link-local | Empty NOERROR, forwarded 0 | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |
| DDNS-052 | Corner | Twenty replies for a name with ten addresses, and for an alias of three containers: the order of the records in the answer and in the additional section (rows a to d) | More than one order wherever a section has several records. One order for a single record | M03-T03 | Complete | Pass R081 | [Reply](#reply-evidence), [self review](#self-review-evidence) |

### M04 register

[M04 Spec and integration tests](docker-ilnp-dns-implementation-plan.md#m04-spec-and-integration-tests)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| M04-T01 | Update the documents | Complete | `d35745801f`, in C02 `451235ff9f` | R031, and the table in [integration](#integration-evidence) | 11 rows in `container-dns.md`, 4 in `network-common.md`. The Windows row is not backed by a run. F005 |
| M04-T02 | Add the integration tests | Complete | `36088b5718`, in C02 `7004263cb5` | R030, R032, R033, R082 | 5 DNS rows with containers, 8 API rows |

DDNS-060, 062, 063, 064, 067, 069, 073 and 074 belong to M02 and are
counted there. They also pass here through the API, in R030: that is
what the specification's rows about `POST /networks/create` rest on.

| Test ID | Class | Description | Expected test outcome | Task | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| DDNS-080 | Positive | A container queries NID and L64 for another on an ILNP network | The other's address, split as in D2 | M04-T02 | Complete | Pass R082 | [Integration](#integration-evidence), [self review](#self-review-evidence) |
| DDNS-081 | Negative | The same on a network without the option | Empty NOERROR for NID, AAAA still answers | M04-T02 | Complete | Pass R082 | [Integration](#integration-evidence), [self review](#self-review-evidence) |
| DDNS-082 | Boundary | An `--internal`, IPv6-only ILNP network | Records as DDNS-080, no SERVFAIL | M04-T02 | Complete | Pass R082 | [Integration](#integration-evidence), [self review](#self-review-evidence) |
| DDNS-083 | Corner | The named container is stopped, then started with a new address | No records while stopped, then the new address | M04-T02 | Complete | Pass R082 | [Integration](#integration-evidence), [self review](#self-review-evidence) |
| DDNS-084 | Corner | An ILNP network with no subnet given, then the daemon is restarted | The network is still there with the same subnet, records as DDNS-080 | M04-T02 | Complete | Pass R082 | [Integration](#integration-evidence), [self review](#self-review-evidence) |

### M05 register

[M05 Fork pull request](docker-ilnp-dns-implementation-plan.md#m05-fork-pull-request)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| M05-T01 | Shape the series | Complete | `a2cc9c526a` to `7004263cb5` | R034, R040, R041, and for C02 R081 to R085 | Four commits. Trailers and messages checked. The work commits were kept on `libnet-ilnp-dns-work`, and C01 on `libnet-ilnp-dns-c01`, until both local branches were deleted on 2026-12-29 |
| M05-T02 | Open the pull request | Complete | `7004263cb5` | The fork lists the branch at `7004263cb55a`, which is C02. The pull request is open, into `master`, and mergeable | Pushed on the owner's word of 2026-12-28. [Pull request 4](https://github.com/randomizedcoder/moby/pull/4) on the fork. Its description names the tool used and ends `Created with: Claude Code`. No pull request to `moby/moby` |

### M06 register

[M06 Pin, patches and Nix build](docker-ilnp-dns-implementation-plan.md#m06-pin-patches-and-nix-build)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| M06-T01 | Find the build | Complete | — | R005 | The nixpkgs `docker_29.moby` recipe with the source replaced. The plain `buildGoModule` fallback is not needed |
| M06-T02 | Pin and copy | Complete | Increment 8 of pull request 46 | R037, R039, R085, R091 | The source is fetched with `fetchgit`. The version names the pin. The package applies the patches with no fuzz: F015 |
| M06-T03 | Add `checks.test-upstream-moby` | Complete | Increment 8 of pull request 46 | R036, R038, R091 | No fuzz and no offset. Four tests under the race detector, each of which must have run: F015. The byte comparison with `git format-patch` is a run, R085: the sandbox has no clone of the fork |

### M07 register

[M07 Probe, kernel and guest](docker-ilnp-dns-implementation-plan.md#m07-probe-kernel-and-guest)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| M07-T01 | Let `ilnp-probe` take its DNS server and name | Complete | Increment 9 of pull request 46 | R043, R044, R045, R090, R095 | Flags `-dns` and `-name`, both checked: F011. `-dns system` reads `/etc/resolv.conf`. 86 `PROBE` rows, 24 of 25 mutations caught, the last one by the guest: R097 |
| M07-T02 | Add a Docker-capable kernel | Complete | Increment 10 of pull request 46 | R046, R047, R048, R049 | Accepted by `check-config.sh` from its configuration file and in the guest. The other kernels keep their derivations |
| M07-T03 | Add the guest | Complete | Increment 11 of pull request 46 | R049, R050, R078, R092, R093, R116 to R120 | Packages `ilnp-docker-vm` and `ilnp-docker-vm-check`. No network device. The kernel step is `ilnp-docker-kernel-check` since F009. Both guests share their check unit, with a time limit: F013. Their commands read the verdict through `ilnp-guest-check`, which fails a guest that does not end: F017 |

The `PROBE-NNN` rows are written in M07-T01 and added here then.
They are not part of the 81: 86 rows since the self review.

### M08 register

[M08 End to end and acceptance](docker-ilnp-dns-implementation-plan.md#m08-end-to-end-and-acceptance)

| Task | Deliverable | State | Commit or PR | Verification | Notes |
|---|---|---|---|---|---|
| M08-T01 | Assert the connections | Complete | Increment 12 of pull request 46 | R057, R092 | DDNS-090 to 093 and 095 pass in the guest. `-fallback` added to the probe: R054 to R056. DDNS-093 asks for a Nonce on every SYN: F012 |
| M08-T02 | Record the two observations | Complete | Increment 12 of pull request 46 | R057, R092 | DDNS-094 and 096 observed. R3 and R4 of the design carry the results |
| M08-T03 | Accept | Complete | Increment 13 of pull request 46 | R060 to R068, R078, R079, for C02 R081 to R094, and for `14ba04f` R116 to R120 | Every target of the matrix on C02 and ilnp-go `920ba2f`, after C01 and `12715f3`. The ilnp-go targets again on `14ba04f`, after F017. READMEs updated. macOS observations: R059, R094, R120 |

| Test ID | Class | Description | Expected test outcome | Task | Implementation | Execution | Evidence |
|---|---|---|---|---|---|---|---|
| DDNS-090 | Positive | A client connects to `server` by name with no fallback, 4-byte nonce. `tx off` on `eth0` of both containers. Once through `ilnpnet`, once through the socket options | Connected, `IPV6_ILNP_INFO` reports negotiated on both ends, bytes echoed, the SYN carries a destination option | M08-T01 | Complete | Pass R117, and R120 on macOS | [End to end](#end-to-end-evidence), [self review](#self-review-evidence), [second review](#second-review-evidence) |
| DDNS-091 | Positive | The same with a 12-byte nonce | As DDNS-090 | M08-T01 | Complete | Pass R117, and R120 on macOS | [End to end](#end-to-end-evidence), [self review](#self-review-evidence), [second review](#second-review-evidence) |
| DDNS-092 | Negative | The same client on a network without the option, no fallback. The server listens as in DDNS-090 | `ErrNotILNP`, and no SYN reaches the server | M08-T01 | Complete | Pass R117, and R120 on macOS | [End to end](#end-to-end-evidence), [self review](#self-review-evidence), [second review](#second-review-evidence) |
| DDNS-093 | Negative | A strict client to a plain listener on an ILNP network | Connection fails after the client offered a session: at least one SYN reached the server and every one carried a Nonce. An ordinary client reaches the same listener. This is the cost recorded under D1 | M08-T01 | Complete | Pass R117, and R120 on macOS | [End to end](#end-to-end-evidence), [self review](#self-review-evidence), [second review](#second-review-evidence) |
| DDNS-094 | Boundary | DDNS-090 without `tx off` on `eth0`: on neither container, on the client only, on the server only | Observed, not asserted: settles R3 | M08-T02 | Complete | Observed R117, and R120 on macOS | [End to end](#end-to-end-evidence), [self review](#self-review-evidence), [second review](#second-review-evidence) |
| DDNS-095 | Corner | DDNS-092 with a fallback dialer, to a plain listener | Ordinary IPv6 connection to the address in the AAAA record | M08-T01 | Complete | Pass R117, and R120 on macOS | [End to end](#end-to-end-evidence), [self review](#self-review-evidence), [second review](#second-review-evidence) |
| DDNS-096 | Corner | DDNS-090 with `nf_conntrack_checksum` on, then off, in the guest and in both containers | Observed, not asserted: settles R4 | M08-T02 | Complete | Observed R117, and R120 on macOS | [End to end](#end-to-end-evidence), [self review](#self-review-evidence), [second review](#second-review-evidence) |
