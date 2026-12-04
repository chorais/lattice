ECOS-F:15 · WS-B-2 · M-B2-6 Milestone Receipt
Identity & Attribution Acceptance
=============================================

Milestone: M-B2-6 Identity & Attribution Acceptance
Workstream: WS-B-2 Identity & Attribution Realisation
Parent act: AUTHORITY-ECOS-F-15-WS-B-2-COMMISSION-01
             (+ ADDENDUM-01, ADDENDUM-03, ADDENDUM-04, ADDENDUM-05)
Status: COMPLETE · REVIEW-READY

Milestone posture
-----------------
ADDENDUM-05 §1: this milestone introduces NO new implementation
capability. It proves that M-B2-1 (Identity Infrastructure) · M-B2-2
(Attribution Capture) · M-B2-3 (Runtime Enforcement) · M-B2-4
(Provider Integration) · M-B2-5 (Replay Attribution) operate together
as a single coherent runtime capability. Three integration estates,
no production code change, no register or contract change.

The single question (ADDENDUM-05 §12): can every Understanding
artefact explain who created it, who executed it, who approved it,
and how it came to exist? — Demonstrably YES, through persisted and
replayable evidence.

Acceptance Deliverables
-----------------------
WS-B-2-M6-D1 Identity Traceability Report ....... COMPLETE
   Understanding Event identity declared (DP-ID-A), persisted,
   resolved and replayed with byte-identical stability across the
   full chain (TestMB26E2ENominalUnderstandingTrace); Engram
   Candidate identity declared at craft and stable in the stored
   document (TestMB26E2ECandidateAndEngramTraces); identity remains
   immutable — reassignment refused typed (RAT-B2-F-4).

WS-B-2-M6-D2 Attribution Coverage Report ........ COMPLETE
   All six DP-ID-E fields carried end-to-end: the four roles
   (RequestedBy · ExecutedBy · ReviewedBy · ApprovedBy) persist on
   the event, survive replay, and are rendered on the candidate;
   ProviderIdentity and DeterminismProfile persist on the event and
   the candidate as provenance-only carriage. No anonymous, no
   ambiguous and no incomplete attribution path reaches persistence
   on any surface.

WS-B-2-M6-D3 Replay Attribution Validation ...... COMPLETE
   Replay attribution equals event attribution (DeepEqual); replay
   provenance (attribution · lens chain · flow types · provider ·
   determinism · signal source · confidence carriage) recovered from
   the persisted record alone; the deterministic context
   reconstructs with verified contiguous stage ordering. Replay
   invents nothing, drops nothing, mutates nothing.

WS-B-2-M6-D4 Provider Provenance Validation ..... COMPLETE
   Provider identity and determinism profile survive
   Persist → Resolve → ReplayLoad without drift (per certified
   provider posture from M-B2-4, re-verified in the E2E chain); they
   appear only in their own provenance surfaces and never in
   Authority (absence-proof scans, event and operator halves).

WS-B-2-M6-D5 Identity & Attribution Audit Report  COMPLETE
   This receipt, with the ADDENDUM-05 §4 verification checklist
   verified item-by-item below.

WS-B-2-M6-D6 Workstream Closure Assessment ...... COMPLETE
   All five milestones accepted; all acceptance tests pass; the
   workstream acceptance criteria AC-B2-1..AC-B2-8 are satisfied
   (assessment below). WS-B-2 is REVIEW-READY for Authority
   acceptance.

Acceptance Tests
----------------
Golden paths
RAT-B2-E2E-1  Nominal Understanding Trace ... PASS
   TestMB26E2ENominalUnderstandingTrace (event half):
   Invocation → Event → Replay. One completed event with declared
   identity, full DP-ID-E attribution, driving perspective, lens
   chain, provider and determinism provenance carried through
   construction → Complete() (RS-12) → Persist → Resolve →
   ReplayLoad → ReplayPrepare → Reconstruct. Identity preserved ·
   attribution preserved · provenance preserved · confidence
   carriage preserved (Present remains Present) · deterministic
   context complete.

