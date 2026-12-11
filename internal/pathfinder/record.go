package pathfinder

import (
	"fmt"

	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// envelope is the WP-04 record interchange envelope of every persisted
// contract document: revision, type, object.
type envelope[T any] struct {
	Revision int    `yaml:"revision"`
	Type     string `yaml:"type"`
	Object   T      `yaml:"object"`
}

// decodeRecord decodes a persisted contract document into its generated
// contract object. Conformance itself is decided exclusively by the
// generated contract layer (ADR-0140 D-5 layer allocation) — retrieval
// revalidation already governs document access; the decode here reads field
// content for Pathfinder determination only.
func decodeRecord[T any](doc []byte) (T, error) {
	var e envelope[T]
	if err := yaml.Unmarshal(doc, &e); err != nil {
		var zero T
		return zero, fmt.Errorf("pathfinder: record decode: %w", err)
	}
	return e.Object, nil
}

// retrieveHeldDoc retrieves one record and evaluates the B-7 access posture
// at access. A visibility denial is a governance refusal (PF-E108): the
// record exists but is not visible at access — fail closed, denial counted
// content-free by the session. An uncharted record — the runtime declares no
// chartered ACCESS surface for its class — is consumed under its own
// governance instruments and disclosed by the calling surface, never
// silently promoted to held nor refused as denied.
func retrieveHeldDoc(st store.Store, vis *VisibilitySession, ref store.RecordRef) ([]byte, error) {
	doc, err := st.Retrieve(ref)
	if err != nil {
		if store.IsET2(err) {
			return nil, newError("retrieve", CodeUnknownRecord,
				fmt.Sprintf("record %s does not resolve in the estate", ref.String()))
		}
		return nil, fmt.Errorf("pathfinder: retrieve %s: %w", ref.String(), err)
	}
	if err := vis.Observe(doc); err != nil {
		return nil, fmt.Errorf("pathfinder: corpus view build for %s: %w", ref.String(), err)
	}
	posture, err := vis.EvaluatePosture(ref, doc)
	if err != nil {
		return nil, err
	}
	if posture == postureDenied {
		return nil, newError("retrieve", CodeGovernanceRefusal,
			fmt.Sprintf("record %s is not visible at access (B-7 denied; counted content-free, never content-identified)", ref.String()))
	}
	return doc, nil
}

// retrieveVisible retrieves one record, evaluates B-7 at access, and decodes
// the object.
func retrieveVisible[T any](st store.Store, vis *VisibilitySession, ref store.RecordRef) (T, error) {
	doc, err := retrieveHeldDoc(st, vis, ref)
	if err != nil {
		var zero T
		return zero, err
	}
	return decodeRecord[T](doc)
}

// enumerationScope is the realised discovery scope of record — the same
// scope the DM-1 chain verification and the operator discover surface
// declare (BL-X-6).
var enumerationScope = []string{"FA-ASSERTION", "FA-COLLECTION", "FA-ENGRAM", "FA-RELATIONSHIP"}

// EnumerationScope returns the realised discovery scope of record as a
// defensive copy, so external surfaces (CLI, future SDK facades) can declare
// the realised scope without being able to mutate it.
func EnumerationScope() []string {
	out := make([]string, len(enumerationScope))
	copy(out, enumerationScope)
	return out
}

// resolveRecord locates a declared record identity across the realised
// discovery scope in declared class order (FA-ASSERTION first, then
// FA-ENGRAM, then the remaining scope classes) and returns the resolved
// reference. Absence everywhere is PF-E102.
func resolveRecord(st store.Store, id string, classes ...string) (store.RecordRef, bool, error) {
	if len(classes) == 0 {
		classes = enumerationScope
	}
	for _, class := range classes {
		ref := store.RecordRef{Class: class, ID: id}
		exists, err := st.Exists(ref)
		if err != nil {
			return store.RecordRef{}, false, fmt.Errorf("pathfinder: resolve %s: %w", ref.String(), err)
		}
		if exists {
			return ref, true, nil
		}
	}
	return store.RecordRef{}, false, nil
}

// resolveNode locates a declared traversal node identity across the node
// classes of record (FA-ASSERTION first, then FA-ENGRAM — the relationship
// participant classes).
func resolveNode(st store.Store, id string) (store.RecordRef, bool, error) {
	return resolveRecord(st, id, "FA-ASSERTION", "FA-ENGRAM")
}
