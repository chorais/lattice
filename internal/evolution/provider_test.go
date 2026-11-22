// Foundation runtime provider equivalence tests (ECOS-F:7:3): identical seeds
// and identical requests produce byte-identical foundation outcome payloads —
// the assembled re-evaluation lineage, governance linkage in canonical
// enumeration order, trust and visibility consumption, the persisted FD
// trigger-event artefact and content-free denial postures — across Filesystem,
// SQLite and PostgreSQL. The outcome surface carries no timestamp (all
// instants are caller-supplied), so provider equivalence is measured as byte
// equality.
package evolution_test

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/determination"
	"github.com/chorais/lattice/internal/evolution"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/store/postgres"
	"github.com/chorais/lattice/internal/store/sqlite"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const fixturesDir = "../../tests/fixtures/generated"

// assertionID and relationshipID are the realised fixture subject identities
// the equivalence estate is crafted against.
const (
	assertionID    = "asrt-positive-001"
	relationshipID = "fa-relationship-001"
	candidateClass = "FF-EVOLUTION-CANDIDATE"
	fdClass        = "FD-RE-EVALUATION-TRIGGER-AND-OUTCOME-RECORDS"
)

// replace applies one verbatim replacement, failing the test when the needle
// is absent (mutation helpers must never silently no-op).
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

// evidenceFor crafts an FF-EVOLUTION-EVIDENCE record realised against the
// given subject, with an optional identity override for multi-record cases.
func evidenceFor(t *testing.T, subjectClass, subjectID, idOverride string) []byte {
	t.Helper()
	doc := readFixture(t, "ff-evolution-evidence-positive-full.yaml")
	if subjectClass != "FA-ASSERTION" {
		doc = replace(t, doc, "    target_class: FA-ASSERTION", "    target_class: "+subjectClass)
	}
	doc = replace(t, doc, "    identifier: fa-assertion-000", "    identifier: "+subjectID)
	if idOverride != "" {
		doc = replace(t, doc, "  Id: ff-evolution-evidence-001", "  Id: "+idOverride)
	}
	return doc
}

// trustPostureFor crafts an FB-TRUST-POSTURE-RECORD matched to the subject
// with a usable resolution posture (Strong / lineage Full).
func trustPostureFor(t *testing.T, subjectID string) []byte {
	t.Helper()
	doc := replace(t, readFixture(t, "fb-trust-posture-record-positive-full.yaml"),
		"  Subject: fb-trust-posture-record-001", "  Subject: "+subjectID)
	doc = replace(t, doc, "  Trust Level: None", "  Trust Level: Strong")
	return replace(t, doc, "  Lineage:\n    note: Lineage", "  Lineage:\n    availability: Full")
}

// seedPopulated stores the shared equivalence estate in one provider: the
// realised subjects, one evidence record per subject, a matched usable trust
// posture, and the out-of-gate candidate fixture for the change-type gate.
func seedPopulated(t *testing.T, st store.Store) {
	t.Helper()
	for _, doc := range [][]byte{
		readFixture(t, "assertion-positive-full.yaml"),
		readFixture(t, "fa-relationship-positive-full.yaml"),
		evidenceFor(t, "FA-ASSERTION", assertionID, ""),
		evidenceFor(t, "FA-RELATIONSHIP", relationshipID, "ff-evolution-evidence-002"),
		trustPostureFor(t, assertionID),
		readFixture(t, "ff-evolution-candidate-positive-full.yaml"),
	} {
		seedDoc(t, st, doc)
	}
}

// proposeRequestDoc renders a propose request document.
func proposeRequestDoc(id, class, subjectID, toRung, evidenceID, recordID string) []byte {
	var b strings.Builder
	b.WriteString("request:\n")
	b.WriteString("  id: " + id + "\n")
	b.WriteString("  proposal:\n")
	b.WriteString("    subject:\n")
	b.WriteString("      target_class: " + class + "\n")
	b.WriteString("      identifier: " + subjectID + "\n")
	b.WriteString("    transition:\n")
	b.WriteString("      to: " + toRung + "\n")
	b.WriteString("    evidence:\n")
	b.WriteString("      target_class: FF-EVOLUTION-EVIDENCE\n")
	b.WriteString("      identifier: " + evidenceID + "\n")
	b.WriteString("    record:\n")
	b.WriteString("      id: " + recordID + "\n")
	b.WriteString("      generated_at: 2026-01-01T00:00:00Z\n")
	return []byte(b.String())
}

