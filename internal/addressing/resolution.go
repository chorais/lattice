// Layer 2 — Reference and Resolution (F14-2-D2 Resolution Model,
// F14-2B-D3 Resolution Engine).
//
// The resolution engine resolves a parsed address to a durable object by
// consulting authority FIRST (RG-1, class-granularity, through the
// Registry Seam), then performing the registry lookup, then revalidating
// the record at layer 1, then applying the B-7 visibility gate (VG-2).
// Order is non-reorderable: an address never resolves by syntax, and a
// lookup never precedes authority consultation.
package addressing

import (
	"errors"
	"fmt"
	"strings"

	"github.com/chorais/lattice/internal/behaviour"
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registergen"
	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/semantic"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/topology"
)

// ResolutionKind classifies what a resolution resolved.
type ResolutionKind string

const (
	ResolutionObject        ResolutionKind = "OBJECT"
	ResolutionRegistryMode  ResolutionKind = "REGISTRY-MODE"
	ResolutionLocatorDomain ResolutionKind = "LOCATOR-DOMAIN"
	ResolutionLocatorNode   ResolutionKind = "LOCATOR-NODE"
	ResolutionLocatorBndry  ResolutionKind = "LOCATOR-BOUNDARY"
	ResolutionLocatorScope  ResolutionKind = "LOCATOR-SCOPE"
	ResolutionLocatorRoute  ResolutionKind = "LOCATOR-ROUTE"
	ResolutionLocatorClass  ResolutionKind = "LOCATOR-CLASS"
)

// Resolution is the deterministic outcome of resolving one address.
// Content is present ONLY when Found && Visible && State == ACTIVE
// (VG-2 fail-closed plane: a denied record is located but withheld).
type Resolution struct {
	// Address is the resolved address verbatim.
	Address string
	// Kind is the resolution kind.
	Kind ResolutionKind
	// Scheme is the consulted scheme.
	Scheme string
	// Class is the register class the resolution consulted (objects and
	// registry modes).
	Class string
	// Identity is the resolved object identity (object addresses).
	Identity Identity
	// Ref is the resolved record reference (found objects).
	Ref store.RecordRef
	// State is the chain state of the resolved record (objects).
	State repository.ChainState
	// Found reports whether the address designates something that exists.
	Found bool
	// Visible reports whether the B-7 gate held for the materialised
	// record.
	Visible bool
	// Document is the materialised document — only when Found, Visible
	// and ACTIVE.
	Document []byte
	// LocatorNote carries the locator-plane disclosure (TD-7R/SL-1) for
	// locator resolutions.
	LocatorNote string
	// Trace is the ordered resolution procedure trace.
	Trace []string
	// Failure is the typed failure (nil when content was delivered or an
	// honest, definitive outcome was reached without content).
	Failure *Failure
}

// step appends a trace step.
func (r *Resolution) step(format string, args ...any) {
	r.Trace = append(r.Trace, fmt.Sprintf(format, args...))
}

// Deliverable reports whether resolution delivered content.
func (r *Resolution) Deliverable() bool {
	return r.Found && r.Visible && r.State == repository.ChainActive && r.Document != nil
}

// Resolver is the resolution engine. It is constructed once over a
// certified store and register authority, and fails closed at
// construction on any refusal (register revision drift, repository
// refusal, engine construction refusal).
type Resolver struct {
	st      store.Store
	seam    *registryseam.Seam
	rep     *repository.Layer
	engine  *semantic.Engine
	runtime *behaviour.Runtime
	tstate  *topology.State
}

