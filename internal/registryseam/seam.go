// Package registryseam implements the Registry Seam (ADR-0153;
// REGISTRY-ARCHITECTURE PL-5 M-L3, estate concern L-11 activated): the
// architectural resolution point between identity, addressability, admission
// and trust. It owns designation resolution for every FROM-target grammar —
// exact register class designations, knowledge schemes, and the reserved
// registry modes — and turns resolution outcomes into typed, FF-classified
// surfaces consumed by runtime behaviour.
//
// Authority discipline (binding throughout):
//
//	resolution is authority consultation (ADR-0153 D-1): every resolution
//	consults the pinned Canonical Contract Register under regime RG-1
//	(exact); the seam never consults a remote registry, never widens
//	authority scope and never grants authority, capability or trust — a
//	designation is a name that references authority, never confers it
//	(ADR-0152; INV-5 generalised);
//	register pinning: the seam is constructed against one register
//	revision and refuses construction against any other; every
//	consultation therefore occurs against the pinned revision;
//	no silent fallback (ADR-0153 D-7): a designation that cannot resolve
//	under the exact-designation rule yields a typed, FF-classified
//	failure — the seam never re-resolves to a different identity, never
//	synthesises an outcome and never degrades silently (ADR-0104 §11.5);
//	ambiguity is structurally eliminated rather than resolved: duplicate
//	knowledge schemes and collisions between reserved registry modes and
//	knowledge schemes are refused at construction (ADR-0153 D-4), so no
//	resolution ever silently picks between competing candidates;
//	exactness (ADR-0153 D-5): a registry-mode designation resolves if and
//	only if it exactly names a register-declared class identity under the
//	pinned revision. Wildcards, nested paths and case folding never
//	resolve — scope never widens;
//	the seam consumes identity, addressability, admission and trust
//	surfaces and redefines none of them: class identities, family
//	schemes, field surfaces and trust are register authority read
//	read-only at construction.
//
// The only locally realised registry authority is the Canonical Contract
// Register itself (LocalRegistryAuthority token canonical-contract-register,
// register-declared). A reserved registry mode designating any other
// authority is recognised but its consultation cannot complete locally:
// resolution fails typed under FF-4 (resolution failure), never silently
// and never by falling back to another path.
package registryseam

import (
	"fmt"
	"sort"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registergen"
)

// RegisterRevision is the authoritative Canonical Contract Register
// revision the seam is built against. The seam refuses construction against
// a register source at any other revision (register-pinning bound).
const RegisterRevision = 14

// LocalRegistryAuthority is the authority value the local resolution
// machinery recognises as consultable (register-declared; see
// registergen.LocalRegistryAuthority). A reserved registry mode designating
// any other authority is not realised locally: its consultation cannot
// complete and resolution fails typed under FF-4.
const LocalRegistryAuthority = registergen.LocalRegistryAuthority

// RegimeRG1 is the resolution regime the seam operates under: exact
// designation against a uniquely keyed, pinned register authority.
const RegimeRG1 = "RG-1"

// Mode identifies which resolution path arbitrated a designation.
type Mode string

// The closed resolution-path set. The partition is total and mutually
// exclusive (construction-guaranteed): a designation without a scheme
// component is a class designation; a designation whose scheme is a
// reserved registry mode is a registry designation; every other schemed
// designation is a knowledge-scheme designation. Reserved registry modes
// never alias knowledge schemes, so no designation is ever contested
// between paths.
const (
	ModeClass    Mode = "class"    // exact register class identity (no scheme)
	ModeScheme   Mode = "scheme"   // knowledge scheme (<scheme>://** or <scheme>://*)
	ModeRegistry Mode = "registry" // reserved registry mode (§16)
)

// FailureKind classifies a typed resolution failure.
type FailureKind string

