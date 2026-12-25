# Nix

`flake.nix` is a thin orchestrator; `nix/default.nix` wires the modules
below. Modelled on xtcp2's layout.

> This repository uses SHA-256 git objects, which Nix's libgit2 cannot open.
> Use `path:.` flake refs (`nix build path:.#…`); a bare `.` fails with
> `unknown object format 'sha256'`. `path:` also includes untracked files.

## Targets

| Command | What |
|---|---|
| `nix develop path:.` | Dev shell; `ilnp-help` lists commands |
| `nix build path:.` | `ilnp-lookup` (default package; `#ilnp-lookup` too) |
| `nix run path:. -- <args>` | `ilnp-lookup <args>` |
| `nix flake check path:. -L` | Every check below |
| `nix build path:.#checks.x86_64-linux.<name> -L` | One check |
| `nix run path:.#dns-test-server` | knotd serving `ilnp.test.` on 127.0.0.1:5353 (`LISTEN=addr@port`) |
| `nix run path:.#fuzz-all` | Every `Fuzz*` target, `FUZZTIME` (30s) each, `FUZZ_FILTER=<regex>` |
| `nix run path:.#upstream-checkout` | go + x/net at `upstream/pins.json` into `./build/` |
| `nix build path:.#x-net-patched` | x/net source with the patch series applied |
| `nix build path:.#go-patched` | Go toolchain with `upstream/patches/go` applied (`./result/bin/go`) |
| `nix fmt path:.` | nixfmt |

### Checks

| Name | What |
|---|---|
| `gofmt`, `go-vet`, `golangci-lint` | Go static analysis (`.golangci.yml`) |
| `nix-fmt`, `deadnix`, `statix` | Nix static analysis |
| `test-go-unit` | `go test ./...` |
| `test-go-race` | `go test -race ./...` (cgo) |
| `test-fuzz-smoke` | Every fuzz target for 5s |
| `test-ilnpv6-scapy` | scapy rebuilds `ilnpv6/testdata/fixtures.txt`, the Nonce, Locator Update and checksum bytes the Go tests decode |
| `test-dns-zone` | `kzonecheck`, then knotd on sandbox loopback and the `integration`-tagged tests (`dnsrr`, `resolver`) against it |
| `test-upstream-x-net` | x/net at its pin with `upstream/patches/x-net` applied: gofmt, vet, `dns/dnsmessage` tests, 5s of each fuzz target |
| `test-upstream-go` | Patched Go toolchain: gofmt and vet of the changes, the ILNP `net` tests, `go test -short net go/build`, `-race` on the DNS tests |
| `test-go-xnet-patched` | This module's vet and tests with the patched `dns/dnsmessage` swapped into `vendor/`: the resolver works whether ILNP bodies arrive typed or raw |

## Modules

| File | Role |
|---|---|
| `versions.nix` | Pinned tools, Go vendor hash — single source of truth |
| `packages.nix` | Dev shell package lists |
| `devshell.nix` | `mkShell` + `ilnp-help` |
| `lib/goSource.nix` | Source filter: drops docs/Nix so Go checks stay cached |
| `lib/goModules.nix` | Vendored module tree (`vendoredSource`) |
| `lib/mkGoCheck.nix` | Sandboxed Go check builder |
| `lib/mkGoBinary.nix`, `binaries.nix` | `cmd/<name>` binaries, version from `versions.nix` |
| `checks/`, `tests/` | Check sets merged into `checks` |
| `apps/`, `fuzz-all.nix`, `scripts/` | Apps and their scripts |
| `upstream/` | Patched x/net source, patched Go toolchain and their checks, from `upstream/pins.json` |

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
These tests establish the stock control only. The strict handover test is
tracked in the [implementation status](../docs/linux-ilnp-implementation-status.md).

### Reference experiment

`nix run path:.#test-handover-vm -- --mode reference` runs the ping
and TCP attempts in fresh guests. It extracts the project's amd64 Debian
packages from the pinned archives without running package scripts. The
Nix compiler builds a C client against the shipped glibc 2.24-ilnp-1.3
startup objects and headers. Only the client probe loads that libc.
Both guests use the reference kernel and the router stays on v7.4.

The 2026-12-25 run failed in both experiments. The original client guest
reported a kernel panic while awaiting its first preferred address on c0.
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

Run `nix run path:.#ilnp-trace < "$capture"` on each run's r0.pcap
and rs.pcap. The reader checks complete Ethernet records, validates the
ILNP checksums and compares the handshake and directional nonces. It
reports payload byte counts including retransmissions. It does not yet
reassemble TCP sequence ranges or establish a handover verdict.
