// Package topology realises the WS-14-B Topology Core (F14-2-D1,
// AUTHORITY-ECOS-F-14-2-COMMISSION-01) over the certified single-estate
// posture of ADR-0145.
//
// The topology state is DERIVED, never invented: every construct below is a
// presentation of structure that already exists in register authority and
// the realised estate (N-5). Derivation fails closed if the register source
// is not at the authoritative revision.
//
// Authority discipline (binding throughout):
//
//	DT-6 — the realised lattice reduces to exactly ONE node: the single
//	       authority domain. No topology construct below may add a node,
//	       an authority, or a boundary holder.
//	N-5  — derived topology presents existing structure; it never
//	       invents authority, never grants capability, never creates a
//	       second decision point.
//	TD-7R/SL-1 — sub-lattice posture exists in the locator plane only
//	       (organisation and visibility); it is never an authority
//	       construct and never a topology node.
//	AC-17 — no divergence from ADR-0145/ADR-0146: where this package
//	       renders addresses (lattice://core/...) it renders the
//	       declared implementation rendering of ADR-0146 AM-6, never an
//	       adopted global grammar.
package topology

import (
	"fmt"
	"sort"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registry"
	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/store"
)

// RegisterRevision is the authoritative Canonical Contract Register
// revision the topology derivation is pinned to. Derivation fails closed
// on any other revision: topology is derived from register authority and a
// revision change is a re-derivation event, never a silent one.
const RegisterRevision = 18

// CoreDesignation is the presentation handle of the single authority
// domain (DT-6). The name confers nothing (E-2 Q2: naming is presentation,
// not authority); it is a locator used by the addressing rendering.
const CoreDesignation = "core"

// Boundary kinds.
const (
	KindDomain      = "DOMAIN"
	KindFamilyScope = "FAMILY-SCOPE"
	KindOperability = "REG-18-UNSCOPED"
)

// BoundaryIDDomain / BoundaryIDOperability are the reserved boundary ids.
const (
	BoundaryIDDomain      = "DOMAIN"
	BoundaryIDOperability = "OPERABILITY"
)

// Domain is the single authority domain of the realised lattice (DT-6).
type Domain struct {
	// Designation is the presentation handle ("core"). It is a locator,
	// not an authority: the designation itself confers nothing.
	Designation string
	// RegisterRevision is the register revision the domain was derived
	// against.
	RegisterRevision int
	// Classes counts the declared register classes the domain governs.
	Classes int
}

// Boundary is a derived topology boundary: a declared, closed class scope
// within the single domain. Boundaries constrain disclosure; they own
// nothing and grant nothing (N-5).
type Boundary struct {
	// ID is the boundary identity (family name, DOMAIN or OPERABILITY).
	ID string
	// Kind discloses the boundary kind.
	Kind string
	// Classes is the boundary's declared class scope in canonical order.
	Classes []string
	// Records counts persisted records in the boundary's classes (all
	// chains, any state).
	Records int
	// Active counts records on active chains in the boundary's classes.
	Active int
}

// Scope is the locator-plane sub-lattice posture (TD-7R/SL-1): an
// addressable governed knowledge space rendered for organisation and
// visibility. A scope is never an authority construct, never a topology
// node, and confers no authority.
type Scope struct {
	// Name is the scope identity (the boundary it locates).
	Name string
	// Address is the canonical locator-plane address rendering.
	Address string
	// Plane is the fixed plane marker: "LOCATOR".
	Plane string
}

// Containment discloses that one derived boundary sits inside the single
// domain (containment presents existing structure, N-5).
type Containment struct {
	Inner  string
	Outer  string
	Detail string
}

// State is the derived topology state over the realised estate.
type State struct {
	// RegisterRevision is the register revision derivation pinned to.
	RegisterRevision int
	// Domain is the single authority domain (DT-6: exactly one).
	Domain Domain
	// Boundaries are the derived boundaries in deterministic order
	// (DOMAIN first, then families in registry declaration order, then
	// OPERABILITY).
	Boundaries []Boundary
	// Scopes are the locator-plane sub-lattice scopes (TD-7R/SL-1).
	Scopes []Scope
	// Containments disclose boundary-in-domain containment.
	Containments []Containment
	// SeparationFindings records scope-disjointness findings (empty when
	// the derived separation holds).
	SeparationFindings []string
}

