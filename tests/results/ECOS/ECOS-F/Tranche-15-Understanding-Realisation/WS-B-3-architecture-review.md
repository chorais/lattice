# WS-B-3 Architecture Review — Identity, Authentication, Authorisation and Trust

Authority: ECOS Authority
Act: AUTHORITY-ECOS-F-15-WS-B-3-ARCHITECTURE-REVIEW-01 (Architecture Review and Scope Determination)
Review Date: 2026-12-04
Estates Reviewed: DG-08 · WS-B-2 · DG-10 · Foundation Validation · Chorais governance model · Lattice runtime model (lattice commit `bf66e8e`, all gates green)
Status: REVIEW EXECUTED · REPORT ISSUED · RECOMMENDATION: OPTION C — FOUNDATION-ONLY (Outcome authority remains with the Authority)

---

## 0. Executive Summary

The review answers the central question (§4) **YES**: Roles and Permissions can be implemented now as a stable foundation while authentication, user providers, system providers and trust models remain pluggable and deferred. This is not a compromise — it is the architecture the realised estate already runs.

The decisive structural fact is that the Lattice runtime **never authenticates and holds no issuance authority**. Its entire authority model terminates at three declared surfaces: (1) declared, opaque record identity (DP-ID-A — "F:15 holds no issuance authority; nothing mints, generates or polices identifier structure", `internal/identity/declared.go`); (2) attributed provenance (DP-ID-E attribution roles + DP-ID-C provider-identity-as-provenance-never-authority); (3) governance-configured boundaries evaluated by doctrine-encoded constraints (governance ladder ADR-0117; visibility model ADR-0133; DM-9 governance-first access doctrine ADR-0146). Authentication, identity providers and encryption were never dependencies of this model — deferring them creates **no structural debt**.

What *would* create debt is deferring the **role vocabulary**: WS-C (Perspective Execution) and WS-D (Understanding Generation) will attribute actions to principals. If role names remain free-form strings through those milestones, every persisted attribution record becomes retrofit surface. The review therefore recommends **Option C — Foundation-only implementation**: pin declared, attributed, replayable governance-role vocabulary and governance-action authority boundaries now; defer every mechanism that would mint, verify or encrypt identity.

**Recommendation: Option C.** The original charter's own acceptance doctrine — "Permissions attach to operations, permissions do not attach to meaning" — is exactly the foundation-only boundary, and it is already half-realised in code.

---

## 1. Evidence Base (as realised, cited)

