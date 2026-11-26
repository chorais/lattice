// RVR-REAL-LAT-03 trust-layer and provenance-chain operational validation
// (REGISTRY-ARCHITECTURE PL-4). Additive only: every test exercises the
// realised runtime surfaces end-to-end against the real filesystem
// provider — whose admission pipeline now carries the Layer A authority-
// trust gate (M-L5) — over the generated positive fixtures.
//
// Evidence items:
//
//	TL-1 Layer A instantiation   — authority claims admitted through the
//	                               real provider pipeline with the gate in
//	                               the canonical stage sequence
//	TL-2 Layer A refusal         — layer-1-valid authority claims whose
//	                               provenance chain is unanswerable are
//	                               refused FF-3/FF-9 fail closed; nothing
//	                               is written
//	TL-3 provenance round trip   — provenance chain created, persisted,
//	                               retrieved and re-resolved over the
//	                               persisted bytes (chain preservation)
//	TL-4 identity preservation   — persisted RecordRef and PL-1 identity
//	                               triple agree through the register
//	                               machinery
//	TL-5 Layer B equivalence     — use-posture outcomes are unchanged with
//	                               Layer A in the admission path
//	                               (ADR-0157 §16 equivalence): declared
//	                               trust contexts seeded through the
//	                               gated provider resolve Strong/None at
//	                               use exactly as before
package tests

import (
	"fmt"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/assessment"
	latticecontracts "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/provenance"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"

	"gopkg.in/yaml.v3"
)

// replace performs a literal textual substitution over a fixture document.
func replaceLayerA(t *testing.T, doc []byte, from, to string) []byte {
	t.Helper()
	s := string(doc)
	if !strings.Contains(s, from) {
		t.Fatalf("replace: pattern not found in fixture: %q", from)
	}
	return []byte(strings.ReplaceAll(s, from, to))
}

// openTrustStore opens a fresh filesystem provider (its admission pipeline
// carries the Layer A authority-trust gate).
func openTrustStore(t *testing.T) store.Store {
	t.Helper()
	st, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	return st
}

// requestDocLayerA renders an assessment request document.
func requestDocLayerA(t *testing.T, id, assessment, class, identifier string) []byte {
	t.Helper()
	var b strings.Builder
	b.WriteString("request:\n")
	b.WriteString("  id: " + id + "\n")
	b.WriteString("  assessment: " + assessment + "\n")
	b.WriteString("  subject:\n")
	b.WriteString("    target_class: " + class + "\n")
	b.WriteString("    identifier: " + identifier + "\n")
	return []byte(b.String())
}

// TestLayerAAdmissionPathInstantiated exercises TL-1: all three positive
// authority-claim fixtures are admitted through the real provider pipeline
// with the Layer A gate in place.
func TestLayerAAdmissionPathInstantiated(t *testing.T) {
	st := openTrustStore(t)
	for class, name := range map[string]string{
		"FA-ASSERTION":    "assertion-positive-full.yaml",
		"FA-ENGRAM":       "fa-engram-positive-full.yaml",
		"FA-RELATIONSHIP": "fa-relationship-positive-full.yaml",
	} {
		t.Run(class, func(t *testing.T) {
			ref, err := st.Persist(fixtureBytes(t, name))
			if err != nil {
				t.Fatalf("persist %s through Layer A admission: %v", name, err)
			}
			if ref.Class != class {
				t.Errorf("ref class = %q, want %q", ref.Class, class)
			}
			if ok, err := st.Exists(ref); err != nil || !ok {
				t.Errorf("persisted record not present: exists=%v err=%v", ok, err)
			}
		})
	}
}

// TestLayerARefusalFailClosed exercises TL-2: authority claims whose
// provenance chain is unanswerable — although layer-1 valid — are refused
// fail closed and nothing is written.
func TestLayerARefusalFailClosed(t *testing.T) {
	st := openTrustStore(t)
	cases := map[string]struct {
		doc  []byte
		rule string
	}{
		"unestablishable origin FF-3": {
			replaceLayerA(t, fixtureBytes(t, "assertion-positive-full.yaml"),
				"    regime: organisational\n    authority_ref: ECOS-F",
				"    regime: \"\"\n    authority_ref: \"\""),
			"FF-3",
		},
		"unanswerable provenance FF-9": {
			replaceLayerA(t, fixtureBytes(t, "assertion-positive-full.yaml"),
				"  Evidence:\n    - target_class: FA-ASSERTION\n      identifier: asrt-evidence-000",
				"  Evidence: []"),
			"FF-9",
		},
	}
	ref := store.RecordRef{Class: "FA-ASSERTION", ID: "asrt-positive-001"}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := st.Persist(tc.doc)
			if err == nil {
				t.Fatal("layer-1-valid claim with unanswerable provenance was admitted")
			}
			if got := store.ViolationRule(err); got != tc.rule {
				t.Errorf("violation rule = %q, want %q", got, tc.rule)
			}
			ok, err := st.Exists(ref)
			if err != nil {
				t.Fatalf("exists: %v", err)
			}
			if ok {
				t.Error("refused claim left a record behind: admission did not fail closed")
			}
		})
	}
}

