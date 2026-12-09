// Package fs implements the WP-05 filesystem persistence provider: the first
// operational Lattice storage provider, proving the chain
//
//	ADR-0140 → Canonical Contract Register → generated types →
//	filesystem provider → persistence → retrieval → validation
//
// without contract reinterpretation and without a provider-specific contract
// variant (WP-05-AC2, AC-19).
//
// Validation authority is exclusively the generated contract layer
// (internal/contract/gen). The provider adds no semantic rules of its own
// (ADR-0140 D-5: Schema is not Governance; IA-01 §5.2: silent adaptation is
// prohibited).
package fs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/chorais/lattice/internal/authoritytrust"
	"github.com/chorais/lattice/internal/confidence"
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/admission"

	"gopkg.in/yaml.v3"
)

// ClassAssertion is the FA-ASSERTION contract class identifier. It is used
// only by the typed helper (PersistAssertion); the raw Persist path derives
// the class from the document envelope itself.
const ClassAssertion = "FA-ASSERTION"

// layout version guards the on-disk layout; a layout change that breaks
// existing stores must increment it.
const layoutVersion = 1

// Provider is the filesystem persistence provider (IA-01 inline storage
// class). It is a single-node provider: no transactions, snapshots or
// replication — declared honestly through Capabilities (IA-01 §14).
type Provider struct {
	root string
}

// Open initialises (or adopts) a provider root directory:
//
//	<root>/records/<ContractClass>/<RecordId>.yaml   authoritative documents
//	<root>/provider/                                 provider-owned, non-authoritative data (reserved)
//
// records/ is authoritative; provider/ is derived or operational and must
// never be treated as authoritative (IA-01 §12.1 derived-never-authoritative
// discipline).
func Open(root string) (*Provider, error) {
	if strings.TrimSpace(root) == "" {
		return nil, store.ET1("open", "", "", "provider root must not be empty")
	}
	for _, dir := range []string{
		filepath.Join(root, "records"),
		filepath.Join(root, "provider"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, store.ET1("open", "", "", "create provider directory: "+err.Error())
		}
	}
	return &Provider{root: root}, nil
}

// Root returns the provider root directory.
func (p *Provider) Root() string { return p.root }

// LayoutVersion reports the on-disk layout version.
func (p *Provider) LayoutVersion() int { return layoutVersion }

// Capabilities declares the WP-05 filesystem provider's honest capability
// surface (IA-01 §14): single-node, inline storage, atomic single-record
// operations only. Everything not implemented is declared false.
func (p *Provider) Capabilities() store.Capabilities {
	return store.Capabilities{
		SupportsTransactions:          false, // single-record atomicity only (IA-01 §10.1 satisfied; §10.2 not)
		SupportsSnapshots:             false, // ADR-0137 surface, standing pause
		SupportsBackup:                false,
		SupportsRestore:               false,
		SupportsReplication:           false,
		SupportsExternalisedStorage:   false, // inline storage class only (IA-01 §6.2)
		SupportsSharding:              false, // placement is a standing pause (TA-01 D-7)
		SupportsCompression:           false,
		SupportsEncryption:            false,
		SupportsOptimisticConcurrency: false, // version conflict discipline deferred with the IA-01 Record Envelope
		SupportsEnumeration:           true,  // Scoped Read-Path Enumeration (ECOS-F:6:1): read-only, additive, per-class listing
		SupportsGeneralEnumeration:    true,  // General Enumeration (ECOS-F:11 GE-11): all-classes listing composes over the per-class surface
		SupportsRepositoryIndex:       false, // ECOS-F:11 IDX-9: no provider-side index; realised by the additive repository layer
		SupportsRegistryMode:          false, // ECOS-F:11 RM-4: raw admission performs no register-revision gating; realised by the additive repository layer
	}
}

// Persist validates the document against the generated contract layer and,
// only if conformant, atomically persists it at
// records/<class>/<Id>.yaml. The admission sequence is the canonical named
// pipeline (internal/store/admission; ADR-0154 D-2):
// construct → ingest → validate → arbitrate → coerce; the provider supplies
// its arbitrate-stage gate and commits the admitted record. Behaviour:
//
//   - validation failure (any violation) → ET-1 fail closed; nothing written
//   - envelope/identity extraction failure → ET-1 fail closed
//   - record already exists → ET-1 fail closed (no silent overwrite; IA-01
//     §9.3 conflict discipline)
//   - success → record persisted atomically (temp file + rename, IA-01 §10.1)
func (p *Provider) Persist(document []byte) (store.RecordRef, error) {
	out, err := admission.Pipeline{Arbitration: p.arbitrate, AuthorityTrustGate: authoritytrust.AdmitGate}.Run(document)
	if err != nil {
		return store.RecordRef{}, err
	}
	target := p.recordPath(out.Ref)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return store.RecordRef{}, store.ET1("persist", "", "", "create class directory: "+err.Error())
	}
	if err := atomicWrite(target, out.Document); err != nil {
		return store.RecordRef{}, store.ET1("persist", "", "", "atomic write failed: "+err.Error())
	}
	return out.Ref, nil
}

