// B-11 Assessment provider equivalence tests (ECOS-F:7:1 T-13..T-16):
// identical seeds and identical requests produce byte-identical assessment
// outcome payloads — proposal provenance, basis verbatim carriage, trust
// and visibility contexts, denial postures and canonical input ordering —
// across Filesystem, SQLite and PostgreSQL. The outcome surface carries no
// timestamp, so provider equivalence is measured as byte equality.
package assessment_test

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/assessment"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/store/postgres"
	"github.com/chorais/lattice/internal/store/sqlite"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const fixturesDir = "../../tests/fixtures/generated"

// assertionID and engramID are the realised fixture subject identities the
// equivalence estate is crafted against.
const (
	assertionID = "asrt-positive-001"
	engramID    = "fa-engram-001"
)

// replace applies one verbatim replacement, failing the test when the
// needle is absent (mutation helpers must never silently no-op).
func replace(t *testing.T, doc []byte, old, new string) []byte {
	t.Helper()
	s := string(doc)
	if !strings.Contains(s, old) {
		t.Fatalf("mutation helper: needle not found in document: %q", old)
	}
	return []byte(strings.Replace(s, old, new, 1))
}

// readFixture reads one generated fixture document.
func readFixture(t *testing.T, file string) []byte {
	t.Helper()
	doc, err := os.ReadFile(filepath.Join(fixturesDir, file))
	if err != nil {
		t.Fatalf("read fixture %s: %v", file, err)
	}
	return doc
}

// seedDoc persists one document.
func seedDoc(t *testing.T, st store.Store, doc []byte) {
	t.Helper()
	if _, err := st.Persist(doc); err != nil {
		t.Fatalf("seed crafted document: %v", err)
	}
}

// evolutionStateFor crafts an FF-EVOLUTION-STATE record realised against
// the assertion subject, with an optional identity override for the
// multi-record canonical-ordering case.
func evolutionStateFor(t *testing.T, subjectID, idOverride string) []byte {
	t.Helper()
	doc := replace(t, readFixture(t, "ff-evolution-state-positive-full.yaml"),
		"    identifier: fa-assertion-000", "    identifier: "+subjectID)
	if idOverride != "" {
		doc = replace(t, doc, "  Id: ff-evolution-state-001", "  Id: "+idOverride)
	}
	return doc
}

func maturityEvidenceFor(t *testing.T, subjectID string) []byte {
	t.Helper()
	return replace(t, readFixture(t, "ff-maturity-evidence-positive-full.yaml"),
		"    identifier: fa-engram-000", "    identifier: "+subjectID)
}

func dissonanceEvidenceFor(t *testing.T, subjectID string) []byte {
	t.Helper()
	return replace(t, readFixture(t, "ff-dissonance-evidence-positive-full.yaml"),
		"    identifier: fa-engram-000", "    identifier: "+subjectID)
}

// evolutionEvidenceForEngram crafts an FF-EVOLUTION-EVIDENCE record
// realised against an FA-ENGRAM subject (maturity consumes evaluation
// evidence, IA-08 §7.2).
func evolutionEvidenceForEngram(t *testing.T, subjectID string) []byte {
	t.Helper()
	doc := replace(t, readFixture(t, "ff-evolution-evidence-positive-full.yaml"),
		"    target_class: FA-ASSERTION", "    target_class: FA-ENGRAM")
	return replace(t, doc, "    identifier: fa-assertion-000", "    identifier: "+subjectID)
}

// trustPostureFor crafts an FB-TRUST-POSTURE-RECORD matched to the subject
// with a usable resolution posture (Strong / lineage Full / Active). The
// idOverride distinguishes postures for distinct subjects.
func trustPostureFor(t *testing.T, subjectID, idOverride string) []byte {
	t.Helper()
	doc := replace(t, readFixture(t, "fb-trust-posture-record-positive-full.yaml"),
		"  Subject: fb-trust-posture-record-001", "  Subject: "+subjectID)
	if idOverride != "" {
		doc = replace(t, doc, "  Id: fb-trust-posture-record-001", "  Id: "+idOverride)
	}
	doc = replace(t, doc, "  Trust Level: None", "  Trust Level: Strong")
	return replace(t, doc, "  Lineage:\n    note: Lineage", "  Lineage:\n    availability: Full")
}

