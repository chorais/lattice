ECOS-F:15 · WS-B-5 · M-B5-2 Milestone Receipt
Derived Assertion Representation Complete
=============================================

Milestone: M-B5-2 Derived Assertion Representation Complete
Workstream: WS-B-5 Engram Contract Completion
Parent act: AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-01
Mandate:    AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-ADDENDUM-01
Scope:      WS-B-5-D3 (derived assertion candidate representation;
            DG-04 realisation)
Status:     COMPLETE · REVIEW-READY

Milestone posture
-----------------
M-B5-2 realises the DG-04 determination inside the Engram contract and
runtime representation layer: Derived Assertion Candidates are
representable, replayable and attributable at their point of materialisation
(Event completion + Result into Engram construction inputs) — without new
record classes, without new identity classes, without new governance
surfaces. The preserved posture is explicit:

  Proposal ≠ Candidate ≠ Assertion

The execution-proposal half of the model (DA-1..DA-5 as amended) carries no
identity, lifecycle, addressability or governance standing; the formal
Candidate exists only where ADDENDUM-01 places it — encapsulated in the
Engram contract at construction.

Register change (contracts/families/fa-knowledge.yaml, FA-ENGRAM):
one field inserted after Source Lineage, before Provenance —

  Derived Assertions   Sequence/StructuredRecord, zero-or-more, required

The value_rule declares the DP-DA-E=A candidate shape: Content (required),
Status class (required), Producer Confidence Recommendation (optional;
disclosed absence lawful per DP-DA-G), and a Lineage mapping (source
Understanding Event required; Produced By producer attribution required;
Evidence References optional reference list). Two invariants were added:

  INV-7  a candidate never becomes an Assertion except through governed
         promotion into a standard FA-ASSERTION record (no new record
         class; DP-DA-B=A, DP-DA-C=A)
  INV-8  promotion never mutates the engram or its contained candidate
         copies (DP-DA-D=A; the contained copy remains; engram-side
         promotion record accrues only via a new Event)

derivation_source cites ADDENDUM-01 WS-B-5-D3. The generated layer
(struct field, validator carriage) and all 15 fa-engram fixtures were
regenerated mechanically via registergen; no hand-edited fixture exists.

Design postures (disclosed for Authority review)
------------------------------------------------
D1 · Candidate sub-structure is operator-validated at craft.
  The register types Derived Assertions as Sequence/StructuredRecord, which
  layer-1 treats as opaque structured carriage — it does not sub-validate
  the declared candidate shape. The shape is therefore enforced at craft
  time by validateDerivedAssertions (internal/operator/craft.go): typed
  ET-1 refusals disclosing the failing requirement, covering non-mapping
  entries, missing Content / Status, malformed (present-but-empty)
  recommendations, missing or non-mapping Lineage, missing source
  Understanding Event (RAT-B5-2D-1), missing producer attribution, and
  malformed evidence references. The runtime never fabricates, repairs,
  defaults or infers candidate content (PI-1; the F-MB25-A lesson honoured
  at design time). This split is disclosed as a deliberate posture: layer-1
  sees an opaque sequence; the runtime refuses structurally incomplete
  candidates at their entry point.

D2 · Fabrication attempt = structurally incomplete candidate.
  RAT-B5-2F-1 is interpreted and pinned as: any candidate that cannot answer
  the declared provenance questions (what produced me, which event, who
  produced it, what evidence) is refused at craft — it is a fabrication
  attempt by incompleteness, not by content forgery. No content-truth
  evaluation is performed (NG-discipline: the runtime evaluates structure
  and attribution, never semantics).

D3 · M-B5-2 pins the promotion BOUNDARY, not the promotion executor.
  The candidate → assertion promotion machinery (candidate → new standard
  FA-ASSERTION record with Event+Engram lineage) is WS-E scope (DP-DA-B/C/D
  machinery ownership). This milestone pins the boundary from both sides:
  (a) the promotion surface is FA-ASSERTION-class-bound — contained
  candidates are not addressable promotion subjects (RAT-B5-2F-2,
  BEHAVIOUR-GATE-ACTION fail-closed against the FA-ENGRAM surface, which
  carries no chartered behaviour surface); (b) producer actors cannot
  self-promote (RAT-B5-2F-3, FS-PROMOTION-AUTHORITY violation for a
  synthesis actor). INV-7/INV-8 record the contract-level constraint the
  WS-E executor must honour.

