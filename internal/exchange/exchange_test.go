package exchange

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/chorais/lattice/internal/registry"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
)

const fixtureAssertion = "../../tests/fixtures/generated/assertion-positive-full.yaml"

func mustFS(t *testing.T, root string) store.Store {
	t.Helper()
	st, err := fs.Open(root)
	if err != nil {
		t.Fatalf("open fs store %s: %v", root, err)
	}
	return st
}

func mustPersist(t *testing.T, st store.Store, doc []byte) store.RecordRef {
	t.Helper()
	ref, err := st.Persist(doc)
	if err != nil {
		t.Fatalf("persist: %v", err)
	}
	return ref
}

// TestExportImportRoundTrip realises the Model-1 happy path over two
// independent filesystem stores: export through the origin gate, import
// with receiver-side gate evaluation, provenance extension and admission
// governance recording.
func TestExportImportRoundTrip(t *testing.T) {
	dir := t.TempDir()
	point := filepath.Join(dir, "exchange-point")
	stA := mustFS(t, filepath.Join(dir, "a"))
	stB := mustFS(t, filepath.Join(dir, "b"))

	fixture, err := os.ReadFile(fixtureAssertion)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	ref := mustPersist(t, stA, fixture)

	manifest, err := Export(ExportOptions{
		Store: stA, Class: "FA-ASSERTION", ExchangePoint: point,
		Steward: "steward-a", Agreement: "agreement-lrv2-model-1",
		Now: fixedClock,
	})
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if len(manifest.Exported) != 1 || len(manifest.Refused) != 0 {
		t.Fatalf("manifest = %d exported, %d refused; want 1, 0", len(manifest.Exported), len(manifest.Refused))
	}
	entry := manifest.Exported[0]
	if entry.ArtefactID != ref.ID || entry.ArtefactClass != ref.Class {
		t.Fatalf("entry identity = %s/%s, want %s/%s", entry.ArtefactClass, entry.ArtefactID, ref.Class, ref.ID)
	}
	if entry.ArtefactSHA256 == "" || entry.Record == "" {
		t.Fatalf("entry digest/record empty: %+v", entry)
	}

	// Exchange point layout: manifest, one exchange record, one artefact.
	for _, f := range []string{"manifest.yaml", entry.ExchangeFile, entry.ArtefactFile} {
		if _, err := os.Stat(filepath.Join(point, f)); err != nil {
			t.Fatalf("exchange point missing %s: %v", f, err)
		}
	}

	report, err := Import(ImportOptions{
		Store: stB, ExchangePoint: point, Steward: "steward-b",
		Agreement: "agreement-lrv2-model-1", Now: fixedClock,
	})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if !report.AgreementMatched || len(report.Entries) != 1 || report.Entries[0].Outcome != "accepted" {
		t.Fatalf("import report = %+v", report)
	}
	got := report.Entries[0]
	if got.PersistedRef != ref.Class+"/"+ref.ID || got.LineageContinuation == "" {
		t.Fatalf("accepted entry = %+v", got)
	}
	if got.GovernanceRecord == "" {
		t.Fatalf("no admission governance record persisted")
	}

	// Receiver estate: the artefact is present with extended provenance.
	ids, err := stB.Enumerate("FA-ASSERTION")
	if err != nil || len(ids) != 1 || ids[0].ID != ref.ID {
		t.Fatalf("receiver enumeration = %v (err %v)", ids, err)
	}
	imported, err := stB.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve imported: %v", err)
	}
	var obj struct {
		Object struct {
			Authority map[string]string `yaml:"Authority"`
		} `yaml:"object"`
	}
	if err := yaml.Unmarshal(imported, &obj); err != nil {
		t.Fatalf("parse imported: %v", err)
	}
	// KEM §10 extend-never-replace: pre-existing keys preserved, exchange
	// lineage appended.
	for k, want := range map[string]string{
		"regime":               "organisational",
		"authority_ref":        "ECOS-F",
		"origin_steward":       "steward-a",
		"exchange_record":      entry.Record,
		"exchange_agreement":   "agreement-lrv2-model-1",
		"lineage_continuation": got.LineageContinuation,
	} {
		if obj.Object.Authority[k] != want {
			t.Fatalf("imported Authority[%q] = %q, want %q", k, obj.Object.Authority[k], want)
		}
	}

	// Governance estate: one admission record, Acceptance/Visibility.
	gov, err := stB.Enumerate("FB-GOVERNANCE-RECORDS")
	if err != nil || len(gov) != 1 {
		t.Fatalf("governance enumeration = %v (err %v)", gov, err)
	}
	var govDoc struct {
		Object struct {
			Id                  string `yaml:"Id"`
			AuthorityClass      string `yaml:"Authority Class"`
			GoverningInstrument string `yaml:"Governing Instrument"`
		} `yaml:"object"`
	}
	raw, err := stB.Retrieve(gov[0])
	if err != nil {
		t.Fatalf("retrieve governance record: %v", err)
	}
	if err := yaml.Unmarshal(raw, &govDoc); err != nil {
		t.Fatalf("parse governance record: %v", err)
	}
	if govDoc.Object.Id != "govrec-import-"+entry.Record ||
		govDoc.Object.AuthorityClass != "Acceptance" ||
		govDoc.Object.GoverningInstrument != "Visibility" {
		t.Fatalf("governance record = %+v", govDoc.Object)
	}

	// Write-once report surface.
	if _, err := os.Stat(filepath.Join(point, "import-report.yaml")); err != nil {
		t.Fatalf("import report missing: %v", err)
	}
}

