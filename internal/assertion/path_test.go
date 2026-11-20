// Path tests for the WP-06 assertion persistence path. The generated fixture
// corpus supplies the assertion content (no hand-authored contract assets);
// identities are substituted with canonical ULIDs because the WP-04 fixture
// identities are conformance placeholders, while the path enforces the IA-01
// §2.2 identity admission policy (TA-05 D-6 AQ-1).
package assertion

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"

	"gopkg.in/yaml.v3"
)

// repoRoot resolves the Lattice repository root regardless of test working
// directory. thisFile: <root>/internal/assertion/path_test.go → three Dirs.
func repoRoot(t *testing.T) string {
	t.Helper()
	_, thisFile, _, _ := runtime.Caller(0)
	return filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
}

// fixtureAssertion decodes the generated positive assertion fixture into the
// generated contract type. Its content is never modified apart from identity
// substitution performed explicitly by each test.
func fixtureAssertion(t *testing.T) gen.Assertion {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), "tests", "fixtures", "generated", "assertion-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read generated fixture: %v", err)
	}
	var env envelopeDocument
	if err := yaml.Unmarshal(data, &env); err != nil {
		t.Fatalf("decode fixture envelope: %v", err)
	}
	if env.Type != ClassAssertion {
		t.Fatalf("fixture is not an assertion: %s", env.Type)
	}
	return env.Object
}

const ulidBase = "01ARZ3NDEKTSV4RRFFQ69G5F" // 24-char canonical head, first char ≤ 7

// ulidAlphabet is the Crockford Base32 canonical alphabet (identity package
// posture, mirrored here for deterministic test identity derivation).
const ulidAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// testULID derives a distinct canonical ULID from n (deterministic test
// identities; identity issuance remains out of scope, IA-01 §15).
func testULID(n int) string {
	return ulidBase + string(ulidAlphabet[(n/32)%32]) + string(ulidAlphabet[n%32])
}

// withULIDIdentity substitutes the assertion identity and every referenced
// identity with distinct canonical ULIDs, leaving all other fixture content
// untouched.
func withULIDIdentity(a gen.Assertion, n int) gen.Assertion {
	a.Id = testULID(n)
	sub := func(refs []gen.RecordReference) []gen.RecordReference {
		out := make([]gen.RecordReference, len(refs))
		for i, r := range refs {
			r.Identifier = testULID(n + 1 + i)
			out[i] = r
		}
		return out
	}
	a.Evidence = sub(a.Evidence)
	a.DerivedFrom = sub(a.DerivedFrom)
	a.Supersedes = sub(a.Supersedes)
	a.Contradictions = sub(a.Contradictions)
	return a
}

func newTestPath(t *testing.T) (*Path, *fs.Provider) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "store")
	provider, err := fs.Open(root)
	if err != nil {
		t.Fatalf("open provider: %v", err)
	}
	path, err := New(provider, 1)
	if err != nil {
		t.Fatalf("new path: %v", err)
	}
	return path, provider
}

func TestNewRejectsNilProviderAndInvalidRevision(t *testing.T) {
	if _, err := New(nil, 1); !store.IsET1(err) {
		t.Errorf("New(nil, 1) error = %v, want ET-1", err)
	}
	_, provider := newTestPath(t)
	if _, err := New(provider, 0); !store.IsET1(err) {
		t.Errorf("New(provider, 0) error = %v, want ET-1", err)
	}
}

func TestPersistRetrieveRoundTrip(t *testing.T) {
	path, _ := newTestPath(t)
	want := withULIDIdentity(fixtureAssertion(t), 1)

	ref, err := path.Persist(want)
	if err != nil {
		t.Fatalf("persist: %v", err)
	}
	if ref.Class != ClassAssertion || ref.ID != want.Id {
		t.Fatalf("ref = %s, want %s/%s", ref, ClassAssertion, want.Id)
	}

	got, err := path.Retrieve(want.Id)
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("retrieved assertion differs from admitted value")
	}

	again, err := path.Retrieve(want.Id)
	if err != nil {
		t.Fatalf("second retrieve: %v", err)
	}
	if !reflect.DeepEqual(got, again) {
		t.Fatalf("retrieval is not deterministic")
	}
}