// The closed typed-failure set (RLQ-12). There is no ambiguity kind:
// ambiguity is structurally eliminated at seam construction, so a runtime
// resolution can never observe it.
const (
	// FailureInvalidTarget is a designation-grammar failure: the target
	// does not name anything the designation grammar admits. It is an
	// addressability refusal (E-classified), not a resolution failure.
	FailureInvalidTarget FailureKind = "invalid-target"
	// FailureNoAuthority is a resolution failure (FF-4): the designation
	// names a registry authority with no local realisation, so authority
	// consultation cannot complete.
	FailureNoAuthority FailureKind = "no-authority"
	// FailureUnresolved is a resolution failure (FF-4): the designation is
	// well-formed and names a locally consultable authority, but does not
	// exactly resolve to a register-declared class under the pinned
	// revision (exactness; scope never widens).
	FailureUnresolved FailureKind = "unresolved"
)

// FF4 is the only resolution failure class reachable through the local
// seam (consultation cannot complete). Authority-unverifiable failures
// (FF-3) are unreachable at runtime: the consulted register is verified
// against the pinned revision at construction, and drift is refused at
// construction rather than surfacing as a resolution verdict.
const FF4 = "FF-4"

// Failure is a typed resolution failure surface. Kind classifies the
// failure; FFClass carries the FF resolution-failure class (empty for
// grammar failures, which are E-classified); Rule is the failure rule the
// consuming runtime surfaces (an E-rule for grammar failures, the FF class
// for resolution failures); Target is the offending designation verbatim;
// Detail explains the refusal. Failures are values: they carry no outcome,
// admit no retry-through-fallback and are safe to surface verbatim.
type Failure struct {
	Kind    FailureKind
	FFClass string
	Rule    string
	Target  string
	Detail  string
}

// Error implements error. The seam never returns an untyped error from
// Resolve.
func (f *Failure) Error() string {
	if f.FFClass == "" {
		return fmt.Sprintf("registry seam: %s (%s): %s: %s", f.Kind, f.Rule, f.Target, f.Detail)
	}
	return fmt.Sprintf("registry seam: %s (%s/%s): %s: %s", f.Kind, f.FFClass, f.Rule, f.Target, f.Detail)
}

// Outcome is a successful resolution: the arbitration verdict, the resolved
// register class, the designation scheme actually consulted, the resolution
// regime and the pinned register revision the consultation occurred
// against. Outcomes are conditions, never records: the seam persists
// nothing, emits nothing and grants nothing.
type Outcome struct {
	// Mode is the resolution path that arbitrated the designation.
	Mode Mode
	// Class is the resolved register class ID.
	Class string
	// Scheme is the designation scheme actually consulted: empty for a
	// class designation, the lowercased scheme otherwise.
	Scheme string
	// Regime is the resolution regime (always RG-1 in the local seam).
	Regime string
	// Revision is the pinned register revision the consultation occurred
	// against.
	Revision int
	// Designation is the resolved designation verbatim.
	Designation string
}

// Seam is the Registry Seam: the local designation-resolution machinery.
// It is constructed once from register authority and is immutable
// afterwards; every resolution consults the pinned register revision.
type Seam struct {
	// revision is the pinned register revision.
	revision int
	// classIDs is the set of register-declared class identities (exact).
	classIDs map[string]bool
	// classScheme maps lowercased knowledge schemes to register class IDs.
	classScheme map[string]string
	// modes maps lowercased reserved registry modes to their designated
	// authorities (generated contract data, register-declared).
	modes map[string]string
	// declared is the register-declared Registry Seam declaration.
	declared gen.RegistrySeamDeclaration
}

