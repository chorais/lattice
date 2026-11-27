package understanding

import (
	"fmt"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// Provenance answerability (ADR-0157 D-4/D-5 carriage floor, consumed by the
// carriage model ECOS-F:8:4 D-2 §2): each of the six PR elements must be
// present and answerable from the candidate as received at admission (V-2;
// F-2/F-3 typed failures). Answerability is a carriage-floor question — an
// unanswerable required element fails closed typed (FF-9; F-3 for PR-1
// authority origin, FF-3). Answerability never evaluates trust and never
// enriches content: floor elements are answered or the candidate is refused.

// pr1AuthorityOrigin answers PR-1 Authority Origin (ECOS-F:8:4 D-2 §2): the
// producing-authority declaration. Two surfaces answer it — the record's
// top-level Authority declaration (non-empty Text) and the provenance
// block's producing-event identifier (R-C4 producing-event reference).
func pr1AuthorityOrigin(a gen.Understanding) error {
	if a.Authority == "" {
		return store.ET1("admit", "FF-3", "Authority",
			"F-3 (V-2): PR-1 authority origin unanswerable — the Authority declaration is empty (ADR-0157 D-8: FF-3 for an unanswerable PR-1)")
	}
	if !nonEmptyProvenanceElement(a.Provenance, "producing-event") {
		return store.ET1("admit", "FF-3", "Authority",
			"F-3 (V-2): PR-1 authority origin unanswerable — provenance block carries no producing-event identifier (R-C4)")
	}
	return nil
}

// pr2AuthorityDomain answers PR-2 Authority Domain: the ECOS-governed domain
// designation for the namespace family, carried by reference in the
// provenance block (references authority, never confers it — ADR-0152
// D-C/D-G) and by the Authority declaration.
func pr2AuthorityDomain(a gen.Understanding) error {
	if !nonEmptyProvenanceElement(a.Provenance, "domain") {
		return store.ET1("admit", "FF-9", "Provenance",
			"F-2 (V-2): PR-2 authority domain unanswerable — provenance block carries no domain designation (ECOS-F:8:4 D-2 §2)")
	}
	return nil
}

// pr3Lineage answers PR-3 Lineage: the production → admission transformation
// chain, carried as R-C4 lineage references (supersedes / derived from).
// Partial lineage never lowers the floor (INV-8-9): an identity-constituting
// event without any lineage element is unanswerable (F-8; V-6 covers the
// identity-constituting-event obligation itself).
func pr3Lineage(a gen.Understanding) error {
	if len(a.Supersedes) == 0 && len(a.DerivedFrom) == 0 {
		return store.ET1("admit", "FF-9", "Provenance",
			"F-2 (V-2): PR-3 lineage unanswerable — no supersedes/derived-from lineage element present (INV-8-9)")
	}
	return nil
}

// pr4Evidence answers PR-4 Evidence: the Understanding Event's derivation
// basis, carried as R-C3 evidence references (source knowledge R-C1,
// execution evidence, supporting records). A record with zero source
// references is inadmissible (:8:1 D-2 §R-C1: nothing describes nothing) —
// F-9.
func pr4Evidence(a gen.Understanding) error {
	if len(a.SourceKnowledge) == 0 {
		return store.ET1("admit", "FF-9", "Source Knowledge",
			"F-9 (V-7): PR-4 evidence unanswerable — zero R-C1 source-knowledge references; nothing describes nothing (:8:1 D-2 §R-C1)")
	}
	return nil
}

// pr5Delegation answers PR-5 Delegation: the authority posture of the class
// — direct authority under the Programme Authority's charter lineage (RC-5
// routed; not proceeded against), declared in the provenance block as a
// direct-authority declaration (a valid answer per the register PR-5
// surface).
func pr5Delegation(a gen.Understanding) error {
	if !nonEmptyProvenanceElement(a.Provenance, "authority-posture") {
		return store.ET1("admit", "FF-9", "Provenance",
			"F-2 (V-2): PR-5 delegation unanswerable — provenance block carries no direct-authority declaration (ECOS-F:8:4 D-2 §2; RC-5 posture)")
	}
	return nil
}

// pr6IntegrityContext answers PR-6 Integrity Context (presence posture): the
// canonical production digest and canonical input digests (R-C5) are present
// — the change-detectability requirement, never a mechanism (ADR-0157 D-4).
// Verifiability against the coerced record is checked at the Coerce posture
// (verifyDigests); presence is checked here at Validate.
func pr6IntegrityContext(a gen.Understanding) error {
	if a.CanonicalProductionDigest == "" {
		return store.ET1("admit", "FF-9", "Canonical Production Digest",
			"F-11 (V-9): PR-6 integrity context unanswerable — canonical production digest absent (R-C5)")
	}
	if len(a.CanonicalInputDigests) == 0 {
		return store.ET1("admit", "FF-9", "Canonical Input Digests",
			"F-11 (V-9): PR-6 integrity context unanswerable — canonical input digests absent (R-C5)")
	}
	return nil
}

// nonEmptyProvenanceElement reports whether the provenance block answers the
// named floor element with a non-empty value. The provenance block is a
// structured map; floor elements are answered by non-empty scalar or
// non-empty nested content under the element key.
func nonEmptyProvenanceElement(provenance map[string]any, key string) bool {
	v, ok := provenance[key]
	if !ok {
		return false
	}
	switch t := v.(type) {
	case string:
		return t != ""
	case map[string]any:
		return len(t) > 0
	case []any:
		return len(t) > 0
	default:
		return v != nil
	}
}

// FF9 is the typed failure class for an unanswerable required provenance
// element (ADR-0157 D-5/D-8): "Where the floor cannot be met, the condition
// is FF-9 — Typed Failure, Fail Closed."
const FF9 = "FF-9"

// AppendOnlyLineage realises the CR-5 consumption posture (INV-8-7,
// INV-8-10): carried provenance is consumed read-only. ExtendLineage returns
// a NEW chain with the additional elements appended — it never mutates,
// reorders or deletes existing elements (append-only extension, ECOS-F:8:4
// D-2 §3). Any caller-supplied chain that already contains an element equal
// to one being appended is refused: a duplicate extension is a rewrite
// attempt in disguise and fails closed typed.
//
// This function is the sole extension mechanism offered by this package; it
// never persists anything — extension is a construction-time act on a
// successor candidate, and the extended chain persists only through the
// admission pipeline as a new record's baseline chain.
func AppendOnlyLineage(base map[string]any, extensions map[string]any) (map[string]any, error) {
	if base == nil {
		base = map[string]any{}
	}
	if len(extensions) == 0 {
		return base, nil
	}
	extended := make(map[string]any, len(base)+len(extensions))
	for k, v := range base {
		extended[k] = v
	}
	for k, v := range extensions {
		if _, ok := extended[k]; ok {
			// A duplicate extension over an existing element is a rewrite
			// attempt: fail closed typed (CR-5 violation posture).
			return nil, store.ET1("extend", "FF-9", "Provenance",
				fmt.Sprintf("CR-5 append-only violation: provenance element %q already carries content; chains extend only, never rewrite (INV-8-7)", k))
		}
		extended[k] = v
	}
	return extended, nil
}