func TestPersistRejectsNonULIDIdentity(t *testing.T) {
	path, _ := newTestPath(t)
	a := fixtureAssertion(t) // fixture placeholder identity, deliberately retained

	_, err := path.Persist(a)
	if !store.IsET1(err) {
		t.Fatalf("persist error = %v, want ET-1", err)
	}
	if store.ViolationRule(err) != "" {
		t.Errorf("identity policy error must not masquerade as a contract rule: %q", store.ViolationRule(err))
	}
	var e *store.Error
	if !errors.As(err, &e) || e.Field != "Id" {
		t.Errorf("error field = %v, want Id", err)
	}
}

func TestPersistRejectsNonULIDReferenceIdentifier(t *testing.T) {
	path, _ := newTestPath(t)
	a := withULIDIdentity(fixtureAssertion(t), 1)
	a.Evidence[0].Identifier = "asrt-evidence-000" // non-ULID reference

	_, err := path.Persist(a)
	if !store.IsET1(err) {
		t.Fatalf("persist error = %v, want ET-1", err)
	}
	var e *store.Error
	if !errors.As(err, &e) || e.Field != "Evidence" {
		t.Errorf("error field = %v, want Evidence", err)
	}
}

func TestPersistRejectsContractViolation(t *testing.T) {
	path, _ := newTestPath(t)
	a := withULIDIdentity(fixtureAssertion(t), 1)
	a.FactStatus = "Bogus" // outside the ADR-0116 F1-D5 ladder

	_, err := path.Persist(a)
	if !store.IsET1(err) {
		t.Fatalf("persist error = %v, want ET-1", err)
	}
	if rule := store.ViolationRule(err); rule != gen.RuleEnumMembership {
		t.Errorf("rule = %q, want %s", rule, gen.RuleEnumMembership)
	}
}

func TestPersistDuplicateFailsClosed(t *testing.T) {
	path, _ := newTestPath(t)
	a := withULIDIdentity(fixtureAssertion(t), 1)

	if _, err := path.Persist(a); err != nil {
		t.Fatalf("first persist: %v", err)
	}
	_, err := path.Persist(a)
	if !store.IsET1(err) {
		t.Fatalf("duplicate persist error = %v, want ET-1", err)
	}
}

func TestRetrieveAbsentIsET2(t *testing.T) {
	path, _ := newTestPath(t)
	_, err := path.Retrieve(testULID(1))
	if !store.IsET2(err) {
		t.Fatalf("retrieve error = %v, want ET-2", err)
	}
	if store.IsET1(err) {
		t.Errorf("degradation must never be classified ET-1")
	}
}

func TestRetrieveCorruptStoredRecordFailsClosed(t *testing.T) {
	path, provider := newTestPath(t)
	id := testULID(1)
	dir := filepath.Join(provider.Root(), "records", ClassAssertion)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, id+".yaml"), []byte("object: [unclosed\n"), 0o644); err != nil {
		t.Fatalf("write corrupt record: %v", err)
	}

	_, err := path.Retrieve(id)
	if !store.IsET1(err) {
		t.Fatalf("retrieve error = %v, want ET-1", err)
	}
}

