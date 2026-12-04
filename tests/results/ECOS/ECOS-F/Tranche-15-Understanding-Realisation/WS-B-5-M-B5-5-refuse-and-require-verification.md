ECOS-F:15 · WS-B-5 · M-B5-5 Verification Receipt
Option B Refuse-And-Require Implementation
=============================================

Milestone: M-B5-5 F-MB25-A Determination (implementation phase)
Workstream: WS-B-5 Engram Contract Completion
Parent act: AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-01
Mandate:    AUTHORITY-ECOS-F-15-WS-B-5-M-B5-5-DISPOSITION-01
            (F-MB25-A RESOLVED · Option B REFUSE-AND-REQUIRE ADOPTED)
Determination package: WS-B-5-M5-D1..D5 + WS-B-5-M-B5-5-fmb25a-determination-review.md
            (COMPLETE · REVIEW-READY, filed refresh-227)
Scope:      Removal of the certified craft provenance defaults
            (fa-perspective-000 / fa-assertion-000); explicit
            PerspectiveRef / KnowledgeRef or typed ET-1 refusal.
Status:     COMPLETE · VERIFIED · REVIEW-READY

1. Executive determination
--------------------------
Option B is implemented and verified. The runtime no longer substitutes a
lineage-bearing reference: engram craft without an explicit PerspectiveRef or
KnowledgeRef is refused typed (ET-1) with the retired placeholder disclosed.
The refusal-precedence estate, CLI surface and tombstone path are pinned.
All gates pass; no contract, register or replay change is introduced.

2. Acceptance criteria (disposition §9)
---------------------------------------
CA-25-1  No runtime provenance defaults .............. SATISFIED
         The two production substitution sites (craft.go PL-1/PL-2) are
         removed; exhaustive grep confirms no production substitution of
         fa-perspective-000 / fa-assertion-000 remains (remaining hits are
         the refusal disclosures themselves, restart seed sample IDs and
         behaviourgen fixture edit bases — classified out-of-scope in M5-D1).

CA-25-2  Missing PerspectiveRef refused .............. SATISFIED
         requireEngramLineageRefs (internal/operator/attribution.go) refuses
         typed ET-1 ("Perspective Contributors") naming the retired default;
         pinned by TestMB55CraftRefusesDefaultProvenance,
         TestMB54DarkMissingPerspective (re-pinned) and the CLI dark corpus.

CA-25-3  Missing KnowledgeRef refused ................ SATISFIED
         Same mandate ("Source Knowledge" refusal naming fa-assertion-000);
         same pin estate.

CA-25-4  No fabricated lineage introduced ............ SATISFIED
         The tombstone path (the only secondary consumer of the retired
         defaults) now carries the retired record's OWN recorded Perspective
         Contributor and Source Knowledge references, extracted from the
         stored document (session.Retire → engramRecordedProvenanceOf) —
         provenance preserved, never substituted (PI-E2/E3). A tombstone of
         a record without recorded lineage is refused typed. Pinned by
         TestMB46EngramTombstoneCarriesRealEventReference (extended).

CA-25-5  Replay behaviour unchanged .................. SATISFIED
         The replay machinery (internal/understandingevent) is untouched;
         the full suite passes including TestMB25ProvenanceEquivalence,
         TestMB25ProvenanceIntegrity and TestMB54GoldenFullChain.

CA-25-6  No contract amendment required ............. SATISFIED
         registergen -verify: PASS (empty diff).

3. Implementation estate
------------------------
- internal/operator/craft.go — CreateRequest doc: refs mandatory, placeholders
  retired; CraftTombstone signature extended (perspectiveRef, knowledgeRef)
  and engram tombstones without recorded lineage refs refused typed.
- internal/operator/attribution.go — requireEngramLineageRefs: the
  explicit-provenance floor (CA-25-1..3), running after the DP-ID-E
  attribution mandate so the established refusal precedence is preserved:
  identity declaration → DP-UE-F/DP-UE-E event checks → DP-ID-E attribution
  mandate → lineage references (CA-25-2/3).
- internal/operator/session.go — Retire extracts the retired record's recorded
  event reference AND Perspective Contributor / Source Knowledge references
  (engramRecordedProvenanceOf, decoding both rendered shapes of the event
  reference) and passes them to CraftTombstone; no default is substituted.