// New constructs the seam from register authority. Construction fails
// closed on: a nil source, a register revision that is not the pinned
// revision, an absent or non-conformant Registry Seam declaration, drift
// between the register declaration and the generated contract data, a
// register class carrying no recognised family prefix, duplicate knowledge
// schemes, or a knowledge scheme colliding with a reserved registry mode.
// Ambiguity between competing resolution paths is therefore structurally
// eliminated before any resolution executes (ADR-0153 D-4).
func New(src *registergen.ContractSource) (*Seam, error) {
	if src == nil {
		return nil, fmt.Errorf("registry seam: nil contract source; fail closed")
	}
	if src.Register.Register.Revision != RegisterRevision {
		return nil, fmt.Errorf("registry seam: register revision %d is not the pinned revision %d; fail closed",
			src.Register.Register.Revision, RegisterRevision)
	}
	decl, err := src.Register.RegistrySeamDeclaration()
	if err != nil {
		return nil, fmt.Errorf("registry seam: %w", err)
	}
	if decl.Regime != RegimeRG1 {
		return nil, fmt.Errorf("registry seam: declared regime %q is not %s; fail closed", decl.Regime, RegimeRG1)
	}
	for _, fc := range decl.FailureClasses {
		if fc != FF4 {
			return nil, fmt.Errorf("registry seam: declared failure class %q is outside the locally reachable set (%s); fail closed", fc, FF4)
		}
	}

	// Drift check: the generated contract data must agree with the register
	// declaration for every declared mode. A divergence means the register
	// advanced without regeneration; the seam refuses to consult it.
	modes := map[string]string{}
	for _, m := range decl.Modes {
		genAuthority, ok := gen.RegistryModeAuthority(m.Mode)
		if !ok || genAuthority != m.Authority {
			return nil, fmt.Errorf("registry seam: mode %q authority %q disagrees with generated contract data; regenerate contracts; fail closed",
				m.Mode, m.Authority)
		}
		if _, clash := modes[m.Mode]; clash {
			return nil, fmt.Errorf("registry seam: registry mode %q is declared more than once; fail closed", m.Mode)
		}
		modes[m.Mode] = m.Authority
	}

	classIDs := map[string]bool{}
	classScheme := map[string]string{}
	for i := range src.Families {
		for j := range src.Families[i].Classes {
			class := &src.Families[i].Classes[j]
			classIDs[class.ID] = true
			prefix := familyPrefix(class.ID)
			if prefix == "" {
				return nil, fmt.Errorf("registry seam: class %s carries no recognised family prefix; fail closed", class.ID)
			}
			scheme := strings.ToLower(strings.TrimPrefix(class.ID, prefix))
			if _, clash := classScheme[scheme]; clash {
				return nil, fmt.Errorf("registry seam: knowledge scheme %q resolves to more than one register class; fail closed", scheme)
			}
			if _, reserved := modes[scheme]; reserved {
				return nil, fmt.Errorf("registry seam: knowledge scheme %q collides with reserved registry mode %q; fail closed", scheme, scheme)
			}
			classScheme[scheme] = class.ID
		}
	}

	return &Seam{
		revision:    src.Register.Register.Revision,
		classIDs:    classIDs,
		classScheme: classScheme,
		modes:       modes,
		declared:    gen.DeclaredRegistrySeam(),
	}, nil
}

// familyPrefix returns the family prefix carried by a register class ID.
func familyPrefix(classID string) string {
	for _, p := range []string{"FABRIC-", "FA-", "FB-", "FC-", "FD-", "FE-", "FF-", "ECOS-"} {
		if strings.HasPrefix(classID, p) {
			return p
		}
	}
	return ""
}

// Arbitrate returns the resolution path that owns a designation. The
// partition is total and mutually exclusive (construction-guaranteed), so
// arbitration is deterministic and never contested: a designation without a
// scheme component is owned by the class path; a designation whose scheme
// is a reserved registry mode is owned by the registry path (even where
// resolution will subsequently fail typed — arbitration identifies the
// path, not the outcome); every other schemed designation is owned by the
// knowledge-scheme path. Arbitration never consults authority and never
// fails.
func (s *Seam) Arbitrate(target string) Mode {
	scheme, _, hasScheme := strings.Cut(target, "://")
	if !hasScheme {
		return ModeClass
	}
	if _, reserved := s.modes[strings.ToLower(scheme)]; reserved {
		return ModeRegistry
	}
	return ModeScheme
}