// determineRequestDoc renders the canonical determine request document.
func determineRequestDoc(id, proposalID, recordID string) []byte {
	var b strings.Builder
	b.WriteString("request:\n")
	b.WriteString("  id: " + id + "\n")
	b.WriteString("  determination:\n")
	b.WriteString("    proposal:\n")
	b.WriteString("      target_class: " + candidateClass + "\n")
	b.WriteString("      identifier: " + proposalID + "\n")
	b.WriteString("    outcome: accepted\n")
	b.WriteString("    authority_class: Acceptance\n")
	b.WriteString("    instrument: Promotion\n")
	b.WriteString("    roles:\n")
	b.WriteString("      - Approver\n")
	b.WriteString("    attribution:\n")
	b.WriteString("      Approved By: ECOS-F Governance Authority\n")
	b.WriteString("    audit_tier: Governed Audit\n")
	b.WriteString("    record:\n")
	b.WriteString("      id: " + recordID + "\n")
	b.WriteString("      act_recorded_at: 2026-01-02T00:00:00Z\n")
	return []byte(b.String())
}

// foundationRequestDoc renders a foundation request document.
func foundationRequestDoc(id, candID, trigger, recordID string) []byte {
	var b strings.Builder
	b.WriteString("request:\n")
	b.WriteString("  id: " + id + "\n")
	b.WriteString("  foundation:\n")
	b.WriteString("    candidate:\n")
	b.WriteString("      target_class: " + candidateClass + "\n")
	b.WriteString("      identifier: " + candID + "\n")
	b.WriteString("    trigger: " + trigger + "\n")
	b.WriteString("    record:\n")
	b.WriteString("      id: " + recordID + "\n")
	b.WriteString("      recorded_at: 2026-01-03T00:00:00Z\n")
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

// TestFoundationProviderEquivalence: the same seeds and the same requests
// produce byte-identical outcome payloads across all three certified
// providers — the candidate production estate, the governance transcription,
// the foundation lineage and linkage, the FD trigger-event persistence, and
// the content-free denial posture. The charter gates (candidate class,
// change type, trigger enum) fail closed with the same ET-1 classification on
// every provider.
func TestFoundationProviderEquivalence(t *testing.T) {
	pe, err := determination.NewProposeExecutor()
	if err != nil {
		t.Fatalf("new propose executor: %v", err)
	}
	de, err := determination.NewDetermineExecutor()
	if err != nil {
		t.Fatalf("new determine executor: %v", err)
	}
	fe, err := evolution.NewFoundationExecutor()
	if err != nil {
		t.Fatalf("new foundation executor: %v", err)
	}

	type step struct {
		name    string
		request []byte
		exec    func(st store.Store, request []byte) ([]byte, error)
		gate    bool
	}
	steps := []step{
		// The positive propose runs first: it persists the candidates the
		// determine and foundation steps consume (the estate is identical on
		// every provider, so the recorded artefacts are identical too).
		{"propose-assertion", proposeRequestDoc("prp-eq-001", "FA-ASSERTION", assertionID,
			"Authorised", "ff-evolution-evidence-001", "ff-evolution-candidate-eq-001"),
			func(st store.Store, r []byte) ([]byte, error) { return pe.Execute(st, r) }, false},
		{"propose-relationship", proposeRequestDoc("prp-eq-002", "FA-RELATIONSHIP", relationshipID,
			"Evidenced", "ff-evolution-evidence-002", "ff-evolution-candidate-eq-002"),
			func(st store.Store, r []byte) ([]byte, error) { return pe.Execute(st, r) }, false},
		{"determine", determineRequestDoc("det-eq-001", "ff-evolution-candidate-eq-001", "fb-governance-records-eq-001"),
			func(st store.Store, r []byte) ([]byte, error) { return de.Execute(st, r) }, false},
		{"foundation-assertion", foundationRequestDoc(
			"fnd-eq-001", "ff-evolution-candidate-eq-001", "Governance Initiation", "fd-re-eval-eq-001"),
			func(st store.Store, r []byte) ([]byte, error) { return fe.Execute(st, r) }, false},
		{"foundation-relationship", foundationRequestDoc(
			"fnd-eq-002", "ff-evolution-candidate-eq-002", "Explicit Submission", "fd-re-eval-eq-002"),
			func(st store.Store, r []byte) ([]byte, error) { return fe.Execute(st, r) }, false},
		{"candidate-absent", foundationRequestDoc(
			"fnd-eq-003", "ff-evolution-candidate-absent", "Import", "fd-re-eval-eq-003"),
			func(st store.Store, r []byte) ([]byte, error) { return fe.Execute(st, r) }, false},
		{"change-type-gate", foundationRequestDoc(
			"fnd-eq-004", "ff-evolution-candidate-001", "Import", "fd-re-eval-eq-004"),
			func(st store.Store, r []byte) ([]byte, error) { return fe.Execute(st, r) }, true},
		{"trigger-gate", foundationRequestDoc(
			"fnd-eq-005", "ff-evolution-candidate-eq-001", "Ad Hoc musings", "fd-re-eval-eq-005"),
			func(st store.Store, r []byte) ([]byte, error) { return fe.Execute(st, r) }, true},
	}

	var reference map[string][]byte
	for _, provider := range []string{"filesystem", "sqlite", "postgres"} {
		t.Run(provider, func(t *testing.T) {
			st := openProvider(t, provider)
			seedPopulated(t, st)
			got := map[string][]byte{}
			for _, s := range steps {
				payload, err := s.exec(st, s.request)
				if s.gate {
					// The register-derived gates fail closed with the same
					// ET-1 structural classification on every provider.
					if err == nil || !strings.Contains(err.Error(), "ET-1") {
						t.Fatalf("%s: gate did not fail closed on %s: %v", s.name, provider, err)
					}
					continue
				}
				if err != nil {
					t.Fatalf("%s: execution on %s: %v", s.name, provider, err)
				}
				got[s.name] = payload
			}
			if reference == nil {
				reference = got
				return
			}
			for _, s := range steps {
				if s.gate {
					continue
				}
				if !bytes.Equal(got[s.name], reference[s.name]) {
					t.Fatalf("%s: outcome payload differs from the filesystem provider on %s:\nfilesystem:\n%s\n%s:\n%s",
						s.name, provider, reference[s.name], provider, got[s.name])
				}
			}
		})
	}
}

// TestFoundationCrossProviderRecordIdentity: the persisted FD trigger-event
// record is byte-identical across all three certified providers for the same
// seeds and requests (cross-provider byte determinism).
func TestFoundationCrossProviderRecordIdentity(t *testing.T) {
	pe, err := determination.NewProposeExecutor()
	if err != nil {
		t.Fatalf("new propose executor: %v", err)
	}
	fe, err := evolution.NewFoundationExecutor()
	if err != nil {
		t.Fatalf("new foundation executor: %v", err)
	}
	var reference []byte
	for _, provider := range []string{"filesystem", "sqlite", "postgres"} {
		st := openProvider(t, provider)
		seedPopulated(t, st)
		if _, err := pe.Execute(st, proposeRequestDoc("prp-xp-001", "FA-ASSERTION", assertionID,
			"Authorised", "ff-evolution-evidence-001", "ff-evolution-candidate-xp-001")); err != nil {
			t.Fatalf("%s: propose execution: %v", provider, err)
		}
		if _, err := fe.Execute(st, foundationRequestDoc(
			"fnd-xp-001", "ff-evolution-candidate-xp-001", "Governance Initiation", "fd-re-eval-xp-001")); err != nil {
			t.Fatalf("%s: foundation execution: %v", provider, err)
		}
		doc, err := st.Retrieve(store.RecordRef{Class: fdClass, ID: "fd-re-eval-xp-001"})
		if err != nil {
			t.Fatalf("%s: retrieve FD record: %v", provider, err)
		}
		if reference == nil {
			reference = doc
			continue
		}
		if !bytes.Equal(reference, doc) {
			t.Fatalf("%s: persisted FD record diverged from the filesystem provider", provider)
		}
	}
}