// meshAssertionDoc crafts a Mesh-classified assertion whose access the B-7
// Mesh reservation gate refuses fail-closed.
func meshAssertionDoc(t *testing.T) []byte {
	t.Helper()
	doc := replace(t, readFixture(t, "assertion-positive-full.yaml"),
		"Id: asrt-positive-001", "Id: asrt-mesh-001")
	return replace(t, doc, "Visibility Classification: Standard", "Visibility Classification: Mesh")
}

// seedPopulated stores the shared equivalence estate in one provider: the
// realised subjects, evolution/maturity/dissonance evidence, two evolution
// states against one subject (canonical input-ordering case) and matched
// usable trust postures.
func seedPopulated(t *testing.T, st store.Store) {
	t.Helper()
	for _, doc := range [][]byte{
		readFixture(t, "assertion-positive-full.yaml"),
		readFixture(t, "fa-engram-positive-full.yaml"),
		evolutionStateFor(t, assertionID, ""),
		evolutionStateFor(t, assertionID, "ff-evolution-state-002"),
		evolutionEvidenceForEngram(t, engramID),
		maturityEvidenceFor(t, engramID),
		dissonanceEvidenceFor(t, engramID),
		trustPostureFor(t, assertionID, ""),
		trustPostureFor(t, engramID, "fb-trust-posture-record-002"),
		meshAssertionDoc(t),
	} {
		seedDoc(t, st, doc)
	}
}

// requestDoc renders an assessment request document.
func requestDoc(id, kind, class, identifier string) []byte {
	var b strings.Builder
	b.WriteString("request:\n")
	b.WriteString("  id: " + id + "\n")
	b.WriteString("  assessment: " + kind + "\n")
	b.WriteString("  subject:\n")
	b.WriteString("    target_class: " + class + "\n")
	b.WriteString("    identifier: " + identifier + "\n")
	return []byte(b.String())
}

