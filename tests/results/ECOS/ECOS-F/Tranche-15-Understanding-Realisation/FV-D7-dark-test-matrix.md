ECOS-F:15 · Foundation Validation · FV-D7
Dark Test Matrix
=============================================

Commission: AUTHORITY-ECOS-F-15-FOUNDATION-VALIDATION-COMMISSION-01
Suite:      Dark — disclosed-but-valid postures; absence handled honestly
Status:     COMPLETE · REVIEW-READY (UNCOMMITTED)
Date:       2026-12-04

Basis of verdict: `go test ./...` all packages ok (fresh run this session);
test names enumerated from source. Dark tests verify that disclosed absences
are carried as disclosed absences — never healed, fabricated or widened.

| Test | Category / milestone | Dark posture verified | Verdict |
|---|---|---|---|
| TestMB21CraftRefusesEmptyDeclaredIdentity (operator/identity_test.go) | B · M-B2-1 · F2 | Empty identity → typed ET-1 refusal | PASS |
| TestMB21CraftRefusesRetiredPlaceholder (operator/identity_test.go) | B · M-B2-1 · F2 | Retired placeholder identity refused | PASS |
| TestMB21PlaceholderSingleSourced (understandingevent/identity_test.go) | C · M-B4-1 | Placeholder single-sourced; no divergence | PASS |
| TestMB51DarkDanglingEventEmptyChain (operator/contractcompletion_test.go) | WS-B-5 · M-B5-1-F2 | Dangling event → present-but-empty disclosure (FF-4), no healing | PASS |
| TestMB53DarkDanglingEvent (operator/confidence_test.go) | E · M-B5-3 | Dangling event: confidence absence disclosed, not fabricated | PASS |
| TestMB52DarkMissingEventLineage (operator/derivedassertion_test.go) | WS-B-5 · M-B5-2 | Missing event lineage → typed refusal | PASS |
| TestMB52ConfidenceAbsenceDisclosed (operator/derivedassertion_test.go) | WS-B-5 · M-B5-2 | Candidate confidence absence disclosed | PASS |
| TestMB52EmptyCandidateCarriagePresentButEmpty (operator/derivedassertion_test.go) | WS-B-5 · M-B5-2 | Present-but-empty candidate carriage disclosed | PASS |
| TestMB53DarkSingleSource (operator/confidence_test.go) | E · M-B5-3 · D3 | Single-source confidence posture (no multi-source conflict path) | PASS |
| TestMB54DarkMissingPerspective (operator/engramlineage_test.go) | WS-B-5 · M-B5-4 | Missing perspective lineage refused | PASS |
| TestMB54DarkMissingLensLineage (operator/engramlineage_test.go) | WS-B-5 · M-B5-4 | Missing lens lineage → replay incomplete | PASS |
| TestMB54DarkMissingEventLineage (operator/engramlineage_test.go) | WS-B-5 · M-B5-4 | Missing event lineage refused | PASS |
| TestMB54DarkMissingSignalProvenance (operator/engramlineage_test.go) | WS-B-5 · M-B5-4 | Missing signal provenance refused | PASS |
| TestMB54DarkBrokenPromotionChain (behaviour/engramlineage_test.go) | WS-B-5 · M-B5-4 | Broken promotion chain → audit failure | PASS |
| TestMB25ProvenanceDarkPaths (understandingevent/provenance_test.go) | D · M-B2-5 | Event-side provenance dark paths | PASS |
| TestMB26DarkPathsOperatorSide (operator/acceptance_test.go) | WS-B-5 · acceptance | Operator-side dark-path suite | PASS |
| TestMB26DarkPathsEventSide (understandingevent/acceptance_test.go) | C · acceptance | Event-side dark-path suite | PASS |
| TestAbsenceDarkClassID / TestAbsenceDarkGeneratedType / TestAbsenceDarkSourceConstruct / TestAbsenceDarkCommandSurface (tests/absence_validation_test.go) | Foundation | Absence-guard dark corpus: declared absences hold | PASS |
| TestAbsenceCommentImmunity / TestAbsenceGuardNonVacuity / TestAbsenceStemListDiscipline (tests/absence_validation_test.go) | Foundation | Absence guard is non-vacuous and disciplined | PASS |
| TestCollectionMembershipMemberUnresolved / TestCollectionParentUnresolved / TestCollectionMergeSourceUnresolved (behaviour/behaviour_test.go) | Foundation | Unresolved-reference dark paths fail closed | PASS |
| TestTrustAssessLineageUnavailable / TestTrustAssessLineagePartial (behaviour/trust_test.go) | Foundation | Trust under partial/unavailable lineage degrades honestly | PASS |

Dark suite verdict: PASS — every disclosed posture is pinned, reproducible and
never silently healed. Two carried disclosures (FF-4 dangling posture, craft
default provenance) remain as the Authority has dispositioned them; routing
recorded in FV-D10.

> **Amendment (2026-12-04, WS-B-5 M-B5-5 Option B cutover — UNCOMMITTED).**
> The craft-default-provenance carried disclosure is resolved: the F-MB25-A
> determination (AUTHORITY-ECOS-F-15-WS-B-5-M-B5-5-DISPOSITION-01) adopted
> Option B refuse-and-require. TestMB54DarkMissingPerspective (line 25 above)
> is re-pinned — the event keeps the explicit-None posture while the engram
> craft without an explicit PerspectiveRef is now refused typed (CA-25-2);
> TestMB55CraftRefusesDefaultProvenance pins the missing-reference refusals.
> The FF-4 dangling-event disclosure remains carried to M-B5-6.

> **Amendment (2026-12-04, WS-B-5 M-B5-6 FF-4 typed-refusal implementation — UNCOMMITTED).**
> The FF-4 dangling-event posture is resolved at creation time by the M-B5-6
> disposition (AUTHORITY-ECOS-F-15-WS-B-5-M-B5-6-DISPOSITION-01): engram craft
> against an unresolvable Understanding Event reference is refused typed (ET-1);
> present-but-empty is retained only as historical replay disclosure for
> already-admitted records. Three rows re-pinned:
> - Line 19 — TestMB51DarkDanglingEventEmptyChain renamed →
>   TestMB56DarkDanglingEventRefused (operator/contractcompletion_test.go):
>   dangling event now refused typed with the dangling identity disclosed;
>   nothing persisted; re-pin id engram-b56-620.
> - Line 20 — TestMB53DarkDanglingEvent renamed →
>   TestMB56DarkDanglingEventConfidenceRefused (operator/confidence_test.go):
>   same typed refusal on the confidence carriage surface; re-pin id
>   engram-b56-720.
> - Line 26 — TestMB54DarkMissingLensLineage re-pinned: persists a real event
>   (fa-understanding-event-820) carrying no Lens Chain — present-but-empty
>   lens chain + nil confidence remain disclosed on a resolvable event; the
>   test now verifies disclosed absence, not the dangling posture.
> Disclosed refusal-precedence change: identity ownership → event resolution
> → event content → identity declaration → attribution → lineage refs.
> Placeholder identity (understandingevent.PlaceholderIdentity) skips the
> resolution check — the retired-placeholder pin (TestMB21CraftRefusesRetiredPlaceholder)
> is unchanged. CLI estates persist events programmatically (no `event`
> subcommand exists; M-B5-1-F3 CLI deferral honoured).
