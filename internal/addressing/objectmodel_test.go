// Object-model tests (BL-A-9, F14-2B-D1/D2/D5; AC-21..AC-26): the registry
// mapping matrix is derived mechanically from register authority, the routed
// overlay is a complete closed register, and object lookup discloses active
// tips only with deterministic canonical ordering.
package addressing

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	latticecontracts "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/repository"
)

// TestObjectModelMatrix verifies the matrix against register authority:
// class coverage is exact, family counts match the declared REG-17 scopes,
// every row is complete (AC-21/AC-22), and the derivation is sorted and
// stable.
func TestObjectModelMatrix(t *testing.T) {
	model := ObjectModel()

	declared := latticecontracts.ContractClassIDs()
	if len(model) != len(declared) {
		t.Fatalf("model rows = %d, declared classes = %d", len(model), len(declared))
	}
	got := make([]string, len(model))
	for i, row := range model {
		got[i] = row.Class
	}
	want := append([]string(nil), declared...)
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("class coverage mismatch: model=%v want=%v", got, want)
	}

	familyCounts := map[string]int{}
	for _, row := range model {
		if row.Class == "" || row.Scheme == "" || row.Family == "" {
			t.Fatalf("incomplete mapping row: %+v", row)
		}
		if row.AddressPattern != row.Scheme+"://<id>" {
			t.Fatalf("class %s: address pattern %q, want %q", row.Class, row.AddressPattern, row.Scheme+"://<id>")
		}
		if row.Scheme != SchemeForClass(row.Class) {
			t.Fatalf("class %s: scheme %q, want %q", row.Class, row.Scheme, SchemeForClass(row.Class))
		}
		if row.ResolutionMechanism != ResolutionMechanism {
			t.Fatalf("class %s: resolution mechanism disclosure drifted", row.Class)
		}
		if row.VerificationMechanism != VerificationMechanism {
			t.Fatalf("class %s: verification mechanism disclosure drifted", row.Class)
		}
		if row.Note == "" {
			t.Fatalf("class %s: overlay note absent", row.Class)
		}
		familyCounts[row.Family]++
	}

	// REG-17 mechanical scopes: FA- 8, FB- 10, FC- 9, FABRIC- 2, FD- 6;
	// the remaining 13 ECOS-/FE-/FF- classes are REG-18 unscoped.
	wantCounts := map[string]int{
		"AUTHORITY":    8,
		"IDENTITY":     11,
		"TOPOLOGY":     9,
		"CAPABILITY":   2,
		"ROUTING":      6,
		UnscopedFamily: 13,
	}
	if !reflect.DeepEqual(familyCounts, wantCounts) {
		t.Fatalf("family counts = %v, want %v", familyCounts, wantCounts)
	}

	// Sorted, stable: rows ascend by class id.
	for i := 1; i < len(model); i++ {
		if model[i-1].Class >= model[i].Class {
			t.Fatalf("matrix not sorted at %d: %s >= %s", i, model[i-1].Class, model[i].Class)
		}
	}

	// Overlay disclosure spot-checks.
	for _, row := range model {
		if strings.HasPrefix(row.Class, "FA-") && !strings.Contains(row.Note, "AUTHORITY") {
			t.Fatalf("class %s: FA note missing AUTHORITY disclosure: %s", row.Class, row.Note)
		}
		if row.Class == "FB-GOVERNANCE-RECORDS" && !strings.Contains(row.Note, "FB-GOVERNANCE-RECORDS") {
			t.Fatalf("governance note missing class disclosure: %s", row.Note)
		}
		if row.Family == UnscopedFamily && !strings.Contains(row.Note, "REG-18 unscoped") {
			t.Fatalf("class %s: unscoped note missing REG-18 disclosure: %s", row.Class, row.Note)
		}
	}
}

