# ilnp-go

An experimental, end-to-end implementation of the
[Identifier-Locator Network Protocol](https://ilnp.cs.st-andrews.ac.uk/)
(ILNP) on current software: a Go library, a port of ILNPv6 TCP to Linux 7.4,
DNS patches for PowerDNS and for Docker, and a test lab that shows one TCP
connection staying open while its host moves between networks.

ILNP (RFC 6740–6744) splits an IPv6 address into a 64-bit **locator** (where a
node is reachable) and a 64-bit **node identifier** (who it is). Transport
sessions bind to the identifier, so a node can change locators — move networks,
multihome — without breaking connections. DNS publishes the parts as the
`NID`, `L64`, `L32` and `LP` resource records (RFC 6742).

> **Experimental.** The DNS resolver and its integration tests run on stock
> Linux. Keeping a TCP connection alive across IPv6 address changes requires
> the [experimental ILNPv6 kernel port](#linux-kernels).

## What this repository provides

| Part | What you get | Where |
|---|---|---|
| **Go library** | ILNP types, a codec for the four DNS record types, a resolver, a TCP dialer and listener for ILNPv6 sockets, and a packet decoder. Works with a released Go toolchain | [Approach](#approach), [layout](#layout) |
| **Command-line tools** | `ilnp-lookup` (like `dig`, for ILNP names), `ilnp-probe` (TCP test endpoints) and `ilnp-trace` (checks the packet capture of a handover) | [`cmd/`](cmd) |
| **Linux 7.4 kernel port** | ILNPv6 for TCP as a patch series on a pinned upstream revision, with kernel unit tests and a C test program. An application opts in on each socket | [Linux kernels](#linux-kernels), [patch series](upstream/patches/linux/README.md) |
| **DNS server patches** | PowerDNS returns a node's other ILNP records with the answer, as RFC 6742 allows | [PowerDNS patches](#powerdns-patches) |
| **Docker patches** | Docker's embedded DNS answers NID and L64 queries for the containers of a network that opts in, so an ILNP client finds a container by name. Tested with two containers on the patched kernel | [Docker patches](#docker-patches), [design](docs/docker-ilnp-dns-design.md), [fork pull request 4](https://github.com/randomizedcoder/moby/pull/4) |
| **Go and x/net patches** | Typed ILNP records for the DNS message package the Go standard library uses | [`upstream/`](upstream/README.md) |
| **Test lab** | Nix builds the kernels and boots a router, a moving client and a fixed server under KVM. Each run saves packet captures and a verdict that can be rechecked offline | [Integration tests](#integration-tests), [lab instructions](nix/README.md#linux-handover-lab) |
| **ILNP VM** | NixOS on the patched kernel in one virtual machine, on Apple silicon macOS and on Linux, with the probes on its `PATH` and a self-check. A second guest adds the patched Docker daemon | [ILNP VM](nix/README.md#ilnp-vm), [with Docker](nix/README.md#with-docker) |
| **Design and status records** | The port design, the test design, progress trackers with the evidence for each result, and the nine ILNP RFCs | [`docs/`](docs/README.md) |

Everything builds from one [Nix flake](nix/README.md) with pinned sources,
on x86_64 Linux, arm64 Linux and Apple silicon macOS. The kernel lab needs
x86_64 Linux with KVM. A Mac boots the patched kernel in one virtual
machine with `nix run path:.#ilnp-vm`.

## How this helps the ILNP project

The ILNP RFCs are Experimental. The Linux implementation the ILNP project
published is a [research kernel based on Linux 4.9.52](https://github.com/ilnp/ilnp-public-1/tree/068701b8ac26164d38a82b3a5008027539722787)
that needs a patched C library. This repository asks what it takes to run
ILNP on software in use today, and records the answer as code and tests.

- **ILNP on a current kernel.** The port applies to Linux 7.4. It keeps
  its state per network namespace, is off unless `CONFIG_IPV6_ILNP` is
  set, and leaves ordinary IPv6 working beside it. The
  [port design](docs/linux-ilnp-port.md) lists every file the 4.9.52 work
  changed and the decision taken for each.
- **No patched C library.** In the 4.9.52 kernel a patched glibc tells the
  kernel about ILNP peers over a private Netlink protocol number, which
  Linux has since assigned to another subsystem. Here an application sets
  [one socket option](upstream/patches/linux/README.md#socket-contract),
  so Go and C programs need nothing but the kernel. `ilnpnet.Dialer`
  plugs into `net/http`.
- **A handover anyone can repeat.** One command boots three virtual
  machines and moves a TCP connection across four IPv6 networks. A run
  passes only if both ends keep the same socket, there is no second TCP
  handshake, and the router's captures hold the Locator Updates, nonces
  and checksums the RFCs specify. The same cut on a stock kernel must
  break the connection, which shows the old path really went away.
- **Packets checked independently of the kernel.** `ilnpv6` decodes the
  captures in Go, and scapy rebuilds its test packets byte for byte, so
  the kernel is not only checked against itself.
- **Several hundred recorded test cases.** They cover lost and late
  Locator Updates, reordered segments, small MTUs, many streams sharing
  one session, 100 moves on one connection, and KASAN and KCSAN kernels.
  The [test tracker](docs/linux-ilnp-testing-implementation-status.md)
  links each case to its evidence and lists
  [what broke along the way](docs/linux-ilnp-testing-implementation-status.md#findings-and-regressions).
- **DNS from client to server.** The resolver finds ILNP nodes through
  the RFC 6742 records. BIND 9, Knot DNS and stock PowerDNS do not add a
  node's other ILNP records to a reply (BIND 9 does for LP queries), so
  the PowerDNS patches give the resolver a server that does.
- **Feedback on the specifications.** Building both ends exposed a
  [contradiction between RFC 6740 and RFC 6742](docs/ilnp-dns-additional-section-conflict.md)
  about ILNP records in AAAA replies. The analysis comes with options
  and a draft note to the RFC authors.
- **Changes in a form that can be reviewed.** The Linux, Go, x/net and
  PowerDNS changes are `git format-patch` series against pinned
  revisions, and `nix flake check` applies and tests them.

### What is still open

- **Scope.** The port covers unicast TCP over ILNPv6 with one moving
  client and a fixed server. UDP, ILNPv4, both ends moving at once and
  load sharing across locators are not covered. See the
  [limitations](docs/linux-ilnp-implementation-status.md#limitations-and-interoperability).
- **No test against the original implementation.** The lab boots the
  published 4.9.52 kernel packages, but the client guest panics while
  configuring its first address, so there is
  [no verdict on wire compatibility](nix/README.md#reference-experiment).
- **Nothing is submitted.** No patch series has gone to its project and
  the note to the RFC authors is unsent. The Docker series is open for
  review on a fork of moby only. See [not done](#roadmap).

### Where to start

| You want to | Go to |
|---|---|
| Resolve an ILNP name, on any of the three systems | [Quick start](#quick-start) |
| Try the ILNP kernel on a Mac, or in one virtual machine on Linux | [ILNP VM](nix/README.md#ilnp-vm) |
| Connect two Docker containers over ILNP, by name | [Docker patches](#docker-patches), then the [Docker guest](nix/README.md#with-docker) |
| Review the Docker DNS change | [Design](docs/docker-ilnp-dns-design.md), then [pull request 4 on the moby fork](https://github.com/randomizedcoder/moby/pull/4) |
| Watch a TCP connection survive four moves (x86_64 Linux with KVM) | [TCP handover](#tcp-handover), or the [five fast handovers](nix/README.md#fast-handovers) |
| Use ILNP from a Go program | [Quick start](#quick-start) and the [package examples](ilnpnet/example_test.go) |
| Review the kernel changes | [Port design](docs/linux-ilnp-port.md), then the [patch series](upstream/patches/linux/README.md) |
| See what was tested and what was found | [Implementation status](docs/linux-ilnp-implementation-status.md) and the [test tracker](docs/linux-ilnp-testing-implementation-status.md) |
| Understand the DNS rule this repository follows | The note below and the [RFC conflict analysis](docs/ilnp-dns-additional-section-conflict.md) |

> [!IMPORTANT]
> **Where the ILNP RFCs contradict each other, this implementation follows
> RFC 6742.**
>
> RFC 6740 §8 says DNS servers SHOULD add a node's ILNP records to replies
> for ordinary AAAA queries. RFC 6742 §1.2, the DNS specification it cites,
> allows them only in replies to NID, L64, L32 and LP queries. A client built
> to one and a server built to the other fall back to plain IP without any
> error.
>
> Here a host is an ILNP node **only if an explicit NID query returns
> records**. The resolver never sends an AAAA query to find out, and never
> reads ILNP records from an AAAA reply. Read the
> [analysis, options and draft note to the RFC authors](docs/ilnp-dns-additional-section-conflict.md).
> The [patched PowerDNS](#powerdns-patches) in this repository is a server
> that follows the same rule.

## Approach

1. **External module (this repo).** Works with a released Go toolchain.
   - `dnsrr`: typed codec for the four ILNP record types, on top of
     `golang.org/x/net/dns/dnsmessage`.
   - `resolver`: `LookupILNP`, an opt-in resolver with its own DNS client.
   - `ilnpnet`: TCP dialer and listener for ILNPv6 sockets, with an
     optional fallback to ordinary IP.
   - `ilnpv6`: decoder for the Nonce option and Locator Update messages,
     used to verify packet captures.
2. **Patch series (`upstream/`).** Changes to other projects, kept as
   `git format-patch` series that the flake applies, builds and tests:
   `golang.org/x/net`, the Go standard library, Linux 7.4 and PowerDNS.
   None has been submitted to its project.

The full engineering plan is in
[docs/go-ilnp-development.md](docs/go-ilnp-development.md).

## Roadmap

| Phase | Scope | Status |
|---|---|---|
| A | DNS codec: NID (104), L32 (105), L64 (106), LP (107) | done in `dnsrr` (on `UnknownResource`, no x/net fork); x/net Patch 1 in `upstream/patches/x-net/`, Go vendor integration (Patch 2) in `upstream/patches/go/` |
| B | Native resolver API: `LookupILNP` | done in `resolver`, see [what the resolver does](#what-the-resolver-and-dialer-do) |
| C | Test DNS servers and integration tests (no ILNP kernel) | done: in-process fake server, and flake checks against Knot DNS and against stock and patched PowerDNS |
| D | Dialing on an ILNP kernel and [TCP handover across four links](#tcp-handover) | done: `ilnpnet` on the [Linux 7.4 port](#linux-kernels); C and Go handovers passed under KVM, [implementation status](docs/linux-ilnp-implementation-status.md) |
| DNS server | [PowerDNS patches](#powerdns-patches): a server that adds ILNP records to replies for ILNP queries only | done against PowerDNS 5.1.7 in [`upstream/patches/pdns/`](upstream/README.md#powerdns); tested with the resolver |
| Docker | [Docker patches](#docker-patches): ILNP records for container names, per network | done against a pinned moby commit in [`upstream/patches/moby/`](upstream/README.md#docker), and open as [pull request 4](https://github.com/randomizedcoder/moby/pull/4) on the moby fork; two containers connect by name in the [Docker guest](nix/README.md#with-docker) |

Not done:

- No patch series is submitted upstream: x/net, Go, Linux, PowerDNS and
  moby changes all live in `upstream/patches/`. The moby series is also
  [pull request 4](https://github.com/randomizedcoder/moby/pull/4) on
  a fork, for review, and is not sent to `moby/moby`.
- The [draft note to the RFC authors](docs/ilnp-dns-additional-section-conflict.md#draft-note-to-the-authors)
  about the conflict is not sent, and no erratum is filed.
- The PowerDNS series has no settings documentation and no PowerDNS
  regression tests, and applies to the 5.1.7 release tarball only.

### What the resolver and dialer do

`resolver.LookupILNP`:

- Sends an NID query first. Records in the answer make the name an ILNP
  node; nothing else does.
- Uses the L64, L32 and LP records a server adds to its NID reply
  (RFC 6742 §2.1.4), and queries any type that is missing (§3.1).
  `IgnoreAdditional` turns this off.
- Sends the remaining locator queries in parallel, each name and type
  once, and follows LP records to their targets.
- Applies the `resolv.conf` search list and `ndots`, follows CNAMEs, and
  retries over TCP when a UDP reply is truncated.
- Reads `/etc/resolv.conf` again when the file changes.

`ilnpnet.Dialer`:

- Resolves the name once and connects to its I-LV candidates in order on
  sockets that accept only ILNPv6. This needs the [Linux 7.4 port](#linux-kernels)
  at both ends.
- Never downgrades to ordinary IP unless `Fallback` is set. Even then it
  falls back only for a host that is not an ILNP node or a kernel without
  ILNP, never after a failed lookup or a failed ILNP connection attempt.
- With `Fallback` set, looks up the A and AAAA addresses at the same time
  as the NID query, so a host without ILNP costs no extra round trip.
  It then connects to those addresses itself, with the same race between
  address families as `net.Dialer`.

`ilnpnet.ListenConfig` opens a listener that completes only ILNP
handshakes, and `ilnpnet.ConnInfo` reports the nonce sizes and current
I-LVs of a connection.

## PowerDNS patches

Of the servers [surveyed for the RFC conflict analysis](docs/ilnp-dns-additional-section-conflict.md#deployed-servers-follow-rfc-6742-or-do-less)
(BIND 9, Knot DNS, PowerDNS), none adds the ILNP records RFC 6742 allows
in a reply, apart from BIND 9 for LP queries. Against such a server the
resolver sends up to six queries to find one node in the test zone.
[Two patches](upstream/README.md#powerdns) to PowerDNS Authoritative
Server 5.1.7 add that processing, so the rule this repository follows has
a server as well as a client.

| Query type | The patched server adds to the additional section |
|---|---|
| NID, L32 or L64 | The other three ILNP record sets of the owner name (RFC 6742 §2.1.4, §2.2.4, §2.3.4) |
| LP | The L32 and L64 record sets of the owner name and of each LP target in the same zone (§2.4.4) |
| Anything else, A and AAAA included | Nothing (§1.2) |

- [Patch 1](upstream/patches/pdns/0001-auth-add-ILNP-additional-section-processing-RFC-6742.patch)
  adds the processing. Only records the zone is authoritative for are
  added: nothing from below a zone cut and nothing from another zone.
  An owner name synthesised from a wildcard gets none.
- [Patch 2](upstream/patches/pdns/0002-auth-leave-out-ILNP-additional-records-that-do-not-f.patch)
  covers a reply that does not fit the client's buffer. All the added
  ILNP records are left out, with their DNSSEC signatures, and the reply
  is not marked truncated ("if space permits", §1.2).
- The setting `ilnp-additional-processing` (default `yes`) turns it off.
- In a signed zone each added record set comes with its signature.

The flake takes the PowerDNS source from nixpkgs and applies the patches.
The first build compiles PowerDNS, which takes over ten minutes.

```sh
nix build path:.#pdns-patched      # the patched server
nix run path:.#pdns-test-server    # serves rfc6742.test. on 127.0.0.1:5354
dig @127.0.0.1 -p 5354 multi.rfc6742.test. NID +norec +noall +answer +additional
```

One NID query returns the answer and the node's other ILNP records:

```text
multi.rfc6742.test.  60  IN  NID  10 14:4fff:ff20:ee64
multi.rfc6742.test.  60  IN  LP   10 site.rfc6742.test.
multi.rfc6742.test.  60  IN  L64  20 2001:db8:2140:2000
multi.rfc6742.test.  60  IN  L32  10 192.0.2.1
multi.rfc6742.test.  60  IN  L64  10 2001:db8:1140:1000
```

The same query for `AAAA` returns the address and no ILNP records.

### PowerDNS tests

`nix build path:.#checks.x86_64-linux.test-pdns-ilnp -L` starts four
servers on loopback and runs the [additional section tests](resolver/integration_additional_test.go)
against each, using the zone [`rfc6742.test.`](testdata/zones/rfc6742.test.zone).

| Server | Expected |
|---|---|
| Patched | Exactly the records in the table above, for 23 queries |
| Patched, `ilnp-additional-processing=no` | No ILNP additional records |
| Stock PowerDNS 5.1.7 | No ILNP additional records |
| Patched, zone signed with ECDSA P-256 | Each added record set with its signature; the 596-byte reply arrives whole in a 596-byte buffer and without any ILNP additional records in a 595-byte one |

The tests also count the queries `LookupILNP` sends. The records found
are the same from both servers.

| Name in `rfc6742.test.` | Stock server | Patched server |
|---|---|---|
| `multi`: NID, L32, L64 and an LP record | 6 | 3 |
| `mobile`: NID and an LP record | 6 | 5 |
| `big`: NID and 40 L64 records | 4 | 3 |

`mobile` saves one query only. Its NID reply carries the LP record but
no L64 or L32 records, and RFC 6742 §3.1 has the resolver ask for a type
that is missing, since it may have been left out for space.

### PowerDNS limits

- The series applies to the 5.1.7 release tarball. Against the PowerDNS
  git tree four hunks need their context rebased.
- The PowerDNS bind backend answers SERVFAIL for ILNP records written in
  RFC 3597 generic syntax (`TYPE104 \# 10 …`). It cannot serve
  [`ilnp.test.`](testdata/zones/ilnp.test.zone), so these tests use a
  zone in RFC 6742 presentation format.
- Nothing is sent to the PowerDNS project.

## Docker patches

Many services run in Docker, and Docker's embedded DNS server forwards
every ILNP query, also for the name of a container on the same network.
An ILNP client asks for NID first, so it gets NXDOMAIN, or SERVFAIL on a
network without forwarding, and never learns that the container is an
ILNP node. [Four patches](upstream/README.md#docker) to the Docker
daemon (moby) add a network option, `com.docker.network.ilnp`. On a
network with the option the server answers from each container's IPv6
address: the low 64 bits are its node identifier and the high 64 bits
its locator.

```sh
docker network create --ipv6 -o com.docker.network.ilnp=true ilnp6
```

| Query for a container's name | The patched daemon replies |
|---|---|
| NID, on a network with the option | The node identifier of each IPv6 address of the name. The L64 records are in the additional section (RFC 6742 §2.1.4) |
| L64, on a network with the option | The locator of each address, each value once. The NID records are in the additional section (§2.3.4) |
| L32 or LP, or any ILNP type on a network without the option | Empty, NOERROR. Not forwarded |
| A, AAAA and the rest | As before |

- [Patch 1](upstream/patches/moby/0001-libnetwork-add-the-com.docker.network.ilnp-network-o.patch)
  adds the option and validates it. The daemon refuses it on a network
  without IPv6, with an IPv6 subnet that is not a /64, and on a network
  that is not local to the node. A daemon on Windows refuses `true`.
- [Patch 2](upstream/patches/moby/0002-libnetwork-answer-NID-and-L64-queries-in-the-embedde.patch)
  answers the queries. The records have a TTL of 600 seconds and
  preference 10. If a reply does not fit the client's buffer, all the
  additional records are left out and the reply is not marked truncated
  on their account, as in the [PowerDNS](#powerdns-patches) series.
- [Patch 3](upstream/patches/moby/0003-libnetwork-specify-ILNP-records-in-the-embedded-DNS.patch)
  adds the rows to moby's networking specifications.
- [Patch 4](upstream/patches/moby/0004-integration-networking-test-ILNP-records-in-the-embe.patch)
  adds integration tests with a real daemon and containers.
- A query for a name that is not a container's is forwarded as before.
- The daemon does not look at the kernel. Records do no harm without an
  ILNP kernel, and without one no ILNP connection is made.

The series is the branch `libnet-ilnp-dns` of
[`randomizedcoder/moby`](https://github.com/randomizedcoder/moby), a fork
of `moby/moby`, and is open for review there as
[pull request 4](https://github.com/randomizedcoder/moby/pull/4). It is
not sent to `moby/moby`. The flake pins the fork's `master` commit the
branch starts from and applies the patches to it.

```sh
nix build path:.#moby-patched         # the patched daemon, ./result/bin/dockerd
nix run path:.#ilnp-docker-vm         # a guest with that daemon on the ILNP kernel
nix run path:.#ilnp-docker-vm-check   # the end-to-end check, exits 0 on a pass
```

The check makes a network with the option and two containers on it,
`server` and `client`, and asks from the client for the server:

```sh
docker network create --ipv6 --subnet 2001:db8:1140:a000::/64 \
  -o com.docker.network.ilnp=true ilnpa
docker run -d --name server --network ilnpa \
  --ip6 2001:db8:1140:a000:14:4fff:ff20:ee64 ilnp-test:latest
docker run -d --name client --network ilnpa ilnp-test:latest
docker exec client ilnp-lookup server
```

```text
server. 600 NID 10 0014:4fff:ff20:ee64
server. 600 L64 10 2001:0db8:1140:a000

;; ILNPv6 candidates for server.
2001:db8:1140:a000:14:4fff:ff20:ee64	; L64 10, NID 10
```

Then the client finds the server by name and holds a strict ILNP session
with it, with 4-byte and 12-byte nonces. On a network without the option
the same client reports `not an ILNPv6 host` and sends no SYN. The check
runs on x86_64 Linux and on Apple silicon macOS: see the
[Docker guest](nix/README.md#with-docker).

| Document | Contents |
|---|---|
| [Design](docs/docker-ilnp-dns-design.md) | What Docker does today, the option, how the records are derived, the replies, the limits and risks, and the catalogue of test cases |
| [Implementation plan](docs/docker-ilnp-dns-implementation-plan.md) | Nine phases and 23 tasks, from the moby branch to the end-to-end check |
| [Status record](docs/docker-ilnp-dns-implementation-status.md) | The state of each task and case, with the run that is its evidence, and the findings of the reviews |
| [Fork pull request 4](https://github.com/randomizedcoder/moby/pull/4) | The four commits as moby would review them |
| [`upstream/` notes](upstream/README.md#docker) | The pin, how the series is built and checked, and how to change it |

### Docker tests

The design lists 81 cases, each positive, negative, boundary or corner.
The unit tests are tables whose rows carry a description and the
expected outcome.

| Layer | Cases |
|---|---:|
| The values derived from an address | 16 |
| The resolver's replies | 33 |
| Validation of the option | 20 |
| Integration: a real daemon and containers | 5 |
| End to end: two containers on the ILNP kernel | 7 |

- `nix build path:.#checks.x86_64-linux.test-upstream-moby -L` applies
  the series to the pin with no fuzz and no offset, then runs gofmt, vet
  and the four tests that need no root, under the race detector.
- The other unit tests need a network namespace and the integration
  tests a running daemon, which the Nix sandbox does not have. They run
  in moby's development container: the commands are in the
  [`upstream/` notes](upstream/README.md#docker).
- `nix run path:.#ilnp-docker-vm-check` runs the seven end-to-end cases.
  Five are asserted. Two are observations, of checksum offload and of
  connection tracking, and can never count as passed.
- In the [status record](docs/docker-ilnp-dns-implementation-status.md)
  79 cases pass and those two are observed.

### Docker limits

- Each container must turn transmit checksum offload off on `eth0`
  (`ethtool -K eth0 tx off`), or an ILNP connection times out.
- Connection tracking does not follow an ILNP session while
  `nf_conntrack_checksum` is 1, the default. Two containers on one
  network connect all the same. A published port and a connection
  between networks are not tested.
- Docker gives a container a different node identifier on each of its
  networks, so a connection does not survive a move between Docker
  networks. An address with the same low 64 bits on each, set by hand
  with `--ip6`, is the way around it, and is not tested.
- A name with several addresses gets every NID and every L64 record,
  and DNS cannot pair them. On a network with two IPv6 subnets a client
  may try a pair that does not exist. The tests use one subnet for each
  network.
- The series applies to one commit of the fork. It is reviewed on the
  fork only: nothing is sent to the moby project.

## Linux kernels

The [port design](docs/linux-ilnp-port.md) compares the original St Andrews
implementation with Linux 7.4. The [experimental socket options](upstream/patches/linux/README.md#socket-contract)
let a Go application opt in on individual IPv6 TCP sockets. The port is
disabled by default and tested with one moving client and a fixed server.

- **Linux 4.9.52 with ILNP** — the historical kernel for reproducing the
  original handover with patched glibc and a C client.
  <https://github.com/ilnp/ilnp-public-1/tree/068701b8ac26164d38a82b3a5008027539722787>
- **Linux 7.4** — the exact upstream revision for both the stock control
  and the new port. Building both from this revision isolates the effect
  of the ILNP patches.
  <https://github.com/torvalds/linux/tree/87b69755cfd30f028f8f8822a7f1ea88036f7d88>
- **Linux 7.4 with ILNP** — the [twenty patches](upstream/patches/linux/README.md)
  apply to that same upstream revision. The [ninth patch](upstream/patches/linux/0009.patch)
  moves the status query to option 81 and reports the peer's nonce size.
  The [tenth patch](upstream/patches/linux/0010.patch) adds kernel tests.
  The [eleventh patch](upstream/patches/linux/0011.patch) extends the C socket tests.
  The [twelfth patch](upstream/patches/linux/0012.patch) tests locator updates and deadlines.
  The [thirteenth patch](upstream/patches/linux/0013.patch) tests session limits and concurrent path changes.
  The [fourteenth patch](upstream/patches/linux/0014.patch) numbers the C probe's records and reports a running digest.
  The [fifteenth patch](upstream/patches/linux/0015.patch) disables TCP segmentation batching on strict sockets so each segment gets its own ILNP checksum.
  The [sixteenth patch](upstream/patches/linux/0016.patch) checks orderly shutdown in C.
  The [seventeenth patch](upstream/patches/linux/0017.patch) reports session and flow counts in KUnit builds.
  The [eighteenth patch](upstream/patches/linux/0018.patch) accepts nonce-authenticated data sent to the previous local locator before an update ACK.
  The [nineteenth patch](upstream/patches/linux/0019.patch) lets that packet reach path validation after session lookup.
  The [twentieth patch](upstream/patches/linux/0020.patch) resolves the previous interface for an unbound socket.
  The [commit list](upstream/patches/linux/commits) ends at `93b5a9624b51`.
  <https://github.com/randomizedcoder/linux/tree/93b5a9624b51d2c9070e419e134f3756b836a618>
  <https://github.com/randomizedcoder/ilnp-go/tree/main/upstream/patches/linux>

## Integration tests

The [ILNPv6 testing design](docs/linux-ilnp-testing-design.md) maps each
boundary test, cancelled handover, controlled link disruption and
endurance run to its expected result.
The [testing implementation plan](docs/linux-ilnp-testing-implementation-plan.md)
lists the inputs and expected outcomes for each variant. Follow the
[testing progress tracker](docs/linux-ilnp-testing-implementation-status.md)
for implementation, run results and findings.
The [C03 acceptance campaign](docs/linux-ilnp-testing-implementation-status.md#execution-history)
passed all 336 scheduled variants on one pinned candidate, then all nine
unchanged L11 checks. The 34-case soak and all five strict L11 traces
also passed offline replay. Two historical environment findings remain
recorded in the tracker.

For a quick development check on x86_64 Linux with KVM, run the
[five fast handovers](nix/README.md#fast-handovers). The Go and C probes
cross four links, retry a lost reply, wait for an address to become usable
and move two streams together. With prebuilt guest images the five runs
took [91 to 96 seconds](docs/linux-ilnp-testing-implementation-status.md#development-test-timings)
on the development host. The second command rechecked the evidence offline
in under a second.
Nix can reuse each successful run when building the extended suite.

```sh
nix build path:.#test-ilnp-fast --out-link result-fast --max-jobs 1 --keep-failed -L
result-fast/replay result-fast | cmp - result-fast/fast.json
```

Run the [extended tests](nix/README.md#extended-tests) to check all
286 required variants on x86_64 Linux with KVM. The combined report
connects each test ID to its Go, KUnit, C, namespace or KVM evidence.
Run the [soak tests](nix/README.md#endurance-and-seeded-handovers)
separately for the 34 endurance cases. The lab runs one live test per
builder at a time. For a [fresh campaign](nix/README.md#fresh-campaigns)
with a new run ID, use `nix run path:.#test-ilnp-campaign -- /tmp/ilnp-run-1`
and choose a new directory for each attempt.

```sh
nix build path:.#test-ilnp-extended --out-link result-extended --max-jobs 1 --keep-failed -L
nix build path:.#test-ilnp-soak --out-link result-soak --max-jobs 1 --keep-failed -L
```

The [late echo regression](nix/README.md#queued-delivery) holds server
echoes on the old locator until 50 ms after the first Locator Update ACK.
It runs with both nonce sizes and checks that the original socket delivers
all 43 markers through three moves. The queue log proves the release order;
packet replay checks both directions and all six update exchanges.

```sh
nix build path:.#test-ilnp-late-echo --max-jobs 1 --keep-failed -L
```

Run `nix build path:.#test-ilnp-unit --out-link result-unit` on
x86_64 Linux with KVM to check the [Go and kernel tables](nix/README.md#go-and-kernel-unit-tests).
The report matches 77 Go results to the plan and checks all 125 named
KUnit results on both endpoints. Use `go test ./...` for Go alone.

Run `nix build path:.#test-ilnp-wire --no-link --print-out-paths` on
x86_64 Linux with KVM for the [wire and identity tests](nix/README.md#wire-and-identity-tests).
They check nonce lengths, Locator Update encoding and rejection, checksums,
and whether changing a locator preserves the TCP socket. The output includes
each variant’s description, expected result and evidence from every required layer.

Run `nix build path:.#test-ilnp-contract --max-jobs 1 --no-link --print-out-paths`
for the [31 socket contract tests](nix/README.md#socket-contract-tests).
They check opt-in errors and retries, query lengths with different nonce
sizes at each end, and both sockets across a live move. Ordinary IPv6
echoes check reachability before and after a strict connection attempt
to a plain listener.

Run `nix build path:.#test-ilnp-locators --max-jobs 1 --no-link --print-out-paths`
for the [73 locator and timing tests](nix/README.md#locator-and-time-tests).
They check which addresses qualify, when an ACK can change the path,
and how the kernel handles deadlines across clock wrap. Two C runs
check that the original socket works after a move and after five
unanswered offers on the original link.

Run `nix build path:.#test-ilnp-sessions --max-jobs 1 --no-link --print-out-paths`
for the [22 session and isolation tests](nix/README.md#session-and-isolation-tests).
They fill and drain the session cache, check concurrent path updates
and reuse identical TCP tuples in separate namespaces. A live test
makes link 1 unreachable, verifies traffic stays on link 0, then
restores the route and checks that the original connection moves.
Two more runs interrupt the lab and check for leftover resources.

Run `nix build path:.#test-ilnp-tcp --max-jobs 1 --no-link --print-out-paths`
for the [36 TCP, MTU and shared-session tests](nix/README.md#tcp-and-mtu-tests).
They check exact byte delivery through retransmission and a stalled
receiver, distinguish orderly close from reset, and measure packet
lengths around the negotiated MSS at MTUs of 1500 and 1280 bytes.
The routed tests move one connection from 1500 to 1280 bytes and
back to 1500 on a third link. They also check that a 1279-byte link
cannot take over and that 1280- and 1281-byte links can.
After a move, the half-close test queues 4096 bytes and shuts down the
client's write side. The server waits for EOF before echoing the data.
Other runs move 4, 8 and 16 simultaneous TCP streams. Both kernels must
report one negotiated session and the original number of flows.

The [Go API and ordinary IPv6 checks](nix/README.md#go-api-and-ordinary-ipv6)
exercise `ilnpnet.Dialer`, `ListenConfig` and `ConnInfo` during a handover.
A separate run keeps a plain TCP stream on the fixed segment while the
strict stream migrates three times.

Run `nix build path:.#test-ilnp-paths --max-jobs 1 --no-link --print-out-paths`
for all 16 [single-stream schedules](nix/README.md#scheduled-handovers).
The overlap test adds three links before it removes any, checks the
complete locator set after each change and requires 70 marked echoes
on the original TCP connection. The stationary control keeps traffic
on link 0 for 20 seconds and rejects even one unanswered locator update.
Both tests run with 4-byte and 12-byte nonces.

The [reverse handover](nix/microvms/scenarios/reverse.json) starts on
link 3 and moves through 2 and 1 to 0. The runner and trace verifier
require the original handshake on link 3, six update exchanges and
43 marked echoes. The build replays every schedule from the five router
captures and checks both endpoints' socket identities. The
[16 verified runs](docs/linux-ilnp-testing-implementation-status.md#overlap-and-stationary-evidence)
completed 44 moves and 720 marked echoes.

Run `nix build path:.#test-ilnp-delivery --max-jobs 1 --no-link --print-out-paths`
to check [recovery and packet ordering](nix/README.md#queued-delivery).
The [locator recovery cases](docs/linux-ilnp-testing-implementation-status.md#locator-recovery-evidence)
hold a reply until link 1 disappears, lose the first reply, or suppress
replies through five attempts. The same sockets must keep echoing on
link 0, then move to link 1 on retry or link 2 after cancellation or
timeout. The tests compare captures on both sides of a private queue
and check every recorded socket query for an unexpected switch.

A separate test reverses two TCP segments on link 0. A capture at the
server proves they arrived out of order. Both applications must still
read the records in order and the same connection must move to link 1.
Calibration delays one request, drops the next once and
checks that retransmission restores the stream.

The [link condition tests](nix/README.md#link-conditions) keep traffic
on link 0 while link 1's IPv6 address is tentative. Separate runs delay
traffic on link 1 by 25 or 100 ms during handover, or pause forwarding
for 250 ms after link 0 goes down. The tests check when each delay
occurred and require the original sockets to deliver every echo in order.

The [endurance tests](nix/README.md#endurance-and-seeded-handovers)
keep one Go connection open through 100 handovers and check 1,110
distinct echoes. Another 32 runs vary the starting link, route, nonce
length, flow count and delay. Replay checks the original socket cookies
and compares each checkpoint with the saved packet captures.

The [namespace cycling test](nix/README.md#namespace-cycling) opens and
closes 100 strict connections in one guest. Each cycle reuses the same
addresses and ports in fresh namespaces and checks for leftover
namespaces and test processes.

The [debug kernel tests](nix/README.md#debug-kernel-regressions) repeat
locator recovery, interface reuse and resets on separate KASAN and KCSAN
builds with lockdep. Both nonce sizes use a C handover as a control.
Run `nix build path:.#test-ilnp-debug --max-jobs 1 --out-link result-debug` to keep
the captures, kernel logs and per-case results for replay.

The [two-flow scenario](nix/microvms/scenarios/two.json) moves both Go
streams from link 0 through links 1, 2 and 3. Each socket must retain
its cookie and return its own 43 markers across the six shared updates.
Two more scenarios [close one stream before a second move](nix/microvms/scenarios/close.json)
and [resume an idle stream on the new link](nix/microvms/scenarios/idle.json).
The [stream controls](nix/README.md#stream-controls-and-replay) also check
the order of TCP shutdown and compare each C endpoint's count and digest
with the reassembled packets.

### DNS resolution (available now)

The [DNS integration test](resolver/integration_test.go) starts with a real
Knot DNS server serving the [test zone](testdata/zones/ilnp.test.zone) on
loopback. It checks that the Go resolver combines one node identifier with
two locators to produce the expected IPv6 addresses and follows a locator
pointer for `mobile.ilnp.test.`. Run it with `nix flake check path:. -L`.

The same run starts stock and patched PowerDNS and checks the additional
section of each reply against RFC 6742, see [PowerDNS tests](#powerdns-tests).

### Stock TCP control (available now)

On x86_64 Linux with KVM access, run the [VM lab](nix/README.md#linux-handover-lab).

```sh
nix run path:.#test-handover-vm -- --mode smoke
nix run path:.#test-handover-vm -- --mode ipv6
```

The first command checks namespace setup and cleanup. The second boots
three guests and tests ordinary IPv6 on all four access links. It saves
router captures, serial logs and a JSON verdict. The [historical experiment](nix/README.md#reference-experiment)
is separate and currently fails during initial address configuration.

### TCP handover

Run the patched endpoint tests manually, or build the full KVM suite to
save both the stock and patched runs in one Nix store output.

```sh
nix run path:.#test-handover-vm -- --mode ilnp
nix build path:.#test-handover-kvm -L --no-link --print-out-paths
```

These targets boot private guests and leave the host kernel unchanged.
Regular `nix flake check path:.` runs independently of KVM.

The [four-link test](docs/ilnp-handover-test.md) uses Nix to launch three
VMs. A Go client has four links to a stock IPv6 router, each with a different
/64 prefix. A Go echo server stays on a fixed fifth link. The client resolves
the server once, dials on link 0 and sends numbered frames every 100 ms.
The server accepts once and closes its listener.

For each move in **0 → 1 → 2 → 3**, the runner checks the transition in three steps.

1. Bring up the next link while the old one still works. Check that the
   client's IPv6 prefix changes while its node identifier stays the same.
2. Capture the ILNP Locator Update and its acknowledgement at the router.
   Require a fresh, uniquely marked frame and its echo on the new link
   **before** cutting the old one.
3. Disable the old link at both ends and remove its return route. Only then
   generate a second marker. Require its echo and nine more replies on the
   new link. Buffered data from before the cut cannot satisfy this check.

A pass requires unchanged socket IDs (`SO_COOKIE`) at both endpoints,
continuous frame numbers and no second TCP handshake. Router captures
independently verify the path, TCP sequence numbers, ILNP nonces and checksums.

**Stock Linux control.** Repeat the cut with ordinary TCP bound to the
original address. The original stream must stop echoing while a separate
connection succeeds through the new link. This checks that the old path
really disappeared and the new one works.

The [final test suite](docs/linux-ilnp-implementation-plan.md#l11-final-integration-tests)
also covers returning to link 0 after expiry, concurrent streams, a kernel
built with ILNP disabled and ordinary TCP and UDP traffic during handover.
See the [lab instructions](nix/README.md#linux-handover-lab) to replay
the captures and the [run history](docs/linux-ilnp-implementation-status.md#run-history)
for timings and limitations. In the [verified run](docs/linux-ilnp-implementation-status.md#final-acceptance),
the four-link Go stream returned all 43 marked frames with a maximum echo
gap of 300 ms.

## Layout

| Path | Contents |
|---|---|
| `ilnp.go` | `NodeID`, `Locator64`, `Locator32`, I-LV assembly |
| `dnsrr/` | NID/L32/L64/LP RDATA codec |
| `ilnpv6/` | ILNPv6 wire decoder: Nonce option, ICMPv6 Locator Update, identifier-only checksums, packet walker; scapy-checked fixtures |
| `ilnpnet/` | Opt-in TCP dialer with optional fallback to ordinary IP, listener and negotiated socket queries |
| `resolver/` | `LookupILNP`: NID-first discovery, additional records, parallel locator queries, resolv.conf search and reload, CNAMEs, LP chase, UDP→TCP, owner-scoped results |
| `cmd/ilnp-lookup/` | dig-like CLI printing the records and ILNPv6 I-LVs |
| `cmd/ilnp-probe/`, `cmd/ilnp-trace/` | Strict TCP endpoints and router capture verifier |
| `internal/dnstest/` | In-process fake DNS server for tests |
| `testdata/zones/` | Test zones: `ilnp.test.` (Knot DNS, handover lab) and `rfc6742.test.` (PowerDNS) |
| `upstream/` | Pinned Go, x/net, Linux, PowerDNS and moby (Docker) sources and patches |
| `nix/` | Flake modules: dev shell, checks, tests, apps |
| `docs/` | Plans, design notes, test status, the [RFC conflict analysis](docs/ilnp-dns-additional-section-conflict.md) and the ILNP RFCs |
| `correspondence/` | [Messages to other people and projects](correspondence/README.md), drafts and sent, filed by date |

## Quick start

```sh
nix develop path:.               # Go 1.27, linters, dig, knot
go test ./...
nix flake check path:. -L        # every check: Go, Nix, fuzz smoke, DNS servers, patch series
nix run path:.#dns-test-server   # knotd serving ilnp.test. on 127.0.0.1:5353
dig @127.0.0.1 -p 5353 node.ilnp.test. TYPE104
nix run path:. -- -server 127.0.0.1:5353 mobile.ilnp.test
```

The first `nix flake check` builds the patched Go toolchain and the
patched PowerDNS, which takes a while. To run the quick checks alone, build
them by name, for example `nix build path:.#checks.x86_64-linux.test-go-unit -L`
(or `aarch64-linux`, `aarch64-darwin`).
The [target index](nix/README.md#checks) lists them.

### Platforms and cross builds

| System | What the flake provides |
|---|---|
| `x86_64-linux` | Everything, including the patched kernels, the KVM handover lab and the ILNP VM |
| `aarch64-linux` | Everything except the lab and its kernels |
| `aarch64-darwin` (Apple silicon macOS) | Dev shell, `ilnp-lookup`, `ilnp-trace`, the DNS test server, the patched Go and x/net, every check that runs without Linux, and the ILNP VM |

On macOS there is no native `ilnp-probe`, PowerDNS or kernel lab: each
needs Linux. The [ILNP VM](nix/README.md#ilnp-vm) is the way to the
patched kernel there: `nix run path:.#ilnp-vm` boots an arm64 NixOS guest
on it, with the probes inside. A target a system cannot run is absent
there, so `nix flake check path:.` passes on all three.

Each system also cross-compiles the binaries for the others:

```sh
nix build path:.#ilnp-go-linux-riscv64   # also linux-arm64, linux-s390x, darwin-arm64
ls result/bin                            # ilnp-lookup  ilnp-probe  ilnp-trace
```

On a Linux host `nix flake check` runs the unit tests for RISC-V, arm64
and big-endian s390x under qemu-user as well. See
[platforms](nix/README.md#platforms) and
[cross targets](nix/README.md#cross-targets) for the full tables.

`ilnp-lookup` (the default package) follows the LP and prints:

```text
mobile.ilnp.test. 60 NID 10 0014:4fff:ff20:ee64
mobile.ilnp.test. 60 LP  10 site.ilnp.test.
  site.ilnp.test. 60 L64 10 2001:0db8:8140:8000

;; ILNPv6 candidates for mobile.ilnp.test.
2001:db8:8140:8000:14:4fff:ff20:ee64	; L64 10, NID 10 via LP 10 site.ilnp.test.
```

From Go:

```go
set, err := resolver.LookupILNP(ctx, "mobile.ilnp.test")
if err != nil {
	return err // *net.DNSError; errors.Is(err, resolver.ErrNoLocator) etc.
}
for _, c := range set.Candidates() {
	fmt.Println(c.ILV) // 2001:db8:8140:8000:14:4fff:ff20:ee64
}
```

To connect, on a kernel with the [ILNP port](#linux-kernels):

```go
d := &ilnpnet.Dialer{
	Timeout:  10 * time.Second,
	Fallback: &net.Dialer{Timeout: 10 * time.Second}, // nil: ILNPv6 or an error
}
conn, err := d.DialContext(ctx, "tcp", "node.example:443")
if err != nil {
	return err
}
defer conn.Close()
if info, err := ilnpnet.ConnInfo(conn); err == nil {
	fmt.Println(info.Local, info.Peer) // current I-LVs; they change when a locator moves
}
```

`Dialer.DialContext` has the signature `http.Transport.DialContext`
expects. The [package examples](ilnpnet/example_test.go) show an HTTP
client and an ILNP-only HTTP server.

Flake refs use `path:.` because this repo uses SHA-256 git objects, which
Nix cannot read. See [nix/README.md](nix/README.md) for every target.

## References

The [offline RFC collection](docs/rfc/README.md) covers RFCs 6740–6748.

- [RFC 6740](docs/rfc/rfc6740.txt) — architecture
- [RFC 6741](docs/rfc/rfc6741.txt) — engineering considerations
- [RFC 6742](docs/rfc/rfc6742.txt) — DNS records
- [RFC 6743](docs/rfc/rfc6743.txt) — ICMPv6 locator update
- [RFC 6744](docs/rfc/rfc6744.txt) — IPv6 nonce option
- [draft-bhatti-ilnp-ip6-apps](https://datatracker.ietf.org/doc/draft-bhatti-ilnp-ip6-apps/)

## Licence

MIT — see [LICENSE](LICENSE).
