# RFC conflict: ILNP records in replies to AAAA queries

**Analysis and recommendation · 25 December 2026 · implemented in this repository · not yet sent to the RFC authors**

The ILNP RFCs disagree about whether a DNS server adds a node's ILNP
records (NID, L64, L32, LP) to the additional section of a reply to an
ordinary AAAA query.

- [RFC 6740 §8](rfc/rfc6740.txt#L2104) says servers SHOULD do so.
  [RFC 6741](rfc/rfc6741.txt#L1169) and [RFC 6744](rfc/rfc6744.txt#L465)
  describe the same behaviour.
- [RFC 6742 §1.2](rfc/rfc6742.txt#L238), the DNS specification that
  RFC 6740 cites for this, says servers add those records only when the
  query type is NID, L64, L32 or LP.

**Recommendation:** treat RFC 6742 as correct. A client learns that a host
supports ILNP by sending an NID query, alongside its AAAA query, and never
from what an AAAA reply does or does not carry. The sentences in RFC 6740,
6741 and 6744 should be corrected by errata.

This repository implements that choice, and a
[test](../resolver/discovery_test.go) holds it in place. Step 4 of the
[development plan](go-ilnp-development.md#5-phase-b--native-resolver-api),
which would have read ILNP records from AAAA replies, is closed.

| To read | Go to |
|---|---|
| The exact passages | [The conflicting text](#the-conflicting-text) |
| Why an implementer should care | [What goes wrong](#what-goes-wrong) |
| Draft history, deployed servers, other DNS rules | [Context](#context) |
| The choices and their costs | [Options](#options) |
| What we propose and why | [Recommendation](#recommendation) |
| What the code does, and what is left | [Implementation](#implementation) |
| The message for the authors | [Draft note to the authors](#draft-note-to-the-authors) |

## The conflicting text

All four documents are Experimental RFCs from the IRTF Routing Research
Group, published together in November 2012. None updates another.
Quotations are verbatim from the copies in [rfc/](rfc/README.md), with
line breaks rejoined.

### Passages that put ILNP records in AAAA replies

**[RFC 6740 §8](rfc/rfc6740.txt#L2104), Backwards Compatibility and
Incremental Deployment** (the architecture document):

> When an IP host ("initiator") initiates a new network-layer session with
> a correspondent ("responder"), it normally will perform a DNS lookup to
> determine the address(es) of the responder. An ILNP host normally will
> look for Node Identifier ("NID") and Locator (i.e., L32, L64, and LP)
> records in any received DNS replies. DNS servers that support NID and
> Locator (i.e., L32, L64, and LP) records SHOULD include them (when they
> exist) as additional data in all DNS replies to queries for DNS AAAA
> records [RFC6742].

The [paragraph after next](rfc/rfc6740.txt#L2120) gives the client's rule:

> If the initiator node does not find any ILNP-specific DNS resource
> records for the responder node, then the initiator uses classic IP for
> the new network-layer session with the responder, rather than trying to
> use ILNP for that network-layer session.

**[RFC 6741 §8.4](rfc/rfc6741.txt#L1169), IP/ILNP Dual Operation and
Transition** (the engineering document):

> During a long transition period, a node that is ILNP-capable SHOULD have
> not only NID and L32/L64 (or NID and LP) records present in its
> authoritative DNS server but also SHOULD have A/AAAA records in the DNS
> for the benefit of non-upgraded nodes. Then, when any CN performs an
> FQDN lookup for that node, it will receive the A/AAAA with the
> appropriate NID, L32/L64 records, and/or LP records as "additional
> data".
>
> Existing DNS specifications require that a DNS resolver or DNS client
> ignore unrecognised DNS record types. So, gratuitously appending NID and
> Locator (i.e., L32, L64, or LP) records as "additional data" in DNS
> responses to A/AAAA queries ought not to create any operational issues.

**[RFC 6741 §6.2](rfc/rfc6741.txt#L932), Network Connectivity/Locator
Changes**, assumes the same for LP records:

> Correspondents of a node on a mobile subnetwork using this DNS
> performance optimisation would initially perform a normal FQDN lookup
> for a node. If that lookup returned another FQDN in an LP record as
> additional data, then the correspondent would perform a lookup on that
> FQDN and expect an L32 or L64 record returned as additional data, in
> order to learn the Locator value to use to reach that target node.

**[RFC 6744 §6](rfc/rfc6744.txt#L465), Backwards Compatibility** (the
IPv6 Nonce option):

> A host that has been enhanced to support the Identifier/Locator Split
> operating mode SHOULD look for Node Identifier ("NID") and Locator
> ("L64") records in any received DNS replies. DNS servers that support
> Identifier and Locator (i.e., L64 or LP) records might include them
> (when they exist) as additional data in all DNS replies to DNS queries
> for DNS A or AAAA records associated with a specified DNS FQDN.

### Passages that keep them out

**[RFC 6742 §1.2](rfc/rfc6742.txt#L238), Terminology** (the DNS
specification):

> In this document, the term "ILNP-aware" applied to a DNS component
> (either authoritative server or cache) is used to indicate that the
> component attempts to include other ILNP RRTypes to the Additional
> section of a DNS response to increase performance and reduce the number
> of follow-up queries for other ILNP RRTypes. These other RRsets MAY be
> added to the Additional section if space permits and only when the QTYPE
> equals NID, L64, L32, or LP. There is no method for a server to signal
> that it is ILNP-aware.

**[RFC 6742 §2.1.4](rfc/rfc6742.txt#L378)** is the rule for NID queries.
[§2.2.4](rfc/rfc6742.txt#L521), [§2.3.4](rfc/rfc6742.txt#L655) and
[§2.4.4](rfc/rfc6742.txt#L777) give the matching rule for L32, L64 and LP
queries. There is no such rule for A or AAAA.

> To improve performance, ILNP-aware DNS servers and DNS resolvers MAY
> attempt to return all L32, L64, and LP records for the same owner name
> of the NID RRset in the Additional section of the response, if space
> permits.

**[RFC 6742 §3.1](rfc/rfc6742.txt#L851), Use of ILNP Records**, tells the
client not to depend on additional data at all:

> Credible anecdotal reports indicate at least one DNS recursive cache
> implementation actively drops all Additional Data records that were not
> expected by that DNS recursive cache. […] So a DNS stub resolver sending
> queries to a DNS resolver cannot be certain if they have obtained all
> available RRtypes for a given owner name. Therefore, the DNS stub
> resolver SHOULD send follow-up DNS queries for RRTYPE values that were
> missing and are desired, to ensure that the DNS stub resolver receives
> all the necessary information.

### Where they differ

| Question | RFC 6740 §8 | RFC 6741 §8.4 | RFC 6744 §6 | RFC 6742 |
|---|---|---|---|---|
| ILNP records in a reply to an AAAA query | SHOULD | "will receive" | "might" | Not allowed: "only when the QTYPE equals NID, L64, L32, or LP" |
| In a reply to an A query | Not mentioned | Yes | "might" | Not allowed |
| In a reply to an NID, L64, L32 or LP query | Not mentioned | Not mentioned | Not mentioned | MAY |
| Client must also query explicitly | Not mentioned | Not mentioned | Not mentioned | SHOULD (§3.1) |

Three things conflict:

1. **Which queries.** RFC 6740 requires the records on AAAA replies.
   RFC 6742 limits them to the four ILNP query types.
2. **How strongly.** RFC 6740 says SHOULD. RFC 6742 says MAY even for the
   queries it allows.
3. **The citation.** RFC 6740 cites RFC 6742 for its sentence, and
   RFC 6742 says the opposite.

The other three documents also disagree among themselves about A queries
and about the strength of the rule.

## What goes wrong

Two implementers who each follow one RFC faithfully can build a client and
a server that never use ILNP with each other.

1. The client follows RFC 6740 §8. It sends its usual AAAA query and looks
   for ILNP records in the reply.
2. The server follows RFC 6742. It answers with the AAAA records and
   nothing else, because the query type is not an ILNP type.
3. The client finds no ILNP records and, as RFC 6740 §8 tells it, "uses
   classic IP".

Nothing fails and nothing is logged. The connection works over plain IPv6,
so mobility and multihoming are lost without any sign of a fault. The same
happens with a server that does follow RFC 6740 whenever a cache on the
path drops the additional records, which RFC 6742 §3.1 reports caches do.

## Context

### Both statements date from the first drafts

The conflict was not introduced by a late edit. Both statements are in the
first Routing Research Group drafts, all dated 9 January 2012.

| Draft | Text |
|---|---|
| `draft-irtf-rrg-ilnp-arch-00` | "records SHOULD include them (when they exist) as additional data in all DNS replies to queries for DNS AAAA records [ILNP-DNS]" |
| `draft-irtf-rrg-ilnp-noncev6-00` | "SHOULD include them (when they exist) as additional data in all DNS replies to DNS queries for DNS A or AAAA records" |
| `draft-irtf-rrg-ilnp-dns-00` | "These other RRsets are added to the Additional section if space permits and only when the QTYPE equals ID, L64, L32, or LP." |

The DNS draft made the point a second time, in its record-type
application: the processing "only applies when the QTYPE is either ID,
L32, L64, or LP", and "No changes are required for existing deployed DNS
servers or DNS caches."

One edit points to which side the authors settled on. In the last Nonce
draft (`-06`, 10 July 2012) "SHOULD include" became "might include", the
wording now in RFC 6744. The architecture draft of the same date kept
"SHOULD". Our reading is that the requirement was being withdrawn and
RFC 6740 §8 was missed. Only the authors can confirm that.

### The DNS specification is the authority here

RFC 6742 is the document that defines the records and their handling. It
has a DNS specialist as third author, and RFC 6740 defers to it by
citation. RFC 6740, 6741 and 6744 mention the behaviour in passing, in
sections about backwards compatibility.

### AAAA queries have their own rule

[RFC 3596 §2.3](https://www.rfc-editor.org/rfc/rfc3596.html#section-2.3),
an Internet Standard, defines the AAAA query:

> A type AAAA query does not trigger additional section processing.

[RFC 3597 §8](https://www.rfc-editor.org/rfc/rfc3597.html#section-8) lets
a new record type define additional section processing for itself, and
requires that it stay optional:

> Future RR type specifications MAY specify type-specific additional
> section processing rules, but any such processing MUST be optional as it
> can only be performed by servers for which the RR type in case is known.

RFC 6742 stays inside both rules. RFC 6740 §8 changes the handling of an
existing query type, which RFC 3596 rules out, and none of the ILNP RFCs
updates RFC 3596.

### Deployed servers follow RFC 6742, or do less

Source read on 25 December 2026.

| Server | AAAA query | NID, L64, L32 query | LP query |
|---|---|---|---|
| BIND 9 (`main`, `lib/dns/rdata`) | Adds nothing | Adds nothing | Adds the L32 and L64 records of the LP target |
| Knot DNS (`master`, `knot_rrtype_additional_needed`) | Adds nothing | Adds nothing | Adds nothing |
| PowerDNS Authoritative Server (development tree of September 2026, `PacketHandler::doAdditionalProcessing`) | Adds nothing | Adds nothing | Adds nothing |

All three know the four ILNP record types. We found no server that adds
ILNP records to AAAA replies. PowerDNS 5.1.7 is also checked by
test, see [patched PowerDNS](#a-server-that-does-the-same-patched-powerdns). Knot DNS is the server this repository tests
against.

### Additional data is the least dependable part of a reply

- **It can be dropped silently.**
  [RFC 2181 §9](https://www.rfc-editor.org/rfc/rfc2181.html#section-9)
  says a server that lacks room omits the whole record set and leaves the
  truncation bit clear. The client cannot tell "omitted" from "does not
  exist".
- **It is the lowest-ranked data.**
  [RFC 2181 §5.4.1](https://www.rfc-editor.org/rfc/rfc2181.html#section-5.4.1)
  ranks additional information last for trustworthiness, and says it
  should not be cached in a way that lets it be returned as an answer.
- **Its absence proves nothing.** An explicit NID query gets a definite
  answer: the records, or an empty reply that a resolver can cache and
  DNSSEC can authenticate. A missing additional record has neither
  property.

### How newer DNS designs solve the same problem

Service binding records
([RFC 9460 §4](https://www.rfc-editor.org/rfc/rfc9460.html#section-4))
faced the same need: tell a client about a capability before it connects.
The design attaches additional data to replies for the new query type,
leaves A and AAAA replies alone, and has clients send the new query next
to the address queries. Clients already send AAAA and A queries together
([RFC 8305 §3](https://www.rfc-editor.org/rfc/rfc8305.html#section-3)), so
a further parallel query costs no extra round trip.

## Options

### Option 1: RFC 6742 governs

Servers add ILNP records only to replies for NID, L64, L32 and LP queries.
A client that wants ILNP sends an NID query, in parallel with its AAAA
query, and decides from that answer. Errata correct RFC 6740, 6741
and 6744.

- **For:** it agrees with the DNS specification, with RFC 3596 and 3597,
  and with every server we examined.
- **For:** it works today through any resolver or cache that handles
  unknown record types, with no server changes.
- **For:** the client gets a definite yes or no that can be cached and
  authenticated, so a dropped record cannot silently downgrade a session
  to plain IP.
- **For:** it is the pattern later DNS work adopted for the same problem.
- **Against:** an ILNP client sends one more query for every name it
  resolves, and most names will have no NID record. Caching of empty
  answers limits the cost, and the extra query does not delay the
  connection when sent in parallel.
- **Against:** three RFCs need correcting, and the narrative in RFC 6740
  and 6741 of "one lookup returns everything" no longer holds.

### Option 2: RFC 6740 governs

RFC 6742 is amended so that ILNP-aware servers and caches SHOULD add ILNP
records to replies for AAAA queries, and for A queries to match RFC 6741
and 6744.

- **For:** a client can learn of ILNP support from the AAAA query it
  already sends, with no extra query when every server and cache on the
  path cooperates.
- **For:** it matches three of the four documents as written.
- **Against:** it contradicts RFC 3596 §2.3. An Experimental IRTF document
  would be changing the behaviour of a query type defined by an Internet
  Standard.
- **Against:** it cannot be relied on. Caches drop the records and servers
  omit them without notice, so RFC 6742 §3.1 still requires the explicit
  queries. The client is no simpler, and a client that skips those queries
  has the [silent fallback](#what-goes-wrong).
- **Against:** it helps a typical client only if the recursive resolver it
  uses is ILNP-aware as well. Authoritative support alone is not enough.
- **Against:** every AAAA reply for an ILNP node grows by up to four
  record sets, plus their signatures in a signed zone, for all clients.
  Most of those clients will not be ILNP nodes.
- **Against:** no server we examined does this, so the amendment would
  describe behaviour that does not exist.

### Option 3: tolerant clients

The specification follows option 1, and clients also accept ILNP records
found in an AAAA reply when a server happens to send them.

- **For:** a client would interoperate with any server built to RFC 6740.
- **Against:** no such server is known, so the code path could be tested
  only against our own test server.
- **Against:** the client must still send the NID query, so nothing is
  saved in the normal case.
- **Against:** it acts on the least trustworthy part of a reply, for a
  decision (ILNP or plain IP) that the NID answer already settles.
- **Against:** it keeps the ambiguity alive in running code.

### Option 4: a new explicit signal

A future revision of the ILNP DNS specification could define a way to
learn of ILNP support in one exchange, with proper negative answers.

- **For:** it could remove the extra query without the weaknesses of
  option 2.
- **Against:** it needs new specification work and deployment. An erratum
  cannot do it, and it does not resolve the present conflict.

### Comparison

| | Option 1 | Option 2 | Option 3 | Option 4 |
|---|---|---|---|---|
| Consistent with RFC 3596 and 3597 | Yes | No | Yes | Depends on design |
| Works with servers deployed today | Yes | No | Yes | No |
| Definite, cacheable "not ILNP" answer | Yes | No | Yes | Depends on design |
| Extra query per lookup | One, in parallel | None at best, one in practice | One, in parallel | None |
| Documents to correct | 6740, 6741, 6744 | 6742, and a conflict with 3596 | 6740, 6741, 6744 | New document |

## Recommendation

Adopt **option 1**.

The deciding point for the long term is how a client finds out that a peer
supports ILNP. That decision selects the protocol for the session, so it
needs an answer that is explicit, cacheable and open to authentication.
An NID query gives that. A record that may or may not have survived in the
additional section of a different query's reply does not, and any design
built on it fails quietly, which is the worst way for a mobility protocol
to fail. Option 2 saves at most one query that can be sent in parallel
anyway, and it does so by changing a standard query type.

In detail:

1. **RFC 6742 §1.2 stands unchanged.** Additional section processing stays
   optional and limited to NID, L64, L32 and LP queries.
2. **Errata for the other three documents** remove the AAAA and A
   behaviour and state the client rule: send an NID query, do not infer
   anything from an AAAA reply. Proposed text is in the
   [note below](#draft-note-to-the-authors).
3. **Clients send the NID query in parallel** with AAAA and A, so learning
   of ILNP support adds no delay.
4. **This repository implements it**, as described under
   [Implementation](#implementation).

Option 3 is declined for now. If a server that follows RFC 6740 §8
appears, accepting its records is a small change, and the reasons above
would still argue against depending on them.

Option 4 is worth raising with the authors as a question for any future
revision, and is outside this proposal.

### Two caveats

- **This may be held, not verified.** An erratum corrects a document that
  failed to say what was intended at publication. If the authors did
  intend RFC 6740 §8 as written, the report would be recorded as "Held for
  Document Update" or rejected. The change from "SHOULD" to "might" in the
  final Nonce draft suggests otherwise, and that is why the note asks the
  authors first.
- **We have not examined every server.** The survey covers BIND 9, Knot
  DNS and PowerDNS. The St Andrews ILNP implementation's DNS handling was
  not checked.

### A related, smaller mismatch

[RFC 6742 §2.4.4](rfc/rfc6742.txt#L777) says a reply to an LP query may
carry the L32 and L64 records "for the same owner name of the LP RRset".
The useful records are those of the name the LP points to, which is what
[RFC 6741 §6.2](rfc/rfc6741.txt#L932) describes and what BIND 9 returns.
This looks like wording carried over from the neighbouring sections. It is
mentioned in the note and does not affect the recommendation.

## Implementation

The IETF's working principle is "rough consensus and running code". This
repository is the running code for option 1.

| Rule | Where | Held by |
|---|---|---|
| A name is an ILNP node only when an NID query returns NID records | `resolver.LookupILNP` | `TestDiscoveryByNIDQuery`, `TestLookupILNP` |
| No A or AAAA query is ever sent to learn of ILNP support | `resolver.LookupILNP` | `TestDiscoveryByNIDQuery` checks the exact queries sent |
| ILNP records in the additional section of an empty NID answer are not used | `resolver` | `TestDiscoveryByNIDQuery` |
| L64, L32 and LP records for the same owner in an NID reply are used (RFC 6742 §2.1.4) | `resolver` | `TestLookupILNPAdditional` |
| A type missing from the additional section is queried (RFC 6742 §3.1) | `resolver` | `TestLookupILNPAdditional` |
| Locator queries run in parallel, each name and type asked once | `resolver` | `TestLookupILNPOverlap`, `TestLookupILNPQueriesEachNameOnce` |
| The dialer treats "no NID" as "not an ILNP host" | `ilnpnet.Dialer` | `TestDialContext` |
| With a fallback set, the dialer asks for A and AAAA beside the NID query, and their answer never decides ILNP support | `ilnpnet.Dialer` | `TestFallbackLookupIsParallel` |

The whole path, from NID query to a TCP connection that survives a move,
runs in the [KVM handover tests](linux-ilnp-implementation-status.md)
against Knot DNS, which adds no additional records at all.

### The fallback lookup

Point 3 of the recommendation asks for the NID query to run beside the
address lookup. An `ilnpnet.Dialer` with `Fallback` set does that: it
starts resolving the host's A and AAAA records when it sends the NID
query. If the NID answer has records it connects over ILNP and drops the
addresses. If the answer is negative the addresses are already there, so
a host without ILNP costs no extra round trip.

Two costs follow, both stated in the package documentation:

- Every dial of a name sends A and AAAA queries, including those that go
  on to use ILNP.
- The dialer connects to the addresses itself, because `net.Dialer`
  cannot be handed addresses that are already resolved. It keeps the
  resolver's order and races the two address families as `net.Dialer`
  does (RFC 6555), held by `TestDialOrdinary`.

### A server that does the same: patched PowerDNS

No surveyed server implements the additional section processing that
RFC 6742 does allow, apart from BIND 9 for LP queries. Two patches to
PowerDNS Authoritative Server 5.1.7 add it, so both halves of option 1 run
together: the server sends the records RFC 6742 allows and the resolver
uses them. The patches are in
[`upstream/patches/pdns/`](../upstream/README.md#powerdns). The flake
takes the PowerDNS source from nixpkgs and applies them.

| Query type | The patched server adds |
|---|---|
| NID, L32 or L64 | The other three ILNP record sets of the owner name |
| LP | The L32 and L64 record sets of the owner name and of each LP target in the same zone |
| Anything else, A and AAAA included | Nothing |

- Only records the zone is authoritative for are added.
- When the added records do not fit the client's buffer they are all left
  out, with their signatures, and the reply is not marked truncated.
- A setting, `ilnp-additional-processing`, turns the processing off.

The flake check `test-pdns-ilnp` runs the resolver's integration tests
against four servers: patched, patched with the setting off, stock, and
patched with a signed zone. Stock PowerDNS adds nothing, which confirms
the survey above by test.

Queries `LookupILNP` sends for a name in the test zone
[`rfc6742.test.`](../testdata/zones/rfc6742.test.zone):

| Name | Stock server | Patched server |
|---|---|---|
| `multi`: NID, L32, L64 and an LP record | 6 | 3 |
| `mobile`: NID and an LP record | 6 | 5 |
| `big`: NID and 40 L64 records | 4 | 3 |

The records found are the same in both cases. The patched server saves
least for `mobile`: RFC 6742 §3.1 has the resolver ask for a type that is
missing from the additional section, since a missing type may have been
left out for space.

The patches are not sent to the PowerDNS project.

## Draft note to the authors

Not sent. The authors' addresses are in each RFC. Errata are reported
through the [RFC Editor errata page](https://www.rfc-editor.org/errata.php),
one report per document.

> **Subject:** ILNP: RFC 6740 §8 and RFC 6742 §1.2 disagree about ILNP
> records in AAAA replies
>
> Dear authors of RFC 6740 to 6744,
>
> While implementing an ILNP resolver for Go against a Linux ILNPv6 port,
> we found that the ILNP RFCs give two different rules for DNS additional
> section processing, and we would like to check which you intended before
> filing errata.
>
> RFC 6740 §8 says DNS servers "SHOULD include them (when they exist) as
> additional data in all DNS replies to queries for DNS AAAA records
> [RFC6742]". RFC 6741 §8.4 and RFC 6744 §6 describe the same for A and
> AAAA queries. RFC 6742 §1.2, the cited document, says the ILNP record
> sets "MAY be added to the Additional section if space permits and only
> when the QTYPE equals NID, L64, L32, or LP". RFC 3596 §2.3 also says "A
> type AAAA query does not trigger additional section processing."
>
> The practical risk is a silent fallback. A client written to RFC 6740 §8
> looks for ILNP records in the AAAA reply. A server written to RFC 6742
> does not send them. The client then "uses classic IP", as §8 directs,
> and ILNP is never used, with no error on either side. BIND 9, Knot DNS
> and PowerDNS all leave AAAA replies unchanged today.
>
> Both rules are present from the January 2012 drafts. We noticed that the
> last Nonce draft changed "SHOULD include" to "might include" while the
> architecture draft kept "SHOULD", so we suspect RFC 6740 §8 was meant to
> change too.
>
> We suggest that RFC 6742 governs, and that a client learns of ILNP
> support only from an explicit NID query, sent in parallel with its AAAA
> query. That answer is definite, cacheable and can be authenticated,
> which a possibly dropped additional record cannot be. Our resolver and
> dialer work this way, and carry a TCP connection across locator changes
> in our tests. We would propose these errata:
>
> - **RFC 6740 §8.** Replace the sentence beginning "DNS servers that
>   support NID and Locator" with: "An ILNP host learns whether the
>   responder supports ILNP by querying for the responder's NID records,
>   and its Locator records, as described in [RFC6742]. Replies to AAAA
>   queries are not expected to carry ILNP records."
> - **RFC 6741 §8.4.** Replace "it will receive the A/AAAA with the
>   appropriate NID, L32/L64 records, and/or LP records as 'additional
>   data'" with: "it will receive the A/AAAA records. An ILNP-capable CN
>   also queries for the NID and Locator records [RFC6742]." Remove the
>   sentence beginning "So, gratuitously appending".
> - **RFC 6741 §6.2.** Replace "as additional data" (twice) with wording
>   that has the correspondent query for the LP record and then for the
>   L32 or L64 records of its target.
> - **RFC 6744 §6.** Replace the sentence beginning "DNS servers that
>   support Identifier and Locator" with the RFC 6740 §8 text above.
>
> One smaller point: RFC 6742 §2.4.4 speaks of the L32 and L64 records
> "for the same owner name of the LP RRset". We believe the records of the
> LP target were meant, as in RFC 6741 §6.2.
>
> Does this match your intent? If you meant AAAA replies to carry ILNP
> records, we would be glad to understand the reasoning, in particular how
> a client should tell "not an ILNP node" from "records dropped on the
> way". Our analysis, with the full quotations, is at
> <https://github.com/randomizedcoder/ilnp-go/blob/main/docs/ilnp-dns-additional-section-conflict.md>.
>
> Thank you for the ILNP work, and for your time.

## Sources

- ILNP RFCs: local copies in [rfc/](rfc/README.md).
- Drafts: `draft-irtf-rrg-ilnp-arch`, `-eng`, `-dns` and `-noncev6`,
  versions 00 to 06, from the
  [IETF archive](https://www.ietf.org/archive/id/).
- [RFC 2181](https://www.rfc-editor.org/rfc/rfc2181.html),
  [RFC 3596](https://www.rfc-editor.org/rfc/rfc3596.html),
  [RFC 3597](https://www.rfc-editor.org/rfc/rfc3597.html),
  [RFC 8305](https://www.rfc-editor.org/rfc/rfc8305.html) and
  [RFC 9460](https://www.rfc-editor.org/rfc/rfc9460.html).
- BIND 9: `lib/dns/rdata/generic/{nid_104,l32_105,l64_106,lp_107}.c` and
  `lib/dns/rdata/in_1/aaaa_28.c` on `main`.
- Knot DNS: `src/libknot/descriptor.c` on `master`.
- PowerDNS: `pdns/packethandler.cc` and `pdns/dnsrecords.hh`.
- Existing errata for RFC 6740 to 6744: none covers this, as of
  25 December 2026.