// NewResolver constructs the resolution engine over a certified store.
func NewResolver(st store.Store) (*Resolver, error) {
	if st == nil {
		return nil, fmt.Errorf("addressing: resolver requires a certified store; fail closed")
	}
	src, err := registergen.LoadContractSource()
	if err != nil {
		return nil, fmt.Errorf("addressing: register source: %w", err)
	}
	seam, err := registryseam.New(src)
	if err != nil {
		return nil, fmt.Errorf("addressing: registry seam construction: %w", err)
	}
	rep, err := repository.New(st, seam.Revision(), repository.WithRegistryMode())
	if err != nil {
		return nil, fmt.Errorf("addressing: repository construction: %w", err)
	}
	engine, err := semantic.New()
	if err != nil {
		return nil, fmt.Errorf("addressing: semantic engine construction: %w", err)
	}
	runtime, err := behaviour.New(engine)
	if err != nil {
		return nil, fmt.Errorf("addressing: behaviour runtime construction: %w", err)
	}
	tstate, err := topology.Derive(st)
	if err != nil {
		return nil, fmt.Errorf("addressing: topology derivation: %w", err)
	}
	return &Resolver{
		st:      st,
		seam:    seam,
		rep:     rep,
		engine:  engine,
		runtime: runtime,
		tstate:  tstate,
	}, nil
}

// Revision discloses the pinned register revision the resolver consults.
func (r *Resolver) Revision() int { return r.seam.Revision() }

// Topology discloses the derived topology state the locator plane renders.
func (r *Resolver) Topology() *topology.State { return r.tstate }

// Resolve resolves one address rendering deterministically. Resolve never
// panics and never synthesises content: every non-delivery outcome is
// typed and loud.
func (r *Resolver) Resolve(raw string) Resolution {
	addr, fail := ParseAddress(raw)
	if fail != nil {
		return Resolution{Address: raw, Failure: fail,
			Trace: []string{"address refused at parse: " + fail.Detail}}
	}
	switch addr.Kind {
	case KindObject:
		return r.resolveObject(addr)
	case KindRegistryMode:
		return r.resolveRegistryMode(addr)
	case KindLocator:
		return r.resolveLocator(addr)
	default:
		return Resolution{Address: raw,
			Failure: &Failure{Kind: FailureInvalidAddress, Rule: RuleAA2,
				Detail: fmt.Sprintf("unroutable address kind %q", addr.Kind)}}
	}
}

