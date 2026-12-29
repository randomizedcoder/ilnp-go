# ILNP records in Docker's embedded DNS

**Design, reviewed · implementation in progress · Docker Engine (moby) at `02a6a8329638`**

Can one container reach another over ILNP by name? Not today. Containers
share the host kernel, so on an ILNP kernel their sockets can already opt
in. But Docker's embedded DNS does not answer NID or L64 queries for
container names, and this repository's dialer takes the NID reply as the
test for ILNP ([RFC 6742 governs](ilnp-dns-additional-section-conflict.md#recommendation)).

This document analyses what Docker does now and designs the change: a
per-network option that makes the embedded DNS publish NID and L64
records for the containers on that network. Many people test network
software in Docker, so this should make ILNP much easier to try.

The [implementation plan](docker-ilnp-dns-implementation-plan.md) orders
the work, and the
[implementation status](docker-ilnp-dns-implementation-status.md)
records progress, as for the
[testing design](linux-ilnp-testing-design.md).

| To check | Start here |
|---|---|
| What works in Docker without any change | [What works today](#what-works-today) |
| What the user types | [The network option](#d1-the-network-option) |
| Which query gets which reply | [Replies](#d4-replies) |
| Unit test tables | [Test case catalogue](#test-case-catalogue) |
| How the patch is pinned, built and proven | [Repository layout and Nix](#repository-layout-and-nix) |
| What is unknown or left out | [Limits and risks](#limits-and-risks) and [decided questions](#decided-questions) |

## Scope

**In scope**

- NID and L64 records for container names, aliases and
  `<name>.<network>` names, on networks that turn the option on.
- An authoritative empty reply to NID, L64, L32 and LP queries for any
  name Docker owns, on every network.
- Table-driven unit tests and integration tests in moby.
- A Nix check: the patched daemon on the ILNP kernel, two containers, one
  ILNP TCP connection made by container name.

**Out of scope**

| Left out | Why |
|---|---|
| LP and L32 records | The Linux port is ILNPv6 only. LP is a [later phase](#phases) |
| Swarm services and overlay networks | They publish no AAAA records, so there is no IPv6 address to derive from (`service_common.go:15`, `:58`) |
| Mobility between Docker networks | Needs a stable NID per container, see [R2](#limits-and-risks) |
| Windows containers | No ILNP kernel |
| A pull request to `moby/moby` | The change goes to the fork only, written to moby's rules so it could be proposed later |

## Sources

Moby paths are relative to `daemon/libnetwork/` in
[randomizedcoder/moby](https://github.com/randomizedcoder/moby/tree/02a6a8329638181e54b7e3d9afbcd70a99bba381)
at `02a6a8329638181e54b7e3d9afbcd70a99bba381` (`master`, 27 December
2026) unless they start with `daemon/`, `vendor/` or `integration/`.
Paths in this repository are relative to its root, at `77df0a8`.

## What works today

### Sockets: yes, with checksum offload off

- The Linux port keeps its ILNP state per network namespace, and the
  repository already makes ILNP connections between namespaces over veth
  (`nix/README.md:291-305`).
- An application opts in per socket with `IPV6_ILNP_STRICT`
  ([socket contract](../upstream/patches/linux/README.md#socket-contract)).
  A container needs no extra privilege for that.
- It works under Docker: two containers on one network hold a strict
  ILNP session, [DDNS-090](#integration-and-end-to-end). Each must first turn
  transmit checksum offload off on `eth0`, see
  [R3](#limits-and-risks). When this design was written that was a
  guess.

### DNS for container names: no

The embedded resolver answers five types from its own records and
forwards the rest:

| QTYPE | Handling | Source |
|---|---|---|
| A, AAAA, MX, PTR, SRV | Answered from Docker's records | `resolver.go:402-412` |
| Anything else, NID, L64, L32 and LP included | Forwarded to the external servers, even for a name Docker owns | `resolver.go:413-414`, spec row `docs/spec/container-dns.md:125` |

The external servers do not know container names. An NID query for one
therefore ends in one of two ways:

| Upstream | Reply | Effect on `ilnpnet.Dialer` |
|---|---|---|
| Reachable | NXDOMAIN | "Not ILNP". Falls back to A/AAAA if `Fallback` is set (`ilnpnet/dial.go:169-172`) |
| None, or forwarding is off (`--internal` network) | SERVFAIL (`resolver.go:473-477`) | A hard error, with no fallback (`ilnpnet/dial.go:159-174`) |

The SERVFAIL case is deliberate on the client side: a server failure must
not become a silent downgrade. So the resolver has to give a real answer.
Each such query also sends a container name to an outside server.

### DNS for outside names: yes

A query for a name Docker does not own is relayed and the reply returned
with all its sections (`resolver.go:511-585`). ILNP queries for outside
names work unchanged. [DDNS-025](#resolver-replies) confirms it: an NID
reply comes back with its additional L64 record, and with the TTL and
the preference that the outside server sent.

### The DNS library needs no change

The vendored `github.com/miekg/dns` v1.1.74 (`go.mod:63`) already has the
four types (`vendor/github.com/miekg/dns/types.go:93-96`) and their
structs (`types.go:1365-1408`):

```go
type NID struct { Hdr RR_Header; Preference uint16; NodeID uint64 }
type L64 struct { Hdr RR_Header; Preference uint16; Locator64 uint64 }
```

## Design

### D1 The network option

A network option, off by default:

```sh
docker network create --ipv6 -o com.docker.network.ilnp=true ilnp6
docker run -d --name server --network ilnp6 …
```

```yaml
networks:
  ilnp6:
    enable_ipv6: true
    driver_opts:
      com.docker.network.ilnp: "true"
```

- It is a libnetwork option, not a driver option, so it works with
  bridge, macvlan and ipvlan alike. It follows
  `com.docker.network.advertise_addr_nmsgs`: a constant in
  `netlabel/labels.go:50`, read from `n.DriverOptions()`
  (`network_unix.go:31-45`).
- Driver options are a free-form map, so there is no Engine API or CLI
  change. `docker network inspect` shows the option.
- Creating the network fails, with an error that names the option, when:

  | Condition | Why | Stage |
  |---|---|---|
  | The value is not a Go bool | As for `enable_ipv6` (`daemon/network.go:324-328`) | 1 |
  | The daemon runs on Windows | No ILNP kernel | 1 |
  | IPv6 is off | There is no address to derive records from | 2 |
  | The network is not local-scope: the driver's data scope is global, or the scope asked for is Swarm | Out of scope | 2 |
  | An IPv6 subnet in the request is not a /64 | The kernel only uses /64 addresses (`upstream/patches/linux/0006.patch:300`), and L64 is 64 bits. Docker accepts any length today (`drivers/bridge/bridge_linux.go:267-279`) | 2 |
  | An IPv6 pool that IPAM allocated is not a /64 | The same. A network created with no subnet gets its prefix from the default address pools, and the operator can set those to any size | 3 |

- No single point of `Controller.NewNetwork` has all these facts, so the
  checks run at three:

  | Stage | Where | What is known there |
  |---|---|---|
  | 1 | In `validateConfiguration` (`controller.go:562`, `network.go:394-405`), beside `validateAdvertiseAddrConfig` | The request's own options, nothing else |
  | 2 | After the `--config-from` settings are applied (`controller.go:597-605`), before the Swarm redirect (`:608-618`) | The effective settings and the driver's data scope (`:583`). Nothing is allocated yet |
  | 3 | After `ipamAllocate` and the `defer` that releases its pools (`:636-643`), before `addNetwork` (`:669`) | The pools IPAM allocated, in `n.ipamV6Info` |

  - Stage 1 alone is not enough. It runs before IPAM picks a subnet
    (`:562` against `:636`), so it cannot see the prefix of a network
    created with no subnet.
  - Stage 2 is after `--config-from` because such a network gets its
    options, IPv6 setting and subnets from the config-only network
    (`network.go:449-492`). It may carry no driver options of its own
    (`network.go:408-444`), so stage 1 has nothing to check on it.
  - Stage 2 is before the Swarm redirect because Swarm validates a
    network with this same call and stops at the redirect
    (`daemon/server/router/network/network_routes.go:264-273`). A later
    check would never run for it.
  - A failure at stage 3 returns an error after the `defer` is in place,
    so the existing rollback releases the IPv4 and IPv6 pools
    (`controller.go:639-643`). The driver network does not exist yet and
    nothing is stored, so there is nothing else to undo.
  - Stages 2 and 3 use one function for the prefix rule.
  - A config-only network is checked at stage 1 only: it goes straight
    to the store (`controller.go:577-581`). The other conditions are
    checked when a network is created from it.
  - A daemon restart does not run the checks. An existing network
    reserves the pool it already had (`controller.go:765-780`,
    `network.go:1534-1538`), so a restart never drops a network.

- The daemon does not probe the kernel for ILNP. The option numbers are
  private to the experiment, and DNS records do no harm on their own.
  Running an ILNP kernel is the operator's job.

**A network, not a container.** A strict ILNP client cannot connect to a
plain listener. A name that has an NID record but whose service never
opted in fails for strict clients. Putting ILNP services on their own
network keeps that visible. A per-container override is a
[later phase](#phases).

### D2 Deriving the records

Docker stores each name's IPv6 addresses as strings, per network
(`svcIPv6Map`, `network.go:54-66`). An endpoint's address is added when
it joins and removed when it leaves (`network.go:1312-1349`). The records
are derived from those addresses at query time. Nothing new is stored.

| Record | Value | Matches |
|---|---|---|
| L64 | High 64 bits of the address | `ilnp.ILV` (`ilnp.go:98-105`) |
| NID | Low 64 bits of the address | The kernel: the NID is the low 64 bits of the socket's address |

- Preference is 10 on every record: Docker makes no ordering claim.
- An address gives no record when it is IPv4, IPv4-mapped, not a unicast
  address with more than link scope (link-local, loopback, multicast,
  unspecified), or has a zero NID.
- Duplicate values are sent once. Three containers on one /64 behind one
  alias give three NIDs and one L64.
- A client rebuilds the address as L64 followed by NID, which is the
  address Docker assigned. The AAAA record for the same name stays as it
  is.

### D3 Backend interface

The resolver reads records through `DNSBackend` (`resolver.go:31-51`).
One method is added:

```go
// ResolveILNP returns the IPv6 addresses to derive ILNP records from.
// The bool is true if the name exists in the Docker domain. The slice is
// empty if the first network that has the name does not publish ILNP
// records, or has no IPv6 address for it.
ResolveILNP(ctx context.Context, name string) ([]netip.Addr, bool)
```

- `*Sandbox` implements it with the name search it already has
  (`sandbox.go:444-545`): candidates `a.b.c`, `a.b` in network `c`, and
  so on, aliases first, and the first network that knows the name
  decides. That is the rule for AAAA (spec row
  `docs/spec/container-dns.md:126`).
- `*Network`, the backend on Windows (`network_windows.go:51`), returns
  no addresses.
- One method, not `ResolveName` plus a flag lookup: both answers then
  come from the same network.
- Every test fake that embeds `DNSBackend` needs the method
  (`resolver_test.go:218-228`).

### D4 Replies

A new `handleILNPQuery` takes the four types in the `serveDNS` switch.

| Name | QTYPE | Answer | Additional | Forwarded |
|---|---|---|---|---|
| Docker name, ILNP network | NID | Its NIDs | Its L64s | No |
| Docker name, ILNP network | L64 | Its L64s | Its NIDs | No |
| Docker name, ILNP network | L32, LP | Empty, NOERROR | None | No |
| Docker name, other network | Any of the four | Empty, NOERROR | None | No |
| Not a Docker name | Any of the four | Upstream's | Upstream's | Yes, as today |
| Any | A, AAAA and the rest | As today | No ILNP records | As today |

- The additional records follow RFC 6742 §2.1.4 and §2.3.4, the rule the
  [PowerDNS patches](../upstream/README.md#powerdns) implement. A and
  AAAA replies get none (§1.2). This repository's resolver uses the
  additional records of an NID reply and skips the L64 query
  (`resolver/lookup.go:361-403`), so a lookup costs one round trip.
- **Behaviour change.** Rows 3 and 4 change one existing rule: today
  every unhandled type is forwarded, for Docker names too
  (`docs/spec/container-dns.md:125`). After the change the four ILNP
  types are answered for Docker names on every network, option or not.
  This fixes the SERVFAIL case above and stops those queries leaving the
  host. Other types are forwarded as before.
- Answers are shuffled, as A and AAAA answers are (`resolver.go:307`).

### D5 TTL and size

- TTL is 600 seconds, the same as the AAAA record of the same address
  (`respTTL`, `resolver.go:57`).
- The resolver already truncates its own replies to the client's buffer
  (`resolver.go:440-454`). `Msg.Truncate` sets TC when it drops any
  record, additional ones included
  (`vendor/github.com/miekg/dns/msg_truncate.go:86-87`).
- So `handleILNPQuery` removes the ILNP additional records itself when
  the full reply does not fit. TC is then set only when the answers do
  not fit. This is the rule of the PowerDNS patches: all the additional
  records or none, and no TC for their sake.
- The handler asks `Msg.Truncate`, on a copy of the reply, whether the
  additional records fit. So one measure of size decides both steps.
  `Truncate` sends a reply uncompressed if it fits that way, and treats
  a limit under 512 bytes as 512.

### D6 Documentation in moby

- New rows in `docs/spec/container-dns.md` §2 for each row of
  [D4](#d4-replies), and row `:125` reworded.
- The option's rows for `POST /networks/create` in
  `docs/spec/network-common.md` §1. moby has no list of the
  `com.docker.network.*` options: the specs and the comment in
  `netlabel/labels.go` are where it describes them.
- A row in the known divergences of `container-dns.md` for Windows,
  which refuses the option.

## Limits and risks

| ID | Limit or risk | Consequence | Handling |
|---|---|---|---|
| R1 | A name with several addresses gets every NID and every L64, and DNS cannot pair them | On one /64 every pair is valid. On a network with two IPv6 subnets a client may try pairs that do not exist | Document. One subnet per ILNP network in the tests |
| R2 | A container on two networks has a different NID on each: IPAM picks the low bits (`endpoint.go:1218-1296`) | The kernel needs the same NID on every locator, so moving between Docker networks keeps no connection | Out of scope. `--ip6` with matching low bits works by hand. [Later phase](#phases) |
| R3 | veth needs `ethtool -K <dev> tx off`, or an ILNP connection times out (`nix/README.md:315-318`) | A container needs `NET_ADMIN` and `ethtool` to turn it off on `eth0` | Measured, DDNS-094: confirmed. Both containers must turn it off on `eth0`. With it on at either end the SYN segments reach the server and no session forms. The host ends of the veth pairs need no change: DDNS-090 leaves them alone. Kernel follow-up: turn checksum offload off at opt-in, as patch 0015 does for GSO |
| R4 | An ILNP checksum leaves the locators out. Connection tracking validates checksums, and every container namespace has NAT rules for 127.0.0.11 (`resolver_unix.go:21-34`) | Packets may be marked invalid, and dropped where a rule drops invalid packets | Measured, DDNS-096: connection tracking does not follow an ILNP session. With `nf_conntrack_checksum` at its default of 1 the session works and none of its packets matches Docker's rule for established connections on the bridge. With 0, 11 match. Two containers on one network are not affected: Docker accepts what comes from the network's bridge without asking for the state. Whatever needs the state is: a published port, traffic between networks, a rule that drops invalid packets. None of that is tested. With ILNP in mind, set `net.netfilter.nf_conntrack_checksum=0` |
| R5 | Docker needs bridge, netfilter NAT and more in the kernel. The `ilnp-vm` kernel is a `defconfig` with modules off (`nix/kernel/ilnp.nix:39-41`) | The current guest cannot run Docker | Done: the kernel variant `docker`, package `ilnp-docker-kernel`, see [Nix](#end-to-end-check). The `vm` kernel lacks 14 of the 34 options moby's check requires |
| R6 | The fork's `libnet-resolver-metrics` branch is not merged and changes 110 lines of `resolver.go` | Conflict when both land | Base on `master`. See [decided questions](#decided-questions) |
| R7 | The option is accepted on a kernel without ILNP | Records are published that no socket can use. Strict clients fail, clients with a fallback use AAAA | Document |

## Tests

Unit tests are table-driven. Each table covers positive, negative,
boundary and corner cases. Each Go row has:

- `description`: what the row tests, starting with its ID from the
  catalogue, so a failure names its row.
- `expected`: the expected outcome. For a reply that is the header
  flags, the rcode, the answer and additional records, the number of
  authority records, the TC bit and the number of queries forwarded.
  Every reply is also checked for the question as it was asked, and
  for records of the Internet class only.

```go
tests := []struct {
	description string
	query       query        // name, qtype, transport, EDNS buffer
	backend     fakeBackend  // names, addresses, which networks publish ILNP
	expected    expectedReply
}{ … }
```

| Layer | Where | Runs |
|---|---|---|
| Unit: derivation | New test beside the function in `daemon/libnetwork/` | `make test-unit TESTDIRS=./daemon/libnetwork`, and the Nix check |
| Unit: replies | `resolver_test.go`, with `tstwriter` (`:35`), a fake backend and a counting upstream as in `TestProxyNXDOMAIN` (`:270`) | Same |
| Unit: reply order | The same fake backend: twenty replies, and how many orders their records come in | Same |
| Unit: option values | `parseILNPOption` alone: no controller, no root | Same |
| Benchmark | `BenchmarkILNPReplies`: one query through the resolver, with no socket | `go test -bench BenchmarkILNPReplies ./daemon/libnetwork` |
| Unit: option validation | Through `Controller.NewNetwork` on a test controller, as `newController` builds one (`libnetwork_linux_test.go:46-58`), so all three [stages](#d1-the-network-option) run. Rows on default pools give the controller its own `OptionDefaultAddressPoolConfig` | `make test-unit` only. The tests create a network namespace (`netnsutils.SetupTestOSContext`), so they need root and cannot run in the Nix build sandbox |
| Integration | `integration/networking/`, a real daemon and containers | `make test-integration TEST_FILTER=…` |
| End to end | Nix guest on the ILNP kernel | `nix run path:.#…`, see [below](#end-to-end-check) |

## Test case catalogue

Class is positive, negative, boundary or corner. The implementation plan
expands each row into its inputs. "Forwarded" is the number of queries
the fake upstream server receives.

### Derivation

One IPv6 address in, one NID and one L64 out.

| ID | Class | Description and input | Expected outcome |
|---|---|---|---|
| DDNS-001 | Positive | `2001:db8:1140:1000:14:4fff:ff20:ee64` | L64 `2001:0db8:1140:1000`, NID `0014:4fff:ff20:ee64` |
| DDNS-002 | Positive | A ULA address from Docker's default pool | L64 is the pool's /64, NID the low 64 bits |
| DDNS-003 | Negative | An IPv4 address | No record |
| DDNS-004 | Negative | IPv4-mapped `::ffff:192.0.2.1` | No record |
| DDNS-005 | Negative | The zero `netip.Addr` | No record |
| DDNS-006 | Boundary | Low 64 bits all ones | NID `ffff:ffff:ffff:ffff`, exact |
| DDNS-007 | Boundary | Low 64 bits `::1` | NID `0000:0000:0000:0001` |
| DDNS-008 | Boundary | Low 64 bits zero (subnet-router anycast) | No record |
| DDNS-009 | Corner | A link-local `fe80::/64` address | No record |
| DDNS-010 | Corner | An address with a zone, `%eth0` | Zone ignored, records as DDNS-001 |
| DDNS-011 | Boundary | `fe7f:ffff:ffff:ffff:ffff:ffff:ffff:ffff`, the last address before the link-local range | L64 `fe7f:ffff:ffff:ffff`, NID `ffff:ffff:ffff:ffff` |
| DDNS-012 | Boundary | `febf:ffff:ffff:ffff:ffff:ffff:ffff:ffff`, the last address of `fe80::/10` | No record |
| DDNS-013 | Boundary | `fec0::1`, the first address after the range | L64 `fec0:0000:0000:0000`, NID `0000:0000:0000:0001` |
| DDNS-014 | Negative | The loopback address `::1` | No record |
| DDNS-015 | Negative | A multicast address, `ff02::1` | No record |
| DDNS-016 | Negative | The unspecified address `::` | No record |

### Resolver replies

One query in, one reply out. Unless a row says otherwise the query is
over UDP with no EDNS, and the name has one address on one ILNP network.

| ID | Class | Description and input | Expected outcome |
|---|---|---|---|
| DDNS-020 | Positive | NID query | NOERROR, 1 NID answer, preference 10, TTL 600, 1 L64 additional, forwarded 0 |
| DDNS-021 | Positive | L64 query | NOERROR, 1 L64 answer, 1 NID additional, forwarded 0 |
| DDNS-022 | Positive | NID query over TCP | Records as DDNS-020 |
| DDNS-023 | Positive | NID query for `<name>.<network>` | As DDNS-020 |
| DDNS-024 | Positive | NID query for a network alias | As DDNS-020 |
| DDNS-025 | Positive | NID query, name not Docker's, upstream answers NID with L64 additional | Upstream's answer and additional relayed, forwarded 1 |
| DDNS-026 | Negative | NID query, Docker name on a network without the option | Empty NOERROR, forwarded 0 |
| DDNS-027 | Negative | L32 query | Empty NOERROR, forwarded 0 |
| DDNS-028 | Negative | LP query | Empty NOERROR, forwarded 0 |
| DDNS-029 | Negative | NID query, the name has an IPv4 address only | Empty NOERROR, forwarded 0 |
| DDNS-030 | Negative | NID query, name not Docker's, upstream answers NXDOMAIN | NXDOMAIN relayed, forwarded 1 |
| DDNS-031 | Negative | AAAA query | AAAA answer as today, no ILNP record in additional |
| DDNS-032 | Negative | A query | A answer as today, no ILNP record in additional |
| DDNS-033 | Boundary | NID query, the answers fit in 512 bytes and the additional records do not | Every NID answer, additional empty, TC clear |
| DDNS-034 | Boundary | NID query, the answers alone exceed 512 bytes | Truncated answer, TC set |
| DDNS-035 | Boundary | As DDNS-034 with an EDNS buffer of 1232 | Every answer, TC clear |
| DDNS-036 | Boundary | As DDNS-034 over TCP | Every answer and additional record |
| DDNS-037 | Boundary | A reply that is exactly the size limit, and one a byte longer. At 512 bytes (rows a and b), and at an EDNS buffer of 513 (row c) | Whole reply at the limit. A byte over: additional dropped, TC clear |
| DDNS-046 | Boundary | L64 query, the answers fit in 512 bytes and the additional records do not | Every L64 answer, additional empty, TC clear |
| DDNS-047 | Boundary | L64 query, the answers alone exceed 512 bytes | Truncated answer, TC set |
| DDNS-048 | Boundary | The 512-byte reply of DDNS-037, asked with an EDNS buffer of 100 | As DDNS-037a: 512 bytes is the least limit, the additional record stays |
| DDNS-038 | Corner | NID query, an alias shared by three containers on one /64 | 3 NID answers, 1 L64 additional |
| DDNS-039 | Corner | L64 query for the same alias | 1 L64 answer, 3 NID additional |
| DDNS-040 | Corner | Name on two of the client's networks, the first with the option | Records from the first network only |
| DDNS-041 | Corner | As DDNS-040, the first network without the option | Empty NOERROR: the first network decides, as for AAAA |
| DDNS-042 | Corner | NID query for a Docker name, no upstream configured and forwarding off | Records as DDNS-020, never SERVFAIL |
| DDNS-043 | Corner | NID query, the name in mixed case | Same reply as lower case |
| DDNS-044 | Corner | NID query for a single-label name not Docker's, `ndots` set | Forwarded 1, as other types are today |
| DDNS-045 | Corner | The backend returns a good address and two that fail derivation | Records for the good address only |
| DDNS-049 | Negative | L32 query, name not Docker's, upstream answers NXDOMAIN | NXDOMAIN relayed, forwarded 1 |
| DDNS-050 | Negative | NID query, name not Docker's, no upstream configured and forwarding off | SERVFAIL, as for every other type today |
| DDNS-051 | Corner | NID query, the only address of the name is link-local | Empty NOERROR, forwarded 0 |
| DDNS-052 | Corner | Twenty replies for a name with ten addresses, and for an alias of three containers: the order of the records in the answer and in the additional section (rows a to d) | More than one order wherever a section has several records. One order for a single record |

### Option validation

Network create. A failing row names the [stage](#d1-the-network-option) that
must reject it, and the test checks the error names the option.

| ID | Class | Description and input | Expected outcome |
|---|---|---|---|
| DDNS-060 | Positive | Option `true`, IPv6 on, one /64 subnet | Created, records published |
| DDNS-061 | Positive | Option `1` | As DDNS-060 |
| DDNS-062 | Negative | Option `true`, IPv6 off | Create fails at stage 2 |
| DDNS-063 | Negative | Option `yes`, not a Go bool | Create fails at stage 1 |
| DDNS-064 | Negative | Option `true`, bridge driver, scope Swarm | Create fails at stage 2, before the Swarm redirect and the "swarm is not active" error |
| DDNS-065 | Boundary | IPv6 subnet /64 | Created |
| DDNS-066 | Boundary | IPv6 subnet /63 | Create fails at stage 2 |
| DDNS-067 | Boundary | IPv6 subnet /65 | Create fails at stage 2 |
| DDNS-068 | Boundary | Two IPv6 subnets, a /64 and an /80 | Create fails at stage 2 |
| DDNS-069 | Corner | Option `false`, a /80 subnet | Created, no records |
| DDNS-070 | Corner | Option absent | Created, no records, replies as DDNS-026 |
| DDNS-071 | Corner | Option `true`, IPv4 off | Created, records published |
| DDNS-072 | Corner | Option `true`, no subnet given, default pool of /64s (`daemon/daemon.go:1825-1834`) | Created: stage 3 passes. Records published |
| DDNS-073 | Corner | Option `true`, no subnet given, the only default IPv6 pool is one /80 | Stages 1 and 2 pass. Create fails at stage 3 |
| DDNS-074 | Corner | After DDNS-073 fails, a create on the same controller without the option | Created with that /80. The failed create released its IPv4 and IPv6 pools |
| DDNS-075 | Positive | A `--config-from` network. Its config-only network has option `true`, IPv6 on and a /64 | Both created, records published |
| DDNS-076 | Negative | A config-only network with option `yes` | Create of the config-only network fails at stage 1 |
| DDNS-077 | Negative | A `--config-from` network. Its config-only network has option `true` and an /80 | The config-only network is created. The network made from it fails at stage 2 |
| DDNS-078 | Negative | Option `true`, overlay driver, whose data scope is global | Create fails at stage 2 |
| DDNS-079 | Boundary | The value of the option alone, 14 rows a to n: `true`, `false`, `TRUE`, `t`, `0`; `on`, `2`, `tRuE`; the empty string, no options, other options only; a leading space, a trailing newline, a quote | On, off, or refused with "must be a boolean" and the value quoted, as `strconv.ParseBool` reads it |

### Integration and end to end

Real containers. DDNS-080 to 084 run in moby's integration suite on any
kernel. DDNS-090 onward need the ILNP kernel and run in the
[Nix guest](#end-to-end-check).

The containers ask with `nc`: the `nslookup` of the suite's busybox
image knows no ILNP record type. Eight of the
[option cases](#option-validation) run in the integration suite too,
through the API, so that the specification's rows about the HTTP
status rest on a daemon: DDNS-060, 062, 063, 064, 067, 069, 073 and
074.

| ID | Class | Description and input | Expected outcome |
|---|---|---|---|
| DDNS-080 | Positive | A container queries NID and L64 for another on an ILNP network | The other's address, split as in D2 |
| DDNS-081 | Negative | The same on a network without the option | Empty NOERROR for NID, AAAA still answers |
| DDNS-082 | Boundary | An `--internal`, IPv6-only ILNP network | Records as DDNS-080, no SERVFAIL |
| DDNS-083 | Corner | The named container is stopped, then started with a new address | No records while stopped, then the new address |
| DDNS-084 | Corner | An ILNP network with no subnet given, then the daemon is restarted | The network is still there with the same subnet, records as DDNS-080 |
| DDNS-090 | Positive | A client connects to `server` by name with no fallback, 4-byte nonce. `tx off` on `eth0` of both containers. Once through `ilnpnet`, once through the socket options | Connected, `IPV6_ILNP_INFO` reports negotiated on both ends, bytes echoed, the SYN carries a destination option |
| DDNS-091 | Positive | The same with a 12-byte nonce | As DDNS-090 |
| DDNS-092 | Negative | The same client on a network without the option, no fallback. The server listens as in DDNS-090 | `ErrNotILNP`, and no SYN reaches the server |
| DDNS-093 | Negative | A strict client to a plain listener on an ILNP network | Connection fails after the client offered a session: at least one SYN reached the server and every one carried a Nonce. An ordinary client reaches the same listener. This is the cost recorded under D1 |
| DDNS-094 | Boundary | DDNS-090 without `tx off` on `eth0`: on neither container, on the client only, on the server only | Observed, not asserted: settles R3 |
| DDNS-095 | Corner | DDNS-092 with a fallback dialer, to a plain listener | Ordinary IPv6 connection to the address in the AAAA record |
| DDNS-096 | Corner | DDNS-090 with `nf_conntrack_checksum` on, then off, in the guest and in both containers | Observed, not asserted: settles R4 |

## Repository layout and Nix

### Where the change lives

| Step | Where | Notes |
|---|---|---|
| 1. Branch | `~/Downloads/moby`, from `master` at the pinned commit, in its own git worktree | The checkout has other worktrees and untracked files that must stay untouched |
| 2. Pull request | Into `randomizedcoder/moby` `master` | Moby's rules apply, see below |
| 3. Patch copy | `upstream/patches/moby/NNNN-*.patch`, from `git format-patch <pin>..HEAD` | As for [PowerDNS](../upstream/README.md#powerdns) |
| 4. Pin | `upstream/pins.json`, key `moby`: `url`, `rev`, `branch`, `hash` | `hash` is the NAR hash, as for `x-net` |

Moby's contribution rules differ from this repository's
(`CONTRIBUTING.md:64-108` in moby):

- Every commit has a `Signed-off-by` trailer from a real identity: Dave
  Seddon, with the address on the Linux patch series.
- No `Co-Authored-By` trailer for an AI. The pull request description
  says which tools were used and ends with `Created with: …`.
- Commit subjects start with the component, `libnetwork:`.
- Commits are atomic. Proposed series: the option and its validation,
  the resolver change with its tests, the spec rows, the integration
  test.

### Nix build and checks

A new `nix/upstream/moby.nix`, after `nix/upstream/pdns.nix`:

| Output | What it is |
|---|---|
| `moby-patched` | The pinned source with `upstream/patches/moby` applied, built into `dockerd` |
| `checks.test-upstream-moby` | The patches apply, and the derivation and reply unit tests pass. They need no root and no network namespace |

Nixpkgs builds Docker 29.10.1 from a release tag. The fork's `master` is
ahead of that tag, so the build method was the plan's first Nix task.
The nixpkgs recipe builds `master` unchanged, so that is the method:

1. Override the moby source of the nixpkgs `docker_29` package. Chosen:
   see the [build spike](docker-ilnp-dns-implementation-status.md#build-spike-evidence).
2. Not needed: a plain `buildGoModule` of `cmd/dockerd` and
   `cmd/docker-proxy`. The source vendors its dependencies, so
   `vendorHash = null`.

### End-to-end check

A second guest beside [`ilnp-vm`](../nix/README.md#ilnp-vm), with the
same PASS rule: the [guest check](#guest-check).

| Part | Design |
|---|---|
| Kernel | A new variant of `nix/kernel/ilnp.nix` with what Docker needs (bridge, netfilter NAT, connection tracking, the cgroup controllers). The existing kernels keep their derivations. Accepted when moby's `contrib/check-config.sh`, run in the guest, has no bad line under "Generally Necessary": the [kernel check](#kernel-check) |
| Daemon | `virtualisation.docker` with `moby-patched` |
| Images | Built by `dockerTools` and loaded at boot: the guest has no network |
| Client | Needs a probe that reads `/etc/resolv.conf`. `ilnp-lookup` does. `ilnp-probe` had its server and name fixed, and no fallback, so it takes all three as [flags](#probe-flags) |
| Offload | The check turns `tx off` on `eth0` from the guest, in the container's network namespace. That stands for a container with `NET_ADMIN` and `ethtool` |
| Verdict | From the probes: the client prints `connected` only after `IPV6_ILNP_INFO` reports a negotiated session, and each end logs a frame only after that check. The server's exit status is not used: it checks once more after the echo of the closing frame, when the client's FIN may have arrived, and the kernel reports a session only while the socket is established |
| Cases | DDNS-090 to 096 |
| Evidence | A case that fails shows the last lines of what it recorded: the client's and the server's output, the packets |
| Rerun | The check removes its containers and networks, and puts `nf_conntrack_checksum` back, on a pass and on a failure. `ilnp-docker-check` can run again in the same guest |
| Time limit | A check that hangs does not report. The unit that runs it at boot fails after 60 minutes, and the command that boots the guest stops it after 90. `ilnp-vm`: 30 and 45. A guest that had to be stopped has failed, whatever it reported before: the [guest check](#guest-check). A healthy run takes minutes: the limits are for a hang, and a loaded host has taken 21 minutes |
| Hosts | x86_64 Linux first. The guest is Linux on macOS too, so the same module should serve there |

### Probe flags

The client of `ilnp-probe` looks a name up and dials the address it
finds. Two flags say where and what, and a third what to do without ILNP
records. Their defaults are the handover
lab's, so the lab's command lines do not change. A server takes the
flags and does not use them.

| Flag | Value | Default |
|---|---|---|
| `-dns` | The DNS server, as `address:port`, kept in the address's shortest form. The address is unicast and not `::` or `0.0.0.0`, the port is not 0. Or `system`: the servers, search list and timeouts of `/etc/resolv.conf`, which in a container is what Docker wrote | `127.0.0.1:5353` |
| `-name` | The name to look up. Not empty, not an IP address, and without `:`, `[`, `]` or `%`, which a dialer would read as part of an address. Whether it is a host name is the resolver's to say. With a server named in `-dns` the name is looked up as it stands, with no search list | `node.ilnp.test.` |
| `-fallback` | With `-ilnpnet` only: give the dialer a fallback. When the name has no ILNP records, or the kernel has no ILNP, the client connects with ordinary IPv6, prints `ordinary` and the address it reached, and closes. The fallback asks the same DNS server for the address, after `/etc/hosts`, which Go's resolver reads first. The address it reaches must be the one on the command line. The client says `ordinary` only when the fallback dialer itself made the connection, not from what the socket reports afterwards | Off: no fallback |

The rule of the lab stays: the client dials only if the first
candidate has Locator preference 10 and is the address on the command
line. A container's records have preference 10.

The cases are rows of table-driven tests in
`cmd/ilnp-probe/dns_linux_test.go`. They are not among the 81 cases of
the [catalogue](#test-case-catalogue).

| Cases | Test | Checks |
|---|---|---|
| PROBE-001 to 039, 045 | `TestParseDNS` | The flags on the command line, 40 rows. A refused line is refused with the error that names its reason: a `-name` that is an address, in brackets or with a zone, a `-dns` that is unspecified, multicast or has port 0. A server's flags are checked too |
| PROBE-040 to 044, 046, 047 | `TestLookups` | The resolver built from `-dns`: one attempt and two seconds for a named server, `resolv.conf` for `system`. The name asked for: absolute with a named server, as written with `system` |
| PROBE-050 to 059, 100 to 104 | `TestTarget` | The raw client asks the given server for the given name, and refuses any address but the expected one. Which record types it asks for: all four for a node, NID alone otherwise. A server that fails. Labels of 63 and 64 bytes, names of 253 and 254 |
| PROBE-060 to 063 | `TestILNPNetLookup` | The `-ilnpnet` client asks the given server for the given name, and ends with an error and no connection when the name is not a node or the server is down |
| PROBE-070 to 078 | `TestParseFallback` | The `-fallback` flag: it needs `-ilnpnet`. 2 positive, 2 negative, 2 boundary and 3 corner rows |
| PROBE-080 to 088 | `TestFallback` | A name with an address and no ILNP records: an ordinary connection with the fallback, `ErrNotILNP` without it. Which queries were sent. No fallback when the ILNP lookup fails: SERVFAIL, no reply, server down. A name with both kinds of record. An address other than the one on the command line |
| PROBE-090, 091 | `TestRunOrdinary` | What the client prints: `ordinary` and the address for a fallback connection, and nothing for a failure |

### Kernel check

`ilnp-docker-kernel-check` runs moby's `contrib/check-config.sh` and
decides from its "Generally Necessary" section. It does not decide
from the script's exit status, which is not that section's verdict:

| The script ends with | When |
|---|---|
| 1 | A required option is missing. Or a limit outside the section is too low (`root_maxkeys`), or no storage driver has what it needs. Or it finds no kernel configuration, and prints no section |
| 0 | Also with a cgroup controller missing, or with cgroup v1, both inside the section |
| Anything else | The script did not finish: it stops at its first failing command, and a shell reports a signal as 128 and more |

The check:

- captures the output and the status apart, so that a status of 1
  cannot end the guest's check before the section is read and printed
- reads the section from its heading to the next heading, not to the
  next blank line: a line after a gap is still read
- fails if there is no section, or if `Optional Features` does not
  follow it: the script stops at its first failing command
- accepts a line only with a verdict it knows (`enabled`,
  `enabled (as module)`, `available`, `cgroupv2`,
  `enabled and tools installed`), and names the lines it refuses.
  Wording it does not know fails
- needs the cgroup v2 line and at least one kernel option
- with status 1 and a good section, passes, and prints the status and
  the script's limits
- with any other status that is not 0, fails, whatever the section
  says
- runs the script as a script, whatever its name looks like

The cases are the rows of `nix/vm/docker-kernel-check-test.sh`, each a
stand-in for the script: what it prints, on stdout and on stderr, and
the status it ends with. A row says what the check must print on each
of the two, or that it prints nothing there.
`checks.test-docker-kernel-check` runs them. They are not among
the 81 cases of the [catalogue](#test-case-catalogue).

| Cases | Class | Checks |
|---|---|---|
| KCHK-001 to 009, 041 | Positive | A good section passes: with status 0, with an option as a module, with status 1 for a low limit, which is shown, with an optional feature missing, with apparmor, with colour codes of one and of two numbers. The kernel configuration named after the script reaches it |
| KCHK-010 to 018, 042 | Negative | A missing option fails and is named, with status 1 and with status 0. So do cgroup v1, no cgroup hierarchy, a missing controller, no list of controllers and apparmor without its tools. A script that fails on stderr has its words shown |
| KCHK-020 to 028, 040 | Boundary | No section, no output, a section cut short, a section without the cgroup line or without an option, one option, status 2 and status 137 after a good report, no argument |
| KCHK-030 to 037, 043 | Corner | `missing` outside the section only, an unknown verdict, a verdict that only starts well, no such script, a second section, a blank line inside the section, no blank line before the next heading, a complaint on stderr inside the section, a script named `-c` |

### Guest check

`ilnp-vm-check` and `ilnp-docker-vm-check` boot a guest that checks
itself and powers off. Both hand its runner to `ilnp-guest-check`
(`nix/vm/guest-check.sh`), which passes only if both hold:

- the guest's console has the verdict, `ilnp-check: PASS` or
  `ilnp-docker-check: PASS`. The runner's exit status alone says nothing
  about what ran in the guest
- the runner then ends by itself, with status 0, within the time limit.
  A guest that reports and hangs is stopped, and has failed. So has one
  whose runner fails or is killed

The verdict is read as text, from the runner's stdout only. A failure
says what the guest reported and how its runner ended.

The cases are the rows of `nix/vm/guest-check-test.sh`, each a stand-in
for a runner: what it prints, how it ends, and the limit it is given.
`checks.test-guest-check` runs them. They are not among the 81 cases of
the [catalogue](#test-case-catalogue).

| Cases | Class | Checks |
|---|---|---|
| GCHK-001 | Positive | The verdict, then an end with status 0 |
| GCHK-010 to 012, 020 to 022, 026, 030, 031, 034 | Negative | No verdict: a failed check in the guest, no output, the verdict of another check. The verdict and then no end within the limit, which is the fault a review found, and no verdict and no end. The verdict and then status 1. No verdict and status 3. No such runner, a limit that is not a duration, an empty verdict |
| GCHK-002 to 004, 013, 014, 023, 032, 033 | Boundary | The verdict with no end of line, inside a console line, and before an end well inside the limit. A dot of the verdict is a dot. A verdict cut short. Status 255 after the verdict. No runner and no argument: the usage line |
| GCHK-005, 006, 015, 024, 025, 027, 035, 040 to 043 | Corner | The runner's arguments reach it. A verdict that starts with a dash, and a limit that does. The verdict on stderr only. A runner that is killed, one that ends with status 124 itself, and one that ignores the stop and is killed 30 seconds later. No file is left, after a pass and after a stop |

## Phases

| Phase | Content |
|---|---|
| 1, this design | The option, NID and L64, empty replies for Docker names, tests, Nix check |
| 2 | LP: each container's LP points at one name per network that holds the L64 |
| 3 | A stable NID per container, so every network gives it the same low 64 bits |
| 4 | Mobility: `docker network connect` and `disconnect` as a handover, L64 TTL lowered |
| Later | A per-container override. L32 if the Linux port gains ILNPv4 |

## Decided questions

The owner answered these on 27 December 2026. The
[status record](docker-ilnp-dns-implementation-status.md#decisions) holds
the same answers.

| Question | Answer |
|---|---|
| Option name: `com.docker.network.ilnp`, or a name that says DNS | `com.docker.network.ilnp` |
| Base of the branch: `master`, or on top of `libnet-resolver-metrics` | `master`, at the pin |
| L64 TTL: 600 seconds as AAAA, or lower for phase 4 | 600 seconds. Phase 4 can lower it |
| Empty replies for Docker names on every network, or only on ILNP networks | Every network, as [D4](#d4-replies) describes |
