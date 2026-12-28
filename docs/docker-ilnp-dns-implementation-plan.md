# Docker ILNP DNS implementation plan

**Goal** — One container reaches another over ILNP by name: Docker's
embedded DNS publishes NID and L64 records on a network that asks for
them, and a Nix check proves it on the ILNP kernel with the patched
daemon.

Start with [M00](#m00-baseline-and-decisions). Use the
[design](docker-ilnp-dns-design.md) for what to build and why. Record
progress only in the
[implementation status](docker-ilnp-dns-implementation-status.md). The
checklists here define work. Their IDs remain stable across revisions.

## Work order

The **Needs** column gives the dependency graph. M06-T01, the build
spike, needs only M00 and can run beside the moby work.

| Phase | Needs | Owner | Tasks | Cases |
|---|---|---|---|---|
| [M00 Baseline and decisions](#m00-baseline-and-decisions) | — | moby and ilnp-go | 3 | — |
| [M01 Record derivation](#m01-record-derivation) | M00 | moby | 1 | 16 |
| [M02 Option and validation](#m02-option-and-validation) | M00 | moby | 3 | 20 |
| [M03 Backend and replies](#m03-backend-and-replies) | M01 M02 | moby | 3 | 33 |
| [M04 Spec and integration tests](#m04-spec-and-integration-tests) | M03 | moby | 2 | 5 |
| [M05 Fork pull request](#m05-fork-pull-request) | M04 | moby | 2 | — |
| [M06 Pin, patches and Nix build](#m06-pin-patches-and-nix-build) | M05 | ilnp-go | 3 | — |
| [M07 Probe, kernel and guest](#m07-probe-kernel-and-guest) | M06 | ilnp-go | 3 | — |
| [M08 End to end and acceptance](#m08-end-to-end-and-acceptance) | M07 | ilnp-go | 3 | 7 |

There are **23 tasks** and **81 cases**. The cases are the rows of the
design's [test case catalogue](docker-ilnp-dns-design.md#test-case-catalogue).
This plan does not repeat them: the
[status record](docker-ilnp-dns-implementation-status.md#registers)
lists each one with its task and verdict.

**moby** means the fork, `randomizedcoder/moby`, in a git worktree of
`~/Downloads/moby`. **ilnp-go** means this repository. Moby paths below
are relative to `daemon/libnetwork/` unless they start with `daemon/`,
`integration/` or `contrib/`. The DNS spec is
`daemon/libnetwork/docs/spec/container-dns.md`.

## Rules for the work

| Where | Rule |
|---|---|
| moby | Work in a separate worktree. The main checkout has other branches, worktrees and untracked files that are not part of this work |
| moby | A recorded run uses a second, clean checkout of the commit under test. The development container mounts the directory `make` runs in, so a run in the working tree tests whatever is on disk at that moment |
| moby | `make` targets take `BIND_GIT=1` in a git worktree, so the shared git directory is mounted too (`Makefile:103-107`). `make validate` needs `VALIDATE_ORIGIN_BRANCH` set to the pin, or it fetches `moby/moby` |
| moby | Every commit has a `Signed-off-by` trailer for Dave Seddon. No `Co-Authored-By` trailer for an AI. Subjects start with `libnetwork:` and are imperative. No issue or pull request numbers in commit messages |
| moby | Commits are atomic: each one builds and passes its own tests |
| moby | `vendor/` is not edited by hand. This change needs no vendor change |
| moby | New integration tests go in `integration/`, not `integration-cli` |
| ilnp-go | Feature branch and pull request per change, never a commit to `main` |
| Both | No lint ignores. Fix the code instead |
| ilnp-go | Shell scripts are `pkgs.writeShellApplication` with their tools in `runtimeInputs`. No Python |
| Both | Nothing is pushed or opened as a pull request on the fork until the owner says so ([M05](#m05-fork-pull-request)) |

## How to implement a row

Every unit test is table-driven. One table per unit under test, one
subtest per row.

| Field | Rule |
|---|---|
| `description` | Starts with the case ID, then says what the row tests: `"DDNS-073 no subnet, default pool is one /80"`. It is the subtest name, so a failure names its catalogue row |
| `expected` | The whole expected outcome as a value the test compares, not a comment. For a reply: rcode, answers, additional records, TC bit, queries forwarded. For network create: created or not, and the stage that rejects |
| Inputs | Named for what they are (`query`, `backend`, `options`), never positional |

| Classification | Rule for test authors |
|---|---|
| Positive | Assert the full expected value, not only the absence of an error |
| Negative | Passes only on the specified rejection. A create that fails for another reason, or at another stage, is a failure of the test |
| Boundary | Keep both sides of the edge as separate rows (/63, /64, /65) |
| Corner | State the starting condition in the description. Fresh fixture per row unless the row says it follows another (DDNS-074 follows DDNS-073) |
| Observed | DDNS-094 and DDNS-096 record what happened and assert nothing. They never count as passed |

- A row is never skipped to make a suite pass. A row that cannot run
  where the suite runs is recorded as not run, with the reason.
- An ID that runs at two layers counts once and must pass at both.
- The class column of each table must keep at least one row of every
  class. Check it when rows are added.

## Where each test runs

| Tests | Needs | Command |
|---|---|---|
| Derivation, replies | Nothing: no root, no namespace | `go test -run` by test name in the worktree, `make test-unit`, and `checks.test-upstream-moby` in the Nix sandbox. Without root the package cannot run whole: `TestDNSIPQuery` fails and `TestDNSProxyServFail` then hangs |
| Option validation, sandbox backend | Root: they create a network namespace | `make test-unit` (moby's development container) |
| Integration | A daemon and containers | `make test-integration` |
| End to end | The ILNP kernel | `nix run path:.#ilnp-docker-vm-check` |

`make` targets in moby run inside its development container, so they
need Docker on the development machine.

## M00 Baseline and decisions

**moby and ilnp-go** · Start here

- [ ] **M00-T01** Close the open questions. Record an answer for each of the design's four [questions](docker-ilnp-dns-design.md#decided-questions) and for the git author of the moby commits. Until answered, work to the proposals: `com.docker.network.ilnp`, base `master`, TTL 600, empty replies on every network. Update the design in the same pull request as the answer.
- [ ] **M00-T02** Make the worktree and the baseline. Branch `libnet-ilnp-dns` from the pinned commit in a new worktree. Run the existing resolver tests untouched. Record the Go version, how the tests were run, and which resolver tests pass without root.
- [ ] **M00-T03** Record today's behaviour as a test. Write DDNS-042 first, against the unchanged resolver: an NID query for a Docker name with no upstream. It must fail, reporting SERVFAIL. Keep the output as the baseline.

**Exit check** — The untouched resolver tests pass. DDNS-042 fails for the stated reason. The main checkout's `git status` is the same as before.

```sh
git -C ~/Downloads/moby worktree add "$WORKTREE" -b libnet-ilnp-dns 02a6a8329638
cd "$WORKTREE" && go test -count=1 -run 'TestReplySERVFAIL|TestProxyNXDOMAIN' ./daemon/libnetwork
```

## M01 Record derivation

**moby** · Requires [M00](#m00-baseline-and-decisions)

- [ ] **M01-T01** Derive NID and L64 from addresses. A pure function in a new `resolver_ilnp.go`, with its table in `resolver_ilnp_test.go`. It follows [D2](docker-ilnp-dns-design.md#d2-deriving-the-records): high 64 bits to L64, low 64 bits to NID, no record for IPv4, IPv4-mapped, link-local or a zero NID, each value once.

**Exit check** — DDNS-001 to DDNS-016 pass without root.

```sh
go test -count=1 -run TestILNPRecords ./daemon/libnetwork
```

## M02 Option and validation

**moby** · Requires [M00](#m00-baseline-and-decisions)

- [ ] **M02-T01** Add the option and stage 1. A constant beside `netlabel/labels.go:50`. An accessor on `Network` in `network_unix.go`, and one in `network_windows.go` that rejects a true value. Call it from `validateConfiguration` beside `validateAdvertiseAddrConfig` (`network.go:557`).
- [ ] **M02-T02** Add stages 2 and 3 to `Controller.NewNetwork`. Stage 2 after the `--config-from` settings are applied and before the Swarm redirect (`controller.go:597-618`). Stage 3 after `ipamAllocate` and its `defer`, before `addNetwork` (`:636-669`). One function holds the prefix rule for both.
- [ ] **M02-T03** Test network create. One table through `Controller.NewNetwork` on a test controller. Rows on default pools build the controller with their own `OptionDefaultAddressPoolConfig`. DDNS-074 runs on the controller DDNS-073 just used.

**Exit check** — DDNS-060 to DDNS-078 pass, and DDNS-079 without root. Each failing row is rejected at the stage the catalogue names, and the error names the option. After DDNS-073, DDNS-074 gets the same /80.

```sh
BIND_GIT=1 make test-unit TESTDIRS=./daemon/libnetwork TESTFLAGS='-test.run TestILNPNetworkOption'
```

## M03 Backend and replies

**moby** · Requires [M01](#m01-record-derivation) and [M02](#m02-option-and-validation)

- [ ] **M03-T01** Add `ResolveILNP` to `DNSBackend` (`resolver.go:31-51`). Implement it on `*Sandbox`, following the network order of `ResolveName` (`sandbox.go:444-545`), and on `*Network` for Windows, which returns no addresses. Update `noopDNSBackend` (`resolver_test.go:218-228`) and any other implementation the compiler finds.
- [ ] **M03-T02** Add `handleILNPQuery`. Four cases in the `serveDNS` switch (`resolver.go:402-415`) for NID, L64, L32 and LP. Replies as [D4](docker-ilnp-dns-design.md#d4-replies), size rule as [D5](docker-ilnp-dns-design.md#d5-ttl-and-size). A Docker name is never forwarded.
- [ ] **M03-T03** Test the replies. One table in `resolver_test.go` with `tstwriter`, a fake backend and an upstream that counts queries. DDNS-040 and DDNS-041 also run against a real `Sandbox` on two networks, since the first-network rule lives in the backend.

**Exit check** — DDNS-020 to DDNS-052 pass. DDNS-042, red since M00, is green. Every resolver test that passed at the baseline still passes.

```sh
go test -count=1 -run 'TestILNP|TestReplySERVFAIL|TestProxyNXDOMAIN' ./daemon/libnetwork
BIND_GIT=1 make test-unit TESTDIRS=./daemon/libnetwork
```

## M04 Spec and integration tests

**moby** · Requires [M03](#m03-backend-and-replies)

- [ ] **M04-T01** Update the documents. New rows in `docs/spec/container-dns.md` for each row of D4, row `:125` reworded, and the option documented beside the other `com.docker.network.*` options ([D6](docker-ilnp-dns-design.md#d6-documentation-in-moby)).
- [ ] **M04-T02** Add the integration tests in `integration/networking/`: DDNS-080 to DDNS-084. One table; the containers query with a DNS client the test image already has.

**Exit check** — The five rows pass against a real daemon, and moby's own checks pass on the branch.

```sh
BIND_GIT=1 make test-integration TEST_FILTER=TestILNP
BIND_GIT=1 VALIDATE_ORIGIN_BRANCH=02a6a8329638 make validate
```

## M05 Fork pull request

**moby** · Requires [M04](#m04-spec-and-integration-tests)

- [ ] **M05-T01** Shape the series. Four commits: the option and its validation, the resolver change with its tests, the spec rows, the integration test. Check each commit builds and passes its tests on its own, and carries the sign-off.
- [ ] **M05-T02** Open the pull request. Push `libnet-ilnp-dns` to `randomizedcoder/moby` and open a pull request into its `master`. The description says which tools were used and ends `Created with: Claude Code`. Ask the owner before pushing.

**Exit check** — The pull request is open on the fork, and nothing was sent to `moby/moby`. Every commit passes `git log --format=%B` inspection for the trailer rules.

```sh
git rebase --exec 'go build ./daemon/... && go test -count=1 -run TestILNP ./daemon/libnetwork' 02a6a8329638
git log --format='%h %s%n%(trailers)' 02a6a8329638..HEAD
```

## M06 Pin, patches and Nix build

**ilnp-go** · Requires [M05](#m05-fork-pull-request). M06-T01 needs only [M00](#m00-baseline-and-decisions)

- [ ] **M06-T01** Find the build. Build the fork's `master` at the pin, unpatched, with Nix. First try the nixpkgs `docker_29` recipe with the moby source replaced. If it does not build `master`, use a plain `buildGoModule` of `cmd/dockerd` and `cmd/docker-proxy` with `vendorHash = null`. Record which, and why.
- [ ] **M06-T02** Pin and copy. Add key `moby` to `upstream/pins.json` (`url`, `rev`, `branch`, `hash`). Export the series with `git format-patch` into `upstream/patches/moby/`. Add `nix/upstream/moby.nix` after `nix/upstream/pdns.nix`, wired in `nix/upstream/default.nix`: package `moby-patched`, Linux only. Document it in `upstream/README.md`.
- [ ] **M06-T03** Add `checks.test-upstream-moby`. The patches apply with no fuzz, and the derivation and reply tests pass in the sandbox. The patch files are the same bytes as a fresh `git format-patch` of the branch.

**Exit check** — The patched daemon builds from the pin, and the ordinary flake checks pass without KVM.

```sh
nix build path:.#moby-patched --no-link --print-out-paths -L
nix flake check path:. -L
```

## M07 Probe, kernel and guest

**ilnp-go** · Requires [M06](#m06-pin-patches-and-nix-build)

- [ ] **M07-T01** Let `ilnp-probe` take its DNS server and name. Today both are fixed (`cmd/ilnp-probe/main_linux.go:236-239`, `:274-275`). Add flags whose defaults are the present values, so the labs do not change. A table-driven test covers the flags, with positive, negative, boundary and corner rows written in this task as `PROBE-NNN`.
- [ ] **M07-T02** Add a Docker-capable kernel. A new option in `nix/kernel/ilnp.nix` and a new variant in `nix/kernel/default.nix`: bridge, netfilter NAT, connection tracking and the cgroup controllers on top of the `vm` kernel. The existing kernels keep their derivation paths. Accept it when moby's `contrib/check-config.sh` reports nothing missing under "Generally Necessary" in the guest.
- [ ] **M07-T03** Add the guest. A second guest beside `ilnp-vm` (`nix/vm/`): `virtualisation.docker` with `moby-patched`, images built by `dockerTools` and loaded at boot, the probes inside the images. Packages `ilnp-docker-vm` and `ilnp-docker-vm-check`, the second passing only on a `PASS` line from the guest's console. The guest keeps no network interface.

**Exit check** — The guest boots on the new kernel, `docker info` answers, and a container from a loaded image runs. The existing guests and labs are unchanged.

```sh
go test -count=1 ./cmd/ilnp-probe
nix build path:.#ilnp-vm-kernel --no-link --print-out-paths   # same path as before
nix run path:.#ilnp-docker-vm
```

## M08 End to end and acceptance

**ilnp-go** · Requires [M07](#m07-probe-kernel-and-guest)

- [ ] **M08-T01** Assert the connections. DDNS-090 to DDNS-093 and DDNS-095 in the guest check: two containers, a strict connection by name with 4-byte and 12-byte nonces, and the three ways it must not or need not be ILNP.
- [ ] **M08-T02** Record the two observations. DDNS-094, without `tx off`, and DDNS-096, with `nf_conntrack_checksum` on and off. Write the results into the design's [R3 and R4](docker-ilnp-dns-design.md#limits-and-risks).
- [ ] **M08-T03** Accept. Reconcile all 81 cases against one candidate: one moby commit, one patch set, one ilnp-go commit. Update `nix/README.md`, `upstream/README.md` and the root `README.md`. Run the guest once on macOS and record the result as an observation.

**Exit check** — The check exits 0 on the candidate, and every case has a verdict and evidence in the status record.

```sh
nix run path:.#ilnp-docker-vm-check
nix flake check path:. -L
```

## Target matrix

| Target | Workload | Acceptance |
|---|---|---|
| `go test ./daemon/libnetwork` in the worktree | Derivation, reply and option value tables | DDNS-001 to 016, 020 to 052 and 079 pass with no skips |
| `make test-unit TESTDIRS=./daemon/libnetwork` | The above, option validation, the sandbox backend | DDNS-060 to 078 pass. No test that passed at the baseline fails |
| `make test-integration TEST_FILTER=TestILNP` | A real daemon and containers | DDNS-080 to 084 pass |
| `checks.test-upstream-moby` | The patch copy against the pin | Patches apply with no fuzz. The sandbox tests pass |
| `ilnp-docker-vm-check` | The patched daemon on the ILNP kernel | DDNS-090 to 093 and 095 pass. DDNS-094 and 096 have recorded observations |
| `nix flake check path:.` | Everything else in this repository | Passes as before |

## Final verification

Run every target on one candidate and record its identifiers. An
incomplete required run prevents acceptance. A retry never replaces a
failure: record both runs and link a finding.

Save the first failing assertion, the expected and actual values and the
exact command in the
[status record](docker-ilnp-dns-implementation-status.md#findings). Fix
at the lowest layer that reproduces the failure, add a row there, then
rerun the original case.

Close the work only after reconciling all 23 tasks and 81 cases against
the evidence, with the two observations recorded.
