// Provider tests for the WP-05 filesystem provider. They execute the
// generated fixture corpus against the provider (WP-05 A-9/A-10): positive
// fixtures are admitted and round-trip; no negative fixture can be admitted
// (WP-05-AC6..AC14). No hand-authored contract assets are used.
package fs

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// repoRoot resolves the Lattice repository root regardless of test working
// directory.
func repoRoot(t *testing.T) string {
	t.Helper()
	_, thisFile, _, _ := runtime.Caller(0)
	// thisFile: <root>/internal/store/fs/fs_test.go
	return filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(thisFile))))
}

func fixturesDir(t *testing.T) string {
	t.Helper()
	return filepath.Join(repoRoot(t), "tests", "fixtures", "generated")
}

type fixtureIndexEntry struct {
	File         string `yaml:"file"`
	Expected     string `yaml:"expected"`
	ExpectedRule string `yaml:"expected_rule"`
}

func loadFixtureIndex(t *testing.T) []fixtureIndexEntry {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(fixturesDir(t), "index_gen.yaml"))
	if err != nil {
		t.Fatalf("read fixture index: %v", err)
	}
	var entries []fixtureIndexEntry
	if err := yaml.Unmarshal(data, &entries); err != nil {
		t.Fatalf("parse fixture index: %v", err)
	}
	if len(entries) == 0 {
		t.Fatalf("fixture index is empty")
	}
	return entries
}

// registerRevision reads the Canonical Contract Register revision in force —
// the provider never invents a revision (TA-04 D-5 constraint).
func registerRevision(t *testing.T) int {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), "contracts", "register.yaml"))
	if err != nil {
		t.Fatalf("read register: %v", err)
	}
	var reg struct {
		Register struct {
			Revision int `yaml:"revision"`
		} `yaml:"register"`
	}
	if err := yaml.Unmarshal(data, &reg); err != nil {
		t.Fatalf("parse register: %v", err)
	}
	return reg.Register.Revision
}

func newProvider(t *testing.T) *Provider {
	t.Helper()
	root := t.TempDir()
	p, err := Open(root)
	if err != nil {
		t.Fatalf("open provider: %v", err)
	}
	return p
}

// TestCapabilities asserts the honest capability declaration (IA-01 §14).
func TestCapabilities(t *testing.T) {
	p := newProvider(t)
	caps := p.Capabilities()
	if caps.SupportsTransactions || caps.SupportsSnapshots || caps.SupportsReplication ||
		caps.SupportsSharding || caps.SupportsExternalisedStorage ||
		caps.SupportsOptimisticConcurrency {
		t.Fatalf("provider declares capabilities it does not implement: %+v", caps)
	}
}

// TestPersistPositiveFixture covers WP-05-AC3/AC8: the generated positive
// fixture is admitted, the returned reference matches the document identity,
// and the record is present.
func TestPersistPositiveFixture(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(fixturesDir(t), "assertion-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	p := newProvider(t)
	ref, err := p.Persist(data)
	if err != nil {
		t.Fatalf("positive fixture rejected at admission: %v", err)
	}
	if ref.Class != "FA-ASSERTION" || ref.ID == "" {
		t.Fatalf("unexpected reference: %+v", ref)
	}
	exists, err := p.Exists(ref)
	if err != nil || !exists {
		t.Fatalf("persisted record not present: exists=%v err=%v", exists, err)
	}
}

// TestPersistRejectsNegativeFixtures covers WP-05-AC6/AC7/AC9/AC11..AC14: no
// negative fixture can be admitted; every rejection is ET-1 fail closed and
// carries the contracted violation rule.
func TestPersistRejectsNegativeFixtures(t *testing.T) {
	for _, entry := range loadFixtureIndex(t) {
		if entry.Expected != "rejected" {
			continue
		}
		t.Run(entry.File, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(fixturesDir(t), entry.File))
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}
			p := newProvider(t)
			_, err = p.Persist(data)
			if err == nil {
				t.Fatalf("negative fixture admitted; expected ET-1 rejection by rule %s", entry.ExpectedRule)
			}
			if !store.IsET1(err) {
				t.Fatalf("rejection is not ET-1 fail closed: %v", err)
			}
			if rule := store.ViolationRule(err); rule != entry.ExpectedRule {
				t.Fatalf("expected rule %s, got %s (%v)", entry.ExpectedRule, rule, err)
			}
			if entry.ExpectedRule != "E-UNKNOWN-FIELD" && entry.ExpectedRule != "E-ENUM-MEMBERSHIP" &&
				entry.ExpectedRule != "E-REF-TYPING" && entry.ExpectedRule != "E-YAML-PROFILE" {
				t.Logf("note: rule %s exercised", entry.ExpectedRule)
			}
		})
	}
}