// Resolve resolves one designation into an Outcome under the pinned
// register revision, or fails with a typed *Failure. Resolution is
// deterministic: the same designation always yields the same outcome or the
// same failure.
//
// Regime RG-1 (exact):
//
//	class designations resolve iff they exactly name a register-declared
//	class identity; any other unschemed target is a grammar refusal;
//	knowledge-scheme designations resolve iff the scheme names exactly one
//	register class (construction-guaranteed) and the path is the flat
//	estate path (** or *);
//	registry-mode designations resolve iff the mode designates the locally
//	realised registry authority and the designation exactly names a
//	register-declared class identity. A mode with no locally realised
//	authority fails typed under FF-4 (consultation cannot complete); any
//	other registry designation — wildcards, nested paths, case folding,
//	non-class paths — fails typed under FF-4 (exactness; scope never
//	widens).
func (s *Seam) Resolve(target string) (Outcome, error) {
	scheme, path, hasScheme := strings.Cut(target, "://")
	if hasScheme {
		lower := strings.ToLower(scheme)
		if authority, reserved := s.modes[lower]; reserved {
			return s.resolveRegistry(target, lower, authority, path)
		}
		class, ok := s.classScheme[lower]
		if !ok {
			return Outcome{}, &Failure{
				Kind:   FailureInvalidTarget,
				Rule:   "E-UNKNOWN-FIELD",
				Target: target,
				Detail: "knowledge FROM scheme " + scheme + " resolves to no register class",
			}
		}
		if path != "**" && path != "*" {
			return Outcome{}, &Failure{
				Kind:   FailureInvalidTarget,
				Rule:   "E-MALFORMED-VALUE",
				Target: target,
				Detail: "knowledge FROM path must be ** or * (the provider estate is flat); got " + path,
			}
		}
		return Outcome{
			Mode:        ModeScheme,
			Class:       class,
			Scheme:      lower,
			Regime:      RegimeRG1,
			Revision:    s.revision,
			Designation: target,
		}, nil
	}
	if !s.classIDs[target] {
		return Outcome{}, &Failure{
			Kind:   FailureInvalidTarget,
			Rule:   "E-UNKNOWN-FIELD",
			Target: target,
			Detail: "FROM target " + target + " is not a register class",
		}
	}
	return Outcome{
		Mode:        ModeClass,
		Class:       target,
		Regime:      RegimeRG1,
		Revision:    s.revision,
		Designation: target,
	}, nil
}

// resolveRegistry resolves a reserved registry-mode designation. Consultation
// proceeds only where the mode designates the locally realised registry
// authority; where it does not, the consultation cannot complete and the
// failure is typed FF-4 (never silent, never fallback).
func (s *Seam) resolveRegistry(target, mode, authority, path string) (Outcome, error) {
	if authority != LocalRegistryAuthority {
		return Outcome{}, &Failure{
			Kind:    FailureNoAuthority,
			FFClass: FF4,
			Rule:    FF4,
			Target:  target,
			Detail:  "registry mode " + mode + " designates registry authority " + authority + ", which is not realised locally; authority consultation cannot complete",
		}
	}
	if !s.classIDs[path] {
		return Outcome{}, &Failure{
			Kind:    FailureUnresolved,
			FFClass: FF4,
			Rule:    FF4,
			Target:  target,
			Detail:  "registry designation " + target + " does not exactly name a register-declared class identity under the pinned register revision (exactness; scope never widens)",
		}
	}
	return Outcome{
		Mode:        ModeRegistry,
		Class:       path,
		Scheme:      mode,
		Regime:      RegimeRG1,
		Revision:    s.revision,
		Designation: target,
	}, nil
}

// Declared returns the register-declared Registry Seam declaration the seam
// consults (defensive copy of the FF-class and bounds slices).
func (s *Seam) Declared() gen.RegistrySeamDeclaration {
	decl := s.declared
	decl.FailureClasses = make([]string, len(s.declared.FailureClasses))
	copy(decl.FailureClasses, s.declared.FailureClasses)
	decl.Bounds = make([]string, len(s.declared.Bounds))
	copy(decl.Bounds, s.declared.Bounds)
	return decl
}

// Modes returns the reserved registry-mode schemes (IA-04 §16) exactly as
// the register declares them, sorted, as a defensive copy.
func (s *Seam) Modes() []string {
	modes := make([]string, 0, len(s.modes))
	for mode := range s.modes {
		modes = append(modes, mode)
	}
	sort.Strings(modes)
	return modes
}

// ModeAuthority resolves a reserved registry mode to the registry authority
// the register declares it designates. ok is false for a scheme that is not
// a declared registry mode.
func (s *Seam) ModeAuthority(mode string) (string, bool) {
	a, ok := s.modes[mode]
	return a, ok
}

// Revision returns the pinned register revision every consultation occurs
// against.
func (s *Seam) Revision() int { return s.revision }