| # | Surface | Evidence |
|---|---|---|
| E1 | Identity by declaration | `internal/identity/declared.go`: `DeclaredIdentity` — class + opaque ID; typed ET-1 refusals for empty class/ID and the retired placeholder (DP-UE-E); "identifiers are opaque (ADR-0146 AM-1) … this package validates none of that structure"; "F:15 holds no issuance authority (DG-08 DP-ID-A; IA-01 §15 issuance is out of contract scope)" |
| E2 | Attribution roles | `internal/understandingevent/construct.go` `Attribution{RequestedBy, ExecutedBy, ReviewedBy, ApprovedBy}`; mandatory-in-full on engram craft (WS-B-2 M-B2-2, DP-ID-E); CLI flags `--requested-by/--executed-by/--reviewed-by/--approved-by` (`cmd/lattice/lifecycle.go`) |
| E3 | Provider identity = provenance | `ProviderIdentity`/`DeterminismProfile` ride the document Provenance mapping; "provider identity is provenance, never authority" (DP-ID-C); `understanding.ProviderIdentity{Provider, ProviderVer, ModelVersion}`; provider leakage absent (FV-5) |
| E4 | Identity ownership | One identity, one owner — competing ownership refused typed (`requireUnownedIdentity`, DG-08 R-B2-2); no anonymous execution paths (AC-FV-3) |
| E5 | Governance-first access doctrine | ADR-0133 visibility model + DM-9 (ADR-0146, accepted AUTHORITY-ECOS-F-12-3-REVIEW-01), instantiated and enforced by `tests/dm9_access_alignment_test.go`: ACA-1 visibility proposes never grants · ACA-2 denials content-free · **ACA-3 no ACL/permission/requester/grant/role identifiers on access-path surfaces** (AST-scanned: `internal/behaviour`, `discovery`, `query`, `registryseam`, `authoritytrust`) · ACA-4 designation ≠ grant · ACA-5 enumeration exposes references not content · ACA-6 evaluation observational. The scan note records that "role" and "grant" legitimately occur in **other planes** (platform deployment roles, ZeroGrant posture names, determination Roles fields) |
| E6 | Governance ladder authority | ADR-0117 fact-status ladder (`internal/behaviour/ladder.go`); `FS-PROMOTION-AUTHORITY` — system processes never assign Authorised/Incontrovertible; `FS-PROMOTION-REASON`; apex law; promotion request→decision handoff traceable (RAT-B2-E2E-4); confidence never decides/promotes (RAT-B5-3F-3/-4) |
| E7 | Declared trust context | `FB-TRUST-POSTURE-RECORD` (ADR-0134, B-6 behaviour: ASSESS/INHERIT/BOUNDARY); Declared Trust Context per LD-6 — "NOT a trust verdict: nothing here determines that any party is or is not trusted"; Strong/Full/Active positive resolution posture |
| E8 | Authority-claim gate | `internal/authoritytrust` — authority claims whose declared provenance chain cannot be answered from the document as received are refused (PR-1, FF-3/FF-9); explicitly "not authorisation, execution permission, capability grant, or federation"; out-of-scope classes accepted unexamined |
| E9 | Registry seam isolation | No remote registry consultation, no federation runtime, no discovery runtime; register pinning fail-closed; `plugins://` reserved with FF-4 at resolution; designation ≠ grant (ACA-4) |
| E10 | Provider estate | Certified providers filesystem/SQLite/Postgres; cross-provider equivalence verified (RAT-B5-7-7); zero encryption machinery anywhere in the estate; Postgres connection string is configuration only |
| E11 | Chorais integration | Chorais is the governance record estate (authority acts, dispositions, programme history); lattice is the runtime; propagation is recorded/scripted, with **no runtime link** between the two estates |

---

## 2. AR-D1 — Identity Architecture Review (AR-1: Identity Provider Model)

**Where do identities originate today?** Nowhere and deliberately: identities are **declared** by the caller (E1). There is no user store of any kind — local, Chorais-hosted or external. `RequestedBy: "requested-by-principal"` in tests is a declared opaque string whose existence is never checked (dangling references are admitted by design; F-MB25-A closed the last default-fabrication path).

**Evaluation of the five options:**

| Option | Classification | Determination |
|---|---|---|
| Local User Store | **Deferred** | A user store implies issuance and credential custody — both outside the runtime's authority model and explicitly premature (Authority intent §9). Nothing in the runtime needs it. |
| Chorais User Store | **Deferred** | Chorais is a governance record estate, not a runtime dependency (E11). Making runtime identity depend on Chorais would invert the governance/runtime relationship and create a remote-consultation channel the registry seam doctrine forbids in spirit (E9). |
| External Provider | **Future Concern** | No deployment shape requires it. When one arrives, it enters through an *attestation* boundary (see below), never by replacing declaration. |
| Federated Providers | **Future Concern** | Federation requires trust exchange and inter-lattice channels that do not exist (E9). Out of scope until such channels are commissioned. |
| Pluggable Provider Architecture | **Optional** | The correct future shape is a **Principal Attestation seam** — a boundary that *attests* that an external party maps to a declared principal — not a provider that mints identities. Recommendation: document the extension point contractually in WS-B-3 (one paragraph of declared doctrine); do not build code. |

**Foundation (already in place):** declared opaque identity + identity-ownership uniqueness + declared-principal vocabulary in attribution. This is the identity architecture; everything else layers onto it.