// Derive derives the topology state over the certified store. It fails
// closed on: a nil store, a register authority that declares no classes,
// or a repository construction refusal.
func Derive(st store.Store) (*State, error) {
	if st == nil {
		return nil, fmt.Errorf("topology: derive requires a certified store; fail closed")
	}
	classes := gen.ContractClassIDs()
	if len(classes) == 0 {
		return nil, fmt.Errorf("topology: register authority declares no classes; fail closed")
	}

	rep, err := repository.New(st, RegisterRevision, repository.WithRegistryMode())
	if err != nil {
		return nil, fmt.Errorf("topology: repository construction: %w", err)
	}
	listing, err := rep.EnumerateAllState()
	if err != nil {
		return nil, fmt.Errorf("topology: estate enumeration: %w", err)
	}
	records := map[string]int{}
	active := map[string]int{}
	for _, rs := range listing.Refs {
		records[rs.Ref.Class]++
		if !rs.Retired {
			active[rs.Ref.Class]++
		}
	}

	state := &State{
		RegisterRevision: RegisterRevision,
		Domain: Domain{
			Designation:      CoreDesignation,
			RegisterRevision: RegisterRevision,
			Classes:          len(classes),
		},
	}

	// The domain boundary — the whole declared estate.
	state.Boundaries = append(state.Boundaries, Boundary{
		ID:      BoundaryIDDomain,
		Kind:    KindDomain,
		Classes: append([]string{}, classes...),
	})

	// Family-scope boundaries (REG-17 declared scopes, sourced
	// mechanically from the generated contract layer).
	for _, family := range registry.Families() {
		famClasses := registry.FamilyClasses(family)
		if len(famClasses) == 0 {
			return nil, fmt.Errorf("topology: family %s declares an empty scope; fail closed", family)
		}
		state.Boundaries = append(state.Boundaries, Boundary{
			ID:      string(family),
			Kind:    KindFamilyScope,
			Classes: famClasses,
		})
	}

	// The operability boundary: REG-18 unscoped classes, fully operable
	// through the unscoped Registry surface.
	unscoped := make([]string, 0)
	for _, class := range classes {
		if _, mapped := registry.FamilyOf(class); !mapped {
			unscoped = append(unscoped, class)
		}
	}
	if len(unscoped) == 0 {
		return nil, fmt.Errorf("topology: no REG-18 unscoped classes derived; the operability boundary cannot be empty; fail closed")
	}
	state.Boundaries = append(state.Boundaries, Boundary{
		ID:      BoundaryIDOperability,
		Kind:    KindOperability,
		Classes: unscoped,
	})

	// Record counts per boundary.
	for i := range state.Boundaries {
		b := &state.Boundaries[i]
		for _, class := range b.Classes {
			b.Records += records[class]
			b.Active += active[class]
		}
	}

	// Locator-plane scopes (TD-7R/SL-1): one locator per non-domain
	// boundary. Plane marker is fixed.
	for _, b := range state.Boundaries {
		if b.Kind == KindDomain {
			continue
		}
		state.Scopes = append(state.Scopes, Scope{
			Name:    b.ID,
			Address: fmt.Sprintf("lattice://%s/scope/%s", CoreDesignation, b.ID),
			Plane:   "LOCATOR",
		})
	}

	// Containment: every non-domain boundary sits inside the domain.
	for _, b := range state.Boundaries {
		if b.Kind == KindDomain {
			continue
		}
		state.Containments = append(state.Containments, Containment{
			Inner:  b.ID,
			Outer:  BoundaryIDDomain,
			Detail: fmt.Sprintf("boundary %s is contained within the single authority domain %s (N-5: presents existing structure)", b.ID, CoreDesignation),
		})
	}

	// Separation: family/operability scopes must be pairwise disjoint
	// (REG-8 split ownership prohibited). Verified, never assumed.
	seen := map[string]string{}
	for _, b := range state.Boundaries {
		if b.Kind == KindDomain {
			continue
		}
		for _, class := range b.Classes {
			if owner, clash := seen[class]; clash {
				state.SeparationFindings = append(state.SeparationFindings,
					fmt.Sprintf("class %s appears in both boundary %s and boundary %s; split ownership prohibited (REG-8)", class, owner, b.ID))
				continue
			}
			seen[class] = b.ID
		}
	}

	state.sortBoundaries()
	return state, nil
}

// sortBoundaries enforces the deterministic boundary order: DOMAIN first,
// then families in registry declaration order, then OPERABILITY.
func (s *State) sortBoundaries() {
	order := map[string]int{BoundaryIDDomain: 0, BoundaryIDOperability: 6}
	for i, family := range registry.Families() {
		order[string(family)] = i + 1
	}
	bs := s.Boundaries
	sort.SliceStable(bs, func(i, j int) bool { return order[bs[i].ID] < order[bs[j].ID] })
	s.Boundaries = bs
}

