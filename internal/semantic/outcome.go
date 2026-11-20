// Package semantic implements the ECOS-F:5:1 Layer-2 invariant engine
// (ECOS-F:5 charter B-1; chartered work unit ECOS-F:5:1).
//
// Layer allocation (ADR-0140 D-5; G-7 Layer-2 Validation Posture Amendment):
// the engine is a Layer-2 Semantic Evaluation surface. It evaluates meaning —
// invariant semantics, routed field-type obligations (OBS-4:3-C merged with
// OBS-4:4-C; TemporalInstant ISO-8601 semantics), corpus-level uniqueness and
// ghost-identifier conditions — over realised (contract-conformant) records.
// It never alters structural truth:
//
//	schema definitions, generated contracts, validator generation and
//	register content are consumed, never modified;
//	layer-1 admission policy is never altered, weakened or substituted —
//	evaluation presupposes contract conformance and fails closed otherwise;
//	the engine issues proposals and observations only. Governance outcomes
//	are never granted (Schema ≠ Governance; Engines Propose, Governance
//	Decides).
//
// Every outcome carries its owning rule identity and authority lineage so
// evaluation evidence is traceable to the register, the behaviour inventory
// (ECOS-F:5:0 D-1) and the routed-obligation reconciliation (ECOS-F:5:0 D-3).
package semantic

import (
	"bytes"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// OutcomeKind is the evaluation outcome taxonomy. The taxonomy is closed:
// no other outcome kind exists (ECOS-F:5:1 S-1 fail-closed semantics).
type OutcomeKind string

const (
	// OutcomePass — the surface was evaluated and holds.
	OutcomePass OutcomeKind = "PASS"
	// OutcomeViolation — the surface was evaluated and is breached. A
	// violation is a semantic finding (a proposal for governance review);
	// the engine never applies any consequence.
	OutcomeViolation OutcomeKind = "VIOLATION"
	// OutcomeNotEvaluable — evaluation was withheld for the surface; the
	// surface and its destination are recorded. Never success-shaped.
	OutcomeNotEvaluable OutcomeKind = "NOT-EVALUABLE"
	// OutcomeFailClosed — the engine refused evaluation. Evaluation
	// presupposes a realised record; refusal is recorded, never silent
	// (fail-closed engine posture).
	OutcomeFailClosed OutcomeKind = "FAIL-CLOSED"
	// OutcomeObservation — a condition was observed and reported as a
	// proposal (ghost identifiers, OBS-V-01-D posture: L1 may admit, L2
	// may evaluate, no mandated semantic outcome, no correction).
	OutcomeObservation OutcomeKind = "OBSERVATION"
)

// Disposition records why the engine held the authority it exercised over a
// surface. The set is closed (ECOS-F:5:0 D-2 layer framework EB boundaries).
type Disposition string

const (
	// DispDirect — invariant evaluated directly at layer 2 from register
	// authority (class invariant + field contracts).
	DispDirect Disposition = "DIRECT"
	// DispRouted — routed obligation implemented under ECOS-F:5:0 D-3
	// (OBS-4:3-C merged with OBS-4:4-C; TemporalInstant semantics).
	DispRouted Disposition = "ROUTED-OBLIGATION"
	// DispCorpus — corpus-level evaluation (composite uniqueness) over the
	// supplied CorpusView.
	DispCorpus Disposition = "CORPUS"
	// DispDoctrineBound — invariant acknowledged but not evaluated: its
	// evaluation belongs to a later behaviour surface (ECOS-F:5:2/5:3) or
	// to governance authority. Recorded at corpus level, never per record.
	DispDoctrineBound Disposition = "DOCTRINE-BOUND"
	// DispObservation — proposal-only observation surface (OBS-V-01-D).
	DispObservation Disposition = "OBSERVATION"
	// DispEngineGate — engine admission gate (envelope shape, layer-1
	// conformance precondition). Refusal is fail-closed.
	DispEngineGate Disposition = "ENGINE-GATE"
)

// Outcome is one evaluated surface of one document.
type Outcome struct {
	// Surface names what was evaluated (invariant identity, field
	// semantic, engine gate).
	Surface string `yaml:"surface"`
	// Rule is the owning rule identity: the register invariant id, the
	// routed-obligation id, or the engine-gate identity.
	Rule string `yaml:"rule"`
	// Field is the contract field the outcome concerns, if any.
	Field string `yaml:"field,omitempty"`
	// Kind is the outcome taxonomy value.
	Kind OutcomeKind `yaml:"kind"`
	// Disposition records the authority basis of the evaluation.
	Disposition Disposition `yaml:"disposition"`
	// OwningADR carries the authority lineage (register ADR citation or
	// routed-obligation provenance).
	OwningADR string `yaml:"owning_adr,omitempty"`
	// Detail is the deterministic evaluation detail.
	Detail string `yaml:"detail"`
}

// Summary is the closed-set tally of one evaluation.
type Summary struct {
	Pass         int `yaml:"pass"`
	Violation    int `yaml:"violation"`
	NotEvaluable int `yaml:"not_evaluable"`
	FailClosed   int `yaml:"fail_closed"`
	Observation  int `yaml:"observation"`
	// ReferencesEvaluated counts typed references resolved against the
	// corpus view (ghost-identifier surface).
	ReferencesEvaluated int `yaml:"references_evaluated"`
	// ReferencesUnresolved counts ghost identifiers observed.
	ReferencesUnresolved int `yaml:"references_unresolved"`
}

// Evaluation is the complete Layer-2 evaluation of one document.
type Evaluation struct {
	// Class is the register class of the evaluated record.
	Class string `yaml:"class"`
	// Identity is the record's register-marked canonical identity value.
	Identity string `yaml:"identity,omitempty"`
	// Layer1Conformant records the engine's conformance precondition.
	Layer1Conformant bool `yaml:"layer1_conformant"`
	// Outcomes are the evaluated surfaces in deterministic order.
	Outcomes []Outcome `yaml:"outcomes"`
	// Summary is the outcome tally.
	Summary Summary `yaml:"summary"`
}

func (e *Evaluation) add(o Outcome) { e.Outcomes = append(e.Outcomes, o) }

// summarise recomputes the tally from the outcomes (never maintained by
// hand: the summary is derived, deterministic).
func (e *Evaluation) summarise() {
	e.Summary = Summary{}
	for _, o := range e.Outcomes {
		switch o.Kind {
		case OutcomePass:
			e.Summary.Pass++
		case OutcomeViolation:
			e.Summary.Violation++
		case OutcomeNotEvaluable:
			e.Summary.NotEvaluable++
		case OutcomeFailClosed:
			e.Summary.FailClosed++
		case OutcomeObservation:
			e.Summary.Observation++
		}
	}
}

// Held reports whether the evaluation completed without refusal: the
// document was a realised record and every surface reached a verdict.
func (e *Evaluation) Held() bool {
	return e.Summary.FailClosed == 0
}

// Evidence renders the evaluation as deterministic YAML evidence. Rendering
// is a pure function of the evaluation: identical evaluations render
// byte-identically (ECOS-F:5:1 T-5 determinism discipline).
func (e *Evaluation) Evidence() string {
	var b strings.Builder
	b.WriteString("# Layer-2 semantic evaluation evidence (ECOS-F:5:1 INV-B-1). DO NOT EDIT.\n")
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(e); err != nil {
		// Encoding of a pure struct cannot fail in practice; fail closed
		// rather than emitting non-evidence.
		return fmt.Sprintf("# evaluation evidence unavailable: %v\n", err)
	}
	enc.Close()
	b.Write(buf.Bytes())
	return b.String()
}
