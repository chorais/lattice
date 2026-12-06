# WS-D-UR-01 — Understanding Result Structure Review

**ECOS-F:15 · WS-D Understanding Generation Realisation**

- **Deliverable:** WS-D-UR-01 (ADDENDUM-04 §3)
- **Commission:** AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01 · ADDENDUM-04 (Understanding Result Structure & LLM Output Contract)
- **Prepared by:** Fugue Executor (Zed)
- **Date:** 2026-12-05
- **Status:** EXECUTED · REVIEW-READY — awaiting Authority review and acceptance
- **Execution hold:** HONORED — no Real-LLM validation performed or planned; this review is a deterministic design deliverable executed entirely within the local estate. The ADDENDUM-03 hold and the ADDENDUM-04 §2 supplementary hold both remain in force.

---

## 0. Executive Summary

This review defines the canonical **Understanding Result (UR)** structure for WS-D: a fixed, bounded, structured document emitted by provider execution (RS-9), validated and digested by the runtime (RS-10), transformed into Derived Assertion Proposals (RS-11), Derived Assertion Candidates (RS-13) and Engram Candidates (RS-14), and handed to governance (RS-15) — with **minimal interpretation loss between stages** (ADDENDUM-04 §1).

The central design determinations are:

1. **The UR is a runtime condition, never a new record class.** Register revision 18 stands; no new contract classes are introduced. The UR's persisted carriage is the existing FA-UNDERSTANDING descriptive-content estate (`Understanding Results` / `Understanding Candidates` / `Understanding Signals` blocks) and the FA-UNDERSTANDING-EVENT structured fields that already exist. This honours DG-10 (conditions vs records) and the INV-8-15 absence guarantee (no Engram Candidate staging machinery in the Understanding Artefact class).
2. **The UR schema is the declared element shape of the `Understanding Results` block** — the shape providers must emit, the runtime must validate, and every downstream transform consumes. It is pinned per execution through the Event's Determinism Profile and Replay Metadata, giving byte-identical replay (INV-8-22 posture).
3. **Every field has exactly one owner** from the ADDENDUM-04 §7 categories (Provider-Supplied / Runtime-Supplied / Derived / Governance-Supplied), exactly one replay semantic, and exactly one downstream disposition (consumed, carried, or explicitly temporary) — AC-UR-1..3.
4. **The provider output contract is a single structured document with nine fixed sections** (§5 of ADDENDUM-04), enumerated vocabularies declared by the Understanding Strategy (RS-8), evidence anchored exclusively to admitted working-set record references, and zero free-form prose outside declared string fields — AC-UR-4..5.
5. **Confidence participates; it never decides.** Provider confidence recommendations are optional, disclosed-absence-lawful (DP-DA-G lineage), never promoted, and never govern (D13; DG-06). The Event's Understanding Confidence copy remains authoritative (DP-UE-D); candidate copies remain consumptive (ACM-1..6).
6. **No wall-clock time exists inside the UR.** Generation-time data belongs to the Event's Determinism Profile and Replay Metadata, never to the result document itself — same pinned inputs must yield a byte-identical UR (replay equivalence, RP-1..RP-3 lineage).

---

## 1. Grounding Inventory (Artefacts Consulted)

The review is grounded in the realised runtime estate — every field below exists in code or ratified contract today:

