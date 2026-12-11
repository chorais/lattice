package dereference

import (
	"errors"
	"os"
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
)

const fixtures = "../../tests/fixtures/generated"

func mustOpen(t *testing.T) *fs.Provider {
	t.Helper()
	st, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	return st
}

func mustPersist(t *testing.T, st *fs.Provider, doc []byte) {
	t.Helper()
	if _, err := st.Persist(doc); err != nil {
		t.Fatalf("persist: %v", err)
	}
}

func readFixture(t *testing.T, file string) []byte {
	t.Helper()
	doc, err := os.ReadFile(fixtures + "/" + file)
	if err != nil {
		t.Fatalf("read fixture %s: %v", file, err)
	}
	return doc
}

// seed seeds a minimal dereference estate: two assertions (Bob/Blue and
// Alice/car) and one relationship between them.
func seed(t *testing.T, bobStatement string) *fs.Provider {
	t.Helper()
	st := mustOpen(t)
	asrt := func(id, statement string) []byte {
		out := strings.Replace(string(readFixture(t, "assertion-positive-full.yaml")), "Id: asrt-positive-001", "Id: "+id, 1)
		out = strings.Replace(out,
			"Statement: The Lattice filesystem provider persists assertions under the Canonical Contract Register envelope.",
			"Statement: "+statement, 1)
		out = strings.Replace(out,
			"  Supersedes:\n    - target_class: FA-ASSERTION\n      identifier: asrt-evidence-000",
			"  Supersedes: []", 1)
		return []byte(out)
	}
	mustPersist(t, st, asrt("asrt-bob-001", bobStatement))
	mustPersist(t, st, asrt("asrt-alice-001", "Alice owns a Blue car."))
	rel := strings.Replace(string(readFixture(t, "fa-relationship-positive-full.yaml")), "Id: fa-relationship-001", "Id: fa-relationship-901", 1)
	rel = strings.Replace(rel, "  Type: type", "  Type: Supports", 1)
	rel = strings.Replace(rel, "  Relationship Acceptance State: Proposed", "  Relationship Acceptance State: Accepted", 1)
	rel = strings.Replace(rel,
		"  Participants:\n    - target_class: FA-ASSERTION\n      identifier: fa-assertion-000\n    - target_class: FA-ASSERTION\n      identifier: fa-assertion-001",
		"  Participants:\n    - target_class: FA-ASSERTION\n      identifier: asrt-bob-001\n    - target_class: FA-ASSERTION\n      identifier: asrt-alice-001", 1)
	mustPersist(t, st, []byte(rel))
	return st
}

func corpusBobAlice() []gen.RecordReference {
	return []gen.RecordReference{
		{TargetClass: ClassAssertion, Identifier: "asrt-bob-001"},
		{TargetClass: ClassAssertion, Identifier: "asrt-alice-001"},
	}
}

func TestResolveProjectsAssertionsAndRelationship(t *testing.T) {
	st := seed(t, "Bob's favourite colour is Blue.")
	ev, err := Resolve(st, corpusBobAlice())
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	m := ev.Manifest
	if len(m.Assertions) != 2 {
		t.Fatalf("assertion blocks = %d, want 2", len(m.Assertions))
	}
	b := m.Assertions[0]
	if b.Statement != "Bob's favourite colour is Blue." {
		t.Fatalf("statement = %q", b.Statement)
	}
	if b.FactStatus == "" || b.CanonicalConfidence == "" || b.Provenance == "" {
		t.Fatalf("unstamped projection: fact status %q confidence %q provenance %q", b.FactStatus, b.CanonicalConfidence, b.Provenance)
	}
	if b.RevisionPin == 0 {
		t.Fatalf("revision pin absent — unstamped content is refused, never defaulted")
	}
	if len(b.ContentDigest) != 64 {
		t.Fatalf("content digest = %q", b.ContentDigest)
	}
	if len(m.Relationships) != 1 {
		t.Fatalf("relationship blocks = %d, want 1", len(m.Relationships))
	}
	rb := m.Relationships[0]
	if rb.Type != "Supports" || rb.RelationshipAcceptanceState != "Accepted" {
		t.Fatalf("relationship block = %+v", rb)
	}
	if !strings.Contains(rb.Direction, "asrt-bob-001") || !strings.Contains(rb.Direction, "->") {
		t.Fatalf("direction not derived from participant order: %q", rb.Direction)
	}
	if len(m.Exclusions) != 0 {
		t.Fatalf("unexpected exclusions: %+v", m.Exclusions)
	}
	if ev.Digest == "" || ev.Digest != m.Digest {
		t.Fatalf("evidence digest not mirrored: %q vs %q", ev.Digest, m.Digest)
	}

	// Determinism: identical estate + identical corpus derive the identical
	// manifest digest (UR-F3).
	ev2, err := Resolve(st, corpusBobAlice())
	if err != nil {
		t.Fatalf("resolve 2: %v", err)
	}
	if ev2.Digest != ev.Digest {
		t.Fatalf("manifest digest not deterministic")
	}
}