// arbitrate is the provider's arbitrate-stage gate for the named admission
// pipeline: the path-mapping reference guard and the duplicate-identity
// fail-closed discipline (IA-01 §9.3). The fail-closed detail is
// provider-specific by design (the guard guards this provider's path
// mapping), which is why the gate body stays provider-local.
func (p *Provider) arbitrate(ref store.RecordRef) error {
	if err := validateRef(ref); err != nil {
		return err
	}
	if _, err := os.Stat(p.recordPath(ref)); err == nil {
		return store.ET1("persist", "", "", "record already exists: "+ref.String())
	}
	return nil
}

// PersistAssertion is the typed persistence path for FA-ASSERTION: it renders
// the generated Assertion value into a canonical contract-envelope document
// (contract field order, canonical YAML tags), then persists it through the
// same validated raw path — the typed and raw paths share one admission gate.
//
// The revision is the Canonical Contract Register revision in force; callers
// source it from the Register (contracts/register.yaml), never invent it.
//
// Coercion: nil maps and slices are rendered as empty containers (the
// pipeline's coerce stage as identity-preserving normalisation — see
// coerceCanonicalForm; "present at admission, may be empty" — ADR-0116
// D-3); this produces a conformant document and never injects content.
func (p *Provider) PersistAssertion(assertion gen.Assertion, revision int) (store.RecordRef, error) {
	// PC-02 closed-surface gate (EXECUTION-01 §6; ADDENDUM-02 §6): declared
	// perspective confidence profiles are validated against the closed
	// surface of record before rendering — accepting the typed profile at
	// write and the yaml-roundtrip decoded map at read, refusing unknown
	// keys, incomplete profiles, out-of-vocabulary families and out-of-range
	// values fail-closed (CONFIDENCE FAILURE; RAT-PCX-F3). The empty-map
	// posture of record is returned unchanged, so every recorded digest
	// stays byte-identical.
	profiles, err := confidence.NormaliseProfiles(assertion.PerspectiveConfidenceProfiles)
	if err != nil {
		return store.RecordRef{}, err
	}
	assertion.PerspectiveConfidenceProfiles = profiles
	// PIR-D5 closed-surface gate (GOVERNANCE-DISPOSITION-01 §2/§7): declared
	// perspective interpretations are validated against the closed eight-class
	// surface of record before rendering, refusing unknown keys, incomplete
	// interpretations and out-of-vocabulary classes fail-closed (CONFIDENCE
	// FAILURE). The empty-slice posture of record is returned unchanged, so
	// every recorded digest stays byte-identical.
	interpretations, err := confidence.NormaliseInterpretations(assertion.PerspectiveInterpretations)
	if err != nil {
		return store.RecordRef{}, err
	}
	assertion.PerspectiveInterpretations = interpretations
	assertion = p.coerceCanonicalForm(assertion)
	doc := envelopeDocument{
		Revision: revision,
		Type:     ClassAssertion,
		Object:   assertion,
	}
	data, err := yaml.Marshal(doc)
	if err != nil {
		return store.RecordRef{}, store.ET1("persist", "", "", "render assertion envelope: "+err.Error())
	}
	return p.Persist(data)
}

// coerceCanonicalForm is the filesystem provider's coerce stage for the
// typed admission path: identity-preserving rendering-posture normalisation
// only, never content. It mirrors internal/assertion's coerceCanonicalForm
// exactly; the cross-surface byte-equality test guards the two renderings
// against drift.
func (p *Provider) coerceCanonicalForm(assertion gen.Assertion) gen.Assertion {
	if assertion.PerspectiveConfidenceProfiles == nil {
		assertion.PerspectiveConfidenceProfiles = map[string]any{}
	}
	if assertion.Authority == nil {
		assertion.Authority = map[string]any{}
	}
	if assertion.Behaviour == nil {
		assertion.Behaviour = map[string]any{}
	}
	if assertion.Metadata == nil {
		assertion.Metadata = map[string]any{}
	}
	if assertion.Evidence == nil {
		assertion.Evidence = []gen.RecordReference{}
	}
	if assertion.PerspectiveInterpretations == nil {
		assertion.PerspectiveInterpretations = []map[string]any{}
	}
	if assertion.DerivedFrom == nil {
		assertion.DerivedFrom = []gen.RecordReference{}
	}
	if assertion.Supersedes == nil {
		assertion.Supersedes = []gen.RecordReference{}
	}
	if assertion.Contradictions == nil {
		assertion.Contradictions = []gen.RecordReference{}
	}
	return assertion
}

