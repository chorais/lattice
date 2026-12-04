ECOS-F:15 · WS-B-5 · M-B5-1 Milestone Receipt
Lens & Evidence References Complete
=============================================

Milestone: M-B5-1 Lens & Evidence References Complete
Workstream: WS-B-5 Engram Contract Completion
Parent act: AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-01
Scope:      WS-B-5-D1 (lens reference contract completion)
            WS-B-5-D2 (evidence reference contract completion)
Status:     COMPLETE · REVIEW-READY

Milestone posture
-----------------
WS-B-5-D1 and WS-B-5-D2 close the final contract-level gap between the
Understanding Runtime and the Engram representation: the Engram contract
now carries the lens lineage applied by the producing Understanding Event
and the operator-supplied evidence carriage — without new record classes,
without new identity classes, without new governance surfaces (ADDENDUM-04
non-goal discipline carried into WS-B-5).

Register change (contracts/families/fa-knowledge.yaml, FA-ENGRAM):
five fields inserted after Understanding Event, in declared order —

  Lens Chain            Sequence/StructuredRecord, zero-or-more, required
  Evidence References   RecordReferenceSet, untyped, zero-or-more, required
  Supporting Artefacts  RecordReferenceSet, untyped, zero-or-more, required
  Input Provenance      StructuredRecord, zero-or-one, required, empty-ok
  Source Lineage        StructuredRecord, zero-or-one, required, empty-ok

INV-1 (no embedding) extended over the new reference carriage; derivation
sources cite AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-01 D1/D2. The generated
layer (structs, validator tables) and all 15 fa-engram fixtures were
regenerated mechanically via registergen; no hand-edited fixture exists.

Design postures (disclosed for Authority review)
------------------------------------------------
D1 · Lens Chain is consumptive carriage.
  The Engram's Lens Chain is a session-resolved, DeepEqual-verbatim copy
  of the producing Understanding Event's declared Lens Chain, taken at
  craft time (Create and Successor paths). The Event copy is
  authoritative; the Engram copy is consumptive (DP-UE-D Option C
  posture). The runtime never derives, repairs or fabricates stages
  (PI-1). Lens Chain is NOT operator-supplied: craft requests carry no
  lens-chain input, and any request value would be overwritten by the
  resolved event state.

D2 · Dangling event posture unchanged (FF-4).
  An unresolvable event reference yields a present-but-empty Lens Chain:
  the dangling reference is admitted, disclosed verbatim on the document,
  and fails typed at use. It is never fabricated and never repaired. No
  event-existence refusal was added — this preserves the admitted
  craft-against-unpersisted-event posture relied on by the WS-B-2 estate
  (TestMB22/TestMB26 craft against unpersisted events) and by the
  retirement-tombstone path.

D3 · Evidence carriage is operator-supplied, empty-defaulted.
  Evidence References, Supporting Artefacts, Input Provenance and Source
  Lineage arrive through the operator craft request, persist verbatim
  (INV-1: references never embed), and default to present-but-empty.
  Zero-or-more fields are present at admission, never absent — no silent
  provenance defaulting on new carriage (the F-MB25-A lesson honoured at
  design time, not left to M-B5-5 determination).

D4 · CLI surface unchanged.
  No CLI flags were added for the new fields. The operator API carries
  the full carriage; the CLI surface is intentionally not extended in
  this milestone.

D5 · Tombstone posture preserved.
  Retirement tombstones carry the new fields present-but-empty; the
  tombstone craft attribution-exemption (M-B2-2-F1) stands, unextended.

Acceptance Tests
----------------
RAT-B5-1  Event lineage recoverable ............ PASS
  TestMB51LensLineageConsumed: the engram's Understanding Event
  reference binds the producing event by class and identifier, and the
  event resolves back from recorded state.

RAT-B5-3  Lens lineage recoverable ............. PASS
  TestMB51LensLineageConsumed: a completed event carrying a declared
  two-stage lens chain (DG-07 DP-L5 vocabulary: declared flow types,
  versions, positions, composition modes) persists through its own
  layer; the crafted engram resolves the chain through session state
  and carries it DeepEqual-verbatim. The event copy is re-resolved and
  confirmed unmutated by the consumptive copy (PI-2).

RAT-B5-9  No contract-information loss ......... PASS (M-B5-1 portion)
  TestMB51EvidenceCarriage: operator-supplied Evidence References
  (FA-ASSERTION, FA-RELATIONSHIP targets), Supporting Artefacts
  (FA-ENGRAM target), Input Provenance and Source Lineage persist
  verbatim through Persist → Retrieve → decode — no rewriting, no
  embedding. TestMB51DarkDanglingEventEmptyChain: unsupplied fields
  render present-but-empty — declared zero-or-more carriage is present
  at admission, never absent.

RAT-B5-D3 groundwork · dangling event disclosure  PASS
  TestMB51DarkDanglingEventEmptyChain: craft against an unresolvable
  event reference is admitted with a present-but-empty Lens Chain and
  the dangling reference disclosed verbatim — nothing fabricated
  (RAT-B5-D3 full refusal-at-replay posture lands with replay
  interpretation work, WS-D scope).

Dark-path and failure postures carried from WS-B-2
(RAT-B5-D1 missing event lineage → typed refusal, RAT-B5-F1 lineage
corruption → replay refuses) remain pinned by the existing WS-B-2 estate
(RAT-B2-D-1/D-3/D-4, RAT-B2-F-1..F-4) and are re-run green in this
milestone's full-suite gate.

Gates
-----
go build ./... ............................. PASS
gofmt (edited files) ....................... CLEAN
go vet ./internal/... ...................... PASS
go test ./internal/operator/ -race ......... PASS
go test ./... (all packages) ............... PASS
registergen -verify ........................ PASS (empty diff)

Milestone boundaries honoured
-----------------------------
No capability beyond WS-B5-D1/D2 was implemented: derived-assertion
representation (M-B5-2), confidence completion (M-B5-3), provenance
completion (M-B5-4), the F-MB25-A determination (M-B5-5) and the
contract fidelity review (M-B5-6) are untouched. The
internal/addressing surface was not modified. The carried finding
F-MB25-A (craft default provenance placeholders) remains disclosed,
pinned (TestMB25CraftDefaultProvenanceDisclosure) and routed to M-B5-5 —
no behavioural change was made to it in this milestone.

Disclosures for the Authority disposition
-----------------------------------------
1. Lens Chain on the Engram is runtime-consumed from the producing
   event, not operator-supplied (D1). This is a binding posture of the
   consumptive-copy design and is test-pinned.
2. Dangling event references remain admitted with present-but-empty
   lens chains per FF-4 (D2). Event-existence refusal at craft was
   deliberately NOT introduced; the full replay-incompleteness refusal
   (RAT-B5-D3) is exercised at replay use, not at craft.
3. No CLI flags for the new fields (D4). Operator API carriage is
   complete; CLI extension is deferred and disclosed.
4. Evidence References and Supporting Artefacts are untyped
   RecordReferenceSet carriage per the register declaration — typed
   target constraints are not enforced on them in this milestone.

Recommendation: M-B5-1 PASS — COMPLETE · REVIEW-READY, submitted for
AUTHORITY-ECOS-F-15-WS-B-5-M-B5-1-DISPOSITION-01.
