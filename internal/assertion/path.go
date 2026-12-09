// Package assertion implements the WP-06 assertion persistence path: the
// typed FA-ASSERTION record lifecycle over a WP-05 persistence provider,
// completing the Tranche A first-milestone chain
//
//	contract → generated type → provider → persist → retrieve →
//	identity behaviour → update behaviour → contract preservation
//
// Layering (ADR-0140 D-5 discipline):
//
//	contract layer (internal/contract/gen) — the only conformance authority
//	provider layer (internal/store, internal/store/fs) — storage and the
//	                                             ET-1/ET-2 error taxonomy
//	path layer (this package)              — assertion lifecycle policies:
//	                                             identity admission (TA-05 D-6
//	                                             AQ-1), update semantics
//	                                             (AQ-3)
//
// The path adds no contract semantics. It never reinterprets or extends the
// FA-ASSERTION contract surface: its admission policies are operational
// policies of the assertion lifecycle, dispositioned under TA-05 D-6 and
// recorded in the WP-06 execution record.
package assertion

import (
	"github.com/chorais/lattice/internal/confidence"
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// ClassAssertion is the FA-ASSERTION contract class identifier.
const ClassAssertion = "FA-ASSERTION"

// Path is the assertion persistence path over a provider (IA-01 §14.1: the
// provider is consumed through its declared surface, store.Store).
type Path struct {
	store            store.Store
	registerRevision int
}

// New constructs an assertion persistence path over the given provider. The
// register revision is the Canonical Contract Register revision in force; it
// must be sourced from the Register (contracts/register.yaml), never
// invented.
func New(s store.Store, registerRevision int) (*Path, error) {
	if s == nil {
		return nil, store.ET1("new", "", "", "provider must not be nil")
	}
	if registerRevision <= 0 {
		return nil, store.ET1("new", "", "", "register revision must be sourced from the Canonical Contract Register")
	}
	return &Path{store: s, registerRevision: registerRevision}, nil
}

// Persist admits a new assertion through the canonical named admission
// pipeline concerns (ADR-0154 D-2; the typed pre-admission stages, with the
// raw document pipeline inside the provider admission gate):
//
//  1. coerce stage — identity-preserving rendering-posture normalisation
//     (coerceCanonicalForm; "present at admission, may be empty" — ADR-0116
//     D-3);
//  2. arbitrate stage, path layer — identity admission policy (TA-05 D-6
//     AQ-1): the assertion identity and every identity it references must be
//     canonical ULIDs (IA-01 §2.2);
//  3. construct stage (typed) — the coerced assertion is rendered into a
//     canonical contract-envelope document (renderEnvelope);
//  4. validate/arbitrate stages, raw layer — contract conformance and the
//     duplicate-identity fail-closed discipline, enforced exclusively by the
//     generated validator and the provider gate (IA-01 §9.3).
//
// Any failure is ET-1: nothing is admitted and nothing is partially written.
func (p *Path) Persist(a gen.Assertion) (store.RecordRef, error) {
	// PC-02 closed-surface gate (EXECUTION-01 §6; ADDENDUM-02 §6): declared
	// perspective confidence profiles are validated against the closed
	// surface of record before admission — the same gate the provider's
	// typed path applies, so both renderings refuse identically
	// (CONFIDENCE FAILURE; RAT-PCX-F3). Empty maps pass unchanged.
	profiles, err := confidence.NormaliseProfiles(a.PerspectiveConfidenceProfiles)
	if err != nil {
		return store.RecordRef{}, err
	}
	a.PerspectiveConfidenceProfiles = profiles
	// PIR-D5 closed-surface gate (GOVERNANCE-DISPOSITION-01 §2/§7): declared
	// perspective interpretations are validated against the closed eight-class
	// surface of record before admission — the same gate the provider's typed
	// path applies. The empty-slice posture of record passes unchanged, so
	// every recorded digest stays byte-identical.
	interpretations, err := confidence.NormaliseInterpretations(a.PerspectiveInterpretations)
	if err != nil {
		return store.RecordRef{}, err
	}
	a.PerspectiveInterpretations = interpretations
	a = coerceCanonicalForm(a)
	if err := checkIdentity(a); err != nil {
		return store.RecordRef{}, err
	}
	return p.persist(a)
}

// Retrieve resolves a persisted assertion by identity and decodes it into the
// generated contract type. Absence is ET-2 explicit degradation (resolution
// is an availability discipline, ACA-10 D-4); a stored record that fails
// contract validation is ET-1 and is never returned (provider discipline).
//
// Retrieval is not identity-policy gated: a non-ULID identity simply cannot
// exist as an admitted record and degrades to ET-2 (not-found).
func (p *Path) Retrieve(id string) (gen.Assertion, error) {
	data, err := p.store.Retrieve(store.RecordRef{Class: ClassAssertion, ID: id})
	if err != nil {
		return gen.Assertion{}, err
	}
	return decodeEnvelope(data)
}

// Exists reports whether an assertion is present, without validation
// (presence is a resolution concern, not a conformance concern).
func (p *Path) Exists(id string) (bool, error) {
	return p.store.Exists(store.RecordRef{Class: ClassAssertion, ID: id})
}

// Enumerate lists the persisted assertions in the canonical enumeration
// order (the certified Scoped Read-Path Enumeration posture, ECOS-F:6).
// Read-only; a class with no persisted records yields an empty set. Additive
// accessor (CR-9 delta register, ECOS-F:9:4): consumes the provider's
// declared enumeration surface, never widens it; no semantics of the
// certified assertion estate change.
func (p *Path) Enumerate() ([]gen.Assertion, error) {
	refs, err := p.store.Enumerate(ClassAssertion)
	if err != nil {
		return nil, err
	}
	out := make([]gen.Assertion, 0, len(refs))
	for _, r := range refs {
		rec, err := p.Retrieve(r.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, nil
}

// Supersede expresses an assertion update (TA-05 D-6 AQ-3 disposition):
// admitted assertions are immutable. An update is a NEW assertion record
// whose Supersedes reference includes the prior record. The prior record is
// never mutated or destroyed (IA-01 §11.1 historical preservation; the
// provider's duplicate-identity fail-closed discipline guarantees no silent
// overwrite).
//
// Supersede applies the full admission policy to the successor, plus the
// update-path policy: the prior record must be present (absence is ET-2
// degradation, never success) and the successor must reference it.
func (p *Path) Supersede(priorID string, successor gen.Assertion) (store.RecordRef, error) {
	prior := store.RecordRef{Class: ClassAssertion, ID: priorID}
	present, err := p.store.Exists(prior)
	if err != nil {
		return store.RecordRef{}, err
	}
	if !present {
		return store.RecordRef{}, store.ET2("supersede", "prior assertion not found: "+prior.String())
	}
	successor = coerceCanonicalForm(successor)
	if err := checkIdentity(successor); err != nil {
		return store.RecordRef{}, err
	}
	if !referencesRecord(successor.Supersedes, priorID) {
		return store.RecordRef{}, store.ET1("supersede", "", "Supersedes",
			"successor must reference the prior assertion it supersedes: "+prior.String())
	}
	return p.persist(successor)
}

func (p *Path) persist(a gen.Assertion) (store.RecordRef, error) {
	data, err := renderEnvelope(a, p.registerRevision)
	if err != nil {
		return store.RecordRef{}, err
	}
	return p.store.Persist(data)
}

// checkIdentity is the typed path's arbitrate-stage admission policy
// (ADR-0154 D-2), the AQ-1 ULID admission policy (TA-05 D-6): every admitted
// assertion identity, and every record identity it references (IR-1:
// references identify records), must be a canonical ULID (IA-01 §2.2).
//
// This is a path-layer admission policy, not a contract rule: the generated
// contract layer constrains identifier structure only, and the WP-04 fixture
// corpus uses placeholder identities for conformance demonstration (those
// fixtures remain admissible at the provider surface).
func checkIdentity(a gen.Assertion) error {
	if !identity.IsULID(a.Id) {
		return store.ET1("admit", "", "Id", "assertion identity is not a canonical ULID (IA-01 §2.2): "+a.Id)
	}
	for _, group := range []struct {
		field string
		refs  []gen.RecordReference
	}{
		{"Evidence", a.Evidence},
		{"Derived From", a.DerivedFrom},
		{"Supersedes", a.Supersedes},
		{"Contradictions", a.Contradictions},
	} {
		for _, r := range group.refs {
			if !identity.IsULID(r.Identifier) {
				return store.ET1("admit", "", group.field,
					"referenced identity is not a canonical ULID (IA-01 §2.2): "+r.Identifier)
			}
		}
	}
	return nil
}

// referencesRecord reports whether refs identify the given FA-ASSERTION
// record.
func referencesRecord(refs []gen.RecordReference, id string) bool {
	for _, r := range refs {
		if r.TargetClass == ClassAssertion && r.Identifier == id {
			return true
		}
	}
	return false
}

// coerceCanonicalForm is the typed path's coerce stage: identity-preserving
// rendering-posture normalisation only, never content. Nil map and slice
// contract fields become empty containers ("present at admission, may be
// empty" — ADR-0116 D-3); nothing is coerced into validity — invalid input
// degrades fail-closed at the downstream gates. It mirrors the WP-05
// provider typed-path coercion exactly; the cross-surface byte-equality test
// in path_test.go guards the two renderings against drift.
func coerceCanonicalForm(a gen.Assertion) gen.Assertion {
	if a.PerspectiveConfidenceProfiles == nil {
		a.PerspectiveConfidenceProfiles = map[string]any{}
	}
	if a.Authority == nil {
		a.Authority = map[string]any{}
	}
	if a.Behaviour == nil {
		a.Behaviour = map[string]any{}
	}
	if a.Metadata == nil {
		a.Metadata = map[string]any{}
	}
	if a.Evidence == nil {
		a.Evidence = []gen.RecordReference{}
	}
	if a.PerspectiveInterpretations == nil {
		a.PerspectiveInterpretations = []map[string]any{}
	}
	if a.DerivedFrom == nil {
		a.DerivedFrom = []gen.RecordReference{}
	}
	if a.Supersedes == nil {
		a.Supersedes = []gen.RecordReference{}
	}
	if a.Contradictions == nil {
		a.Contradictions = []gen.RecordReference{}
	}
	return a
}

// envelopeDocument mirrors the WP-04 canonical interchange envelope. Field
// order is canonical: revision, type, object. Envelope keys are closed
// (ADR-0140): the IA-01 Record Envelope extension is deliberately NOT
// introduced here (TA-05 D-6 AQ-2 disposition — see the WP-06 execution
// record).
type envelopeDocument struct {
	Revision int           `yaml:"revision"`
	Type     string        `yaml:"type"`
	Object   gen.Assertion `yaml:"object"`
}

// renderEnvelope renders the assertion into a canonical contract-envelope
// document for admission through the provider's validated raw path.
func renderEnvelope(a gen.Assertion, revision int) ([]byte, error) {
	data, err := yaml.Marshal(envelopeDocument{Revision: revision, Type: ClassAssertion, Object: a})
	if err != nil {
		return nil, store.ET1("render", "", "", "render assertion envelope: "+err.Error())
	}
	return data, nil
}

// decodeEnvelope decodes a validated persisted document into the generated
// contract type. The document has already passed contract validation at
// retrieval (provider); decoding is mechanical. Malformed structure and
// non-assertion payloads are ET-1.
func decodeEnvelope(data []byte) (gen.Assertion, error) {
	var env envelopeDocument
	if err := yaml.Unmarshal(data, &env); err != nil {
		return gen.Assertion{}, store.ET1("decode", "", "", "stored record is not decodable: "+err.Error())
	}
	if env.Type != ClassAssertion {
		return gen.Assertion{}, store.ET1("decode", "", "type", "stored record is not an assertion: "+env.Type)
	}
	return env.Object, nil
}
