ECOS-F:15 · WS-B-2 · M-B2-2 Milestone Receipt
=============================================

Milestone: M-B2-2 Attribution Capture Complete
Workstream: WS-B-2 Identity & Attribution Realisation
Parent act: AUTHORITY-ECOS-F-15-WS-B-2-COMMISSION-01 (+ ADDENDUM-01 ·
            ADDENDUM-02)
Scope: WS-B-2-D2 Attribution Subsystem (DP-ID-E six mandatory fields)
Status: COMPLETE · REVIEW-READY

Deliverables
------------
M2-D1 Attribution Data Model ............ PASS
   Event half pre-existing (WS-B-4 foundation estate, DG-08-disposed):
   understandingevent.Attribution (four roles, typed ET-1 Validate()),
   UnderstandingProvider / DeterminismProfile mappings, enforced at the
   ValidateConstruction floor (internal/understandingevent/construct.go).
   Operator half new: internal/operator/attribution.go —
   attributionOf (validates the four roles via the event-layer
   validator), carriesAttribution (any of six non-empty),
   requireEngramAttribution (typed ET-1 engram-attribution refusal),
   craftProvenanceOf (typed ET-1 if ProviderIdentity or
   DeterminismProfile empty). CreateRequest gained the six DP-ID-E
   fields (internal/operator/craft.go).

M2-D2 Attribution Persistence Layer ..... PASS
   CraftCreate enforces the DP-ID-E mandate for ClassEngram
   (after identity declaration and DP-UE-F/DP-UE-E event checks —
   refusal precedence of WS-B-4 M-B4-6 preserved). craftObject renders
   attributionOf.Record() into the engram Attribution mapping under the
   contract-fixed role names ("Requested By", "Executed By",
   "Reviewed By", "Approved By") and provider identity + determinism
   profile into the Provenance mapping — replacing the former note
   placeholders. All-or-nothing: partial sets are refused (typed ET-1),
   never silently completed.

M2-D3 Provider Provenance Layer ......... PASS
   ProviderIdentity is captured, persisted, replayable and immutable
   (post-completion mutation is a typed refusal, event half). DP-ID-C:
   provider identity is rendered ONLY into the Provenance mapping —
   never into Authority (leak assert in
   TestMB22EngramAttributionCaptured). No provider authority surface.

M2-D4 Determinism Profile Implementation  PASS
   DeterminismProfile captured on the craft request, persisted into the
   engram Provenance mapping, and carried through event persistence and
   replay inputs (ReplayInputs.DeterminismProfile round-trip asserted).

M2-D5 Replay Attribution Validation ..... PASS
   ReplayInputs.Attribution.Record() equals the persisted event
   attribution exactly (reflect.DeepEqual, RAT-B2-2-11) across
   filesystem · sqlite · postgres. Replay attribution is preserved
   without mutation.

M2-D6 Attribution Audit Report .......... PASS
   This receipt. Evidence chain explicit below.

Acceptance Tests
----------------
RAT-B2-2-1..4  Roles persist ............ PASS
   Operator: TestMB22EngramAttributionCaptured (stored document,
   envelope-decoded; role names per Attribution.Record()).
   Event: runMB22AttributionSuite — persisted Attribution equals the
   constructed role set (RAT-B2-2-1..4).

RAT-B2-2-5     ProviderIdentity persists  PASS
   Operator: Provenance["Provider Identity"] = provider-lattice.
   Event: got.UnderstandingProvider non-empty and equal after persist.

RAT-B2-2-6     DeterminismProfile persists  PASS
   Operator: Provenance["Determinism Profile"] = deterministic-replay.
   Event: got.DeterminismProfile non-empty and equal after persist.

RAT-B2-2-7     Provider identity survives replay  PASS
   TestMB22AttributionProviderEquivalence (filesystem · sqlite ·
   postgres): ReplayLoad provider identity DeepEqual to the persisted
   record.

RAT-B2-2-8     Determinism profile survives replay  PASS
   Same suite: ReplayInputs.DeterminismProfile DeepEqual.

RAT-B2-2-9     Anonymous execution refused  PASS
   TestMB22EngramAttributionRefusals — anonymous creation, missing
   role, provider without determinism profile, roles without provider
   provenance: all typed ET-1, nothing persisted (Exists assertion).
   Event half: empty Attribution.Validate() typed ET-1 refusal;
   post-completion provider/determinism mutation refused (immutability).

RAT-B2-2-10    Attribution continuity ....  PASS
   TestMB22AttributionContinuity — Event → Candidate → Engram lineage
   hop bound via the engram's Understanding Event record reference
   (FA-UNDERSTANDING-EVENT/<event id>); the producing event's own
   attribution is resolved back from persistence unmutated after the
   candidate craft.

