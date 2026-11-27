package understanding

import (
	"sort"

	"github.com/chorais/lattice/internal/store"
)

// The Understanding Provider Framework (REAL-5; AUTHORITY-ECOS-F-8-9-
// COMMISSION-01 D-7): the provider interface model, provider registration
// model and provider identity model — the framework only. Provider
// onboarding remains out of scope (commission §4 explicit restriction): the
// framework supports provider-independence evidence generation (M6-9
// equivalence support; E-5) and disposes the F9-FC6 unowned-provider-
// framework concern within ECOS-F:8.

// ProviderIdentity is the provider identity model: the pinned provider
// coordinates carried in replay pins (R-2; :8:0 D-7) — provider, provider
// version and model version. Identity is declared data; it is never
// discovered, negotiated or minted.
type ProviderIdentity struct {
	Provider     string
	ProviderVer  string
	ModelVersion string
}

// Complete reports whether the identity is fully declared (all three
// coordinates non-empty). An incomplete identity cannot pin replay inputs
// (FM-1 posture: an unpinable required input fails closed typed).
func (p ProviderIdentity) Complete() bool {
	return p.Provider != "" && p.ProviderVer != "" && p.ModelVersion != ""
}

// Key renders the registry key for the identity.
func (p ProviderIdentity) Key() string {
	return p.Provider + "@" + p.ProviderVer + "/" + p.ModelVersion
}

// ProductionInput is the pinned production/replay input set (R-2): every
// replay-required input the producer consumes. No unpinned ambient input
// exists (INV-8-21): a producer consumes exactly what the pins declare.
type ProductionInput struct {
	KnowledgeState string           // knowledge-state designation (pinned)
	Perspective    string           // perspective designation (pinned)
	LensChain      []string         // lens chain, in order (pinned)
	ReasoningGoal  string           // reasoning goal (pinned)
	Strategy       string           // reasoning strategy (pinned)
	Provider       ProviderIdentity // provider identity (pinned)
	Context        string           // execution context (pinned)
}

// ProductionOutput is the deterministic production result: the produced
// descriptive content of an Understanding Artefact — descriptive content
// only, never governance (B-2/B-3 posture; the descriptive-content block of
// ECOS-F:8:1 D-1 §3).
type ProductionOutput struct {
	Results    []map[string]any // Understanding Results elements
	Candidates []map[string]any // Understanding Candidates elements
	Signals    []map[string]any // Understanding Signals elements
}

// Producer is the provider interface model: a deterministic producer of
// Understanding descriptive content over pinned inputs. Providers are
// provider-independent by construction: the framework consumes the
// interface, never any provider-specific machinery (CP4-C6; R-3 provider
// stability; INV-8-24). Produce must be deterministic: the same
// ProductionInput yields the same ProductionOutput — replay equivalence
// (RP-1..RP-3) depends on it, and a non-deterministic producer is a replay
// mismatch (FM-2), never a fallback opportunity.
type Producer interface {
	// Identity declares the provider identity (the pinned coordinates).
	Identity() ProviderIdentity
	// Produce deterministically produces descriptive content over the
	// pinned inputs. Production failure is fail closed typed; there is no
	// fallback producer.
	Produce(in ProductionInput) (ProductionOutput, error)
}

// Registry is the provider registration model: an immutable-by-discipline
// registry of registered producers keyed by declared provider identity.
// Registration is a framework act over declared identities — the registry
// performs no onboarding, no discovery, no external loading and no
// negotiation; it refuses duplicates fail closed (identity conflicts are
// never silently resolved) and refuses incomplete identities (an incomplete
// identity cannot pin replay inputs).
type Registry struct {
	producers map[string]Producer
}

// NewRegistry constructs an empty provider registry.
func NewRegistry() *Registry {
	return &Registry{producers: map[string]Producer{}}
}

// Register registers a producer under its declared identity. Failures are
// typed and fail closed: a nil producer, an incomplete identity or a
// duplicate identity is refused and nothing is registered (denials persist
// nothing).
func (r *Registry) Register(p Producer) error {
	if p == nil {
		return store.ET1("register", "", "", "nil producer")
	}
	id := p.Identity()
	if !id.Complete() {
		return store.ET1("register", "", "", "incomplete provider identity — provider, provider version and model version must all be declared: "+id.Key())
	}
	key := id.Key()
	if _, exists := r.producers[key]; exists {
		return store.ET1("register", "", "", "duplicate provider identity: "+key+" — identity conflicts are never silently resolved")
	}
	r.producers[key] = p
	return nil
}

// Lookup resolves a producer by declared identity. Absence is a typed
// refusal (an unregistered provider cannot produce — no implicit provider
// exists).
func (r *Registry) Lookup(id ProviderIdentity) (Producer, error) {
	p, ok := r.producers[id.Key()]
	if !ok {
		return nil, store.ET1("lookup", "", "", "provider not registered: "+id.Key())
	}
	return p, nil
}

// Registered lists the registered provider identity keys in sorted order
// (deterministic; evidence-surface support for M6-9 equivalence generation).
func (r *Registry) Registered() []string {
	keys := make([]string, 0, len(r.producers))
	for k := range r.producers {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