**Retrofit avoidance:** the single rule that makes every future provider safe is already doctrine: **identity is declared, never minted**. A future provider of any kind can only *attest* to declared identities; it cannot introduce a second identity space. Pinning this rule now (it exists) and keeping the vocabulary declared (WS-B-3 scope) removes the classic provider-lock-in retrofit.

---

## 3. AR-D2 — Authentication Architecture Review (AR-2: Authentication Model)

**Determination: nothing to build. Deferred in full.**

The runtime **attributes; it never authenticates**. There is no authentication surface of any kind in the estate — and this is not a gap, it is the realised model that Foundation Validation verified (FV-5: attribution reconstructed from persisted artefacts alone; AC-FV-3: no anonymous execution paths — "anonymous" in this estate means *unattributed*, not *unauthenticated*).

| Mechanism | Classification | Note |
|---|---|---|
| Password | **Deferred** | Implies a user store and credential custody. Never needed by the runtime model. |
| Token / API Key / Certificate / mTLS | **Deferred** | These authenticate *channels*. The runtime has no inbound channel concept — sessions are opened locally against certified providers (E10). When a network service boundary is ever commissioned (a deployment concern, not a runtime concern), channel authentication belongs to that deployment layer, not to the understanding runtime. |
| Provider-Supplied Identity | **Future Concern** | The one authentication-shaped item with architectural relevance. It must enter as **attestation** (a provider asserts a mapping to a declared principal, recorded as provenance) — never as runtime authentication. The distinction between *attestation-as-provenance* and *authentication-as-authority* should be pinned as doctrine in WS-B-3 without building the mechanism. |
| Future Mechanisms | **Future Concern** | Any mechanism is admissible later under exactly one constraint: it never widens authority. Attestation may *inform* attribution; it may never *substitute* for governance evaluation (authoritytrust gate E8 already refuses unanswerable authority claims). |

**Retrofit avoidance:** the runtime's refusal vocabulary is already authentication-independent (typed ET-1 refusals on missing attribution, ownership conflicts, unresolved references). Adding authentication later cannot change any refusal the estate depends on, because none of them consult credentials. This is the property that makes full deferral safe.

---

## 4. AR-D3 — Delegation Model Review (AR-3: User → Chorais → Lattice)

**What exists:** the attribution chain `Requested By → Executed By → Reviewed By → Approved By` (E2) is already a **chain-of-custody vocabulary** for understanding work: who asked, who executed, who reviewed, who approved — captured mandatory-in-full on engram craft, replayable, attributed, and reconstructable from persisted records (FV-5). Governance acts add a second custody chain: promotion request → decision handoff → recorded basis (E6, RAT-B2-E2E-4).

**Evaluation:**

| Concept | Classification | Determination |
|---|---|---|
| Requester / Executor | **Foundation (exists)** | DP-ID-E attribution roles. WS-B-3 should bind role vocabulary onto these fields (a principal *holds* a declared role; the role is recorded with the attribution), not invent a parallel chain. |
| Acting-As / Acting-Through | **Deferred** | Delegation schemes (one principal acting as another) require an attestation and custody model for the delegation itself. No deployment shape requires it; the attribution chain records *facts of participation*, which is sufficient while execution is single-estate. |
| Chain-of-Custody | **Foundation (exists) + extension in WS-B-3** | Extend the existing custody vocabulary with role attribution; do not build a delegation-protocol layer. |
| User → Chorais → Lattice flow | **Future Concern** | This is a deployment-topology question. Today Chorais and Lattice are integrated by governance records, not by runtime delegation (E11). If a runtime-mediated delegation flow is ever commissioned, it should reuse the attestation posture from AR-D2 and the custody chain from this section. |

**Retrofit avoidance:** because the custody chain is persisted attribution (not session state), any future delegation scheme can be recorded *in the same vocabulary* (e.g. an attributed "acting-through" provenance entry) without re-shaping existing records. The dangerous variant — runtime-enforced delegation tokens — is explicitly **not recommended** and would itself require the attestation seam first.

---

