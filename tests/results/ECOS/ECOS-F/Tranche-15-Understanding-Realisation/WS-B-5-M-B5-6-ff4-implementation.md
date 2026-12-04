ECOS-F:15 · WS-B-5 · M-B5-6 Implementation Receipt
FF-4 Typed Refusal — Dangling Event Posture Cutover
=============================================

Milestone: M-B5-6 Contract Fidelity Review (FF-4 implementation phase)
Workstream: WS-B-5 Engram Contract Completion
Parent act: AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-01
Mandate:    AUTHORITY-ECOS-F-15-WS-B-5-M-B5-6-DISPOSITION-01
            (§5 FF-4 Review — future posture: TYPED REFUSAL for new engram
            craft against an unresolvable Understanding Event reference;
            present-but-empty retained only as historical replay disclosure)
Fidelity review: WS-B-5-M6-D1..D6 + WS-B-5-M-B5-6-contract-fidelity-review.md
            (COMPLETE · ACCEPTED, filed refresh-232)
Scope:      Creation-time refusal of engram craft whose Understanding Event
            reference does not resolve in the estate; disclosed precedence
            change; test-estate re-pinning; no contract change.
Status:     COMPLETE · VERIFIED · REVIEW-READY

1. Executive determination
--------------------------
FF-4 is implemented and verified as determined. Engram craft against an
unresolvable Understanding Event reference is refused typed (ET-1) on both
session surfaces that resolve event lineage (Lens Chain carriage and
Understanding Confidence carriage). The blank-event posture is unchanged
(craftObject refuses under DP-UE-F) and the retired placeholder anchor is
unchanged (craftObject refuses under DP-UE-E with its precise message — the
placeholder deliberately skips the new resolution check so the retired-
placeholder pin is preserved). Present-but-empty remains admissible only as
historical replay disclosure for already-admitted records; no creation path
produces it. All gates pass; registergen -verify PASS (no contract, register
or replay change introduced) — matching the disposition's "no contract
amendment required" posture.

2. Implementation estate
------------------------
- internal/operator/session.go — Session.engramLensChain and
  Session.engramUnderstandingConfidence: on a non-blank, non-placeholder
  eventID that does not Resolve in the session store, emit typed
  store.ET1("engram-craft", "", "Understanding Event", "<id> does not resolve
  in the estate; engram craft against an unresolvable event is refused —
  present-but-empty is no longer an admissible creation posture (FF-4 typed
  refusal; WS-B-5 M-B5-6 disposition)"). Blank eventID → nil, nil (deferred to
  the craftObject DP-UE-F refusal). Placeholder identity skips the check.
  Both doc comments rewritten to the refusal posture. Covers both Session.
  Create and Session.Update engram branches (lens chain is resolved before
  confidence in both). The Tombstone path is untouched (FD-3 unchanged —
  tombstones remain exempt from FF-4).
- internal/operator/craft.go — no change; the DP-UE-E placeholder refusal and
  DP-UE-F empty-event refusal keep their precise messages.

3. Refusal precedence disclosure
--------------------------------
The disposition does not fix precedence between the new event-resolution
refusal and the existing craft refusals. This implementation places event
resolution after identity ownership and before event content, giving the
new disclosed order:

    identity ownership (requireUnownedIdentity)
      → event resolution (NEW — FF-4)
      → event content (DP-UE-F empty / DP-UE-E placeholder)
      → identity declaration
      → attribution (DP-ID-E)
      → lineage references (CA-25-2/3, M-B5-5)

Consequences, recorded as an implementation choice: a craft with a rival-
owned identity still reports the ownership refusal (identity is the
outermost floor, unchanged); an anonymous craft against a dangling event
reports the ownership refusal first; a fully attributed craft against a
dangling event reports the new FF-4 refusal. No governance surface is
affected. Disclosed here per the M-B5-5 receipt §5 pattern.

4. Test-estate re-pinning (operator)
------------------------------------
The new refusal required real, resolvable events in the session store. Fix
pattern throughout: construct a completed attributed event (helper
completedAttributedEvent, attribution_test.go:179), persist it with
understandingevent.Persist into s.Store, then Resolve/ReplayLoad from
s.Store (mirrors TestMB54GoldenFullChain). Test-perspective/test-assertion
lineage refs remain dangling-by-design — only EVENT resolution is checked.

- attribution_test.go — ue-attr-001 persisted in Captured; Refusals table
  repointed ue-attr-002..005 → all use ue-attr-002 (one persist); Continuity
  persists into s.Store and resolves from s.Store; head comment updated.
- session_test.go — ue-op-001 persisted; TestCreateLifecycleFamilies comment
  updated; understandingevent import added.
- identity_test.go — ue-ident-001 + ue-ident-002 persisted (002 needed
  because an empty ID defers the identity check so resolution would fire
  first); import added.
- provider_test.go — ue-prov-001 persisted; TestMB24ProviderReplayCraft-
  Provenance persists fa-understanding-event-410 into s.Store, Resolve/
  ReplayLoad from s.Store.
