package fidelity

import (
	"strings"
	"testing"
)

// TestScopeCheckBindsGeneratedContracts verifies FID-6 against the real
// register and generated contract layer: the closed walk scope is declared
// exactly as the contract document records it, every walked class is a
// declared register contract class carrying the register identity field,
// and every evidence-path and designation field is declared by canonical
// name in the mapped generated contract type.
func TestScopeCheckBindsGeneratedContracts(t *testing.T) {
	c := scopeCheck()
	if !c.Pass {
		t.Fatalf("FID-6 scope check failed against the real estate: %s", c.Detail)
	}

	// The walk scope must be exactly the six contracted claim classes.
	got := claimClassList()
	want := []string{
		"ECOS-REEVAL",
		"ECOS-UNDERSTANDING",
		"FF-DISSONANCE-CANDIDATE",
		"FF-DISSONANCE-EVIDENCE",
		"FF-MATURITY-CANDIDATE",
		"FF-MATURITY-EVIDENCE",
	}
	if len(got) != len(want) {
		t.Fatalf("walk scope size %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("walk scope %v, want %v", got, want)
		}
	}

	// FID-3 binding is derived from the generated layer: exactly
	// ECOS-UNDERSTANDING and ECOS-REEVAL declare Provenance within the walk
	// scope (the FF claim classes declare none — the contract imposes no
	// field the register does not carry).
	provenanceClasses := map[string]bool{}
	for _, class := range got {
		if declaresProvenance(genTypeOf[class]) {
			provenanceClasses[class] = true
		}
	}
	if len(provenanceClasses) != 2 || !provenanceClasses["ECOS-UNDERSTANDING"] || !provenanceClasses["ECOS-REEVAL"] {
		t.Fatalf("provenance-declaring walk classes %v, want exactly ECOS-UNDERSTANDING and ECOS-REEVAL", provenanceClasses)
	}
	if declaresProvenance(genTypeOf["FF-MATURITY-CANDIDATE"]) {
		t.Fatal("FF-MATURITY-CANDIDATE must not declare Provenance")
	}
}

// TestScopeCheckDetectsDrift verifies that FID-6 fails closed when the walk
// table drifts from the generated contract layer (a field name that the
// generated type does not declare must be a failing check, never an
// assumption).
func TestScopeCheckDetectsDrift(t *testing.T) {
	orig := claimWalk["FF-MATURITY-CANDIDATE"]
	claimWalk["FF-MATURITY-CANDIDATE"] = []string{"Supporting Evidence", "Nonexistent Field"}
	defer func() { claimWalk["FF-MATURITY-CANDIDATE"] = orig }()

	c := scopeCheck()
	if c.Pass {
		t.Fatal("FID-6 must fail on walk-table drift")
	}
	if !strings.Contains(c.Detail, "Nonexistent Field") {
		t.Fatalf("drift detail must name the undeclared field: %s", c.Detail)
	}
}

// TestFID3ProvenancePresenceDark exercises the provenance-presence dark
// paths against synthetic decoded objects. These paths are unreachable
// through a conforming store (the generated contract layer enforces
// Provenance at admission; a record bypassing admission fails retrieval
// revalidation and surfaces as FID-WALK first) — which is itself the
// layering evidence recorded in the contract document (FID-3).
func TestFID3ProvenancePresenceDark(t *testing.T) {
	if hasProvenance(map[string]any{}) {
		t.Fatal("absent Provenance must fail FID-3")
	}
	if hasProvenance(map[string]any{"Provenance": nil}) {
		t.Fatal("nil Provenance must fail FID-3")
	}
	if !hasProvenance(map[string]any{"Provenance": map[string]any{}}) {
		t.Fatal("present (empty) Provenance must pass FID-3")
	}
	if hasProvenance(map[string]any{"Provenance": "text"}) {
		t.Fatal("non-structured Provenance must fail FID-3")
	}
	// FID-3 is derived from the generated contract, not imposed: a class
	// whose ratified contract declares no Provenance field is never bound.
	if declaresProvenance(genTypeOf["FF-DISSONANCE-EVIDENCE"]) {
		t.Fatal("FID-3 must not bind FF-DISSONANCE-EVIDENCE")
	}
	if !declaresProvenance(genTypeOf["ECOS-REEVAL"]) {
		t.Fatal("FID-3 must bind ECOS-REEVAL")
	}
}

// TestFID4TrustCarriageDark exercises the trust-carriage dark paths against
// synthetic decoded objects: the closed marker vocabulary, lowercased
// substring matching and nested-map recursion must catch trust vocabulary
// masquerading as provenance, on either carriage surface.
func TestFID4TrustCarriageDark(t *testing.T) {
	dark := map[string]any{
		"Provenance": map[string]any{
			"note":          "honest provenance",
			"Trust Verdict": "positive",
		},
	}
	hits, scanned := scanTrustSurfaces(dark)
	if len(hits) != 1 || scanned != 1 {
		t.Fatalf("expected 1 hit on 1 surface, got %v / %d", hits, scanned)
	}
	if !strings.HasPrefix(hits[0], "Provenance.") || !strings.Contains(hits[0], "Trust Verdict") {
		t.Fatalf("hit must be surface-qualified and name the marker key: %v", hits)
	}

	nested := map[string]any{
		"Metadata": map[string]any{
			"review": map[string]any{
				"acceptance decision": "made-here",
			},
		},
	}
	hits, scanned = scanTrustSurfaces(nested)
	if len(hits) != 1 || scanned != 1 {
		t.Fatalf("expected 1 nested hit on 1 surface, got %v / %d", hits, scanned)
	}
	if !strings.Contains(hits[0], "Metadata.") || !strings.Contains(hits[0], "review.acceptance decision") {
		t.Fatalf("nested hit must carry the dot-joined path: %v", hits)
	}

	clean := map[string]any{
		"Provenance": map[string]any{"note": "note"},
		"Metadata":   map[string]any{"origin": "origin"},
	}
	hits, scanned = scanTrustSurfaces(clean)
	if len(hits) != 0 || scanned != 2 {
		t.Fatalf("clean carriage must pass with 2 surfaces scanned, got %v / %d", hits, scanned)
	}

	// Vocabulary parity with the understanding admission gate (V-4): every
	// closed marker must be detected, in any casing.
	for _, m := range trustMarkers {
		if !containsTrustMarker(strings.ToUpper(m)) {
			t.Fatalf("marker %q must match case-insensitively", m)
		}
	}
}