## 5. AR-D4 — Service Identity Review (AR-4: System Identity)

**How do systems identify today?** As declared principals: `understanding-runtime`, `system-process`, `owning-system`, provider identities (`provider-lattice`, `test-provider`) — all declared opaque strings, with provider identity explicitly confined to provenance (E3).

**How do systems authenticate to each other? They do not — because no system-to-system runtime channel exists.** The registry seam forbids remote consultation and federation (E9); providers are local stores; Chorais is not a runtime peer (E11). Every option in §3-AR-4 is therefore evaluated against a channel that does not exist:

| Mechanism | Classification | Note |
|---|---|---|
| API Keys / mTLS | **Deferred** | Channel credentials with no channel. Belongs to a future deployment layer if one is ever commissioned. |
| Trust Exchange | **Future Concern** | Requires inter-lattice or lattice↔provider runtime channels. The registry seam doctrine (fail-closed, register-pinned, no silent fallback) is the correct template for any future exchange; nothing to build now. |
| Capability Tokens | **Future Concern — and doctrine-sensitive** | A capability token is a *grant*. The estate's posture is ZeroGrant-flavoured (E5 note; ZeroGrant evidence machinery exists) and designation ≠ grant (ACA-4). If capability tokens are ever introduced they must ride governance evaluation, not bypass it. Recorded as a boundary, not a plan. |
| Delegated Identity | **Future Concern** | Same posture as Acting-As (AR-D3). |

**Foundation (exists):** declared system principals + provider-identity-as-provenance + provenance-only provider leakage posture (FV-5: provider leakage absent).

**Retrofit avoidance:** system principals are already in the same declared-identity space as human principals. WS-B-3's role vocabulary should be **principal-kind agnostic** (a role binds to a declared principal string; the estate does not distinguish human/system at the model level — the ladder already treats `system-process` as just another actor subject to authority law E6). This keeps future service identity a data matter, not a schema change.

---

## 6. AR-D5 — Roles & Permissions Foundation Review (AR-5 Authorisation + AR-6 Role Model)

This is the core of the review and where the realised estate does most of the work.

### 6.1 What is permissioned today (AR-5)

Permissioning already exists — as **governance-configured boundaries**, enforced by evaluated doctrine constraints rather than granted capability:

- **Operations**: the governance ladder constrains *who may perform which lifecycle operation* — `FS-PROMOTION-AUTHORITY` (system processes never assign Authorised/Incontrovertible), `FS-PROMOTION-REASON`, apex law (E6). This is operation-permissioning, fully aligned with the original charter's "permissions attach to operations".
- **Resources/meaning**: visibility classification governs discovery-time admission (ADR-0133/DM-9, ACA-1..6) — and by doctrine this is **governance-configured, never requester-evaluated**. Understanding Events, Engrams, Perspectives and Assertions are protected *as meaning*: their admission is governed by classification and governance filter, not by who is asking (ACA-3). Any WS-B-3 permission model that attached to meaning would violate the ratified doctrine.
- **Administrative actions**: identity-ownership law (one identity, one owner, E4), retired-placeholder refusal, tombstone craft constraints — all evaluated constraints on administrative surfaces.

### 6.2 What a Role is (AR-6)

**Determination: a Role is a declared, attributed, governance-plane vocabulary term that names a principal's standing to perform governance operations.** Not a secret, not a credential, not a capability container.

| Model | Classification | Determination |
|---|---|---|
| Static Roles | **Foundation** | Roles are declared records (identity by declaration, E1); assignments are attributed governance records (who assigned, on what basis — provenance, replayable). Static, declarative, addressable. This matches the attribution-role vocabulary DP-ID-E already carries ("governance-review", "owning-system" are de facto roles). |
| Dynamic Roles | **Deferred** | Computed/context-dependent roles require evaluation inputs that do not exist and would import requester-evaluation through the back door. |
| Capability-Based Models | **Future Concern** | See AR-D4 capability-token posture: grants require governance-evaluated custody; not now. |
| Role Composition | **Deferred** | Composition is meaningless before multiple roles exist and are load-bearing. Defer without prejudice. |

