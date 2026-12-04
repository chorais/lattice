WS-B-3 · M-B3-5 · D6
WS-B-3 Replay & Audit Report
============================

Milestone deliverable: WS-B-3-M5-D6 (AUTHORITY-ECOS-F-15-WS-B-3-
COMMISSION-ADDENDUM-05 §4)
Scope: consolidated verification of the complete Option-C governance
estate — Role, Role Assignment, Authority Binding, Operation Permission
— collectively (ADDENDUM-05 §2). No new contract, no new runtime
behaviour, no new governance mechanism.

Executive summary
-----------------
The WS-B-3 governance foundation is replayable, auditable, attributable,
deterministic and governable using persisted records alone. Seventeen
test functions (one per mandated acceptance test, ADDENDUM-05 §6-8) pass
against the unmodified runtime; all ten acceptance criteria
(AC-B3-5-1..10) are satisfied. The governance chain

  Role → Assignment → Authority Binding → Operation Permission →
  Participation Decision

is reconstructable hop-by-hop from persisted documents, refusals replay
as first-class governance outcomes, lineage corruption is detected and
refused typed at two tiers, no in-place mutation path exists, and the
WS-S boundary remains intact.

Core questions (ADDENDUM-05 §3)
-------------------------------
B35-Q1  Role lineage replay?              YES (D1; RAT-B3-5-1, -5D-1)
B35-Q2  Assignment lineage replay?        YES (D2; RAT-B3-5-2, -5D-2)
B35-Q3  Authority lineage replay?         YES (D3; RAT-B3-5-3, -5D-4
        severance)
B35-Q4  Permission lineage replay?        YES (D4; RAT-B3-5-4, -5D-3)
B35-Q5  Participation decisions
        reconstructable from persisted
        records alone?                    YES (RAT-B3-5-5, -5-6, -5-7,
        -5-8; authorised and refused decisions struct-equal across
        fresh sessions)
B35-Q6  Entire governance chain auditable
        without external state?           YES (D5; RAT-B3-5-8 hop-by-hop
        reconstruction — identity, attribution, timestamp, lineage and
        source determination present at every hop)

Acceptance test matrix (ADDENDUM-05 §6)
---------------------------------------
RAT-B3-5-1  Role replay                        PASS
RAT-B3-5-2  Assignment replay                  PASS
RAT-B3-5-3  Authority Binding replay           PASS
RAT-B3-5-4  Operation Permission replay        PASS
RAT-B3-5-5  Participation Decision replay      PASS
RAT-B3-5-6  Governance chain replay            PASS
RAT-B3-5-7  Cross-provider replay equivalence  PASS
RAT-B3-5-8  Governance lineage reconstruction  PASS

RAT-B3-5-7 detail: provider identity is provenance, never authority
(DP-ID-C). It is refused at the authority-bearing craft surfaces
(binding, permission — typed ET-1), never enters the attribution
carriage (role, assignment — two crafts differing only in
ProviderIdentity render byte-identical documents modulo the declared
identity), and the complete chain replays identically when the estate is
carried across store providers (filesystem → sqlite import), with the
participation decision identical in the imported estate.

