# Linux ILNPv6 testing implementation plan

**Goal** — Prove that the same TCP sockets deliver the right bytes across
locator changes, and that a refused or cancelled move leaves the original
path usable. Finish by running the nine [L11 checks](linux-ilnp-implementation-status.md#final-acceptance)
on the candidate that passed the expanded tests.

Start with [T00](#t00-baseline-and-evidence). Use the [testing design](linux-ilnp-testing-design.md)
for the protocol sources and topology. Record progress only in the
[implementation status](linux-ilnp-testing-implementation-status.md).
The checklists here define work. Their IDs remain stable across revisions.

## Work order

The **Needs** column gives the dependency graph. T07 can start as soon
as T01 is ready. Complete T07 before testing multiple flows and planned
closes in T06. A dash in the variants column means the phase supplies
infrastructure or verifies other rows.

| Phase | Needs | Owner | Tasks | Variants |
|---|---|---|---|---|
| [T00 Baseline and evidence](#t00-baseline-and-evidence) | — | ilnp-go and Linux | 3 | — |
| [T01 Table and result infrastructure](#t01-table-and-result-infrastructure) | T00 | ilnp-go and Linux | 3 | — |
| [T02 Wire formats and identity](#t02-wire-formats-and-identity) | T01 | ilnp-go and Linux | 3 | 51 |
| [T03 Socket contract](#t03-socket-contract) | T01 | Linux and ilnp-go | 3 | 31 |
| [T04 Locators and time](#t04-locators-and-time) | T02 | Linux and ilnp-go | 3 | 73 |
| [T05 Session ownership and isolation](#t05-session-ownership-and-isolation) | T02 | Linux and ilnp-go | 3 | 22 |
| [T06 TCP and MTU](#t06-tcp-and-mtu) | T03 T05 T07 | ilnp-go and Linux | 3 | 36 |
| [T07 Scenario runner and trace proof](#t07-scenario-runner-and-trace-proof) | T01 | ilnp-go | 3 | 20 |
| [T08 Repeated and overlapping moves](#t08-repeated-and-overlapping-moves) | T04 T06 | ilnp-go | 2 | 16 |
| [T09 Controlled changes and recovery](#t09-controlled-changes-and-recovery) | T08 | ilnp-go | 3 | 20 |
| [T10 Ordinary IPv6 and Go clients](#t10-ordinary-ipv6-and-go-clients) | T07 T03 | ilnp-go | 2 | 17 |
| [T11 Endurance and debug kernels](#t11-endurance-and-debug-kernels) | T09 T10 | ilnp-go and Linux | 3 | 50 |
| [T12 Nix packaging](#t12-nix-packaging) | T11 | ilnp-go | 2 | — |
| [T13 Acceptance and follow-up](#t13-acceptance-and-follow-up) | T12 | ilnp-go and Linux | 3 | 6 |

Linux owns KUnit and the C networking selftest on the
[7.4 port](../upstream/patches/linux/commits) through `996ea6015ebd` (patch 17).
ilnp-go owns Go, [patch exports](../upstream/patches/linux/README.md),
Nix builds, guests, orchestration and evidence. Review the Linux changes
as buildable commits and reference them from the packaging PR. Use the
same Nix builder for temporary patch exports and the final series.

## How to implement a row

There are **336 variants from 105 templates** and **six observations from
five exploratory questions**. Each table heading names the owning task.
The part of an ID before the slash identifies the [design template](linux-ilnp-testing-design.md#case-catalogue).
Run all layers in a row, saving a separate result per layer. A sequence
such as fill, release and retry stays in one fixture. All other rows
start fresh. Record each failure with the ID, description, input, expected
and actual values, initial and final state and layer.

For a first implementation, compare the [nonce rows](#t02-t01-nonce-construction-and-options)
with the [capacity and recovery rows](#t05-t01-session-lifecycle-and-capacity).
The former check independent function calls. The latter keep references
alive across several operations and assert the counts before teardown.

| Classification | Rule for test authors |
|---|---|
| Positive | Assert the exact successful output and intended transition. |
| Negative | Verify the rejection reason and unchanged state, then prove continued use where supported. |
| Lower boundary | Check the minimum and its neighbors when representable. Include zero explicitly. |
| Upper boundary | Check the maximum and its neighbors. At capacity, verify recovery after freeing one slot. |
| Corner | Exercise interactions such as repeated operations, ties, cancellation and wraparound. |
| Regression | Link a finding to its original reproducer, reduced case and adjacent variants. Keep the original class as well. |

Class describes the main reason for the row. A boundary row may expect
an error. Review each suite against all classes during T00. Record why a
class is inapplicable, for example numeric bounds on an unordered policy
choice or regression coverage before any finding. Never invent an
out-of-range value by wrapping it into a valid one. For integer fields
that cannot represent a neighbor, test the wider caller if one exists.

For Go, extend the existing [nonce table](../ilnpv6/nonce_test.go).
This excerpt covers construction. WIRE-001 also requires the option bytes
specified in T02. Use typed errors and independent fixtures.

```go
// In package ilnpv6 with bytes, errors and testing imported.
func TestNonceVariants(t *testing.T) {
	for _, tc := range []struct {
		id, class, description string
		input                  []byte
		expected               error
		valid                  bool
	}{
		{"WIRE-001/4", "positive", "Accept four bytes", []byte{1, 2, 3, 4}, nil, true},
		{"WIRE-002/3", "lower boundary", "Reject three bytes", []byte{1, 2, 3}, ErrNonceLength, false},
	} {
		t.Run(tc.id, func(t *testing.T) {
			want := bytes.Clone(tc.input)
			got, err := NonceFrom(tc.input)
			if !errors.Is(err, tc.expected) || got.IsValid() != tc.valid ||
				!bytes.Equal(tc.input, want) ||
				(tc.valid && (got.Len() != len(want) || !bytes.Equal(got.Bytes(), want))) ||
				(!tc.valid && got.Len() != 0) {
				t.Fatalf("%s (%s) input=%x got=%x valid=%t err=%v want valid=%t err=%v",
					tc.description, tc.class, want, got.Bytes(), got.IsValid(), err, tc.valid, tc.expected)
			}
		})
	}
}
```

For KUnit, use static rows in the ilnp-cache suite. This excerpt checks
the return code. For the complete case load four distinct entries, compare
the successful bytes with an independent fixture and check the spare byte.
Report each row separately, using a parameterized KUnit case or a named
result per iteration. Register cleanup before the first fallible assertion.

```c
static void ilnp_test_lu_lengths(struct kunit *test)
{
	static const struct {
		const char *id, *description;
		size_t capacity;
		int expected;
	} cases[] = {
		{ "WIRE-006/55", "One byte short", 55, -EMSGSIZE },
		{ "WIRE-006/56", "Exact fit", 56, 56 },
		{ "WIRE-006/57", "One spare byte", 57, 56 },
	};
	const struct in6_addr src = IN6ADDR_LOOPBACK_INIT;
	const struct in6_addr dst = IN6ADDR_ANY_INIT;
	struct ilnp_update lu = { .operation = 1, .count = 4 };
	size_t i;

	for (i = 0; i < ARRAY_SIZE(cases); i++) {
		u8 buf[57] = {};
		int got = ilnp_write_update(buf, cases[i].capacity, &lu, &src, &dst);

		KUNIT_EXPECT_EQ_MSG(test, got, cases[i].expected, "%s %s",
				    cases[i].id, cases[i].description);
	}
}
```

Use the same structure in C userspace, saving errno immediately. For
KUnit state changes compare before and after snapshots, counters and
reference ownership. For Go and KUnit parsers distinguish a rejected
input from an accepted structure with a later checksum error.

## Integration fixtures and verification

Use the [scenario format](linux-ilnp-testing-design.md#scenario-input-and-replay)
and [transition rules](linux-ilnp-testing-design.md#transition-rules) for
every live scenario. The default KVM fixture has one mobile client,
a stock router, a fixed server, links 0–3 and the fixed segment rs.
A, B and C mean 0, 1 and 2 unless a row names a different sequence.
Start one strict Go flow with a 4-byte nonce unless specified. Use the
existing C handover and timeout modes for LU-001 and LU-005. Keep the
[baseline modes and nonce sizes](../nix/README.md#strict-handover-and-replay)
unchanged. A namespace row uses a fresh pair inside one enabled guest.

- **Move** requires ten initial marked echoes, a complete update and
  acknowledgement on the old link, one marked echo on the new link
  before cutting the old one, withdrawal and acknowledgement, then ten
  more fresh echoes per flow. Establish once. Account for retries separately.
- **Stay** requires the triggering event, unchanged active path and ten
  fresh echoes on that path. An unobserved trigger is inconclusive.
- Verify sequence continuity, cookies, stable application tuples, current
  locator queries and all five captures. Limit active echo gaps to 5 s,
  switches to 30 s and ordinary post-boot runs to 180 s. For a declared
  idle flow suspend its deadline and require an echo within 5 s of resume.
  Accept FIN only for declared closes. Remove all owned resources.
- In impaired runs use the [router journal](linux-ilnp-testing-design.md#harness-changes-required-before-new-results-count).
  A dropped reply cannot authorize a move. Lossless runs require exact
  packet counts. Preserve the original verifier’s 4 MiB limit per direction.
- For SOAK-001 allow 3600 s and for SOAK-003 allow 1800 s. Use the
  [seed rules](linux-ilnp-testing-design.md#endurance-and-repeated-transitions)
  for SOAK-002. Store the expanded schedule and generate fresh markers
  on live reruns. Each debug repeat inherits its parent assertions.

Phase commands below are **starting checks** available today. They exercise
only the paths they name. During development run new rows through the
[scheduled handover interface](../nix/README.md#scheduled-handovers) where supported
or their native unit runner. For the release run the [target matrix](#target-matrix).
A phase requires all rows, all named layers and its exit check.

## T00 Baseline and evidence

**ilnp-go and Linux** · Start here

- [ ] **T00-T01** Pin the candidate. Record both Git SHAs, ordered patch hashes, effective configs, tool versions, Nix outputs and KVM availability. Compare with the design revisions before reusing evidence.
- [ ] **T00-T02** Inventory the tests. Map every variant below to a test name or a gap. Record which assertions already exist, including the five ilnp-cache cases. Attach a review of classification coverage per suite.
- [ ] **T00-T03** Reproduce L11. Run the unchanged stock, disabled, C and Go suite. Preserve the run directory, capture hashes and verifier output as the comparison for later phases.

**Exit check** — Archive the nine L11 verdicts together. Replay all five strict captures with the recorded nonce sizes and reconcile the counts with the original results.

```sh
nix build path:.#test-handover-kvm --no-link --print-out-paths -L
```

## T01 Table and result infrastructure

**ilnp-go and Linux** · Requires [T00](#t00-baseline-and-evidence)

- [ ] **T01-T01** Name and isolate each variant. Adopt the row contract below. Add fresh Go fixtures and KUnit setup and cleanup helpers. Make the case ID searchable in failures and output.
- [ ] **T01-T02** Parse KUnit results. Replace the literal five-test success string in the runner with a versioned list of required names, TAP plan and totals. Test it on saved good and incomplete logs. Land this before expanding the suite.
- [ ] **T01-T03** Persist evidence. Extend result.json without removing pass. Save ID, layer, variant, expected and observed values, verdict, seed, first failing barrier and artifact paths. Check round-trip decoding and interrupted runs.

**Exit check** — Demonstrate one passing and one deliberately mismatched expected value in disposable fixtures. A missing, failed, skipped or truncated required TAP case must prevent a pass.

```sh
python3 -B -m unittest discover -s nix/microvms -v
go test -count=1 . ./ilnpv6 ./internal/ilnpwire ./cmd/ilnp-probe
```

## T02 Wire formats and identity

**ilnp-go and Linux** · Requires [T01](#t01-table-and-result-infrastructure)

- [ ] **T02-T01** Nonce construction and options. Extend TestNonceFrom and the Destination Options and ilnp_test_wire tables. Compare decoded bytes, TLV lengths and padded header lengths separately.
- [ ] **T02-T02** Locator Update codec. Generate independent big-endian fixtures, including correct checksums for structural cases. Keep writer capacity, parser errors and checksum verification separate. Test the Go and kernel count limits independently.
- [ ] **T02-T03** Identifier and checksum behavior. Change one address half at a time. Verify lookup before and after publication, path generation and the stable application tuple. Compare TCP and ICMPv6 against independent sums.

**Exit check** — Run Go tables and guest KUnit against independent byte fixtures. Check NID-003 on a live C handover as well.

```sh
go test -count=1 . ./ilnpv6 ./internal/ilnpwire
nix build path:.#test-ilnp-wire --no-link --print-out-paths -L
```

The [T02 check](../nix/README.md#wire-and-identity-tests) reads the tables below.
Keep the layer names and IDs in sync with the Go subtests and KTAP rows.

### T02-T01 Nonce construction and options

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| WIRE-001/4 | Positive | Construct and round-trip a nonce | Fresh byte slice | 4 bytes, 01 through 04 hex | Valid, length 4, identical bytes. TLV 6 B, header 8 B | Input unchanged | P0 | Go, KUnit |
| WIRE-001/12 | Positive | Construct and round-trip a nonce | Fresh byte slice | 12 bytes, 01 through 0c hex | Valid, length 12, identical bytes. TLV 14 B, header 16 B | Input unchanged | P0 | Go, KUnit |
| WIRE-002/0 | Negative | Reject an empty nonce | Fresh byte slice | 0 bytes | ErrNonceLength | Invalid nonce, length 0 | P0 | Go |
| WIRE-002/3 | Lower boundary | One below 4 | Fresh byte slice | 3 bytes | ErrNonceLength | Invalid nonce, length 0 | P0 | Go |
| WIRE-002/5 | Lower boundary | One above 4 | Fresh byte slice | 5 bytes | ErrNonceLength | Invalid nonce, length 0 | P0 | Go |
| WIRE-002/8 | Corner | Aligned unsupported size | Fresh byte slice | 8 bytes | ErrNonceLength | Invalid nonce, length 0 | P0 | Go |
| WIRE-002/11 | Upper boundary | One below 12 | Fresh byte slice | 11 bytes | ErrNonceLength | Invalid nonce, length 0 | P0 | Go |
| WIRE-002/13 | Upper boundary | One above 12 | Fresh byte slice | 13 bytes | ErrNonceLength | Invalid nonce, length 0 | P0 | Go |

### T02-T02 Locator Update codec

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| WIRE-003/0 | Negative | Check LU entry count | LU, distinct prefixes | 0 entries | ErrLocatorCount and kernel -EINVAL | No encoded LU | P0 | Go, KUnit |
| WIRE-003/1 | Lower boundary | Check LU entry count | LU, distinct prefixes | 1 entry | 20 B, round-trip succeeds | Same entries in order | P0 | Go, KUnit |
| WIRE-003/2 | Positive | Check LU entry count | LU, distinct prefixes | 2 entries | 32 B, round-trip succeeds | Same entries in order | P0 | Go, KUnit |
| WIRE-004/3 | Upper boundary | Check LU entry count | LU, distinct prefixes | 3 entries | 44 B, round-trip succeeds | Same entries in order | P0 | Go, KUnit |
| WIRE-004/4 | Upper boundary | Check LU entry count | LU, distinct prefixes | 4 entries | 56 B, round-trip succeeds | Same entries in order | P0 | Go, KUnit |
| WIRE-004/5 | Upper boundary | Check LU entry count | LU, distinct prefixes | 5 entries | Go 68 B, kernel -EINVAL | Only Go round-trips | P0 | Go, KUnit |
| WIRE-005/254 | Upper boundary | Check LU entry count | LU, distinct prefixes | 254 entries | 3056 B, round-trip succeeds | Same entries in order | P1 | Go |
| WIRE-005/255 | Upper boundary | Check LU entry count | LU, distinct prefixes | 255 entries | 3068 B, round-trip succeeds | Same entries in order | P1 | Go |
| WIRE-005/256 | Upper boundary | Check LU entry count | LU, distinct prefixes | 256 entries | ErrLocatorCount | No encoded LU | P1 | Go |
| WIRE-006/55 | Lower boundary | Check writer capacity | Four entries, 57 B backing | 55 B available | -EMSGSIZE | No LU emitted | P1 | KUnit |
| WIRE-006/56 | Positive | Check writer capacity | Four entries, 57 B backing | 56 B available | Return 56, first 56 B equal fixture | Exact fit | P1 | KUnit |
| WIRE-006/57 | Corner | Check writer capacity | Four entries, 57 B backing | 57 B available | Return 56, first 56 B equal fixture | Spare byte intact | P1 | KUnit |
| WIRE-007/preference-0 | Lower boundary | Round-trip preference | One entry, preference 10, lifetime 60 | 0 | Wire 0x0000, decoded 0 | Other field unchanged | P1 | Go, KUnit |
| WIRE-007/preference-1 | Lower boundary | Round-trip preference | One entry, preference 10, lifetime 60 | 1 | Wire 0x0001, decoded 1 | Other field unchanged | P1 | Go, KUnit |
| WIRE-007/preference-65534 | Upper boundary | Round-trip preference | One entry, preference 10, lifetime 60 | 65534 | Wire 0xfffe, decoded 65534 | Other field unchanged | P1 | Go, KUnit |
| WIRE-007/preference-65535 | Upper boundary | Round-trip preference | One entry, preference 10, lifetime 60 | 65535 | Wire 0xffff, decoded 65535 | Other field unchanged | P1 | Go, KUnit |
| WIRE-007/lifetime-0 | Lower boundary | Round-trip lifetime | One entry, preference 10, lifetime 60 | 0 | Wire 0x0000, decoded 0 | Other field unchanged | P1 | Go, KUnit |
| WIRE-007/lifetime-1 | Lower boundary | Round-trip lifetime | One entry, preference 10, lifetime 60 | 1 | Wire 0x0001, decoded 1 | Other field unchanged | P1 | Go, KUnit |
| WIRE-007/lifetime-65534 | Upper boundary | Round-trip lifetime | One entry, preference 10, lifetime 60 | 65534 | Wire 0xfffe, decoded 65534 | Other field unchanged | P1 | Go, KUnit |
| WIRE-007/lifetime-65535 | Upper boundary | Round-trip lifetime | One entry, preference 10, lifetime 60 | 65535 | Wire 0xffff, decoded 65535 | Other field unchanged | P1 | Go, KUnit |
| WIRE-008/0 | Negative | Decode LU operation | Correct sum for given operation | Operation 0 | ErrOperation and kernel -EINVAL | No accepted operation | P0 | Go, KUnit |
| WIRE-008/1 | Positive | Decode LU operation | Correct sum for given operation | Operation 1 | Advertisement | Decoded one entry | P0 | Go, KUnit |
| WIRE-008/2 | Positive | Decode LU operation | Correct sum for given operation | Operation 2 | Acknowledgement | Decoded one entry | P0 | Go, KUnit |
| WIRE-008/3 | Negative | Decode LU operation | Correct sum for given operation | Operation 3 | ErrOperation and kernel -EINVAL | No accepted operation | P0 | Go, KUnit |
| WIRE-008/255 | Negative | Decode LU operation | Correct sum for given operation | Operation 255 | ErrOperation and kernel -EINVAL | No accepted operation | P0 | Go, KUnit |
| WIRE-009/valid | Positive | Separate structure and checksum | 20 B fixture | Unchanged | Go verifies, kernel returns 0 | Accept only valid LU | P0 | Go, KUnit |
| WIRE-009/short | Lower boundary | Separate structure and checksum | 20 B fixture | Remove last byte | ErrLength and kernel -EINVAL | Accept only valid LU | P0 | Go, KUnit |
| WIRE-009/sum | Negative | Separate structure and checksum | 20 B fixture | Toggle checksum bit | Go parses then ErrChecksum, kernel -EBADMSG | Accept only valid LU | P0 | Go, KUnit |
| WIRE-010/write | Positive | Inspect reserved bytes | LU, distinct prefixes | Encode ordinary offer | Bytes 6 and 7 zero | Same entries in order | P1 | Go, KUnit |
| WIRE-010/read | Corner | Read reserved bits | LU, distinct prefixes | Reserved 0x1234, valid sum | Go preserves 0x1234, kernel accepts | Selection unchanged | P1 | Go, KUnit |

### T02-T03 Identifier and checksum behavior

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| NID-001/local | Positive | Change only local locator | Fixed TCP and LU bodies | Swap prefix A for B | TCP sum unchanged, ICMPv6 matches full-address fixture | NIDs unchanged | P0 | Go, KUnit |
| NID-002/local | Negative | Reject different local NID | Confirmed session on A | Increment identifier at current generation | -EINVAL | Generation and path unchanged | P0 | KUnit |
| NID-001/peer | Positive | Change only peer locator | Fixed TCP and LU bodies | Swap prefix A for B | TCP sum unchanged, ICMPv6 matches full-address fixture | NIDs unchanged | P0 | Go, KUnit |
| NID-002/peer | Negative | Reject different peer NID | Confirmed session on A | Increment identifier at current generation | -EINVAL | Generation and path unchanged | P0 | KUnit |
| NID-003 | Corner | Publish peer prefix B | Confirmed session on A | Exact lookup B before and after publish | Miss then hit, A no longer exact | Application tuple unchanged | P0 | KUnit, KVM |
| NID-004/locator-0 | Lower boundary | Assemble locator half | Other half 0x0123456789abcdef | 0x0000000000000000 | Extract 0000000000000000 in network order | No carry into other half | P1 | Go |
| NID-004/locator-1 | Lower boundary | Assemble locator half | Other half 0x0123456789abcdef | 0x0000000000000001 | Extract 0000000000000001 in network order | No carry into other half | P1 | Go |
| NID-004/locator-fffffffffffffffe | Upper boundary | Assemble locator half | Other half 0x0123456789abcdef | 0xfffffffffffffffe | Extract fffffffffffffffe in network order | No carry into other half | P1 | Go |
| NID-004/locator-ffffffffffffffff | Upper boundary | Assemble locator half | Other half 0x0123456789abcdef | 0xffffffffffffffff | Extract ffffffffffffffff in network order | No carry into other half | P1 | Go |
| NID-004/identifier-0 | Lower boundary | Assemble identifier half | Other half 0x0123456789abcdef | 0x0000000000000000 | Extract 0000000000000000 in network order | No carry into other half | P1 | Go |
| NID-004/identifier-1 | Lower boundary | Assemble identifier half | Other half 0x0123456789abcdef | 0x0000000000000001 | Extract 0000000000000001 in network order | No carry into other half | P1 | Go |
| NID-004/identifier-fffffffffffffffe | Upper boundary | Assemble identifier half | Other half 0x0123456789abcdef | 0xfffffffffffffffe | Extract fffffffffffffffe in network order | No carry into other half | P1 | Go |
| NID-004/identifier-ffffffffffffffff | Upper boundary | Assemble identifier half | Other half 0x0123456789abcdef | 0xffffffffffffffff | Extract ffffffffffffffff in network order | No carry into other half | P1 | Go |

## T03 Socket contract

**Linux and ilnp-go** · Requires [T01](#t01-table-and-result-infrastructure)

- [ ] **T03-T01** Strict opt-in. Extend the C selftest with isolated socket setup per row, retaining the same descriptor for explicit retry steps. Check both accepted and connected sockets.
- [ ] **T03-T02** Query and option lengths. Check returned length, negotiated flag, both nonce sizes and both addresses. For ABI-008 repeat on each socket with a 4-byte client and 12-byte server. Compare fields to the known endpoints and check a spare sentinel byte. Provide a valid buffer even when passing a short length. Compare before and after migration.
- [ ] **T03-T03** Control builds and plain peers. Keep ordinary reachability probes on both sides of strict failures. Use the existing disabled and strict-errors modes.

**Exit check** — Run the C cases inside enabled endpoints, disabled rejection on both endpoints and plain IPv6 on stock. Verify errno before any cleanup call.

```sh
nix build path:.#test-ilnp-contract --max-jobs 1 --no-link --print-out-paths -L
```

The [contract check](../nix/README.md#socket-contract-tests) runs 28 native
rows in isolated namespace pairs, then checks ABI-006, ABI-007 and ABI-010
in the routed lab. The stock IPv6 control is an additional prerequisite.

### T03-T01 Strict opt-in

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| ABI-001/4 | Lower boundary | Opt in before connect and listen | Fresh IPv6-only TCP | Strict 4, connect, accept | Success, both negotiated=1 and size=4 | Close all descriptors | P0 | C |
| ABI-002/12 | Upper boundary | Opt in before connect and listen | Fresh IPv6-only TCP | Strict 12, connect, accept | Success, both negotiated=1 and size=12 | Close all descriptors | P0 | C |
| ABI-003/0 | Negative | Retry after a bad size | Fresh IPv6-only TCP | Set 0 then 4 | EINVAL then success | Only size 4 installed | P0 | C |
| ABI-003/3 | Lower boundary | Retry after a bad size | Fresh IPv6-only TCP | Set 3 then 4 | EINVAL then success | Only size 4 installed | P0 | C |
| ABI-003/5 | Lower boundary | Retry after a bad size | Fresh IPv6-only TCP | Set 5 then 4 | EINVAL then success | Only size 4 installed | P0 | C |
| ABI-003/8 | Negative | Retry after a bad size | Fresh IPv6-only TCP | Set 8 then 4 | EINVAL then success | Only size 4 installed | P0 | C |
| ABI-003/11 | Upper boundary | Retry after a bad size | Fresh IPv6-only TCP | Set 11 then 4 | EINVAL then success | Only size 4 installed | P0 | C |
| ABI-003/13 | Upper boundary | Retry after a bad size | Fresh IPv6-only TCP | Set 13 then 4 | EINVAL then success | Only size 4 installed | P0 | C |
| ABI-004/UDP | Negative | Reject unsupported socket | UDP socket | Set strict size 4 | EOPNOTSUPP | No strict session | P0 | C |
| ABI-004/dual-stack | Negative | Reject unsupported socket | dual-stack socket | Set strict size 4 | EOPNOTSUPP | No strict session | P0 | C |
| ABI-004/device-bound | Negative | Reject unsupported socket | device-bound socket | Set strict size 4 | EOPNOTSUPP | No strict session | P0 | C |
| ABI-004/reuseport | Negative | Reject unsupported socket | reuseport socket | Set strict size 4 | EOPNOTSUPP | No strict session | P0 | C |
| ABI-005/unconnected | Corner | Repeat opt-in | unconnected strict socket | Set strict size 4 again | EALREADY | Original setting retained | P0 | C |
| ABI-005/connected | Corner | Repeat opt-in | connected strict socket | Set strict size 4 again | EALREADY | Original setting retained | P0 | C |
| ABI-005/listening | Corner | Repeat opt-in | listening strict socket | Set strict size 4 again | EALREADY | Original setting retained | P0 | C |

### T03-T02 Query and option lengths

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| ABI-007 | Positive | Query client and accepted socket | Established strict TCP | Move A → B | Both negotiated=1 before and after | Current addresses show B | P0 | C, KVM |
| ABI-008/0 | Negative | Read IPV6_ILNP_INFO | Established strict TCP | Length 0 B | EINVAL | Session unchanged | P0 | C |
| ABI-008/39 | Lower boundary | Read IPV6_ILNP_INFO | Established strict TCP | Length 39 B | EINVAL | Session unchanged | P0 | C |
| ABI-008/40 | Negative | Read IPV6_ILNP_INFO | Established strict TCP | Length 40 B | EINVAL | Session unchanged | P0 | C |
| ABI-008/41 | Corner | Read IPV6_ILNP_INFO | Established strict TCP | Length 41 B | EINVAL | Session unchanged | P0 | C |
| ABI-008/43 | Lower boundary | Read IPV6_ILNP_INFO | Established strict TCP | Length 43 B | EINVAL | Session unchanged | P0 | C |
| ABI-008/44 | Positive | Read IPV6_ILNP_INFO | Established strict TCP | Length 44 B | Length 44, fields equal reference | Session unchanged | P0 | C |
| ABI-008/45 | Corner | Read IPV6_ILNP_INFO | Established strict TCP | Length 45 B | Length 44, fields equal reference, spare byte intact | Session unchanged | P0 | C |
| ABI-009/fresh | Corner | Query before establishment | fresh TCP | Read 44 B | Negotiated=0, addresses zero, peer size=0, size=0 | No session created | P1 | C |
| ABI-009/opted-in | Corner | Query before establishment | opted-in TCP, strict 4 | Read 44 B | Negotiated=0, addresses zero, peer size=0, size=4 | No session created | P1 | C |
| ABI-009/listening | Corner | Query before establishment | listening TCP, strict 4 | Read 44 B | Negotiated=0, addresses zero, peer size=0, size=4 | No session created | P1 | C |
| ABI-011/3 | Lower boundary | Set option length on x86_64 | Fresh TCP, 5 B backing, int 4 | Length 3 B | EINVAL | Still plain | P1 | C |
| ABI-011/4 | Positive | Set option length on x86_64 | Fresh TCP, 5 B backing, int 4 | Length 4 B | Success | Strict 4 | P1 | C |
| ABI-011/5 | Upper boundary | Set option length on x86_64 | Fresh TCP, 5 B backing, int 4 | Length 5 B | EINVAL | Still plain | P1 | C |

### T03-T03 Control builds and plain peers

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| ABI-006 | Negative | Check disabled endpoints | Patched disabled build | Request strict on both | Both return ENOPROTOOPT | Plain echo succeeds | P0 | KVM |
| ABI-010 | Negative | Dial plain peer in strict mode | Reachable ordinary IPv6 | Plain echo, strict dial, plain echo | Strict negotiation fails, no downgrade | Plain echo succeeds | P0 | KVM |

## T04 Locators and time

**Linux and ilnp-go** · Requires [T02](#t02-wire-formats-and-identity)

- [ ] **T04-T01** Candidate collection and selection. Create per-test interfaces and addresses with deterministic creation ticks. Separate collection, peer acceptance and return-path selection.
- [ ] **T04-T02** Pending updates and delivery. Test the ACK predicate first, then drive the state transition and query the published path. Cross-check successful and timed-out changes in the guests.
- [ ] **T04-T03** Deadline arithmetic. Pass explicit ticks to decision helpers with production callers supplying jiffies. Test normal and wrapped clocks using the configured HZ. Exercise the worker separately.

**Exit check** — Run the clock matrix under KUnit and compare the C handover and timeout traces. Verify five offers on timeout without relying on exact scheduler timing.

```sh
nix build path:.#test-ilnp-locators --max-jobs 1 --no-link --print-out-paths -L
```

The [T04 check](../nix/README.md#locator-and-time-tests) requires every KUnit
row on both endpoints in both scenarios. The two live cases use the C
probe with 12-byte nonces for the move and 4-byte nonces for timeout.
For LU-001 require both publication records with zero pending locators.
For LU-005 require the timeout log, no publication and ten subsequent
echoes on A. Run the timeout alone with
`nix run path:.#test-handover-vm -- --mode c-timeout --nonce 4`.

### T04-T01 Candidate collection and selection

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| LOC-001/0 | Lower boundary | Collect distinct eligible prefixes | Mobile session on A | 0 eligible /64s | No candidate | No publication | P0 | KUnit |
| LOC-001/1 | Lower boundary | Collect distinct eligible prefixes | Mobile session on A | 1 eligible /64s | 1 entry, preference 10, lifetime 60 s | No publication | P0 | KUnit |
| LOC-002/3 | Upper boundary | Collect distinct eligible prefixes | Mobile session on A | 3 eligible /64s | 3 entries, newest first, preferences from 10, lifetime 60 s | No publication | P0 | KUnit |
| LOC-002/4 | Upper boundary | Collect distinct eligible prefixes | Mobile session on A | 4 eligible /64s | 4 entries, newest first, preferences from 10, lifetime 60 s | No publication | P0 | KUnit |
| LOC-002/5 | Upper boundary | Collect distinct eligible prefixes | Mobile session on A | 5 eligible /64s | Decline entire set | No partial advertisement | P0 | KUnit |
| LOC-002/recover | Corner | Resume after over-capacity | Five eligible prefixes | Remove fifth prefix | Collect all four again | No publication | P0 | KUnit |
| LOC-003/tentative | Negative | Exclude ineligible B | Mobile session on A | tentative | Only A collected | A remains selected | P0 | KUnit |
| LOC-003/DAD-failed | Negative | Exclude ineligible B | Mobile session on A | DAD-failed | Only A collected | A remains selected | P0 | KUnit |
| LOC-003/deprecated | Negative | Exclude ineligible B | Mobile session on A | deprecated | Only A collected | A remains selected | P0 | KUnit |
| LOC-003/temporary | Negative | Exclude ineligible B | Mobile session on A | temporary | Only A collected | A remains selected | P0 | KUnit |
| LOC-003/link-local | Negative | Exclude ineligible B | Mobile session on A | link-local | Only A collected | A remains selected | P0 | KUnit |
| LOC-003/prefix-63 | Negative | Exclude ineligible B | Mobile session on A | prefix-63 | Only A collected | A remains selected | P0 | KUnit |
| LOC-003/prefix-65 | Negative | Exclude ineligible B | Mobile session on A | prefix-65 | Only A collected | A remains selected | P0 | KUnit |
| LOC-003/different-NID | Negative | Exclude ineligible B | Mobile session on A | different-NID | Only A collected | A remains selected | P0 | KUnit |
| LOC-004 | Corner | Deduplicate repeated A | Mobile session on A | A on two interfaces, then newer B | Only B and A, preferences 10 then 11 | No publication | P1 | KUnit |
| LOC-005/zero-lifetime | Negative | Decline candidate set | Fixed peer on A | B lifetime 0 s | Refuse set, no ACK | Candidate and path unchanged | P0 | KUnit |
| LOC-005/duplicate-prefix | Negative | Decline candidate set | Fixed peer on A | Offer B twice | Refuse set, no ACK | Candidate and path unchanged | P0 | KUnit |
| LOC-005/link-local | Negative | Decline candidate set | Fixed peer on A | B prefix fe80::/64 | Refuse set, no ACK | Candidate and path unchanged | P0 | KUnit |
| LOC-005/multicast | Negative | Decline candidate set | Fixed peer on A | B prefix ff02::/64 | Refuse set, no ACK | Candidate and path unchanged | P0 | KUnit |
| LOC-006/0-65535 | Positive | Select candidate by preference | Fixed peer, valid B and C | B=0, C=65535 | Select B | Reply path remains A | P1 | KUnit |
| LOC-006/65535-0 | Positive | Select candidate by preference | Fixed peer, valid B and C | B=65535, C=0 | Select C | Reply path remains A | P1 | KUnit |
| LOC-006/10-10 | Corner | Select candidate by preference | Fixed peer, valid B and C | B=10, C=10 | Select B | Reply path remains A | P1 | KUnit |

### T04-T02 Pending updates and delivery

Start the ACK tables with a confirmed mobile session, a ready B address
and one outstanding offer unless a row overrides the state. The pending
set is B then A, preferences 10 and 11, each valid for 60 seconds. Use
a matching address generation, attempt 1 and operation 2 for the reply.
For LU-002 change one field or the ordering and keep the reply structurally
valid. Verify that a subsequent correct reply still succeeds.

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| LU-001 | Positive | Publish B and withdraw A | Established on A | Move A → B | Active path B, only B advertised, pending cleared, two complete exchanges | B active, no pending update | P0 | KVM |
| LU-002/order | Negative | Reject mismatched ACK | Pending [B,A] on A | Reverse the two entries | Match false | Pending intact, path A | P0 | KUnit |
| LU-002/count | Negative | Reject mismatched ACK | Pending [B,A] on A | Return B alone | Match false | Pending intact, path A | P0 | KUnit |
| LU-002/prefix | Negative | Reject mismatched ACK | Pending [B,A] on A | Replace B prefix with C | Match false | Pending intact, path A | P0 | KUnit |
| LU-002/preference | Negative | Reject mismatched ACK | Pending [B,A] on A | Raise first preference from 10 to 11 | Match false | Pending intact, path A | P0 | KUnit |
| LU-002/lifetime | Negative | Reject mismatched ACK | Pending [B,A] on A | Shorten first lifetime from 60 to 59 s | Match false | Pending intact, path A | P0 | KUnit |
| LU-003 | Corner | Repeat identical offer and ACK | Pending [B,A] on A | Two offers then both replies | Both offers acknowledged, one publication | B active, no extra generation | P0 | KUnit |
| LU-004 | Corner | Invalidate then re-offer | Pending [B,A] on A | Advance address generation, deliver old ACK, retry with fresh offer | Old reply ignored, new matching ACK commits once | Only fresh B published | P0 | KUnit |
| LU-005 | Negative | Exhaust retries | Pending [B,A] on A | Withhold LU replies only | Five transmissions, zero ACKs, retry timeout, ten additional A echoes | Original A path retained | P0 | KVM |
| LU-006/1 | Lower boundary | Gate first matching ACK | Pending [B,A] on A | Attempt 1 | Accept once | B published once | P0 | KUnit |
| LU-006/2 | Positive | Gate first matching ACK | Pending [B,A] on A | Attempt 2 | Accept once | B published once | P0 | KUnit |
| LU-006/3 | Positive | Gate first matching ACK | Pending [B,A] on A | Attempt 3 | Accept once | B published once | P0 | KUnit |
| LU-006/4 | Upper boundary | Gate first matching ACK | Pending [B,A] on A | Attempt 4 | Accept once | B published once | P0 | KUnit |
| LU-006/5 | Upper boundary | Gate first matching ACK | Pending [B,A] on A | Attempt 5 | Accept once | B published once | P0 | KUnit |
| LU-006/6 | Upper boundary | Gate first matching ACK | Pending [B,A] on A | Timeout state 6 after five sends | Reject late reply | A retained | P0 | KUnit |
| LU-007/before | Corner | Classify data from B | Fixed peer on A, valid nonce | before relative to offer lifetime | DELIVER | Only MOVE authorizes switch | P0 | KUnit |
| LU-007/live | Positive | Classify data from B | Fixed peer on A, valid nonce | live relative to offer lifetime | MOVE | Only MOVE authorizes switch | P0 | KUnit |
| LU-007/expired | Corner | Classify data from B | Fixed peer on A, valid nonce | expired relative to offer lifetime | DELIVER | Only MOVE authorizes switch | P0 | KUnit |
| LU-008/exact | Positive | Classify data without nonce | Established tuple on A | exact | DELIVER | No switch | P0 | KUnit |
| LU-008/other-interface | Negative | Classify data without nonce | Established tuple on A | other-interface | DROP | No switch | P0 | KUnit |
| LU-008/changed-prefix | Negative | Classify data without nonce | Established tuple on A | changed-prefix | DROP | No switch | P0 | KUnit |

### T04-T03 Deadline arithmetic

Let the deadline be start plus the listed duration in ticks. For the
wrap rows choose a start halfway through that duration before unsigned
wrap. Hold the pending reference until confirmation returns. For candidate
checks use data from the offered prefix with the correct nonce. A retry
poll at the deadline schedules the next attempt one second later.

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| TIME-001/before | Lower boundary | Confirm pending session | 30 s from start | Deadline − 1 tick | Return 0 | Confirmed | P0 | KUnit |
| TIME-001/exact | Lower boundary | Confirm pending session | 30 s from start | Deadline | -ETIMEDOUT | Unconfirmed | P0 | KUnit |
| TIME-001/after | Lower boundary | Confirm pending session | 30 s from start | Deadline + 1 tick | -ETIMEDOUT | Unconfirmed | P0 | KUnit |
| TIME-002/1s-before | Upper boundary | Evaluate live candidate | 1 s from start | Deadline − 1 tick | Eligible | Active path unchanged | P0 | KUnit |
| TIME-002/1s-exact | Upper boundary | Evaluate live candidate | 1 s from start | Deadline | Expired | Active path unchanged | P0 | KUnit |
| TIME-002/1s-after | Upper boundary | Evaluate live candidate | 1 s from start | Deadline + 1 tick | Expired | Active path unchanged | P0 | KUnit |
| TIME-002/60s-before | Upper boundary | Evaluate live candidate | 60 s from start | Deadline − 1 tick | Eligible | Active path unchanged | P0 | KUnit |
| TIME-002/60s-exact | Upper boundary | Evaluate live candidate | 60 s from start | Deadline | Expired | Active path unchanged | P0 | KUnit |
| TIME-002/60s-after | Upper boundary | Evaluate live candidate | 60 s from start | Deadline + 1 tick | Expired | Active path unchanged | P0 | KUnit |
| TIME-002/65535s-before | Upper boundary | Evaluate live candidate | 65535 s from start | Deadline − 1 tick | Eligible | Active path unchanged | P0 | KUnit |
| TIME-002/65535s-exact | Upper boundary | Evaluate live candidate | 65535 s from start | Deadline | Expired | Active path unchanged | P0 | KUnit |
| TIME-002/65535s-after | Upper boundary | Evaluate live candidate | 65535 s from start | Deadline + 1 tick | Expired | Active path unchanged | P0 | KUnit |
| TIME-003/before | Corner | Poll pending update | 1 s from start | Deadline − 1 tick | No send | Attempts unchanged | P1 | KUnit |
| TIME-003/exact | Corner | Poll pending update | 1 s from start | Deadline | One send | Attempts +1 overall, next retry scheduled | P1 | KUnit |
| TIME-003/after | Corner | Poll pending update | 1 s from start | Poll at deadline then +1 tick | No second send | Attempts +1 overall, next retry scheduled | P1 | KUnit |
| TIME-004/confirm-before | Corner | Confirm pending session | 30 s crossing tick wrap | Deadline − 1 tick | Return 0 | Confirmed | P1 | KUnit |
| TIME-004/confirm-exact | Corner | Confirm pending session | 30 s crossing tick wrap | Deadline | -ETIMEDOUT | Unconfirmed | P1 | KUnit |
| TIME-004/confirm-after | Corner | Confirm pending session | 30 s crossing tick wrap | Deadline + 1 tick | -ETIMEDOUT | Unconfirmed | P1 | KUnit |
| TIME-004/candidate-1s-before | Corner | Evaluate live candidate | 1 s crossing tick wrap | Deadline − 1 tick | Eligible | Active path unchanged | P1 | KUnit |
| TIME-004/candidate-1s-exact | Corner | Evaluate live candidate | 1 s crossing tick wrap | Deadline | Expired | Active path unchanged | P1 | KUnit |
| TIME-004/candidate-1s-after | Corner | Evaluate live candidate | 1 s crossing tick wrap | Deadline + 1 tick | Expired | Active path unchanged | P1 | KUnit |
| TIME-004/candidate-60s-before | Corner | Evaluate live candidate | 60 s crossing tick wrap | Deadline − 1 tick | Eligible | Active path unchanged | P1 | KUnit |
| TIME-004/candidate-60s-exact | Corner | Evaluate live candidate | 60 s crossing tick wrap | Deadline | Expired | Active path unchanged | P1 | KUnit |
| TIME-004/candidate-60s-after | Corner | Evaluate live candidate | 60 s crossing tick wrap | Deadline + 1 tick | Expired | Active path unchanged | P1 | KUnit |
| TIME-004/candidate-65535s-before | Corner | Evaluate live candidate | 65535 s crossing tick wrap | Deadline − 1 tick | Eligible | Active path unchanged | P1 | KUnit |
| TIME-004/candidate-65535s-exact | Corner | Evaluate live candidate | 65535 s crossing tick wrap | Deadline | Expired | Active path unchanged | P1 | KUnit |
| TIME-004/candidate-65535s-after | Corner | Evaluate live candidate | 65535 s crossing tick wrap | Deadline + 1 tick | Expired | Active path unchanged | P1 | KUnit |
| TIME-004/retry-before | Corner | Poll pending update | 1 s crossing tick wrap | Deadline − 1 tick | No send | Attempts unchanged | P1 | KUnit |
| TIME-004/retry-exact | Corner | Poll pending update | 1 s crossing tick wrap | Deadline | One send | Attempts +1 overall, next retry scheduled | P1 | KUnit |
| TIME-004/retry-after | Corner | Poll pending update | 1 s crossing tick wrap | Poll at deadline then +1 tick | No second send | Attempts +1 overall, next retry scheduled | P1 | KUnit |

## T05 Session ownership and isolation

**Linux and ilnp-go** · Requires [T02](#t02-wire-formats-and-identity)

- [ ] **T05-T01** Session lifecycle and capacity. Hold caller references to distinct NID pairs. Confirm immediately for total-capacity rows. Register cleanup on every exit and drain work after release.
- [ ] **T05-T02** Snapshots and routing. Synchronize two readers with the writer and require both to observe progress. Check stale writes, route refresh, explicit unreachable routes and interface reuse in their respective fixtures.
- [ ] **T05-T03** Namespace teardown. Extend stress.py and the guest controller. Compare process, control socket and namespace inventories with the pre-test snapshot even on cancellation.

**Exit check** — Reconcile counts and reference lifetimes after each row. Confirm the surviving namespace keeps its own payload and that interrupted setup removes every owned resource.

```sh
nix build path:.#test-ilnp-sessions --max-jobs 1 --no-link --print-out-paths -L
nix run path:.#test-handover-vm -- --mode stress
nix run path:.#test-handover-kunit -- --mode stress
```

The [T05 check](../nix/README.md#session-and-isolation-tests) reconciles
all 22 variants. Require the 15 kernel cases on five boots. Count list
entries independently of the cache counters and check both after cleanup.
Wake both readers before each publication and wait for each to observe
the new generation. For ROUTE-002 install the unreachable rule before
bringing up B. Require two failed source-specific lookups around ten
echoes on A and zero updates in both saved capture prefixes. Remove
the rule and require the same socket cookies through withdrawal of A.

Use the [stress fixture](../nix/microvms/stress.py) with both nonce sizes.
For NETNS-001 require distinct echoed data and a passing
`ilnp_test_isolation` on the KUnit guest. For NETNS-002 leave one
payload unread during teardown and verify that namespace cookies
distinguish the two new namespaces from all four original namespaces.
For ROUTE-003 read both socket paths after each retry cycle. Check
ROUTE-004 against the routed C handover shared with T04. For NETNS-003
send SIGTERM to the controller with two links configured and again
in a fresh lab with all five links passing IPv6 pings. Compare the
guest namespace names before shutdown and the host inventories after
QEMU exits. Require an interrupted result at the selected stage.

### T05-T01 Session lifecycle and capacity

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| SESSION-001/empty | Lower boundary | Read empty table | Fresh namespace | Lookup unknown pair | Miss, counts (0,0) | Release references and reap | P0 | KUnit |
| SESSION-001/first | Positive | Begin then confirm | Fresh namespace | Lookup before and after confirmation | Miss at (1,1), hit at (1,0) | Release references and reap | P0 | KUnit |
| SESSION-002/begin | Negative | Reject duplicate begin | Same pair just completed begin | Repeat begin | -EEXIST | Counters unchanged | P0 | KUnit |
| SESSION-002/confirm | Negative | Reject duplicate confirm | Same pair just completed confirm | Repeat confirm | -EALREADY | Counters unchanged | P0 | KUnit |
| SESSION-003/31 | Upper boundary | Check pending capacity | 30 pending | Begin next session | Success | 31 pending | P0 | KUnit |
| SESSION-003/32 | Upper boundary | Check pending capacity | 31 pending | Begin next session | Success | 32 pending | P0 | KUnit |
| SESSION-003/33 | Upper boundary | Check pending capacity | 32 pending | Begin next session | -ENOSPC | 32 pending | P0 | KUnit |
| SESSION-003/recovery | Corner | Recover one slot | Full pending table | Expire one, reap, replace | One new begin succeeds | 32 pending | P0 | KUnit |
| SESSION-004/255 | Upper boundary | Check confirmed capacity | 254 confirmed | Begin next session and confirm if accepted | Success | 255 confirmed, zero pending | P1 | KUnit |
| SESSION-004/256 | Upper boundary | Check confirmed capacity | 255 confirmed | Begin next session and confirm if accepted | Success | 256 confirmed, zero pending | P1 | KUnit |
| SESSION-004/257 | Upper boundary | Check confirmed capacity | 256 confirmed | Begin next session and confirm if accepted | -ENOSPC | 256 confirmed, zero pending | P1 | KUnit |
| SESSION-004/recovery | Corner | Recover one slot | Full confirmed table | Release one, reap, replace | One new begin succeeds and confirms | 256 confirmed | P1 | KUnit |
| SESSION-005 | Corner | Detach shared flows | Two attached flows | Detach first then last, release and reap | First detach preserves second flow and lookup, last release allows removal. Counts return to zero | Counts (0,0) | P0 | KUnit |

### T05-T02 Snapshots and routing

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| SESSION-006 | Corner | Read concurrent snapshots | Two readers, one writer | Alternate complete paths 100 times | Each read matches one complete generation, no mixed interface/address pair, each reader sees nondecreasing generations | Readers join, release references | P1 | KUnit |
| ROUTE-001 | Corner | Reject stale publication | Generation 1 | Publish new prefix then repeat generation 1 | First succeeds at generation 2, stale write returns -EAGAIN, generation stays 2 | Generation 2 | P0 | KUnit |
| ROUTE-002 | Negative | Recover source-specific lookup | Active A | Make B unreachable, then restore | Stay on A, no B offer while lookup fails. Move after restoration | Original flow on B | P0 | KVM |
| ROUTE-003 | Corner | Recreate candidate during retries | Active A | Reuse index 42 then close | Observe a new offer and retry, A echoes during each cycle, close delivers reset | No residual namespace | P1 | Namespace |
| ROUTE-004 | Positive | Refresh cached A route | Active A | Move to B and query | New traffic uses B in both directions, old return route absent, both queries show B | B only | P0 | KVM |

### T05-T03 Namespace teardown

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| NETNS-001 | Positive | Isolate identical tuples | Two namespace pairs | Exchange distinct payloads simultaneously | Distinct payloads return only to their senders, lookups remain local | No residual namespaces | P0 | Namespace, KUnit |
| NETNS-002 | Corner | Recreate a namespace pair | Two namespace pairs | Delete one during transfer and reuse names and tuple | Surviving pair returns ten fresh echoes, recreated pair negotiates independently, no residual namespaces | No residual namespaces | P1 | Namespace |
| NETNS-003/setup | Negative | Interrupt guest controller | Private lab | Cancel during setup | Failure reported, all owned guests, namespace names and control sockets removed | No residual namespaces | P0 | KVM |
| NETNS-003/operation | Negative | Interrupt guest controller | Private lab | Cancel during operation | Failure reported, all owned guests, namespace names and control sockets removed | No residual namespaces | P0 | KVM |

## T06 TCP and MTU

**ilnp-go and Linux** · Requires [T03](#t03-socket-contract), [T05](#t05-session-ownership-and-isolation), [T07](#t07-scenario-runner-and-trace-proof)

- [ ] **T06-T01** Stream behavior. Add deterministic payload records, half-close barriers and reads beyond the final record. Confirm retransmission with TCP_INFO and record sender progress during backpressure.
- [ ] **T06-T02** Path MTU. Measure TCP_MAXSEG with timestamps and offloads configured as in the lab. Align client and router MTUs. Record each route change and actual data packet length.
- [ ] **T06-T03** Shared sessions. Allocate a listener per port. Observe shared session count in a test build, independent cookies, ordered per-flow markers and idle/resume barriers.

**Exit check** — Require exact application data and original cookies on continuing flows. Verify the negotiated options before comparing MSS. Inspect FIN and reset only on the declared closing flow.

```sh
nix build path:.#test-ilnp-tcp --max-jobs 1 --no-link --print-out-paths
nix run path:.#test-handover-vm -- --mode tcp
nix run path:.#test-handover-vm -- --mode mtu
nix run path:.#test-handover-vm -- --mode streams
nix run path:.#test-handover-kunit -- --mode shared
nix run path:.#test-handover-vm -- --mode stress
```

The [namespace matrix](../nix/README.md#tcp-and-mtu-tests) runs each TCP
row at both nonce sizes and each MTU row at its specified size.
For TCP-006 pause each receiver in turn on fresh pairs. Compare with a
plain IPv6 pair in each direction. Require a blocked send before draining
and allow eight seconds for the full 256 KiB to reach the reader.
Keep `stress` as the separate regression for overlapping tuples and
interface reuse.

Run the four routed rows at both nonce sizes. Set both access interfaces
before link-up and install a matching MTU on the fixed peer's route to each
usable prefix. After the initial echoes and each withdrawal, send a 4096-byte
block in each direction. Verify the TCP timestamp option, packet lengths,
MSS and original socket identities. At 1279 require address rejection at
both ends of B and a second block over A with no locator update.

Run the C single-link test with the tenth marker flagged for shutdown.
Verify both EOFs and compare the final record count and digest on both
sides with the capture. For the Go half-close, complete the withdrawal,
then queue 64 records on B and close the client's write side. Require
the server to drain through EOF before echoing all 64 records. Verify
the first FIN precedes the first reverse byte and the second FIN follows
the last reverse byte.

Run all six shared-session rows at both nonce sizes on the KUnit build.
Count sessions, pending negotiations and attached flows at each offer
and acknowledgement. Require one session, zero pending negotiations
and the scheduled number of live flows, including the sole survivor
on the second move of MULTI-002.

### T06-T01 Stream behavior

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| TCP-001/4 | Positive | Negotiate and echo | One link, C endpoints | Nonce 4 B, ten markers | Ten exact marked echoes and one handshake per run | Close cleanly | P0 | C, KVM |
| TCP-001/12 | Positive | Negotiate and echo | One link, C endpoints | Nonce 12 B, ten markers | Ten exact marked echoes and one handshake per run | Close cleanly | P0 | C, KVM |
| TCP-002/0 | Lower boundary | Check record length | Connected pair | 0 B then delimiter | Exactly 0 data bytes before delimiter, no EOF | Close cleanly | P1 | Namespace |
| TCP-002/1 | Lower boundary | Check record length | Connected pair | 1 B then delimiter | Exactly 1 data bytes before delimiter, no EOF | Close cleanly | P1 | Namespace |
| TCP-002/63 | Corner | Check record length | Connected pair | 63 B then delimiter | Exactly 63 data bytes before delimiter, no EOF | Close cleanly | P1 | Namespace |
| TCP-002/64 | Positive | Check record length | Connected pair | 64 B then delimiter | Exactly 64 data bytes before delimiter, no EOF | Close cleanly | P1 | Namespace |
| TCP-002/65 | Corner | Check record length | Connected pair | 65 B then delimiter | Exactly 65 data bytes before delimiter, no EOF | Close cleanly | P1 | Namespace |
| TCP-003 | Corner | Recover retransmission | Connected pair | Withhold retry until retransmit, resume | TCP_INFO total retransmits increases, server reads `retry` once, client reads `echo`, next exchange succeeds | Next exchange succeeds | P0 | Namespace |
| TCP-004 | Corner | Retain closed tuple | Connected pair | FIN both ways, bind without reuse | Ordered EOFs, TIME_WAIT present, early bind returns EADDRINUSE | TIME_WAIT retained | P0 | Namespace |
| TCP-005 | Corner | Half-close after a move | Connected pair | Move, half-close, drain and close | All queued bytes arrive before EOF, final reverse record arrives once, no unexpected reset | Both close cleanly | P1 | KVM |
| TCP-006 | Upper boundary | Resume after backpressure | Connected pair | 8 KiB receive buffer, pause 500 ms during 256 KiB send | Sender resumes, exact stream digest and byte count, next exchange succeeds. Record window and blocked writes | Stream reusable | P1 | Namespace |
| TCP-007 | Corner | Reset during pending LU | Connected pair | Abort accepted socket during retry | Peer observes reset, teardown completes, no remaining fixture namespaces | No fixture namespaces | P0 | Namespace |

### T06-T02 Path MTU

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| MTU-001/4 | Lower boundary | Resynchronize MSS | Established, timestamps on | 1500 → 1280, nonce 4 B | TCP_MAXSEG 1420 → 1200 B | Still negotiated | P0 | Namespace |
| MTU-002/4-1500-1419 | Upper boundary | Check effective MSS boundary | MTU 1500, nonce 4 B | 1419 B (MSS-1) | Exactly 1419 bytes echoed once in order | Still negotiated | P0 | Namespace |
| MTU-002/4-1500-1420 | Upper boundary | Check effective MSS boundary | MTU 1500, nonce 4 B | 1420 B (MSS+0) | Exactly 1420 bytes echoed once in order | Still negotiated | P0 | Namespace |
| MTU-002/4-1500-1421 | Upper boundary | Check effective MSS boundary | MTU 1500, nonce 4 B | 1421 B (MSS+1) | Exactly 1421 bytes echoed once in order | Still negotiated | P0 | Namespace |
| MTU-002/4-1280-1199 | Upper boundary | Check effective MSS boundary | MTU 1280, nonce 4 B | 1199 B (MSS-1) | Exactly 1199 bytes echoed once in order | Still negotiated | P0 | Namespace |
| MTU-002/4-1280-1200 | Upper boundary | Check effective MSS boundary | MTU 1280, nonce 4 B | 1200 B (MSS+0) | Exactly 1200 bytes echoed once in order | Still negotiated | P0 | Namespace |
| MTU-002/4-1280-1201 | Upper boundary | Check effective MSS boundary | MTU 1280, nonce 4 B | 1201 B (MSS+1) | Exactly 1201 bytes echoed once in order | Still negotiated | P0 | Namespace |
| MTU-001/12 | Lower boundary | Resynchronize MSS | Established, timestamps on | 1500 → 1280, nonce 12 B | TCP_MAXSEG 1412 → 1192 B | Still negotiated | P0 | Namespace |
| MTU-002/12-1500-1411 | Upper boundary | Check effective MSS boundary | MTU 1500, nonce 12 B | 1411 B (MSS-1) | Exactly 1411 bytes echoed once in order | Still negotiated | P0 | Namespace |
| MTU-002/12-1500-1412 | Upper boundary | Check effective MSS boundary | MTU 1500, nonce 12 B | 1412 B (MSS+0) | Exactly 1412 bytes echoed once in order | Still negotiated | P0 | Namespace |
| MTU-002/12-1500-1413 | Upper boundary | Check effective MSS boundary | MTU 1500, nonce 12 B | 1413 B (MSS+1) | Exactly 1413 bytes echoed once in order | Still negotiated | P0 | Namespace |
| MTU-002/12-1280-1191 | Upper boundary | Check effective MSS boundary | MTU 1280, nonce 12 B | 1191 B (MSS-1) | Exactly 1191 bytes echoed once in order | Still negotiated | P0 | Namespace |
| MTU-002/12-1280-1192 | Upper boundary | Check effective MSS boundary | MTU 1280, nonce 12 B | 1192 B (MSS+0) | Exactly 1192 bytes echoed once in order | Still negotiated | P0 | Namespace |
| MTU-002/12-1280-1193 | Upper boundary | Check effective MSS boundary | MTU 1280, nonce 12 B | 1193 B (MSS+1) | Exactly 1193 bytes echoed once in order | Still negotiated | P0 | Namespace |
| MTU-003 | Corner | Reduce and restore path MTU | Established, timestamps on | Move 1500 → 1280 → 1500 | Move twice, each data packet fits the selected MTU, smaller effective MSS on B. Record any conservative MSS retained on C | Original sockets on C | P1 | KVM |
| MTU-004/1279 | Lower boundary | Check IPv6 minimum | Established, timestamps on | B MTU 1279 | B unusable for IPv6 | Stay on A | P1 | KVM |
| MTU-004/1280 | Lower boundary | Check IPv6 minimum | Established, timestamps on | B MTU 1280 | IPv6 ready, Move succeeds | Active B | P1 | KVM |
| MTU-004/1281 | Lower boundary | Check IPv6 minimum | Established, timestamps on | B MTU 1281 | IPv6 ready, Move succeeds | Active B | P1 | KVM |

### T06-T03 Shared sessions

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| MULTI-001 | Positive | Share updates across ports | Two Go streams | 9002 and 9003, 0 → 1 → 2 → 3 | Both move with distinct cookies and payloads, one shared update sequence and nonce per direction, 86 marked echoes | Original surviving sockets | P0 | KVM |
| MULTI-002 | Corner | Detach one stream | Two Go streams | Close first after 0 → 1, second moves 1 → 2 | Closed flow ends at planned barrier, surviving flow retains its cookie and moves without reconnect | Original surviving sockets | P0 | KVM |
| MULTI-003 | Corner | Resume idle stream | Two Go streams | Pause one during overlap, resume before cut | Active stream moves, idle stream resumes on B with next sequence and original cookie before cut | Original surviving sockets | P1 | KVM |
| MULTI-004/4 | Upper boundary | Scale one session | 4 ports from 9002 | Move 0 → 1 | 4 distinct streams each echo 21 markers, one session | Original surviving sockets | P1 | KVM |
| MULTI-004/8 | Upper boundary | Scale one session | 8 ports from 9002 | Move 0 → 1 | 8 distinct streams each echo 21 markers, one session | Original surviving sockets | P1 | KVM |
| MULTI-004/16 | Upper boundary | Scale one session | 16 ports from 9002 | Move 0 → 1 | 16 distinct streams each echo 21 markers, one session | Original surviving sockets | P1 | KVM |

## T07 Scenario runner and trace proof

**ilnp-go** · Requires [T01](#t01-table-and-result-infrastructure)

- [ ] **T07-T01** Decode scenarios. Implement the design’s versioned --scenario FILE alongside existing modes. Reject unknown actions, duplicate ports, invalid links and inconsistent totals. Persist fully expanded inputs before boot.
- [ ] **T07-T02** Generalize the lab. Parameterize starting link, address readiness, routes, ports, probe roles and the verifier together. Add endpoint snapshots, C record count and digest, per-flow idle and close commands and the two-frame pipeline.
- [ ] **T07-T03** Verify lossless and recorded runs. Extend TestHandoverProof with offline fixtures. Enforce marker uniqueness and capture multiplicities. Define event matching against synthetic journals before T09 adds live impairments.

**Exit check** — Reject invalid schedules before boot. Replay V02 evidence using the original rules, compare counts, then run the unchanged L11 suite with the new defaults.

```sh
go test -count=1 ./internal/ilnpwire ./cmd/ilnp-probe ./cmd/ilnp-trace
for nonce in 4 12; do
  nix run path:.#test-handover-vm -- --mode go-controls --nonce "$nonce"
  nix run path:.#test-handover-vm -- --mode c-two --nonce "$nonce"
done
```

Run the [stream controls](../nix/README.md#stream-controls-and-replay)
on a clean link first. Check the idle sequence on both endpoints, the
next sequence on resume and both FINs on the closing port. Require two
distinct client segments for the pipeline. For C, compare every running
digest across the endpoints and the final count and digest against
reassembled bytes on each port. Keep the clean calibration separate
from the mobility and reordering cases in T06 and T09.

### T07-T03 Verify lossless and recorded runs

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| TRACE-001 | Positive | Reassemble sequence wrap | Valid lossless trace | Reorder and repeat bytes across wrap | One complete reassembled flow and marker accepted | Input trace unchanged | P0 | Go |
| TRACE-002/reconnect | Negative | Reject broken continuity proof | Valid lossless trace | reconnect | Reject with “new handshake” | Input trace unchanged | P0 | Go |
| TRACE-002/stale-marker | Negative | Reject broken continuity proof | Valid lossless trace | stale-marker | Reject with “unknown flow or stale marker” | Input trace unchanged | P0 | Go |
| TRACE-002/wrong-link | Negative | Reject broken continuity proof | Valid lossless trace | wrong-link | Reject with “marker out of order or on wrong link” | Input trace unchanged | P0 | Go |
| TRACE-002/missing-LU | Negative | Reject broken continuity proof | Valid lossless trace | missing-LU | Reject with “missing update and acknowledgement for [1 0] via r0” | Input trace unchanged | P0 | Go |
| TRACE-002/changed-port | Negative | Reject broken continuity proof | Valid lossless trace | changed-port | Reject with “changed client port” | Input trace unchanged | P0 | Go |
| TRACE-002/conflict | Negative | Reject broken continuity proof | Valid lossless trace | conflict | Reject with “conflicting retransmission” | Input trace unchanged | P0 | Go |
| TRACE-003/access | Negative | Detect incomplete capture | Valid lossless trace | Omit one access packet | Reject with “missing access packet” | Input trace unchanged | P0 | Go |
| TRACE-003/fixed | Negative | Detect incomplete capture | Valid lossless trace | Omit one fixed packet | Reject with “missing fixed packet” | Input trace unchanged | P0 | Go |
| TRACE-004/4194303 | Upper boundary | Check reassembly budget | One stream after SYN | Exclusive end offset 4194303 B | Accept range | Input trace unchanged | P1 | Go |
| TRACE-004/4194304 | Upper boundary | Check reassembly budget | One stream after SYN | Exclusive end offset 4194304 B | Accept range | Input trace unchanged | P1 | Go |
| TRACE-004/4194305 | Upper boundary | Check reassembly budget | One stream after SYN | Exclusive end offset 4194305 B | Reject with “sequence range outside lab budget” | Input trace unchanged | P1 | Go |
| TRACE-005/31 | Lower boundary | Check marker length | Valid lossless trace | 31 B marker | Reject with “unknown flow or stale marker” | Input trace unchanged | P0 | Go |
| TRACE-005/32 | Positive | Check marker length | Valid lossless trace | 32 B marker | One marker accepted | Input trace unchanged | P0 | Go |
| TRACE-005/33 | Upper boundary | Check marker length | Valid lossless trace | 33 B marker | Reject with “unknown flow or stale marker” | Input trace unchanged | P0 | Go |
| TRACE-005/split | Corner | Check marker length | Valid lossless trace | 32 B in two segments | One marker accepted | Input trace unchanged | P0 | Go |
| TRACE-006/missing | Negative | Require exact event accounting | One scheduled drop | missing record | Reject for unexplained packet loss | Input trace unchanged | P0 | Go |
| TRACE-006/extra | Negative | Require exact event accounting | One scheduled drop | extra record | Reject for unused event | Input trace unchanged | P0 | Go |
| TRACE-006/wrong | Negative | Require exact event accounting | One scheduled drop | wrong record | Reject for packet identity mismatch | Input trace unchanged | P0 | Go |
| TRACE-007 | Positive | Verify deterministic replay | Valid lossless trace | Replay identical evidence twice | Identical verdict, ordered IDs, byte and event counts | Input trace unchanged | P1 | Go |

## T08 Repeated and overlapping moves

**ilnp-go** · Requires [T04](#t04-locators-and-time), [T06](#t06-tcp-and-mtu)

- [ ] **T08-T01** Forward, reverse and reuse. Implement return to removed links with idempotent source rules. Verify readiness and route removal on each visit. Extend the C mode past its current first cut.
- [ ] **T08-T02** Overlapping and stationary paths. Pace address creation by distinct ticks. Confirm each replacement set before the next change. Record uninterrupted traffic when no update is expected.

**Exit check** — Verify declared paths in order, complete replacement sets, distinct marker counts and original sockets for both nonce sizes. Replay each run offline.

```sh
nix build path:.#test-ilnp-paths --max-jobs 1 --no-link --print-out-paths -L
```

### T08-T01 Forward, reverse and reuse

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| MOVE-001/go-4 | Positive | Forward traversal | Go, 4 B, link 0 | Forward 0 → 1 → 2 → 3 | Three moves, 43 marked echoes per flow, six LU/ACK exchanges without impairment | Original sockets | P0 | KVM |
| MOVE-001/go-12 | Positive | Forward traversal | Go, 12 B, link 0 | Forward 0 → 1 → 2 → 3 | Three moves, 43 marked echoes per flow, six LU/ACK exchanges without impairment | Original sockets | P0 | KVM |
| MOVE-001/c-4 | Positive | Forward traversal | C, 4 B, link 0 | Forward 0 → 1 → 2 → 3 | Three moves, 43 marked echoes per flow, six LU/ACK exchanges without impairment | Original sockets | P0 | KVM |
| MOVE-001/c-12 | Positive | Forward traversal | C, 12 B, link 0 | Forward 0 → 1 → 2 → 3 | Three moves, 43 marked echoes per flow, six LU/ACK exchanges without impairment | Original sockets | P0 | KVM |
| MOVE-002/go-4 | Positive | Reverse traversal | Go, 4 B, link 3 | Reverse 3 → 2 → 1 → 0 starting on 3 | Three moves, handshake only on 3, final queries show 0 | Original sockets | P0 | KVM |
| MOVE-002/go-12 | Positive | Reverse traversal | Go, 12 B, link 3 | Reverse 3 → 2 → 1 → 0 starting on 3 | Three moves, handshake only on 3, final queries show 0 | Original sockets | P0 | KVM |
| MOVE-003/go-4 | Corner | Immediate reuse | Go, 4 B, link 0 | Alternate 0 → 1 → 0 → 1 immediately after each confirmed withdrawal | Three moves, fresh address readiness and markers on each return, no retired route reused | Original sockets | P0 | KVM |
| MOVE-003/go-12 | Corner | Immediate reuse | Go, 12 B, link 0 | Alternate 0 → 1 → 0 → 1 immediately after each confirmed withdrawal | Three moves, fresh address readiness and markers on each return, no retired route reused | Original sockets | P0 | KVM |
| MOVE-004/go-4 | Corner | Reuse after expiry | Go, 4 B, link 0 | Circular 0 → 1 → 2 → 3 → 0. Wait at least 61 s from acknowledged withdrawal of 0, then send one extra marker on 3 before returning | Four moves, eight exchanges, 55 marked echoes and original sockets | Original sockets | P0 | KVM |
| MOVE-004/go-12 | Corner | Reuse after expiry | Go, 12 B, link 0 | Circular 0 → 1 → 2 → 3 → 0. Wait at least 61 s from acknowledged withdrawal of 0, then send one extra marker on 3 before returning | Four moves, eight exchanges, 55 marked echoes and original sockets | Original sockets | P0 | KVM |
| MOVE-005/go-4 | Positive | Non-sequential traversal | Go, 4 B, link 0 | Non-sequential 0 → 3 → 1 → 2 | Three moves in exactly that order, no traffic on an unconfigured link | Original sockets | P1 | KVM |
| MOVE-005/go-12 | Positive | Non-sequential traversal | Go, 12 B, link 0 | Non-sequential 0 → 3 → 1 → 2 | Three moves in exactly that order, no traffic on an unconfigured link | Original sockets | P1 | KVM |

### T08-T02 Overlapping and stationary paths

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| MOVE-006/go-4 | Upper boundary | Four links overlap | Go, 4 B, link 0 | Raise 1, 2, 3 successively, retain earlier links, then withdraw 0, 1, 2 one at a time | Each newest eligible link leads its full set, confirm sets of sizes 2,3,4,3,2,1 with fresh echoes after each, finally only 3 | Original sockets | P1 | KVM |
| MOVE-006/go-12 | Upper boundary | Four links overlap | Go, 12 B, link 0 | Raise 1, 2, 3 successively, retain earlier links, then withdraw 0, 1, 2 one at a time | Each newest eligible link leads its full set, confirm sets of sizes 2,3,4,3,2,1 with fresh echoes after each, finally only 3 | Original sockets | P1 | KVM |
| MOVE-009/go-4 | Lower boundary | Remain stationary | Go, 4 B, link 0 | Stationary on 0 for 20 s with no address changes | No LU, unchanged queries and ten additional fresh echoes | Original sockets | P1 | KVM |
| MOVE-009/go-12 | Lower boundary | Remain stationary | Go, 12 B, link 0 | Stationary on 0 for 20 s with no address changes | No LU, unchanged queries and ten additional fresh echoes | Original sockets | P1 | KVM |

## T09 Controlled changes and recovery

**ilnp-go** · Requires [T08](#t08-repeated-and-overlapping-moves)

- [ ] **T09-T01** Calibrate impairment evidence. Add opt-in hold, release, delay and drop on the private router’s fixed port. Match ingress and egress by direction, normalized packet bytes and occurrence. Remove controls even on failure.
- [ ] **T09-T02** Cancel and retry updates. Gate changes on actual LU events. Keep TCP acknowledgements available. Verify arrival of delayed replies and absence of any unwanted selection using queries and echoes.
- [ ] **T09-T03** Delay and reorder data. Use the two-frame pipeline only for reordering. Check the intended delay or interruption occurred, then prove ordered recovery and a clean exchange.

**Exit check** — Demonstrate the requested event and recovery on the same sockets. Replaying the evidence with one missing drop record must fail.

```sh
go test -count=1 ./internal/ilnpwire ./cmd/ilnp-trace
nix build path:.#test-ilnp-delivery --max-jobs 1 --no-link --print-out-paths -L
```

The [delivery check](../nix/README.md#queued-delivery) covers calibration
and all 20 T09 variants below.
For calibration at each nonce size send ten clean markers on link 0.
Hold the first segment of a pair until the second passes, delay the next
marked request by at least 25 ms and drop the following request once.
Require retransmission, ten further clean echoes and the original sockets.
Check the six captures and remove the drop record from a temporary copy.
Replay must reject that copy. Calibration adds no movement variant.
Run MOVE-012 in fresh guests with only the pair reordered before the move.

### T09-T02 Cancel and retry updates

Run `test-handover-vm --mode recovery` with the queue between s0 and rs
on the private fixed segment. Capture the server's reply on s0 before
the queue and require exact downstream forwarding from rs to r0.
Gate the next action on the actual [1,0] reply. Keep all TCP packets
flowing. For MOVE-007 remove B before the first retry, check the empty
address list, then require the released reply on r0 before ten A echoes.
For MOVE-008 require an A echo between the dropped reply and the next
offer. For MOVE-013 observe five replies at s0, none at rs and the
kernel timeout before ten A echoes. Restore replies after removing B.

Check both endpoint cookies and all periodic queries. Require a single
switch, one marked echo on the new link before the cut, a confirmed
withdrawal and ten further echoes. A late ACK in MOVE-007 counts as a
wire exchange only. It must never select B. Remove one drop from a
copy of each loss journal and require replay to fail.

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| MOVE-007/go-4 | Negative | Cancel pending offer | Go, 4 B, link 0 | Hold all LU replies for [B,A]. Remove B, confirm its address is gone, release held replies, then add C | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | Original sockets | P0 | KVM |
| MOVE-007/go-12 | Negative | Cancel pending offer | Go, 12 B, link 0 | Hold all LU replies for [B,A]. Remove B, confirm its address is gone, release held replies, then add C | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | Original sockets | P0 | KVM |
| MOVE-007/c-4 | Negative | Cancel pending offer | C, 4 B, link 0 | Hold all LU replies for [B,A]. Remove B, confirm its address is gone, release held replies, then add C | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | Original sockets | P0 | KVM |
| MOVE-007/c-12 | Negative | Cancel pending offer | C, 12 B, link 0 | Hold all LU replies for [B,A]. Remove B, confirm its address is gone, release held replies, then add C | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | Original sockets | P0 | KVM |
| MOVE-008/go-4 | Corner | Lose first LU reply | Go, 4 B, link 0 | Withhold only the first LU ACK during 0 → 1 | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | Original sockets | P0 | KVM |
| MOVE-008/go-12 | Corner | Lose first LU reply | Go, 12 B, link 0 | Withhold only the first LU ACK during 0 → 1 | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | Original sockets | P0 | KVM |
| MOVE-008/c-4 | Corner | Lose first LU reply | C, 4 B, link 0 | Withhold only the first LU ACK during 0 → 1 | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | Original sockets | P0 | KVM |
| MOVE-008/c-12 | Corner | Lose first LU reply | C, 12 B, link 0 | Withhold only the first LU ACK during 0 → 1 | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | Original sockets | P0 | KVM |
| MOVE-013/go-4 | Negative | Recover after timeout | Go, 4 B, link 0 | Suppress LU ACKs through timeout, remove B, restore replies and introduce C | LU-005 then Move A → C, old timed-out offer does not commit | Original sockets | P1 | KVM |
| MOVE-013/go-12 | Negative | Recover after timeout | Go, 12 B, link 0 | Suppress LU ACKs through timeout, remove B, restore replies and introduce C | LU-005 then Move A → C, old timed-out offer does not commit | Original sockets | P1 | KVM |

### T09-T03 Delay and reorder data

Run MOVE-012 with `--mode reorder` and the other eight variants with
`--mode conditions`. For MOVE-010 set four duplicate address detection
probes on c1. Observe the same tentative global address twice at least
two seconds apart, with ten A echoes between observations. Save prefixes
of the r0 and rs captures before the second observation and reject any
locator exchange in them. Require a preferred B address before the move.

For MOVE-011 delay every B packet carrying the ILNP option from rs to s0
through the withdrawal of A. Include the overlap echo. For MOVE-014
wait for the acknowledged withdrawal, then hold the first marked request
and all following traffic in that direction for 250 ms. Keep the reverse
path open. Require that request to return within five seconds.

Replay the FIFO events against both captures by packet bytes and
occurrence. Check minimum durations and their position relative to
the cut. Require one switch in the endpoint queries, the original
cookies and ten ordered B echoes after withdrawal.

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| MOVE-010/go-4 | Corner | Wait for preferred address | Go, 4 B, link 0 | Delay B becoming preferred for 2 s while A carries data | No early B selection, Stay while tentative, Move after readiness | Original sockets | P1 | KVM |
| MOVE-010/go-12 | Corner | Wait for preferred address | Go, 12 B, link 0 | Delay B becoming preferred for 2 s while A carries data | No early B selection, Stay while tentative, Move after readiness | Original sockets | P1 | KVM |
| MOVE-011/go-4-25ms | Corner | Delay candidate traffic | Go, 4 B, link 0 | Add 25 ms one-way delay to B during overlap, then remove delay after cut | Move within lab budgets, measured delay present, post-cut echoes continue after restoration | Original sockets | P1 | KVM |
| MOVE-011/go-4-100ms | Corner | Delay candidate traffic | Go, 4 B, link 0 | Add 100 ms one-way delay to B during overlap, then remove delay after cut | Move within lab budgets, measured delay present, post-cut echoes continue after restoration | Original sockets | P1 | KVM |
| MOVE-011/go-12-25ms | Corner | Delay candidate traffic | Go, 12 B, link 0 | Add 25 ms one-way delay to B during overlap, then remove delay after cut | Move within lab budgets, measured delay present, post-cut echoes continue after restoration | Original sockets | P1 | KVM |
| MOVE-011/go-12-100ms | Corner | Delay candidate traffic | Go, 12 B, link 0 | Add 100 ms one-way delay to B during overlap, then remove delay after cut | Move within lab budgets, measured delay present, post-cut echoes continue after restoration | Original sockets | P1 | KVM |
| MOVE-012/go-4 | Corner | Reorder two data segments | Go, 4 B, link 0 | Hold the first of two consecutive data segments on A until the second passes, then release before overlap | Observed reordering, exact ordered application delivery, subsequent Move succeeds | Original sockets | P1 | KVM |
| MOVE-012/go-12 | Corner | Reorder two data segments | Go, 12 B, link 0 | Hold the first of two consecutive data segments on A until the second passes, then release before overlap | Observed reordering, exact ordered application delivery, subsequent Move succeeds | Original sockets | P1 | KVM |
| MOVE-014/go-4 | Corner | Interrupt new path briefly | Go, 4 B, link 0 | Interrupt B data for 250 ms just after confirmed cut, then restore B | First post-cut marker eventually echoed on B within five seconds, original sockets and payload intact | Original sockets | P1 | KVM |
| MOVE-014/go-12 | Corner | Interrupt new path briefly | Go, 12 B, link 0 | Interrupt B data for 250 ms just after confirmed cut, then restore B | First post-cut marker eventually echoed on B within five seconds, original sockets and payload intact | Original sockets | P1 | KVM |

## T10 Ordinary IPv6 and Go clients

**ilnp-go** · Requires [T07](#t07-scenario-runner-and-trace-proof), [T03](#t03-socket-contract)

- [ ] **T10-T01** Ordinary reachability. Keep fixed-segment traffic running alongside strict sessions. Reproduce the stock loss of the original socket and prove the new route independently.
- [ ] **T10-T02** Go resolver and dialer. Use deterministic local DNS and TLS fixtures. Assert error identity, attempt order, shared deadline, original hostname and fallback count. Then replace the stub with a real guest dial.

**Exit check** — Compare ordinary streams on stock, disabled and enabled guests. Check the dial attempt log, TLS names and a real guest handover without fallback.

```sh
go test -count=1 ./ilnpnet ./resolver
nix run path:.#test-handover-vm -- --mode go-ilnpnet
nix run path:.#test-handover-vm -- --mode go-ordinary
```

### T10-T01 Ordinary reachability

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| REG-001 | Negative | Lose original stock route | Stock IPv6 | Bind 0, cut it, check 1 through 3 | Original stream stops, new probes work on each route | Close controls | P0 | KVM |
| REG-002/disabled | Positive | Ordinary TCP and UDP echo | disabled build | Probe fixed and access paths on link 0 | Exact echoes on every requested path | Close controls | P0 | KVM |
| REG-002/enabled | Positive | Ordinary TCP and UDP echo | enabled build | Probe fixed and access paths through moves | Exact echoes on every requested path | Close controls | P0 | KVM |
| REG-003 | Corner | Retain fixed plain flow | Fixed and access segments | Move strict flow three times | Original plain socket stays connected, independent numbered echoes continue without ILNP options | Close controls | P1 | KVM |

### T10-T02 Go resolver and dialer

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| GO-001/nid | Positive | Try next L64 for the same NID | Local DNS and test dial | node.ilnp.test, refuse first | Attempts follow preference order within one dial deadline, second succeeds | No fallback | P0 | Go |
| GO-001/lp | Positive | Try next LP candidate | Local DNS and test dial | mobile.ilnp.test, refuse first | Attempts follow preference order within one dial deadline, second succeeds | No fallback | P0 | Go |
| GO-002/refused | Negative | Exhaust strict attempts | Local DNS and test dial | All refused, fallback enabled | Both attempts return the refusal sentinel | No ordinary connection | P0 | Go |
| GO-002/size | Negative | Exhaust strict attempts | Local DNS and test dial | All sizes 4 instead of requested 12 | ErrNotNegotiated | No ordinary connection | P0 | Go |
| GO-003/negative-DNS-default | Negative | Apply fallback policy | Local DNS and test dial | negative-DNS, default | ErrNotILNP | No ordinary dial | P0 | Go |
| GO-003/negative-DNS-fallback | Corner | Apply fallback policy | Local DNS and test dial | negative-DNS, fallback | Connect using original address | One ordinary dial | P0 | Go |
| GO-003/unsupported-default | Negative | Apply fallback policy | Local DNS and test dial | unsupported, default | ErrUnsupported | No ordinary dial | P0 | Go |
| GO-003/unsupported-fallback | Corner | Apply fallback policy | Local DNS and test dial | unsupported, fallback | Connect using original address | One ordinary dial | P0 | Go |
| GO-004 | Negative | Preserve DNS server failure | Local DNS and test dial | SERVFAIL then negative search result | Server failure remains visible, no fallback | Zero fallback calls | P0 | Go |
| GO-005/correct | Positive | Verify original TLS hostname | Local DNS and test dial | correct certificate | Original SNI and Host, HTTP succeeds | Close connections | P1 | Go |
| GO-005/wrong-name | Negative | Verify original TLS hostname | Local DNS and test dial | wrong-name certificate | Original SNI, x509.HostnameError, no HTTP request | Close connections | P1 | Go |
| GO-005/address-only | Negative | Verify original TLS hostname | Local DNS and test dial | address-only certificate | Original SNI, x509.HostnameError, no HTTP request | Close connections | P1 | Go |
| GO-006 | Corner | Exercise guest Dialer | Strict probe, fallback off | Dial once, Move 0 → 1 | Single connection, ConnInfo follows new locator, original socket identity and full marker proof | ConnInfo shows 1 | P1 | KVM |

## T11 Endurance and debug kernels

**ilnp-go and Linux** · Requires [T09](#t09-controlled-changes-and-recovery), [T10](#t10-ordinary-ipv6-and-go-clients)

- [ ] **T11-T01** Long-lived and seeded flows. Carry sequence, digest, nonce, pending update and marker state across capture chunks. Preserve raw captures. Test split markers and retransmissions across chunk boundaries before longer runs.
- [ ] **T11-T02** Namespace cycling. Keep one guest for all cycles. Issue one control request per cycle with a 90 s request timeout. Report progress and cleanup per iteration.
- [ ] **T11-T03** Debug builds. Run separate KASAN and KCSAN builds with lockdep. Run KUnit, namespace stress, C handover and all debug variants on each. Save complete kernel logs.

**Exit check** — Reconcile every iteration and marker with the schedule. Compare chunked and original verification on short fixtures. Check both sanitizer logs and KUnit totals.

```sh
nix build path:.#test-ilnp-debug --out-link result-debug --keep-failed --max-jobs 1 -L
```

### T11-T01 Long-lived and seeded flows

Use the [endurance runner and offline replay](../nix/README.md#endurance-and-seeded-handovers).
First run the [chunk fixtures](../internal/ilnpwire/chunks_test.go) and
[seed tables](../nix/microvms/test_soak.py). Compare the original proof
with replay after splitting a marker or an update from its acknowledgement.
Count a retransmitted byte only once. Reject conflicting bytes, a new
handshake, a changed socket or nonce, and a missing or reordered checkpoint.

For each move save four checkpoints covering the offer and acknowledgement,
overlap echoes, withdrawal and acknowledgement, and post-cut echoes.
Include the initial ten echoes per flow and the final pause. Expect 402
checkpoints in SOAK-001 and 18 in each SOAK-002 run. Reconcile the
captured packets, per-flow byte digests, journal and original cookies.
Repeat a saved schedule with fresh markers and compare the route and counts.

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| SOAK-001 | Upper boundary | Keep original connection for 100 moves | One Go flow, 4 B | Cycle 0 → 1 → 2 → 3 → 0 25 times | Exactly 100 completed moves, 1110 distinct marked echoes, original cookie pair and one handshake | Save replay evidence | P2 | KVM |
| SOAK-002/seed-00 | Corner | Repeat seeded changes | 1 flow, 4 B, link 0 | Seed 0, four moves, 25 ms on odd moves | Four moves, 54 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-01 | Corner | Repeat seeded changes | 2 flows, 4 B, link 0 | Seed 1, four moves, 25 ms on odd moves | Four moves, 108 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-02 | Corner | Repeat seeded changes | 1 flow, 12 B, link 0 | Seed 2, four moves, 25 ms on odd moves | Four moves, 54 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-03 | Corner | Repeat seeded changes | 2 flows, 12 B, link 0 | Seed 3, four moves, 25 ms on odd moves | Four moves, 108 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-04 | Corner | Repeat seeded changes | 1 flow, 4 B, link 1 | Seed 4, four moves, 25 ms on odd moves | Four moves, 54 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-05 | Corner | Repeat seeded changes | 2 flows, 4 B, link 1 | Seed 5, four moves, 25 ms on odd moves | Four moves, 108 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-06 | Corner | Repeat seeded changes | 1 flow, 12 B, link 1 | Seed 6, four moves, 25 ms on odd moves | Four moves, 54 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-07 | Corner | Repeat seeded changes | 2 flows, 12 B, link 1 | Seed 7, four moves, 25 ms on odd moves | Four moves, 108 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-08 | Corner | Repeat seeded changes | 1 flow, 4 B, link 2 | Seed 8, four moves, 25 ms on odd moves | Four moves, 54 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-09 | Corner | Repeat seeded changes | 2 flows, 4 B, link 2 | Seed 9, four moves, 25 ms on odd moves | Four moves, 108 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-10 | Corner | Repeat seeded changes | 1 flow, 12 B, link 2 | Seed 10, four moves, 25 ms on odd moves | Four moves, 54 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-11 | Corner | Repeat seeded changes | 2 flows, 12 B, link 2 | Seed 11, four moves, 25 ms on odd moves | Four moves, 108 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-12 | Corner | Repeat seeded changes | 1 flow, 4 B, link 3 | Seed 12, four moves, 25 ms on odd moves | Four moves, 54 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-13 | Corner | Repeat seeded changes | 2 flows, 4 B, link 3 | Seed 13, four moves, 25 ms on odd moves | Four moves, 108 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-14 | Corner | Repeat seeded changes | 1 flow, 12 B, link 3 | Seed 14, four moves, 25 ms on odd moves | Four moves, 54 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-15 | Corner | Repeat seeded changes | 2 flows, 12 B, link 3 | Seed 15, four moves, 25 ms on odd moves | Four moves, 108 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-16 | Corner | Repeat seeded changes | 1 flow, 4 B, link 0 | Seed 16, four moves, 100 ms on odd moves | Four moves, 54 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-17 | Corner | Repeat seeded changes | 2 flows, 4 B, link 0 | Seed 17, four moves, 100 ms on odd moves | Four moves, 108 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-18 | Corner | Repeat seeded changes | 1 flow, 12 B, link 0 | Seed 18, four moves, 100 ms on odd moves | Four moves, 54 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-19 | Corner | Repeat seeded changes | 2 flows, 12 B, link 0 | Seed 19, four moves, 100 ms on odd moves | Four moves, 108 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-20 | Corner | Repeat seeded changes | 1 flow, 4 B, link 1 | Seed 20, four moves, 100 ms on odd moves | Four moves, 54 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-21 | Corner | Repeat seeded changes | 2 flows, 4 B, link 1 | Seed 21, four moves, 100 ms on odd moves | Four moves, 108 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-22 | Corner | Repeat seeded changes | 1 flow, 12 B, link 1 | Seed 22, four moves, 100 ms on odd moves | Four moves, 54 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-23 | Corner | Repeat seeded changes | 2 flows, 12 B, link 1 | Seed 23, four moves, 100 ms on odd moves | Four moves, 108 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-24 | Corner | Repeat seeded changes | 1 flow, 4 B, link 2 | Seed 24, four moves, 100 ms on odd moves | Four moves, 54 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-25 | Corner | Repeat seeded changes | 2 flows, 4 B, link 2 | Seed 25, four moves, 100 ms on odd moves | Four moves, 108 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-26 | Corner | Repeat seeded changes | 1 flow, 12 B, link 2 | Seed 26, four moves, 100 ms on odd moves | Four moves, 54 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-27 | Corner | Repeat seeded changes | 2 flows, 12 B, link 2 | Seed 27, four moves, 100 ms on odd moves | Four moves, 108 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-28 | Corner | Repeat seeded changes | 1 flow, 4 B, link 3 | Seed 28, four moves, 100 ms on odd moves | Four moves, 54 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-29 | Corner | Repeat seeded changes | 2 flows, 4 B, link 3 | Seed 29, four moves, 100 ms on odd moves | Four moves, 108 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-30 | Corner | Repeat seeded changes | 1 flow, 12 B, link 3 | Seed 30, four moves, 100 ms on odd moves | Four moves, 54 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |
| SOAK-002/seed-31 | Corner | Repeat seeded changes | 2 flows, 12 B, link 3 | Seed 31, four moves, 100 ms on odd moves | Four moves, 108 marked echoes, one handshake per flow | Save replay evidence | P2 | KVM |

### T11-T02 Namespace cycling

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| SOAK-003 | Upper boundary | Check repeated teardown | One persistent guest | 100 create, transfer, close, delete cycles alternating 4 and 12 B | Correct data every cycle, empty namespace inventory between cycles, no surviving test processes | No processes or namespaces left | P2 | Namespace |

### T11-T03 Debug builds

Run the [debug matrix](../nix/README.md#debug-kernel-regressions) serially.
On each kernel, run namespace stress for ROUTE-003 and the TCP matrix
for TCP-007. Run the C handover control and the two Go recovery scenarios
at each nonce size. Keep the stock router. Require all 125 named KUnit
results on every debug endpoint, lockdep and the selected sanitizer at
boot, and a contiguous kernel log through the last guest command.
Replay the C and Go captures and compare every row with the saved report.
The [host tests](../nix/microvms/test_debug.py) cover missing records,
wrong builds, late diagnostics and incomplete tables.

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| SOAK-004/kasan-4-move-007 | Corner | Repeat MOVE-007 with lockdep | KASAN, 4 B | Hold all LU replies for [B,A]. Remove B, confirm its address is gone, release held replies, then add C | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | Clean logs and teardown | P2 | KVM |
| SOAK-004/kasan-4-move-008 | Corner | Repeat MOVE-008 with lockdep | KASAN, 4 B | Withhold only the first LU ACK during 0 → 1 | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | Clean logs and teardown | P2 | KVM |
| SOAK-004/kasan-4-route-003 | Corner | Repeat ROUTE-003 with lockdep | KASAN, 4 B | Remove and recreate candidate interface with index 42 during LU retries | Observe a new offer and retry, A echoes during each cycle, close delivers reset | Clean logs and teardown | P2 | Namespace |
| SOAK-004/kasan-4-tcp-007 | Corner | Repeat TCP-007 with lockdep | KASAN, 4 B | Reset one connection while an update is pending | Peer observes reset, teardown completes, no remaining fixture namespaces | Clean logs and teardown | P2 | Namespace |
| SOAK-004/kasan-12-move-007 | Corner | Repeat MOVE-007 with lockdep | KASAN, 12 B | Hold all LU replies for [B,A]. Remove B, confirm its address is gone, release held replies, then add C | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | Clean logs and teardown | P2 | KVM |
| SOAK-004/kasan-12-move-008 | Corner | Repeat MOVE-008 with lockdep | KASAN, 12 B | Withhold only the first LU ACK during 0 → 1 | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | Clean logs and teardown | P2 | KVM |
| SOAK-004/kasan-12-route-003 | Corner | Repeat ROUTE-003 with lockdep | KASAN, 12 B | Remove and recreate candidate interface with index 42 during LU retries | Observe a new offer and retry, A echoes during each cycle, close delivers reset | Clean logs and teardown | P2 | Namespace |
| SOAK-004/kasan-12-tcp-007 | Corner | Repeat TCP-007 with lockdep | KASAN, 12 B | Reset one connection while an update is pending | Peer observes reset, teardown completes, no remaining fixture namespaces | Clean logs and teardown | P2 | Namespace |
| SOAK-004/kcsan-4-move-007 | Corner | Repeat MOVE-007 with lockdep | KCSAN, 4 B | Hold all LU replies for [B,A]. Remove B, confirm its address is gone, release held replies, then add C | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | Clean logs and teardown | P2 | KVM |
| SOAK-004/kcsan-4-move-008 | Corner | Repeat MOVE-008 with lockdep | KCSAN, 4 B | Withhold only the first LU ACK during 0 → 1 | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | Clean logs and teardown | P2 | KVM |
| SOAK-004/kcsan-4-route-003 | Corner | Repeat ROUTE-003 with lockdep | KCSAN, 4 B | Remove and recreate candidate interface with index 42 during LU retries | Observe a new offer and retry, A echoes during each cycle, close delivers reset | Clean logs and teardown | P2 | Namespace |
| SOAK-004/kcsan-4-tcp-007 | Corner | Repeat TCP-007 with lockdep | KCSAN, 4 B | Reset one connection while an update is pending | Peer observes reset, teardown completes, no remaining fixture namespaces | Clean logs and teardown | P2 | Namespace |
| SOAK-004/kcsan-12-move-007 | Corner | Repeat MOVE-007 with lockdep | KCSAN, 12 B | Hold all LU replies for [B,A]. Remove B, confirm its address is gone, release held replies, then add C | Stay on A after late replies arrive. Move A → C on fresh offer, no switch to B | Clean logs and teardown | P2 | KVM |
| SOAK-004/kcsan-12-move-008 | Corner | Repeat MOVE-008 with lockdep | KCSAN, 12 B | Withhold only the first LU ACK during 0 → 1 | A continues to echo, a repeated offer is acknowledged, one move to 1, no duplicate cut | Clean logs and teardown | P2 | KVM |
| SOAK-004/kcsan-12-route-003 | Corner | Repeat ROUTE-003 with lockdep | KCSAN, 12 B | Remove and recreate candidate interface with index 42 during LU retries | Observe a new offer and retry, A echoes during each cycle, close delivers reset | Clean logs and teardown | P2 | Namespace |
| SOAK-004/kcsan-12-tcp-007 | Corner | Repeat TCP-007 with lockdep | KCSAN, 12 B | Reset one connection while an update is pending | Peer observes reset, teardown completes, no remaining fixture namespaces | Clean logs and teardown | P2 | Namespace |

## T12 Nix packaging

**ilnp-go** · Requires [T11](#t11-endurance-and-debug-kernels)

- [ ] **T12-T01** Package the runners. Expose explicit build targets for the same runner used manually. Keep long and privileged workloads opt-in. Export the ordered Linux patches and verify builds from the pinned source.
- [ ] **T12-T02** Check artifacts and replay. Write manifests, normalized results, per-variant logs, hashes and timing. Replay a saved short and long case. Preserve diagnostics on failure using the manual runner or --keep-failed.

For development, use the [fast target](../nix/README.md#fast-handovers)
to check two four-link traversals, retry, tentative address handling and
shared streams. Keep the six acceptance targets below. Reuse identical
Nix scenario outputs across the fast and extended suites. Keep all 34
soak cases on one clock and compare live time separately from replay.

**Exit check** — All six target commands below produce evidence for the selected revisions. Check nonzero exit on a missing required case. Ordinary flake checks must still run without KVM.

```sh
nix flake check path:. -L
```

## T13 Acceptance and follow-up

**ilnp-go and Linux** · Requires [T12](#t12-nix-packaging)

- [ ] **T13-T01** Run acceptance. Execute the target matrix on the packaged candidate and finish with all nine unchanged L11 checks. Reconcile evidence and totals across variants and layers.
- [ ] **T13-T02** Resolve regressions. Preserve the failing schedule, reduce it to a deterministic test, verify the correction and rerun adjacent boundaries and the original scenario. Link the evidence to the finding.
- The F018 reduced run is `nix build path:.#test-ilnp-late-echo --max-jobs 1 --keep-failed -L`. It releases an old-locator echo after the first ACK at both nonce sizes and saves the queue order with the usual packet captures.
- [x] **T13-T03** Record exploratory observations. Keep the optional experiments separate. Document any unavailable topology or deferred run explicitly. Close this task when dispositions are recorded for every question.

**Exit check** — Reconcile every required variant with the candidate and a run ID. Record release, endurance and debug verdicts separately. Publish unresolved limitations in the progress record.

```sh
nix build path:.#test-handover-kvm --keep-failed --no-link --print-out-paths -L
```

### T13-T03 Record exploratory observations

| Test ID | Class | Description | Initial state | Input or steps | Expected test outcome | Final state | Priority | Layer |
|---|---|---|---|---|---|---|---|---|
| EXP-001 | Exploratory | Break before make | Separate observation run | Cut A before B is ready, restore connectivity after 1 s | Record recovery time, final path or close reason | Record cleanup and kernel log | Optional | KVM |
| EXP-002 | Exploratory | Silent expiry | Separate observation run | Keep only the active path for 61 s without a new advertisement | Record active and candidate expiry separately | Record cleanup and kernel log | Optional | KVM |
| EXP-003 | Exploratory | Both peers move | Separate observation run | Give the server a second access link and change both peers' locators | Record initiator and both last agreed paths | Record cleanup and kernel log | Optional | KVM |
| EXP-004 | Exploratory | Movement during TIME_WAIT | Separate observation run | Change addresses after FIN while the original tuple is in TIME_WAIT | Record TCP state and original tuple bind result | Record cleanup and kernel log | Optional | KVM |
| EXP-005/early | Exploratory | Independent sender | Separate observation run | Deliver data before LU | Record delivery and return path against LU-007 and LU-008 | Record cleanup and kernel log | Optional | KVM |
| EXP-005/no-option | Exploratory | Independent sender | Separate observation run | No nonce on exact established tuple | Record delivery and return path against LU-007 and LU-008 | Record cleanup and kernel log | Optional | KVM |

## Target matrix

For acceptance, use the [fresh campaign](../nix/README.md#fresh-campaigns)
on a pinned candidate. Retain its run ID, journal, links and logs through
offline replay. Start a new campaign for every retry and keep the failed
attempt. L11 runs last.

For development, assign a target name to `target` and run
`nix build "path:.#$target" --out-link "result-$target" --max-jobs 1 --keep-failed -L`.
This can reuse earlier successful labs.
See the [unit](../nix/README.md#go-and-kernel-unit-tests),
[extended](../nix/README.md#extended-tests) and
[soak](../nix/README.md#endurance-and-seeded-handovers) instructions.
Keep Go-only tests available with `go test ./...` independently of guest support.

| Target | Workload | Acceptance |
|---|---|---|
| `test-ilnp-unit` | Go tables and required KUnit suites | All selected Go rows and TAP names pass with no skips |
| `test-ilnp-contract` | C socket contract and control builds | Expected errors, negotiated state and ordinary reachability agree |
| `test-handover-kvm` | Unchanged L11 on one packaged candidate | Nine checks and independent replay of all strict traces |
| `test-ilnp-extended` | All remaining P0 and P1 cases including namespace and impaired runs | Every required flow and scheduled event accounted for, clean teardown |
| `test-ilnp-soak` | SOAK-001 through SOAK-003 | 100 continuous moves, 32 schedules, 100 clean cycles within four hours |
| `test-ilnp-debug` | KASAN and KCSAN separately with lockdep | All required KUnit, stress, C handover and SOAK-004 cases pass without diagnostics |

## Final verification

Run all P0 and P1 variants on the same candidate. Require the unit,
contract, extended and unchanged KVM targets to pass. Report P2 soak
and debug results separately, including any unexecuted workload.
An incomplete required run prevents acceptance. Keep ordinary flake
checks independent of KVM. The optional experiments require recorded
observations or an explicit deferral. Corrupt bytes, cross-flow delivery
and kernel faults always warrant a finding.

Save the first failing assertion, expected and actual values, run ID
and exact reproduction command in the [progress record](linux-ilnp-testing-implementation-status.md#findings-and-regressions).
Replay offline first. Minimize the failing schedule, add a permanent
regression at the lowest reproducible layer, then rerun the original
case, adjacent cases and the complete L11 suite after a correction.
Close the campaign only after reconciling all 39 tasks, 336 variants
and six optional dispositions against the evidence.