// TestRoutedOverlayRegister verifies the routed overlay is a closed
// register: every conceptual object the addendum raises and the register
// does not declare is routed with an explicit direction, and nothing here
// is implemented as a record.
func TestRoutedOverlayRegister(t *testing.T) {
	overlay := RoutedOverlay()
	want := map[string]string{
		"KNOWLEDGE registry family (new)": "not implemented",
		"Governance objects (ADR, Commission, Review, Resolution, Directive, Mandate, Charter, Workstream, Gate)": "partially mapped",
		"Memory":                 "unroutable",
		"Recorded Artefact":      "universal",
		"Evidence Record":        "mapped",
		"Observation":            "mapped",
		"Finding":                "mapped",
		"Disposition / Decision": "mapped",
		"Sub-Lattice":            "locator-plane only",
	}
	if len(overlay) != len(want) {
		t.Fatalf("overlay size = %d, want %d", len(overlay), len(want))
	}
	for _, item := range overlay {
		status, ok := want[item.Object]
		if !ok {
			t.Fatalf("unexpected routed object %q", item.Object)
		}
		if item.Status != status {
			t.Fatalf("object %q: status %q, want %q", item.Object, item.Status, status)
		}
		if item.Direction == "" || item.Addendum == "" {
			t.Fatalf("object %q: routed item incomplete: %+v", item.Object, item)
		}
	}
}

// TestLookupAddresses verifies object lookup (AC-24): canonical addresses,
// deterministic ordering, active-tip-only disclosure, retired-chain
// exclusion, and honest refusals for undeclared classes.
func TestLookupAddresses(t *testing.T) {
	_, res := seededResolver(t)

	all, err := res.LookupAddresses("", "")
	if err != nil {
		t.Fatalf("lookup all: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("listed %d records, want 2 active tips", len(all))
	}
	for _, rec := range all {
		if rec.Address != fmt.Sprintf("assertion://%s", rec.Ref.ID) {
			t.Fatalf("non-canonical address %q", rec.Address)
		}
		if rec.State != repository.ChainActive {
			t.Fatalf("listed record %s in state %s", rec.Address, rec.State)
		}
		if rec.Family != "AUTHORITY" || rec.Scheme != "assertion" {
			t.Fatalf("record %s mapping = %s/%s", rec.Address, rec.Family, rec.Scheme)
		}
	}
	if !(all[0].Ref.ID < all[1].Ref.ID) {
		t.Fatalf("lookup ordering not deterministic: %s >= %s", all[0].Ref.ID, all[1].Ref.ID)
	}
	again, err := res.LookupAddresses("", "")
	if err != nil || !reflect.DeepEqual(all, again) {
		t.Fatal("lookup must be deterministic across calls")
	}

	// Retired chains are located by resolution but never listed as
	// addressable records.
	retiredSt := newAddressingStore(t)
	persistDoc(t, retiredSt, readDoc(t, repositoryDir, "rep-doc-asrt-rep-base-002.yaml"))
	persistDoc(t, retiredSt, readDoc(t, repositoryDir, "rep-doc-asrt-rep-tomb-002.yaml"))
	retiredRes, err := NewResolver(retiredSt)
	if err != nil {
		t.Fatalf("new resolver: %v", err)
	}
	retiredList, err := retiredRes.LookupAddresses("FA-ASSERTION", "")
	if err != nil {
		t.Fatalf("lookup retired estate: %v", err)
	}
	if len(retiredList) != 0 {
		t.Fatalf("retired chains must not be listed; got %d", len(retiredList))
	}

	// Class and scheme filters narrow; undeclared classes are refused
	// honestly (IR-1), never fabricated as empty results.
	filtered, err := res.LookupAddresses("FA-ASSERTION", "assertion")
	if err != nil || len(filtered) != 2 {
		t.Fatalf("filtered lookup = %d records, err %v, want 2", len(filtered), err)
	}
	unknownScheme, err := res.LookupAddresses("", "nonesuch")
	if err != nil || len(unknownScheme) != 0 {
		t.Fatalf("unknown scheme filter must yield empty set, not an error; got %d, err %v", len(unknownScheme), err)
	}
	if _, err := res.LookupAddresses("FA-NONESUCH", ""); err == nil {
		t.Fatal("undeclared class must be refused")
	}
}