### 6.3 The central question (§4) — explicit answer

**YES — with a precise formulation.** What can be built now, stably:

1. **Declared role records** in the governance plane (identity by declaration; no issuance; no secrets).
2. **Attributed role assignment** (assignment as provenance-bearing governance records; replayable; ownership law applies).
3. **Governance-action authority binding**: wire the existing ladder authority checks (E6) to declared roles, backward-compatibly — bare actor strings remain valid as declared role names.
4. **Surface bindings** (original charter item): role attribution fields on operator/CLI surfaces, following the DP-ID-E pattern.
5. **Interpretation surface protection** (original charter item): the confidence-never-decides analogue — **roles never decide meaning**. Roles gate who may perform governance acts; they never alter understanding semantics, never influence confidence, never shape interpretation. Enforced the same way RAT-B5-3F-3/-4 is enforced.

What remains pluggable/deferred with zero structural cost: authentication (AR-D2), user/system identity providers (AR-D1/D4), delegation schemes (AR-D3), trust-model evolution (AR-D6), encryption (AR-D6).

**Why this is stable rather than provisional:** the foundation touches only the two surfaces the runtime already owns — declared identity and attributed provenance — and adds vocabulary, not mechanisms. Every deferred mechanism enters later as *attestation* or *deployment-layer* concern without changing persisted contract semantics, provided the four retrofit-avoidance rules (§8) hold.

### 6.4 Doctrine compatibility (binding constraint)

Any WS-B-3 implementation inherits one hard, already-ratified boundary: **ACA-3** — the access-path surfaces (`behaviour`, `discovery`, `query`, `registryseam`, `authoritytrust`) must carry no requester-evaluated ACL/permission/role identifiers (E5). The role foundation lives in the **operator/governance plane** (`operator`, `understandingevent`, lifecycle surfaces), which the DM-9 scan deliberately does not cover ("role and grant legitimately occur in other planes"). WS-B-3 must (a) keep the new role surfaces out of the access-path package set or (b) extend the scan only for governance-plane enforcement code — never reintroduce requester-evaluated access. This is an acceptance criterion for the future commission (D8-AC).

---

## 7. AR-D6 — Trust & Encryption Review (AR-7 + AR-8)

### 7.1 Trust (AR-7)

**What establishes trust today?** Three declared, lineage-verified mechanisms — none of them mutual authentication:

1. **Declared Trust Context**: `FB-TRUST-POSTURE-RECORD` (ADR-0134) — a subject's declared trust level, inherited/bounded through INHERIT/BOUNDARY behaviour; explicitly not a verdict (E7).
2. **Authority-claim lineage**: the authoritytrust gate refuses authority claims whose provenance chain is unanswerable from the document as received (E8) — trust is *answerable lineage*, not attestation.
3. **Designation ≠ grant**: resolution consults authority, never confers it (E9, ACA-4).

**Between whom?**

| Relationship | Classification | Note |
|---|---|---|
| Users ↔ Estate | **Foundation (exists)** | Declared identity + attributed custody; trust = answerable lineage of their acts. |
| Systems ↔ Estate | **Foundation (exists)** | Same; system principals are declared actors under authority law (E6). |
| Providers ↔ Estate | **Foundation (exists)** | Provider identity is provenance; provider trust is the certified-provider list + determinism profile (E3, E10). |
| Systems ↔ Systems / Lattice ↔ Lattice | **Future Concern** | No channels exist (E9). Trust exchange, if ever commissioned, must ride the register-pinned, fail-closed seam template. |

**Classification: Foundation in place; evolution deferred. No new trust machinery is required or recommended for WS-B-3.**

### 7.2 Encryption (AR-8)

**Determination: Future Concern in full. Zero encryption machinery exists or is implied by the runtime model (E10).**

