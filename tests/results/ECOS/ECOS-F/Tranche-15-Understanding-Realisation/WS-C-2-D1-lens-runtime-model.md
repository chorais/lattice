ECOS-F:15 · WS-C-2 Deliverable D1
Lens Runtime Model
==================

Workstream:  WS-C-2 Lens Chain Execution & Initial Interpretive Synthesis
Parent act:  AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 ADDENDUM-09
Runtime stage: DG-10 RS-5 Lens Chain Execution (owner WS-C-2)
Source:      lattice/internal/lens/lens.go
Status:      COMPLETE · REVIEW-READY · UNCOMMITTED

Posture
-------
The Lens Runtime is the RS-5 execution substrate: a Lens is a declared,
versioned, identity-bearing record (`FA-LENS`) that accretes interpretive
posture over the RS-6 Interpretive Eligibility Set. A Lens influences
interpretation; it never creates truth, knowledge, records, visibility or
governance. The runtime is a condition engine: it performs no store writes
of any kind (verified by the estate-integrity assertions across the whole
RAT-C2 suite).

Identity and participation
--------------------------
- `ClassLens` ("FA-LENS") — the certified class carrier at register
  revision 18 (no new contract classes).
- Version is part of identification in use: a lens resolves as id@version.
- Six-state lifecycle (`Draft, Review, Active, Approved, Superseded,
  Archived`) with participation postures per M-C1-1 finding MC11-F2 carried
  forward:

    Lifecycle          | Participation (execute)        | Participation (replay)
    -------------------+--------------------------------+-----------------------
    Active / Approved  | Production (provisional=false) | Production
    Draft              | Provisional (provisional=true) | Provisional
    Review             | ET-1 refusal (transitions are  | ET-1 refusal
                       | governance acts, ADR-0121 D-9) |
    Superseded/Archived| ET-1 refusal                   | Replay Only +
                       |                                | provisional disclosure

  The active-participation floor is honestly disclosed: an ineligible lens
  never executes, never substitutes.

Loading and resolution
----------------------
- `Load(provider, id)` — provider read, envelope admission, contract
  validation, `Validate`, carriage parse. Typed ET-1 on every refusal.
- `Resolve` — the declared chain steps (Lens, Version, 0-based Position —
  0-based per the standing WS-C-1 disclosure) resolve to loaded lens
  records; a missing or ineligible step refuses (ET-1, E-ENUM-MEMBERSHIP
  grade where applicable).
- Every stage record carries the lens id@version, its composition mode,
  unpacking posture and participation posture — attribution survives the
  whole chain (AC-C2-8; RAT-C2-I3).

Validation floor (PC-2)
-----------------------
`Validate` enforces identity (DP-ID-A non-empty id), non-empty purpose,
non-empty Configuration / Governance Rules / Scope mappings, lifecycle
membership, and the PC-2 reserved-token floor: any Configuration or
Governance Rules key whose normalised form carries a reserved-token
substring — `confidence`, `visibility`, `assertion`, `authority`,
`fact-status`, `knowledge-state` — is refused (ET-1).

  There is NO exemption for lenses. The perspective "Confidence Profile"
  exemption is perspective-only and never extends to the lens estate
  (verified: RAT-C2-F2). Lens records carrying governance surfaces refuse
  at Load (or at provider admission where the admission path rejects
  first) — verified: RAT-C2-F1..F4 refusal scenarios.

Declared boundary preservation (INV-8-20): declared Vocabulary references
are boundary-checked; locator-bearing references never enter the runtime.

What the lens runtime may never do
----------------------------------
- Mutate canonical confidence (RT-7 posture; constraints ride the Request,
  never lens carriage — RAT-C2-F2).
- Expand visibility (RAT-C2-F3).
- Create records, knowledge or assertions (RAT-C2-F1, RAT-C2-I5).
- Bypass governance (RAT-C2-F4).
- Fabricate interpretation state (replay drift refused — RAT-C2-F5, I2).

Deliverable trace
-----------------
- AC-C2-1 (lens execution operational): G2, G3, G7, I1.
- AC-C2-8 (lens lineage preserved): I1, I3.
- AC-C2-9/10/11 (no visibility/confidence/governance bypass): F1–F5.