// TestExportRefusesUnreadableArtefact exercises the origin refusal path
// with a stub store whose artefact cannot be retrieved: the refusal is
// recorded in the manifest (FAILURE EVIDENCE) and nothing is exported.
func TestExportRefusesUnreadableArtefact(t *testing.T) {
	dir := t.TempDir()
	point := filepath.Join(dir, "exchange-point")

	st := &stubStore{}
	manifest, err := Export(ExportOptions{
		Store: st, Class: "FA-ASSERTION", ExchangePoint: point,
		Steward: "steward-a", Agreement: "agreement-lrv2-model-1",
		Now: fixedClock,
	})
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if len(manifest.Exported) != 0 || len(manifest.Refused) != 1 {
		t.Fatalf("manifest = %d exported, %d refused; want 0, 1", len(manifest.Exported), len(manifest.Refused))
	}
	r := manifest.Refused[0]
	if r.Reason != ReasonPersist {
		t.Fatalf("refusal reason = %q, want %q", r.Reason, ReasonPersist)
	}
	// Nothing crossed the boundary: no artefact file exists.
	entries, err := os.ReadDir(point)
	if err != nil {
		t.Fatalf("read point: %v", err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".artefact.yaml") {
			t.Fatalf("refused artefact was exported: %s", e.Name())
		}
	}
}

// TestImportRefusesUnestablishableOrigin realises receiver-side admission
// (trust remains local, ADR-0157 D-5): an artefact whose Authority mapping
// is layer-1 valid but vacuous is gate-refused at import (FF-3/PR-1), the
// refusal is governed as Review/Challenge, and nothing is persisted.
func TestImportRefusesUnestablishableOrigin(t *testing.T) {
	dir := t.TempDir()
	point := filepath.Join(dir, "exchange-point")
	stB := mustFS(t, filepath.Join(dir, "b"))

	fixture, err := os.ReadFile(fixtureAssertion)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	// Vacuous Authority mapping: layer-1 valid, Layer A refused (the
	// canonical refusal trick of the accepted gate test suite).
	vacuous := strings.Replace(string(fixture),
		"    regime: organisational\n    authority_ref: ECOS-F",
		"    regime: \"\"\n    authority_ref: \"\"", 1)
	if vacuous == string(fixture) {
		t.Fatalf("vacuous substitution did not apply")
	}
	composePoint(t, point, []byte(vacuous), "asrt-positive-001")

	report, err := Import(ImportOptions{
		Store: stB, ExchangePoint: point, Steward: "steward-b",
		Agreement: "agreement-lrv2-model-1", Now: fixedClock,
	})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if len(report.Entries) != 1 || report.Entries[0].Outcome != "refused" ||
		report.Entries[0].Reason != ReasonGate {
		t.Fatalf("import report = %+v, want single gate refusal", report)
	}
	if report.Entries[0].FailureClass != "FF-3" || report.Entries[0].ElementID != "PR-1" {
		t.Fatalf("gate refusal = %s/%s, want FF-3/PR-1",
			report.Entries[0].FailureClass, report.Entries[0].ElementID)
	}
	ids, _ := stB.Enumerate("FA-ASSERTION")
	if len(ids) != 0 {
		t.Fatalf("receiver admitted unestablishable origin: %v", ids)
	}
	// The refusal is governed: a Review/Challenge record exists.
	gov, _ := stB.Enumerate("FB-GOVERNANCE-RECORDS")
	if len(gov) != 1 {
		t.Fatalf("refusal not governed: %d governance records", len(gov))
	}
}