// TestProvenanceChainPersistenceRoundTrip exercises TL-3 and TL-4: the chain
// is resolved over the persisted bytes exactly as over the admitted
// document, and the persisted RecordRef and PL-1 identity triple agree.
func TestProvenanceChainPersistenceRoundTrip(t *testing.T) {
	st := openTrustStore(t)
	doc := fixtureBytes(t, "assertion-positive-full.yaml")
	ref, err := st.Persist(doc)
	if err != nil {
		t.Fatalf("persist: %v", err)
	}

	persisted, err := st.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}

	before, err := provenance.Resolve(doc)
	if err != nil {
		t.Fatalf("resolve admitted document: %v", err)
	}
	after, err := provenance.Resolve(persisted)
	if err != nil {
		t.Fatalf("resolve persisted document: %v", err)
	}
	if !after.Answerable() {
		t.Fatal("persisted chain not fully answerable: chain not preserved")
	}
	for i := range before.Elements {
		if before.Elements[i] != after.Elements[i] {
			t.Errorf("element %d not preserved: admitted %+v, persisted %+v",
				i, before.Elements[i], after.Elements[i])
		}
	}
	if after.RecordRef != ref {
		t.Errorf("persisted ref %v does not match chain ref %v", ref, after.RecordRef)
	}

	// TL-4: the PL-1 identity triple derives through the register machinery
	// and matches the persisted record's class and declared revision (the
	// generated fixture carries the current register revision; a register
	// advance is a re-derivation event, never a semantic change).
	id, ok := latticecontracts.IdentityOf("FA-ASSERTION", after.Revision)
	if !ok {
		t.Fatalf("FA-ASSERTION@%d identity unknown", after.Revision)
	}
	if id.Canonical() != "FA/ASSERTION@"+fmt.Sprintf("%d", after.Revision) || id != after.Identity {
		t.Errorf("identity mismatch: %q / %+v", id.Canonical(), after.Identity)
	}
}

// postureSeed derives a declared-trust-context document for the realised
// assertion subject from the generated posture fixture. strong selects the
// Strong trust level with full lineage availability; otherwise the fixture's
// None level is left intact.
func postureSeed(t *testing.T, strong bool) []byte {
	t.Helper()
	doc := replaceLayerA(t, fixtureBytes(t, "fb-trust-posture-record-positive-full.yaml"),
		"  Subject: fb-trust-posture-record-001", "  Subject: asrt-positive-001")
	if strong {
		doc = replaceLayerA(t, doc, "  Trust Level: None", "  Trust Level: Strong")
		doc = replaceLayerA(t, doc, "  Lineage:\n    note: Lineage", "  Lineage:\n    availability: Full")
	}
	return doc
}

// TestLayerBOutcomeEquivalenceWithLayerAActive exercises TL-5 (ADR-0157 §16
// equivalence): declared trust contexts seeded through the gated provider
// are consumed at use exactly as before — the Layer A gate changes what is
// admitted, never how a declared trust context is evaluated.
func TestLayerBOutcomeEquivalenceWithLayerAActive(t *testing.T) {
	e, err := assessment.NewExecutor()
	if err != nil {
		t.Fatalf("new assessment executor: %v", err)
	}

	t.Run("declared Strong resolves Strong", func(t *testing.T) {
		st := openTrustStore(t)
		if _, err := st.Persist(fixtureBytes(t, "assertion-positive-full.yaml")); err != nil {
			t.Fatalf("seed assertion through Layer A admission: %v", err)
		}
		// The declared trust context is out of Layer A claim scope: it
		// declares trust state and never exercises authority.
		if _, err := st.Persist(postureSeed(t, true)); err != nil {
			t.Fatalf("seed declared trust context: %v", err)
		}
		payload, err := e.Execute(st, requestDocLayerA(t, "asmt-trust-a01", "evolution", "FA-ASSERTION", "asrt-positive-001"))
		if err != nil {
			t.Fatalf("assessment execution: %v", err)
		}
		var o assessment.Outcome
		if err := yaml.Unmarshal(payload, &o); err != nil {
			t.Fatalf("decode outcome: %v", err)
		}
		if o.Trust.Resolved != "Strong" || !o.Trust.Consumed || o.Trust.Matched != 1 || o.Trust.Ambiguous {
			t.Errorf("Layer B outcome changed with Layer A active: %+v", o.Trust)
		}
	})

	t.Run("declared None resolves None", func(t *testing.T) {
		st := openTrustStore(t)
		if _, err := st.Persist(fixtureBytes(t, "assertion-positive-full.yaml")); err != nil {
			t.Fatalf("seed assertion through Layer A admission: %v", err)
		}
		if _, err := st.Persist(postureSeed(t, false)); err != nil {
			t.Fatalf("seed declared trust context: %v", err)
		}
		payload, err := e.Execute(st, requestDocLayerA(t, "asmt-trust-a02", "evolution", "FA-ASSERTION", "asrt-positive-001"))
		if err != nil {
			t.Fatalf("assessment execution: %v", err)
		}
		var o assessment.Outcome
		if err := yaml.Unmarshal(payload, &o); err != nil {
			t.Fatalf("decode outcome: %v", err)
		}
		if o.Trust.Resolved != "None" || o.Trust.Ambiguous {
			t.Errorf("Layer B outcome changed with Layer A active: %+v", o.Trust)
		}
	})
}
