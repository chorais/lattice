ECOS-F:15 · WS-B-5 · M-B5-3 Milestone Receipt
Understanding Confidence Completion
=============================================

Milestone: M-B5-3 Understanding Confidence Completion
Workstream: WS-B-5 Engram Contract Completion
Parent act: AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-01
Mandate:    AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-ADDENDUM-02
Scope:      WS-B-5-M3 (Understanding Confidence inside the Engram contract;
            DP-UE-D · D13 · M-B5 Confidence Carriage)
Status:     COMPLETE · REVIEW-READY

Milestone posture
-----------------
M-B5-3 completes the Understanding Confidence implementation inside the
Engram contract. The FA-ENGRAM record now carries a consumptive copy of the
producing Understanding Event's authoritative Understanding Confidence,
realising the DG-03 determination exactly as DP-UE-D Option C places it:

  the Event copy is authoritative
  the Engram copy is consumptive
  no additional confidence class is introduced

The milestone implements carriage only. It does not evaluate, modify,
promote, govern or authorise confidence — those surfaces remain outside
scope, and the behaviour estate proves (by absence-proof) that none exists.

Register change (contracts/families/fa-knowledge.yaml, FA-ENGRAM):
one field inserted after Derived Assertions, before Provenance —

  Understanding Confidence   ConfidenceValue, zero-or-one, required

The value_rule declares the DP-UE-D Option C / D13 DP-5=B carriage: nil =
Absent (ACM-1..6 explicit absence model); where present, the verbatim
consumptive copy of the producing Event's authoritative value; a carried
"0.0" is a judgement, never absence (ACM-4); runtime-consumed at craft —
never operator-supplied, never fabricated, never repaired; immutable after
admission; distinct from Engram Confidence (ADR-0122 D-5 Trust Metadata
sub-field) and from candidate Producer Confidence Recommendation (DP-DA-G);
no additional confidence class introduced; no confidence evaluation,
promotion or governance surface authorised. No new invariant was added —
the field is carriage, not a new invariant — so the corpus invariant count
remains 321 and DOCTRINE-Bound 271 (pinned expectations unchanged and
re-run green). The generated layer (struct field
Engram.UnderstandingConfidence *string after DerivedAssertions, validator
carriage) and all 15 fa-engram fixtures were regenerated mechanically via
registergen; no hand-edited fixture exists.

Design postures (disclosed for Authority review)
------------------------------------------------
D1 · The consumptive copy is runtime-consumed, never operator-supplied.
  The M-B5-1 lens-chain posture is mirrored exactly: Session.Create and
  Session.Update resolve the producing event document through session state
  (engramUnderstandingConfidence, internal/operator/session.go) and set
  CreateRequest.UnderstandingConfidence before craft. No CreateRequest
  surface is offered to operators for this field — the doc comment declares
  it runtime-supplied — so craft cannot fabricate the copy. The runtime
  copies the event's authoritative value verbatim and never derives,
  repairs or defaults it (PI-1).

D2 · Absence is disclosed, never fabricated (ACM-1..6).
  An event without Understanding Confidence carriage, or an unresolvable
  event reference (the admitted FF-4 dangling posture), yields nil = Absent
  on the engram document. The field is zero-or-one REQUIRED, so the key
  always renders — nil marshals as present-but-null disclosed absence, never
  a fabricated value and never a missing key.

D3 · "0.0" ≠ absent across the copy (ACM-4).
  A carried "0.0" judgement is copied verbatim as a value. The pinned test
  proves the two states remain distinguishable end-to-end: absent event →
  present-null copy; "0.0" event → "0.0" string copy.

D4 · Engram Confidence is untouched and never conflated.
  The existing Engram Confidence (ADR-0122 D-5 Trust Metadata sub-field,
  operator-supplied via CreateRequest.Confidence, default 0.86) keeps its
  WS-B-2-pinned semantics. The pinned test crafts with Confidence "0.5"
  against an event carrying authoritative "0.86" and proves the consumptive
  copy is "0.86" while Engram Confidence remains "0.5" — the two confidences
  never conflate (RAT-B5-3F-1 fabrication-independence: no path exists by
  which the requested Engram Confidence becomes the Understanding Confidence
  copy or vice versa).

D5 · FA-ENGRAM declares no Supersedes binding (UPS-9) — replay fidelity is
  pinned through fresh re-consumption.
  Engram chains do not advance through successor records; RAT-B5-3F-2
  (copy re-derived from event, not mutated) is therefore pinned as: a second
  independent craft against the same producing event re-consumes the
  identical copy from recorded runtime state, and the first record is
  DeepEqual-unchanged after the second consumption (PI-4: no mutation of the
  historical record).