| Artefact | Location | Relevance |
|---|---|---|
| FA-UNDERSTANDING-EVENT contract class | `internal/contract/gen/latticecontracts_gen.go` (`gen.UnderstandingEvent`) | 21 structured fields incl. `ReasoningGoal`, `UnderstandingStrategy`, `UnderstandingProvider`, `InputKnowledge`, `ExternalContext`, `SignalCarriage`, `InputStateReference`, `ConflictRecord`, `OutputEngram`, `CandidateOutputs`, `UnderstandingConfidence`, `DeterminismProfile`, `Provenance`, `Attribution`, `ReplayMetadata` |
| FA-UNDERSTANDING artefact class | `contracts/families/f-ecos-understanding.yaml` (F-ECOS:1) + `gen.Understanding` | Descriptive-content blocks (`Understanding Results`, `Understanding Candidates`, `Understanding Signals`), `Authority` deliberately Text (no Authority StructuredRecord surface), `ReplayPins`, `CanonicalProductionDigest`, `CanonicalInputDigests`; INV-8-15 (no Engram staging machinery), INV-8-21 (no unpinned ambient input), INV-8-22 (byte-identical replay) |
| FA-ENGRAM contract class | `contracts/families/fa-knowledge.yaml` + `gen.Engram` | `PerspectiveIdentity`, `PerspectiveContributors`, `SourceKnowledge`, `UnderstandingEvent`, `LensChain`, `EvidenceReferences`, `SupportingArtefacts`, `InputProvenance`, `SourceLineage`, `DerivedAssertions`, `UnderstandingConfidence` (consumptive copy), `EngramConfidence`, `EngramAcceptanceState`, `Authority`, `ApprovalState` |
| Encapsulated Derived Assertion Candidate shape | `internal/operator/craft.go` (`validateDerivedAssertions`) + fa-knowledge.yaml:992 | Declared candidate shape: `Content`, `Status`, `Producer Confidence Recommendation` (optional; disclosed absence lawful — RAT-B5-2D-2, DP-DA-G), `Lineage{Understanding Event, Produced By, Evidence References}` — mandatory lineage (DP-DA-F), no silent defaulting (PI-1) |
| FA-ASSERTION contract class | `gen.Assertion` | Governance-decided knowledge record: `Statement`, `FactStatus`, `CanonicalConfidence`, `Evidence`, `Provenance`, `Authority`, `DerivedFrom`, `VisibilityClassification` |
| Provider abstraction (F:8 estate) | `internal/understanding/provider.go` | `ProviderIdentity{Provider, ProviderVer, ModelVersion}` (pinned coordinates), `ProductionInput` (pinned: KnowledgeState, Perspective, LensChain, ReasoningGoal, Strategy, Provider, Context), `ProductionOutput{Results, Candidates, Signals}` (descriptive content only), `Producer` interface (deterministic; fail-closed; no fallback producer) |
| Confidence carriage | `internal/understandingevent/confidence.go` | ACM-1..6 read-only view; Absent ≠ 0.0; Event copy authoritative (DP-UE-D), Candidate copy consumptive (`CandidateConfidenceCopy`) |
| Interpretive Synthesis (RS-6) | `internal/lens/synthesis.go` | `Synthesis` condition: lineage digests (Perspective/WorkingSet/Evaluation/IES/Execution), `ReasoningGoal` carriage, rows with `Target`/`Provenance`/confidence figures, interpretation matrix, `HandOff` posture (AC-C2-12) |
| Lens execution estate (RS-5) | `internal/lens/` | IES, conflict register, flow-type execution, replay matrices |
| Event construction surface (WS-B-4) | `internal/understandingevent/construct.go` | `WithReasoningGoal`, `WithUnderstandingStrategy`, `WithUnderstandingProvider`, `WithCandidateOutputs`, `WithDeterminismProfile`, `WithReplayMetadata` — the structured carriers the UR chain populates |
| Craft path (WS-B-5) | `internal/operator/craft.go` | Engram craft consumes the event consumptively; DP-UE-E/F cutover (real Event reference required); attribution all-or-nothing (ER-A4) |

---

## 2. UR-1 — What Fields Constitute an Understanding Result?

The canonical UR is a **single bounded document** with four field groups. Field names are the canonical contract names carried in the `Understanding Results` block elements (map shape), pinned per execution.

### Group A — Result Identity & Lineage (Runtime-Supplied)

| # | Field | Owner | Source | Replay semantics | Downstream |
|---|---|---|---|---|---|
| A1 | `Schema Version` | Runtime-Supplied | Declared UR schema revision (pinned in Determinism Profile) | Pinned; part of replay identity | Carried verbatim into `Replay Pins` |
| A2 | `Result Index` | Runtime-Supplied | 0-based ordinal within the production output's Results block (0-based posture per C2-F3 lens-position precedent) | Deterministic from provider output order | Ordering key for proposal/candidate construction (RS-11/RS-13) |
| A3 | `Understanding Event` | Runtime-Supplied | The producing FA-UNDERSTANDING-EVENT identity | Pinned lineage anchor | Engram `Understanding Event`; DA candidate `Lineage."Understanding Event"` |
| A4 | `Execution Digest` | Runtime-Supplied | RS-5 lens-chain execution canonical digest | Pinned lineage anchor | Engram `Lens Chain` provenance; audit chain |
| A5 | `Synthesis Digest` | Runtime-Supplied | RS-6 synthesis digest consumed by RS-9 | Pinned lineage anchor | Engram `Input Provenance`; audit chain |
| A6 | `Working Set Digest` | Runtime-Supplied | RS-4 working-set digest carried through synthesis | Pinned lineage anchor | Engram `Input Provenance`; evidence-anchor validation |
| A7 | `Provider Key` | Provider-Supplied (declared), Runtime-verified | `ProviderIdentity.Key()` — `provider@version/model`; the runtime refuses an incomplete identity (FM-1 posture) | Pinned replay coordinates | Engram `Provenance`; DA candidate `Lineage."Produced By"` component |
| A8 | `Result Digest` | Derived | Canonical digest over the UR document (content + lineage + schema version) | Recomputed and compared at replay; byte-identical requirement | `CanonicalProductionDigest` estate; audit |