- cmd/lattice/lifecycle.go — header and flag help disclose that --perspective
  and --knowledge are required for engram create (refuse-and-require); the
  runtime typed refusal propagates to the CLI surface.
- Test helpers (internal/operator/attribution_test.go,
  tests/attribution_test.go) — attributedRequest supplies explicit
  lineage-bearing references (test-perspective-811 / test-assertion-811,
  dangling-by-design; existence is not an admission concern) when the caller
  leaves them empty, so the operator test estates supply provenance
  intentionally. Fill-if-empty: tests that set their own references keep
  them; refusal pins clear the field after the helper.

4. Re-pinned tests
------------------
- TestMB25CraftDefaultProvenanceDisclosure (default disclosed-and-pinned)
  → REPLACED by TestMB55CraftRefusesDefaultProvenance (engram_provenance_
  test.go): missing PerspectiveRef / missing KnowledgeRef subtests, typed
  ET-1, retired placeholder disclosed, nothing persisted (PI-1; CA-25-4).
- TestMB54DarkMissingPerspective (engramlineage_test.go, RAT-B5-4D-1):
  re-pinned — the producing event keeps the explicit-None driving-perspective
  posture (disclosed, valid); the engram craft without an explicit
  PerspectiveRef is refused typed; no FA-PERSPECTIVE record fabricated
  (PI-E1). File-head estate doc updated accordingly.
- TestMB46EngramTombstoneCarriesRealEventReference (cutover_test.go):
  extended — tombstone carries the retired record's recorded references
  (CA-25-1/CA-25-4); engram tombstone without recorded refs refused typed.
- TestLifecycleDarkCorpus (cmd/lattice/lifecycle_test.go): extended —
  `lattice engram create` without --perspective / without --knowledge exits 1
  with the retired placeholder disclosed (CA-25-2/CA-25-3 at the CLI surface).
- FV-D7/FV-D8 matrix rows amended (dated amendment notes appended; stale
  disclosure row superseded).

5. Refusal precedence disclosure
--------------------------------
The disposition does not fix precedence between the lineage-reference
refusal and the DP-ID-E attribution refusal. This implementation places the
reference mandate after the attribution mandate (anonymous-execution refusal
remains the outermost floor). Consequence: a craft missing BOTH attribution
and refs reports the anonymous-creation refusal; a fully attributed craft
missing refs reports the reference refusal. Recorded here as an
implementation choice; no governance surface is affected.

6. Disclosed postures carried
-----------------------------
- FD-3 tombstone attribution exemption: unchanged — tombstones remain
  attribution-exempt (retirement records are not interpretation-capable
  artefacts); the M-B5-5 change is orthogonal (lineage references, not the
  DP-ID-E attribution set).
- fa-perspective-000 / fa-assertion-000 remain lawful IDENTIFIERS elsewhere
  (sample IDs in seeds, fixtures, test corpora and event-side declarations);
  only their role as runtime craft DEFAULTS is retired by the determination.

7. Gate evidence (fresh, this execution)
----------------------------------------
- gofmt -l internal cmd tests: only the two pre-existing flags
  (internal/contract/gen/latticecontracts_gen.go, internal/harness/harness.go)
  — unchanged from the Foundation Validation baseline.
- go vet ./internal/... ./cmd/... ./tests/...: clean.
- go test ./...: ALL GREEN (38 packages with tests, zero failures).
- go test -race ./internal/operator/ ./internal/behaviour/ ./tests/
  ./cmd/lattice/: ok.
- go run ./cmd/registergen -verify: PASS (empty diff).

8. Receipt determination
------------------------
M-B5-5 Option B implementation: COMPLETE · VERIFIED · REVIEW-READY.
F-MB25-A: CLOSED (per the Authority disposition). No further review
required. Next authorised activity per the disposition: M-B5-6 Contract
Fidelity Review (FF-4 dangling-event posture revisit; WS-B-5-D6 Contract
Fidelity Review / Engram Contract Completion Report).

Execution UNCOMMITTED (rides the next WS-B-5 preservation grant).