RAT-B2-2-11    Event attribution == replay attribution  PASS
   runMB22AttributionSuite: inputs.Attribution.Record() DeepEqual the
   persisted attribution (all three providers).

RAT-B2-2-12    Candidate attribution inherits correctly  PASS
   TestMB22AttributionContinuity: candidate carries the declared role
   set ("Requested By" = requested-by-principal).

RAT-B2-2-13    Engram attribution preserved  PASS
   Same test: stored engram document carries "Approved By" =
   owning-system (and the full role set) after persist → retrieve →
   decode.

Gates
-----
go vet ./ ................................................. PASS
go test -race (identity · understandingevent · operator) .. PASS
go test ./ ................................................ PASS — 38 packages ALL GREEN
registergen -verify ....................................... PASS (empty diff)
   No register, contract or digest change: the engram Attribution /
   Provenance / Authority mappings are existing FA-ENGRAM contract
   surfaces; no field, record class or algorithm was added.

Evidence (file references)
--------------------------
internal/operator/attribution.go
   (attributionOf · carriesAttribution · requireEngramAttribution ·
   craftProvenanceOf; DP-ID-C provenance-only rendering)
internal/operator/craft.go
   (CreateRequest DP-ID-E fields; CraftCreate enforcement order;
   engramObject Attribution/Provenance rendering)
internal/operator/attribution_test.go
   (operator verification estate: captured · refusals · continuity)
internal/understandingevent/attribution_test.go
   (event verification estate: persist/reload/replay across three
   providers; immutability; anonymous refusal)
internal/understandingevent/construct.go
   (ValidateConstruction attribution floor — pre-existing)
internal/understandingevent/persistence.go, replay.go
   (attribution round-trip — pre-existing, pinned by the suite)
cmd/lattice/lifecycle.go
   (CLI attribution flags: --requested-by --executed-by --reviewed-by
   --approved-by --provider-identity --determinism-profile)
cmd/lattice/lifecycle_test.go
   (golden engram create carries the full flag set)
tests/attribution_test.go, tests/endtoend_test.go,
tests/lifecycle_integration_test.go, tests/scenarios_test.go
   (canonical corpora adopt the attributed posture; anonymous crafts
   would be refused by the operator layer)

Findings
--------
New findings: none.
Resolved findings: none.
Carried findings: none.

Disclosed postures:
  1. Tombstone craft exemption: CraftTombstone (bare CreateRequest,
     no attribution fields) keeps the provenance note fallback —
     retirement records are not interpretation-capable artefacts and
     the tombstone path predates understanding surfaces. Governance
     attribution on retirement paths remains a later WS-B-2 milestone
     concern (RAT-B2-8 promotion/governance attribution).
  2. Refusal precedence preserved: identity declaration → DP-UE-F /
     DP-UE-E Understanding Event checks → DP-ID-E attribution mandate.
     The WS-B-4 M-B4-6 cutover refusal order is unchanged (cutover
     tests pass unmodified in posture).
  3. CLI surface: `lattice engram create` without attribution flags now
     refuses with typed ET-1 — intended posture (no anonymous
     execution path exists). Golden test updated.
  4. DP-ID-C: provider identity is provenance-only. It is never
     rendered into the Authority mapping and is refused at
     post-completion mutation (no provider authority surface).
  5. Event-half estate is pre-existing WS-B-4 work (DG-08-disposed);
     M-B2-2 pins it with an explicit verification suite rather than
     reimplementing — no production semantics changed on that surface.
  6. Continuity chain evidence binds at the record-reference layer
     (engram's Understanding Event identifier); cross-layer semantic
     validation of event provenance on the engram path remains
     M-B2-3+ scope.

Recommendation: PASS
--------------------
Exit criteria met: all six DP-ID-E fields persist, reload and replay
exactly (ER-A1..A3) · anonymous, partial and invalid attribution
refused with typed ET-1 and no persistence (ER-A4) · Event → Candidate
→ Engram lineage retains attribution at every hop (ER-A5) · provider
identity never becomes authority · no register or contract change ·
`go test ./...` 38 packages ALL GREEN. WS-B-2-D2 exit criterion
satisfied — no anonymous execution path exists on the engram-candidate
surface. Next authorised milestone: M-B2-3 Runtime Enforcement
Complete (WS-B2-D4).

Doctrine compliance: DG-08 (DP-ID-C · DP-ID-E) · DG-03 (DP-UE-F/E
refusal precedence preserved) · DG-10 (RS-2/RS-12/RS-14 chain
unchanged; attribution rides the completion boundary correctly). No
authority leakage, no semantic drift.