**Group A determinations:** identity is complete by construction — no anonymous result (DP-ID-E posture). No timestamp field exists in Group A or anywhere in the UR: wall-clock generation data is Runtime-Supplied at the Event layer (`Determinism Profile` / `Replay Metadata`), where it does not participate in result-content equivalence. Same pinned inputs → byte-identical UR.

### Group B — Interpretive Content (Provider-Supplied)

| # | Field | Owner | Source | Replay semantics | Downstream |
|---|---|---|---|---|---|
| B1 | `Summary` | Provider-Supplied | Provider output §Summary — bounded scalar string | Verbatim replay; digest input | `Understanding Results` descriptive content |
| B2 | `Findings` | Provider-Supplied | Provider output §Findings — sequence of Finding objects (see §4.2) | Verbatim replay; enumerated classes validated | `Understanding Results`; Engram `Supporting Artefacts` context |
| B3 | `Evidence References` | Provider-Supplied (anchored), Runtime-validated | Provider output §Evidence — sequence of Evidence Statement objects; every reference must resolve to an admitted working-set record reference (`gen.RecordReference`) validated by the runtime against `Working Set Digest` | Verbatim replay; anchor validation is deterministic | Engram `Evidence References`; DA candidate `Lineage."Evidence References"`; FA-ASSERTION `Evidence` (post-governance) |
| B4 | `Reasoning Trace` | Provider-Supplied | Provider output §Reasoning Trace — ordered Reasoning Step objects (ordinal, statement, input anchors) | Verbatim replay; ordinal integrity validated | `Understanding Results`; audit/explanation surface |
| B5 | `Proposed Assertions` | Provider-Supplied, Runtime-validated | Provider output §Proposed Assertions — sequence of Assertion Proposal objects (see §4.4) | Verbatim replay; proposal-shape validation deterministic | RS-11 → RS-13 candidates → Engram `Derived Assertions` |
| B6 | `Proposed Relationships` | Provider-Supplied, Runtime-validated | Provider output §Proposed Relationships — sequence of Relationship Proposal objects (`Type`, `Participants` refs, `Evidence References`, `Rationale`) | Verbatim replay; type vocabulary validated against strategy-declared set | `Understanding Results`; future relationship-candidate consumption (WS-D scope note below) |
| B7 | `Explanation` | Provider-Supplied | Provider output §Explanation — why this result follows from the anchored evidence | Verbatim replay | `Understanding Results`; audit matrix "why" column |

**Group B determinations:** providers supply **interpretive descriptive content only** (B-2/B-3 posture). No field in Group B may carry governance vocabulary as a *decision* — governance-decided fields (`Fact Status`, `Canonical Confidence`, `Visibility Classification`, `Approval State`) are structurally absent from the UR. The reserved-token floor discipline that guards lens/perspective records at Validate/Load is carried into UR validation posture: governance-decision key substrings are refused in provider-supplied sections (see §7 constraint C4).

### Group C — Candidate-Bearing Content (Provider-Supplied; Runtime-Shaped)

The `Proposed Assertions` elements (B5) are the canonical **Derived Assertion Proposal** payload. Each Assertion Proposal object:

