# Documentation

- [go-ilnp-development.md](go-ilnp-development.md) — engineering plan: standards,
  phases A–D, build workflow, upstream sequence.
- [linux-ilnp-port.md](linux-ilnp-port.md) — Linux 4.9.52 prototype review,
  proposed v7.4 changes and validation plan.
- [Linux implementation plan](linux-ilnp-implementation-plan.md) — tasks,
  dependencies and acceptance tests for the v7.4 port.
- [Linux implementation status](linux-ilnp-implementation-status.md) — progress,
  build revisions, blockers and test evidence.
- [ilnp-handover-test.md](ilnp-handover-test.md) — Phase D test design for
  one TCP connection across four links, using Nix VMs.
- [ILNPv6 testing design](linux-ilnp-testing-design.md) — table-driven kernel,
  Go and socket tests, mobility scenarios, evidence and endurance runs.
- [Testing implementation plan](linux-ilnp-testing-implementation-plan.md) —
  phases, prerequisites, individual test inputs and expected outcomes.
- [Testing implementation status](linux-ilnp-testing-implementation-status.md) —
  task progress, variant results, findings and verification evidence.
- [RFC conflict: ILNP records in AAAA replies](ilnp-dns-additional-section-conflict.md) —
  RFC 6740 §8 against RFC 6742 §1.2, options, recommendation and a draft
  note to the authors.
- [ILNP records in Docker's embedded DNS](docker-ilnp-dns-design.md) — analysis of
  what Docker does today, design of a per-network option that publishes NID
  and L64 records, test tables and the Nix check.
- [Docker ILNP DNS implementation plan](docker-ilnp-dns-implementation-plan.md) —
  nine phases and 23 tasks, from the moby branch to the Nix end-to-end
  check, with exit checks and commands.
- [Docker ILNP DNS implementation status](docker-ilnp-dns-implementation-status.md) —
  task progress, the 67 cases with their verdicts, decisions, findings
  and evidence.
- [rfc/](rfc/README.md) — all nine ILNP RFCs in searchable plain text.
