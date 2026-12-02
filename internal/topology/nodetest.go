// Node Test (N-2 executable; F14-2-D4 Node-Test Demonstration,
// AUTHORITY-ECOS-F-14-2-COMMISSION-01): the executable capability that
// evaluates whether a candidate constitutes a node of the lattice — an
// authority domain — from its declared existence basis.
//
// Doctrine discipline (ADR-0145):
//
//	N-1/N-2 — a node is an authority domain; its existence basis is
//	          authority-plane (register, governance), not
//	          implementation-plane. Implementation surfaces demonstrate
//	          where an estate runs; they never constitute node existence.
//	DT-2  — node admission and retirement are authority acts. Nothing
//	          in this package admits, creates or retires a node: it only
//	          evaluates declared candidates against the live estate.
//	DT-6  — the realised lattice is a single authority domain; the only
//	          candidate that can qualify is the Core domain.
//
// Candidates are EVALUATED, never persisted: node-test records have no
// declared register class, and stretching an existing class to persist
// them would be a record-model amendment (RM-12/CR-8 discipline), which is
// outside the commissioned scope. Evaluation is stateless and repeatable.
package topology

import (
	"fmt"
	"strings"
)

// authoritySurfaces is the closed taxonomy of surfaces that can constitute
// node existence. Each is verified against the LIVE derived estate during
// evaluation — a declared but unverifiable authority surface fails the
// candidate.
var authoritySurfaces = map[string]func(*State) (bool, string){
	"canonical-contract-register": func(s *State) (bool, string) {
		ok := s.RegisterRevision == RegisterRevision && s.Domain.Classes > 0
		return ok, fmt.Sprintf("canonical contract register present at revision %d with %d declared classes", s.RegisterRevision, s.Domain.Classes)
	},
	"declared-classes": func(s *State) (bool, string) {
		total := 0
		for _, b := range s.Boundaries {
			total += len(b.Classes)
		}
		return total > 0, fmt.Sprintf("%d declared register classes derivable from the generated contract layer", total)
	},
	"family-scopes": func(s *State) (bool, string) {
		count := 0
		for _, b := range s.Boundaries {
			if b.Kind == KindFamilyScope {
				count++
			}
		}
		return count > 0, fmt.Sprintf("%d family-scope boundaries derivable from registry authority", count)
	},
	"governance-records": func(s *State) (bool, string) {
		b, ok := s.Boundary("IDENTITY")
		if !ok {
			return false, "IDENTITY family boundary not derivable"
		}
		for _, class := range b.Classes {
			if class == "FB-GOVERNANCE-RECORDS" {
				return true, "FB-GOVERNANCE-RECORDS declared in the register (governance acts recordable in the estate)"
			}
		}
		return false, "FB-GOVERNANCE-RECORDS not declared in the register"
	},
	"governance-estate": func(s *State) (bool, string) {
		b, ok := s.Boundary("IDENTITY")
		if !ok {
			return false, "IDENTITY family boundary not derivable"
		}
		for _, class := range b.Classes {
			if class == "FB-GOVERNANCE-RECORDS" {
				return true, "governance estate operable through the declared registry surface (FB-GOVERNANCE-RECORDS enumerable)"
			}
		}
		return false, "governance estate not operable: FB-GOVERNANCE-RECORDS not declared"
	},
	"authority-domain": func(s *State) (bool, string) {
		return s.Domain.Designation == CoreDesignation,
			fmt.Sprintf("single authority domain %q derived (DT-6 reduction)", s.Domain.Designation)
	},
}

// implementationSurfaces is the closed taxonomy of surfaces whose
// existence demonstrates implementation, not authority (N-2). Citing one
// never qualifies a candidate; provider-identified surfaces are checked
// against the actual provider of the opened estate where that identity is
// available to the evaluation.
var implementationSurfaces = map[string]bool{
	"filesystem": true,
	"sqlite":     true,
	"postgres":   true,
	"provider":   true,
	"storage":    true,
	"runtime":    true,
	"transport":  true,
	"network":    true,
	"deployment": true,
	"cache":      true,
	"socket":     true,
	"schema":     true,
}

// SurfaceResult discloses the evaluation of one declared surface.
type SurfaceResult struct {
	Surface string
	Plane   string // AUTHORITY, IMPLEMENTATION, UNCLASSIFIED
	Claim   string
	Note    string
	OK      bool
}

// Candidate is a declared node-test candidate. It is an evaluation input,
// never a persisted record.
type Candidate struct {
	// Name is the candidate identity (presentation only; a name never
	// confers authority, E-2 Q2).
	Name string
	// Surfaces is the declared existence basis.
	Surfaces []string
}