D6 · RAT-B5-3F-3/-4 pinned as an absence-proof at the governance boundary.
  The promotion ladder reads Fact Status and promotion authority (ADR-0117;
  ADR-0118 D-4) and contains no confidence rule. The behaviour estate pins
  this: two FA-ASSERTION documents identical except Canonical Confidence
  ("0.10" vs "0.98") produce identical governance outcomes under an
  identical actor. No confidence-evaluation, confidence-promotion or
  confidence-governance surface is authorised by WS-B-5-M3 — the proof is
  that none exists (confidence never decides, promotes, authorises or
  governs).

D7 · Dark-path refusal surfaces remain WS-D replay-interpretation scope.
  RAT-B5-3D-2 (broken lineage → replay incomplete) and RAT-B5-3D-3
  (multiple confidence sources → conflict surfaced) are pinned as
  groundwork only: dangling-event crafting is admitted with disclosed
  absence (FF-4 posture, same as the RAT-B5-D3 groundwork accepted at
  M-B5-1), and single-source propagation is proven by construction (two
  events with divergent values each propagate only their own value to their
  own engram). Divergent-persisted-state conflict surfacing across one
  chain requires replay interpretation and remains WS-D scope — disclosed,
  not silently deferred.

D8 · No CLI surface change.
  The copy arrives through session state only (CreateRequest doc comment
  declares it runtime-supplied). No CLI flags were added; CLI extension
  remains deferred and disclosed (M-B5-1-D3 posture).

Confidence Lineage Matrix (WS-B-5-M3-D4)
----------------------------------------
Minimum chain per ADDENDUM-02 §5, each row verified from persisted records
alone (no external reconstruction):

  Understanding Event ........ authoritative copy (ACM carriage;
                               WithUnderstandingConfidence before Complete;
                               guardMutable refuses post-completion change)
        ↓
  Understanding Confidence ... event-side nil-or-value; "0.0" is a value
        ↓
  Engram Candidate ........... verbatim consumptive copy at craft
                               (session-resolved; present key, null or value)
        ↓
  Promotion Boundary ......... unchanged by this milestone (M-B5-2 estate:
                               candidates carry Producer Confidence
                               Recommendation provenance-grade; promotion
                               machinery remains WS-E scope)
        ↓
  Replay ..................... copy DeepEqual-stable across retrievals;
                               fresh re-consumption re-derives identically

Confidence Audit Report (WS-B-5-M3-D5, embedded)
------------------------------------------------
  Contract fidelity ......... FA-ENGRAM field declared; generated struct,
                              validator and 15 fixtures regenerated
                              mechanically (registergen -verify empty diff)
  Source identification ..... every copy traceable to its producing event
                              via the Engram's Understanding Event reference
                              (RAT-B5-3-7)
  Absence discipline ........ present-key/null for absent; "0.0" preserved
                              as a judgement (ACM-2/3/4)
  Fabrication discipline .... no operator surface, no default, no repair,
                              no derivation (PI-1; RAT-B5-3F-1)
  Replay discipline ......... DeepEqual stability + fresh re-consumption
                              parity (RAT-B5-3-6; RAT-B5-3F-2; PI-2/PI-4)
  Governance discipline ..... ladder confidence-blind (RAT-B5-3F-3/-4)
  Distinctness .............. Understanding Confidence ≠ Engram Confidence
                              ≠ Producer Confidence Recommendation (D4;
                              DP-DA-G; register value_rule)

Acceptance Tests
----------------
RAT-B5-3-1  Understanding Confidence present ... PASS
  TestMB53ConsumptiveCopy: an event carrying "0.86" is persisted through its
  own layer; the crafted engram carries "0.86" verbatim.

RAT-B5-3-2  Understanding Confidence absent .... PASS
  TestMB53AbsentAndZero: an event without carriage yields a present-key/
  null-value disclosed absence — never a fabricated value.

RAT-B5-3-3  0.0 distinct from absent ........... PASS
  TestMB53AbsentAndZero: the "0.0" event's engram carries the string "0.0";
  the absent event's engram carries null — states distinguishable (ACM-4).

RAT-B5-3-4  Authoritative-copy verification .... PASS
  TestMB53ConsumptiveCopy: the event copy resolves back as "0.86" via
  ConfidenceOf after the engram consumed it — the authoritative source is
  unmutated.

RAT-B5-3-5  Consumptive-copy verification ...... PASS
  TestMB53ConsumptiveCopy: with Confidence "0.5" requested, Engram
  Confidence stays "0.5" while the Understanding Confidence copy is "0.86"
  — the copy is the event's value, not the request's.