func TestResolveExcludesCrossCorpusRelationship(t *testing.T) {
	st := mustOpen(t)
	asrt := strings.Replace(string(readFixture(t, "assertion-positive-full.yaml")), "Id: asrt-positive-001", "Id: asrt-outside-001", 1)
	asrt = strings.Replace(asrt,
		"  Supersedes:\n    - target_class: FA-ASSERTION\n      identifier: asrt-evidence-000",
		"  Supersedes: []", 1)
	mustPersist(t, st, []byte(asrt))
	rel := strings.Replace(string(readFixture(t, "fa-relationship-positive-full.yaml")), "Id: fa-relationship-001", "Id: fa-relationship-902", 1)
	rel = strings.Replace(rel,
		"  Participants:\n    - target_class: FA-ASSERTION\n      identifier: fa-assertion-000\n    - target_class: FA-ASSERTION\n      identifier: fa-assertion-001",
		"  Participants:\n    - target_class: FA-ASSERTION\n      identifier: asrt-outside-001\n    - target_class: FA-ASSERTION\n      identifier: fa-assertion-999", 1)
	mustPersist(t, st, []byte(rel))

	ev, err := Resolve(st, []gen.RecordReference{{TargetClass: ClassAssertion, Identifier: "asrt-outside-001"}})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if len(ev.Manifest.Relationships) != 0 {
		t.Fatalf("cross-corpus relationship projected — widening detected")
	}
	if len(ev.Manifest.Exclusions) != 1 {
		t.Fatalf("exclusions = %d, want 1", len(ev.Manifest.Exclusions))
	}
	if !strings.Contains(ev.Manifest.Exclusions[0].Reason, "participant outside declared corpus") {
		t.Fatalf("exclusion reason = %q", ev.Manifest.Exclusions[0].Reason)
	}
}

func TestResolveRefusesPhantomReference(t *testing.T) {
	st := seed(t, "Bob's favourite colour is Blue.")
	_, err := Resolve(st, append(corpusBobAlice(), gen.RecordReference{TargetClass: ClassAssertion, Identifier: "asrt-phantom"}))
	if !errors.Is(err, ErrPhantomReference) {
		t.Fatalf("phantom reference must refuse typed (NG-1; GAP1 W3 closure), got: %v", err)
	}
}

func TestResolveRefusesVisibilityRestrictedContent(t *testing.T) {
	st := seed(t, "Bob's favourite colour is Blue.")
	// Rebuild the Bob assertion with a non-admitted visibility marker.
	restricted := strings.Replace(string(readFixture(t, "assertion-positive-full.yaml")), "Id: asrt-positive-001", "Id: asrt-bob-002", 1)
	restricted = strings.Replace(restricted, "  Visibility Classification: Standard", "  Visibility Classification: Mesh", 1)
	restricted = strings.Replace(restricted,
		"  Supersedes:\n    - target_class: FA-ASSERTION\n      identifier: asrt-evidence-000",
		"  Supersedes: []", 1)
	mustPersist(t, st, []byte(restricted))
	_, err := Resolve(st, []gen.RecordReference{{TargetClass: ClassAssertion, Identifier: "asrt-bob-002"}})
	if !errors.Is(err, ErrVisibilityRestricted) {
		t.Fatalf("visibility-restricted content must refuse typed (NG-4), got: %v", err)
	}
	if !strings.Contains(err.Error(), "Mesh") {
		t.Fatalf("refusal must name the observed value, got: %v", err)
	}
}

func TestResolveRefusesNonAssertionCorpusTarget(t *testing.T) {
	st := seed(t, "Bob's favourite colour is Blue.")
	_, err := Resolve(st, []gen.RecordReference{{TargetClass: "FA-COLLECTION", Identifier: "fa-collection-001"}})
	if !errors.Is(err, ErrInvalidProjectionChain) {
		t.Fatalf("non-assertion corpus target must refuse typed (DP-3 identity-only), got: %v", err)
	}
}

