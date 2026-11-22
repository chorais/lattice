// Determination runtime provider equivalence tests (ECOS-F:7:2): identical
// seeds and identical requests produce byte-identical propose and determine
// outcome payloads — proposal provenance, basis verbatim carriage, trust and
// visibility contexts, governance transcription, canonical trust-posture
// ordering over a multi-record estate, and content-free denial postures —
// across Filesystem, SQLite and PostgreSQL. The outcome surface carries no
// timestamp (all instants are caller-supplied), so provider equivalence is
// measured as byte equality.
package determination_test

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
	assertionID       = "asrt-positive-001"
	relationshipID    = "fa-relationship-001"
	candidateClass    = "FF-EVOLUTION-CANDIDATE"
	governanceClass   = "FB-GOVERNANCE-RECORDS"
	evidenceClass     = "FF-EVOLUTION-EVIDENCE"
	trustPostureClass = "FB-TRUST-POSTURE-RECORD"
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
// with a usable resolution posture (Strong / lineage Full). The idOverride
// distinguishes postures for the multi-posture canonical-ordering case.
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
// realised subjects, one evidence record per subject, a matched usable trust
// posture, and the Mesh-classified denial subject.
func seedPopulated(t *testing.T, st store.Store) {
	t.Helper()
	for _, doc := range [][]byte{
		readFixture(t, "assertion-positive-full.yaml"),
		readFixture(t, "fa-relationship-positive-full.yaml"),
		evidenceFor(t, "FA-ASSERTION", assertionID, ""),
		evidenceFor(t, "FA-RELATIONSHIP", relationshipID, "ff-evolution-evidence-002"),
		evidenceFor(t, "FA-ASSERTION", "asrt-mesh-001", "ff-evolution-evidence-003"),
		trustPostureFor(t, assertionID, ""),
		meshAssertionDoc(t),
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
	b.WriteString("      target_class: " + evidenceClass + "\n")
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

// TestDeterminationProviderEquivalence: the same seeds and the same requests
// produce byte-identical outcome payloads across all three certified
// providers — including the proposal provenance and verbatim basis carriage,
// the governance transcription, the multi-posture trust estate ordering, and
// every content-free denial posture. The subject-class gate fails closed with
// the same ET-1 classification on every provider.
func TestDeterminationProviderEquivalence(t *testing.T) {
	pe, err := determination.NewProposeExecutor()
	if err != nil {
		t.Fatalf("new propose executor: %v", err)
	}
	de, err := determination.NewDetermineExecutor()
	if err != nil {
		t.Fatalf("new determine executor: %v", err)
	}

	type step struct {
		name    string
		request []byte
		exec    func(st store.Store, request []byte) ([]byte, error)
		gate    bool
	}
	steps := []step{
		// The positive propose runs first: it persists the candidate the
		// determine step dispositions (the estate is identical on every
		// provider, so the recorded artefact is identical too).
		{"propose-assertion", proposeRequestDoc("prp-eq-001", "FA-ASSERTION", assertionID,
			"Authorised", "ff-evolution-evidence-001", "ff-evolution-candidate-eq-001"),
			func(st store.Store, r []byte) ([]byte, error) { return pe.Execute(st, r) }, false},
		{"propose-relationship", proposeRequestDoc("prp-eq-002", "FA-RELATIONSHIP", relationshipID,
			"Evidenced", "ff-evolution-evidence-002", "ff-evolution-candidate-eq-002"),
			func(st store.Store, r []byte) ([]byte, error) { return pe.Execute(st, r) }, false},
		{"determine", determineRequestDoc("det-eq-001", "ff-evolution-candidate-eq-001", "fb-governance-records-eq-001"),
			func(st store.Store, r []byte) ([]byte, error) { return de.Execute(st, r) }, false},
		{"subject-absent", proposeRequestDoc("prp-eq-003", "FA-ASSERTION", "asrt-absent-999",
			"Authorised", "ff-evolution-evidence-001", "ff-evolution-candidate-eq-003"),
			func(st store.Store, r []byte) ([]byte, error) { return pe.Execute(st, r) }, false},
		{"evidence-absent", proposeRequestDoc("prp-eq-004", "FA-ASSERTION", assertionID,
			"Authorised", "ff-evolution-evidence-absent", "ff-evolution-candidate-eq-004"),
			func(st store.Store, r []byte) ([]byte, error) { return pe.Execute(st, r) }, false},
		{"proposal-absent", determineRequestDoc("det-eq-002", "ff-evolution-candidate-absent", "fb-governance-records-eq-002"),
			func(st store.Store, r []byte) ([]byte, error) { return de.Execute(st, r) }, false},
		{"visibility-denied", proposeRequestDoc("prp-eq-005", "FA-ASSERTION", "asrt-mesh-001",
			"Authorised", "ff-evolution-evidence-003", "ff-evolution-candidate-eq-005"),
			func(st store.Store, r []byte) ([]byte, error) { return pe.Execute(st, r) }, false},
		{"subject-class-gate", proposeRequestDoc("prp-eq-006", "FA-COLLECTION", "x-1",
			"Authorised", "ff-evolution-evidence-001", "ff-evolution-candidate-eq-006"),
			func(st store.Store, r []byte) ([]byte, error) { return pe.Execute(st, r) }, true},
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
					// The register-derived subject-class gate fails closed
					// with the same ET-1 structural classification on every
					// provider.
					if err == nil || !strings.Contains(err.Error(), "E-REF-TYPING") {
						t.Fatalf("%s: subject-class gate did not fail closed on %s: %v", s.name, provider, err)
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

// TestDeterminationCrossProviderTrustOrdering: the canonical trust-posture
// ordering of a multi-posture estate agrees across providers — two matched
// usable postures against one subject resolve Strong with matched 2 in the
// singular store-comparator order on every certified provider.
func TestDeterminationCrossProviderTrustOrdering(t *testing.T) {
	pe, err := determination.NewProposeExecutor()
	if err != nil {
		t.Fatalf("new propose executor: %v", err)
	}
	req := proposeRequestDoc("prp-eq-order-001", "FA-ASSERTION", assertionID,
		"Authorised", "ff-evolution-evidence-001", "ff-evolution-candidate-eq-order-001")
	var reference string
	for _, provider := range []string{"filesystem", "sqlite", "postgres"} {
		st := openProvider(t, provider)
		seedDoc(t, st, readFixture(t, "assertion-positive-full.yaml"))
		seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
		seedDoc(t, st, trustPostureFor(t, assertionID, ""))
		seedDoc(t, st, trustPostureFor(t, assertionID, "fb-trust-posture-record-002"))
		payload, err := pe.Execute(st, req)
		if err != nil {
			t.Fatalf("%s: propose execution: %v", provider, err)
		}
		// The trust context region carries the matched/evaluated tallies and
		// the resolved level; compare the payload region verbatim across
		// providers (byte determinism).
		marker := "trust:\n"
		idx := bytes.Index(payload, []byte(marker))
		if idx < 0 {
			t.Fatalf("%s: trust context absent from payload", provider)
		}
		trust := payload[idx : idx+200]
		if reference == "" {
			reference = string(trust)
			continue
		}
		if string(trust) != reference {
			t.Fatalf("%s: trust ordering diverged:\nfilesystem:\n%s\n%s:\n%s",
				provider, reference, provider, trust)
		}
	}
}