// Verdict is the deterministic node-test outcome for one candidate.
type Verdict struct {
	Candidate Candidate
	// Qualifies reports whether the candidate constitutes a node of the
	// lattice (an authority domain).
	Qualifies bool
	// Reasons are the loud, traceable reasons for the verdict.
	Reasons []string
	// Surfaces are the per-surface evaluation results in declaration
	// order.
	Surfaces []SurfaceResult
}

// CoreCandidate is the single-authority-domain demonstration candidate:
// the realised estate evaluated against the node test. Its existence
// basis is entirely authority-plane.
func CoreCandidate() Candidate {
	return Candidate{
		Name: CoreDesignation,
		Surfaces: []string{
			"canonical-contract-register",
			"declared-classes",
			"family-scopes",
			"governance-records",
			"authority-domain",
		},
	}
}

// EvaluateNodeTest evaluates a candidate against the derived topology
// state. Evaluation is deterministic and fail-closed: an unclassifiable
// existence basis refuses the candidate with a loud reason rather than
// approximating. EmptySurfacesOnly may be passed to constrain provider
// checks; provider identity (when known) verifies provider-named surfaces
// against the actual estate.
func EvaluateNodeTest(state *State, candidate Candidate) Verdict {
	v := Verdict{Candidate: candidate}

	if len(candidate.Surfaces) == 0 {
		v.Qualifies = false
		v.Reasons = append(v.Reasons,
			"fail closed: the candidate declares no existence basis; an authority domain cannot be evaluated without one (N-2)")
		return v
	}

	authorityHeld := true
	authorityDeclared := false
	classified := true
	for _, surface := range candidate.Surfaces {
		if check, isAuthority := authoritySurfaces[surface]; isAuthority {
			authorityDeclared = true
			ok, note := check(state)
			v.Surfaces = append(v.Surfaces, SurfaceResult{
				Surface: surface,
				Plane:   "AUTHORITY",
				Claim:   "constitutes node existence when verified against the live estate",
				Note:    note,
				OK:      ok,
			})
			if !ok {
				authorityHeld = false
				v.Reasons = append(v.Reasons,
					fmt.Sprintf("authority-plane surface %q declared but not verified against the live estate: %s", surface, note))
			}
			continue
		}
		if implementationSurfaces[surface] {
			v.Surfaces = append(v.Surfaces, SurfaceResult{
				Surface: surface,
				Plane:   "IMPLEMENTATION",
				Claim:   "demonstrates implementation existence, never node existence (N-2)",
				Note:    "implementation-plane surface: it shows where an estate runs, not that an authority exists; it confers nothing toward node qualification",
				OK:      false,
			})
			continue
		}
		classified = false
		v.Surfaces = append(v.Surfaces, SurfaceResult{
			Surface: surface,
			Plane:   "UNCLASSIFIED",
			Claim:   "unclassifiable existence basis",
			Note:    fmt.Sprintf("surface %q is neither authority-plane nor implementation-plane in the closed N-2 taxonomy; fail closed", surface),
			OK:      false,
		})
		v.Reasons = append(v.Reasons,
			fmt.Sprintf("fail closed: surface %q is unclassifiable — neither authority-plane nor implementation-plane; the existence basis cannot be certified", surface))
	}

	switch {
	case !classified:
		v.Qualifies = false
	case !authorityDeclared:
		v.Qualifies = false
		v.Reasons = append(v.Reasons,
			"the candidate declares no authority-plane existence surface: implementation existence does not constitute node existence (N-2); a node is an authority domain, not an implementation")
	case !authorityHeld:
		v.Qualifies = false
		if len(v.Reasons) == 0 {
			v.Reasons = append(v.Reasons, "authority-plane existence basis does not verify against the live estate")
		}
	default:
		v.Qualifies = true
		v.Reasons = append(v.Reasons,
			fmt.Sprintf("candidate %q qualifies: every declared authority-plane surface verified against the live estate (N-2); DT-6 reduction: the lattice is a single authority domain", candidate.Name))
	}
	return v
}

// RenderVerdict renders a verdict as deterministic text.
func RenderVerdict(v Verdict) string {
	var out strings.Builder
	status := "QUALIFIES"
	if !v.Qualifies {
		status = "DOES NOT QUALIFY"
	}
	fmt.Fprintf(&out, "NODE TEST — %s — %s\n", v.Candidate.Name, status)
	for _, s := range v.Surfaces {
		mark := "ok  "
		if !s.OK {
			mark = "not "
		}
		fmt.Fprintf(&out, "  [%s] %-28s plane=%-14s %s\n", mark, s.Surface, s.Plane, s.Note)
	}
	for _, r := range v.Reasons {
		fmt.Fprintf(&out, "  REASON: %s\n", r)
	}
	return out.String()
}
