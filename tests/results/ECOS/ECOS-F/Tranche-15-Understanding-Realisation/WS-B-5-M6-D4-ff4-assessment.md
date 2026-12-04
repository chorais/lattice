WS-B-5 · M-B5-6 · D4 — FF-4 Assessment
======================================

Milestone: M-B5-6 Contract Fidelity Review (ADDENDUM-05)
Workstream: WS-B-5 Engram Contract Completion
Status: REVIEW COMPLETE — RECOMMENDATION ISSUED · NO BEHAVIOUR ALTERED

FF-4 (OPEN): the dangling-event posture. Current behaviour: an engram
craft whose Understanding Event reference does not resolve in the store is
admitted; `Session.engramLensChain` (internal/operator/session.go) consults
`Store.Exists` and, finding the event absent, yields a present-but-empty
lens chain — a disclosed absence that fails typed at use. It is never
healed or fabricated. Pins: TestMB51DarkDanglingEventEmptyChain ·
TestMB53DarkDanglingEvent.

Posture assessment
------------------
  1. The disclosure is honest. No silent repair, no fabrication, no
     coercion — the posture satisfies PI-1/PI-E1 as implemented and was
     accepted at M-B5-1 (F2: present-but-empty disclosure preferable to
     silent repair) and re-confirmed by the Foundation Validation sweep
     (FD-2, routed here).

  2. The posture is now an anachronism. FF-4 was admitted when the estate
     could not assume every craft carried a resolvable event. That
     assumption no longer holds:
       - WS-B-4 M-B4-6 cut the Understanding Event placeholder over: craft
         refuses the retired placeholder and refuses an empty event
         reference — no event reference means no engram.
       - WS-B-5 M-B5-5 removed the last provenance defaults (Option B
         refuse-and-require, F-MB25-A RESOLVED): every lineage-bearing
         reference is now explicitly supplied or typed-refused.
       - The runtime already performs the `Store.Exists` lookup at craft
         (`engramLensChain`) — the information needed to refuse is already
         consulted and discarded.
     A dangling reference is therefore the only remaining lineage-bearing
     reference admitted without resolution — an inconsistency with the
     refuse-and-require trajectory, not a load-bearing disclosure.

  3. No lawful reverse-order case exists. The doctrine chain is
     Event → Candidate → Engram: the producing event exists before the
     engram that consumptively copies it. A craft against an unresolvable
     event has no compliant producer path.

  4. Migration cost is at its lifetime minimum. No persisted programme
     estate contains dangling event references (the same evidence accepted
     at M-B5-5 DA-25-5); no replay behaviour change is implied.

Recommendation (recommend-only; the Authority determines)
---------------------------------------------------------
RECOMMEND: typed refusal at engram craft of an unresolvable Understanding
Event reference (Store.Exists == false → typed ET-1, consistent with the
established refusal family), replacing the present-but-empty chain
admission at craft.

RETAIN: present-but-empty as a replay-side disclosed absence for records
crafted before the cutover — no such records exist, so the retainment is
defensive only (per M-B5-1-F2: disclosure preferable to silent repair;
replay never heals).

REJECT (not recommended): repair (fabrication — violates PI-1) and
governed resolution (introduces a new governance surface — not authorised
by the commission; no new governance surfaces).

Consequences if adopted: no contract amendment; no register change; the
dangling-event dark-path pins re-pin from disclosed-empty-chain to typed
refusal (mirroring the M-B5-5 re-pin pattern); replay behaviour unchanged;
CLI behaviour unchanged (the refusal surfaces on the same craft path).

This assessment recommends only. No behaviour has been altered by this
review (ADDENDUM-05 §5). The determination is the Authority's.

UNCOMMITTED — rides the next WS-B-5 preservation grant.