// resolveObject resolves a knowledge object address.
func (r *Resolver) resolveObject(addr Address) Resolution {
	res := Resolution{Address: addr.Raw, Kind: ResolutionObject, Scheme: addr.Scheme}
	if addr.Designation == "" {
		res.step("address parsed: OBJECT scheme=%s designation=absent (local-only, AM-4)", addr.Scheme)
	} else {
		res.step("address parsed: OBJECT scheme=%s designation=%s (local domain handle, DT-6)", addr.Scheme, addr.Designation)
	}

	// Stage 1 — authority consultation (RG-1, class-granularity). The
	// object address consults the seam at scheme granularity with the
	// provider-estate wildcard; object-level selection happens after.
	target := addr.Scheme + "://**"
	outcome, err := r.seam.Resolve(target)
	if err != nil {
		res.Failure = seamFailure(err, target)
		res.step("authority consultation refused: %s", res.Failure.Detail)
		return res
	}
	res.Class = outcome.Class
	res.step("authority consulted: seam RG-1 scheme=%s -> class=%s (revision %d, regime %s)",
		addr.Scheme, outcome.Class, outcome.Revision, outcome.Regime)

	// Stage 2 — registry lookup (object-level, after authority).
	identity := addr.Identity
	if identity.Namespace == LocalDesignation {
		identity.Namespace = ""
	}
	listing, err := r.rep.EnumerateClassState(outcome.Class)
	if err != nil {
		res.Failure = &Failure{Kind: FailureEstateInconsistent, Rule: "GE-8",
			Detail: fmt.Sprintf("class enumeration for %s refused: %v", outcome.Class, err)}
		res.step("registry lookup refused: %s", res.Failure.Detail)
		return res
	}
	var hit repository.RefState
	found := false
	for _, rs := range listing.Refs {
		if rs.Ref.ID == identity.Name {
			hit, found = rs, true
			break
		}
	}
	if !found {
		res.Failure = &Failure{Kind: FailureUnresolved, Rule: "IR-1",
			Detail: fmt.Sprintf("identity %q has no chain in class %s under the pinned register revision", identity.String(), outcome.Class)}
		res.step("registry lookup: no chain for identity %s in class %s", identity.String(), outcome.Class)
		return res
	}
	res.Identity = identity
	res.step("registry lookup: chain located %s", hit.Ref.String())

	// Stage 3 — chain-state check. Retired chains are located but their
	// content is never materialised (registry query discipline).
	tip, state, err := r.rep.CurrentOf(hit.Ref)
	if err != nil {
		res.Failure = &Failure{Kind: FailureEstateInconsistent, Rule: "UPS-1",
			Detail: fmt.Sprintf("chain-state check for %s refused: %v", hit.Ref.String(), err)}
		res.step("chain-state check refused: %s", res.Failure.Detail)
		return res
	}
	res.Ref = tip
	res.State = state
	res.Found = true
	if state == repository.ChainRetired {
		res.step("chain retired (retired by %s); content withheld per registry query discipline", hit.RetiredBy.String())
		return res
	}
	res.step("chain state ACTIVE, tip %s", tip.String())

	// Stage 4 — retrieval + layer-1 revalidation.
	doc, err := r.st.Retrieve(tip)
	if err != nil {
		res.Failure = &Failure{Kind: FailureEstateInconsistent, Rule: "S-4",
			Detail: fmt.Sprintf("tip retrieval for %s refused: %v", tip.String(), err)}
		res.step("retrieval refused: %s", res.Failure.Detail)
		return res
	}
	if ok, violations := gen.ValidateLatticeDocument(doc); !ok {
		res.Failure = &Failure{Kind: FailureEstateInconsistent, Rule: "D-5",
			Detail: fmt.Sprintf("tip %s failed layer-1 revalidation", tip.String())}
		res.step("layer-1 revalidation failed: %s", firstViolation(violations))
		return res
	}
	res.step("layer-1 revalidation held for tip %s", tip.String())

	// Stage 5 — B-7 visibility gate (VG-2 fail-closed plane). The gate is
	// consumed through the behaviour runtime, never reimplemented.
	view := semantic.NewCorpusView(r.engine.Corpus())
	if err := view.AddDocument(doc); err != nil {
		res.Failure = &Failure{Kind: FailureEstateInconsistent, Rule: "VG-2",
			Detail: fmt.Sprintf("corpus view build for %s refused: %v", tip.String(), err)}
		res.step("view build refused: %s", res.Failure.Detail)
		return res
	}
	eval, err := r.runtime.Evaluate(doc, view, behaviour.Action{Kind: "ACCESS"})
	if err != nil {
		res.Failure = &Failure{Kind: FailureEstateInconsistent, Rule: "VG-2",
			Detail: fmt.Sprintf("access evaluation for %s refused: %v", tip.String(), err)}
		res.step("access evaluation refused: %s", res.Failure.Detail)
		return res
	}
	if !eval.Held() {
		res.Failure = &Failure{Kind: FailureVisibilityDenied, Rule: "VG-2",
			Detail: fmt.Sprintf("B-7 access gate denied %s; the record is located but its content is withheld", tip.String())}
		res.step("B-7 visibility gate DENIED; content withheld (fail-closed plane)")
		return res
	}
	res.Visible = true
	res.Document = doc
	res.step("B-7 visibility gate held; content delivered")
	return res
}

// resolveRegistryMode resolves a reserved registry mode address.
func (r *Resolver) resolveRegistryMode(addr Address) Resolution {
	res := Resolution{Address: addr.Raw, Kind: ResolutionRegistryMode, Scheme: addr.Scheme}
	res.step("address parsed: REGISTRY-MODE mode=%s designation=%s", addr.Scheme, addr.Designation)
	return r.resolveModeTarget(res, addr.Raw)
}