func TestSupersedeLifecycle(t *testing.T) {
	path, provider := newTestPath(t)
	prior := withULIDIdentity(fixtureAssertion(t), 1)

	if _, err := path.Persist(prior); err != nil {
		t.Fatalf("persist prior: %v", err)
	}
	priorBytes, err := provider.Retrieve(store.RecordRef{Class: ClassAssertion, ID: prior.Id})
	if err != nil {
		t.Fatalf("retrieve prior bytes: %v", err)
	}

	successor := withULIDIdentity(fixtureAssertion(t), 20)
	successor.Supersedes = []gen.RecordReference{{TargetClass: ClassAssertion, Identifier: prior.Id}}

	ref, err := path.Supersede(prior.Id, successor)
	if err != nil {
		t.Fatalf("supersede: %v", err)
	}
	if ref.ID != successor.Id {
		t.Fatalf("supersede ref = %s, want %s", ref.ID, successor.Id)
	}

	got, err := path.Retrieve(successor.Id)
	if err != nil {
		t.Fatalf("retrieve successor: %v", err)
	}
	if !reflect.DeepEqual(got, successor) {
		t.Fatalf("retrieved successor differs from admitted value")
	}

	// The prior record is immutable: untouched bytes, still retrievable.
	afterBytes, err := provider.Retrieve(store.RecordRef{Class: ClassAssertion, ID: prior.Id})
	if err != nil {
		t.Fatalf("retrieve prior after supersede: %v", err)
	}
	if string(afterBytes) != string(priorBytes) {
		t.Fatalf("prior record was mutated by supersession")
	}
	if present, err := path.Exists(prior.Id); err != nil || !present {
		t.Fatalf("prior record must remain present (err=%v, present=%v)", err, present)
	}
}

func TestSupersedeRequiresExistingPrior(t *testing.T) {
	path, _ := newTestPath(t)
	successor := withULIDIdentity(fixtureAssertion(t), 20)
	successor.Supersedes = []gen.RecordReference{{TargetClass: ClassAssertion, Identifier: testULID(1)}}

	_, err := path.Supersede(testULID(1), successor)
	if !store.IsET2(err) {
		t.Fatalf("supersede error = %v, want ET-2 (prior absent)", err)
	}
}

func TestSupersedeRequiresSupersedesReference(t *testing.T) {
	path, _ := newTestPath(t)
	prior := withULIDIdentity(fixtureAssertion(t), 1)
	if _, err := path.Persist(prior); err != nil {
		t.Fatalf("persist prior: %v", err)
	}

	successor := withULIDIdentity(fixtureAssertion(t), 20)
	successor.Supersedes = nil

	_, err := path.Supersede(prior.Id, successor)
	if !store.IsET1(err) {
		t.Fatalf("supersede error = %v, want ET-1", err)
	}
	var e *store.Error
	if !errors.As(err, &e) || e.Field != "Supersedes" {
		t.Errorf("error field = %v, want Supersedes", err)
	}
}

func TestSupersedeRejectsDuplicateSuccessor(t *testing.T) {
	path, _ := newTestPath(t)
	prior := withULIDIdentity(fixtureAssertion(t), 1)
	if _, err := path.Persist(prior); err != nil {
		t.Fatalf("persist prior: %v", err)
	}
	successor := withULIDIdentity(fixtureAssertion(t), 20)
	successor.Supersedes = []gen.RecordReference{{TargetClass: ClassAssertion, Identifier: prior.Id}}
	if _, err := path.Persist(successor); err != nil {
		t.Fatalf("persist successor: %v", err)
	}

	_, err := path.Supersede(prior.Id, successor)
	if !store.IsET1(err) {
		t.Fatalf("supersede error = %v, want ET-1 (duplicate successor identity)", err)
	}
}

// TestPathRenderingMatchesProviderTypedPath guards the path-layer envelope
// rendering against drift from the WP-05 provider typed path: the same
// assertion value persisted through both surfaces must produce byte-identical
// documents.
func TestPathRenderingMatchesProviderTypedPath(t *testing.T) {
	pathRoot := filepath.Join(t.TempDir(), "path")
	pathProvider, err := fs.Open(pathRoot)
	if err != nil {
		t.Fatalf("open path provider: %v", err)
	}
	path, err := New(pathProvider, 1)
	if err != nil {
		t.Fatalf("new path: %v", err)
	}

	typedRoot := filepath.Join(t.TempDir(), "typed")
	typedProvider, err := fs.Open(typedRoot)
	if err != nil {
		t.Fatalf("open typed provider: %v", err)
	}

	a := withULIDIdentity(fixtureAssertion(t), 1)

	ref, err := path.Persist(a)
	if err != nil {
		t.Fatalf("path persist: %v", err)
	}
	if _, err := typedProvider.PersistAssertion(a, 1); err != nil {
		t.Fatalf("typed persist: %v", err)
	}

	pathBytes, err := pathProvider.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve path bytes: %v", err)
	}
	typedBytes, err := typedProvider.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve typed bytes: %v", err)
	}
	if string(pathBytes) != string(typedBytes) {
		t.Fatalf("path rendering diverged from provider typed rendering")
	}
}