D4 · "Which Engram contains me" is answered by containment.
  Per DP-DA-B, candidate identity is addressable-by-containment: the
  containing engram's identity answers the provenance question. No candidate
  identity class is minted; no internal/addressing change was made
  (RAT-B5-2-8 absence-proof: a document declaring a FA-DERIVED-ASSERTION
  type is refused at admission — layer-1 discloses "unknown contract
  class"; gate ordering places layer-1 conformance before the known-class
  gate, so the refusal surfaces as BEHAVIOUR-GATE-LAYER-1).

D5 · Producer Confidence Recommendation is optional, provenance-grade.
  Per DP-DA-G (recommendation = Understanding-may-recommend class, never
  authority — DP-DA-H: not maturity), the field is optional. Its absence is
  DISCLOSED by the key's literal absence in the persisted record — never
  fabricated as an empty or default value (RAT-B5-2D-2). A present-but-
  whitespace recommendation is refused as malformed. The flagged open
  sub-choice (DA-G implementable-at-WS-D-if-B-preferred) stands untouched.

D6 · No CLI surface change.
  Derived Assertions arrive through the operator craft request only
  (CreateRequest.DerivedAssertions). No CLI flags were added; CLI extension
  remains deferred and disclosed (M-B5-1-D3 posture).

D7 · Both craft paths covered.
  validateDerivedAssertions runs inside craftObject, shared by CraftCreate
  and CraftSuccessor — the validation boundary holds across both the create
  and update/successor paths.

Acceptance Tests
----------------
RAT-B5-2-1  Candidate lineage complete .......... PASS
  TestMB52CandidateEncapsulation: a fully-formed candidate (Content,
  Status, recommendation, Lineage with source event, producer and an
  evidence reference) persists DeepEqual-verbatim — lineage, attribution
  and evidence carriage intact.

RAT-B5-2-2  Candidate attributable .............. PASS
  TestMB52CandidateEncapsulation: the candidate carries Produced By
  producer attribution — derivation is never anonymous (DG-08 posture
  carried into DG-04 representation).

RAT-B5-2-3  Event → Candidate trace ............ PASS
  TestMB52CandidateEncapsulation: the candidate's source Understanding
  Event reference binds the producing event, and the event resolves back
  from recorded session state — persisted through its own layer, never
  reconstructed externally (M-B4-5 replay posture).

RAT-B5-2-4  Candidate → Engram trace ........... PASS
  TestMB52CandidateEncapsulation: containment answers "which Engram
  contains me" — the containing engram's identity is disclosed on the
  record (DP-DA-B addressable-by-containment).

RAT-B5-2-6  Replay preserves candidate structure PASS
  TestMB52CandidateEncapsulation: re-retrieving the persisted record yields
  the identical candidate structure — nothing rewritten between
  retrievals (PI-2).

RAT-B5-2-7  Candidate never becomes Assertion without governance ... PASS
  TestMB52CandidateNeverSelfPromotes: a synthesis actor (the producer
  class) attempting promotion is refused FS-PROMOTION-AUTHORITY, with no
  LADDER-PROMOTION governance proposal emitted (RAT-B5-2F-3).

RAT-B5-2-8  No identity-class expansion ........ PASS
  TestMB52NoIdentityClassExpansion: a document declaring type
  FA-DERIVED-ASSERTION is refused fail-closed at admission with "unknown
  contract class: FA-DERIVED-ASSERTION" — absence-proof that no new
  record class exists. Containment posture additionally pinned by
  TestMB52CandidateEncapsulation (D4).

RAT-B5-2D-1 Missing event lineage .............. PASS
  TestMB52DarkMissingEventLineage: a candidate without source
  Understanding Event lineage is refused typed (ET-1) at craft and nothing
  is persisted — the Event → Candidate trace cannot be fabricated.

