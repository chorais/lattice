ECOS-F:15 · Foundation Validation · FV-D8
Failure Test Matrix
=============================================

Commission: AUTHORITY-ECOS-F-15-FOUNDATION-VALIDATION-COMMISSION-01
Suite:      Failure — honest refusal; typed failures; no silent repair
Status:     COMPLETE · REVIEW-READY (UNCOMMITTED)
Date:       2026-12-04

Basis of verdict: `go test ./...` all packages ok (fresh run this session);
test names enumerated from source. Failure tests verify that invalid input,
corruption, fabrication and boundary violations are refused with typed,
attributable failures.

| Test | Category / milestone | Failure behaviour verified | Verdict |
|---|---|---|---|
| TestMB23AnonymousRefusal (operator/enforcement_test.go) | B · M-B2-3 | Anonymous execution refused (operator surface) — AC-FV-3 | PASS |
| TestMB23RuntimeAnonymousRefusal (understandingevent/enforcement_test.go) | B/C · M-B2-3 | Anonymous execution refused (event runtime) — AC-FV-3 | PASS |
| TestMB23AmbiguousIdentityRefusal (operator/enforcement_test.go) | B · M-B2-3 | Competing ownership refused (one identity, one owner) — AC-FV-2 posture | PASS |
| TestMB23MissingAttributionRefusal (operator/enforcement_test.go) | B · M-B2-3 | Missing attribution refused with typed failures | PASS |
| TestMB23RuntimeMissingAndBlankRefusals (understandingevent/enforcement_test.go) | B · M-B2-3-F3 | Missing / whitespace-only principals treated as missing attribution | PASS |
| TestMB22EngramAttributionRefusals (operator/attribution_test.go) | B · M-B2-2 | Invalid attribution refused | PASS |
| TestMB25ProvenanceFabricationRefusals (operator/engram_provenance_test.go) | B · M-B2-5 · PI-1 | Invented attribution refused — AC-FV-4 | PASS |
| TestMB55CraftRefusesDefaultProvenance (operator/engram_provenance_test.go) | WS-B-5 · M-B5-5 · F-MB25-A · CA-25-1..3 | Craft without explicit PerspectiveRef/KnowledgeRef refused typed; the retired corpus placeholders fa-perspective-000 / fa-assertion-000 are disclosed in the refusal, never substituted (amends the pre-determination disclosure row) | PASS |
| TestMB25PromotionWithoutProvenanceRefused (behaviour/provenance_test.go) | B · M-B2-5 · PI-4/E4 | Promotion without provenance blocked | PASS |
| TestMB54FailureFabricatedProvenance (operator/engramlineage_test.go) | WS-B-5 · M-B5-4 · PI-E1 | Fabricated provenance refused | PASS |
| TestMB54FailureConflictingProvenance (operator/engramlineage_test.go) | WS-B-5 · M-B5-4 | Conflicting provenance: conflict disclosed, no silent reconciliation | PASS |
| TestMB54FailureMutatedProvenance (operator/engramlineage_test.go) | WS-B-5 · M-B5-4 · PI-4/E3 | Mutated provenance refused | PASS |
| TestMB54FailureProviderAuthorityLeakage (operator/engramlineage_test.go) | WS-B-5 · M-B5-4 · PI-5 | Provider-as-authority refused — AC-B2-7 | PASS |
| TestMB54FailureGovernanceProvenanceLoss (operator/engramlineage_test.go) | WS-B-5 · M-B5-4 · PI-E6 | Governance provenance loss refused | PASS |
| TestMB52FailureFabricationRefusals / TestMB52FailureNonMappingCandidate (operator/derivedassertion_test.go) | WS-B-5 · M-B5-2-F2 | Structural incompleteness treated as fabrication attempt; refused | PASS |
| TestMB52PromotionWithoutCandidateRefused (behaviour/derivedassertion_test.go) | WS-B-5 · M-B5-2 | Promotion without candidate refused | PASS |
| TestMB52CandidateNeverSelfPromotes (behaviour/derivedassertion_test.go) | WS-B-5 · M-B5-2 | Governance-required promotion boundary preserved | PASS |
| TestMB52NoIdentityClassExpansion (behaviour/derivedassertion_test.go) | WS-B-5 · M-B5-2-8 | No FA-DERIVED-ASSERTION class exists (absence-proof) | PASS |
| TestMB53ConfidenceNeverDecides (behaviour/confidence_test.go) | E · D13 · M-B5-3 | Confidence as governance input refused — AC-FV-5 posture | PASS |
| TestMB45ReconstructRefusals (understandingevent/replay_test.go) | D · M-B4-5 | Reconstruction without recorded state refused (no replay fabrication) | PASS |
| TestMB46CutoverPlaceholderRefusalSweep / TestMB46ExclusiveRealEventOperation / TestMB46NoPlaceholderEmissionFromRealPath (understandingevent/cutover_test.go) | C · M-B4-6 | Placeholder execution path eliminated — AC-FV-6 | PASS |
| TestRATB45PostCompletionMutationRefused (understandingevent/completion_test.go) | C · M-B4-5 · PI-4 | Post-completion mutation refused | PASS |
| TestEnvelopeDecodeTypedRefusals (understandingevent/event_test.go) | C | Malformed envelopes → typed refusals | PASS |
| TestUpdateBindinglessFamiliesRefused (operator/session_test.go) | A · UPS-9 | Engram Supersedes / bindingless mutation refused | PASS |
| TestNegativeFixturesRejected (tests/contracts_test.go) | A | All negative fixtures rejected by validator | PASS |
| TestFidelityOrphanFindingFailClosed / TestFidelityWalkIntegrityRejectsNonConformantRecord (tests/fidelity_validation_test.go) | D | Lineage corruption fails closed — RAT-B5-F1 posture | PASS |
| TestSeamFailClosedNoSilentFallback (tests/registry_seam_validation_test.go) | Foundation | Registry seam never silently falls back | PASS |
| TestTrustInheritFailClosed / TestLayerARefusalFailClosed (behaviour/trust_test.go · tests/trust_layer_test.go) | Foundation | Trust/admission fail closed | PASS |
| TestGateNotYAML / TestGateNotEnvelope / TestGateLayer1Conformance / TestGateUnknownAction / TestGateClassWithoutBehaviour (behaviour/behaviour_test.go) | Foundation | Behaviour gate typed refusals | PASS |
| TestMachineTransitionGovernanceBound / TestCollectionLifecycleGovernance / TestLadderPromoteMissingReason / TestLadderDemoteForbiddenClass (behaviour/behaviour_test.go) | Foundation | Governance-bound transitions and ladder discipline | PASS |