| Field | Owner | Notes |
|---|---|---|
| `Content` | Provider-Supplied | The proposed assertion statement (bounded scalar) — becomes candidate `Content` |
| `Proposal Class` | Provider-Supplied | Enumerated from the strategy-declared proposal-class vocabulary (RS-8 pins the set) |
| `Status Recommendation` | Provider-Supplied | Enumerated status-class recommendation from the strategy-declared vocabulary — a recommendation, never a decision (RAT-D-F2/F3 refusal posture) |
| `Producer Confidence Recommendation` | Provider-Supplied, **optional** | Disclosed absence lawful (DP-DA-G; RAT-B5-2D-2); present-but-empty is malformed (WS-B-5-D3 posture); absent remains absent (RAT-D-D5) |
| `Evidence References` | Provider-Supplied (anchored) | Must resolve to admitted working-set references; optional-but-present-validated |
| `Rationale` | Provider-Supplied | Why the anchored evidence supports the proposal (attributable reasoning) |
| `Source Anchors` | Provider-Supplied | Ordinals into `Reasoning Trace` — the derivation path, reconstructable |

**Group C determinations:** Proposal ≠ Candidate ≠ Assertion is structurally preserved: the UR carries *proposals* (provider-authored, governance-free); RS-11 emits proposals as discrete runtime conditions with runtime-assigned proposal identity; RS-13 constructs *candidates* (lineage-complete, validated against the declared candidate shape); only governance (RS-16, outside the runtime) converts a candidate into a *knowledge assertion* (`FA-ASSERTION` with `Fact Status` and `Canonical Confidence` decided).

### Group D — Confidence & Governance Context (Mixed Ownership)

| # | Field | Owner | Source | Replay semantics | Downstream |
|---|---|---|---|---|---|
| D1 | `Confidence Recommendations` | Provider-Supplied, **optional** | Provider output §Confidence Recommendations — per-proposal-index recommendations with basis; absence lawful, absent remains absent | Verbatim replay; presence/absence distinction is deterministic (ACM-4 posture) | DA candidate `Producer Confidence Recommendation`; never into `UnderstandingConfidence` (Event copy authoritative, DP-UE-D) and never into `CanonicalConfidence` (governance, D13) |
| D2 | `Confidence Carriage` | Runtime-Supplied | The Event's Understanding Confidence carriage view (`ConfidenceOf`, ACM-1..6) — present/absent disclosed, never coerced | Pinned read-only | Engram `UnderstandingConfidence` consumptive copy at construction |
| D3 | `Governance Constraint Context` | Governance-Supplied | The declared constraint set the provider operated under (visible-corpus posture, declared vocabularies, prohibited-action list) — recorded as *context the provider was given*, never as a decision | Pinned | `Replay Pins`; audit matrix |
| D4 | `Validation Outcome` | Derived | Runtime validation result over the UR document (schema conformance, anchor resolution, vocabulary membership, shape integrity) | Deterministic recompute | Audit matrix; fail-closed gate before RS-11 |

**Group D determinations:** **Understanding Proposes; Governance Decides.** D1 is the only confidence surface a provider may write, it is optional and non-promoting (RAT-D-F4: confidence never governs outcome). D2 is runtime-read from the Event, never rewritten. D3 is a faithful record of the governance-supplied constraints — it cannot be used by a provider to claim authority (RAT-D-F1 refusal posture). No field in the UR satisfies, replaces or alters a governance decision (INV-8-18 posture carried into the generation layer).

### Explicitly Temporary Fields (AC-UR-3)

| Field | Disposition |
|---|---|
| `Source Anchors` (per proposal) | **Temporary** — consumed at RS-11/RS-13 to build candidate derivation provenance; not persisted beyond candidate `Lineage` |
| `Result Index` | **Temporary as a key** — ordering is consumed at RS-11/RS-13; the resulting candidate identity is what persists |
| `Proposal Class` | **Temporary as vocabulary key** — validated and consumed at RS-11; the candidate's `Status` (strategy vocabulary) is what the candidate shape declares |
| `Validation Outcome` | **Temporary** — audit-gate posture; the gate result is recorded in audit artefacts, not in the persisted UR content |

All other fields map to downstream artefacts (§6 matrix).

### Field-owner totals (AC-UR-1)

- **Provider-Supplied:** B1–B7, Group C proposal fields, D1 — 15 fields.
- **Runtime-Supplied:** A1–A6, D2 — 8 fields.
- **Derived:** A8, D4 — 2 fields.
- **Governance-Supplied:** D3 — 1 field.
- Every field has exactly one primary owner; `Provider Key` (A7) is Provider-*declared* and Runtime-*verified* (the declaration is provider data; the completeness check and pinning are runtime acts).

---

## 3. UR-2 / UR-3 — Direct Provider Output vs Runtime-Derived