func TestVerifyRoundTripAndTypedDrift(t *testing.T) {
	st := seed(t, "Bob's favourite colour is Blue.")
	ev, err := Resolve(st, corpusBobAlice())
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	fresh, err := Verify(st, ev)
	if err != nil {
		t.Fatalf("verify round trip: %v", err)
	}
	if fresh.Digest != ev.Digest {
		t.Fatalf("verified digest diverges without cause")

	}
	// Tampered revision pin -> ErrStaleRevisionPin (NG-2).
	tampered := *ev
	tampered.Manifest = &Manifest{}
	*tampered.Manifest = *ev.Manifest
	tampered.Manifest.Assertions = append([]AssertionBlock(nil), ev.Manifest.Assertions...)
	tampered.Manifest.Assertions[0] = ev.Manifest.Assertions[0]
	tampered.Manifest.Assertions[0].RevisionPin = 999999
	if _, err := Verify(st, &tampered); !errors.Is(err, ErrStaleRevisionPin) {
		t.Fatalf("stale pin must refuse typed (NG-2), got: %v", err)
	}
	// Tampered content digest -> ErrContentDrift (NG-3).
	tampered2 := *ev
	tampered2.Manifest = &Manifest{}
	*tampered2.Manifest = *ev.Manifest
	tampered2.Manifest.Assertions = append([]AssertionBlock(nil), ev.Manifest.Assertions...)
	tampered2.Manifest.Assertions[0] = ev.Manifest.Assertions[0]
	tampered2.Manifest.Assertions[0].ContentDigest = "deadbeef"
	if _, err := Verify(st, &tampered2); !errors.Is(err, ErrContentDrift) {
		t.Fatalf("content drift must refuse typed (NG-3), got: %v", err)
	}
	// Tampered manifest digest -> ErrInvalidProjectionChain (NG-5).
	tampered3 := *ev
	tampered3.Manifest = &Manifest{}
	*tampered3.Manifest = *ev.Manifest
	tampered3.Manifest.Digest = "cafebabe"
	if _, err := Verify(st, &tampered3); !errors.Is(err, ErrInvalidProjectionChain) {
		t.Fatalf("chain divergence must refuse typed (NG-5), got: %v", err)
	}
}

func TestVerifyDetectsContentMutationBetweenEstates(t *testing.T) {
	blue := seed(t, "Bob's favourite colour is Blue.")
	red := seed(t, "Bob's favourite colour is Red.")
	evBlue, err := Resolve(blue, corpusBobAlice())
	if err != nil {
		t.Fatalf("resolve blue: %v", err)
	}
	// The FX-B scenario at the dereference layer: the same declared corpus
	// over the mutated estate derives a different manifest digest and
	// different content digests — the mutation is visible before formation.
	evRed, err := Resolve(red, corpusBobAlice())
	if err != nil {
		t.Fatalf("resolve red: %v", err)
	}
	if evBlue.Digest == evRed.Digest {
		t.Fatalf("FX-B dereference indifference: the Blue->Red mutation must derive a different manifest digest")
	}
	if evBlue.Manifest.Assertions[0].Statement == evRed.Manifest.Assertions[0].Statement {
		t.Fatalf("statement content not projected")
	}
	if _, err := Verify(red, evBlue); !errors.Is(err, ErrContentDrift) {
		t.Fatalf("verify across mutated estates must classify content drift, got: %v", err)
	}
}

func TestResolveEmptyCorpus(t *testing.T) {
	st := seed(t, "Bob's favourite colour is Blue.")
	ev, err := Resolve(st, nil)
	if err != nil {
		t.Fatalf("resolve empty: %v", err)
	}
	if len(ev.Manifest.Assertions) != 0 || len(ev.Manifest.Relationships) != 0 || ev.Digest == "" {
		t.Fatalf("empty corpus must resolve to an empty but digest-stamped manifest")
	}
}

func TestResolveRefusesNilProvider(t *testing.T) {
	if _, err := Resolve(nil, corpusBobAlice()); !errors.Is(err, ErrInvalidProjectionChain) {
		t.Fatalf("nil provider must refuse typed, got: %v", err)
	}
	var nilEv *Evidence
	if _, err := Verify(mustOpen(t), nilEv); !errors.Is(err, ErrInvalidProjectionChain) {
		t.Fatalf("nil evidence must refuse typed, got: %v", err)
	}
}

var _ = store.RecordRef{}
