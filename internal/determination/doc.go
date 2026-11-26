// Package determination implements the ECOS-F:7:2 commissioned surfaces of
// B-11 Knowledge Execution & Determinations over the certified substrate
// delivered by ECOS-F:4..6 and ECOS-F:7:1 (field-level contracts; behaviour
// runtime; invocation, enumeration, discovery, query and assessment estates).
//
// Two executable runtime kinds are hosted under the Scoped Runtime Invocation
// Surface:
//
//	propose    — the status-evolution proposal runtime (ECOS-F:7:2 S-3/S-4):
//	             a realised status-bearing subject and a realised evidence
//	             record are consumed at use and one STATUS-EVOLUTION-PROPOSAL
//	             is produced; the proposal is then persisted as an
//	             FF-EVOLUTION-CANDIDATE record — the register's proposal-plane
//	             carrier (charter IS-3/IS-4). Denials persist nothing.
//	determine  — the determination-artefact runtime (ECOS-F:7:2 S-1): a
//	             realised FF-EVOLUTION-CANDIDATE proposal, a governance
//	             decision carried in the request, and the resolved trust
//	             posture are recorded as one FB-GOVERNANCE-RECORDS record
//	             (charter IS-2, F-F determination artefacts). The record is
//	             clerical: it records the authority act that was made in
//	             governance space; it never re-runs the act, never mutates
//	             the proposal and never mutates the subject (ECOS-F:7:0 D-4
//	             stage 6; FB-GOVERNANCE-RECORDS INV-4 read-only record
//	             discipline). Denials persist nothing.
//
// Authority discipline (binding throughout):
//
//	schema definitions, generated contracts, validator generation and
//	register content are consumed, never modified (Register Revision 14
//	is pinned; a register advance fails the executor closed);
//	trust is consumed at use and never cached: postures are enumerated
//	read-only, matched to the subject identity and evaluated through the
//	behaviour runtime per execution — exactly the certified ECOS-F:7:1
//	posture (ADR-0134 D-4); visibility is evaluated at access where a
//	ratified B-7 surface exists and never cached (ADR-0133 D-3);
//	engines propose, governance decides: the runtime produces proposal
//	data and determination records — it never grants status, never
//	advances a record state, never exercises authority of any kind. A
//	determination record is a recorded fact about an act performed in
//	governance space, never a runtime-executed outcome (ECOS-F:7:0 D-3
//	proposal-versus-outcome distinction; charter D-1..D-7);
//	assessment never grants: the proposal plane stops at the persisted
//	candidate. No candidate generation, assessment or re-evaluation
//	machinery is implemented here — evolution-candidate flow remains
//	chartered for ECOS-F:7:3 (ECOS-F:7:2 E-4 interpretation recorded in
//	the deliverables; ECOS-F:7:0 WS-2 planning estate);
//	a denied or structurally non-conforming execution fails content-free
//	or closed: denied executions produce a denial outcome and persist
//	nothing (ADR-0126 posture); structural violations are ET-1; absent
//	realised records are ET-2 degradations, never errors;
//	the outcome is deterministic, timestamp-free and provider-independent:
//	every instant in a request is caller-supplied, and identical requests
//	over identical estates render byte-identical outcomes on every
//	certified provider; re-execution collides fail-closed at the record
//	identity (ET-1) — persisted records are never overwritten.
package determination