**UR-2 (directly from provider output):** the entire Group B interpretive content, the Group C proposal payloads, and D1 — exactly the nine §5 sections of the structured output contract (§4 below). The provider writes nothing else: identity (Group A), lineage digests, digests, validation outcomes, and the Event confidence carriage are structurally outside provider reach. **Provider ≠ Authority** (AC-D-13, RAT-D-F1) is enforced by schema: there is no field a provider can populate that asserts authority, mutates confidence, or creates knowledge.

**UR-3 (runtime-derived):** A8 `Result Digest` (canonical digest), D4 `Validation Outcome` (deterministic validation), the runtime-assigned proposal ordinality at RS-11, and the candidate identities at RS-13. Runtime derivation is deterministic and replayable: recomputation at replay must reproduce identical values (byte-identical posture, INV-8-22 lineage).

---

## 4. The Structured Output Contract (ADDENDUM-04 §5)

### 4.1 Provider response document shape

For LLM providers (the held validation phase), the provider response is **one structured document in a fixed serialization (YAML, UTF-8, canonical key order)** with nine top-level sections in fixed order. No section may be absent — empty-by-declaration is the zero posture; the document is parseable by a fixed schema, requiring **no ad-hoc parsing**:

```yaml
# PROVIDER RESPONSE DOCUMENT — canonical shape (schema version pinned per execution)
schema_version: "ur-1"                    # UR schema revision (A1)
summary: "<bounded scalar string>"        # §Summary
findings:                                 # §Findings
  - ordinal: 0
    statement: "<bounded scalar>"
    finding_class: "<declared vocabulary member>"
    evidence_anchors: [0, 2]              # ordinals into evidence
    rationale: "<bounded scalar>"
evidence:                                 # §Evidence References
  - ordinal: 0
    target: { class: "<record class>", id: "<record id>" }   # admitted working-set reference only
    locator: "<optional bounded locator within the record>"
    quote: "<optional verbatim bounded excerpt — quotation only, never new evidence>"
reasoning_trace:                          # §Reasoning Trace
  - ordinal: 0
    statement: "<bounded scalar>"
    input_anchors: [0]                    # ordinals into evidence
proposed_assertions:                      # §Proposed Assertions
  - content: "<bounded scalar>"
    proposal_class: "<declared vocabulary member>"
    status_recommendation: "<declared vocabulary member>"
    producer_confidence_recommendation: "<optional — omitted key when absent; present must be non-empty>"
    evidence_anchors: [0, 1]
    rationale: "<bounded scalar>"
    source_anchors: [0, 1]                # ordinals into reasoning trace
proposed_relationships:                   # §Proposed Relationships
  - type: "<declared vocabulary member>"
    participants: [ { class: "...", id: "..." }, { class: "...", id: "..." } ]
    evidence_anchors: [0]
    rationale: "<bounded scalar>"
confidence_recommendations:               # §Confidence Recommendations — optional section content
  - proposal_ordinal: 0
    recommendation: "<bounded scalar judgement>"
    basis: "<bounded scalar>"
explanation: "<bounded scalar>"           # §Explanation
```

### 4.2 Structural rules (validated by the runtime, fail-closed typed)

1. **Fixed section set and order** — the nine sections; no additional top-level keys; no missing keys (zero postures render as present-but-empty sequences/scalars — the declared zero-or-more posture of the estate).
2. **Anchoring integrity** — every `evidence.target` must resolve to a record reference admitted in the pinned working set (validated against `Working Set Digest`); dangling anchors are a validation failure (RAT-D-D3 posture: an empty provider result produces no fabricated proposal; an unanchorable claim is refused, never re-anchored).
3. **Quotation-only evidence** — `quote` is quotation of admitted corpus content; a quote that does not appear in the referenced record is a fabrication attempt and is refused (RAT-C1-2-F-series posture carried into generation).
4. **Ordinal integrity** — all anchor ordinals resolve; ordinals are unique per section; 0-based throughout (C2-F3 posture).
5. **Vocabulary membership** — `finding_class`, `proposal_class`, `status_recommendation`, relationship `type` are validated against the strategy-declared vocabularies (RS-8, pinned); out-of-vocabulary values are refused, never coerced.
6. **Optional-means-optional** — `producer_confidence_recommendation` and `confidence_recommendations` may be absent; absent remains absent (ACM-4 posture; RAT-D-D5); present-but-empty is malformed (WS-B-5-D3 posture).
7. **No governance vocabulary as decision** — the provider sections structurally exclude governance-decision fields; the reserved-token floor posture governs at record-carriage boundaries (constraint C4, §7).
8. **Boundedness** — every scalar field is length-bounded by the pinned schema; unbounded prose cannot enter the runtime (bounded-corpus discipline).

