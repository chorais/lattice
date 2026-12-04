ECOS-F:15 · WS-B-3 · M-B3-6 · D2
Governance Explainability Assessment
=====================================

Deliverable: WS-B-3-M6-D2
Milestone:   M-B3-6 Roles & Permissions Acceptance
Parent act:  AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01
Status:      COMPLETE · REVIEW-READY

1. Question
-----------
Can the governance foundation explain itself — what roles exist, who
holds them, what they may do, and why participation was allowed —
through persisted records alone?

2. Assessment
-------------
YES. The estate explains itself at every hop:

  What roles exist?  Declared governance role records are addressable,
  carry their declaration basis, and resolve as ACTIVE current records
  from persisted state alone (G1, G3). Retirement is disclosed, never
  erased (D1).

  Who holds them?  Assignment records attribute both assigner and
  assignee (G3, I4). Multiple attributed chains co-exist in one estate;
  each participation decision authorises for its own actor only (I4),
  so holding cannot be confused across principals.

  What may they do?  The participation trace discloses the consulted
  chain in words: the decision reason carries the principal, the role,
  the operation, and the assignment, binding and permission references
  (G4). Role standing without a permission refuses with a recorded,
  replaying rationale (D3), so the negative answer is explainable too.

  Why was participation allowed?  Because the reason is derived
  exclusively from persisted role, assignment, binding and permission
  records (F6 proves no other input), the explanation is complete
  without external state. It reproduces struct-identically in a fresh
  session opened over the same estate (G4, G5) — the explanation is not
  a narrative, it is a replayable fact.

3. Non-explainable surfaces are also explicit
----------------------------------------------
Where the estate cannot explain, it refuses rather than invents:
absent lineage discloses its absence with no fabricated record
references (D4); unresolvable references refuse typed at the session
boundary (F1, F3); the craft hop refuses absent carriage before any
persistence (F2, F4). There is no silent repair and no default
explanation.

4. Boundary
-----------
Explanation never extends to authentication ("did this principal
authenticate?") — that question remains outside the runtime entirely
(F5, C-B3-3 posture). The runtime explains governance standing, never
identity verification.

5. Conclusion
-------------
Governance explainability: SATISFIED. The foundation answers the five
explanation questions (what / who / which / why / audited-how) from
persisted records alone, with refusals that are themselves explained.