RAT-B5-3-6  Replay fidelity .................... PASS
  TestMB53ReplayFidelity: repeated retrieval is DeepEqual-identical; a
  fresh craft against the same event re-consumes the identical copy (D5).

RAT-B5-3-7  Lineage reconstructable ............ PASS
  TestMB53LineageReconstructable: the engram's Understanding Event
  reference resolves back to the producing event, whose authoritative
  ConfidenceOf value equals the carried copy — source identifiable from
  persisted records alone.

RAT-B5-3D-1 Missing confidence ................. PASS
  TestMB53AbsentAndZero (absence leg): disclosed absence, no fabrication.

RAT-B5-3D-2 Broken lineage (groundwork) ........ PASS
  TestMB53DarkDanglingEvent: craft against an unresolvable event is
  admitted with present-null carriage (FF-4); full replay-incompleteness
  refusal remains WS-D scope (D7).

RAT-B5-3D-3 Multiple confidence sources (groundwork) ... PASS
  TestMB53DarkSingleSource: single-source propagation by construction;
  conflict surfacing remains WS-D replay interpretation (D7).

RAT-B5-3F-1 Confidence fabrication attempt ..... PASS
  TestMB53ConsumptiveCopy (D4): the copy is fabrication-independent of the
  requested Engram Confidence; no operator surface exists to fabricate it.

RAT-B5-3F-2 Confidence mutation after replay ... PASS
  TestMB53ReplayFidelity: re-consumption re-derives from the event; the
  historical record is DeepEqual-unchanged (PI-4).

RAT-B5-3F-3 Confidence authority leakage ....... PASS
  TestMB53ConfidenceNeverDecides: identical promotion outcomes for "0.10"
  and "0.98" — no ladder rule reads confidence (D6).

RAT-B5-3F-4 Confidence replaces governance ..... PASS
  TestMB53ConfidenceNeverDecides: confidence cannot promote, authorise or
  govern — governance outcomes are confidence-blind by absence-proof (D6).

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
--------------------------
None. One carriage field was added (no new invariant, no enum, no class);
the corpus invariant count remains 321 and DOCTRINE-BOUND 271 — pinned
expectations re-run green unchanged. No behavioural or register semantic
changed beyond the declared field.

Milestone boundaries honoured
-----------------------------
No capability beyond WS-B-5-M3 was implemented: Engram Provenance
completion (M-B5-4), the F-MB25-A determination (M-B5-5), the Contract
Fidelity Review (M-B5-6, which must revisit the M-B5-1-F2 dangling-event
posture) and Engram Contract Acceptance (M-B5-7) are untouched. The
internal/addressing surface was not modified. Tombstone craft carries the
new field present-but-null mechanically via regeneration (M-B2-2-F1
exemption untouched). The carried finding F-MB25-A remains disclosed,
pinned (TestMB25CraftDefaultProvenanceDisclosure) and routed to M-B5-5 —
no behavioural change was made to it in this milestone.

Disclosures for the Authority disposition
-----------------------------------------
1. The consumptive copy is runtime-consumed, not operator-supplied — the
   M-B5-1 lens-chain posture applied to confidence (D1). The only
   authoritative source is the persisted producing event.
2. CreateRequest.Confidence affects only Engram Confidence (Trust
   Metadata); it can never become the Understanding Confidence copy (D4,
   test-pinned).
3. "0.0" ≠ absent is pinned end-to-end across the copy (D3; ACM-4).
4. RAT-B5-3D-3 and the full RAT-B5-3D-2 refusal surfaces are WS-D
   replay-interpretation groundwork — disclosed absence and single-source
   propagation are pinned here; conflict surfacing and replay refusal
   await WS-D (D7, consistent with the M-B5-1 RAT-B5-D3 groundwork
   posture).
5. The confidence lineage matrix (M3-D4) and confidence audit report
   (M3-D5) are embedded above rather than filed as separate artefacts.
6. The register field was placed after Derived Assertions and before
   Provenance — adjacency to the other DP-UE-D consumptive copies (Lens
   Chain, Derived Assertions) in the document's construction-input block.
7. FA-ENGRAM declares no Supersedes binding (UPS-9), so RAT-B5-3F-2
   re-consumption is pinned via fresh craft against the same event rather
   than a successor record (D5).

Recommendation: M-B5-3 PASS — COMPLETE · REVIEW-READY, submitted for
AUTHORITY-ECOS-F-15-WS-B-5-M-B5-3-DISPOSITION-01.