### 4.3 What the runtime does with the document (RS-9 → RS-10)

RS-9 (Provider Execution) obtains the document over pinned `ProductionInput`. RS-10 (Understanding Result) validates it (rules above), computes the Result Digest (A8), discloses the Validation Outcome (D4), and exposes the UR as the RS-10 runtime condition — persisted carriage via the existing FA-UNDERSTANDING descriptive blocks and Event structured fields only. **The deterministic echo provider implements the same document shape over the same schema** — the deterministic-first execution path and the future LLM validation path consume one identical contract, so the hold does not fork the structure.

---

## 5. Prompt Quality Requirements (ADDENDUM-04 §6)

### 5.1 Canonical prompt template (skeleton)

The validation-phase prompt is a fixed five-part template, fully reconstructable from pinned inputs:

1. **Preamble** — fixed role/task declaration: produce the UR document per the pinned schema; interpretive content only; no governance claims; no new evidence. (PD-1, PD-4)
2. **Pinned input echo** — the exact `ProductionInput` coordinates: KnowledgeState, Perspective, LensChain (ordered), ReasoningGoal, Strategy, ProviderKey, Context. (PD-2, PD-3)
3. **Admitted corpus excerpt** — the working-set items in IES order, each rendered as `ordinal — record class — record id — content block`; record references only, never mutated content; the corpus is fenced. (PD-2, PD-5; explanation-matrix corpus-ordering posture carried)
4. **Output schema block** — the §4.1 document shape verbatim, with the strategy-declared vocabularies enumerated inline (finding classes, proposal classes, status classes, relationship types). (PD-4)
5. **Prohibitions** — no authority claims; no governance decisions; no confidence invention (recommendations only, optional); no evidence beyond the fenced corpus; no free-form prose outside declared fields. (Provider ≠ Authority; D13; DG-06)

### 5.2 Assessment against the six §6 requirements

| Requirement | Posture of the template |
|---|---|
| **Replayability** | The entire prompt is reconstructable from pinned inputs + pinned vocabularies + pinned schema revision; prompt hash pinned in Event `Replay Metadata` (PD-2 satisfied by construction) |
| **Auditability** | Every response field is either anchored to admitted references or carries declared-class vocabulary; the audit matrix can answer "what did the provider see, what did it claim, what anchors support it" (PD-1) |
| **Determinism** | Fixed template, fixed corpus order, enumerated vocabularies, bounded scalars, no sampling-dependent instructions; prompt wording minimises variation (PD-3); determinism profile carried per execution |
| **Understanding Extraction** | Summary/Findings/Explanation map directly to UR interpretive content (UR-1 readiness: the response transforms into an Understanding Result with no repair) |
| **Candidate Extraction** | Proposed Assertions/Relationships are already in the candidate payload shape (§4.1 §proposed_assertions mirrors the declared candidate shape one-to-one) — extraction is a typed transform, not parsing (AC-UR-4) |
| **Engram Construction** | Evidence anchors → Engram `Evidence References`; lineage fields → Engram `Input Provenance`/`Source Lineage`; proposal lineage → `Derived Assertions` (AC-UR-5; §6 matrix) |

### 5.3 Prompt review and correction pass (ADDENDUM-03 §5/§8 alignment)

- Every validation prompt will be assessed against **PD-1..PD-5** and **UR-1..UR-4** before any Real-LLM run — recorded in **WS-D-LLM-D1 (Prompt Review Matrix)**.
- Every prompt undergoes the **correction pass** (reduce ambiguity, remove contradiction, improve structure, increase replayability and attribution fidelity, without changing meaning) before execution — recorded in **WS-D-LLM-D2**.
- **These deliverables are HELD.** The template above is the design posture for that phase; no prompt has been executed against a real model, and none will be until the Authority lifts the hold with explicit confirmation immediately prior to execution (ADDENDUM-03 §2; ADDENDUM-04 §2).

---

## 6. Candidate Mapping Matrix (ADDENDOM-04 §8)

The complete transform chain — UR field → Derived Assertion Candidate field → Engram Candidate field (→ governance-decided FA-ASSERTION target where the chain terminates):