// composePoint hand-composes a minimal valid exchange point around an
// arbitrary artefact document: manifest, exchange record, artefact file.
// Used to reach the receiver-side gate with documents that a gated origin
// estate could not have persisted (admission gates at persist).
func composePoint(t *testing.T, point string, artefact []byte, id string) {
	t.Helper()
	if err := os.MkdirAll(point, 0o755); err != nil {
		t.Fatalf("mkdir point: %v", err)
	}
	summary := sha256.Sum256(artefact)
	digest := hex.EncodeToString(summary[:])
	const record = "XCHG-001"
	artefactFile := id + ".artefact.yaml"
	exchangeFile := record + ".exchange.yaml"
	rec := ExchangeRecord{
		RecordVersion: RecordVersion, Record: record,
		ArtefactClass: "FA-ASSERTION", ArtefactID: id,
		ArtefactFile: artefactFile, ArtefactSHA256: digest,
		ExchangeMode:       ExchangeModeImport,
		AlignmentLevel:     AlignmentGovernanceEquivalenceLevel,
		AlignmentName:      AlignmentGovernanceEquivalenceName,
		AgreementReference: "agreement-lrv2-model-1",
		OriginSteward:      "steward-a", AdmissionAt: fixedClock().Format(time.RFC3339),
		LifecyclePosition: LifecycleActive, ReplayReference: "manifest.yaml",
		ExportedAt: fixedClock().Format(time.RFC3339),
	}
	write := func(name string, doc []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(point, name), doc, 0o644); err != nil {
			t.Fatalf("compose %s: %v", name, err)
		}
	}
	write(artefactFile, artefact)
	recDoc, err := yaml.Marshal(&rec)
	if err != nil {
		t.Fatalf("marshal record: %v", err)
	}
	write(exchangeFile, recDoc)
	man := Manifest{
		ManifestVersion: ManifestVersion, OriginSteward: "steward-a",
		AgreementReference: "agreement-lrv2-model-1",
		AlignmentLevel:     AlignmentGovernanceEquivalenceLevel,
		AlignmentName:      AlignmentGovernanceEquivalenceName,
		CreatedAt:          fixedClock().Format(time.RFC3339), RegisterRevision: registry.RegisterRevision,
		Exported: []ManifestEntry{{
			Record: record, ArtefactClass: "FA-ASSERTION", ArtefactID: id,
			ArtefactFile: artefactFile, ArtefactSHA256: digest, ExchangeFile: exchangeFile,
		}}, Refused: []ManifestRefusal{},
	}
	manDoc, err := yaml.Marshal(&man)
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	write("manifest.yaml", manDoc)
}

// stubStore is a store.Store whose single enumerated artefact cannot be
// retrieved: it exercises the origin refusal recording path.
type stubStore struct{}

func (s *stubStore) Capabilities() store.Capabilities {
	return store.Capabilities{SupportsEnumeration: true}
}
func (s *stubStore) Persist(doc []byte) (store.RecordRef, error) {
	return store.RecordRef{}, store.ET1("persist", "", "", "stub")
}
func (s *stubStore) Retrieve(ref store.RecordRef) ([]byte, error) {
	return nil, store.ET2("retrieve", "stub: artefact unreadable")
}
func (s *stubStore) Exists(ref store.RecordRef) (bool, error) { return false, nil }
func (s *stubStore) Enumerate(class string) ([]store.RecordRef, error) {
	return []store.RecordRef{{Class: class, ID: "asrt-positive-001"}}, nil
}

// TestImportRefusesCorruptedArtefact realises integrity refusal: an
// artefact tampered with between export and import fails digest
// verification, is refused, and the refusal is governed.
func TestImportRefusesCorruptedArtefact(t *testing.T) {
	dir := t.TempDir()
	point := filepath.Join(dir, "exchange-point")
	stA := mustFS(t, filepath.Join(dir, "a"))
	stB := mustFS(t, filepath.Join(dir, "b"))

	fixture, err := os.ReadFile(fixtureAssertion)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	mustPersist(t, stA, fixture)
	if _, err := Export(ExportOptions{
		Store: stA, Class: "FA-ASSERTION", ExchangePoint: point,
		Steward: "steward-a", Agreement: "agreement-lrv2-model-1", Now: fixedClock,
	}); err != nil {
		t.Fatalf("export: %v", err)
	}

	// Tamper: append a byte to the artefact file inside the exchange point.
	artefact := filepath.Join(point, "asrt-positive-001.artefact.yaml")
	doc, err := os.ReadFile(artefact)
	if err != nil {
		t.Fatalf("read artefact: %v", err)
	}
	if err := os.WriteFile(artefact, append(doc, '\n'), 0o644); err != nil {
		t.Fatalf("tamper artefact: %v", err)
	}

	report, err := Import(ImportOptions{
		Store: stB, ExchangePoint: point, Steward: "steward-b",
		Agreement: "agreement-lrv2-model-1", Now: fixedClock,
	})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if len(report.Entries) != 1 || report.Entries[0].Outcome != "refused" ||
		report.Entries[0].Reason != ReasonIntegrity {
		t.Fatalf("import report = %+v, want single integrity refusal", report)
	}
	// The artefact never entered the receiver estate.
	ids, _ := stB.Enumerate("FA-ASSERTION")
	if len(ids) != 0 {
		t.Fatalf("receiver admitted tampered artefact: %v", ids)
	}
	// But the refusal is governed: a Review/Challenge record exists.
	gov, _ := stB.Enumerate("FB-GOVERNANCE-RECORDS")
	if len(gov) != 1 {
		t.Fatalf("refusal not governed: %d governance records", len(gov))
	}
}

