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

### Implemented (45)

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
| trust | `internal/authoritytrust` |
| understanding | `internal/understanding`, `cmd/understanding` |
| understanding-artefact | `internal/understanding` (artefact surfaces; 211 files, 92 test files) |
| understanding-event | `internal/understandingevent` |
| understanding-generation | `internal/generation` (perspective → result → proposal → candidate → engram acceptance tests) |
| visibility | `evaluateVisibility` in `internal/determination/determination.go` and `internal/evolution/foundation.go`; access tests in `internal/behaviour/visibility_test.go`, `internal/addressing` |

### Partial (6)

| Concept | Present | Missing / scoped |
| --- | --- | --- |
| fact-status | Acceptance ladder (`Supposed` … `Authorised` … `Incontrovertible`) carried in `internal/contract/gen/latticecontracts_gen.go:1052,1076` and the `Assertion` contract | Runtime evaluation *proposing* status changes (never assigning) not separately verified by this scan |
| knowledge | Realised indirectly: `KnowledgeCreationRefused` gates across `internal/perspective`, `internal/lens`; `WithInputKnowledge` in `internal/understandingevent`; knowledge scheme resolution in `internal/registryseam` | No independent Knowledge object — consistent with the recorded boundary ("Knowledge may exist as a single Assertion") |
| maturity | `MaturityEvidence`, `MaturityNomination` in `internal/stimulus/behaviour/maturity.go`; assessment in `internal/assessment` | Governance-configured automatic grading not implemented (recorded boundary says the same) |
| memory | Runtime ledgers: `MemoryCandidateLedger`, `MemoryDecisionLedger`, `MemoryExecutionLedger`, `MemoryReplayLedger` in `internal/stimulus/behaviour/`; persistent storage in `internal/store` (sqlite, postgres) | No unified Memory object spanning the recorded Runtime/Storage distinction |
| observation | Specific record classes: `DriftObservationRecords`, `AnalyticsObservationRecords`, `AggregateObservationRecords` (contract gen), `FailurePathObservation` (`internal/understanding/evidence.go`) | No general observation pipeline from content (the concept's recorded input path) |
| signal | `type Signal` in `internal/assessment/outcome.go`; signal-handler candidates across `internal/stimulus/behaviour`; `machineSignalKeys` in `internal/behaviour/machine.go` | No generic canonical Signal object — recorded boundary notes Understanding Signals are descriptive outputs only |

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

**Totals:** 58 concepts — 45 Implemented · 6 Partial · 7 NotStarted.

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