// TestTA05D7MilestoneChain demonstrates the full TA-05 D-7 success chain:
//
//	generated assertion → validation → persistence → retrieval →
//	identity behaviour → update behaviour → contract preservation
func TestTA05D7MilestoneChain(t *testing.T) {
	path, provider := newTestPath(t)

	// Generated assertion, identity-substituted for the path's admission policy.
	assertion := withULIDIdentity(fixtureAssertion(t), 1)

	// Validation → persistence: the provider admission gate enforces contract
	// conformance exclusively (gen.ValidateLatticeDocument).
	ref, err := path.Persist(assertion)
	if err != nil {
		t.Fatalf("persist: %v", err)
	}
	if ref.Class != ClassAssertion || ref.ID != assertion.Id {
		t.Fatalf("ref = %s, want %s/%s", ref, ClassAssertion, assertion.Id)
	}

	// Retrieval: decoded into the generated contract type, byte-identical
	// stored document behind it.
	got, err := path.Retrieve(assertion.Id)
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}
	if !reflect.DeepEqual(got, assertion) {
		t.Fatalf("retrieved assertion differs from admitted value")
	}
	stored, err := provider.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve stored bytes: %v", err)
	}
	if ok, violations := gen.ValidateLatticeDocument(stored); !ok {
		t.Fatalf("stored record failed contract validation: %v", violations)
	}

	// Identity behaviour: a non-ULID identity is refused at admission (ET-1),
	// while retrieval of an absent identity degrades explicitly (ET-2).
	rejected := assertion
	rejected.Id = "asrt-not-a-ulid"
	if _, err := path.Persist(rejected); !store.IsET1(err) {
		t.Fatalf("non-ULID admission error = %v, want ET-1", err)
	}
	if _, err := path.Retrieve(testULID(99)); !store.IsET2(err) {
		t.Fatalf("absent-identity retrieval error = %v, want ET-2", err)
	}

	// Update behaviour: supersession — successor references prior, prior
	// immutable, lineage preserved.
	priorBytes := string(stored)
	successor := withULIDIdentity(fixtureAssertion(t), 20)
	successor.Supersedes = []gen.RecordReference{{TargetClass: ClassAssertion, Identifier: assertion.Id}}
	if _, err := path.Supersede(assertion.Id, successor); err != nil {
		t.Fatalf("supersede: %v", err)
	}
	successorStored, err := provider.Retrieve(store.RecordRef{Class: ClassAssertion, ID: successor.Id})
	if err != nil {
		t.Fatalf("retrieve successor bytes: %v", err)
	}
	if ok, violations := gen.ValidateLatticeDocument(successorStored); !ok {
		t.Fatalf("successor record failed contract validation: %v", violations)
	}
	afterBytes, err := provider.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve prior after update: %v", err)
	}
	if string(afterBytes) != priorBytes {
		t.Fatalf("update mutated the prior record")
	}

	// Contract preservation: every persisted document in the lifecycle
	// validates against the generated contract layer.
	for _, id := range []string{assertion.Id, successor.Id} {
		data, err := provider.Retrieve(store.RecordRef{Class: ClassAssertion, ID: id})
		if err != nil {
			t.Fatalf("retrieve %s: %v", id, err)
		}
		if ok, violations := gen.ValidateLatticeDocument(data); !ok {
			t.Fatalf("record %s failed contract preservation check: %v", id, violations)
		}
	}
}
