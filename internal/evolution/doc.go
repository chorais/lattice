// Package evolution is the ECOS-F:7:3 re-evaluation foundation runtime
// (S-1..S-7, charter IS-4/IS-5/IS-6): the consumption of persisted
// FF-EVOLUTION-CANDIDATE records through the certified retrieval surfaces,
// their integration with the certified B-11 assessment runtime, candidate
// linkage resolution, re-evaluation input assembly and provenance
// generation, and the persistence of FD-RE-EVALUATION-TRIGGER-AND-OUTCOME-
// RECORDS trigger-event artefacts through the certified Store seam.
//
// The runtime assembles re-evaluation inputs and records the trigger event.
// It never executes re-evaluation: the lifecycle stage (RE-EVALUATE
// execution engine, lifecycle machinery, stimulus, scheduling) is deferred
// to ECOS-F:9 by charter (ECOS-F:7:3 E-3/E-10), and every persisted record
// carries re_evaluation_executed: false in its provenance.
//
// Governance doctrines are enforced as executable constraints:
//
//	Engines Propose, Governance Decides — the runtime assembles inputs and
//	persists a trigger-event record; it grants nothing and decides nothing;
//	Assessment Never Grants — the integrated assessment consumes the
//	certified B-11 surface and produces proposals and digests, never
//	authority;
//	Trust Never Cached — trust postures are enumerated, matched and
//	evaluated at use on every execution (ADR-0134 D-4);
//	Visibility Evaluated At Access — the B-7 ACCESS surface is consumed at
//	the access event this execution performs (ADR-0133 D-3);
//	Schema ≠ Governance — the persisted FD record is a recorded lineage
//	artefact whose Outcome Class carries the closed process outcome
//	"Governance Review" (INV-2: a process outcome decides nothing; INV-6:
//	outcomes carry no authority).
package evolution