| What | Classification | Note |
|---|---|---|
| Identity | Nothing to encrypt | Identities are declared public vocabulary, not secrets. |
| Authentication material | **Future Concern** | Does not exist (no authn). Encrypting nothing is trivially deferred. |
| Provider credentials | **Deferred (deployment layer)** | Postgres connection strings are configuration; credential custody belongs to the deployment environment, not the runtime contract. |
| Delegation tokens | **Future Concern** | Do not exist (no delegation scheme). |
| Runtime metadata / stored records | **Future Concern** | A storage-security concern. One constraint to record **now** so the future is cheap: if encryption-at-rest is ever added, ciphertext must remain **opaque to the runtime** — record/replay surfaces must never need to decrypt (the runtime reads documents; the store stores them). This is a one-paragraph doctrine note, not work. |

**Retrofit avoidance:** the single recorded constraint above (ciphertext-opaque replay) is the entire encryption retrofit surface. Everything else is deployment-layer.

---

## 8. AR-D7 — Future Workstream Boundary Matrix (§6 Required Outcomes)

| Topic | Foundation | Deferred | Optional | Future Concern |
|---|---|---|---|---|
| AR-1 Identity providers | Declared opaque identity + ownership law (in place) | Local/Chorais user store | Principal Attestation seam — doctrine note only, no code | External/federated providers |
| AR-2 Authentication | None needed — runtime attributes, never authenticates | All channel mechanisms (password/token/key/cert/mTLS) | — | Provider-supplied identity as attestation |
| AR-3 Delegation | Attribution custody chain (in place) + role binding in WS-B-3 | Acting-As/Acting-Through schemes | — | User→Chorais→Lattice delegated flow |
| AR-4 System identity | Declared system principals + provider-as-provenance (in place) | System channel credentials | — | Trust exchange; capability tokens (doctrine-sensitive) |
| AR-5 Authorisation | Governance-action authority (in place, ladder) + role binding in WS-B-3 | Administrative permissioning beyond governance acts | — | Resource-level permissioning (would conflict with ACA — never recommended) |
| AR-6 Role model | Declared static roles + attributed assignment (WS-B-3 scope) | Dynamic roles; role composition | — | Capability-based models |
| AR-7 Trust | Declared Trust Context + authority-claim lineage gate (in place) | Trust evolution for non-existent channels | — | Inter-lattice trust exchange |
| AR-8 Encryption | One doctrine note: ciphertext-opaque replay (record in WS-B-3) | Provider credential custody (deployment layer) | — | Encryption-at-rest machinery |

**Reading of the matrix:** the Foundation column is dominated by surfaces that already exist — confirming that the estate's authority model was built provider/authn/crypto-agnostic from the start. WS-B-3's foundation work is vocabulary + binding, not mechanism.

---

## 9. AR-D8 — Recommended WS-B-3 Scope (Foundation-Only)

**Recommended scope (in order):**

1. **Declared Governance Role model** — a governance-plane role record family (new register class(es), subject to Authority commission and register amendment): roles are declared, addressable, opaque-identified records with no membership secrets and no issuance authority. Identity by declaration (DP-ID-A) applies unchanged.
2. **Attributed role assignment** — assignment records carrying the assigned principal, the assigned role, the assigning principal and provenance (who granted, on what basis). Membership is attributed governance fact, replayable, ownership law applies. Manual membership behaviour precedent exists (FA-COLLECTION membership semantics).
3. **Governance-action authority binding** — bind the ladder's authority checks (`FS-PROMOTION-AUTHORITY` and successors) to declared roles, backward-compatibly: an unbound bare actor string remains valid as a declared role name; governance actions consult *declared role standing*, evaluated as doctrine constraint — never granted capability.
4. **Surface bindings** — role attribution fields on operator/CLI lifecycle surfaces, following the DP-ID-E capture pattern (provenance-grade, mandatory-or-absent-by-contract, never invented).
5. **Interpretation surface protection** — the enforced analogue of confidence-never-decides: **roles never decide meaning**. Roles gate governance acts only; they never alter understanding semantics, never influence confidence, never shape visibility classification, never enter the access-path surfaces (ACA-3 preserved; extend the DM-9 forbidden-stem scan only as described in §6.4).
6. **Pluggable-boundary doctrine notes** (documentation, no code): Principal Attestation seam posture (AR-D1); attestation-vs-authentication distinction (AR-D2); ciphertext-opaque replay constraint (AR-D8 matrix).

