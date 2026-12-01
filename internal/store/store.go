// Package store defines the Lattice persistence provider pattern (IA-01 §14)
// and the provider error classification consistent with WP-02 §5 and
// ACA-10 D-4/D-5/D-6:
//
//	ET-1 — structural non-conformance: fail closed, never admitted.
//	ET-2 — degradation: explicitly identifiable, never success-shaped.
//
// The package is contract-agnostic: it knows the WP-04 interchange envelope
// ({revision, type, object}) and the IR-1 identity convention, but no
// specific record class. Class semantics live exclusively in the generated
// contract layer (internal/contract/gen), which is the only validation
// authority (ADR-0140 D-5 layer allocation).
package store

import (
	"fmt"
	"strings"
)

// ErrorClass is the WP-02 §5 error taxonomy class.
type ErrorClass string

const (
	// ClassET1 marks structural non-conformance. Fail closed (ACA-10 D-4
	// protection disciplines): the operation did not happen and nothing
	// invalid was admitted or returned.
	ClassET1Structural ErrorClass = "ET-1"

	// ClassET2 marks an explicit degradation outcome (record absent, deferred
	// availability). Type-distinguishable (ACA-10 D-5): never returned as a
	// success-shaped result.
	ClassET2Degradation ErrorClass = "ET-2"
)

// Error is the classified provider error surface.
type Error struct {
	Class  ErrorClass
	Op     string // provider operation, e.g. "persist", "retrieve"
	Rule   string // contract violation rule (E-*) for ET-1 validation failures
	Field  string // contract field the violation concerns, if any
	Detail string
	Err    error
}

func (e *Error) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s", e.Class, e.Op)
	if e.Rule != "" {
		fmt.Fprintf(&b, " [%s]", e.Rule)
	}
	if e.Field != "" {
		fmt.Fprintf(&b, " (%s)", e.Field)
	}
	fmt.Fprintf(&b, ": %s", e.Detail)
	if e.Err != nil {
		fmt.Fprintf(&b, ": %v", e.Err)
	}
	return b.String()
}

func (e *Error) Unwrap() error { return e.Err }

// ET1 constructs a fail-closed structural error.
func ET1(op, rule, field, detail string) *Error {
	return &Error{Class: ClassET1Structural, Op: op, Rule: rule, Field: field, Detail: detail}
}

// ET2 constructs an explicit degradation error.
func ET2(op, detail string) *Error {
	return &Error{Class: ClassET2Degradation, Op: op, Detail: detail}
}

// IsET1 reports whether err is a fail-closed structural error.
func IsET1(err error) bool {
	var e *Error
	if asError(err, &e) {
		return e.Class == ClassET1Structural
	}
	return false
}

// IsET2 reports whether err is an explicit degradation outcome.
func IsET2(err error) bool {
	var e *Error
	if asError(err, &e) {
		return e.Class == ClassET2Degradation
	}
	return false
}

func asError(err error, target **Error) bool {
	for err != nil {
		if e, ok := err.(*Error); ok {
			*target = e
			return true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}

// ViolationRule extracts the E-* rule from an ET-1 error, if present.
func ViolationRule(err error) string {
	var e *Error
	if asError(err, &e) {
		return e.Rule
	}
	return ""
}

// Capabilities is the backend capability declaration (IA-01 §14). Every
// provider shall expose its supported capabilities; absent capabilities are
// declared false, never implied.
type Capabilities struct {
	SupportsTransactions          bool
	SupportsSnapshots             bool
	SupportsBackup                bool
	SupportsRestore               bool
	SupportsReplication           bool
	SupportsExternalisedStorage   bool
	SupportsSharding              bool
	SupportsCompression           bool
	SupportsEncryption            bool
	SupportsOptimisticConcurrency bool
	// SupportsEnumeration declares the read-only enumeration capability
	// (Scoped Read-Path Enumeration, ECOS-F:6, implemented ECOS-F:6:1):
	// ordered listing of persisted record references per contract class.
	// Declared, never implied (IA-01 §14 capability posture).
	SupportsEnumeration bool
	// SupportsGeneralEnumeration declares the class-agnostic listing posture
	// (General Enumeration, ECOS-F:11 D-3 GE-11): the store's certified
	// per-class enumeration surface imposes no class-set barrier, so an
	// all-classes listing composes over it with identical outcomes on every
	// provider. Declared, never implied; the F:6 per-class capability is
	// preserved and extended, never replaced (SSI-1 additive posture).
	SupportsGeneralEnumeration bool
	// SupportsRepositoryIndex declares index support (ECOS-F:11 D-1 IDX-9).
	// Providers declare false: no provider maintains a derived index on the
	// raw certified surface. Index support is realised by the additive
	// repository layer (internal/repository), which re-declares the composed
	// posture. Absence on the raw surface is an explicit declaration —
	// consumers degrade ET-2, never success-shaped (IA-01 §14).
	SupportsRepositoryIndex bool
	// SupportsRegistryMode declares registry-mode conformance posture
	// (ECOS-F:11 D-2 RM-4). Providers declare false: raw admission performs
	// no register-revision gating. Registry Mode is realised and re-declared
	// by the additive repository layer (internal/repository), whose gates
	// run before (and in addition to) generated-validator conformance.
	SupportsRegistryMode bool
}

// RecordRef identifies a persisted record by contract class and record
// identity (IR-1). Identity is independent of storage location (IA-01 §2.1).
type RecordRef struct {
	Class string
	ID    string
}

func (r RecordRef) String() string { return r.Class + "/" + r.ID }

// Store is the provider contract surface (IA-01 §14.1 capability model;
// IA-01 §10.1 atomic record operations). Documents are the WP-04 contract
// interchange documents; the provider never reinterprets contract semantics.
type Store interface {
	// Capabilities declares the backend's supported capabilities.
	Capabilities() Capabilities
	// Persist validates the document against the generated contract layer
	// and, only if conformant, atomically persists it. Non-conformance is
	// ET-1 fail closed.
	Persist(document []byte) (RecordRef, error)
	// Retrieve returns the persisted document bytes. Absence is ET-2
	// (explicit degradation). A stored document that no longer validates is
	// ET-1: invalid records are never returned.
	Retrieve(ref RecordRef) ([]byte, error)
	// Exists reports whether the record is present. Errors are operational.
	Exists(ref RecordRef) (bool, error)
	// Enumerate lists the persisted record references of one contract class
	// in the canonical enumeration order (ascending byte-wise lexicographic
	// by record reference; LessRecordRef). Read-only: it writes nothing,
	// indexes nothing and paginates nothing (ECOS-F:6 Scoped Read-Path
	// Enumeration). A class with no persisted records yields an empty set —
	// a legitimate, deterministic outcome, distinct from an undeclared
	// capability, which is an explicit ET-2 degradation (never success-
	// shaped). Enumeration is a presence listing (resolution concern, not a
	// conformance concern, matching Exists): stored documents are not
	// revalidated by enumeration; retrieval revalidation still governs
	// document access.
	Enumerate(class string) ([]RecordRef, error)
}