RAT-B2-E2E-2  Candidate Trace ............... PASS
   TestMB26E2ECandidateAndEngramTraces (operator half):
   Event → Candidate → Replay. A real persisted event bound into a
   crafted candidate; lineage (FA-UNDERSTANDING-EVENT class +
   identifier), identity and the four DP-ID-E roles preserved; the
   replay leg resolves and replays the producing event with
   identity and attribution intact — the chain is replay-anchored,
   not reconstruction-dependent.

RAT-B2-E2E-3  Engram Trace .................. PASS
   Same test: Event → Candidate → Engram Candidate. Identity
   (engram-acc-540), provenance (Provider Identity · Determinism
   Profile provenance-only) and confidence lineage (0.88) all
   preserved in the stored document.

RAT-B2-E2E-4  Promotion Trace ............... PASS
   TestMB26E2EPromotionTrace (behaviour half). Promotion Request:
   actor + reason + target rung recorded in the FS-PROMOTION-LAWFUL
   outcome detail. Promotion Decision: reserved to governance — the
   runtime proposes (LADDER-PROMOTION, Governance = true, Subject =
   record identity) and never decides (NG-7). Authority: the
   system-process promotion path is refused (FS-PROMOTION-AUTHORITY
   violation) with no governance proposal emitted — the authority
   boundary is enforced, not assumed. Lineage: "Evidenced →
   Authorised" reconstructable from persisted evaluation records
   alone (PI-7).

Dark paths
RAT-B2-D-1  Identity missing ................ PASS
   Event side: construction without identity and event creation
   with an empty identity refused typed (TestMB26DarkPathsEventSide).
   Operator side: craft without a declared identity refused
   (TestMB26DarkPathsOperatorSide).

RAT-B2-D-2  Attribution missing ............. PASS
   Event side: construction without attribution refused typed.

RAT-B2-D-3  Provider missing ................ PASS
   Event side: construction without provider carriage refused typed.
   Operator side: craft with roles but no provider provenance
   refused ET-1, failure explicit.

RAT-B2-D-4  Replay provenance incomplete .... PASS
   M-B2-5 estate (re-verified): fabricated attribution set refused
   at ReplayPrepare (RAT-B2-5F-5); unknown identity and retired
   placeholder refused at ReplayLoad (RAT-B2-5F-4); construction
   floor refuses provider-less and determinism-less events
   (RAT-B2-5D-3/4) so an unprovenanced record can never reach
   replay.

Failure tests
RAT-B2-F-1  Replay after corruption ......... PASS
   TestMB26FailureEventSide: a corrupted lens stage (non-contiguous
   position) is accepted at preparation and aborts reconstruction
   typed (ET-1) — failure explicit, no silent replay, no fabricated
   value.

RAT-B2-F-2  Provider authority leakage ...... PASS
   TestMB26FailureOperatorSide: the Authority surface of the stored
   candidate document is scanned for absence — provider identity
   never lands in Authority. The replay provenance struct carries no
   authority field by construction (TestMB25ProvenanceIntegrity).

RAT-B2-F-3  Attribution mutation attempt .... PASS
   TestMB26FailureEventSide: post-completion WithAttribution refused
   typed (PI-4). Corrections occur through new events, never
   mutation.

RAT-B2-F-4  Identity reassignment attempt ... PASS
   TestMB26FailureOperatorSide: crafting with an already-owned
   identity is refused typed (ET-1, "already owned") — one identity,
   one owner (M-B2-3).

Verification Checklist (ADDENDUM-05 §4) — all verified
------------------------------------------------------
Identity
[x] Understanding Event identity exists ......... DP-ID-A declared; TestMB26E2E-1
[x] Engram Candidate identity exists ............ declared at craft; TestMB26E2E-3
[x] Identity survives persistence ............... Resolve round-trip
[x] Identity survives replay .................... ReplayLoad EventID stability
[x] Identity remains immutable .................. RAT-B2-F-4 reassignment refusal

