---
status: draft
direction: out
with: Saleem Bhatti (University of St Andrews)
channel: email
subject: ILNPv6 TCP on Linux 7.4, with a Go library and a repeatable test lab
drafted: 2026-12-27T06:05Z
sent:
in-reply-to:
---

Hi Saleem,

I have built an experimental ILNP implementation on current software,
working from RFCs 6740–6744 and your group's 4.9.52 kernel. I would value
your eye on it:

https://github.com/randomizedcoder/ilnp-go

- **Linux 7.4 port.** ILNPv6 for TCP as a patch series on a pinned
  upstream revision. No patched glibc: an application opts in with one
  socket option. One TCP connection stays open across four IPv6 prefixes.
- **Go library and tools.** A codec and resolver for NID, L64, L32 and LP,
  a dialer and listener for ILNPv6 sockets that plug into `net/http`, and
  a decoder that checks the Nonce options and Locator Updates in packet
  captures.
- **PowerDNS patches.** The authoritative server adds a node's other ILNP
  records to replies for NID, L64, L32 and LP queries, as RFC 6742 allows.
- **Docker patches.** Docker's built-in DNS answers NID and L64 queries
  for the containers of a network that opts in, from each container's
  IPv6 address. Two containers on the patched kernel find each other by
  name and hold an ILNP session.
- **Repeatable with Nix.** One flake pins every source, builds the
  kernels, and boots a router, a moving client and a fixed server under
  KVM. One command repeats the handover, and each run keeps its packet
  captures. Over 300 test variants are recorded with their evidence.
  Another command boots the patched kernel in one virtual machine, on a
  Mac or on Linux.
- **A question on the RFCs.** RFC 6740 §8 and RFC 6742 §1.2 disagree on
  whether ILNP records belong in replies to AAAA queries. I followed
  RFC 6742. The analysis:
  https://github.com/randomizedcoder/ilnp-go/blob/main/docs/ilnp-dns-additional-section-conflict.md
- **Still open.** TCP only, with one moving client and a fixed server. I
  have no interoperability result against your 4.9.52 kernel: its client
  guest panics in my lab while configuring its first address.

The "Where to start" table in the README is the quickest way in:
https://github.com/randomizedcoder/ilnp-go#where-to-start

Dave

## Notes

Check before sending:

- **"Over 300 test variants":** 336 of 336 verified in the
  [test tracker](../../../../../docs/linux-ilnp-testing-implementation-status.md),
  checked again on 2026-12-29.
- **"Two containers … hold an ILNP session":** cases DDNS-090 and 091 in
  the [Docker status record](../../../../../docs/docker-ilnp-dns-implementation-status.md):
  79 of its 81 cases pass and two are observations. The moby series is
  [pull request 4](https://github.com/randomizedcoder/moby/pull/4) on a
  fork, and is not sent to the moby project.
- **"One virtual machine, on a Mac or on Linux":** `nix run path:.#ilnp-vm`,
  see the [ILNP VM](../../../../../nix/README.md#ilnp-vm).

Revised on 2026-12-29:

- Added the Docker patches and the virtual machine.
- Dropped "One handover timeout under concurrent lab load is
  unexplained": finding F018 in the test tracker is fixed.

The longer [draft note on the RFC conflict](../../../../../docs/ilnp-dns-additional-section-conflict.md#draft-note-to-the-authors)
is separate and unsent. This message only points at the analysis.