**Explicit non-goals:** no user store · no authentication surface · no credential custody · no encryption machinery · no requester-evaluated access control · no federation runtime · no capability grants.

**Proposed acceptance criteria for the future implementation commission:**

- D8-AC-1: roles and assignments are declared, attributed, replayable; reconstructable from persisted records alone.
- D8-AC-2: governance-action enforcement consults declared role standing; system-process authority law unchanged (ladder outcomes byte-identical for existing corpora).
- D8-AC-3: no role/permission identifier enters the DM-9 access-path package set (scan extended as in §6.4 only; existing scan otherwise unchanged and passing).
- D8-AC-4: roles never decide meaning — no role influence on confidence, interpretation, visibility or understanding outcomes (enforced test analogue to RAT-B5-3F-3/-4).
- D8-AC-5: no authentication surface, user store, credential or encryption machinery exists (absence-proof, RAT-B5-2-8 style).
- D8-AC-6: no identity-class drift; role records introduce no new issuance authority (DP-ID-A doctrine intact).

---

## 10. AR-D9 — Recommended Architecture Roadmap

| Stage | Workstream/Concern | Content |
|---|---|---|
| 1 (now) | **WS-B-3 Foundation** | D8 scope §9.1–6. Pins the role vocabulary before WS-C/WS-D attribute actions to principals. |
| 2 | **WS-C / WS-D (accelerated, already authorised)** | Perspective Execution and Understanding Generation consume declared role attribution for execution/review/approval custody. No new identity machinery. |
| 3 | **Future: Principal Attestation** | Only when a real multi-party deployment arrives: an attestation boundary outside the runtime that maps external parties to declared principals, recorded as provenance. Requires a fresh commission; the doctrine note from stage 1 is its seed. |
| 4 | **Future: Deployment security layer** | Channel authentication (mTLS/keys), provider credential custody, encryption-at-rest with ciphertext-opaque replay — deployment-layer concerns, commissioned when deployment shapes demand them. |
| 5 | **Future: Inter-estate trust exchange** | Only if inter-lattice/provider runtime channels are ever commissioned; must ride the register-pinned fail-closed seam template. Capability tokens only under governance-evaluated custody. |

Stages 3–5 are **not owed anything** by stages 1–2: no code, schema or contract dependency runs forward from the foundation to them. That is the definition of a stable pluggable boundary.

---

## 11. §7 Decision Matrix — Explicit Answer with Evidence

| Option | Verdict | Evidence |
|---|---|---|
| **A — Full original implementation** (roles + permissions + surface bindings + protection + boundary enforcement **and** the wider concerns: providers, authn, delegation, trust, encryption) | **Rejected** | Violates Authority intent §9 (no user system, no authn system, no security framework designed prematurely); ACA-3 forbids requester-evaluated access on access-path surfaces; F:15 holds no issuance authority (E1) — a user store would create one; no channels exist for system authn/trust exchange (E9); encryption has no requirement in the estate (E10). Premature mechanism design with real retrofit cost. |
| **B — Reduced implementation** (roles/permissions plus some authn or provider groundwork) | **Rejected** | Any authn/provider groundwork builds mechanism without a consumer; the attestation seam is a doctrine note until a deployment shape exists (AR-D1/D2). Groundwork now would be speculative interface design — the classic retrofit generator. |
| **C — Foundation-only implementation** | **RECOMMENDED** | Pins the role vocabulary and governance-action binding before WS-C/WS-D generate attribution data (avoids the one real retrofit: vocabulary churn in persisted records); aligns with the original charter's acceptance doctrine ("permissions attach to operations, not meaning"); adds zero mechanisms, zero credentials, zero grants; preserves ACA-3/4 and DP-ID-A unchanged; all deferred concerns enter later as attestation/deployment-layer without contract change (§10). |
| **D — Merged into later workstreams** | **Rejected** | Deferring role vocabulary past WS-C/WS-D means those milestones attribute actions to free-form strings; retrofitting declared roles afterwards would churn persisted attribution records and replay estates — exactly the future-retrofitting §1 of the commission asks to avoid. |

