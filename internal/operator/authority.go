package operator

import (
	"fmt"
	"strconv"

	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// decodeAssignmentObject decodes the persisted role assignment document's
// governance carriage (the Assignee/Role pair evaluation consults). Decode
// errors are operational and propagate.
func decodeAssignmentObject(doc []byte) (struct {
	Assignee string
	Role     string
}, error) {
	var env struct {
		Object struct {
			Assignee string `yaml:"Assignee"`
			Role     string `yaml:"Role"`
		} `yaml:"object"`
	}
	if err := yaml.Unmarshal(doc, &env); err != nil {
		return struct {
			Assignee string
			Role     string
		}{}, fmt.Errorf("assignment decode: %w", err)
	}
	return struct {
		Assignee string
		Role     string
	}{Assignee: env.Object.Assignee, Role: env.Object.Role}, nil
}

// decodeBindingObject decodes the persisted authority binding document's
// governance carriage (the Role/Operation pair evaluation consults). Decode
// errors are operational and propagate.
func decodeBindingObject(doc []byte) (struct {
	Role      string
	Operation string
}, error) {
	var env struct {
		Object struct {
			Role      string `yaml:"Role"`
			Operation string `yaml:"Operation"`
		} `yaml:"object"`
	}
	if err := yaml.Unmarshal(doc, &env); err != nil {
		return struct {
			Role      string
			Operation string
		}{}, fmt.Errorf("binding decode: %w", err)
	}
	return struct {
		Role      string
		Operation string
	}{Role: env.Object.Role, Operation: env.Object.Operation}, nil
}

// Authority outcomes. The outcome is a pure decision recorded from persisted
// governance state: AUTHORISED discloses the assignment and binding consulted;
// REFUSED discloses why. There is no third outcome and no ambient posture
// (authority exists only after governance evaluation, ADDENDUM-03 §3).
const (
	AuthorityAuthorised = "AUTHORISED"
	AuthorityRefused    = "REFUSED"
)

// AuthorityDecision is the Role Standing Evaluation outcome (WS-B-3 M-B3-3,
// ADDENDUM-03 D3: Authority Evaluation Rules). The decision is pure and
// replay-identical: it is derived exclusively from persisted assignment and
// binding records, carries no wall-clock timestamp and mutates nothing —
// every authority decision evaluated against the bindings is reconstructable
// from persisted records alone (AC-B3-3-9, INV-6). The decision plane lives
// entirely in the operator plane: the DM-9 access-path package set is
// untouched (AC-B3-3-10) and no requester-evaluated access path is
// introduced (AC-B3-3-10).
type AuthorityDecision struct {
	// Outcome is AuthorityAuthorised or AuthorityRefused.
	Outcome string
	// Reason discloses the governing evaluation in words. Recorded posture,
	// never ambient (ADR-0136 D-11).
	Reason string
	// Assignee and Operation name the consulted pair.
	Assignee, Operation string
	// AssignmentRef and BindingRef disclose the persisted governance records
	// that decided the outcome (empty when the posture refused before one
	// was consulted).
	AssignmentRef store.RecordRef
	BindingRef    store.RecordRef
	// Consulted records every persisted governance record the evaluation
	// examined, in examination order — the audit trail of the decision
	// (AC-B3-3-3).
	Consulted []store.RecordRef
}

// activeAssignment is one decoded ACTIVE role assignment consulted during
// evaluation.
type activeAssignment struct {
	Role string
	Ref  store.RecordRef
}

// EvaluateAuthority evaluates whether the named assignee may perform the
// named operation under the declared role standing and authority bindings
// (WS-B-3 M-B3-3; ADDENDUM-03 D3). The evaluation answers exactly the
// binding question — which role may perform which operation — and nothing
// more: it never evaluates authentication, trust, visibility or identity
// ownership (ADDENDUM-03 §4; AC-B3-3-5/6). Evaluation postures:
//
//   - Unknown operation: typed refusal — the operation catalogue is closed
//     (E-ENUM-MEMBERSHIP); evaluation against an undeclared operation is an
//     attempt against the governance discipline, never repairable.
//   - No ACTIVE assignment for the assignee: REFUSED ("binding exists,
//     assignment missing" — RAT-B3-3D-2 posture). Authority never follows
//     from a binding alone: a role must be held through an attributed
//     governance fact (BP-2) before any binding can be consulted.
//   - Assignment present but no ACTIVE binding binds that role to the
//     operation: REFUSED ("role exists, no binding" — RAT-B3-3D-1 posture).
//     Role standing alone is never authority (M-B3-2: assignments never
//     create authority automatically, AC-B3-2-6).
//   - Assignment present and an ACTIVE binding binds the held role to the
//     operation: AUTHORISED, disclosing both consulted records.
//
// Retired chains contribute no current records and are skipped (DEL-3).
// Store errors are operational and propagate. The decision is deterministic:
// enumeration order is the layer's stable class order and no wall-clock
// input exists (AC-B3-3-9).
func (s *Session) EvaluateAuthority(assignee, operation string) (AuthorityDecision, error) {
	decision := AuthorityDecision{Assignee: assignee, Operation: operation}
	known := false
	for _, op := range governanceOperations {
		if operation == op {
			known = true
			break
		}
	}
	if !known {
		return decision, store.ET1("authority-evaluation", "", "Operation",
			"operation "+strconv.Quote(operation)+" is not a member of the closed "+
				"ADDENDUM-03 §6 operation catalogue: authority may only be evaluated against "+
				"declared operations (WS-B-3 BP-3; E-ENUM-MEMBERSHIP posture; M-B3-3)")
	}
	held, err := s.activeAssignmentsFor(assignee)
	if err != nil {
		return decision, err
	}
	if len(held) == 0 {
		decision.Outcome = AuthorityRefused
		decision.Reason = "no active role assignment for principal " + strconv.Quote(assignee) +
			"; authority never follows from a binding alone — role standing must exist as an " +
			"attributed governance fact before a binding can be consulted (WS-B-3 BP-2, AC-B3-2-6; RAT-B3-3D-2)"
		return decision, nil
	}
	bindings, err := s.activeBindings()
	if err != nil {
		return decision, err
	}
	for _, heldAssignment := range held {
		for _, binding := range bindings {
			if binding.Role == heldAssignment.Role && binding.Operation == operation {
				decision.Outcome = AuthorityAuthorised
				decision.Reason = "principal " + strconv.Quote(assignee) + " holds role " +
					strconv.Quote(heldAssignment.Role) + " through " + heldAssignment.Ref.String() +
					" and that role is bound to operation " + strconv.Quote(operation) + " through " +
					binding.Ref.String() + " (WS-B-3 M-B3-3 governance evaluation)"
				decision.AssignmentRef = heldAssignment.Ref
				decision.BindingRef = binding.Ref
				return decision, nil
			}
		}
	}
	heldRoles := ""
	for i, heldAssignment := range held {
		if i > 0 {
			heldRoles += ", "
		}
		heldRoles += strconv.Quote(heldAssignment.Role)
	}
	decision.Outcome = AuthorityRefused
	decision.Reason = "principal " + strconv.Quote(assignee) + " holds role standing (" + heldRoles +
		") but no active authority binding binds any held role to operation " + strconv.Quote(operation) +
		"; role standing alone is never authority (WS-B-3 BP-3, AC-B3-3-9; RAT-B3-3D-1)"
	return decision, nil
}

// activeAssignmentsFor enumerates and decodes the ACTIVE role assignments
// held by the named assignee, in enumeration order. Retired chains
// contribute no current records and are skipped (DEL-3). Consulted records
// are appended to the returned slice in examination order; the caller owns
// the audit trail, so this hop returns the decoded records only.
func (s *Session) activeAssignmentsFor(assignee string) ([]activeAssignment, error) {
	refs, err := s.Layer.EnumerateClass(ClassGovernanceRoleAssignment)
	if err != nil {
		return nil, fmt.Errorf("operator: authority evaluation assignment enumeration: %w", err)
	}
	var held []activeAssignment
	for _, eref := range refs {
		_, state, err := s.Layer.CurrentOf(eref)
		if err != nil {
			return nil, fmt.Errorf("operator: authority evaluation assignment chain state %s: %w", eref.String(), err)
		}
		if state != repository.ChainActive {
			continue
		}
		stored, err := s.Store.Retrieve(eref)
		if err != nil {
			return nil, fmt.Errorf("operator: authority evaluation assignment retrieval %s: %w", eref.String(), err)
		}
		existing, err := decodeAssignmentObject(stored)
		if err != nil {
			return nil, fmt.Errorf("operator: authority evaluation %s: %w", eref.String(), err)
		}
		if existing.Assignee == assignee {
			held = append(held, activeAssignment{Role: existing.Role, Ref: eref})
		}
	}
	return held, nil
}

// activeBinding is one decoded ACTIVE authority binding consulted during
// evaluation.
type activeBinding struct {
	Role      string
	Operation string
	Ref       store.RecordRef
}

// activeBindings enumerates and decodes the ACTIVE authority bindings, in
// enumeration order. Retired chains contribute no current records and are
// skipped (DEL-3).
func (s *Session) activeBindings() ([]activeBinding, error) {
	refs, err := s.Layer.EnumerateClass(ClassGovernanceAuthorityBinding)
	if err != nil {
		return nil, fmt.Errorf("operator: authority evaluation binding enumeration: %w", err)
	}
	var bindings []activeBinding
	for _, eref := range refs {
		_, state, err := s.Layer.CurrentOf(eref)
		if err != nil {
			return nil, fmt.Errorf("operator: authority evaluation binding chain state %s: %w", eref.String(), err)
		}
		if state != repository.ChainActive {
			continue
		}
		stored, err := s.Store.Retrieve(eref)
		if err != nil {
			return nil, fmt.Errorf("operator: authority evaluation binding retrieval %s: %w", eref.String(), err)
		}
		existing, err := decodeBindingObject(stored)
		if err != nil {
			return nil, fmt.Errorf("operator: authority evaluation %s: %w", eref.String(), err)
		}
		bindings = append(bindings, activeBinding{Role: existing.Role, Operation: existing.Operation, Ref: eref})
	}
	return bindings, nil
}