// serverReachable reports whether the maintenance PostgreSQL server is
// reachable; postgres cases skip with a clear directive rather than failing
// (ECOS-F:2:3 AC29 reproducibility posture).
func serverReachable(t *testing.T, base string) bool {
	t.Helper()
	db, err := sql.Open("pgx", base)
	if err != nil {
		return false
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return db.PingContext(ctx) == nil
}

// openProvider opens one certified provider for an equivalence case.
func openProvider(t *testing.T, name string) store.Store {
	t.Helper()
	switch name {
	case "filesystem":
		st, err := fs.Open(t.TempDir())
		if err != nil {
			t.Fatalf("open filesystem: %v", err)
		}
		return st
	case "sqlite":
		st, err := sqlite.Open(t.TempDir())
		if err != nil {
			t.Fatalf("open sqlite: %v", err)
		}
		t.Cleanup(func() { _ = st.Close() })
		return st
	case "postgres":
		base := postgres.BaseDSN()
		if !serverReachable(t, base) {
			t.Skip("no maintenance PostgreSQL server reachable (start one, then rerun; ECOS-F:2:3 AC29)")
		}
		st, dbName, err := postgres.ProvisionEphemeral(base)
		if err != nil {
			t.Fatalf("provision ephemeral postgres certification database: %v", err)
		}
		t.Cleanup(func() {
			_ = st.Close()
			_ = postgres.DropDatabase(base, dbName)
		})
		return st
	default:
		t.Fatalf("unknown provider %q", name)
		return nil
	}
}

// TestAssessmentProviderEquivalence (T-13, T-14, T-15, T-16): the same
// seeds and the same requests produce byte-identical outcome payloads
// across all three certified providers — including proposal provenance,
// verbatim basis carriage, canonical input ordering over a multi-record
// subject, and both content-free denial postures.
func TestAssessmentProviderEquivalence(t *testing.T) {
	e, err := assessment.NewExecutor()
	if err != nil {
		t.Fatalf("new assessment executor: %v", err)
	}

	cases := []struct {
		name    string
		request []byte
	}{
		{"evolution", requestDoc("asmt-eq-001", "evolution", "FA-ASSERTION", assertionID)},
		{"maturity", requestDoc("asmt-eq-002", "maturity", "FA-ENGRAM", engramID)},
		{"dissonance", requestDoc("asmt-eq-003", "dissonance", "FA-ENGRAM", engramID)},
		{"subject-absent", requestDoc("asmt-eq-004", "evolution", "FA-ASSERTION", "asrt-absent-999")},
		{"visibility-denied", requestDoc("asmt-eq-005", "evolution", "FA-ASSERTION", "asrt-mesh-001")},
		{"subject-class-gate", requestDoc("asmt-eq-006", "maturity", "FA-ASSERTION", assertionID)},
	}

	var reference map[string][]byte
	for _, provider := range []string{"filesystem", "sqlite", "postgres"} {
		t.Run(provider, func(t *testing.T) {
			st := openProvider(t, provider)
			seedPopulated(t, st)
			got := map[string][]byte{}
			for _, tc := range cases {
				payload, err := e.Execute(st, tc.request)
				switch tc.name {
				case "subject-class-gate":
					// The register-derived subject-class gate fails closed
					// with the same ET-1 structural classification on every
					// provider.
					if err == nil || !strings.Contains(err.Error(), "E-REF-TYPING") {
						t.Fatalf("%s: subject-class gate did not fail closed on %s: %v", tc.name, provider, err)
					}
					continue
				default:
					if err != nil {
						t.Fatalf("%s: assessment execution on %s: %v", tc.name, provider, err)
					}
				}
				got[tc.name] = payload
			}
			if reference == nil {
				reference = got
				return
			}
			for _, tc := range cases {
				if tc.name == "subject-class-gate" {
					continue
				}
				if !bytes.Equal(got[tc.name], reference[tc.name]) {
					t.Fatalf("%s: outcome payload differs from the filesystem provider on %s:\nfilesystem:\n%s\n%s:\n%s",
						tc.name, provider, reference[tc.name], provider, got[tc.name])
				}
			}
		})
	}
}

// TestAssessmentCrossProviderInputOrdering (T-16): the canonical input
// ordering of a multi-record proposal agrees across providers — two
// evolution states against one subject propose inputs in the singular
// store-comparator order on every certified provider.
func TestAssessmentCrossProviderInputOrdering(t *testing.T) {
	e, err := assessment.NewExecutor()
	if err != nil {
		t.Fatalf("new assessment executor: %v", err)
	}
	req := requestDoc("asmt-eq-order-001", "evolution", "FA-ASSERTION", assertionID)
	var reference string
	for _, provider := range []string{"filesystem", "sqlite", "postgres"} {
		st := openProvider(t, provider)
		seedDoc(t, st, readFixture(t, "assertion-positive-full.yaml"))
		seedDoc(t, st, evolutionStateFor(t, assertionID, ""))
		seedDoc(t, st, evolutionStateFor(t, assertionID, "ff-evolution-state-002"))
		payload, err := e.Execute(st, req)
		if err != nil {
			t.Fatalf("%s: assessment execution: %v", provider, err)
		}
		// The proposal inputs sequence carries the canonical order; compare
		// the payload region verbatim across providers (byte determinism).
		marker := "inputs:\n"
		idx := bytes.Index(payload, []byte(marker))
		if idx < 0 {
			t.Fatalf("%s: proposal inputs absent from payload", provider)
		}
		inputs := payload[idx : idx+160]
		if reference == "" {
			reference = string(inputs)
			continue
		}
		if string(inputs) != reference {
			t.Fatalf("%s: canonical input ordering diverged:\nfilesystem:\n%s\n%s:\n%s",
				provider, reference, provider, inputs)
		}
	}
}