**Answer: Option C — Foundation-only implementation.**

---

## 12. §8 Acceptance Answers (unambiguous form)

- **What should WS-B-3 implement now?** Declared governance roles; attributed role assignment; governance-action authority binding (backward-compatible with actor strings); surface bindings on operator/CLI surfaces; interpretation-surface protection (roles never decide meaning); pluggable-boundary doctrine notes. Nothing else.
- **What should remain pluggable?** The principal-attestation boundary (future identity/authn providers) — doctrine-noted, not coded; the deployment security layer (channel authn, credentials, encryption); trust evolution for channels that do not exist.
- **What should be deferred?** All authentication mechanisms; user/system identity stores; delegation schemes (Acting-As/Acting-Through); dynamic roles and role composition; capability tokens; encryption machinery.
- **How do we avoid future retrofitting?** Four standing rules, all already doctrine or trivially pinnable now: (1) identity is declared, never minted — future providers only attest to declared principals; (2) role vocabulary is pinned now as declared, attributed records — WS-C/WS-D attribution data is forward-compatible; (3) authority remains evaluated declared constraint, never granted capability (ZeroGrant/designation-≠-grant posture); (4) no authentication or crypto assumption enters any persisted contract; if encryption arrives, ciphertext is opaque to replay.

---

## 13. Findings Register

| ID | Class | Disposition | Routing |
|---|---|---|---|
| F1 | ARCHITECTURAL FACT | The runtime holds no issuance authority and never authenticates — verified (E1, and absence of any authn surface) | None — foundational posture, retained |
| F2 | ARCHITECTURAL FACT | Governance-first access doctrine (ACA-1..6) already forbids requester-evaluated access on access-path surfaces — enforced by test (E5) | None — binding constraint on WS-B-3 (D8-AC-3) |
| F3 | ARCHITECTURAL FACT | The ladder already realises operation-level permissioning (E6); the original charter's "permissions attach to operations" is half-realised | WS-B-3 binds roles to it (D8 scope §9.3) |
| F4 | DOCTRINE ALIGNMENT | Original WS-B-3 charter acceptance ("permissions attach to operations / do not attach to meaning") is exactly the foundation-only boundary | Adopted as the recommended scope's north star |
| F5 | BOUNDARY RECORD | Capability tokens are grant-shaped and doctrine-sensitive (ZeroGrant posture; designation ≠ grant) | Future Concern; requires fresh commission + governance-evaluated custody |
| F6 | CONSTRAINT RECORD | Ciphertext-opaque replay is the entire encryption retrofit surface | One doctrine note in WS-B-3; machinery deferred |
| F7 | PROCESS OBSERVATION | Chorais↔Lattice integration is governance-record-based with no runtime link (E11) — "Chorais User Store" would invert the governance/runtime relationship | Deferred; noted for any future deployment-shape commission |

No IMPLEMENTATION DEFECT, CONTRACT DEFECT, GENERATION DEFECT or SEMANTIC DRIFT findings. This is a scope-determination review; it proposes, it does not alter behaviour.

---

## 14. Recommendation to the Authority

Record the WS-B-3 Architecture Review as **executed with recommendation: Option C — Foundation-only implementation**, per AR-D8 (§9) and the decision matrix (§11). The Authority is invited to either amend/commission WS-B-3 on the recommended scope or return the review for amendment. No implementation has been performed; no contract, register or runtime surface has been changed by this review.

*Outcome authority remains exclusively with the Authority.*
