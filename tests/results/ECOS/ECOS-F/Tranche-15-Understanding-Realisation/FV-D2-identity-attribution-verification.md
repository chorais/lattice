ECOS-F:15 · Foundation Validation · FV-D2
Identity & Attribution Verification Report
=============================================

Commission: AUTHORITY-ECOS-F-15-FOUNDATION-VALIDATION-COMMISSION-01
Category:   B — Identity & Attribution Verification (M-B2-1 .. M-B2-5)
Questions:  Identity stable? Attribution complete? Provider leakage absent?
            Replay attribution correct?
Status:     COMPLETE · REVIEW-READY (UNCOMMITTED)
Date:       2026-12-04

Verification posture
--------------------
The M-B2-1..M-B2-5 governed estates were re-run fresh in this session and are
all green. No new tests were required: the existing estates already cover the
commission's Category B questions, including the provider-leakage and
fabrication refusal surfaces. This report maps evidence to questions.

Estate inventory (all PASS, fresh run this session)
---------------------------------------------------
- internal/operator/identity_test.go — TestMB21EngramIdentityDeclared,
  TestMB21CraftRefusesEmptyDeclaredIdentity,
  TestMB21CraftRefusesRetiredPlaceholder.
- internal/understandingevent/identity_test.go — TestMB21EventIdentityDeclared,
  TestMB21PlaceholderSingleSourced, TestMB21EventIdentityProviderEquivalence.
- internal/operator/attribution_test.go — TestMB22EngramAttributionCaptured,
  TestMB22EngramAttributionRefusals, TestMB22AttributionContinuity.
- internal/understandingevent/attribution_test.go —
  TestMB22AttributionProviderEquivalence.
- internal/operator/enforcement_test.go — TestMB23AnonymousRefusal,
  TestMB23AmbiguousIdentityRefusal, TestMB23MissingAttributionRefusal.
- internal/understandingevent/enforcement_test.go —
  TestMB23RuntimeAnonymousRefusal, TestMB23RuntimeMissingAndBlankRefusals.
- internal/operator/provider_test.go — TestMB24ProviderProvenanceRecorded,
  TestMB24ProviderReplayCraftProvenance.
- internal/operator/engram_provenance_test.go —
  TestMB25EngramCandidateProvenance, TestMB25ProvenanceFabricationRefusals,
  TestMB25CraftDefaultProvenanceDisclosure.
- internal/understandingevent/provenance_test.go — TestMB25ProvenanceEquivalence,
  TestMB25ProvenanceDarkPaths, TestMB25ProvenanceIntegrity.
- internal/behaviour/provenance_test.go — TestMB25PromotionProvenance,
  TestMB25PromotionWithoutProvenanceRefused.
- internal/operator/engramlineage_test.go / internal/behaviour/
  engramlineage_test.go — TestMB54* chain incl.
  TestMB54FailureProviderAuthorityLeakage and
  TestMB54FailureGovernanceProvenanceLoss.

Question-by-question verdict
----------------------------
Q1 · Identity stable?
  PASS. Identity is declared, single-sourced and provider-equivalent across
  filesystem / SQLite / Postgres execution paths (MB21 provider-equivalence
  tests). ET-1 typed refusal covers empty identity, whitespace identity and
  retired placeholder identity. One-identity-one-owner is enforced at craft
  (TestMB23AmbiguousIdentityRefusal); cross-class identity reuse ≠ ambiguity,
  as dispositioned at M-B2-3.

Q2 · Attribution complete?
  PASS. RequestedBy / ExecutedBy / ReviewedBy / ApprovedBy / ProviderIdentity /
  DeterminismProfile are captured and persisted on both Event and Engram paths
  (TestMB22*), preserved through Persist → Reload → ReplayPrepare → Replay
  (TestMB25ProvenanceEquivalence, TestMB25ProvenanceIntegrity), and mandatory:
  missing or whitespace-blank attribution is refused with typed failures
  (TestMB23*), per M-B2-3-F3.

Q3 · Provider leakage absent?
  PASS (absence-proof). Provider appears exactly once, in the Provenance
  mapping only. FA-ASSERTION Provenance is a ClosedEnum
  [Declared, Inferred, Correlated, Experiential, External] — distinct from
  provider metadata (M-B2-4-F2). The negative path is pinned:
  TestMB54FailureProviderAuthorityLeakage refuses provider-as-authority, and
  TestMB54FailureGovernanceProvenanceLoss refuses governance-provenance loss.

Q4 · Replay attribution correct?
  PASS. Event attribution equals replay attribution (TestMB25ProvenanceEquivalence);
  replay invents nothing (TestMB25ProvenanceFabricationRefusals,
  TestMB54FailureFabricatedProvenance), mutates nothing
  (TestMB54FailureMutatedProvenance) and reconciles nothing silently
  (TestMB54FailureConflictingProvenance). Craft defaults fa-perspective-000 /
  fa-assertion-000 are disclosed-and-pinned (TestMB25CraftDefaultProvenanceDisclosure),
  carried to M-B5-5 — see FV-D10 findings register.

Gates supporting this verdict (fresh this session)
--------------------------------------------------
go test ./internal/operator/ ./internal/understandingevent/ ./internal/behaviour/
→ ok. go test -race on operator + behaviour → ok. registergen -verify → PASS
(empty diff).

Anonymous-path sweep
--------------------
AC-FV-3 (no anonymous execution paths) is evidenced by the refusal estates
above across Operator Runtime, Understanding Event Runtime and the CLI-adjacent
session surface (M-B2-3-D4 scope), plus TestMB23RuntimeAnonymousRefusal at the
event runtime layer. No anonymous path reaches persistence.

No attribution loss, no attribution fabrication. No new tests were written.
