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
- **Repeatable with Nix.** One flake pins every source, builds the
  kernels, and boots a router, a moving client and a fixed server under
  KVM. One command repeats the handover, and each run keeps its packet
  captures. Over 300 test variants are recorded with their evidence.
- **A question on the RFCs.** RFC 6740 §8 and RFC 6742 §1.2 disagree on
  whether ILNP records belong in replies to AAAA queries. I followed
  RFC 6742. The analysis:
  https://github.com/randomizedcoder/ilnp-go/blob/main/docs/ilnp-dns-additional-section-conflict.md
- **Still open.** TCP only, with one moving client and a fixed server. One
  handover timeout under concurrent lab load is unexplained. I have no
  interoperability result against your 4.9.52 kernel: its client guest
  panics in my lab while configuring its first address.

The "Where to start" table in the README is the quickest way in:
https://github.com/randomizedcoder/ilnp-go#where-to-start

Dave

## Notes

Check before sending. Both come from the
[test tracker](../../../../../docs/linux-ilnp-testing-implementation-status.md):

- **"Over 300 test variants":** 336 of 336 verified when this was drafted.
- **"One handover timeout … is unexplained":** finding F018, open when
  this was drafted. Drop the sentence if it has been closed.

The longer [draft note on the RFC conflict](../../../../../docs/ilnp-dns-additional-section-conflict.md#draft-note-to-the-authors)
is separate and unsent. This message only points at the analysis.