| Understanding Result field | → RS-11/RS-13 Derived Assertion Candidate field | → FA-ENGRAM field | → FA-ASSERTION (governance-decided) |
|---|---|---|---|
| B5 `Proposed Assertions[].Content` | `Content` | `Derived Assertions[].Content` | `Statement` (after governance decision) |
| B5 `[].Status Recommendation` | `Status` | `Derived Assertions[].Status` | `Fact Status` — **governance-decided**, recommendation never decides |
| B5/C `[].Producer Confidence Recommendation` | *(no candidate field — carried in lineage context)* | `Derived Assertions[]."Producer Confidence Recommendation"` (DP-DA-G; optional) | `Canonical Confidence` — **governance-decided (D13)**; recommendation never promotes (RAT-D-F3) |
| B5 `[].Rationale` + `Source Anchors` | derivation provenance (Lineage context) | `Derived Assertions[].Lineage` context | `Provenance` |
| B3 `Evidence References[]` | `Lineage."Evidence References"` | `Evidence References` | `Evidence` |
| A3 `Understanding Event` | `Lineage."Understanding Event"` (mandatory, DP-DA-F) | `UnderstandingEvent` (DP-UE-F) | `Derived From` (via lineage) |
| A7 `Provider Key` + attribution | `Lineage."Produced By"` (mandatory — no anonymous derivation) | `Attribution` / `Provenance` | `Provenance` |
| B2 `Findings` / B1 `Summary` / B7 `Explanation` | — (descriptive content; not candidate material) | `Supporting Artefacts` context / FA-UNDERSTANDING descriptive blocks | — |
| B6 `Proposed Relationships[]` | relationship-candidate consumption (future WS-D stage work; disclosed below) | `Source Lineage` context | `FA-RELATIONSHIP` chain (post-governance) |
| D1 `Confidence Recommendations` | per-proposal recommendation carriage | `Derived Assertions[]."Producer Confidence Recommendation"` | never — `CanonicalConfidence` is governance-decided |
| D2 `Confidence Carriage` (Event copy) | consumptive copy at construction (DP-UE-D) | `UnderstandingConfidence` | — |
| A4–A6 lineage digests | lineage validation basis | `Input Provenance` / `Source Lineage` / `Lens Chain` | `Provenance` |
| A1 `Schema Version` / A8 `Result Digest` | replay pins | `Lineage` / `Reconstructability` basis | — |
| D3 `Governance Constraint Context` | — | — | — (audit-only) |

**Chain properties:** every candidate field is populated by a typed transform from a UR field — no inference, no repair, no fabrication (PI-1). The candidate shape is exactly the ratified `validateDerivedAssertions` shape; the Engram mapping is exactly the ratified FA-ENGRAM carriage. Governance-decided columns (`Fact Status`, `Canonical Confidence`, `Visibility Classification`, `Approval State`, `Engram Confidence`, `Engram Acceptance State`) are reachable **only** through RS-15/RS-16 — no UR field feeds them directly.

---

## 7. Provider Contract Categories (ADDENDUM-04 §7) — Constraints & Disclosures

Classification summary (every field owned; AC-UR-1):

- **Provider-Supplied (15):** Summary, Findings, Evidence References, Reasoning Trace, Proposed Assertions (and their sub-fields), Proposed Relationships, Explanation, Confidence Recommendations.
- **Runtime-Supplied (8):** Schema Version, Result Index, Understanding Event, Execution Digest, Synthesis Digest, Working Set Digest, Confidence Carriage; Provider Key (provider-declared, runtime-verified).
- **Derived (2):** Result Digest, Validation Outcome.
- **Governance-Supplied (1):** Governance Constraint Context.

**Constraints carried into implementation (C1–C6):**

