ECOS-F:15 · Foundation Validation · FV-D6
Golden Test Matrix
=============================================

Commission: AUTHORITY-ECOS-F-15-FOUNDATION-VALIDATION-COMMISSION-01
Suite:      Golden — expected operation under normal conditions
Status:     COMPLETE · REVIEW-READY (UNCOMMITTED)
Date:       2026-12-04

Basis of verdict: `go test ./...` all packages ok (fresh run this session) and
`go test -race` ok on operator + behaviour; test names enumerated from source
(`grep "^func Test"`). Every listed test belongs to a passing package.

| Test | Category / milestone | Golden question answered | Verdict |
|---|---|---|---|
| TestMB21EngramIdentityDeclared (operator/identity_test.go) | B · M-B2-1 | Declared Engram identity constructs and persists | PASS |
| TestMB21EventIdentityDeclared (understandingevent/identity_test.go) | B/C · M-B2-1 · M-B4-1 | Declared Event identity constructs | PASS |
| TestMB21PlaceholderSingleSourced (understandingevent/identity_test.go) | C · M-B4-1 | Placeholder retirement is single-sourced | PASS |
| TestMB22EngramAttributionCaptured (operator/attribution_test.go) | B · M-B2-2 | Mandatory attribution captured on Engram path | PASS |
| TestMB22AttributionContinuity (operator/attribution_test.go) | B · M-B2-2 | Attribution continuity Event → Candidate → Engram | PASS |
| TestMB22AttributionProviderEquivalence (understandingevent/attribution_test.go) | B · M-B2-2 | Attribution identical across providers | PASS |
| TestMB24ProviderProvenanceRecorded (operator/provider_test.go) | B · M-B2-4 | Provider identity recorded exactly once in provenance surface | PASS |
| TestMB24ProviderReplayCraftProvenance (operator/provider_test.go) | B · M-B2-4 | Provider craft provenance survives replay | PASS |
| TestMB25EngramCandidateProvenance (operator/engram_provenance_test.go) | B · M-B2-5 | Engram candidate lineage/provenance complete | PASS |
| TestMB25ProvenanceEquivalence (understandingevent/provenance_test.go) | D · M-B2-5 | Event attribution == replay attribution | PASS |
| TestMB25ProvenanceIntegrity (understandingevent/provenance_test.go) | D · M-B2-5 | Provenance survives Persist → Reload → ReplayPrepare → Replay | PASS |
| TestMB25PromotionProvenance (behaviour/provenance_test.go) | B · M-B2-5 | Promotion provenance recorded | PASS |
| TestMB51LensLineageConsumed (operator/contractcompletion_test.go) | WS-B-5 · M-B5-1 | Lens Chain/Ordering/Versions/Flow Type consumed from Event | PASS |
| TestMB51EvidenceCarriage (operator/contractcompletion_test.go) | WS-B-5 · M-B5-1 | Evidence references carried without embedding (INV-1) | PASS |
| TestMB52CandidateEncapsulation (operator/derivedassertion_test.go) | WS-B-5 · M-B5-2 | Derived Assertion Candidate representation intact | PASS |
| TestMB53ConsumptiveCopy (operator/confidence_test.go) | E · M-B5-3 | Engram confidence derived from authoritative Event copy | PASS |
| TestMB53ReplayFidelity (operator/confidence_test.go) | E · M-B5-3 | Confidence Present/Absent/0.0 survives replay without drift | PASS |
| TestMB53LineageReconstructable (operator/confidence_test.go) | E · M-B5-3 | Confidence lineage reconstructable | PASS |
| TestMB54GoldenFullChain (operator/engramlineage_test.go) | WS-B-5 · M-B5-4 | Full chain Event → Perspective → Lens → Signals → Candidate → Confidence → Engram → Promotion → Replay reconstructable | PASS |
| TestMB45ReplayOutcomeVocabulary (understandingevent/replay_test.go) | D · M-B4-5 | RO-1..RO-5 closed vocabulary | PASS |
| TestMB45ReplayFoundationProviderEquivalence (understandingevent/replay_test.go) | D · M-B4-5 | Replay foundation provider-equivalent | PASS |
| TestMB26E2ENominalUnderstandingTrace (understandingevent/acceptance_test.go) | C · M-B4-6 | Invocation → Event → Replay preserves identity/attribution/provenance | PASS |
| TestMB26E2ECandidateAndEngramTraces (operator/acceptance_test.go) | WS-B-5 · M-B5-6 posture | Candidate and Engram traces preserve lineage | PASS |
| TestMB26E2EPromotionTrace (behaviour/acceptance_test.go) | WS-B-5 · M-B5-6 posture | Promotion request/decision/authority/lineage reconstructable | PASS |
| TestConstructFullEvent / TestStructRenderedEnvelopeValidates (understandingevent/event_test.go) | C · M-B4 contract | 21-field event constructs and validates | PASS |
| TestMB46EngramTombstoneCarriesRealEventReference (operator/cutover_test.go) | C · M-B4-6 | Tombstone carries real event reference | PASS |
| TestRATB45CompletionBoundary / TestRATB45CompletedEventReplayReadiness (understandingevent/completion_test.go) | C · M-B4-5 | Completion boundary sound; completed events replay-ready | PASS |
| TestIdentityTripleDerivation (tests/identity_test.go) | Foundation | Identity triple derivation contract | PASS |
| TestRegenerationGate (tests/contracts_test.go) | A | Generated layer matches register | PASS |
| TestPositiveFixturesAccepted (tests/contracts_test.go) | A | All positive fixtures validate | PASS |
| TestFidelityGoldenChainAllReferencesResolve (tests/fidelity_validation_test.go) | D | Golden chain references resolve | PASS |
| TestFilesystemEndToEnd / TestSQLiteEndToEnd / TestPostgresEndToEnd (tests/endtoend_test.go) | Foundation | Provider parity end-to-end | PASS |
| TestLS6UnderstandingFormation (tests/scenarios_test.go) | Foundation | Understanding formation scenario | PASS |
| TestOperationalLV1..LV6 (tests/operational_validation_test.go) | Foundation | Operational validation levels incl. identity invariance | PASS |

Golden suite verdict: PASS — no golden-path defect exists.
