# Lattice Implementation Register

**Status:** Recorded — dispositioned by the Authority on 2026-12-10. The
states below are the recorded implementation states of record. They remain
re-verifiable at any time by re-running the mechanical scan described under
Method; a state that no longer matches the code is a register defect and must
be corrected by the same authority act that introduced the change.

**Produced:** 2026-12-10, agent-recorded under authority direction.
**Scanned revision:** lattice `c071e980` (2026-12-09, "ECOS-F:15 Preserve
Lattice Realisation Validation tranche"); working tree carried uncommitted
changes to `cmd/lattice/main.go`, `cmd/lrv/main.go` and
`design-concerns/generated/*` at scan time — none affect the classification
below, but a re-run at disposition should confirm.

---

## Method

Mechanical scan of the Go implementation against the 58 concepts in the
generated concept registry (`website/lattice/generated/metadata/concept-registry.json`):

1. **Surface inventory** — every package under `internal/`, every binary under
   `cmd/`, every `*_test.go` file.
2. **Name match** — concept identifier tokens matched against package and
   command directory names.
3. **Identifier match** — case-sensitive PascalCase identifier search
   (`type Engram`, `type ConflictRecord`, `func evaluateVisibility`,
   `type MaturityEvidence`, …) across all `.go` files, to separate genuine
   domain-type realisation from incidental English-word hits in comments and
   test names.
4. **Definition check** — for concepts whose names are common English words,
   the candidate classification was checked against the concept's recorded
   definition and boundary from the concept registry, so that "the word
   appears in code" never substitutes for "the concept is realised".

Every row below cites the code paths that justify it. A row with no cited
path is `NotStarted` by construction.

## States

| State | Meaning |
| --- | --- |
| `Implemented` | The concept is realised as a dedicated package, command, or canonical type with tests. |
| `Partial` | Real machinery exists but is scoped or incomplete against the concept's recorded boundary — the note says what is present and what is not. |
| `NotStarted` | No code realisation found. Incidental word matches are recorded only where they could mislead. |

The evidence rule: a non-`NotStarted` state must cite paths that exist in this
repository. States are re-verifiable by re-running the scan; the scan is
mechanical and cheap, and should be re-run whenever `internal/` or `cmd/`
changes shape.

---

## Register

### Implemented (44)

| Concept | Evidence |
| --- | --- |
| addressing | `internal/addressing` (+ tests); resolution rendering in `cmd/lattice/address.go` |
| assertion | `internal/assertion` (187 files, 118 test files match the surface) |
| behaviour-handler-framework | `internal/behaviour`, `internal/stimulus/behaviour`, `cmd/behaviourgen` |
| canonical-contract-register | `internal/registergen`, `internal/contract` (generated `latticecontracts`), `cmd/registergen`, `contracts/register.yaml` |
| collection | `type Collection` in `internal/contract/gen/latticecontracts_gen.go`; membership + visibility enforcement tests in `internal/behaviour` |
| confidence | `internal/confidence` |
| confidence-family-registry | `internal/registryseam`, `internal/stimulus/family`, `internal/confidence` |
| conflict | `internal/lens/conflict.go` (`type ConflictRecord`), `internal/lens/synthesis.go` (`ConflictSummary`, `ConflictClassCount`) |
| context | `type DeclaredTrustContext`, `DiscoveryContextRecords` in `internal/contract/gen/latticecontracts_gen.go`; context record types in `internal/assessment`, `internal/query`, `internal/discovery` |
| determination-record | `internal/determination` |
| discovery | `internal/discovery` |
| discovery-chain | `internal/discovery` (chain stages; 207 files, 101 test files in chain surface) |
| dissonance | `type DissonanceEvidence`, `DissonanceCandidate` in `internal/contract/gen/latticecontracts_gen.go`; assessment in `internal/assessment` |
| engram | `type Engram` in `internal/journal/journal.go` + contract gen; candidate generation in `internal/generation/engram.go`; attribution/lineage in `internal/operator/attribution.go` |
| evidence | `type Evidence`, `EvidenceDecl` in `internal/descriptor/descriptor.go`; evidence-posture gates (`TestNoEvidencePostureRefusedAtBinding`, `TestDV3NoEvidencePostureDeclared`); `EvolutionEvidence`/`MaturityEvidence`/`DissonanceEvidence` contract types |
| evolution | `internal/evolution` |
| fidelity-check | `internal/fidelity`, `cmd/fidelitycheck` |
| governance-decision-execution | `type GovernanceDecision` in `internal/stimulus/behaviour/execution.go`; lineage/replay/audit tests in same package |
| governance-role | `type GovernanceRole`, `GovernanceRoleAssignment` in contract gen; `internal/operator/craft.go` (`craftGovernanceRole`, `craftGovernanceRoleAssignment`) |
| identity | `internal/identity` |
| knowledge-fabric | `internal/store` (admission, enumeration, sqlite, postgres); DOT rendering in `internal/fabric` (ALPHA-DEMO surface, built only from real store records) |
| lens | `internal/lens` |
| lens-chain-execution | `internal/lens` (stages, synthesis, conditioning; 275 files, 128 test files) |
| lifecycle-machinery | `internal/lifecycle`, `cmd/lifecycle` |
| lrv | `cmd/lrv`, `lrv/` |
| operator-estate | `internal/operator` |
| perspective | `internal/perspective` |
| perspective-execution | `internal/perspective` (working set, replay audit; 231 files, 105 test files) |
| platform-surface | `internal/platform` |
| provenance | `internal/provenance` |
| query | `internal/query` |
| reevaluation | `internal/reeval`, `cmd/reeval`, `internal/stimulus/behaviour/reevaluation.go`, `type Reeval` in contract gen |
| registry | `internal/registry`, `internal/registryseam` |
| relationship | `type Relationship`, `RelationshipAggregate` in contract gen; creation/transition tests in `internal/behaviour`; proposals in `internal/generation/result.go` |
| repository-layer | `internal/repository` |
| resolution | `type Resolution`, `ResolutionKind` in `internal/addressing/resolution.go`; interpretation conflict modes in `internal/lens` (`TestRATC2G8ConflictResolutionModes`) — both recorded surfaces |
| stimulus-surface | `internal/stimulus` |
| structural-absence | `internal/absence`, `cmd/absencecheck` |
| topology | `internal/topology` |
| understanding | `internal/understanding`, `cmd/understanding` |
| understanding-artefact | `internal/understanding` (artefact surfaces; 211 files, 92 test files) |
| understanding-event | `internal/understandingevent` |
| understanding-generation | `internal/generation` (perspective → result → proposal → candidate → engram acceptance tests) |
| visibility | `evaluateVisibility` in `internal/determination/determination.go` and `internal/evolution/foundation.go`; access tests in `internal/behaviour/visibility_test.go`, `internal/addressing` |

### Partial (7)

| Concept | Present | Missing / scoped |
| --- | --- | --- |
| fact-status | Acceptance ladder (`Supposed` … `Authorised` … `Incontrovertible`) carried in `internal/contract/gen/latticecontracts_gen.go:1052,1076` and the `Assertion` contract | Runtime evaluation *proposing* status changes (never assigning) not separately verified by this scan |
| knowledge | Realised indirectly: `KnowledgeCreationRefused` gates across `internal/perspective`, `internal/lens`; `WithInputKnowledge` in `internal/understandingevent`; knowledge scheme resolution in `internal/registryseam` | No independent Knowledge object — consistent with the recorded boundary ("Knowledge may exist as a single Assertion") |
| maturity | `MaturityEvidence`, `MaturityNomination` in `internal/stimulus/behaviour/maturity.go`; assessment in `internal/assessment` | Governance-configured automatic grading not implemented (recorded boundary says the same) |
| memory | Runtime ledgers: `MemoryCandidateLedger`, `MemoryDecisionLedger`, `MemoryExecutionLedger`, `MemoryReplayLedger` in `internal/stimulus/behaviour/`; persistent storage in `internal/store` (sqlite, postgres) | No unified Memory object spanning the recorded Runtime/Storage distinction |
| observation | Specific record classes: `DriftObservationRecords`, `AnalyticsObservationRecords`, `AggregateObservationRecords` (contract gen), `FailurePathObservation` (`internal/understanding/evidence.go`) | No general observation pipeline from content (the concept's recorded input path) |
| signal | `type Signal` in `internal/assessment/outcome.go`; signal-handler candidates across `internal/stimulus/behaviour`; `machineSignalKeys` in `internal/behaviour/machine.go` | No generic canonical Signal object — recorded boundary notes Understanding Signals are descriptive outputs only |
| trust | Layer-A authority-claim admission gate in `internal/authoritytrust` (+ tests) | Federated trust realisation (WS-S Trust Fabric) not implemented; ISR-1..ISR-5 PRESERVED · ROUTED · NOT REALISED (WS-S, ECOS-F:18). The Layer-A gate is an admission check — it is not federation trust realisation |

### NotStarted (7)

| Concept | Scan finding | Note |
| --- | --- | --- |
| belief | 14 incidental refs (mostly "strength of belief" wording in `internal/confidence`) | No independent realisation; canonical Confidence records belief strength, per the recorded boundary |
| cluster | 0 identifier refs | Graph/visual grouping motif only, per the recorded boundary |
| consensus | 5 incidental refs in `internal/confidence` | Recorded boundary states no implemented consensus engine exists |
| content | ~500 refs, all "content-free denial" semantics (`TestVisibilityDeniedContentFree` etc.) | No content-ingestion surface; the recorded boundary itself says ontology description ≠ implemented ingestion |
| information | 1 incidental ref | Broadest ontology category; no code realisation |
| narrative | 3 incidental refs | No canonical definition found in the registry; no code |
| tension | 0 refs | Draft umbrella working position (TEN R2 reopened); children (conflict, dissonance) are implemented — see above |

**Totals:** 58 concepts — 44 Implemented · 7 Partial · 7 NotStarted.

---

## Relationship to the LRV capability-coverage matrix

The generated `capability-coverage.json` (LRV-CEM-all / LRV-S12-CV-all,
37 capabilities, CANDIDATE pending Authority disposition) measures capability
coverage with evidence chains; this register measures whether named concepts
exist in code. They agree in shape (both find the same implemented core and
the same unbuilt edges) but they are different claims and must not be merged.
Cross-linking at generation time is the right relationship: a concept page may
reference its LRV capability row, but the two dispositions stay independent.

## Pipeline amendments

1. **docs-discover** — amended 2026-12-10: implementation-surface discovery
   added as a discovery phase (Phase 8), producing
   `discovered-implementation-surfaces.json`, with the evidence disciplines
   recorded in this register carried into the skill. Discovery emits
   candidate states only; this register, once dispositioned, remains the
   recorded source.
2. **docs-graph** — amended 2026-12-10: `implements` relationships may
   connect Concept nodes to code-surface nodes carried as Reference nodes,
   and Concept nodes may carry an optional `implementation` field
   (state + evidence references) sourced from this register. The field is
   additive to the content-graph contract's minimum metadata; no contract
   change required.
3. **docs-generate** (follow-up, when wiring renders) — render an
   implementation badge/section on concept pages, distinct from the authority
   status badge; add `implementation` to `page-metadata.schema.json`; add a
   summary/filter to the concepts index, including the NotStarted list as an
   honest roadmap view.

Until amendment (3) lands, this file is the only user-facing carrier of
implementation state; the scan method section above is the re-verification
procedure.

---

## Amendment 2026-12-10: LRV2 operational validation as a distinct dimension

The Tranche-16 LRV2 workstream (ECOS-F:16, "Proof Of Operational Utility")
completed on 2026-12-10 and introduced a **second, distinct dimension** of
implementation standing: operational validation of the realised machinery
under non-clean-room conditions. This amendment records that dimension; it
does **not** change any code-scan state above, because the scan measures
whether named concepts exist in code, and LRV2 did not add or remove code
surfaces measured by it.

What LRV2 evidenced (all executor evidence CANDIDATE; the Authority
dispositions ACCEPTED the six OUV domains):

- **Operational capability against the design corpus**: six domains
  (OUV-1 persistence, OUV-2 evolution, OUV-3 real provider behaviour,
  OUV-4 cross-service governed exchange, OUV-5 operational recovery,
  OUV-6 governed runtime behaviour) executed end to end against a
  long-lived estate with live providers. Evidence root:
  `tests/results/ECOS/ECOS-F/Tranche-16-Operationalisation-Validation/`
  (`RESULTS-NOTE.md` is the run-batch summary).
- **Lens influence realised**: same corpus / same perspective / different
  declared lens produces different understanding, replayably (RL-1, RL-2,
  RL-3, LENS-VALIDATION-02; canonical lens corpus CAN-L1..L5, descriptor
  families `EX-LLV1-CITY-*` .. `EX-LLV5-CLIMATE-*`). The register's
  code-scan already recorded `lens`, `lens-chain-execution` as Implemented;
  LRV2 adds the operational-realisation dimension, not a new state.
- **Multi-perspective conditioning realised**: MPV-01 recorded the honest
  negative ("not currently realised"); MPV-RL-1 closed it (perspective-set
  carriage, conflict strategies with Visibility as default-of-record,
  attribution disclosure, replay with 0 divergences; descriptors
  `EX-MPV-*`). `perspective` / `perspective-execution` remain Implemented
  by the scan; the closure adds the operational dimension.

Authority records: `AUTHORITY-ECOS-F-16-LRV2-ASSESSMENT-01-DISPOSITION-02.md`
(final determination: LRV2 COMPLETE, ACCEPTED, CLOSED), the per-OUV
dispositions, `AUTHORITY-ECOS-F-16-LRV2-LENS-REALISATION-0{1..3}-DISPOSITION-*`,
`AUTHORITY-ECOS-F-16-LRV2-LENS-VALIDATION-02-DISPOSITION-01.md`, and
`AUTHORITY-ECOS-F-16-MPV-{01,RL-1}-DISPOSITION-01.md` in the governance
history (chorais repository).

Standing rule confirmed: the code-scan table above and this operational
dimension are independent claims and must not be merged in generation. A
concept page may show both, labelled: implementation state (from the scan,
above) and operational validation (from LRV2 evidence, cited to the
Tranche-16 evidence root and the Authority dispositions).

---

## Amendment 2026-12-12: trust reclassified Implemented → Partial under AD-DP-2

Authority direction AD-DP-2 of
`AUTHORITY-ECOS-F-17-WS-G-DOCUMENTATION-PRESERVATION-01-DISPOSITION-01`
determines that the Layer-A admission gate is not federated trust
realisation: **Layer-A Admission Gate ≠ Federated Trust Realisation**.

The `trust` concept row above is therefore reclassified from `Implemented`
to `Partial`. What is present is the Layer-A authority-claim admission gate
(`internal/authoritytrust`, with tests); what is not realised is federated
trust (the WS-S Trust Fabric). The Iceberg security requirements ISR-1..ISR-5
remain PRESERVED · ROUTED · NOT REALISED, owned by WS-S (ECOS-F:18).

No code change accompanies this amendment; it corrects the recorded
classification of existing code, which the mechanical scan confirms remains
verifiable. No documentation may describe federation trust as realised; the
WS-S Trust Fabric remains unimplemented.

---

## Amendment 2026-12-12: Exchange Plane realisation recorded under AD-DP-4

Authority direction AD-DP-4 of
`AUTHORITY-ECOS-F-17-WS-G-DOCUMENTATION-PRESERVATION-01-DISPOSITION-01`
authorises a narrow register reconciliation recording the accepted
operational realisation of the governed Exchange Plane.

- **Capability:** governed cross-service exchange (OUV-4, ECOS-F:16 LRV2) —
  manifest-based, agreement-scoped, governance-evaluated transfer of
  knowledge with provenance extended, never replaced.
- **Evidence:** `internal/exchange`, `cmd/lattice-exchange`,
  `sdk/exchange.go`; Tranche-16 OUV-4 evidence root
  `tests/results/ECOS/ECOS-F/Tranche-16-Operationalisation-Validation/`.
- **Doctrine posture:** Governed Exchange REALISED; Federation NOT IMPLIED;
  Mesh NOT IMPLIED (AD-DP-3). The Exchange Plane is not an outward service
  surface: no discovery, no remote calls, no mesh.

Classification note: the keyed register above covers exactly the 58 concepts
of the generated concept registry, and no exchange concept exists in that
registry. The Exchange Plane is therefore recorded as a capability-realisation
amendment to this register rather than as a concept row; adding a row would
break the register's exact-coverage contract with the concept inventory and
the generation pipeline's cross-checks. This amendment changes no totals.

Register verification passes (`go run ./cmd/registergen -verify`).