Dark-path matrix (ADDENDUM-05 §7)
---------------------------------
RAT-B3-5D-1  Retired Role replay        PASS — RETIRED state replays from
             persisted records alone; DEL-3 refusal against new
             assignments ("a retired role can no longer receive
             assignments (DEL-3)")
RAT-B3-5D-2  Retired Assignment replay  PASS — retired assignment
             contributes no role standing; participation refused; refusal
             replays identically
RAT-B3-5D-3  Refused Participation
             replay                     PASS — binding-without-permission
             posture (RAT-B3-4D-1) refuses with disclosed reason; refusal
             replays identically
RAT-B3-5D-4  Missing Governance Link
             replay                     PASS — retired binding severs the
             permission's governance link; participation refused; DEL-3
             refusal against new permissions ("a retired binding can no
             longer be realised by an operation permission")

Failure matrix (ADDENDUM-05 §8)
-------------------------------
RAT-B3-5F-1  Lineage corruption         PASS — two retirement records
             binding one identity, seeded through the raw certified store
             (TestReadPathConflictDetection precedent), are detected at
             two tiers: session construction (topology enumeration) and
             the read path (repository layer CurrentOf) both refuse typed
             F11-DEL-CONFLICT (INV-11-3). Replay never resolves
             arbitrarily.
RAT-B3-5F-2  Authority fabrication      PASS — binding update without a
             Supersedes declaration refused typed, UPS-9 disclosed
RAT-B3-5F-3  Permission mutation        PASS — permission update without a
             Supersedes declaration refused typed, UPS-9 disclosed
RAT-B3-5F-4  Role assignment mutation   PASS — assignment update without a
             Supersedes declaration refused typed, UPS-9 disclosed
RAT-B3-5F-5  Authentication semantics   PASS — persisted documents of all
             four governance classes carry no forbidden
             authentication/credential/capability content; provider
             identity refused at authority-bearing surfaces; confidence
             refused at the permission surface; no capability-grant or
             authentication behaviour exists

Acceptance criteria (ADDENDUM-05 §9)
------------------------------------
AC-B3-5-1   Role replay complete.                 SATISFIED
AC-B3-5-2   Assignment replay complete.           SATISFIED
AC-B3-5-3   Authority replay complete.            SATISFIED
AC-B3-5-4   Permission replay complete.           SATISFIED
AC-B3-5-5   Participation decisions replayable.   SATISFIED
AC-B3-5-6   Governance chain auditable.           SATISFIED
AC-B3-5-7   No lineage gaps.                      SATISFIED
AC-B3-5-8   No authority fabrication.             SATISFIED
AC-B3-5-9   No requester-evaluated access path.   SATISFIED
AC-B3-5-10  WS-S boundary remains intact.         SATISFIED

Architecture verification checklist
-----------------------------------
  Governance
    Role bindings replay              YES (RAT-B3-5-3)
    Bindings attributed               YES (RAT-B3-5-8 hop 3)
    Bindings replayable               YES (fresh-session byte-identical)
    Bindings auditable                YES (D5 matrix)
    No authority fabrication          YES (RAT-B3-5F-2)
  Runtime
    Provider never decides            YES (RAT-B3-5F-5; RAT-B3-5-7)
    Confidence never decides          YES (confidence refused at
                                      permission craft)
    Identity never decides            YES (no authentication surface)
    Role assignment never decides     YES (assignment + binding +
                                      permission necessary — RAT-B3-5D-3)
    Authority traceable               YES (decision discloses consulted
                                      refs)
    Authority replayable              YES (RAT-B3-5-5/-6)
  Architecture
    WS-S boundary preserved           YES (AC-B3-5-10; F-5)
    No authentication introduced      YES
    No trust mechanism introduced     YES
    No identity-provider dependency   YES

Verification gates
------------------
  go vet ./...                          PASS
  gofmt -l internal cmd tests           2 baseline flags only
  go test ./...                         PASS (38 packages)
  go test -race ./...                   PASS
  go test ./tests/ -run TestDM9         PASS
  go run ./cmd/registergen -verify      PASS (empty diff; register stays
                                        at revision 18)
  go run ./cmd/behaviourgen -verify     PASS (empty diff, 0 orphans)

Disclosures
-----------
1. Retirement carrier at test level: RAT-B3-5D-1/-2 and the severance in
   RAT-B3-5D-4 exercise retirement through the repository tombstone
   carrier (Layer.Retire) with the target class's full governance
   carriage, because the operator retire surface does not supply
   governance carriage for the governance classes (M-B3-1 D4 disclosure,
   unchanged). Existing runtime surface, exercised at test level — no
   new runtime behaviour.
2. Lineage-corruption seeding: RAT-B3-5F-1 seeds through the raw
   certified store surface outside the layer (documented
   TestReadPathConflictDetection precedent); the layer's admission
   surface refuses retirement markers (DEL carrier rule). The raw/layer
   asymmetry is exactly what read-path conflict detection exists to
   catch.
3. New Role Creation Guide: produced as D7 (ADDENDUM-05 §10), the
   mandatory input to future WS-C, WS-D, WS-E and WS-S work.

Conclusion
----------
M-B3-5 may be marked COMPLETE · REVIEW-READY. The governance chain is
fully replayable and auditable from persisted records alone; the
ADDENDUM-05 §11 acceptance gate is satisfied on every mandated element,
including the Role & Permission Reference Catalogue (D7).