// resolveModeTarget consults the seam for a registry-mode target and
// completes the resolution disclosure on res.
func (r *Resolver) resolveModeTarget(res Resolution, target string) Resolution {
	outcome, err := r.seam.Resolve(target)
	if err != nil {
		res.Failure = seamFailure(err, target)
		res.step("authority consultation refused: %s", res.Failure.Detail)
		return res
	}
	res.Class = outcome.Class
	res.Found = true
	res.step("authority consulted: seam registry mode=%s -> class=%s (revision %d, authority %s)",
		outcome.Scheme, outcome.Class, outcome.Revision, localRegistryAuthorityName)
	res.step("registry designation declared under the pinned register revision; class posture operable through the registry surface")
	return res
}

// resolveLocator resolves a locator-plane topology rendering (AM-6
// declared implementation rendering; TD-7R/SL-1 locator discipline).
func (r *Resolver) resolveLocator(addr Address) Resolution {
	res := Resolution{Address: addr.Raw, Scheme: addr.Scheme}
	res.step("address parsed: LOCATOR kind=%s designation=%s (locator plane: organisation and visibility only, TD-7R/SL-1)", addr.Locator, addr.Designation)
	res.step("disclosure: the lattice:// rendering is a declared implementation rendering, never an adopted global grammar (AM-6)")

	switch addr.Locator {
	case LocatorDomain:
		res.Kind = ResolutionLocatorDomain
		res.Found = true
		res.LocatorNote = fmt.Sprintf("single authority domain %q (DT-6 reduction); the designation is a presentation handle and confers nothing (E-2 Q2)", topology.CoreDesignation)
		res.step("locator resolved: authority domain %s at register revision %d", topology.CoreDesignation, r.tstate.Domain.RegisterRevision)
		return res

	case LocatorNode:
		res.Kind = ResolutionLocatorNode
		if addr.LocatorRest != topology.CoreDesignation {
			res.Failure = &Failure{Kind: FailureUnresolved, Rule: "DT-6",
				Detail: fmt.Sprintf("node %q does not exist: the lattice is a single authority domain; node admission is an authority act (DT-2) and this engine neither admits nor retires nodes", addr.LocatorRest)}
			res.step("locator refused: %s", res.Failure.Detail)
			return res
		}
		res.Found = true
		res.LocatorNote = fmt.Sprintf("node %q is the single authority domain (DT-6); node identity is presented, never granted", topology.CoreDesignation)
		res.step("locator resolved: node %s (the single authority domain)", topology.CoreDesignation)
		return res

	case LocatorBoundary:
		res.Kind = ResolutionLocatorBndry
		b, ok := r.tstate.Boundary(addr.LocatorRest)
		if !ok {
			res.Failure = &Failure{Kind: FailureUnresolved, Rule: "N-5",
				Detail: fmt.Sprintf("boundary %q is not a derived topology boundary", addr.LocatorRest)}
			res.step("locator refused: %s", res.Failure.Detail)
			return res
		}
		res.Found = true
		res.Class = boundaryClassSummary(b)
		res.LocatorNote = fmt.Sprintf("boundary %s (%s, %d classes) presents existing declared scope; it owns nothing and grants nothing (N-5)", b.ID, b.Kind, len(b.Classes))
		res.step("locator resolved: boundary %s (%s, %d classes)", b.ID, b.Kind, len(b.Classes))
		return res

	case LocatorScope:
		res.Kind = ResolutionLocatorScope
		sc, ok := r.tstate.Scope(addr.LocatorRest)
		if !ok {
			res.Failure = &Failure{Kind: FailureUnresolved, Rule: "TD-7R",
				Detail: fmt.Sprintf("scope %q is not a derived locator-plane scope", addr.LocatorRest)}
			res.step("locator refused: %s", res.Failure.Detail)
			return res
		}
		res.Found = true
		res.LocatorNote = "locator-plane sub-lattice posture (TD-7R/SL-1): an Addressable Governed Knowledge Space for organisation and visibility; NEVER an authority construct, NEVER a topology node, confers no authority, grants no capability"
		res.step("locator resolved: scope %s (plane LOCATOR; sub-lattice posture is locator-plane only)", sc.Name)
		return res

	case LocatorRoute:
		res.Kind = ResolutionLocatorRoute
		if addr.LocatorRest == "**" {
			var classes []string
			for _, b := range r.tstate.Boundaries {
				if b.ID == "ROUTING" {
					classes = b.Classes
				}
			}
			res.Found = true
			res.Class = strings.Join(classes, " ")
			res.LocatorNote = fmt.Sprintf("routing-plane disclosure: %d declared routing classes; routes are register-declared classes, never invented surfaces", len(classes))
			res.step("locator resolved: routing surfaces enumerated (%d classes)", len(classes))
			return res
		}
		res.Failure = &Failure{Kind: FailureUnresolved, Rule: "AM-6",
			Detail: fmt.Sprintf("route locator %q is not a declared locator rendering (only route/** is declared in the single-estate posture); concrete routing surfaces are knowledge objects addressed by their own schemes", addr.LocatorRest)}
		res.step("locator refused: %s", res.Failure.Detail)
		return res

	case LocatorClass:
		res.Kind = ResolutionLocatorClass
		res.LocatorNote = "class locator: the locator rendering delegates to the reserved registry mode designation; the seam remains the sole authority for what the designation resolves to (RG-1)"
		// A class locator renders a registry designation.
		delegate := RegistryModeChorais + "://" + addr.LocatorRest
		res.step("locator delegates to registry designation %s", delegate)
		inner := r.resolveModeTarget(res, delegate)
		inner.Address = addr.Raw
		return inner

	default:
		return Resolution{Address: addr.Raw,
			Failure: &Failure{Kind: FailureInvalidAddress, Rule: RuleAM6,
				Detail: fmt.Sprintf("locator kind %q unhandled", addr.Locator)}}
	}
}

