// Enumeration support: the authoritative Read-Only Enumeration Contract
// (Scoped Read-Path Enumeration, ECOS-F:6 — adopted at charter approval,
// implemented under the ECOS-F:6:1 commission).
//
// The contract is strictly additive and read-only: it lists persisted record
// references; it never indexes (OP-4 excluded), never mutates, updates or
// deletes (OP-1/OP-2 excluded), and never paginates (OP-5 excluded). The
// only permitted write path in the store layer remains validated Persist.
//
// Ordering doctrine: enumeration yields record references in ascending
// byte-wise lexicographic order by record reference (Class, then ID) — the
// canonical enumeration order. Every provider applies the same shared
// comparator (LessRecordRef), so enumeration outcomes are identical across
// providers for identical stored populations. The store's enumeration order
// is a deterministic evaluation input only; canonical result ordering for
// query evaluation (IA-04 §13 SORT) remains a query-evaluation
// responsibility and never a store index (no index structures are created
// or consulted).
package store

import "sort"

// LessRecordRef is the canonical enumeration comparator: ascending
// byte-wise lexicographic by Class, then by ID. It is shared by every
// provider so cross-provider enumeration outcomes are byte-for-byte
// comparable (ECOS-F:6:1 AC-19).
func LessRecordRef(a, b RecordRef) bool {
	if a.Class != b.Class {
		return a.Class < b.Class
	}
	return a.ID < b.ID
}

// SortRecordRefs orders refs in place into the canonical enumeration order.
func SortRecordRefs(refs []RecordRef) {
	sort.Slice(refs, func(i, j int) bool { return LessRecordRef(refs[i], refs[j]) })
}

// ValidateEnumerationClass guards the enumeration class argument with the
// same component admission rules the providers apply to record references:
// empty components or shapes that cannot be storage keys are structural
// failures (ET-1).
func ValidateEnumerationClass(class string) error {
	if class == "" {
		return ET1("enumerate", "", "class", "enumeration class must not be empty")
	}
	if ContainsUnsafeComponent(class) {
		return ET1("enumerate", "", "class", "enumeration class contains an unsafe component: "+class)
	}
	return nil
}

// ContainsUnsafeComponent reports whether s is empty or carries a component
// shape that cannot be a storage key (path separators, parent references,
// dot-prefixed entries). The providers apply the identical rule to record
// reference components.
func ContainsUnsafeComponent(s string) bool {
	if s == "" {
		return true
	}
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '/', '\\':
			return true
		}
	}
	return s == ".." || s[0] == '.'
}

// CheckEnumerationCapability enforces the capability-declared posture of the
// enumeration contract (IA-01 §14): enumeration support is declared, never
// implied. A provider that has not declared SupportsEnumeration degrades
// explicitly (ET-2) — never success-shaped.
func CheckEnumerationCapability(c Capabilities) error {
	if !c.SupportsEnumeration {
		return ET2("enumerate", "enumeration capability not declared by provider")
	}
	return nil
}
