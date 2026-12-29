# Nix

`flake.nix` lists the systems. `nix/default.nix` builds every output for
one system from the files below.

- To build or run something, go to [Targets](#targets) and [Checks](#checks).
- To change the Nix code, read [How the Nix code fits together](#how-the-nix-code-fits-together).
- To try the ILNP kernel in one virtual machine, on macOS too, go to
  [ILNP VM](#ilnp-vm).
- The handover lab's manual starts at [Linux handover lab](#linux-handover-lab).

> This repository uses SHA-256 git objects, which Nix's libgit2 cannot open.
> Use `path:.` flake refs (`nix build path:.#…`); a bare `.` fails with
> `unknown object format 'sha256'`. `path:` also includes untracked files.

## How the Nix code fits together

```text
flake.nix              the systems; calls nix/default.nix once for each
nix/
  default.nix          the scope, and the merge of every module's outputs
  versions.nix         pinned tools, the Go version, the Go vendor hash
  devshell.nix         `nix develop`: the tool list and `ilnp-help`
  lib/                 builders: goSource, goModules, mkGoBinary,
                       mkGoCheck, mkLoggedCheck
  binaries.nix         the cmd/<name> binaries
  checks/              static analysis
  tests/               Go tests
  fuzz-all.nix         the fuzz script and its smoke check
  apps/                dns-test-server, pdns-test-server, upstream-checkout
  cross-targets.nix    the cross target table
  cross.nix            the packages and checks generated from it
  upstream/            patched x/net, Go and PowerDNS, and their checks
  kernel/              the guest kernels of the handover lab
  microvms/            the handover lab: guests, runner, suites, reports
  vm/                  `ilnp-vm`: one NixOS guest on the ILNP kernel, and
                       `ilnp-docker-vm`, the same with the patched Docker
  scripts/             shell scripts and config templates the files above read
```

### The scope

No file under `nix/` imports another module. Each file is a function, and
its argument list names what it needs. `nix/default.nix` keeps one
attribute set, `scope`, and `call` passes a file each argument it names:

```nix
# nix/fuzz-all.nix asks for four things …
{ pkgs, lib, versions, mkGoCheck }: …

# … and nix/default.nix supplies them from `scope`.
fuzzAll = call ./fuzz-all.nix { };
```

A name that is not in `scope` stops evaluation with the file and line that
asked for it. `call` is `lib.callPackageWith scope`, the function behind
`callPackage` in nixpkgs.

| Name | What it is |
|---|---|
| `pkgs`, `lib` | nixpkgs for this system |
| `src` | the repository, unfiltered |
| `host` | what this system can run: `isLinux`, `isDarwin`, `kvm` (x86_64 Linux) |
| `versions` | `versions.nix`: the pinned tools |
| `pins`, `fetchPin` | `upstream/pins.json`: the upstream sources the patch series apply to; `fetchPin "linux"` fetches one |
| `goSrc` | the repository without docs and Nix, so Go checks stay cached across those edits |
| `goModules` | the vendored module tree; `goModules.vendoredSource` is the source with `vendor/` in place |
| `mkGoBinary`, `mkGoCheck`, `mkLoggedCheck` | builders: one `cmd/` binary, one sandboxed Go check, one sandboxed check that keeps its log |
| `microvm` | the [microvm.nix](https://github.com/astro/microvm.nix) flake, the one input besides nixpkgs; `null` outside the flake |
| `guest` | the scope of the Linux system `ilnp-vm` boots: this scope on Linux, the `aarch64-linux` one on macOS |
| `binaries`, `staticChecks`, `goTests`, `fuzzAll`, `tools`, `cross`, `upstream`, `kernel`, `lab`, `vm` | the modules below |
| `call`, `callWith` | for a module that calls files of its own |

### Modules

A module is a file that returns its own flake outputs:

```nix
{
  packages = { … };   # nix build path:.#<name>
  checks = { … };     # nix flake check
  apps = { … };       # nix run path:.#<name>; the values are packages
}
```

All three are optional. `nix/default.nix` merges them over the module
list, and two modules that use the same name are an error. A module may
return more for other modules to read: `binaries.packages.ilnp-trace`,
`upstream.pdnsPatched`, `kernel.kernels.enabled`.

A module decides for itself where it works, with `host`, and leaves out
what does not work on this system. Its row in [Platforms](#platforms) says
why.

`callPackageWith` adds `override` and `overrideDerivation` to a set it
returns. A module therefore keeps its outputs under `packages`, `checks`
and `apps`, and never returns a bare set of derivations.

### Lab wiring

`nix/kernel` and `nix/microvms` each add names of their own on top of the
scope, with `callWith`. Only the files in that directory see them.

| In | Name | What it is |
|---|---|---|
| `kernel/` | `patchSeries` | the reviewed Linux series, checked against its checksums and commit list |
| `microvms/` | `stock`, `enabled`, `disabled`, `kunitKernel` | the guest kernels |
| | `configOf` | a kernel's `.config` path |
| | `handover` | the lab runner on the enabled kernel |
| | `normal`, `kunit` | the matrix of that runner, and of the runner on the KUnit kernel: one cached derivation per live run, as in `normal.mode "tcp" null` or `kunit.variant "MULTI-001-go-4"` |
| | `matrixFor` | the matrix of any other runner (the sanitizer builds use it) |
| | `live` | the lock every live run holds, and the campaign's run id |
| | `reportScripts` | the Python the report steps run |
| | `campaignGoCheck`, `scapy` | host-side checks that carry the campaign's run id |
| | `suites`, `wire`, `debugBuilds` | the suites, for the campaigns that combine them |
| | `trace`, `reference` | `ilnp-trace`, and the published 4.9.52 binaries |

A suite is three layers, and an edit reruns only the layers that read it:

| Layer | Built from | Rerun by an edit to |
|---|---|---|
| Kernel | `kernel/ilnp.nix`, the pin, the patch series | the series or the kernel config |
| Live run (one per mode or scenario) | the runner: kernels, guest images, `runner.py` and the scripts `handover.nix` lists | those scripts, a kernel, or the run's arguments |
| Report | the live runs, `reportScripts`, the [test plan](../docs/linux-ilnp-testing-implementation-plan.md) | any `nix/microvms/*.py` that is not a test, or the test plan |

Editing a `.nix` file or a test leaves all three cached, unless the edit
changes what one of them is built from.

### Recipes

| To add | Do |
|---|---|
| A command under `cmd/` | Add its name in `binaries.nix` |
| A check | Add an attribute in `checks/default.nix` (static analysis) or `tests/default.nix` (Go tests); use `mkGoCheck` for anything that runs `go` |
| A cross target | Add a row in `cross-targets.nix` |
| A tool for the dev shell | Add it to `devTools` in `devshell.nix` |
| A tool a check uses too | Pin it in `versions.nix`, and name `versions` in the arguments of the file that uses it |
| A module | Write a file that returns `{ packages, checks, apps }`, then add it to `scope` and to `modules` in `default.nix` |
| A lab suite | Write `nix/microvms/<suite>.nix`, naming `normal` or `kunit` for its runs and `reportScripts` for its report; add it to `suites` in `nix/microvms/default.nix`, which also links it into `test-ilnp-extended`; add a row to [Targets](#targets) |
| A platform limit | Wrap the outputs in `lib.optionalAttrs host.isLinux { … }` in the module, and add a row to [Platforms](#platforms) |

To see that a change to the Nix code did not change what is built, compare
a derivation path before and after:

```sh
nix eval --raw path:.#packages.x86_64-linux.handover-enabled.drvPath
```

## Platforms

The flake has outputs for three systems. A target that cannot work on a
system is absent there, so `nix flake check path:.` passes on each.

| Output | `x86_64-linux` | `aarch64-linux` | `aarch64-darwin` |
|---|:-:|:-:|:-:|
| Dev shell, `ilnp-lookup`, `ilnp-trace`, `fuzz-all`, `dns-test-server`, `upstream-checkout` | ✓ | ✓ | ✓ |
| `x-net-patched`, `go-patched`, `vendoredSource` | ✓ | ✓ | ✓ |
| Every [check](#checks) except `test-pdns-ilnp`, `test-upstream-moby` and the emulated tests | ✓ | ✓ | ✓ |
| [Cross targets](#cross-targets): `ilnp-go-<target>`, `cross-vet-<target>` | ✓ | ✓ | ✓ |
| Emulated tests `test-go-unit-<target>` | ✓ | ✓ | — |
| `ilnp-probe` | ✓ | ✓ | — |
| `pdns-patched`, `pdns-test-server`, `test-pdns-ilnp` | ✓ | ✓ | — |
| `moby-patched`, `test-upstream-moby` | ✓ | `moby-patched` built, the check not tried | — |
| `handover-baselines` | ✓ | ✓ | — |
| [ILNP VM](#ilnp-vm): `ilnp-vm`, `ilnp-vm-check` | ✓ | built, not booted | ✓ |
| [Docker guest](#with-docker): `ilnp-docker-vm`, `ilnp-docker-vm-check` | ✓ | built, not booted | ✓ |
| `ilnp-vm-kernel`, `ilnp-docker-kernel` | ✓ | ✓ | — |
| Kernels and the [handover lab](#linux-handover-lab) (`handover-*`, `test-handover-*`, `test-ilnp-*`) | ✓ | — | — |

- **`ilnp-probe`** drives the Linux ILNP socket options; its sources are
  all `_linux.go`. On macOS `ilnpnet` builds with a stub that reports the
  options as unsupported, and the dev shell omits `iproute2`.
- **The emulated tests** run under qemu-user, which runs Linux binaries on
  a Linux host.
- **PowerDNS** is marked broken on macOS in nixpkgs.
- **`handover-baselines`** unpacks Linux trees, which hold file names that
  differ only by case. The default macOS file system folds case.
- **The ILNP VM** is a Linux guest, so on macOS its packages are
  `aarch64-linux` builds and need a [Linux builder](#on-macos).
  `ilnp-vm-kernel` is that kernel alone, a Linux package. On
  `aarch64-linux` the guest is the one macOS boots; its QEMU runner has
  not been run.
- **The handover lab** boots x86_64 guests under KVM.

On macOS the Go checks run with `__darwinAllowLocalNetworking`, because
the tests and the DNS servers they query listen on loopback.

## Cross targets

Go cross-compiles with the pinned toolchain (`GOOS`/`GOARCH`, cgo off), so
every system above builds every target and needs no cross C compiler.
`cross-targets.nix` is the table; a row there adds the outputs.

| Target | `GOOS`/`GOARCH` | Why |
|---|---|---|
| `linux-riscv64` | linux/riscv64 | RISC-V |
| `linux-arm64` | linux/arm64 | 64-bit Arm on every x86_64 run |
| `linux-s390x` | linux/s390x | Big-endian: a codec that reads the host byte order fails here |
| `darwin-arm64` | darwin/arm64 | A macOS build break shows on a Linux host |

| Output | What |
|---|---|
| `nix build path:.#ilnp-go-<target>` | Every `cmd/` binary the target has, in `./result/bin` (`ilnp-probe` on Linux targets only) |
| `checks.<system>.cross-vet-<target>` | `go vet`, with and without the `integration` tag, and every test binary links |
| `checks.<system>.test-go-unit-<target>` | `go test ./...` with each test binary run by `qemu-<arch>`. Linux hosts, Linux targets |

The test binaries are static, so qemu-user runs them inside the build
sandbox without a target root file system. qemu-user answers a socket
option it does not know by itself, without asking the kernel, so under it
the ILNP options report unsupported on any kernel. The kernel lab stays
x86_64 only.

## ILNP VM

One NixOS guest on the ILNP kernel, for a machine that cannot run the
[handover lab](#linux-handover-lab) and for trying the socket options by
hand. `nix/vm` builds it with [microvm.nix](https://github.com/astro/microvm.nix).

| Host | Hypervisor | Guest |
|---|---|---|
| Apple silicon macOS | vfkit, on Apple's Virtualization framework | arm64 Linux |
| x86_64 Linux | QEMU with KVM | x86_64 Linux |

```sh
nix run path:.#ilnp-vm         # a root shell on the console; `poweroff` leaves
nix run path:.#ilnp-vm-check   # runs `ilnp-check`, powers off, exits 0 on a pass
```

`ilnp-check` runs what the lab runs inside one guest, between network
namespaces: each of the 28 [socket contract](#socket-contract-tests) cases
in a fresh pair, then the [namespace tests](#session-and-isolation-tests)
(`--mode stress` in the lab) with 4 and 12 byte nonces. Its last line is
the verdict:

```text
ilnp-check: Linux 7.4.0 aarch64
ilnp-check: CONFIG_IPV6_ILNP=y
…
ilnp-check: PASS (28 socket cases, namespace runs with 4 and 12 byte nonces)
```

`ilnp-vm-check` reads that line from the console, because a hypervisor's
exit status says nothing about what ran in the guest. The line alone is
not a pass either: the guest must then power off by itself. A guest
that reports and hangs, or whose hypervisor fails, fails the check
(`nix/vm/guest-check.sh`).

The guest keeps no state and changes nothing on the host:

- The root file system is memory. `/nix/store` is the host's, read only
  (virtiofs on macOS, 9p on Linux).
- There is no network device. The tests run between namespaces inside the
  guest, and on macOS no `vmnet` interface appears.
- It has 2 CPUs and 1 GB of memory. No file is left in the directory it
  starts from.

A handover between prefixes needs a router and a second machine. That
stays in the lab, on x86_64 Linux with KVM.

### On macOS

The guest is Linux, so its kernel and system are `aarch64-linux` builds,
and Nix needs a Linux builder for them: nix-darwin's
`nix.linux-builder.enable = true`, the Linux builder of Determinate Nix,
or a remote `aarch64-linux` machine in `builders`. Without one the build
stops with
`a 'aarch64-linux' with features {} is required to build …`.

- The first run compiles the kernel, which no binary cache holds: about
  nine minutes through a three-job builder. Later runs start at once.
- The guest boots in about six seconds, and `ilnp-vm-check` takes about
  18 seconds in all.
- vfkit comes from nixpkgs. Nothing is installed.
- vfkit's console needs a terminal. `ilnp-vm-check` borrows one from
  `script(1)` when it has none, for example under `ssh` without `-t`.

### On Linux

QEMU boots the guest on its `microvm` machine, with read/write access to
`/dev/kvm`. On a busy 24-core host `ilnp-vm-check` takes about a minute,
most of it NixOS starting over 9p.

On `aarch64-linux` the outputs build, as the same guest macOS boots, but
QEMU has not run it there.

### In the guest

| Command | What |
|---|---|
| `ilnp-check` | The checks above |
| `ilnp_tcp` | The C probe from the patched tree: `ilnp_tcp server\|client <address> 4\|12`, and `ilnp_tcp abi` lists the socket cases |
| `ilnp-lookup`, `ilnp-trace` | As on the host |
| `ilnp-probe` | The Go probe. Its client looks a name up and dials it: by default the lab's name, through a server on 127.0.0.1:5353. `-dns` and `-name` give another server and name, and `-fallback` lets the `-ilnpnet` client use ordinary IPv6 when the name has no ILNP records: it then prints `ordinary` and the address, which must be the one on the command line. With an address alone, use `ilnp_tcp` |
| `ip`, `ethtool`, `tcpdump` | For the namespaces below |
| `zcat /proc/config.gz` | The kernel's configuration |

One ILNPv6 connection by hand, between two namespaces:

```sh
ip netns add left; ip netns add right
ip link add vleft netns left type veth peer name vright netns right
ip -n left link set vleft up; ip -n right link set vright up
ip -n left addr add 2001:db8:1::1/64 dev vleft nodad
ip -n right addr add 2001:db8:1::2/64 dev vright nodad
ip netns exec left ethtool -K vleft tx off
ip netns exec right ethtool -K vright tx off

ip netns exec right tcpdump -ni vright -c 2 -v 'ip6 and not icmp6' &
ip netns exec right ilnp_tcp server 2001:db8:1::2 4 &
echo hello | ip netns exec left ilnp_tcp client 2001:db8:1::2 4
```

The client prints `connected` once `IPV6_ILNP_INFO` reports a negotiated
session, then the echo. tcpdump shows the Nonce destination option on the
SYN and on its reply:

```text
IP6 (… next-header DSTOPT (60) …) 2001:db8:1::1 > 2001:db8:1::2: DSTOPT (unknown opt-type 0x8b len=4) 38632 > 9002: Flags [S], cksum 0xf2da (incorrect -> 0x9766) …
```

tcpdump calls the checksum incorrect because an ILNP checksum leaves the
locators out. `tx off` is needed: the lab turns checksum offload off as
well, and the series [makes no claim](../docs/linux-ilnp-implementation-status.md)
about offloads. Without it the connection times out.

### The kernel

`nix build path:.#ilnp-vm-kernel` is the guest's kernel alone, on Linux.
It is the pinned Linux with the same reviewed patch series as the lab's
`handover-enabled`, and differs only in configuration: the architecture's
`defconfig`, `CONFIG_IPV6_ILNP=y`, and what NixOS and the two hypervisors
need, all built in (`nixos = true` in `kernel/ilnp.nix`). The lab's
kernels and their derivation paths are unchanged.

`nix build path:.#ilnp-docker-kernel` is that kernel with what the
Docker daemon needs added (`docker = true`): the memory controller, the
bridge, netfilter with NAT and connection tracking. In moby's
`contrib/check-config.sh` every line under "Generally Necessary" is
good. It is the kernel of the Docker guest.
On arm64 three of those options are modules and not built in, because
of the order in which Kconfig asks (`BRIDGE_NETFILTER`, `NFT_COMPAT`,
the `ipvs` match). The guest loads them.

On macOS this is the series built for arm64, which the lab never does.
`ilnp-check` passing there is the only arm64 result: no handover has run
on that architecture.

### With Docker

`ilnp-docker-vm` is the same guest with the Docker daemon built from
[`upstream/patches/moby`](../upstream/README.md#docker), on the
`ilnp-docker-kernel`. Its embedded DNS server answers NID and L64
queries for the containers of a network that has the option
`com.docker.network.ilnp`.

```sh
nix run path:.#ilnp-docker-vm         # a root shell, with `docker` on the PATH
nix run path:.#ilnp-docker-vm-check   # runs `ilnp-docker-check`, powers off, exits 0 on a pass
```

| Part | How |
|---|---|
| Daemon | `moby-patched`, started by NixOS's `virtualisation.docker`. The `docker` client is the nixpkgs one, joined to it in one package |
| Image | `ilnp-test:latest`, built by `dockerTools` and loaded at boot, since the guest has no registry in reach: `ilnp-probe`, `ilnp-lookup`, `ilnp-trace` and busybox |
| Kernel | The `vm` kernel plus what Docker needs, see [the kernel](#the-kernel) |
| Memory | 3 GB: the images and the containers' layers are on the memory root |

`ilnp-docker-check` first runs `ilnp-docker-kernel-check`, which runs
moby's `contrib/check-config.sh` in the guest and needs every line
under "Generally Necessary" to be good. It reads that section and not
the script's exit status, which is also 1 for a limit outside it, and
fails on a status other than 0 or 1. Then
the check asks the daemon for its version, and runs a container from
the loaded image.
After that it makes two networks, one with the option and one without, and
for each case two new containers, `client` and `server`. The client is
`ilnp-probe -dns system -name server`: it finds the server by its name
in Docker's DNS.

| Case | What runs | Required |
|---|---|---|
| DDNS-090, 091 | A strict connection by name, with a 4-byte and a 12-byte nonce, through `ilnpnet` and through the socket options | Negotiated on both ends, a marker echoed, the SYN behind a destination option |
| DDNS-092 | The same on the network without the option | `not an ILNPv6 host`, and no SYN sent |
| DDNS-093 | A strict client to a listener that has not opted in | No connection, though the client offered a session: every SYN it sent carried a Nonce. An ordinary client reaches the listener |
| DDNS-095 | DDNS-092 with `-fallback` | An ordinary IPv6 connection to the address in the AAAA record |
| DDNS-094 | DDNS-090 with checksum offload left on | Printed, not required |
| DDNS-096 | DDNS-090 with `nf_conntrack_checksum` at 1 and at 0 | Printed, not required |

Its last line is the verdict, which `ilnp-docker-vm-check` reads from
the console:

```text
ilnp-docker-check: PASS (DDNS-090 to 093 and 095 asserted, DDNS-094 and 096 observed)
```

A case that fails prints the last lines of what it recorded: the
probes' output and the packets. The check removes its containers and
networks when it ends, so `ilnp-docker-check` can run again in the
same guest.

Two things to know before trying ILNP between containers by hand:

- Each container must turn transmit checksum offload off on `eth0`:
  `ethtool -K eth0 tx off`, which needs `NET_ADMIN`, or from the guest
  with `nsenter --target <pid> --net`. With it on at either end the
  connection times out. The host ends of the veth pairs need nothing.
- Connection tracking does not follow an ILNP session while
  `net.netfilter.nf_conntrack_checksum` is 1, the default. Two
  containers on one network connect all the same. A published port or
  a rule that needs the connection's state was not tried.

The cases take about a minute in the guest on an idle host, and several
times that on a loaded one. A guest that hangs does not report: the
check fails after 60 minutes in the guest, and `ilnp-docker-vm-check`
stops the guest after 90 (`ilnp-vm-check`: 30 and 45). A guest that
had to be stopped has failed, whatever it reported before. The
[status record](../docs/docker-ilnp-dns-implementation-status.md#end-to-end-evidence)
has a run.

On macOS the guest is arm64, as with `ilnp-vm`, and its kernel, the
daemon and the client are built by the Linux builder. The check passes
there with the same results.

The guest still has no network device. Containers reach each other over
Docker's bridges inside the guest, and nothing outside it. `ilnp-check`
is on the PATH here too.

## Targets

| Command | What |
|---|---|
| `nix develop path:.` | Dev shell; `ilnp-help` lists commands |
| `nix build path:.` | `ilnp-lookup` (default package; `#ilnp-lookup` too) |
| `nix run path:. -- <args>` | `ilnp-lookup <args>` |
| `nix flake check path:. -L` | Every check below |
| `nix run path:.#ilnp-vm` | [NixOS on the ILNP kernel](#ilnp-vm), to a root shell: vfkit on macOS, QEMU with KVM on Linux |
| `nix run path:.#ilnp-vm-check` | The same guest runs its checks, powers off, and the command exits 0 on a pass |
| `nix run path:.#ilnp-docker-vm` | [The guest with the patched Docker daemon](#with-docker), to a root shell |
| `nix run path:.#ilnp-docker-vm-check` | That guest runs `ilnp-docker-check`, powers off, and the command exits 0 on a pass |
| `nix build path:.#checks.<system>.<name> -L` | One check; `<system>` as in [Platforms](#platforms) |
| `nix run path:.#test-ilnp-campaign -- /tmp/ilnp-run-1` | [Fresh acceptance builds](#fresh-campaigns) on x86_64 KVM |
| `nix build path:.#test-ilnp-fast --max-jobs 1` | [Five development handovers](#fast-handovers) on x86_64 KVM |
| `nix build path:.#test-ilnp-extended --max-jobs 1` | [P0 and P1 tests](#extended-tests) on x86_64 KVM |
| `nix build path:.#test-ilnp-soak --max-jobs 1` | [Endurance, seeded handovers and namespace cycling](#endurance-and-seeded-handovers) on x86_64 KVM |
| `nix run path:.#dns-test-server` | knotd serving `ilnp.test.` on 127.0.0.1:5353 (`LISTEN=addr@port`) |
| `nix run path:.#pdns-test-server` | Linux. [Patched PowerDNS](../upstream/README.md#powerdns) serving `rfc6742.test.` on 127.0.0.1:5354 (`LISTEN=addr:port`) |
| `nix run path:.#fuzz-all` | Every `Fuzz*` target, `FUZZTIME` (30s) each, `FUZZ_FILTER=<regex>` |
| `nix run path:.#upstream-checkout` | go + x/net at `upstream/pins.json` into `./build/` |
| `nix build path:.#x-net-patched` | x/net source with the patch series applied |
| `nix build path:.#ilnp-go-<target>` | Binaries for another OS or architecture; see [cross targets](#cross-targets) |
| `nix build path:.#go-patched` | Go toolchain with `upstream/patches/go` applied (`./result/bin/go`) |
| `nix build path:.#moby-patched` | Docker daemon with `upstream/patches/moby` applied (`./result/bin/dockerd`), see [Docker](../upstream/README.md#docker) |
| `nixfmt $(git ls-files '*.nix')` | Format, from the dev shell. `nix fmt` reads the flake as `.`, which fails on this repository's SHA-256 objects |

### Checks

| Name | What |
|---|---|
| `gofmt`, `go-vet`, `golangci-lint` | Go static analysis (`.golangci.yml`) |
| `nix-fmt`, `deadnix`, `statix` | Nix static analysis |
| `handover-runner` | Host-only scenario validation, KUnit log parsing and result files |
| `python-types` | Every Python file is fully annotated in Python 3.14 syntax: `ruff` (`UP`, `ANN`) and `mypy --strict` |
| `test-go-unit` | `go test ./...` |
| `test-go-race` | `go test -race ./...` (cgo) |
| `cross-vet-<target>`, `test-go-unit-<target>` | Vet and emulated unit tests for each [cross target](#cross-targets) |
| `test-fuzz-smoke` | Every fuzz target for 5s |
| `test-ilnpv6-scapy` | scapy rebuilds `ilnpv6/testdata/fixtures.txt`, the Nonce, Locator Update and checksum bytes the Go tests decode |
| `test-dns-zone` | `kzonecheck`, then knotd on sandbox loopback and the `integration`-tagged tests (`dnsrr`, `resolver`) against it |
| `test-pdns-ilnp` | Patched and stock PowerDNS on sandbox loopback; the `resolver` integration tests check the additional section of each reply against RFC 6742 |
| `test-upstream-x-net` | x/net at its pin with `upstream/patches/x-net` applied: gofmt, vet, `dns/dnsmessage` tests, 5s of each fuzz target |
| `test-upstream-go` | Patched Go toolchain: gofmt and vet of the changes, the ILNP `net` tests, `go test -short net go/build`, `-race` on the DNS tests |
| `test-upstream-moby` | moby at its pin: `upstream/patches/moby` applies with no fuzz and no offset, then gofmt, vet, and the four tests that need no root, under the race detector. Each must have run |
| `test-docker-kernel-check` | The Docker guest's kernel check, `nix/vm/docker-kernel-check.sh`, against 39 stand-ins for moby's `check-config.sh`: what the stand-in prints and the status it ends with, and what the check prints on stdout and on stderr |
| `test-guest-check` | What `ilnp-vm-check` and `ilnp-docker-vm-check` make of a guest, `nix/vm/guest-check.sh`, against 30 stand-ins for a guest's runner: what it prints, how it ends, and whether it ends within the limit |
| `test-go-xnet-patched` | This module's vet and tests with the patched `dns/dnsmessage` swapped into `vendor/`: the resolver works whether ILNP bodies arrive typed or raw |

## Bumping the vendor hash

After a `go.mod`/`go.sum` change, set `goVendorHash` in `versions.nix` to
`lib.fakeHash`, run `nix build path:.#vendoredSource`, and paste the `got:`
hash.

## Bumping an upstream pin

Edit `ref` and `rev` in `upstream/pins.json`, set `hash` to `""`, run
`nix build path:.#x-net-patched`, and paste the `got:` hash. The go pin
has no hash: the toolchain is the nixpkgs Go with the series appended,
and evaluation fails unless the go `ref` is that Go's release tag.

### Linux handover lab

On x86_64 Linux with read/write KVM access, run from the repository root.

```sh
nix build path:.#handover-baselines --no-link --print-out-paths
nix build path:.#handover-stock --no-link --print-out-paths
nix run path:.#test-handover-vm -- --mode smoke
nix run path:.#test-handover-vm -- --mode ipv6
```

The smoke test exercises setup, partial teardown and full teardown of five
veth pairs in three namespaces inside a stock guest. The IPv6 control uses
three fresh stock guests and private QEMU Unix datagram links. Router-side
QEMU filters capture each link before guest configuration. A client bound
to the first prefix must lose its port-9000 stream when that link goes down.
A separate port-9001 echo must work through each of the four prefixes.

The runner prints its output directory. Use `--artifacts PATH` to select a
new directory. Each run retains QEMU arguments, consoles, serial exchanges,
router pcaps and a JSON verdict. Keep the directory outside the flake source.
QEMU writes the kernel console to `ROLE.log` and probe diagnostics to
`ROLE.probe`. The runner saves commands and responses to `ROLE.jsonl`.
Modern guests use separate virtio serial ports for probes and commands.
This keeps kernel messages from splitting a socket query and lets
the controller retrieve complete debug logs before the paused server
times out. The guest retries a missing virtio device for up to two
seconds while the kernel registers it. Other open errors fail immediately.
Historical endpoints keep ttyS1 for commands. Replay also understands
older combined logs.

The [live runner](microvms/live.nix) holds an exclusive file lock on
one shared store file. Direct runners and sandboxed builds using the
same local store wait for the current lab to finish before booting
guests. Soak and L11 keep the lock across all their modes. The soak
clock starts after the wait. Separate builders have separate locks.
Use `--max-jobs 1` to avoid tying up extra workers waiting for this lock.

The private router has a unique fixed MAC on each access link. Its
link-local address skips duplicate address detection just like its static
global address. This lets it respond to the first router solicitation.
The client still uses router advertisements and duplicate address
detection on every move, including the deliberately slow MOVE-010 case.

For timing failures, keep the failed capture and rerun the same build
with `--max-jobs 1` after other labs exit. Compare the same packet in
the router's access and fixed captures, allowing for the hop limit
change. In one concurrent run the router took 5.258 seconds to forward
a data segment, exceeding the active echo budget by itself.

### Strict handover and replay

Nix builds both patched variants using the [same series](../upstream/patches/linux/README.md).
The host needs KVM access. The explicit build also requires a Nix builder
advertising the `kvm` system feature. No host interface or route changes
are needed. Each scenario starts with fresh guests.

```sh
nix run path:.#test-handover-vm -- --mode ilnp
out=$(nix build path:.#test-handover-kvm -L --keep-failed --no-link --print-out-paths)
cat "$out/build.json" "$out/ilnp/go-handover/result.json"
nix run path:.#ilnp-trace -- -dir "$out/ilnp/go-handover" -nonce 4
```

The KVM build runs `ipv6` followed by `ilnp`. It saves the kernel hashes,
build manifest, effective configs and patch series alongside the results.
The `ilnp` suite runs these modes in order. Each can also be run on its own
with `--mode NAME` and, for strict modes, `--nonce 4` or `--nonce 12`.

| Mode | Nonce bytes in suite | Required result |
|---|---:|---|
| `disabled` | — | Strict option refused and ordinary IPv6 TCP/UDP working |
| `go` | 4 | One DNS resolution and ten marked echoes on link 0 |
| `c-handover` | 12 | Linux C selftest moves from 0 to 1 |
| `go-handover` | 4 | Same Go sockets through 0 → 1 → 2 → 3 |
| `go-reuse` | 4 | Continue to link 0 after withdrawal and the 60-second lifetime |
| `go-two` | 12 | Two independent streams share the locator changes |

For each cut, the runner checks the complete Locator Update and reply,
then sends a unique marker over the new link. It removes the old path,
requests a different marker and requires nine more echoes. The probes check
socket identity and the runner compares the reported locators with the
router captures. Ordinary TCP and UDP probes run alongside the moving flow.

The directory verifier uses `expectations.json` and all five pcaps. It
reassembles TCP sequence ranges, checks both directions at both capture
points and validates checksums, nonces and update contents. See
`verification.json` and `timing.json` for the counts and timings. Use
the nonce size in `result.json` when replaying a case. Passing just one
pcap on stdin produces diagnostic counts only.

### Stream controls and replay

Run the [T07 controls](../docs/linux-ilnp-testing-implementation-plan.md#t07-scenario-runner-and-trace-proof)
with fresh guests for each nonce size.

```sh
root=$(mktemp -d)
for nonce in 4 12; do
  for mode in go-controls c-two; do
    run="$root/$mode-$nonce"
    nix run path:.#test-handover-vm -- --mode "$mode" --nonce "$nonce" --artifacts "$run"
    nix run path:.#ilnp-trace -- -dir "$run" -nonce "$nonce"
  done
done
```

`go-controls` keeps two streams on link 0 for a calibration run.
It requires 45 distinct marked echoes across both ports.

| Step | Required evidence |
|---|---|
| Establish | Ten marked echoes per listener and two original cookies per guest |
| Pipeline on 9002 | Two consecutive numbered records in separate client segments. The client writes both before reading either echo |
| Idle on 9003 | One marked idle record. Both sockets suspend deadlines for at least 5.25 seconds while 9002 returns ten more markers |
| Resume on 9003 | Serial queries on both guests report the idle sequence and original sockets. The next record echoes within five seconds |
| Close 9002 | One final marked record followed by client FIN, server FIN and clean exits. Port 9003 returns ten fresh markers on the original socket |

`controls.json` records the idle snapshots, times and final sequence.
The verifier rejects resets, unexpected FINs and a pipeline carried in
one segment. This calibration leaves packet order and connectivity intact.

`c-two` moves both C streams from link 0 to link 1. Every strict C
run numbers all 64-byte records from one, including timer ticks.
The first eight bytes hold the sequence in network order. Each endpoint
logs a running 64-bit FNV-1a digest over the entire record stream.
The runner checks matching sequences, application ports and digests,
then saves each final summary in `result.json` under `c_streams` and
on that port's last marker in `expectations.json`. Replay checks the
summary against the complete reassembled stream, counting retransmitted
bytes once. Older captures without summaries retain their original checks.

### Scheduled handovers

Run the [16 T08 variants](../docs/linux-ilnp-testing-implementation-plan.md#t08-repeated-and-overlapping-moves)
on x86_64 Linux with KVM. Each variant gets three fresh guests. The build
runs one lab at a time and replays the closed captures against the
schedule, marker journal and socket queries. It checks every artifact
hash before adding the verdict to `variants.json`.

```sh
out=$(nix build path:.#test-ilnp-paths --max-jobs 1 --no-link --print-out-paths -L)
cat "$out/variants.json"
nix run path:.#ilnp-trace -- -dir "$out/overlap/MOVE-006-go-12" -nonce 12
```

To run a subset, use `nix run path:.#test-handover-vm -- --mode paths`
for the twelve traversal and reuse variants or `--mode overlap` for
the four overlap and stationary variants. Add `--nonce 4` or `--nonce 12`
to select one size. Each mode tries every selected variant before
reporting failures.

To run one [JSON scenario](microvms/scenarios/reverse.json), use a fresh
output directory and replay its five captures from the repository root.

```sh
run=$(mktemp -d)/reverse
nix run path:.#test-handover-vm -- --scenario nix/microvms/scenarios/reverse.json --artifacts "$run"
nix run path:.#ilnp-trace -- -dir "$run" -nonce 12 -initial-link 3
```

To move two streams together, run the [two-listener example](microvms/scenarios/two.json).
Use [close.json](microvms/scenarios/close.json) or [idle.json](microvms/scenarios/idle.json)
in the same command for the other shared-session cases.

```sh
run=$(mktemp -d)/two
nix run path:.#test-handover-vm -- --scenario nix/microvms/scenarios/two.json --artifacts "$run"
nix run path:.#ilnp-trace -- -dir "$run" -nonce 12
```

The runner checks the recipe, ports, events, budgets and expected counts
before boot. Version 1 accepts one listener for each MOVE, TCP or MTU
recipe and two distinct listeners for MULTI-001 through MULTI-003.
MULTI-004 requires 4, 8 or 16 consecutive ports starting at 9002 and
the KUnit runner. Otherwise Go accepts ports 1 through 65535
except 9000 and 9001, which serve ordinary IPv6 traffic. The C selftest
accepts 9002 or 9003. Use a nonce size of 4 or 12 and the budgets in
the examples. The seed identifies the schedule. Each live run generates
fresh markers. See [the plan](../docs/linux-ilnp-testing-implementation-plan.md#t08-t01-forward-reverse-and-reuse)
for the movement assertions.

| Case | Probe | Initial link and successive move targets | Markers | LU/ACK exchanges |
|---|---|---|---:|---:|
| MOVE-001 | Go or C | 0 → 1 → 2 → 3 | 43 | 6 |
| MOVE-002 | Go | 3 → 2 → 1 → 0 | 43 | 6 |
| MOVE-003 | Go | 0 → 1 → 0 → 1 | 43 | 6 |
| MOVE-004 | Go | 0 → 1 → 2 → 3 → 0 | 55 | 8 |
| MOVE-005 | Go | 0 → 3 → 1 → 2 | 43 | 6 |
| MOVE-006 | Go | 0 → 1 → 2 → 3, then withdraw 0, 1 and 2 | 70 | 6 |
| MOVE-009 | Go | Stay on 0 for 20 seconds | 20 | 0 |
| MULTI-001 | Go | 0 → 1 → 2 → 3 | 43 per listener, 86 total | 6 shared |
| MULTI-002 | Go | 0 → 1 → 2 | 22 and 32 | 4 shared |
| MULTI-003 | Go | 0 → 1 | 21 and 22 | 2 shared |

MOVE-006 waits an extra second before each new link so address creation
times fall on distinct kernel ticks. The client sends each update over
its current link. With all earlier links still up, the expected sets in
preference order are `[1,0]`, `[2,0,1]` and `[3,0,1,2]`. As the first three
links go down the sets shrink to `[3,1,2]`, `[3,2]` and `[3]`. After the
initial ten marked echoes each acknowledged set must be followed by
ten fresh echoes on its leading link and matching queries on both peers.
A withdrawal also removes the source rule and checks that the old address
and routes have gone.

MOVE-009 keeps the probe sending a frame every 100 ms between two groups
of ten marked echoes. The client transcript must show at least 20 seconds
between groups. Both runs count updates and acknowledgements separately
on the fixed segment in `result.json` under `locator_traffic`. This catches
an unanswered update even when the matched exchange count is zero.

When the totals differ, `markers_per_flow` lists them in `ports` order.
In MULTI-002, `close_after_cut` closes the first listener's connection
after both have completed 21 echoes. The closing record is number 22
among its marked echoes. Both FINs must precede the next update.
Only the second connection moves to link 2.

In MULTI-003, `idle_until_overlap` pauses the second stream on link 0.
After the overlap update, the first stream returns a marker on link 1.
The runner queries the idle socket on each guest, then requires the
next sequence on link 1 within five seconds of resume. Only then can
it cut link 0. Both streams must return ten more markers after the cut.
The two scenarios save the close or idle evidence in `controls.json`.

The runner verifies the marker count for each listener. The verifier
reads the declared ports from the saved `scenario.json`, checks the
handshake and echoed stream on each port and rejects undeclared ILNP
flows or ordinary TCP on a strict listener. Directories without a
scenario retain the original 9002 and 9003 rules.

For MOVE-004 add `"wait_after_withdrawal_s": 61` and `"extra_markers": 1`
to the last move object. Set `expect.moves` to 4 and `markers_per_flow`
to 55. Replay with the original nonce size and initial link. The verifier
defaults to link 0 for all existing modes.

Each directory includes a `result.json` with the original boolean `pass`,
verdict, expected and observed results, first failed barrier and a map
of relative artifact names to SHA-256 hashes. Scheduled runs save
`scenario.json` before guest startup. Strict runs save complete endpoint query records by
marker barrier in `queries.jsonl`. Debug guests must report every
case in the versioned `ilnp-cache` list, with a matching KTAP plan,
totals and final verdict. Run the host checks locally with
`python3 -B -m unittest discover -s nix/microvms -v`.

The scripts are fully annotated, and `checks.python-types` keeps them so.
From the dev shell, with the flags from `nix/checks/default.nix`:

```sh
ruff check --isolated --target-version py314 --select UP,ANN --ignore ANN401 \
  nix/microvms ilnpv6/testdata
mypy --strict --no-warn-return-any --implicit-reexport --platform linux \
  nix/microvms ilnpv6/testdata
```

### Queued delivery

The F018 regression target holds a server echo on the original locator
until 50 ms after the first Locator Update ACK. It checks both nonce sizes,
the queue order, the original socket's 43 markers across three moves and
the independently decoded packet captures. Each run saves `queue.json`,
the endpoint and router captures and a hashed `result.json`.

```sh
nix build path:.#test-ilnp-late-echo --max-jobs 1 --keep-failed -L
```

For one development run:

```sh
test-handover-vm --variant MOVE-001-go-12 --late-echo --artifacts /tmp/late-echo-12
```

The first move starts from an unbound socket, which exercises the kernel's
previous-interface lookup.

Run the T09 queue calibration, ten
[locator recovery variants](../docs/linux-ilnp-testing-implementation-plan.md#t09-t02-cancel-and-retry-updates)
and ten
[link condition and reordering variants](../docs/linux-ilnp-testing-implementation-plan.md#t09-t03-delay-and-reorder-data)
on x86_64 Linux with KVM. The two nonce sizes run serially.
Each live run starts fresh guests.

```sh
out=$(nix build path:.#test-ilnp-delivery --max-jobs 1 --no-link --print-out-paths -L)
cat "$out/delivery.json"
nix run path:.#ilnp-trace -- -dir "$out/recovery/MOVE-008-c-4" -nonce 4 -delivery
nix run path:.#ilnp-trace -- -dir "$out/calibrate/T09-T01-go-4" -nonce 4 -delivery
nix run path:.#ilnp-trace -- -dir "$out/reorder/MOVE-012-go-12" -nonce 12 -delivery
nix run path:.#ilnp-trace -- -dir "$out/conditions/MOVE-011-go-4-100ms" -nonce 4 -delivery
nix run path:.#ilnp-trace -- -dir "$out/conditions/MOVE-010-go-12" -nonce 12
```

Use `test-handover-vm --mode recovery`, `--mode calibrate`, `--mode conditions`
or `--mode reorder` for one matrix. Add `--nonce 4` or `--nonce 12`
to select a nonce size. All runs except MOVE-010 put a one-way queue between the
router and server using a Unix datagram socket in the lab's temporary
directory. The worker stops and its socket is removed even on interruption.

#### Locator replies

In `recovery`, the queue sits on the return path from the server's
`s0` to the router's `rs`. It acts only on locator replies for [1,0].
TCP acknowledgements and echoes continue. After ten clean echoes on 0,
the runner brings up 1 and waits for the first matching reply.

| Case | Action | Required outcome |
|---|---|---|
| MOVE-007, Go and C | Hold the reply until 1 is down and its address is gone | The late ACK reaches r0. Ten echoes still use 0. Move to 2 with a fresh offer. |
| MOVE-008, Go and C | Drop the first reply | A new echo uses 0 before the retry. The second identical offer receives an ACK. Move to 1 exactly once. |
| MOVE-013, Go | Drop all five replies and wait for the kernel timeout | Ten echoes still use 0. Remove 1, restore replies and move to 2. |

A successful move includes an echo on the new link before cutting 0,
an acknowledged withdrawal and ten more echoes. Replay compares all
recorded endpoint queries with the original cookies and requires one
path change. Removing one drop from a temporary copy must fail replay.

#### Data segments

In `calibrate` and `reorder`, the queue runs from `rs` to `s0`.
Both schedules start with ten clean echoes. The client writes two
numbered 64-byte records before reading either echo. The queue releases
the first segment immediately after forwarding the second. The server
must receive those segments in reverse order and read the records
in sequence. The client compares each echoed record byte for byte.

| Mode | Remaining steps | Required outcome |
|---|---|---|
| `calibrate` | Delay one marked request by 25 ms, drop the next once and let retransmission through | All 24 markers echoed on link 0, including ten clean echoes after recovery. Replay must reject a copy missing the drop record. |
| `reorder` | Add link 1, confirm the update, echo on 1, withdraw 0 and confirm again | All 23 markers echoed on the original sockets, including ten on link 1 after withdrawal. No packet loss. |

#### Link conditions

The `conditions` matrix runs each case with both nonce sizes. The
original sockets must move once and deliver ten echoes after the cut.

| Case | Action | Required evidence |
|---|---|---|
| MOVE-010 | Extend IPv6 duplicate address detection on c1 | Two tentative observations at least two seconds apart, ten intervening echoes on 0, no early update on r0 or rs, then a preferred address on 1 |
| MOVE-011 | Delay each ILNP packet from 1 towards the server by 25 or 100 ms | The queue covers the overlap echo through the withdrawal, then normal forwarding resumes |
| MOVE-014 | Pause forwarding to the server for 250 ms starting with the first marked request after withdrawal | The request reaches s0 in order and returns within five seconds |

The last two cases use a FIFO from `rs` to `s0`. Reverse traffic stays
connected. The interruption keeps the interface up and buffers traffic.
Read `delivery.json` for the observed tentative interval or queue timings.

#### Replay

The normal verifier checks the four access captures against `rs.pcap`.
Add `-delivery` to check `queue.json` against that
traffic and the independent `s0.pcap` capture. Each event names the
ingress interface, one-based input occurrence, packet bytes and input
time. The output occurrence and time show when a held packet was released.
Both are zero for a drop. Times are monotonic nanoseconds on the host.
Replay compares IPv6 bytes except the hop limit, checks actual arrival
order and reassembles the echo stream from the delivered packets.
The [report](microvms/delivery_report.py) also checks artifact hashes,
the schedule, query positions, socket cookies and timing budgets.

### Fast handovers

Use this subset while editing the runner or kernel. The first build
also needs the enabled and KUnit kernels and their guest images. With
those inputs available, five live labs took 91 to 96 seconds on the
[development host](../docs/linux-ilnp-testing-implementation-status.md#development-test-timings).
Offline replay took 0.30 seconds. The full extended suite uses the same
five Nix results. A cached build can return immediately without starting
any guests.

```sh
nix build path:.#test-ilnp-fast --out-link result-fast --max-jobs 1 --keep-failed -L
result-fast/replay result-fast | cmp - result-fast/fast.json
jq 'map_values(.observed.wire)' result-fast/fast.json
```

| Variant | Description | Expected outcome |
|---|---|---|
| `MOVE-001-c-12` | Move the C flow through links 0, 1, 2 and 3 | One handshake, 43 echoes, six update exchanges |
| `MOVE-001-go-4` | Repeat the traversal with Go and the shorter nonce | Same socket cookies and counts |
| `MOVE-008-go-4` | Lose the first locator reply | Echo on the old path, retry and switch once |
| `MOVE-010-go-12` | Extend duplicate address detection on link 1 | No update while tentative, then one successful move |
| `MULTI-001-go-12` | Move two streams together under KUnit | One shared session, two stable sockets, 86 marked echoes |

Every [matrix entry](microvms/matrix.nix) builds independently. Nix can
reuse successful labs when a sibling fails or just the report changes.
Each live handover gets new guests. The build names include the kernel
and any requested nonce size, for example `ilnp-kasan-c-handover-12`.
Before the shared lock, two simultaneous labs could request 12 GiB of
guest RAM. One such run hit an echo timeout during MOVE-004 on link 3
([F018](../docs/linux-ilnp-testing-implementation-status.md#findings-and-regressions)).
Preserve the failed evidence before rerunning. Check the build log
for cache hits when measuring wall time.

To force a single fresh run even with a warm cache, give the runner
the variant name and a new artifact directory. Use `test-handover-kunit`
for the shared-session cases.

```sh
run=$(mktemp -d)/retry
nix run path:.#test-handover-vm -- --variant MOVE-008-go-4 --artifacts "$run"
nix run path:.#ilnp-trace -- -dir "$run" -nonce 4 -delivery
```

### Fresh campaigns

Use the [campaign launcher](microvms/campaign.py) to collect evidence
for [T13](../docs/linux-ilnp-testing-implementation-plan.md#t13-acceptance-and-follow-up).
Give it a new directory outside the checkout. It uses the host Nix CLI
to build one snapshot of the flake and keeps all result links and logs
under that directory.

```sh
run=$(mktemp -d)/campaign
nix run path:.#test-ilnp-campaign -- "$run"
jq -r '[.run_id, .target, .status] | @tsv' "$run/campaign.jsonl"
```

Each attempt creates a UUID and passes it to Nix as `ILNP_RUN_ID` with
`--impure`. This refreshes the Go and Scapy test outputs and all live
labs. Kernels and guest images remain cacheable. The launcher builds
unit, contract, extended, debug, soak and finally L11 in that order.
Extended reuses the current attempt's unit and contract results.
Each target must have the expected number of distinct `result.json`
files, all with the same `run_id`.

The journal records the command before each build and the outcome
afterwards. The first failed build or evidence check stops the campaign.
Keep that directory and the failed build tree reported by `--keep-failed`.
A retry requires a new directory and receives a new ID. Review the
individual reports and replay the L11 captures before recording acceptance.

To refresh just one suite for development, supply a unique ID explicitly.
Reusing an ID allows cache hits. Ordinary pure builds ignore this variable.

```sh
ILNP_RUN_ID=$(cat /proc/sys/kernel/random/uuid) nix build --impure path:.#test-ilnp-fast --max-jobs 1 --keep-failed -L
```

### Extended tests

Run the [extended target](microvms/extended.nix) to check the 185 P0 and
101 P1 variants. Use one Nix job and leave other KVM labs idle. The
second command replays the saved evidence on the host without booting
guests. Keep the output link until you finish replay.

```sh
nix build path:.#test-ilnp-extended --out-link result-extended --max-jobs 1 --keep-failed -L
result-extended/replay result-extended | cmp - result-extended/extended.json
jq '.totals, (.runs | length)' result-extended/extended.json
```

The target links the unit, wire, socket contract, locator, session, TCP,
path and queued delivery results. It adds the two [Go control runs](#go-api-and-ordinary-ipv6).
The [control report](microvms/controls_report.py) checks the stock
connection loss, disabled and enabled TCP and UDP echoes, fixed stream
and public Go API against the transcripts and captures.

The [combined report](microvms/extended_report.py) checks the plan, patch
order, four kernel images and their configs across packages. It reruns
the suite reports, checks the 78 guest runs and verifies closed traces.
The shared C handover counts once. Each entry in `variants` names the
source of every required layer. Follow `reports[source].path` to the
individual report and look up the same ID. The five live T10 results
are in `controls`. For example, NETNS-001 needs both the unit and
session reports. A missing or skipped observation fails the build.

Use `--keep-failed` to retain the work directory when a build fails.
Check the first failed barrier and the guest logs in the individual
run before repeating it. A successful extended run still requires
the [unchanged handover suite](#strict-handover-and-replay) for final
acceptance. The scheduled endurance and debug tests run separately.

### Go and kernel unit tests

The [unit target](microvms/unit.nix) reuses the two endpoint boots and
Go results from the [wire tests](#wire-and-identity-tests). It adds the
Go client and trace tests, including the command-line verifier.

```sh
nix build path:.#test-ilnp-unit --out-link result-unit --max-jobs 1 --keep-failed -L
python3 -B nix/microvms/unit_report.py result-unit | cmp - result-unit/unit.json
jq '.variants[] | select(.pending != [])' result-unit/unit.json
```

The [report](microvms/unit_report.py) matches 77 named Go cases and
121 KUnit plan rows across 170 distinct IDs. Both endpoints must pass
the five original KUnit tests and 120 parameters. The isolation test
supplies the kernel observation for NETNS-001. The report lists the
live layers separately in `pending`. NID-003 also needs the C handover
from the wire report and NETNS-001 needs the namespace stress evidence
from [session tests](#session-and-isolation-tests).

### Wire and identity tests

Run the [T02 matrix](../docs/linux-ilnp-testing-implementation-plan.md#t02-wire-formats-and-identity)
on an x86_64 Linux builder with KVM.

```sh
out=$(nix build path:.#test-ilnp-wire --no-link --print-out-paths -L)
jq '.[] | select(.id == "NID-003")' "$out/variants.json"
```

Nix checks the Scapy byte fixtures and runs the Go tables. The client
and server boot the same KUnit kernel. Each must report the five
original cases and 120 named parameters in eleven groups. The runner checks
the suite plan, each parameter, group subtotals and both final totals.
A missing, skipped, repeated or failed result stops the run.

The C probe moves a single connection from link 0 to link 1 with
12-byte nonces. It checks the socket cookies, application addresses and
ports on each echo. The runner checks the changing locator queries on
both ends, 21 marked echoes and two acknowledged updates across five
captures. The [report builder](microvms/wire.py) reconciles the 51 plan
rows with their required layers and writes `variants.json`. Check
`go.jsonl`, `scapy.log`, `kernel.config`, `kernel.sha256` and
`handover/{client.log,server.log,client.probe,server.probe,queries.jsonl,result.json}` for the
underlying records. Use `--keep-failed` to retain a failed Nix build.

### Locator and time tests

Run the [T04 matrix](../docs/linux-ilnp-testing-implementation-plan.md#t04-locators-and-time)
on an x86_64 Linux builder with KVM.

```sh
out=$(nix build path:.#test-ilnp-locators --max-jobs 1 --no-link --print-out-paths -L)
jq '.[] | select(.id == "LU-001" or .id == "LU-005")' "$out/variants.json"
```

Each endpoint runs 22 locator, 19 update and delivery, and 30 clock
cases at boot. Disposable interfaces in fresh namespaces supply address
flags, creation ticks and duplicate prefixes. The tests check the active
path and generation after each ACK. For confirmation, candidate expiry
and retry decisions the kernel tests supply ticks immediately before,
at and after each deadline, including unsigned wrap.

The [report builder](microvms/locators.py) checks all 71 IDs on both
endpoints in each run and adds two live results. Both use the same
kernel and the real delayed worker.

- `handover/` links to the C move from the wire check. Require 21 marked
  echoes, two acknowledged updates and the client's two publication
  records. Each must show the new address and zero pending locators.
  The advertised count drops from two to one after withdrawal.
- `timeout/` uses 4-byte nonces and blocks the server's update replies.
  Require five offers and no ACKs in `timeout.json`, one timeout in
  `client.log`, no publication and ten further echoes on the original
  link. Both endpoint queries must still report the original path.

The output also links to the plan, kernel config and hashes. Use
`--keep-failed` to retain failed builds for inspection.

### Session and isolation tests

Run the [T05 matrix](../docs/linux-ilnp-testing-implementation-plan.md#t05-session-ownership-and-isolation)
on an x86_64 Linux builder with KVM.

```sh
out=$(nix build path:.#test-ilnp-sessions --max-jobs 1 --no-link --print-out-paths -L)
jq '.[] | select(.id == "ROUTE-002")' "$out/variants.json"
```

The [report builder](microvms/sessions.py) checks 22 plan rows against
the run logs and artifact hashes. It requires all 125 KUnit results
on each of five endpoint boots. The 15 new cases check lookup, duplicate
operations, the 32 pending and 256 total session limits, slot recovery,
shared flows, concurrent readers and stale writes. Each case has a
fresh namespace. After releasing caller references the test drains
the worker and compares the counters with the remaining list entries.
The reader test waits for both kernel threads to see every generation
across 100 changes. KUnit endpoints have three virtual CPUs.

- `handover/` reuses the normal C move. The router must lose its old
  return route, and both socket queries must show link 1.
- `route/` runs `--mode c-route --nonce 4`. A source rule makes link 1
  unreachable before its address comes up. Two failed route lookups
  bracket ten echoes on link 0. Replay `blocked-r0.pcap` and
  `blocked-rs.pcap` through `ilnp-trace` on stdin to check for zero
  offers and ACKs. Removing the rule must allow the same flow to move.
  The full captures must show 31 marked echoes and two exchanges.
- `stress-kunit/` and `stress-enabled/` run the namespace tests with
  both nonce sizes. See `client.jsonl` for interface reuse, reset,
  isolation and namespace recreation results.
- `cancel/` runs `--mode cancel` on the stock router. The controller
  sends itself SIGTERM after two of five links are ready and again
  in a fresh guest after all five pass IPv6 pings. Each nested
  `result.json` must record an interruption at the requested stage.
  The outer test requires the original guest namespace inventory
  before shutdown and matching host child processes, pipes and private
  network sockets after shutdown.

### TCP and MTU tests

Run the [T06 TCP and MTU tests](../docs/linux-ilnp-testing-implementation-plan.md#t06-tcp-and-mtu)
on x86_64 Linux with KVM. The target runs the enabled and KUnit kernels
for the namespace cases and includes 24 routed labs.
The report covers 36 plan rows. To run a subset, choose the namespace
(`tcp`), routed MTU (`mtu`), shutdown (`streams`) or shared-session
(`shared`) command.

```sh
out=$(nix build path:.#test-ilnp-tcp --max-jobs 1 --no-link --print-out-paths -L)
jq '.[] | select(.id == "TCP-006")' "$out/variants.json"
nix run path:.#test-handover-vm -- --mode tcp
nix run path:.#test-handover-vm -- --mode mtu
nix run path:.#test-handover-vm -- --mode streams
nix run path:.#test-handover-kunit -- --mode shared
jq '.[] | select(.id == "MTU-003") | .observed.enabled["12"].samples' "$out/variants.json"
jq '.membership' "$out/shared/MULTI-004-16-go-12/result.json"
```

Each namespace guest runs 36 fresh pairs. Nine TCP rows run at each
nonce size and 14 MTU rows specify their own nonce. TCP-006 also runs
in reverse and includes ordinary IPv6 controls in both directions.
The [report](microvms/tcp_report.py) joins the 23 namespace rows to both
`client.jsonl` transcripts and checks the result hashes, original
socket cookies and tuples, cleanup and KUnit log.

- TCP-002 sends 0, 1, 63, 64 or 65 bytes followed by a distinct delimiter.
  Both directions must drain exactly before EOF. TCP-003 waits for the
  retransmit count to rise and requires a fresh exchange after recovery.
- TCP-004 checks both EOFs, TIME_WAIT and early bind refusal. TCP-007
  waits for an unanswered Locator Update and its retry before aborting
  the accepted socket. The client must observe a reset.
- TCP-006 requests 8 KiB receive and send buffers, pauses reads for
  500 ms and records blocked sends and the advertised window. The
  receiver has eight seconds to read all 256 KiB in order and reports
  the digest. The original sockets must complete a further echo.
  A null `size` identifies an ordinary IPv6 control. Compare `drain_ns`
  for each `receiver` with the corresponding 4- and 12-byte nonce cases.
- MTU-001 lowers both veth MTUs on the same connection. MTU-002 starts
  at each MTU and echoes MSS−1, MSS or MSS+1 bytes. Both endpoints
  must negotiate timestamps with GRO, GSO, TSO and transmit checksum
  offload disabled. The [guest](microvms/tcp_guest.py)
  records the IPv6 lengths at each receiving veth. The
  [host](microvms/tcp_matrix.py) checks every packet against the MTU
  and totals the TCP data independently in each direction.

The [routed fixtures](microvms/routed_mtu.py) add four rows, each at
both nonce sizes. Use `--mode mtu --nonce 4` to select one size. Each
directory under `$out/mtu/` includes a replayable `scenario.json`,
the original socket queries, both MSS values per block in `mtu.json`
and every IPv6 data length in `verification.json`. The outer index
of `DataLengths` selects the access link. The inner pair gives
client-to-server and server-to-client sizes in capture order.

- MTU-003 sets both ends of each access link to 1500, 1280 and 1500
  bytes in turn. The server gets a route with the same MTU to each
  prefix before it becomes reachable. This measures route changes
  with a known reverse MTU. ICMPv6 Packet Too Big discovery is outside
  this fixture. After each cut, the client writes 64 numbered records
  in one 4096-byte block. The server reads and verifies the whole block
  before echoing it. Replay checks both directions, TCP timestamps and
  the selected path. Each direction must reach its measured MSS without
  exceeding the MTU. The third link may retain a conservative MSS.
- MTU-004 starts with a fresh connection on A for each B value. At
  1279 bytes both devices must be up, IPv6 address assignment must fail
  on each, and no address, route or Locator Update may appear for B.
  After two polling intervals a second block must still echo on A.
  At 1280 and 1281 the client must complete address configuration and
  route checks, move, withdraw A and echo on B using the original sockets.

The four runs in `$out/streams/` use the enabled kernel with 4- and
12-byte nonces. In TCP-001 the C client requests shutdown on the tenth
marked echo. Both probes check EOF and exit successfully. TCP-005 moves
a Go connection from A to B. After withdrawal the client queues 64
numbered records in a single write and calls `CloseWrite`. The server
waits for EOF before echoing all 4096 bytes and closing its write side.
The client reads through the last record and checks for immediate EOF.
Replay checks both FIN positions, the link, the sequence and every
echoed byte. For the queued half-close a FIN can share a segment with
the final bytes. A reset fails either test. Check negotiation while
both endpoints are in ESTABLISHED. Once the client sends FIN the
server may already be in CLOSE_WAIT when it reads the first record.

The twelve runs in `$out/shared/` repeat MULTI-001 through MULTI-004
at both nonce sizes. For each offer and acknowledgement, the KUnit
kernel reports total sessions and pending negotiations in the network
namespace and the number of flows on the selected session. It takes
the two locks separately while the lab holds the set of sockets stable.
Both peers must report one session and zero pending negotiations.
MULTI-002 must go from two flows to one on the second move.
MULTI-004 moves 4, 8 or 16 streams together. Each listener must echo
ten fresh markers on A, one on B during overlap and ten on B after
withdrawal, retaining its original socket cookie on each endpoint.
Before each live capture comparison the runner holds the scaled group's
clients between echoes so packets in flight cannot skew the snapshot.
It releases the clients after the comparison. The five-second deadline
also covers this interval.

### Socket contract tests

Run the [T03 matrix](../docs/linux-ilnp-testing-implementation-plan.md#t03-socket-contract)
on an x86_64 Linux builder with KVM.

```sh
out=$(nix build path:.#test-ilnp-contract --max-jobs 1 --no-link --print-out-paths -L)
jq '.[] | select(.id == "ABI-008/45")' "$out/variants.json"
```

The stock IPv6 run checks ordinary routing and the effect of losing
the original link. The enabled guest creates a fresh namespace pair
and veth for each of 28 [C cases](../upstream/patches/linux/0011.patch).
Each retry uses the original socket. For the length tests the client
sends 4-byte nonces and the server sends 12-byte nonces. Both sockets
must report the correct local and peer sizes and addresses on a full
read after each test, including after a short read fails.

The [report builder](microvms/contract.py) checks each native transcript
and three routed cases against the plan. Both disabled endpoints must
return `ENOPROTOOPT`. The enabled C pair must retain its cookies and
application tuples while the queried addresses follow the move from
link 0 to 1. A strict dial to a plain listener must remain unconnected
for two seconds between two successful ordinary echoes to that same port.

Inspect `abi/result.json` for the native calls. A `strict` line gives
nonce size, option length and errno (zero on success). An `info` line
gives capacity and errno. Successful reads also record returned length,
negotiated flag, local and peer sizes, both addresses and the spare
byte (165). The routed runs retain serial logs and packet captures in
`ipv6`, `disabled`, `c-handover` and `strict-errors`. To run just the
native cases use `nix run path:.#test-handover-vm -- --mode abi`.

### Go API and ordinary IPv6

Run the [T10 tables](../docs/linux-ilnp-testing-implementation-plan.md#t10-ordinary-ipv6-and-go-clients)
with loopback available. The two guest modes need KVM.

```sh
go test -race -count=1 -v ./ilnpnet ./resolver
nix run path:.#test-handover-vm -- --mode go-ilnpnet
nix run path:.#test-handover-vm -- --mode go-ordinary
```

The Go tests use local DNS and TLS servers. They record strict attempts,
check that two candidates share a deadline, count ordinary dials and
require the original hostname for fallback and TLS. An IP-only certificate
must fail hostname verification before the HTTP handler runs.

`go-ilnpnet` runs the Go probe with `-ilnpnet` on both ends. It requires
one call to the dialer without fallback, one accepted socket and
`ConnInfo` on the initial tuple and subsequent frames. The client
moves from link 0 to link 1 with 21 marked echoes and two update exchanges.

`go-ordinary` keeps a plain TCP connection from the router to port 9000
on the fixed server while a separate strict connection moves three times.
It saves seven numbered echoes in `plain.json` and checks each direction
on the original ports in `rs.pcap`. The IPv6 next header must be TCP
for those markers. The strict stream must complete 43 marked echoes
and six update exchanges. The stock and disabled controls are included
in `test-handover-kvm`.

### Endurance and seeded handovers

Use the [soak target](microvms/soak.nix) to run SOAK-001, all 32
SOAK-002 seeds and [SOAK-003](#namespace-cycling) in order. It limits
the campaign to four hours, including guest startup and teardown.
The [measured campaign](../docs/linux-ilnp-testing-implementation-status.md#packaged-soak-evidence)
took 21 minutes 25 seconds and verified all 228 moves.
All 34 live cases share a single [timed build](microvms/soak_run.py)
so every timestamp belongs to the same monotonic clock. The report
build can reuse the campaign after an offline verification change.
The second command uses the pinned Python and GNU coreutils to check
the evidence offline without writing to the output or using KVM.

```sh
nix build path:.#test-ilnp-soak --out-link result-soak --max-jobs 1 --keep-failed -L
nix shell --offline --inputs-from path:. nixpkgs#coreutils nixpkgs#python3 -c \
  python3 -B result-soak/replay/soak_report.py result-soak --verify
jq '.[-1] - .[0]' result-soak/timing.json
```

The output keeps the ordered patches in `series/`, the enabled config,
kernel hash, trace verifier and the plan. The four monotonic timestamps
in `timing.json` mark the start and the end of each of the three modes.
[Replay](microvms/soak_report.py) requires each client transcript to
fit its own interval in order. It checks the top-level `SHA256SUMS`,
each run's artifact hashes and all 34 entries in `variants.json`.
For a manual run or a single saved schedule, use the commands below.

[SOAK-001 and SOAK-002](../docs/linux-ilnp-testing-implementation-plan.md#t11-t01-long-lived-and-seeded-flows)
use the same strict Go probes as the short handovers. Run them serially
on a KVM host. Keep the output directory for replay.

```sh
out=$(mktemp -d)
vm=$(nix build path:.#test-handover-vm --no-link --print-out-paths)
trace=$(nix build path:.#ilnp-trace --no-link --print-out-paths)
"$vm/bin/test-handover-vm" --mode endurance --artifacts "$out/endurance"
"$vm/bin/test-handover-vm" --mode seeded --artifacts "$out/seeded"
PATH="$trace/bin:$PATH" python3 -B nix/microvms/soak_report.py "$out/endurance"
PATH="$trace/bin:$PATH" python3 -B nix/microvms/soak_report.py "$out/seeded/seed-31"
```

The long run starts on link 0 and repeats 1 → 2 → 3 → 0 25 times
without restarting the guests. It allows 3,600 seconds after boot.
Ten initial echoes and eleven per move give 1,110 distinct markers.
Each move requires an acknowledged overlap, a marked echo on the new
link, removal of the old link, an acknowledged withdrawal and ten
more echoes on the new link. Each endpoint reports its original socket
cookie and current locator at every marker group.

Each seed from 0 through 31 starts fresh guests. Bits 0 and 1 choose
one or two flows and 4 or 12 nonce bytes. Bits 2–3 choose the starting
link. Each of four moves takes the first entry of a seeded permutation
of the other three links. Bit 4 selects 25 or 100 ms of delay on the
candidate during moves 1 and 3. The [forward queue](#link-conditions)
delays every candidate packet through the withdrawal. The verifier
compares the router and server captures with the queue log. Moves 2
and 4 have no delay. The ordinary 180-second run limit applies.

To rerun a specific route in new guests, pass its expanded schedule.
The runner reads the recorded steps directly and generates fresh markers.

```sh
"$vm/bin/test-handover-vm" --scenario "$out/seeded/seed-31/scenario.json" \
  --artifacts "$out/repeat-31"
```

During a run, `ilnp-trace -follow` reads the new portion of each capture
after the probes drain their outstanding echoes. `chunks.jsonl` records
the five byte offsets, journal position, packet totals and cumulative
SHA-256 of each reassembled echo stream. Each verifier response has a
three-second deadline. The original 4 MiB per-direction bound applies.
After shutdown the runner compares checkpoint replay with a separate
full verification, including any final ACKs. The offline report also
checks the saved artifact hashes, schedule, client transcript, timings
and endpoint queries. It requires no guests or network access.

### Namespace cycling

[SOAK-003](../docs/linux-ilnp-testing-implementation-plan.md#t11-t02-namespace-cycling)
runs 100 cycles in one patched guest. Each cycle reuses the same
namespace names, addresses and ports. The guest negotiates a strict
connection with alternating 4-byte and 12-byte nonces, echoes a fresh
marker, verifies both EOFs and removes the namespaces.

```sh
# For a combined report, reuse the output directory from the endurance run.
out=${out:-$(mktemp -d)}
nix run path:.#test-handover-vm -- --mode cycles --artifacts "$out/cycles"
python3 -B nix/microvms/cycles.py "$out/cycles"
```

The runner prints progress after every cleanup. It allows 90 seconds
per request and 1800 seconds for the campaign. Replay checks the hashes
and serial transcript, requires one boot ID and 200 distinct namespace
cookies, and rejects any leftover named namespace or new child of PID 1.

To reconcile all 34 endurance results, keep `endurance`, `seeded` and
`cycles` under one parent directory. From the same checkout run
`PATH="$trace/bin:$PATH" python3 -B nix/microvms/soak_report.py "$out"`.
This saves `variants.json` with one result per plan row, checks that all
runs used the same kernel and rejects reused handover markers.

### Debug kernel regressions

Run the [16 SOAK-004 variants](../docs/linux-ilnp-testing-implementation-plan.md#t11-t03-debug-builds)
on separate KASAN and KCSAN kernels with lockdep. Keep the output link
until you have finished replay. The first command needs an x86_64 KVM
builder. The second uses the saved files and the packaged trace verifier.

```sh
nix build path:.#test-ilnp-debug --out-link result-debug --keep-failed --max-jobs 1 -L
out=$(readlink -f result-debug)
PATH="$out:$PATH" python3 -B nix/microvms/debug_report.py "$out" | cmp - "$out/debug.json"
```

The [debug target](microvms/debug.nix) starts one lab at a time.
The debug endpoints use serial consoles with the emulated PS/2
controller disabled. Two boots with that device enabled reported a
KCSAN race in the PS/2 driver before network setup. The stock router
keeps its usual devices. All kernel diagnostic checks remain enabled.
Each build runs namespace stress and the TCP matrix. The former recycles
interface index 42 during locator retries. The latter requires a peer
reset while an update is pending and checks for leftover namespaces.
At each nonce size the C control moves one connection to link 1. Two Go
runs hold replies until link 1 disappears or drop only the first reply.
Replay checks the router and server captures, queue events, socket
queries, C stream digests, marker counts and timing limits.

Each run retains consoles in `*.log`, probe records in `*.probe` and kernel logs in
`*.kmsg`. The controller reads from record zero through a role-specific
end marker before stopping QEMU. It rejects missing records and kernel
diagnostics, including warnings after the KUnit totals. Every debug
endpoint must report the selected sanitizer, lockdep and the complete
125-case KUnit suite. The router uses the stock kernel. The report
checks the kernel images against `kernels.sha256`, checks the saved
configurations and ties each result to its launch command and log.

For a writable copy of the evidence from one build, choose a fresh
directory and use the same driver directly. The command stops on the
first failure and retains the completed runs and failing directory.

```sh
work=$(mktemp -d)
lab=$(nix build path:.#test-handover-kasan --no-link --print-out-paths)
python3 -B nix/microvms/debug_report.py "$work" --run kasan "$lab/bin/test-handover-vm"
```

### Additional regressions

```sh
nix run path:.#test-handover-vm -- --mode strict-errors
nix run path:.#test-handover-vm -- --mode c-timeout
nix run path:.#test-handover-vm -- --mode c-two
nix run path:.#test-handover-vm -- --mode stress
nix run path:.#test-handover-kunit -- --mode stress
for kind in kasan kcsan; do
  nix run "path:.#test-handover-$kind" -- --mode stress
  nix run "path:.#test-handover-$kind" -- --mode c-handover
done
```

`strict-errors` checks refusal of a plain peer. `c-timeout` withholds
acknowledgements and requires five updates, a timeout and fresh echoes
over the original path. `c-two` moves two C streams from 0 to 1.

`stress` uses one patched guest. For each nonce length it establishes two
identical TCP tuples in disjoint namespace pairs and checks distinct
payloads. It forces retransmission, lowers the MTU from 1500 to 1280,
exercises MSS boundaries, FIN, TIME_WAIT and early port reuse, then
recycles interface index 42 during retries. Both socket queries must
still show the original path after each retry cycle. An abortive close
must deliver a reset.

The recreation case leaves a payload unread on one pair while deleting
the other pair. It reuses the original namespace names, addresses and
ports. Linux namespace cookies must distinguish all six namespaces.
Both the surviving and replacement pairs must complete ten fresh,
distinct echoes before the final check for leftover namespaces.
The KUnit runner also checks the kernel's lookup isolation test.
The sanitizer variants include lockdep and KUnit. Inspect `client.log`
for the TAP results and `client.jsonl` for the stress output.
See the [status record](../docs/linux-ilnp-implementation-status.md)
for the tested revisions and limitations.

### Reference experiment

`nix run path:.#test-handover-vm -- --mode reference` runs the ping
and TCP attempts in fresh guests. It extracts the project's amd64 Debian
packages from the pinned archives without running package scripts. The
Nix compiler builds a C client against the shipped glibc 2.24-ilnp-1.3
startup objects and headers. Only the client probe loads that libc.
Both guests use the reference kernel and the router stays on v7.4.

The 2026-12-26 repeat confirmed that both historical endpoints answered
commands over ttyS1 in each experiment. The router answered over virtio.
As on 2026-12-25, the original client guest reported a kernel panic
while awaiting its first preferred address on c0.
Neither probe reached its first exchange. The available captures cover
setup only, so there is no wire compatibility verdict. This experiment
uses the shipped binaries and does not establish a source rebuild.

### Development kernel and C probe

For a local Linux worktree with the ILNP changes committed, set
`LINUX` to its absolute path and run from the ilnp-go root. This builds a
temporary diff from v7.4, compiles the C network selftest with the same
tree's experimental socket options, and boots the patched endpoints
against the stock router. Use a clean worktree to keep the probe and kernel
on the same revision.

```sh
export LINUX
base=$(jq -r .linux.rev upstream/pins.json)
git -C "$LINUX" diff "$base" HEAD > /tmp/ilnp-development.patch
runner=$(nix build --impure --no-link --print-out-paths --expr '
  let f = builtins.getFlake ("path:" + toString ./.);
  in import ./nix/kernel/development.nix {
    pkgs = f.inputs.nixpkgs.legacyPackages.x86_64-linux;
    linux = /. + (builtins.getEnv "LINUX");
    patch = /tmp/ilnp-development.patch;
  }')
"$runner/bin/test-handover-vm" --mode c --nonce 4
"$runner/bin/test-handover-vm" --mode c --nonce 12
```

Use the [directory replay command](#strict-handover-and-replay) on
each output with its matching nonce size.