1. **C1 — Register discipline.** Register revision 18 stands: the UR introduces **no new contract classes**; its persisted carriage is the existing FA-UNDERSTANDING descriptive blocks and FA-UNDERSTANDING-EVENT structured fields. `registergen`/`behaviourgen -verify` must remain empty-diff.
2. **C2 — Condition, not record.** The UR is the RS-10 runtime condition (DG-10); only its declared carriage reaches persistence, through existing classes, as descriptive content (INV-8-15 honoured — no Engram staging machinery in the artefact class).
3. **C3 — Determinism.** The UR document contains no wall-clock time and no ambient input; replay equivalence is byte-identical on pinned inputs (INV-8-21/8-22 posture).
4. **C4 — Reserved-token floor.** The lens/perspective reserved-token floor (confidence/visibility/assertion/authority/fact-status/knowledge-state key substrings refusing at Validate/Load) is a lens/perspective-record posture; the FA-UNDERSTANDING and FA-ENGRAM classes lawfully carry confidence-recommendation content today (`Producer Confidence Recommendation`, DP-DA-G). UR validation will apply the floor discipline at whichever carriage boundaries the estate enforces it — no exemptions will be invented; any boundary conflict discovered at implementation is disclosed, never patched around.
5. **C5 — Deterministic-first providers.** The echo provider lineage implements the identical UR document schema; the LLM validation phase consumes the same contract. The hold does not fork the structure.
6. **C6 — Vocabulary sourcing.** Finding classes, proposal classes, status-recommendation classes and relationship types are **strategy-declared vocabularies** (RS-8, pinned per execution) — the UR does not invent a global taxonomy; vocabulary governance remains with the strategy/perspective configuration estate.

**Disclosures:**

- **RS-12 numbering gap** — the received commission owns RS-7..RS-15 with RS-12 unaddressed; this review does not infer RS-12 content. (Standing disclosure.)
- **ADDENDUM-02 skip (01→03, now 04 present)** — the WS-D addendum chain is 01 → 03 → 04; ADDENDUM-02 is absent from the received estate (disclosed at §128; standing).
- **Relationship-candidate construction** — B6 `Proposed Relationships` maps to the FA-RELATIONSHIP chain, but the ratified candidate machinery received so far covers encapsulated Derived Assertion Candidates (WS-B-5-D3). Relationship-candidate construction surfaces are marked *future WS-D stage work* in the matrix; this review defines the UR carriage only.

---

## 8. Acceptance Criteria Verification (AC-UR-1..6)

| AC | Posture | Evidence |
|---|---|---|
| **AC-UR-1** — Every UR field has an owner | **SATISFIED** | §2 owner table; every field classified Provider/Runtime/Derived/Governance; totals in §7 |
| **AC-UR-2** — Every field has replay semantics | **SATISFIED** | §2 replay-semantics column; C3 determinism posture; byte-identical replay requirement (A8 digest recompute) |
| **AC-UR-3** — Every field maps downstream or is explicitly temporary | **SATISFIED** | §2 downstream column + §6 matrix; four explicitly temporary fields named |
| **AC-UR-4** — Provider output supports automated candidate extraction | **SATISFIED** | §4.1 proposed_assertions mirrors the ratified candidate shape one-to-one; extraction is a typed transform (§6) |
| **AC-UR-5** — Provider output supports Engram construction | **SATISFIED** | §6 matrix: evidence anchors → `Evidence References`; lineage → `Input Provenance`/`Source Lineage`; proposals → `Derived Assertions`; Event/confidence carriage → `UnderstandingConfidence` |
| **AC-UR-6** — Prompts reviewed and corrected before Real-LLM execution | **SATISFIED (design posture) · execution HELD** | §5.3: review (WS-D-LLM-D1) and correction pass (WS-D-LLM-D2) defined and mandated pre-execution; no Real-LLM activity has occurred or will occur before explicit Authority confirmation |

---

## 9. Recommended Implementation Sequence (post-acceptance)

1. **RS-7 Reasoning Goal Resolution** — goal resolution from the synthesis `HandOff`/`ReasoningGoal` carriage into the pinned `ProductionInput.ReasoningGoal`; replayable, attributable.
2. **RS-8 Understanding Strategy Resolution** — strategy resolution pinning the UR schema revision and the declared vocabularies (C6); strategy attributable.
3. **RS-9/RS-10** — echo-provider execution over the UR document schema; runtime validation, digest, disclosure.
4. **RS-11 → RS-13 → RS-14** — proposal emission, candidate construction against the ratified shape, Engram-candidate assembly.
5. **RS-15** — governance handoff with complete lineage.
6. Then, and only on explicit Authority confirmation: the Real-LLM validation phase under ADDENDUM-03/ADDENDUM-04 discipline.

---

*Prepared under the WS-D execution hold (ADDENDUM-03 §2; ADDENDUM-04 §2). No Real-LLM validation was executed, no external provider was contacted, and no prompt has been executed against a real model. Deterministic design deliverable only. Awaiting Authority review and acceptance of the UR structure, provider output contract and structured prompt discipline before RS-7/RS-8 implementation proceeds.*
