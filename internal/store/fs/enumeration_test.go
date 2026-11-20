// Direct enumeration tests for the filesystem provider (ECOS-F:6:1 T-5,
// DI4-B/DI4-C): the Read-Only Enumeration Contract surface exercised
// directly against the provider — canonical ordering, empty-class and
// negative/dark admission paths, restart stability.
package fs

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/store"
)

// fixtureDoc loads a generated fixture document.
func fixtureDoc(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(fixturesDir(t), name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

// persistPositive persists one positive fixture and returns its reference.
func persistPositiveEnum(t *testing.T, p *Provider, file string) store.RecordRef {
	t.Helper()
	doc := fixtureDoc(t, file)
	ref, err := p.Persist(doc)
	if err != nil {
		t.Fatalf("persist %s: %v", file, err)
	}
	return ref
}

// T-5 — enumerate returns exactly the persisted references of the class, in
// canonical order; classes with no records enumerate empty.
func TestEnumerateDirect(t *testing.T) {
	p := newProvider(t)

	assertion := persistPositiveEnum(t, p, "assertion-positive-full.yaml")
	collection := persistPositiveEnum(t, p, "fa-collection-positive-full.yaml")
	perspective := persistPositiveEnum(t, p, "fa-perspective-positive-full.yaml")

	got, err := p.Enumerate("FA-ASSERTION")
	if err != nil {
		t.Fatalf("enumerate FA-ASSERTION: %v", err)
	}
	if !reflect.DeepEqual(got, []store.RecordRef{assertion}) {
		t.Fatalf("FA-ASSERTION enumeration mismatch: got %v want %v", got, []store.RecordRef{assertion})
	}

	got, err = p.Enumerate("FA-COLLECTION")
	if err != nil {
		t.Fatalf("enumerate FA-COLLECTION: %v", err)
	}
	if !reflect.DeepEqual(got, []store.RecordRef{collection}) {
		t.Fatalf("FA-COLLECTION enumeration mismatch: got %v want %v", got, []store.RecordRef{collection})
	}

	got, err = p.Enumerate("FA-PERSPECTIVE")
	if err != nil {
		t.Fatalf("enumerate FA-PERSPECTIVE: %v", err)
	}
	if !reflect.DeepEqual(got, []store.RecordRef{perspective}) {
		t.Fatalf("FA-PERSPECTIVE enumeration mismatch: got %v want %v", got, []store.RecordRef{perspective})
	}

	// A class with no persisted records enumerates to an empty, non-nil set.
	got, err = p.Enumerate("FA-LENS")
	if err != nil {
		t.Fatalf("enumerate empty class: %v", err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("empty class enumeration not an empty set: %v", got)
	}
}

// T-2/T-5 — enumeration is canonically ordered byte-wise, including digit
// and case boundaries.
func TestEnumerateCanonicalOrderBoundaries(t *testing.T) {
	p := newProvider(t)

	base := fixtureDoc(t, "fa-perspective-positive-full.yaml")
	rewriteID := func(doc []byte, newID string) []byte {
		line := "  Id: fa-perspective-001\n"
		replacement := "  Id: " + newID + "\n"
		if strings.Count(string(doc), line) != 1 {
			t.Fatalf("identity line %q not found exactly once", line)
		}
		return bytes.Replace(doc, []byte(line), []byte(replacement), 1)
	}

	// Note: no case-twin pairs (B/b) — the filesystem storage location may be
	// case-insensitive (macOS APFS), where such identities legitimately
	// collide as ET-1 duplicates. Ordering boundaries remain fully exercised
	// (digits < uppercase < lowercase, byte-wise).
	want := []string{"10", "9", "Q", "a", "b", "z"}
	// Persist in non-canonical order to prove sorting, not insertion order.
	for _, id := range []string{"z", "a", "9", "Q", "b", "10"} {
		doc := rewriteID(base, id)
		if _, err := p.Persist(doc); err != nil {
			t.Fatalf("persist boundary id %s: %v", id, err)
		}
	}

	got, err := p.Enumerate("FA-PERSPECTIVE")
	if err != nil {
		t.Fatalf("enumerate boundary population: %v", err)
	}
	gotIDs := make([]string, 0, len(got))
	for _, r := range got {
		gotIDs = append(gotIDs, r.ID)
	}
	if !reflect.DeepEqual(gotIDs, want) {
		t.Fatalf("boundary ordering mismatch: got %v want %v", gotIDs, want)
	}
}

// T-3 — negative enumeration admission (DI4-C): malformed classes fail
// closed ET-1.
func TestEnumerateNegativeClassAdmission(t *testing.T) {
	p := newProvider(t)
	for _, class := range []string{"", "../escape", "a/b", `a\b`, "..", ".hidden"} {
		refs, err := p.Enumerate(class)
		if err == nil {
			t.Fatalf("class %q enumerated: %v; expected ET-1 fail closed", class, refs)
		}
		if !store.IsET1(err) {
			t.Fatalf("class %q rejection is not ET-1: %v", class, err)
		}
	}
}

// T-3 dark (DI4-C) — foreign entries inside a class directory are structural
// anomalies: fail closed ET-1, never silently skipped. Provider-owned temp
// files (dot-prefixed atomic-write residue) are not records and do not
// disturb the listing.
func TestEnumerateDarkForeignDirectoryContent(t *testing.T) {
	p := newProvider(t)
	persistPositiveEnum(t, p, "assertion-positive-full.yaml")
	classDir := filepath.Join(p.Root(), "records", "FA-ASSERTION")

	// With clean content the listing is exact.
	refs, err := p.Enumerate("FA-ASSERTION")
	if err != nil || len(refs) != 1 {
		t.Fatalf("clean enumeration: %v %v", refs, err)
	}

	// A provider temp file is ignored.
	if err := os.WriteFile(filepath.Join(classDir, ".wp05-x.tmp"), []byte("junk"), 0o644); err != nil {
		t.Fatal(err)
	}
	refs, err = p.Enumerate("FA-ASSERTION")
	if err != nil || len(refs) != 1 {
		t.Fatalf("temp file disturbed enumeration: %v %v", refs, err)
	}

	// A stray non-record file fails closed.
	if err := os.WriteFile(filepath.Join(classDir, "stray.txt"), []byte("junk"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Enumerate("FA-ASSERTION"); !store.IsET1(err) {
		t.Fatalf("stray file not ET-1 fail closed: %v", err)
	}
	if err := os.Remove(filepath.Join(classDir, "stray.txt")); err != nil {
		t.Fatal(err)
	}

	// A directory inside the class directory fails closed.
	if err := os.Mkdir(filepath.Join(classDir, "nested.yaml"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Enumerate("FA-ASSERTION"); !store.IsET1(err) {
		t.Fatalf("nested directory not ET-1 fail closed: %v", err)
	}
}

// T-12 — enumeration survives restart: close the provider, reopen the same
// storage, enumerate again — identical canonical outcome (close/reopen
// analogue; the certified fresh-process chain executes through the restart
// validation machinery).
func TestEnumerateRestartStability(t *testing.T) {
	root := t.TempDir()
	p, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	persistPositiveEnum(t, p, "assertion-positive-full.yaml")
	persistPositiveEnum(t, p, "fa-collection-positive-full.yaml")
	before, err := p.Enumerate("FA-ASSERTION")
	if err != nil {
		t.Fatal(err)
	}

	// Reopen the same storage fresh.
	p2, err := Open(root)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	after, err := p2.Enumerate("FA-ASSERTION")
	if err != nil {
		t.Fatalf("enumerate after restart: %v", err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("enumeration not restart-stable: %v vs %v", before, after)
	}
}

// T-5 — enumeration is read-only: no capability other than the declared
// listing is exercised, and repeated enumeration is byte-for-byte stable.
func TestEnumerateRepeatedDeterminism(t *testing.T) {
	p := newProvider(t)
	persistPositiveEnum(t, p, "fa-collection-positive-full.yaml")
	persistPositiveEnum(t, p, "fa-engram-positive-full.yaml")
	first, err := p.Enumerate("FA-ENGRAM")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		got, err := p.Enumerate("FA-ENGRAM")
		if err != nil {
			t.Fatalf("repeat %d: %v", i, err)
		}
		if !reflect.DeepEqual(got, first) {
			t.Fatalf("repeat %d diverged: %v vs %v", i, got, first)
		}
	}
}
