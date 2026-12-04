ECOS-F:15 · Foundation Validation · FV-D9
Integration Test Matrix
=============================================

Commission: AUTHORITY-ECOS-F-15-FOUNDATION-VALIDATION-COMMISSION-01
Suite:      Integration — complete chains across surfaces and providers
Status:     COMPLETE · REVIEW-READY (UNCOMMITTED)
Date:       2026-12-04

Basis of verdict: `go test ./...` all packages ok (fresh run this session) and
`go test -race` ok on operator + behaviour; test names enumerated from source.

| Test | Category / milestone | Integration chain verified | Verdict |
|---|---|---|---|
| TestMB54GoldenFullChain (operator/engramlineage_test.go) | WS-B-5 · M-B5-4 | Event → Perspective → Lens Chain → Signals → Derived Assertion Candidates → Understanding Confidence → Engram Candidate → Promotion Boundary → Replay: every hop reconstructable | PASS |
| TestMB26E2ENominalUnderstandingTrace (understandingevent/acceptance_test.go) | C · M-B4-6 · AC-B2-6 | Invocation → Event → Replay (identity + attribution + provenance preserved) | PASS |
| TestMB26E2ECandidateAndEngramTraces (operator/acceptance_test.go) | WS-B-5 · AC-B2-6 | Event → Candidate → Replay · Event → Candidate → Engram Candidate | PASS |
| TestMB26E2EPromotionTrace (behaviour/acceptance_test.go) | WS-B-5 · AC-B2-5 | Promotion request → decision → authority → lineage reconstructable | PASS |
| TestMB22AttributionContinuity (operator/attribution_test.go) | B · M-B2-2 · AC-B2-6 | Attribution continuity across Event → Candidate → Engram | PASS |
| TestMB25ProvenanceIntegrity (understandingevent/provenance_test.go) | D · M-B2-5 · PI-2 | Persist → Reload → ReplayPrepare → Replay provenance intact | PASS |
| TestIntegrationWholeCorpus (behaviour/integration_test.go) | A | Whole-corpus continuity: invariants pinned at 321 | PASS |
| TestIntegrationFiveOneRuntimeContinuity (behaviour/integration_test.go) | Foundation | WS-B-5 runtime continuity across corpus | PASS |
| TestIntegrationFiveThreeBehaviourContinuity (behaviour/integration_test.go) | Foundation | WS-B-5 behaviour continuity across corpus | PASS |
| TestFilesystemEndToEnd / TestSQLiteEndToEnd / TestPostgresEndToEnd (tests/endtoend_test.go) | B · M-B2-4 | Provider parity: full lifecycle on all three stores | PASS |
| TestRegistryLifecycleAcrossProviders / TestRegistryFamiliesAcrossProviders (tests/registry_integration_test.go) | A | Registry lifecycle and families across providers | PASS |
| TestLifecycleProviderEquivalence (tests/lifecycle_integration_test.go) | Foundation | Lifecycle provider equivalence | PASS |
| TestRegistryIntegrationGate (tests/lifecycle_integration_test.go) | A | Registry integration gate | PASS |
| TestProvenanceChainPersistenceRoundTrip (tests/trust_layer_test.go) | D · PI-2 | Provenance chain persistence round-trip | PASS |
| TestLayerBOutcomeEquivalenceWithLayerAActive (tests/trust_layer_test.go) | Foundation | Layer A/B outcome equivalence | PASS |
| TestProviderShakeTopologyDerivation / NodeVerdicts / Resolution / RetiredChain / DiscoveryChain (tests/topology_addressing_integration_test.go) | Foundation | Provider-shake topology: identity/addressability survive provider churn | PASS |
| TestOperationalLV1..LV6 (tests/operational_validation_test.go) | Foundation | Operational validation ladder incl. identity invariance and addressability round-trip | PASS |
| TestLS1..LS7 (tests/scenarios_test.go, esp. TestLS6UnderstandingFormation) | Foundation | End-to-end lifecycle scenarios including Understanding Formation | PASS |
| TestFidelityGoldenChainAllReferencesResolve (tests/fidelity_validation_test.go) | D · PI-3 | Golden chain all references resolve | PASS |
| TestSeamResolutionExecution / TestSeamIdentityPreservation / TestSeamAddressabilityPreservation (tests/registry_seam_validation_test.go) | Foundation | Registry seam resolution with identity/addressability preservation | PASS |
| TestMB45ReplayFoundationProviderEquivalence (understandingevent/replay_test.go) | D | Replay foundation identical across providers | PASS |
| TestImportRegistryDiscoverable / TestExportImportRoundTrip / TestRetiredImportPresentIdentical (tests/lifecycle_integration_test.go · operator/session_test.go) | Foundation | Export/import round-trip integrity incl. retired records | PASS |

Integration suite verdict: PASS — identity, attribution, provenance, confidence
and replay are mutually consistent across the full chain and all providers
(AC-FV-9). The foundation is demonstrably traceable end-to-end.
