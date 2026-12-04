ECOS-F:15 · WS-B-2 · M-B2-1 Milestone Receipt
=============================================

Milestone: M-B2-1 Identity Infrastructure Complete
Workstream: WS-B-2 Identity & Attribution Realisation
Parent act: AUTHORITY-ECOS-F-15-WS-B-2-COMMISSION-01 (+ ADDENDUM-01)
Scope: WS-B-2-D1 Identity Model Realisation
Status: COMPLETE · REVIEW-READY

Deliverables
------------
D1 Identity Model Implementation ....... PASS
   internal/identity/declared.go — DeclaredIdentity{Class, ID};
   Declare(class, id) with typed ET-1 refusals; Ref()/String() mapping
   to store.RecordRef. DG-08 DP-ID-A: identity by declaration, never
   minted; identifiers opaque (ADR-0146 AM-1) — canonical ULID and
   kebab-case corpus forms equally valid; no structure policing.
   IA-01 §15 issuance remains out of contract scope.

D1 Identity Construction ............... PASS
   Declared identity validated at every craft entry:
   CraftCreate (r.ID), CraftSuccessor (successorID — not r.ID, which is
   content-only on the successor path), CraftTombstone (tombstoneID).
   Understanding Event construction (NewEvent / ValidateConstruction)
   already enforces declared identity (DP-ID-A refusals pre-existing).

D1 Identity Validation ................. PASS
   Typed ET-1 contract errors on: empty class, empty/whitespace-only id,
   retired placeholder. The retired F:14 placeholder is now
   single-sourced: identity.RetiredUnderstandingEventPlaceholder is the
   canonical constant; understandingevent.PlaceholderIdentity aliases it
   (import direction identity → store only; no cycle).

D1 Identity Persistence ................ PASS
   Declared identity survives Persist → Resolve → Query → Enumerate →
   reload → ReplayLoad across all three certified providers
   (filesystem · sqlite · postgres).

Acceptance Tests
----------------
RAT-B2-1   Identity Creation ........... PASS
   identity/declared_test.go (declared half) ·
   understandingevent/identity_test.go TestMB21EventIdentityDeclared
   (event half) · operator/identity_test.go
   TestMB21EngramIdentityDeclared (engram-candidate half via craft
   session; persisted record answers to the declared identity exactly).

RAT-B2-1A  Identity Resolution ......... PASS
   TestMB21EventIdentityProviderEquivalence — Resolve returns the
   declared identity; ref = FA-UNDERSTANDING-EVENT/<declared id>;
   ids fa-understanding-event-300/301/302.

RAT-B2-1B  Identity Stability .......... PASS
   Same suite — identity unchanged after provider reload, ReplayLoad
   carries inputs.EventID == declared id; Enumerate surfaces every
   declared identity.

Gates
-----
go test -race (identity · understandingevent · operator) ... PASS
go test ./ ................................................. PASS — 38 packages ALL GREEN
registergen -verify ........................................ PASS (empty diff)
   No register, contract or digest change: M-B2-1 adds no record class,
   field or algorithm.

Evidence (file references)
--------------------------
internal/identity/declared.go
internal/identity/declared_test.go
internal/understandingevent/event.go (PlaceholderIdentity alias)
internal/understandingevent/identity_test.go
internal/operator/craft.go (declared-identity validation at craft entries)
internal/operator/identity_test.go

Findings
--------
New findings: none.
Resolved findings: none.
Carried findings: none.
Disclosed postures:
  1. No identifier-structure policing (DP-ID-A opacity; ADR-0146 AM-1).
     Ambiguous-identity refusal remains M-B2-3 (Runtime Enforcement)
     scope, not M-B2-1.
  2. Derived assertions remain identity-by-containment (DP-ID-D): no
     identity constructor is introduced; promotion stays DG-04-governed.
  3. identity imports store only (admission subpackage already imported
     identity); identity must not import understandingevent or operator
     (they import identity) — cycle checked.
  4. understandingevent.PlaceholderIdentity remains the estate-facing
     name (5 internal uses + public API), aliased to the canonical
     identity-layer constant — one spelling, no behaviour change.
  5. Session-level successor/tombstone paths derive their identities
     (deriveID) and are unaffected; refusal surface exercised at the
     craft functions directly (session test harness confirmed).

Recommendation: PASS
--------------------
Exit criteria met: identity records persist (RAT-B2-1) · identity
survives replay (RAT-B2-1B) · identity remains stable (RAT-B2-1A/B) ·
no anonymous construction path for identity-bearing records · no
register or contract change. WS-B-2-D1 exit criteria satisfied; next
authorised milestone M-B2-2 Attribution Capture Complete (WS-B-2-D2,
DP-ID-E six mandatory attribution fields).

Doctrine compliance: DG-08 (DP-ID-A/D) · DG-03 (DP-UE-E/F placeholder
refusals preserved) · DG-10 (RS-2 construction floor unchanged). No
semantic drift.
