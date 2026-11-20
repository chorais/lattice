// Unit tests for the Read-Only Enumeration Contract support layer
// (ECOS-F:6:1 T-1/T-2/T-3): canonical ordering comparator determinism,
// class admission negative paths, and the capability-declared degradation
// gate. Provider-specific and cross-provider enumeration surfaces are
// exercised in the provider packages and the harness/restart test estates.
package store

import (
	"reflect"
	"testing"
)

// T-2 — the canonical enumeration comparator orders byte-wise lexicographic
// by Class then ID, including the boundary cases that distinguish byte-wise
// ordering from natural or case-insensitive ordering.
func TestLessRecordRefCanonicalOrder(t *testing.T) {
	// Byte-wise: digits sort before uppercase, uppercase before lowercase;
	// prefix ordering makes "ID-10" precede "ID-9".
	refs := []RecordRef{
		{Class: "FA-ASSERTION", ID: "zeta"},
		{Class: "FA-ASSERTION", ID: "9"},
		{Class: "FA-ASSERTION", ID: "10"},
		{Class: "FA-ASSERTION", ID: "Alpha"},
		{Class: "FA-ASSERTION", ID: "alpha"},
		{Class: "FA-COLLECTION", ID: "anything"},
	}
	SortRecordRefs(refs)
	want := []RecordRef{
		{Class: "FA-ASSERTION", ID: "10"},
		{Class: "FA-ASSERTION", ID: "9"},
		{Class: "FA-ASSERTION", ID: "Alpha"},
		{Class: "FA-ASSERTION", ID: "alpha"},
		{Class: "FA-ASSERTION", ID: "zeta"},
		{Class: "FA-COLLECTION", ID: "anything"},
	}
	if !reflect.DeepEqual(refs, want) {
		t.Fatalf("canonical order mismatch:\n got %v\nwant %v", refs, want)
	}
}

// T-2 — sorting is deterministic: any permutation of the same population
// yields the identical outcome.
func TestSortRecordRefsDeterministic(t *testing.T) {
	base := []RecordRef{
		{Class: "B", ID: "2"}, {Class: "A", ID: "10"}, {Class: "A", ID: "2"},
		{Class: "A", ID: "1"}, {Class: "B", ID: "1"},
	}
	first := append([]RecordRef(nil), base...)
	SortRecordRefs(first)
	for _, perm := range [][]RecordRef{
		{base[3], base[1], base[4], base[0], base[2]},
		{base[4], base[3], base[2], base[1], base[0]},
		{base[2], base[0], base[1], base[3], base[4]},
	} {
		got := append([]RecordRef(nil), perm...)
		SortRecordRefs(got)
		if !reflect.DeepEqual(got, first) {
			t.Fatalf("ordering not deterministic: %v vs %v", got, first)
		}
	}
}

// T-3 — negative enumeration admission: malformed classes are ET-1 fail
// closed, never success-shaped.
func TestValidateEnumerationClassNegative(t *testing.T) {
	cases := []string{
		"",
		"../escape",
		"a/b",
		`a\b`,
		"..",
		".hidden",
	}
	for _, class := range cases {
		err := ValidateEnumerationClass(class)
		if err == nil {
			t.Fatalf("class %q admitted; expected ET-1 fail closed", class)
		}
		if !IsET1(err) {
			t.Fatalf("class %q rejection is not ET-1: %v", class, err)
		}
	}
	// Well-formed classes are admitted.
	for _, class := range []string{"FA-ASSERTION", "FA-RELATIONSHIP-AGGREGATE", "X"} {
		if err := ValidateEnumerationClass(class); err != nil {
			t.Fatalf("well-formed class %q rejected: %v", class, err)
		}
	}
}

// T-3 — the capability-declared posture: a provider that has not declared
// enumeration support degrades explicitly (ET-2), never success-shaped.
func TestCheckEnumerationCapabilityET2(t *testing.T) {
	err := CheckEnumerationCapability(Capabilities{})
	if err == nil {
		t.Fatal("undeclared enumeration capability admitted; expected ET-2")
	}
	if !IsET2(err) {
		t.Fatalf("undeclared-capability rejection is not ET-2: %v", err)
	}
	if err := CheckEnumerationCapability(Capabilities{SupportsEnumeration: true}); err != nil {
		t.Fatalf("declared enumeration capability rejected: %v", err)
	}
}