// TestPersistRetrieveRoundTrip covers WP-05-AC3/AC4/AC5 and the completion
// statement: a generated assertion is validated, persisted, retrieved,
// revalidated and returned without loss of contract integrity (byte-identical,
// deterministic).
func TestPersistRetrieveRoundTrip(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(fixturesDir(t), "assertion-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	p := newProvider(t)
	ref, err := p.Persist(data)
	if err != nil {
		t.Fatalf("persist: %v", err)
	}
	got, err := p.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}
	if !bytes.Equal(data, got) {
		t.Fatalf("round trip is not byte-identical")
	}
	if ok, violations := gen.ValidateLatticeDocument(got); !ok {
		t.Fatalf("retrieved record failed validation: %v", violations)
	}
}

// TestPersistRetrieveTypedRoundTrip proves the typed path: a generated
// Assertion value rendered by the provider persists, retrieves, revalidates
// and decodes to an equal value (WP-05 D-6 success condition).
func TestPersistRetrieveTypedRoundTrip(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join(fixturesDir(t), "assertion-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var doc struct {
		Revision int           `yaml:"revision"`
		Type     string        `yaml:"type"`
		Object   gen.Assertion `yaml:"object"`
	}
	if err := yaml.Unmarshal(fixture, &doc); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}

	p := newProvider(t)
	ref, err := p.PersistAssertion(doc.Object, registerRevision(t))
	if err != nil {
		t.Fatalf("typed persist: %v", err)
	}
	got, err := p.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}
	if ok, violations := gen.ValidateLatticeDocument(got); !ok {
		t.Fatalf("retrieved typed record failed validation: %v", violations)
	}
	var round struct {
		Object gen.Assertion `yaml:"object"`
	}
	if err := yaml.Unmarshal(got, &round); err != nil {
		t.Fatalf("decode retrieved: %v", err)
	}
	if !reflect.DeepEqual(round.Object, doc.Object) {
		t.Fatalf("typed round trip lost contract integrity:\n got: %+v\nwant: %+v", round.Object, doc.Object)
	}
}

// TestRetrieveMissingIsET2 covers WP-05-AC10: absence is an explicit,
// type-distinguishable degradation — never a success-shaped result.
func TestRetrieveMissingIsET2(t *testing.T) {
	p := newProvider(t)
	ref := store.RecordRef{Class: "FA-ASSERTION", ID: "asrt-does-not-exist"}
	data, err := p.Retrieve(ref)
	if err == nil {
		t.Fatalf("retrieval of absent record returned success with %d bytes", len(data))
	}
	if !store.IsET2(err) {
		t.Fatalf("absence is not classified ET-2: %v", err)
	}
	if data != nil {
		t.Fatalf("degradation returned payload (%d bytes); degradation must not be success-shaped", len(data))
	}
}

// TestPersistDuplicateFails covers the IA-01 §9.3 conflict discipline: an
// existing record is never silently overwritten.
func TestPersistDuplicateFails(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(fixturesDir(t), "assertion-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	p := newProvider(t)
	if _, err := p.Persist(data); err != nil {
		t.Fatalf("first persist: %v", err)
	}
	_, err = p.Persist(data)
	if err == nil {
		t.Fatalf("duplicate persist admitted")
	}
	if !store.IsET1(err) {
		t.Fatalf("duplicate rejection is not ET-1: %v", err)
	}
}

// TestRetrieveCorruptRecordFailsClosed covers WP-05-AC5/AC9: a stored record
// that no longer validates is never returned.
func TestRetrieveCorruptRecordFailsClosed(t *testing.T) {
	p := newProvider(t)
	corrupt := filepath.Join(p.Root(), "records", "FA-ASSERTION", "asrt-corrupt-000.yaml")
	if err := os.MkdirAll(filepath.Dir(corrupt), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(corrupt, []byte("revision: 1\ntype: FA-ASSERTION\nobject:\n  Id: asrt-corrupt-000\n  NotAField: oops\n"), 0o644); err != nil {
		t.Fatalf("write corrupt record: %v", err)
	}
	data, err := p.Retrieve(store.RecordRef{Class: "FA-ASSERTION", ID: "asrt-corrupt-000"})
	if err == nil {
		t.Fatalf("corrupt record returned as success (%d bytes)", len(data))
	}
	if !store.IsET1(err) {
		t.Fatalf("corrupt record retrieval is not ET-1 fail closed: %v", err)
	}
	if rule := store.ViolationRule(err); rule != "E-UNKNOWN-FIELD" {
		t.Fatalf("expected E-UNKNOWN-FIELD, got %s (%v)", rule, err)
	}
}

// TestUnsafeReferenceRejected covers the path-safety guard on the
// class/id-to-path mapping.
func TestUnsafeReferenceRejected(t *testing.T) {
	p := newProvider(t)
	for _, ref := range []store.RecordRef{
		{Class: "FA-ASSERTION", ID: "../escape"},
		{Class: "", ID: "x"},
		{Class: "FA-ASSERTION", ID: ".hidden"},
	} {
		if _, err := p.Retrieve(ref); !store.IsET1(err) {
			t.Fatalf("unsafe reference %q not ET-1 rejected: %v", ref, err)
		}
	}
}