// boundaryClassSummary renders a compact class summary for a boundary.
func boundaryClassSummary(b topology.Boundary) string {
	if len(b.Classes) == 0 {
		return "(no classes)"
	}
	if len(b.Classes) <= 3 {
		return strings.Join(b.Classes, ",")
	}
	return fmt.Sprintf("%s..%s (%d classes)", b.Classes[0], b.Classes[len(b.Classes)-1], len(b.Classes))
}

// seamFailure maps a seam failure to the addressing failure taxonomy.
func seamFailure(err error, target string) *Failure {
	var sf *registryseam.Failure
	if errors.As(err, &sf) && sf != nil {
		kind := FailureUnresolved
		switch sf.Kind {
		case registryseam.FailureNoAuthority:
			kind = FailureNoAuthority
		case registryseam.FailureInvalidTarget:
			kind = FailureUnresolved
		case registryseam.FailureUnresolved:
			kind = FailureUnresolved
		}
		rule := sf.Rule
		if rule == "" {
			rule = "RG-1"
		}
		return &Failure{Kind: kind, Rule: rule,
			Detail: fmt.Sprintf("seam refused %s: %s", target, sf.Detail)}
	}
	return &Failure{Kind: FailureEstateInconsistent, Rule: "RG-1",
		Detail: fmt.Sprintf("seam consultation for %s failed: %v", target, err)}
}

// firstViolation renders the first layer-1 violation for disclosure.
func firstViolation(violations []gen.ValidationViolation) string {
	if len(violations) == 0 {
		return "no violation detail"
	}
	return fmt.Sprintf("%s: %s", violations[0].Field, violations[0].Detail)
}

// localRegistryAuthorityName is the local registry authority disclosure.
const localRegistryAuthorityName = "canonical-contract-register"
