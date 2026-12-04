package operator

import (
	"fmt"
	"strconv"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// decodePermissionObject decodes the persisted operation permission
// document's governance carriage (the Role/Operation pair and the realised
// binding reference participation evaluation consults). The Authority
// Binding reference is rendered by the craft path as a RecordReference
// mapping; a persisted document may also render it as the generated
// contract's scalar string — both shapes are decoded. Decode errors are
// operational and propagate.
func decodePermissionObject(doc []byte) (struct {
	Role      string
	Operation string
	BindingID string
}, error) {
	var env struct {
		Object struct {
			Role             string    `yaml:"Role"`
			Operation        string    `yaml:"Operation"`
			AuthorityBinding yaml.Node `yaml:"Authority Binding"`
		} `yaml:"object"`
	}
	if err := yaml.Unmarshal(doc, &env); err != nil {
		return struct {
			Role      string
			Operation string
			BindingID string
		}{}, fmt.Errorf("permission decode: %w", err)
	}
	bindingID := ""
	node := env.Object.AuthorityBinding
	if node.Kind == yaml.ScalarNode {
		bindingID = node.Value
	} else if node.Kind == yaml.MappingNode {
		var reference gen.RecordReference
		if err := node.Decode(&reference); err != nil {
			return struct {
				Role      string
				Operation string
				BindingID string
			}{}, fmt.Errorf("permission authority binding reference decode: %w", err)
		}
		bindingID = reference.Identifier
	}
	return struct {
		Role      string
		Operation string
		BindingID string
	}{Role: env.Object.Role, Operation: env.Object.Operation, BindingID: bindingID}, nil
}

// ParticipationDecision is the operation participation evaluation outcome
// (WS-B-3 M-B3-4, ADDENDUM-04 D3/D4: Permission Evaluation Rules and
// Permission Replay Model). The decision composes the full Option-C chain —
// assignment → binding → permission — and is pure and replay-identical: it
// is derived exclusively from persisted role assignment, authority binding
// and operation permission records, carries no wall-clock timestamp and
// mutates nothing — every participation decision evaluated against the
// permission estate is reconstructable from persisted records alone
// (AC-B3-4-1, AC-B3-4-3; INV-6). The decision plane lives entirely in the
// operator plane: the DM-9 access-path package set is untouched and no
// requester-evaluated access path is introduced (AC-B3-4-10). The outcome
// vocabulary is the shared governance decision vocabulary (AUTHORISED /
// REFUSED): a participation decision is a governance decision, never an
// authentication, capability or visibility decision (INV-3, INV-5).
type ParticipationDecision struct {
	// Outcome is AuthorityAuthorised or AuthorityRefused.
	Outcome string
	// Reason discloses the governing evaluation in words. Recorded posture,
	// never ambient (ADR-0136 D-11).
	Reason string
	// Assignee and Operation name the consulted pair.
	Assignee, Operation string
	// AssignmentRef, BindingRef and PermissionRef disclose the persisted
	// governance records that decided the outcome (empty when the posture
	// refused before one was consulted).
	AssignmentRef store.RecordRef
	BindingRef    store.RecordRef
	PermissionRef store.RecordRef
}

// activePermission is one decoded ACTIVE operation permission consulted
// during evaluation.
type activePermission struct {
	Role      string
	Operation string
	BindingID string
	Ref       store.RecordRef
}

// EvaluateParticipation evaluates whether the named assignee may participate
// in the named governance operation under the declared role standing, the
// authority bindings and the operation permissions (WS-B-3 M-B3-4;
// ADDENDUM-04 D3). The evaluation composes the full Option-C chain and
// answers exactly the permission question — may this assigned role
// participate in this governance operation — and nothing more: it never
// evaluates authentication, trust, visibility, identity ownership,
// confidence or interpretation (ADDENDUM-04 §3/§7; AC-B3-4-5..8). Evaluation
// postures:
//
//   - Unknown operation: typed refusal — the operation catalogue is closed
//     (E-ENUM-MEMBERSHIP); evaluation against an undeclared operation is an
//     attempt against the governance discipline, never repairable.
//   - No ACTIVE assignment for the assignee: REFUSED ("permission exists,
//     assignment missing" — RAT-B3-4D-2 posture). Participation never
//     follows from a binding and permission alone: a role must be held
//     through an attributed governance fact (BP-2) before the permission
//     chain can be consulted.
//   - Assignment present but no ACTIVE permission realises an ACTIVE binding
//     that binds a held role to the operation: REFUSED ("role exists, no
//     permission" — RAT-B3-4D-1 posture). Role standing and a binding are
//     necessary but never sufficient: the permission record is the declared
//     participation constraint (ADDENDUM-04 §2).
//   - Assignment present, an ACTIVE binding binds a held role to the
//     operation and an ACTIVE permission realises that binding for the same
//     role and operation: AUTHORISED, disclosing all three consulted
//     records (assignment, binding, permission — RAT-B3-4-5 operation
//     trace).
//
// Retired chains contribute no current records and are skipped (DEL-3).
// Store errors are operational and propagate. The decision is deterministic:
// enumeration order is the layer's stable class order and no wall-clock
// input exists (AC-B3-4-1, AC-B3-4-3).
func (s *Session) EvaluateParticipation(assignee, operation string) (ParticipationDecision, error) {
	decision := ParticipationDecision{Assignee: assignee, Operation: operation}
	known := false
	for _, op := range governanceOperations {
		if operation == op {
			known = true
			break
		}
	}
	if !known {
		return decision, store.ET1("participation-evaluation", "", "Operation",
			"operation "+strconv.Quote(operation)+" is not a member of the closed "+
				"ADDENDUM-03 §6 operation catalogue: participation may only be evaluated against "+
				"declared operations (WS-B-3 BP-3; E-ENUM-MEMBERSHIP posture; M-B3-4)")
	}
	held, err := s.activeAssignmentsFor(assignee)
	if err != nil {
		return decision, err
	}
	if len(held) == 0 {
		decision.Outcome = AuthorityRefused
		decision.Reason = "no active role assignment for principal " + strconv.Quote(assignee) +
			"; participation never follows from a binding and permission alone — role standing must " +
			"exist as an attributed governance fact before the permission chain can be consulted " +
			"(WS-B-3 BP-2, AC-B3-2-6; RAT-B3-4D-2)"
		return decision, nil
	}
	bindings, err := s.activeBindings()
	if err != nil {
		return decision, err
	}
	permissions, err := s.activePermissions()
	if err != nil {
		return decision, err
	}
	for _, heldAssignment := range held {
		for _, binding := range bindings {
			if binding.Role != heldAssignment.Role || binding.Operation != operation {
				continue
			}
			for _, permission := range permissions {
				if permission.Role == heldAssignment.Role && permission.Operation == operation &&
					permission.BindingID == binding.Ref.ID {
					decision.Outcome = AuthorityAuthorised
					decision.Reason = "principal " + strconv.Quote(assignee) + " holds role " +
						strconv.Quote(heldAssignment.Role) + " through " + heldAssignment.Ref.String() +
						", that role is bound to operation " + strconv.Quote(operation) + " through " +
						binding.Ref.String() + " and that binding is realised by permission " +
						permission.Ref.String() + " (WS-B-3 M-B3-4 participation evaluation)"
					decision.AssignmentRef = heldAssignment.Ref
					decision.BindingRef = binding.Ref
					decision.PermissionRef = permission.Ref
					return decision, nil
				}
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
		") but no active operation permission realises an active authority binding binding any held role to " +
		"operation " + strconv.Quote(operation) + "; role standing and a binding are necessary but never " +
		"sufficient — the permission record is the declared participation constraint " +
		"(WS-B-3 ADDENDUM-04 §2, AC-B3-4-3; RAT-B3-4D-1)"
	return decision, nil
}

// activePermissions enumerates and decodes the ACTIVE operation permissions,
// in enumeration order. Retired chains contribute no current records and are
// skipped (DEL-3).
func (s *Session) activePermissions() ([]activePermission, error) {
	refs, err := s.Layer.EnumerateClass(ClassGovernanceOperationPermission)
	if err != nil {
		return nil, fmt.Errorf("operator: participation evaluation permission enumeration: %w", err)
	}
	var permissions []activePermission
	for _, eref := range refs {
		_, state, err := s.Layer.CurrentOf(eref)
		if err != nil {
			return nil, fmt.Errorf("operator: participation evaluation permission chain state %s: %w", eref.String(), err)
		}
		if state != repository.ChainActive {
			continue
		}
		stored, err := s.Store.Retrieve(eref)
		if err != nil {
			return nil, fmt.Errorf("operator: participation evaluation permission retrieval %s: %w", eref.String(), err)
		}
		existing, err := decodePermissionObject(stored)
		if err != nil {
			return nil, fmt.Errorf("operator: participation evaluation %s: %w", eref.String(), err)
		}
		permissions = append(permissions, activePermission{
			Role: existing.Role, Operation: existing.Operation, BindingID: existing.BindingID, Ref: eref,
		})
	}
	return permissions, nil
}