Failure suite verdict: PASS — refusal surfaces are typed, attributable and
auditable; no silent repair path exists anywhere in the corpus.

> **Amendment (2026-12-04, WS-B-5 M-B5-5 Option B cutover — UNCOMMITTED).**
> The F-MB25-A determination (AUTHORITY-ECOS-F-15-WS-B-5-M-B5-5-DISPOSITION-01)
> adopted Option B refuse-and-require: the row above for
> TestMB25CraftDefaultProvenanceDisclosure (default disclosed-and-pinned) is
> superseded by the TestMB55CraftRefusesDefaultProvenance refusal row — the
> craft default posture is resolved, F-MB25-A is CLOSED. CLI surface pins:
> TestLifecycleDarkCorpus (cmd/lattice/lifecycle_test.go) now refuses engram
> create without --perspective / --knowledge with the retired placeholder
> disclosed. Tombstone: CraftTombstone enforcement + retirement carriage pins
> (cutover_test.go) — CA-25-1/CA-25-4.

> **Amendment (2026-12-04, WS-B-5 M-B5-6 FF-4 typed-refusal implementation — UNCOMMITTED).**
> The FF-4 disposition (AUTHORITY-ECOS-F-15-WS-B-5-M-B5-6-DISPOSITION-01)
> adds a creation-time typed refusal surface: engram craft against an
> unresolvable Understanding Event reference refuses ET-1 (see FV-D7 amendment
> for the re-pinned dark rows). Failure-suite impact disclosed:
> - No failure behaviour changed — every refusal row above re-verified green
>   after the precedence change (identity ownership → event resolution →
>   event content → identity declaration → attribution → lineage refs).
> - Rows whose fixtures previously relied on dangling event identities were
>   re-pinned onto persisted real events with identical refusal behaviour:
>   TestMB25ProvenanceFabricationRefusals (fabrication table repointed to a
>   single persisted event fa-understanding-event-421; M-B5-5 row persists
>   fa-understanding-event-423), TestMB22EngramAttributionRefusals (ue-attr-002),
>   TestMB23 rows (ue-enf-001/002/004/005 persisted; ue-enf-003 rival still
>   refused at the earlier identity-ownership check), TestMB46 cutover rows
>   (persistCutoverEvent helper).
> - CLI estates persist events programmatically via persistEstateEvent
>   (cmd/lattice/lifecycle_test.go) — no `event` subcommand exists
>   (M-B5-1-F3 CLI deferral honoured); TestLifecycleDarkCorpus refusal rows
>   unchanged in behaviour, now exercising resolution before the missing-flag
>   refusals.
