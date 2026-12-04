ECOS-F:15 · WS-B-2 · M-B2-3 Milestone Receipt
=============================================

Milestone: M-B2-3 Runtime Enforcement Complete
Workstream: WS-B-2 Identity & Attribution Realisation
Parent act: AUTHORITY-ECOS-F-15-WS-B-2-COMMISSION-01 (+ ADDENDUM-01)
Scope: WS-B2-D4 Runtime Attribution Enforcement
Status: COMPLETE · REVIEW-READY

Deliverables
------------
D4 Anonymous Refusal .................... PASS
   The operator runtime boundary refuses an understanding-artefact
   craft that carries no attribution: typed ET-1
   (engram-attribution/Attribution) disclosing anonymous creation;
   nothing persisted (internal/operator/attribution.go,
   requireEngramAttribution — M-B2-2 estate, now pinned as milestone
   evidence). The event runtime floor refuses an unattributed event at
   RS-2: ValidateConstruction refuses the empty Attribution mapping
   typed (internal/understandingevent/construct.go);
   Attribution.Validate() refuses the empty set with "no anonymous
   execution" disclosed. CLI surface: `lattice engram create` without
   attribution flags refuses typed.

D4 Ambiguous Identity Refusal ........... PASS
   New enforcement at the operator runtime boundary
   (internal/operator/session.go, requireUnownedIdentity): a craft
   whose declared identity is already owned by an existing record is
   refused before any craft or admission work — typed ET-1
   (identity-ambiguity/Id) disclosing competing ownership ("one
   identity, one owner"; DG-08 R-B2-2; IA-01 §9.3 duplicate
   discipline; ADR-0133 D-9 ambiguous determinations deny). The owning
   record is byte-for-byte unchanged after the refused rival craft.
   Blank principals (whitespace-only attribution values) are refused
   as unaccountable with the role named — present-but-blank answers
   neither "who is this?" nor "who did this?".

D4 Missing Attribution Refusal .......... PASS
   Each DP-ID-E field omitted in turn (other five set) is refused
   typed, naming the missing field: the four roles via
   Attribution.Validate() (operator attributionOf → event-layer
   validator), provider identity / determinism profile via
   craftProvenanceOf. Event half: ValidateConstruction refuses
   incomplete role sets at the floor. Nothing persisted for any
   refusal.

Acceptance Tests
----------------
RAT-B2-3    Anonymous Refusal ............ PASS
   TestMB23AnonymousRefusal (operator): anonymous engram craft → typed
   ET-1 disclosing anonymity, zero persistence; empty event attribution
   → typed ET-1. Event half: TestMB23RuntimeAnonymousRefusal —
   ValidateConstruction on a bare NewEvent refuses typed, disclosing
   Attribution (RS-2 floor).

RAT-B2-3A   Ambiguous Identity Refusal ... PASS
   TestMB23AmbiguousIdentityRefusal: owning craft succeeds; rival
   craft on the same identity → typed ET-1 identity-ambiguity ("already
   owned"); owning record byte-identical after refusal; whitespace-only
   Executed By → typed ET-1 naming the role. Event half:
   TestMB23RuntimeMissingAndBlankRefusals — blank principals refused
   with the role named.

RAT-B2-3B   Missing Attribution Refusal .. PASS
   TestMB23MissingAttributionRefusal: six-path matrix (each DP-ID-E
   field omitted in turn) → all typed ET-1, all name the missing field,
   zero persistence.

Gates
-----
go vet ./ ................................................. PASS
go test -race (identity · understandingevent · operator) .. PASS
go test ./ ................................................ PASS — 38 packages ALL GREEN
registergen -verify ....................................... PASS (empty diff)
   No register, contract or digest change: enforcement is refusal
   posture only; no record class, field or algorithm was added.

Evidence (file references)
--------------------------
internal/operator/session.go
   (requireUnownedIdentity — ambiguous identity refusal at the runtime
   boundary; Create enforcement ordering)
internal/operator/attribution.go
   (anonymous + missing attribution refusals — M-B2-2 estate)
internal/operator/enforcement_test.go
   (TestMB23AnonymousRefusal · TestMB23AmbiguousIdentityRefusal ·
   TestMB23MissingAttributionRefusal)
internal/understandingevent/construct.go
   (Attribution.Validate; ValidateConstruction floor)
internal/understandingevent/enforcement_test.go
   (TestMB23RuntimeAnonymousRefusal ·
   TestMB23RuntimeMissingAndBlankRefusals)
cmd/lattice/lifecycle.go
   (CLI attribution flags — anonymous CLI craft refuses typed)

Findings
--------
New findings: none.
Resolved findings: none.
Carried findings: none.

Disclosed postures:
  1. Enforcement ordering preserved: identity ownership → identity
     declaration (DP-ID-A) → DP-UE event checks (DP-UE-F/E) → DP-ID-E
     attribution. The ownership check defers to the DP-ID-A declaration
     refusal for ill-formed identities (empty/whitespace id) so the
     M-B2-1 refusal disclosures are unchanged; the M-B4-6 cutover
     precedence is untouched (cutover tests pass unmodified).
  2. Ambiguous identity is enforced at the operator runtime boundary
     (Session.Create) where competing ownership is first observable;
     deeper admission layers retain their own fail-closed duplicate
     discipline (IA-01 §9.3) as defence in depth. Import
     (CreateDocument) is intentionally untouched — its PRESENT-IDENTICAL
     idempotency is the import round-trip contract (E2E-10), not a
     craft path.
  3. Whitespace-only attribution values are classified as missing (the
     role is named in the refusal), not as a separate ambiguity class:
     a blank principal is unaccountable, which is the same failure to
     answer "who did this?".
  4. Ambiguity scope: R-B2-2 "multiple identities competing for
     ownership" is realised as competing ownership of a declared record
     identity. Cross-class identity reuse is not ambiguous (the record
     reference is class-scoped). Attribution-role value collisions
     (the same principal in two roles) are not ambiguous — one
     principal may legitimately request and execute.
  5. The anonymous/missing refusal surfaces themselves were realised in
     M-B2-2; M-B2-3 pins them as milestone evidence and adds the
     ambiguous-identity enforcement — completing the three refusal
     deliverables of WS-B2-D4.

Recommendation: PASS
--------------------
Exit criteria met: anonymous execution refused typed at operator and
event runtime boundaries (RAT-B2-3) · ambiguous identity refused typed
with the owner preserved byte-for-byte (RAT-B2-3A) · missing
attribution refused typed naming the missing field, all six DP-ID-E
paths (RAT-B2-3B) · every refusal is typed ET-1 with the rule and field
disclosed · every execution is attributable: no anonymous, ambiguous or
under-attributed craft reaches persistence · no register or contract
change · `go test ./...` 38 packages ALL GREEN. WS-B2-D4 exit criterion
satisfied — every execution is attributable. Next authorised
milestone: M-B2-4 Provider Integration Complete (WS-B2-D5).

Doctrine compliance: DG-08 (DP-ID-A declaration precedence preserved ·
DP-ID-C provenance-only · DP-ID-E enforcement) · DG-03 (DP-UE-F/E
refusal precedence preserved) · DG-10 (RS-2 construction floor refusal
pinned; RS-14 chain unchanged). No authority leakage, no semantic
drift, no silent dropping: every refusal is typed and disclosed.