// Boundary returns the derived boundary by id.
func (s *State) Boundary(id string) (Boundary, bool) {
	for _, b := range s.Boundaries {
		if b.ID == id {
			return b, true
		}
	}
	return Boundary{}, false
}

// Scope returns the derived locator-plane scope by name.
func (s *State) Scope(name string) (Scope, bool) {
	for _, sc := range s.Scopes {
		if sc.Name == name {
			return sc, true
		}
	}
	return Scope{}, false
}

// Check is one validation finding.
type Check struct {
	Name   string
	Pass   bool
	Detail string
}

// Report is a deterministic validation/verification report.
type Report struct {
	Conformant bool
	Checks     []Check
}

func (r *Report) add(name string, pass bool, detail string) {
	r.Checks = append(r.Checks, Check{Name: name, Pass: pass, Detail: detail})
	if !pass {
		r.Conformant = false
	}
}

// Validate validates the derived topology state: single-domain posture,
// register revision, total class coverage, scope separation, containment
// and locator-plane discipline.
func (s *State) Validate() Report {
	report := Report{Conformant: true}

	report.add("register-revision", s.RegisterRevision == RegisterRevision,
		fmt.Sprintf("derivation pinned to register revision %d (authoritative %d)", s.RegisterRevision, RegisterRevision))

	report.add("single-domain", s.Domain.Designation == CoreDesignation,
		fmt.Sprintf("exactly one authority domain %q derived (DT-6 single-authority-domain reduction)", s.Domain.Designation))

	// Total coverage: every declared class inside exactly one owning
	// boundary. The DOMAIN boundary is the containing whole, not a
	// partition member — ownership is partitioned across family scopes
	// and the operability boundary only (mirrors the separation
	// computation, which likewise excludes DOMAIN).
	classes := gen.ContractClassIDs()
	seen := map[string]string{}
	coverage := true
	owners := 0
	for _, b := range s.Boundaries {
		if b.Kind == KindDomain {
			continue
		}
		owners++
		for _, class := range b.Classes {
			if owner, clash := seen[class]; clash {
				report.add("class-coverage", false,
					fmt.Sprintf("class %s appears in boundaries %s and %s (split ownership prohibited, REG-8)", class, owner, b.ID))
				coverage = false
				continue
			}
			seen[class] = b.ID
		}
	}
	if coverage {
		missing := make([]string, 0)
		for _, class := range classes {
			if _, ok := seen[class]; !ok {
				missing = append(missing, class)
			}
		}
		report.add("class-coverage", len(missing) == 0,
			fmt.Sprintf("%d declared classes covered across %d owning boundaries", len(classes), owners))
	}

	report.add("scope-separation", len(s.SeparationFindings) == 0,
		"family and operability scopes pairwise disjoint (REG-8)")

	report.add("containment", len(s.Containments) == len(s.Boundaries)-1,
		fmt.Sprintf("%d boundaries contained within domain %s (N-5)", len(s.Containments), CoreDesignation))

	locator := true
	for _, sc := range s.Scopes {
		if sc.Plane != "LOCATOR" {
			locator = false
		}
	}
	report.add("locator-plane-discipline", locator && len(s.Scopes) > 0,
		"sub-lattice posture rendered in the locator plane only (TD-7R/SL-1): organisation and visibility, never authority, never a node")

	return report
}

// Graph renders the derived topology as a deterministic DOT digraph.
func (s *State) Graph() string {
	var out strings.Builder
	out.WriteString("digraph lattice {\n")
	out.WriteString("  rankdir=LR;\n")
	fmt.Fprintf(&out, "  %q [label=\"%s\\nauthority domain\\nrevision %d, %d classes\"];\n",
		CoreDesignation, CoreDesignation, s.Domain.RegisterRevision, s.Domain.Classes)
	for _, b := range s.Boundaries {
		if b.Kind == KindDomain {
			continue
		}
		fmt.Fprintf(&out, "  %q [label=\"%s\\n%s, %d classes, %d records\"];\n", b.ID, b.ID, b.Kind, len(b.Classes), b.Records)
		fmt.Fprintf(&out, "  %q -> %q [label=\"contains\"];\n", CoreDesignation, b.ID)
	}
	for _, sc := range s.Scopes {
		fmt.Fprintf(&out, "  %q [label=\"%s\\nlocator-plane scope\\n%s\", style=dashed];\n",
			"scope-"+sc.Name, sc.Name, sc.Address)
		fmt.Fprintf(&out, "  %q -> %q [label=\"locates\", style=dashed];\n", "scope-"+sc.Name, sc.Name)
	}
	out.WriteString("}\n")
	return out.String()
}