// envelopeDocument mirrors the WP-04 canonical envelope for rendering. Field
// order here is canonical: revision, type, object.
type envelopeDocument struct {
	Revision int           `yaml:"revision"`
	Type     string        `yaml:"type"`
	Object   gen.Assertion `yaml:"object"`
}

// Retrieve returns the persisted document bytes for the reference. Behaviour:
//
//   - record absent → ET-2 explicit degradation (type-distinguishable; never
//     a success-shaped empty result — WP-05-AC10)
//   - malformed reference → ET-1 fail closed
//   - stored document fails validation → ET-1 fail closed: a stored record
//     that no longer conforms is never returned (WP-05-AC5, AC-9)
//   - success → the exact persisted bytes (deterministic, SC-4)
func (p *Provider) Retrieve(ref store.RecordRef) ([]byte, error) {
	if err := validateRef(ref); err != nil {
		return nil, err
	}
	target := p.recordPath(ref)
	data, err := os.ReadFile(target)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, store.ET2("retrieve", "record not found: "+ref.String())
		}
		return nil, store.ET1("retrieve", "", "", "read record: "+err.Error())
	}
	if ok, violations := gen.ValidateLatticeDocument(data); !ok {
		v := violations[0]
		return nil, store.ET1("retrieve", v.Rule, v.Field, "stored record failed retrieval validation: "+v.Detail)
	}
	return data, nil
}

// Exists reports whether the record is present, without validation (presence
// is a resolution concern, not a conformance concern).
func (p *Provider) Exists(ref store.RecordRef) (bool, error) {
	if err := validateRef(ref); err != nil {
		return false, err
	}
	_, err := os.Stat(p.recordPath(ref))
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, store.ET1("exists", "", "", "stat record: "+err.Error())
}

// Enumerate lists the persisted record references of one contract class in
// the canonical enumeration order (store.LessRecordRef). Read-only: the
// operation writes nothing, creates no index and paginates nothing
// (ECOS-F:6 Scoped Read-Path Enumeration).
//
// Behaviour:
//
//   - undeclared capability → ET-2 explicit degradation (never success-shaped)
//   - malformed class → ET-1 fail closed (same component admission rules as
//     the record-reference mapping)
//   - class with no persisted records → empty set (legitimate, deterministic)
//   - unexpected non-record directory content (anything that is not a
//     regular *.yaml record document or a provider temp file) → ET-1 fail
//     closed: the class directory is provider-structured storage, and
//     foreign entries are a structural anomaly, never silently skipped
//   - success → references in canonical order, sorted through the shared
//     comparator so outcomes are identical across providers
func (p *Provider) Enumerate(class string) ([]store.RecordRef, error) {
	if err := store.CheckEnumerationCapability(p.Capabilities()); err != nil {
		return nil, err
	}
	if err := store.ValidateEnumerationClass(class); err != nil {
		return nil, err
	}
	dir := filepath.Join(p.root, "records", class)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []store.RecordRef{}, nil // class with no persisted records
		}
		return nil, store.ET1("enumerate", "", "", "read class directory: "+err.Error())
	}
	refs := make([]store.RecordRef, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue // provider-owned temp files (atomicWrite residue) are not records
		}
		if e.IsDir() || !strings.HasSuffix(name, ".yaml") {
			return nil, store.ET1("enumerate", "", "", "unexpected non-record entry in class directory: "+name)
		}
		refs = append(refs, store.RecordRef{Class: class, ID: strings.TrimSuffix(name, ".yaml")})
	}
	store.SortRecordRefs(refs)
	return refs, nil
}

// recordPath maps a RecordRef to its storage location. Identity and placement
// are separate concerns (IA-01 §3.1): the mapping is provider-local and may
// change without changing identity.
func (p *Provider) recordPath(ref store.RecordRef) string {
	return filepath.Join(p.root, "records", ref.Class, ref.ID+".yaml")
}

// validateRef guards the class/id-to-path mapping: path traversal or empty
// components are structural failures (ET-1).
func validateRef(ref store.RecordRef) error {
	if ref.Class == "" || ref.ID == "" {
		return store.ET1("ref", "", "", "record reference must carry class and identity")
	}
	for _, part := range []string{ref.Class, ref.ID} {
		if strings.ContainsAny(part, "/\\") || part == ".." || strings.HasPrefix(part, ".") {
			return store.ET1("ref", "", "", "record reference contains an unsafe path component: "+part)
		}
	}
	return nil
}

// atomicWrite writes data to target via a same-directory temp file and rename
// (IA-01 §10.1 atomic create).
func atomicWrite(target string, data []byte) error {
	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, ".wp05-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp: %w", err)
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("write temp: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("close temp: %w", err)
	}
	if err := os.Rename(tmpName, target); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("rename: %w", err)
	}
	return nil
}