RAT-B5-2D-2 Missing confidence lineage ......... PASS
  TestMB52ConfidenceAbsenceDisclosed: a candidate without a producer
  confidence recommendation is admitted (DP-DA-G optional), and the
  absence is disclosed by the key's literal absence — never fabricated.

RAT-B5-2F-1  Candidate fabrication attempt ...... PASS
  TestMB52FailureFabricationRefusals (10 cases) + TestMB52FailureNon
  MappingCandidate: missing/whitespace Content, missing Status, missing/
  whitespace producer attribution, missing/non-mapping Lineage,
  whitespace recommendation, non-sequence evidence references,
  non-mapping evidence reference, nil candidate entry — all refused
  typed (ET-1) disclosing the failing requirement, nothing persisted.

RAT-B5-2F-2  Promotion without candidate ........ PASS
  TestMB52PromotionWithoutCandidateRefused: a PROMOTE attempt against a
  FA-ENGRAM record (the candidate container) is refused fail-closed
  (BEHAVIOUR-GATE-ACTION) with no governance proposal emitted — contained
  candidates are not promotion subjects (D3).

RAT-B5-2F-3  Assertion without governance ....... PASS
  TestMB52CandidateNeverSelfPromotes: producer-side authority cannot
  promote; assertion standing is reached only through governed promotion
  (DP-DA-C; INV-7; ADR-0117).

Dark-path and failure postures from the WS-B-2 estate (attribution
refusals, replay invariants, promotion authority ladder) remain pinned by
the existing suite and were re-run green in this milestone's full-suite
gate.

Gates
-----
go build ./... ............................. PASS
gofmt (edited files) ....................... CLEAN
go vet ./internal/... ...................... PASS
go test ./internal/operator/ -race ......... PASS
go test ./internal/behaviour/ -race ........ PASS
go test ./... (38 packages) ................ PASS
registergen -verify ........................ PASS (empty diff)

Register drift disclosure
-------------------------
The two new invariants (INV-7, INV-8) raise the semantic-corpus invariant
count 319 → 321 and the DOCTRINE-BOUND classification count 269 → 271. The
pinned corpus-continuity expectations (internal/behaviour/
integration_test.go, internal/semantic/engine_test.go) were updated to the
new mechanical truth. This is the only test-side drift; no behavioural or
register semantic changed beyond the declared field and invariants.

Milestone boundaries honoured
-----------------------------
No capability beyond WS-B-5-D3 was implemented: Understanding Confidence
completion (M-B5-3), Engram Provenance completion (M-B5-4), the F-MB25-A
determination (M-B5-5) and the Contract Fidelity Review (M-B5-6) are
untouched. The internal/addressing surface was not modified. The carried
finding F-MB25-A (craft default provenance placeholders) remains disclosed,
pinned (TestMB25CraftDefaultProvenanceDisclosure) and routed to M-B5-5 —
no behavioural change was made to it in this milestone.

Disclosures for the Authority disposition
-----------------------------------------
1. Candidate sub-structure is enforced at craft (operator/runtime layer),
   not by layer-1 register validation — the register types the sequence as
   opaque structured carriage (D1). Test-pinned; disclosed as the split
   validation posture.
2. Fabrication is interpreted as structural incompleteness with typed
   refusal, not content-truth evaluation (D2). The runtime evaluates
   structure and attribution, never candidate semantics.
3. The promotion executor is NOT implemented here — WS-E scope (D3).
   M-B5-2 pins: gate refusals against the container surface, producer
   authority refusals, and the INV-7/INV-8 constraints the executor must
   honour.
4. Producer Confidence Recommendation absence is disclosed absence; the
   DP-DA-G flagged sub-choice (WS-D implementation alternative) stands
   open, untouched (D5).
5. "Which Engram contains me" is answered by containment, not by a minted
   candidate identity (D4) — consistent with DP-DA-B and the no-new-
   identity-class constraint.

Recommendation: M-B5-2 PASS — COMPLETE · REVIEW-READY, submitted for
AUTHORITY-ECOS-F-15-WS-B-5-M-B5-2-DISPOSITION-01.