Attribution
[x] RequestedBy carried end-to-end .............. event → replay → candidate
[x] ExecutedBy carried end-to-end ............... event → replay → candidate
[x] ReviewedBy carried end-to-end ............... event → replay → candidate
[x] ApprovedBy carried end-to-end ............... event → replay → candidate
[x] ProviderIdentity carried end-to-end ......... event → replay → candidate (provenance)
[x] DeterminismProfile carried end-to-end ....... event → replay → candidate (provenance)

Runtime Enforcement
[x] Anonymous execution impossible .............. M-B2-3 estate, re-verified D-1/D-2
[x] Ambiguous identity impossible ............... M-B2-3 estate, re-verified F-4
[x] Missing attribution impossible .............. construction floor + craft refusal
[x] Typed refusals emitted ...................... all refusals ET-1 (store.IsET1 asserted)

Provenance
[x] Perspective provenance preserved ............ E2E-1 (driving perspective, contributors)
[x] Lens provenance preserved ................... E2E-1 (chain · ordering · versions · flow types)
[x] Event provenance preserved .................. E2E-1 (full record round-trip)
[x] Provider provenance preserved ............... E2E-2/E2E-3 (provenance-only, both surfaces)
[x] Governance provenance preserved ............. E2E-4 (actor · reason · proposal · handoff)

Replay
[x] Replay attribution complete ................. event attribution = replay attribution
[x] Replay identity complete .................... EventID stable across the chain
[x] Replay provenance complete .................. ReplayProvenanceOf full carriage
[x] Replay deterministic context complete ....... Reconstruct contiguous-order lens chain

Promotion Boundary
[x] Promotion provenance reconstructable ........ E2E-4 (persisted evaluation records alone)
[x] Promotion authority traceable ................ E2E-4 (governance-reviewer lawful; system-process refused)
[x] Promotion lineage complete ................... E2E-4 (subject identity + rung transition)
[x] Governance handoff traceable ................. E2E-4 (LADDER-PROMOTION, Governance = true, runtime never decides)

Workstream Acceptance Criteria (ADDENDUM-05 §9)
-----------------------------------------------
AC-B2-1 No anonymous execution path exists ........ SATISFIED
   M-B2-3 enforcement surfaces (operator · event runtime · CLI) +
   re-verified dark paths D-1/D-2.
AC-B2-2 No ambiguous ownership path exists ........ SATISFIED
   M-B2-3 competing-ownership refusal, re-verified F-4.
AC-B2-3 Provider provenance is replayable ......... SATISFIED
   M-B2-4 ReplayLoad equivalence, re-verified in the E2E chain.
AC-B2-4 Determinism provenance is replayable ...... SATISFIED
   Same estate, re-verified in the E2E chain.
AC-B2-5 Promotion provenance is reconstructable ... SATISFIED
   RAT-B2-5C + E2E-4 (actor · reason · transition · subject from
   persisted records alone).
AC-B2-6 Identity and attribution survive replay ... SATISFIED
   E2E-1/E2E-2 (DeepEqual attribution, stable identity).
AC-B2-7 Provider identity never becomes authority . SATISFIED
   Absence-proof scans on the event envelope, the candidate
   document and the replay provenance struct (F-2 · 5F-7 · 5F-8).
AC-B2-8 All DG-08 obligations are satisfied ....... SATISFIED
   DP-ID-A (identity by declaration, precedence preserved) ·
   DP-ID-C (provider provenance-only) · DP-ID-E (full attribution
   set, all-or-nothing carriage) realised and verified end-to-end.

Gates
-----
go vet (understandingevent · operator · behaviour) ......... PASS
go test -race (understandingevent · operator · behaviour) .. PASS
go test ./ ................................................. PASS — 38 packages ALL GREEN
registergen -verify ........................................ PASS (empty diff)
   No register, contract or digest change: M-B2-6 adds verification
   only — no field, class, record type, algorithm or capability.

