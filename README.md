# Lattice

Lattice is an independent knowledge fabric implementation — the first
production-quality realisation of the ECOS-F (Part 1 / Part 2) architecture:
a record-authoritative system in which canonical knowledge records
(Assertions, Relationships, Perspectives, Engrams and their contracts) are
persisted, referenced and validated under explicit governance doctrine
(fail-closed authority/visibility/governance; policy-bounded resolution
degradation). Lattice shares no build, module or deployment surface with
Chorais or Chord; its governance lineage lives in the ECOS-F history root at
`chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/` — charter:
`ECOS-F-TRANCHE-A-charter.md`; session log and DECOR:
`Tranche-A/session-log.md`, `Tranche-A/DECOR.md`; ratified architecture:
`docs/adr/` ADR-0115–0144 (canonical object schema: ADR-0140; governance
implementation form: ADR-0141; standalone/topology-agnostic fabric:
ADR-0142); platform decisions: `ECOS-F/platform-decisions/PSU-001…008`;
implementation contracts: `ECOS-F/implementation-architecture/IA-01…09`.
Work proceeds by Tranche A work packages WP-01…WP-08 under serial discipline
(TA-R4); Tranche A standing pauses (TA-R3) exclude Discovery, Understanding,
Governance Runtime, Collections, Relationships, Federation, Mesh, Placement,
Recovery and Background Processing until the assertion persistence path is
proven.

## Repository Layout (WP-01)

```text
cmd/lattice/        binary entrypoint
internal/           non-exported implementation packages
internal/record/    canonical record types (WP-04)
internal/store/     persistence provider interface (WP-05)
internal/store/fs/  filesystem provider implementation (WP-05)
internal/contract/  contract validation (WP-07)
contracts/          generated contract artefacts + provenance
docs/               implementation notes citing ECOS-F governance records
tests/              per-WP test packages (WP-07/WP-08)
```