- enforcement_test.go — ue-enf-001/002/004/005 persisted (ue-enf-003 rival
  OK — the identity-ownership refusal fires before resolution); head comment
  precedence updated.
- engram_provenance_test.go — fa-understanding-event-420 persisted into
  s.Store; fabrication table repointed 421/422 → both use 421; 423 persisted
  for the M-B5-5 row.
- acceptance_test.go — 540 E2E persists into s.Store (Resolve/ReplayLoad
  from s.Store); 541 + 542 persisted in DarkPaths; 543 persisted in
  FailureOperatorSide.
- derivedassertion_test.go — 702-missing → fa-understanding-event-710
  (persisted); 704, 706, 708 persisted; comments added.
- contractcompletion_test.go — fa-understanding-event-610 persisted; head
  bullet updated; TestMB51DarkDanglingEventEmptyChain RENAMED →
  TestMB56DarkDanglingEventRefused (typed ET-1, dangling identity disclosed,
  nothing persisted; re-pin id engram-b56-620).
- confidence_test.go — TestMB53DarkDanglingEvent RENAMED →
  TestMB56DarkDanglingEventConfidenceRefused (same pattern; engram-b56-720);
  head comment updated.
- engramlineage_test.go — TestMB54DarkMissingLensLineage RE-PINNED (name and
  RAT-B5-4D-2 kept): persists real event fa-understanding-event-820 WITHOUT
  a Lens Chain — present-but-empty chain + nil confidence remain disclosed
  on a resolvable event; the test now verifies disclosed absence rather than
  the dangling posture.
- cutover_test.go — persistCutoverEvent(t, s) helper added and called in both
  tests; const comment updated.

5. CLI / root test estate
-------------------------
No `event` CLI subcommand exists (verified) — consistent with the accepted
M-B5-1-F3 CLI deferral. CLI-side estates therefore persist events
programmatically; this is the disclosed carriage approach for this
milestone, not a new CLI surface.

- tests/eventfixture_test.go (NEW) — persistUnderstandingEvent(t, s, id,
  mods...) helper mirroring completedAttributedEvent construction, persisting
  into s.Store.
- tests/endtoend_test.go — ue-e2e-001 persisted after session open in
  runEndToEnd.
- tests/lifecycle_integration_test.go — ue-lc-001 persisted in
  lifecycleTranscript.
- tests/scenarios_test.go — ue-ls1-001, ue-ls5-001, ue-ls6-001, ue-ls7-001
  persisted after scenarioSession(t) in each test.
- cmd/lattice/lifecycle_test.go — persistEstateEvent(t, provider, location,
  id) helper added (opens operator.Open with the invocation provider spec,
  defers Close, constructs and persists the event to op.Store); wired into
  TestPerspectiveLensEngramGolden (ue-golden-001), TestLifecycleDarkCorpus
  (ue-dark-001 — required so the CA-25-2/CA-25-3 missing-flag refusals, which
  fire at craft AFTER resolution, keep their refusals) and
  TestProviderEquivalence sequence() after the provider-use step
  (ue-equiv-001, for cross-provider fidelity).

6. FV matrix amendments
-----------------------
- FV-D7 Dark Test Matrix — dated UNCOMMITTED amendment appended: the three
  re-pinned rows (renames to TestMB56DarkDanglingEventRefused,
  TestMB56DarkDanglingEventConfidenceRefused; TestMB54DarkMissingLensLineage
  re-pin), the new precedence order, the placeholder skip and the CLI
  programmatic-persist disclosure.
- FV-D8 Failure Test Matrix — dated UNCOMMITTED amendment appended: no
  failure behaviour changed; rows whose fixtures relied on dangling event
  identities re-pinned onto persisted real events with identical refusal
  behaviour; CLI refusal rows now exercise resolution before the missing-flag
  refusals.

7. Gate evidence (fresh, this execution)
----------------------------------------
- gofmt -l internal cmd tests: only the two pre-existing flags
  (internal/contract/gen/latticecontracts_gen.go, internal/harness/harness.go)
  — unchanged from the Foundation Validation baseline.
- go vet ./internal/... ./cmd/... ./tests/...: clean.
- go test ./...: ALL GREEN (zero failures; cmd/lattice and tests packages
  included after the CLI-estate re-pinning).
- go test -race ./internal/operator/ ./internal/behaviour/ ./tests/
  ./cmd/lattice/: ok.
- go run ./cmd/registergen -verify: PASS (empty diff).

8. Receipt determination
------------------------
FF-4 typed-refusal implementation: COMPLETE · VERIFIED · REVIEW-READY.
FF-4 posture per the disposition: TYPED REFUSAL at creation; present-but-
empty retained only as historical replay disclosure. No contract amendment,
no register drift, no replay change. Next authorised activity per the
disposition: M-B5-7 Engram Contract Acceptance (final WS-B-5 milestone),
followed by the WS-B-5 Preservation Package.

Execution UNCOMMITTED (rides the next WS-B-5 preservation grant).
