# ILNP Go project status

**25 December 2026 UTC · [PR #15](https://github.com/randomizedcoder/ilnp-go/pull/15) merged**

The Go probe kept one TCP connection open as the client moved across four
IPv6 prefixes. Both endpoints ran the experimental Linux 7.4 port. The
router ran stock Linux and captured traffic on all five links.

## What works

| Environment | Verified behavior |
|---|---|
| Stock Linux | The [Go resolver](../resolver/) combines NID and L64 records and follows LP pointers against a real Knot DNS server. |
| Stock Linux, TCP control | Cutting link 0 stopped the original address-bound stream. A fresh connection succeeded on link 1. |
| Patched Linux, ILNP disabled | The kernel refused strict ILNP sockets. Ordinary IPv6 TCP and UDP worked. |
| Patched Linux, ILNP enabled | C and Go sockets survived handover. Two Go streams also moved together, and a separate run returned to the first prefix after withdrawal. |

The [eight patches](../upstream/patches/linux/README.md) are packaged here.
Both endpoints must [opt in](../upstream/patches/linux/README.md#socket-contract)
before connecting or listening. Resolving an ILNP name alone does not
enable mobility. The lab uses [ilnp-probe](../cmd/ilnp-probe/) with the
standard Go toolchain.

## What the captures showed

The client dialed once and the server closed its listener after accepting.
For every move, the router saw a fresh marked request and echo on the new
link while both links were up. After the runner cut the old link and
removed its return route, the client sent a different marker. The
[trace verifier](../cmd/ilnp-trace/) matched both exchanges to the same TCP
sequence space. The socket cookies stayed constant at both ends.

| V02 scenario | Client links | Marked echoes | Longest echo gap |
|---|---|---:|---:|
| C | 0 → 1 | 21 | 124 ms |
| Go | 0 → 1 → 2 → 3 | 43 | 300 ms |
| Go, return to first prefix | 0 → 1 → 2 → 3 → 0 | 55 | 284 ms |
| Go, two streams combined | 0 → 1 → 2 → 3 | 86 | 102 ms |

In the single-stream Go run, the time from starting each new link to its
first marked echo was 3.779, 3.967 and 6.167 seconds. Traffic continued
during setup, so the [gap between replies](linux-ilnp-implementation-status.md#handover-measurements)
was much shorter.

All 13 regular Nix checks and all nine [KVM acceptance checks](linux-ilnp-implementation-plan.md#l11-final-integration-tests)
passed. Separate [regression runs](../nix/README.md#additional-regressions)
exercised retransmissions, MTU changes and socket teardown. Both debug
kernels (KASAN and KCSAN, each with lockdep) passed the five KUnit tests,
the stress test and a C handover.

## Reproduce the result

The [accepted build](linux-ilnp-implementation-status.md#final-acceptance)
used ilnp-go `44f412408bd8` and Linux 7.4 `87b69755cfd3` with the
[eight commits](../upstream/patches/linux/commits) through
[`fb96d9b5bed4`](https://github.com/randomizedcoder/linux/tree/fb96d9b5bed41d9378eabf32a2de8786474aa0f0).
Only documentation changed between that run and merge `b44b68a`.

From the repository root, run the regular checks, including DNS, without KVM.

```sh
nix flake check path:. -L
```

For the nine acceptance checks, use an x86_64 Linux Nix builder with the
`kvm` feature. The [VM lab](../nix/README.md#strict-handover-and-replay)
leaves the host kernel unchanged. Replay the four-link capture from the
build output with the same nonce size used by that scenario.

```sh
out=$(nix build path:.#test-handover-kvm -L --no-link --print-out-paths)
cat "$out/ilnp/go-handover/result.json" "$out/ilnp/go-handover/timing.json"
nix run path:.#ilnp-trace -- -dir "$out/ilnp/go-handover" -nonce 4
```

## Limits of the result

- The [Linux 4.9.52 client](../nix/README.md#reference-experiment) panicked
  during address setup in both the ping and TCP experiments. Compatibility
  with the historical implementation remains unknown.
- The lab covers one moving TCP client, a fixed server and overlapping
  links with offloads disabled. It does not establish simultaneous mobility,
  ILNP over UDP or behavior when the original link fails without warning.
- The socket ABI is experimental. Independent kernel review and upstream
  sign-off remain open. The [implementation tracker](linux-ilnp-implementation-status.md#limitations-and-interoperability)
  lists the receive cases covered only by KUnit and the limits of expiry testing.
