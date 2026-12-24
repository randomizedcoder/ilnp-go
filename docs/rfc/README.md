# ILNP RFCs for offline use

These nine Experimental RFCs form the series listed in
[RFC 6740 §1.1](rfc6740.txt#L235). The plain-text files came from the
[RFC Editor](https://www.rfc-editor.org/) on 24 December 2026. Each source
link points to the corresponding original. The files retain their page
breaks, diagrams, copyright notices and licensing terms.

| Local copy | What to look up | Original |
|---|---|---|
| [RFC 6740](rfc6740.txt) | Architecture, identifiers and locators (§3), host mobility (§6.2) | [Text](https://www.rfc-editor.org/rfc/rfc6740.txt) |
| [RFC 6741](rfc6741.txt) | Engineering, checksums (§4), communication cache (§5), movement (§6) | [Text](https://www.rfc-editor.org/rfc/rfc6741.txt) |
| [RFC 6742](rfc6742.txt) | DNS records NID, L32, L64 and LP (§2), example zone (§3) | [Text](https://www.rfc-editor.org/rfc/rfc6742.txt) |
| [RFC 6743](rfc6743.txt) | ILNPv6 Locator Update messages (§2) and set replacement (§4) | [Text](https://www.rfc-editor.org/rfc/rfc6743.txt) |
| [RFC 6744](rfc6744.txt) | IPv6 Nonce option (§2), location changes (§4), compatibility (§6) | [Text](https://www.rfc-editor.org/rfc/rfc6744.txt) |
| [RFC 6745](rfc6745.txt) | ILNPv4 Locator Update messages | [Text](https://www.rfc-editor.org/rfc/rfc6745.txt) |
| [RFC 6746](rfc6746.txt) | IPv4 options for ILNP | [Text](https://www.rfc-editor.org/rfc/rfc6746.txt) |
| [RFC 6747](rfc6747.txt) | ARP for ILNPv4 | [Text](https://www.rfc-editor.org/rfc/rfc6747.txt) |
| [RFC 6748](rfc6748.txt) | Advanced deployments, multihoming, traffic engineering and privacy | [Text](https://www.rfc-editor.org/rfc/rfc6748.txt) |

**Locator Update correction.** In RFC 6743 §2.1, the byte after the locator
count is the operation, as shown in [§2](rfc6743.txt#L243). The example
labels it reserved. See [verified erratum 5911](https://www.rfc-editor.org/errata/eid5911).
The archived text remains unchanged.

From this directory, search the series or check the files against the
[SHA-256 manifest](SHA256SUMS) recorded at download time.

```sh
rg -in 'pseudo-header|locator update' rfc*.txt
less -N +664 rfc6741.txt
shasum -a 256 -c SHA256SUMS
```

See the [Linux port design](../linux-ilnp-port.md) and
[four-link handover test](../ilnp-handover-test.md) for how the project
uses these documents.