// TestImportRefusesAgreementMismatch realises WSF-D4 §4.2: a receiver
// presenting a different agreement reference refuses the whole run, fail
// closed, persisting nothing.
func TestImportRefusesAgreementMismatch(t *testing.T) {
	dir := t.TempDir()
	point := filepath.Join(dir, "exchange-point")
	stA := mustFS(t, filepath.Join(dir, "a"))
	stB := mustFS(t, filepath.Join(dir, "b"))

	fixture, err := os.ReadFile(fixtureAssertion)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	mustPersist(t, stA, fixture)
	if _, err := Export(ExportOptions{
		Store: stA, Class: "FA-ASSERTION", ExchangePoint: point,
		Steward: "steward-a", Agreement: "agreement-lrv2-model-1", Now: fixedClock,
	}); err != nil {
		t.Fatalf("export: %v", err)
	}

	report, err := Import(ImportOptions{
		Store: stB, ExchangePoint: point, Steward: "steward-b",
		Agreement: "some-other-agreement", Now: fixedClock,
	})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if report.AgreementMatched || len(report.Entries) != 1 ||
		report.Entries[0].Reason != ReasonAgreement {
		t.Fatalf("import report = %+v, want agreement refusal", report)
	}
	for _, class := range []string{"FA-ASSERTION", "FB-GOVERNANCE-RECORDS"} {
		ids, _ := stB.Enumerate(class)
		if len(ids) != 0 {
			t.Fatalf("mismatched-agreement run persisted %s: %v", class, ids)
		}
	}
}

// TestWriteOnceRefusesCollision realises the evidence-surface discipline:
// a second export into the same point is refused, never overwritten.
func TestWriteOnceRefusesCollision(t *testing.T) {
	dir := t.TempDir()
	point := filepath.Join(dir, "exchange-point")
	stA := mustFS(t, filepath.Join(dir, "a"))

	fixture, err := os.ReadFile(fixtureAssertion)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	mustPersist(t, stA, fixture)
	opts := ExportOptions{
		Store: stA, Class: "FA-ASSERTION", ExchangePoint: point,
		Steward: "steward-a", Agreement: "agreement-lrv2-model-1", Now: fixedClock,
	}
	if _, err := Export(opts); err != nil {
		t.Fatalf("first export: %v", err)
	}
	if _, err := Export(opts); err == nil {
		t.Fatalf("second export into same point succeeded; want write-once refusal")
	} else if !store.IsET1(err) {
		t.Fatalf("collision error not ET-1: %v", err)
	}
}

// TestExtendAuthorityPreserves tests the extend-never-replace discipline
// directly, including refusal when no Authority mapping is declared.
func TestExtendAuthorityPreserves(t *testing.T) {
	fixture, err := os.ReadFile(fixtureAssertion)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	extended, err := extendAuthority(fixture, map[string]string{
		"origin_steward": "steward-a", "lineage_continuation": "abc123",
	})
	if err != nil {
		t.Fatalf("extend: %v", err)
	}
	var obj struct {
		Object struct {
			Authority map[string]string `yaml:"Authority"`
		} `yaml:"object"`
	}
	if err := yaml.Unmarshal(extended, &obj); err != nil {
		t.Fatalf("parse extended: %v", err)
	}
	if obj.Object.Authority["regime"] != "organisational" ||
		obj.Object.Authority["origin_steward"] != "steward-a" {
		t.Fatalf("extended authority = %+v", obj.Object.Authority)
	}

	// No Authority mapping → refuse (provenance extended only where
	// genuinely declared).
	bare := "revision: 18\ntype: FA-ASSERTION\nobject:\n  Id: x\n"
	if _, err := extendAuthority([]byte(bare), map[string]string{"k": "v"}); err == nil {
		t.Fatalf("extended artefact with no Authority mapping")
	}
}

// fixedClock pins the evidence clock: deterministic admission and audit
// timestamps across every test run.
func fixedClock() time.Time { return time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC) }