Evidence (file references)
--------------------------
internal/understandingevent/acceptance_test.go
   (TestMB26E2ENominalUnderstandingTrace — RAT-B2-E2E-1;
   TestMB26DarkPathsEventSide — RAT-B2-D-1/2/3;
   TestMB26FailureEventSide — RAT-B2-F-1/F-3)
internal/operator/acceptance_test.go
   (TestMB26E2ECandidateAndEngramTraces — RAT-B2-E2E-2/E2E-3;
   TestMB26DarkPathsOperatorSide — RAT-B2-D-1/D-3;
   TestMB26FailureOperatorSide — RAT-B2-F-2/F-4)
internal/behaviour/acceptance_test.go
   (TestMB26E2EPromotionTrace — RAT-B2-E2E-4)
internal/understandingevent/provenance_test.go
internal/operator/engram_provenance_test.go
internal/behaviour/provenance_test.go
   (M-B2-5 estate — dark/failure postures re-verified under D-4)
tests/results/ECOS/ECOS-F/Tranche-15-Understanding-Realisation/
   WS-B-2-M5-D1-provenance-trace-matrix.md (PT-1..PT-6)
   WS-B-2-M-B2-5-replay-attribution-verification.md

Findings
--------
New findings: none.
Resolved findings: none.
Carried findings:
  F-MB25-A (MINOR, CARRIED FORWARD per M-B2-5 DISPOSITION-01 §4):
  Craft Default Provenance Fabrication — certified corpus defaults
  (fa-perspective-000 / fa-assertion-000) applied at the candidate
  hop when references are unset. Accepted by the Authority as
  Disclosed · Pinned · Tested; scheduled for review during WS-B-5
  Engram Contract Completion. No action in M-B2-6.

Disclosed postures:
  1. Acceptance-only posture: every capability verified under
     M-B2-6 was implemented and governed under M-B2-1..M-B2-5;
     M-B2-6 adds integration estates only (ADDENDUM-05 §1/§2).
  2. RAT-B2-D-4 is satisfied through the M-B2-5 dark/failure estate
     (5F-4/5F-5/5D-3/5D-4) rather than a duplicate refusal path —
     replay provenance incompleteness is refused upstream at
     construction and preparation, and the corrupted-record case is
     pinned under RAT-B2-F-1.
  3. The behaviour half asserts the promotion authority boundary by
     the negative case (system-process promotion refused with no
     proposal emitted) in addition to the positive governance trace.

Recommendation: PASS
--------------------
Exit criteria met (ADDENDUM-05 §8): all milestones accepted
(M-B2-1..M-B2-5 COMPLETE · ACCEPTED) · all Golden tests pass · all
Dark-path tests pass · all Failure tests pass · the verification
checklist passes — simultaneously. Workstream acceptance criteria
AC-B2-1..AC-B2-8 satisfied (§9). WS-B-2 is COMPLETE · REVIEW-READY
for the Authority acceptance gate (ADDENDUM-05 §10): Identity =
Realised · Attribution = Realised · Replay Provenance = Realised.

Doctrine compliance: DG-08 (DP-ID-A · DP-ID-C · DP-ID-E) · DG-03
(DP-UE event carriage · DP-UE-F no candidate without an event ·
DP-UE-E placeholder retired) · DG-07 (DP-L3/DP-L10 lens provenance)
· DG-10 (DP-R4 reconstruction · RS-2 creation · RS-12 completion ·
RS-14 candidate chain). Provenance invariants PI-1..PI-8 hold. No
anonymous execution, no authority leakage, no semantic drift, no
register change.

Preservation alignment
----------------------
ADDENDUM-05 §11 preservation-package checklist applicable upon
WS-B-2 acceptance: all M-B2 dispositions filed (M-B2-1..M-B2-5
DISPOSITION-01 at `ECOS-F/`) · all milestone evidence filed (this
receipt set) · session-log §44/§45 recorded · active-tranche ·
tranche-map · INDEX refreshed (207/208) · filing UNCOMMITTED, rides
the next WS-B Identity & Attribution Preservation Package grant —
the package is incomplete if any accepted milestone remains outside
the committed audit chain.
