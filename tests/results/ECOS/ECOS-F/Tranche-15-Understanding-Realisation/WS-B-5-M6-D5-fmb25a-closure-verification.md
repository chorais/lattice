WS-B-5 · M-B5-6 · D5 — F-MB25-A Closure Verification
====================================================

Milestone: M-B5-6 Contract Fidelity Review (ADDENDUM-05)
Workstream: WS-B-5 Engram Contract Completion
Status: VERIFICATION COMPLETE — OPTION B CORRECTLY IMPLEMENTED · NO GAPS

Question (ADDENDUM-05 §5): is Option B implemented correctly — any runtime
substitutions remain? any hidden defaults remain? any migration instability
remain?

Runtime substitutions
---------------------
NONE. Fresh full-repo grep (2026-12-04) for `fa-perspective-000` /
`fa-assertion-000` across `internal/` and `cmd/`:

  internal/operator/craft.go:57,239-240     refusal/comment disclosure text
  internal/operator/attribution.go:82-99    refusal disclosure text
                                            (requireEngramLineageRefs, CA-25-2/3)
  cmd/lattice/lifecycle.go:10               required-flags doc comment
  internal/restart/determination.go:110-132 restart seed sample identifiers
                                            (corpus seeds, out of scope per
                                            WS-B-5-M5-D1 survey classification)
  internal/behaviourgen/generate.go:407     behaviourgen sample edit base
                                            (generated estate, out of scope)

Every hit is a refusal disclosure, a doc comment, or a classified
sample-identifier surface. The two production substitution sites removed at
the M-B5-5 cutover (craft.go PL-1/PL-2) remain removed. No code path
substitutes a lineage-bearing reference.

Hidden defaults
---------------
NONE. `requireEngramLineageRefs` (attribution.go:89-103) runs on the engram
craft path after the DP-ID-E attribution mandate (refusal precedence
identity → event → attribution → lineage references, disclosed posture);
the engram tombstone path refuses a lineage-less target rather than
substituting (craft.go CraftTombstone, CA-25-1); the CLI requires
`--perspective`/`--knowledge` and the refusal propagates to `lattice engram
create` (dark-corpus pinned in TestLifecycleDarkCorpus). Blank/whitespace
refs are treated as absent (M-B2-3-F3 posture). Session.Update is closed
for engrams (UPS-9) — no successor path bypasses the craft floor.

Test pins (re-run green this session)
-------------------------------------
  TestMB55CraftRefusesDefaultProvenance   typed ET-1 on missing
                                          PerspectiveRef / KnowledgeRef;
                                          nothing persisted
  TestMB54DarkMissingPerspective          event explicit-None retained;
                                          engram refusal typed; no FA-
                                          PERSPECTIVE fabricated
  TestMB46EngramTombstoneCarriesReal...   tombstone carries the retired
                                          record's own recorded refs;
                                          tombstone-without-refs refusal
  TestLifecycleDarkCorpus                 CLI refusal propagation
  FV-D7 / FV-D8                           matrix rows amended (dated
                                          UNCOMMITTED notes)

Migration stability
-------------------
STABLE. No persisted programme estate contains records requiring migration
(Authority determination DA-25-5, accepted); replay behaviour unchanged
(CA-25-5 — replay consumes recorded provenance only); no contract amendment
required (CA-25-6 — `registergen -verify` PASS empty-diff re-run this
session).

Verdict
-------
Option B is implemented correctly and completely. CA-25-1..6 remain
satisfied; F-MB25-A remains RESOLVED · CLOSED. No residual substitution,
no hidden default, no migration instability. AC-CF-7 SATISFIED.

UNCOMMITTED — rides the next WS-B-5 preservation grant.
