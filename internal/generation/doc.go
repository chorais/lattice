// Package generation realises the deterministic generation stages of the
// ECOS-F:15 Understanding Runtime — WS-D Understanding Generation Realisation
// (AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01), DG-10 runtime stages RS-7 through
// RS-15, implemented under the Authority authorisations of
// AUTHORITY-ECOS-F-15-WS-D-UR-01-DISPOSITION-01,
// AUTHORITY-ECOS-F-15-WS-D-RS7-RS8-DISPOSITION-01,
// AUTHORITY-ECOS-F-15-WS-D-RS9-RS10-DISPOSITION-01,
// AUTHORITY-ECOS-F-15-WS-D-RS11-DISPOSITION-01,
// AUTHORITY-ECOS-F-15-WS-D-RS13-DISPOSITION-01,
// AUTHORITY-ECOS-F-15-WS-D-RS14-DISPOSITION-01 and
// AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01 ADDENDUM-08/ADDENDUM-09/ADDENDUM-10,
// with the canonical Understanding Result structure (WS-D-UR-01) as fixed
// input.
//
// Stages realised in this package:
//
//	RS-7  Reasoning Goal Resolution          (goal.go)
//
//		RS-8  Understanding Strategy Resolution  (strategy.go)
//		RS-9  Provider Execution                 (provider.go · echo.go)
//		RS-10 Understanding Result               (result.go)
//		RS-11 Derived Assertion Proposal         (proposal.go)
//	           Generation
//	RS-13 Derived Assertion Candidate        (candidate.go)
//	           Construction
//	RS-14 Engram Candidate Construction      (engram.go)
//	RS-15 Governance Handoff                 (handoff.go)
//
// RS-7 resolves the Reasoning Goal for generation from the RS-6 interpretive
// synthesis exactly as produced by the Lens layer (internal/lens — consumed,
// never modified): the synthesis's declared interpretive-aim pin (DG-06
// DP-P8), its lineage digests and its attribution carriage resolve into a
// pinned generation goal. RS-8 resolves the Understanding Strategy that
// governs a generation execution: it pins the canonical Understanding Result
// schema revision (WS-D-UR-01, `ur-1`) and the strategy-declared vocabularies
// (WS-D-UR-01 constraint C6 — no global taxonomy is invented; vocabulary
// governance remains with the strategy configuration estate).
//
// Discipline (binding throughout):
//
//	Conditions, not records: every surface in this package is a runtime
//	  condition (DG-10; WS-D-UR-01 finding UR-F1). The package takes no
//	  store.Store in any stage signature and performs no store reads or
//	  writes; nothing here mints, amends or persists a record.
//	Consumed lineage: RS-7 consumes the RS-6 synthesis and RS-8 consumes the
//	  RS-7 goal exactly as produced — never re-derived, never reopened
//	  (RAT-D-I1). No stage reaches back into the perspective or lens
//	  packages' internals.
//	Fail-closed typed: every absence, divergence or under-specified
//	  declaration is a typed ET-1 refusal (store.ET1) — disclosed failures
//	  (RAT-D-D1/D2), never silent defaults, never coerced values.
//	Determinism (UR-F3): no wall-clock time enters any digest; every digest
//	  is a canonical function of the declared inputs alone — identical
//	  inputs reproduce byte-identical resolutions (INV-8 posture).
//	Attribution: every resolution carries the DP-ID-E attribution and the
//	  DG-08 DP-ID-C provider provenance it inherited — no anonymous
//	  generation stage.
//	Carriage: resolved conditions enter the Understanding Event only through
//	  the ratified event constructors (understandingevent.WithReasoningGoal /
//	  WithUnderstandingStrategy; carriage.go) — no new contract classes, no
//	  record fields of the package's own (register revision 18;
//	  registergen/behaviourgen empty-diff).
//
// Verification estate: RAT-D-G1 (Working Set → Reasoning Goal explainable),
// RAT-D-G2 (goal → strategy attributable), RAT-D-D1/D2 (missing goal /
// strategy disclosed failures), RAT-D-I1 (Perspective → Working Set → Lens →
// Synthesis → Goal integration), RAT-D-G3 (provider execution with preserved
// provenance), RAT-D-D3 (empty provider result — nothing fabricated), the
// RAT-D-F1/F7 refusal postures (provider authority, visibility bypass) and
// RAT-D-I2 (Goal → Strategy → Provider → Result integration) — per the WS-D
// Verification Matrix (ADDENDUM-01) — plus the RS-11 estate per ADDENDUM-05
// (RAT-RS11-G1..G5 · D1..D4 · F1..F5 · I1..I5: proposal generation, lineage,
// attribution, replay, audit reconstruction, disclosed empty estate,
// optional-means-optional confidence, historical replay with drift refusal,
// fabricated-lineage refusal, and the Generation/Governance boundary —
// Proposal ≠ Candidate ≠ Assertion, no promotion path, provider authority
// refused) and the RS-13 estate per ADDENDUM-06/ADDENDUM-08 (RAT-RS13-G1..G6
// · D1..D4 · F1..F5 · I1..I6: candidate construction over the ratified
// WS-B-5-D3 shape, provenance-grade lineage, attribution, replay, audit
// reconstruction, the Proposal → Candidate mapping, disclosed empty and
// minimal-lawful-lineage postures, fabricated-lineage/tampered-estate
// refusal, governance-injection refusal, replay-fabrication refusal and the
// Engram-consumption boundary — Constructed, never Invented; Understanding
// Proposes — Governance Decides) and the RS-14 estate per ADDENDUM-09
// (RAT-RS14-G1..G7 · D1..D5 · F1..F6 · I1..I6: engram candidate assembly
// aggregating the consumed RS-13 estate over the event-carried Perspective,
// Lens, Signal and Confidence lineage — one Engram Candidate per generation
// chain, candidates carried verbatim, evidence lineage consumed without
// de-duplication, complete explainability and end-to-end audit
// reconstruction, disclosed empty and minimal-lawful-lineage and
// explicit-None postures, fabricated-lineage/tampered-estate refusal,
// self-promotion and governance-injection refusal, replay-fabrication
// refusal, provider-authority refusal, full replay-chain byte-identity,
// confidence lineage preservation and the RS-15 governance-handoff boundary
// — Candidate ≠ Engram Candidate ≠ Assertion; the Engram Candidate enters
// governance unchanged, and only governance promotes) and the RS-15 estate
// per ADDENDUM-10 (RAT-RS15-G1..G6 · D1..D4 · F1..F6 · I1..I6: governance
// handoff packaging — one handoff per generation chain, the Engram Candidate
// consumed verbatim (GI-3/GI-4: nothing hidden, nothing modified), the
// complete lineage, attribution and digest pins carried, replay and
// governance-package reconstruction without external state, the complete
// generation chain delivered, disclosed empty/minimal-lawful/historical
// postures, runtime approval/promotion/assertion refusal, fabricated
// governance-metadata refusal, replay-fabrication refusal,
// provider-authority refusal, and the complete integration chain
// Event → Goal → Strategy → Result → Proposal → Candidate → Engram Candidate
// → Governance Handoff with confidence lineage preserved throughout — under
// the disclosed boundary Understanding Proposes — Governance Decides; the
// runtime may package, and only governance may decide (Runtime ≠
// Governance, GI-5); with completion of RS-15 the implemented Understanding
// Runtime chain RS-2..RS-15 is complete, and the post-RS-15 Real-LLM
// checkpoint (ADDENDUM-10 §14) remains the Authority's decision — no
// automatic transition). The Real-LLM hold
// (ADDENDUM-03 §2; ADDENDUM-04 §2) stands and governs RS-9 directly: provider
// execution proceeds through deterministic and local implementations only
// (echo.go, WS-D-UR-01 constraint C5 — the hold does not fork the structure);
// no provider execution, no prompt executed against a real model, no
// external provider contact.
package generation
