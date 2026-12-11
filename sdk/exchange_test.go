// Knowledge exchange acceptance tests (AT-1 cross-surface parity: CLI
// exports import through the SDK and vice versa; manifest structural
// parity between surfaces over identical estates; AT-3 governance: the
// agreement gate refuses unmatched imports; AT-5 traceability: every
// accepted entry carries lineage continuation and a governance record).
package sdk

import (
	"strings"
	"testing"
)

const (
	exchangeSteward   = "steward-alpha"
	exchangeAgreement = "AGREEMENT-SDK-01"
)

// TestSDKExchangeCrossSurfaceParity — AT-1: a CLI export imports through
// the SDK and an SDK export imports through the CLI: the exchange fabric
// is one capability with two surfaces, not two behaviours.
func TestSDKExchangeCrossSurfaceParity(t *testing.T) {
	// CLI export → SDK import.
	src := newEstate(t)
	point1 := t.TempDir()
	mustExchange(t, "-mode", "export", "-provider", "filesystem", "-root", src,
		"-class", "FA-ASSERTION", "-exchange-point", point1,
		"-steward", exchangeSteward, "-agreement", exchangeAgreement)

	target := openSession(t, t.TempDir())
	report, err := target.ExchangeImport(ExchangeImportOptions{
		ExchangePoint: point1,
		Steward:       exchangeSteward,
		Agreement:     exchangeAgreement,
	})
	if err != nil {
		t.Fatalf("sdk import of CLI export: %v", err)
	}
	assertAcceptedReport(t, report, 3)
	// The imported identity is queryable through the SDK.
	st, err := target.ObjectQuery("assertion://A2", false)
	if err != nil || st.State != "ACTIVE" {
		t.Fatalf("CLI-exported record must be ACTIVE after SDK import: %+v err %v", st, err)
	}

	// SDK export → CLI import.
	sdkSrc := openSession(t, newEstate(t))
	point2 := t.TempDir()
	manifest, err := sdkSrc.ExchangeExport(ExchangeExportOptions{
		Class:         "FA-ASSERTION",
		ExchangePoint: point2,
		Steward:       exchangeSteward,
		Agreement:     exchangeAgreement,
	})
	if err != nil {
		t.Fatalf("sdk export: %v", err)
	}
	if len(manifest.Exported) != 3 {
		t.Fatalf("estate export must carry three entries: %+v", manifest)
	}

	cliTarget := t.TempDir()
	mustExchange(t, "-mode", "import", "-provider", "filesystem", "-root", cliTarget,
		"-exchange-point", point2, "-steward", exchangeSteward,
		"-agreement", exchangeAgreement, "-report", point2+"/import-report.yaml")
	cliQuery := mustCLI(t, "assertion", "query", "A1",
		"--provider", "filesystem", "--location", cliTarget)
	if !strings.Contains(cliQuery, "state=ACTIVE") {
		t.Fatalf("SDK-exported record must be ACTIVE after CLI import: %s", cliQuery)
	}
}

// newEstateNamed builds the standard fixture estate at a declared root
// (the CLI-only variant of newEstate for estates the exchange CLI opens).
func newEstateNamed(t *testing.T, root string) {
	t.Helper()
	for _, id := range []string{"A1", "A2", "A3"} {
		mustCLI(t, "assertion", "create", id,
			"--statement", "SDK acceptance evidence statement "+id,
			"--purpose", "sdk acceptance estate",
			"--provider", "filesystem", "--location", root)
	}
	mustCLI(t, "perspective", "create", "P1",
		"--purpose", "sdk acceptance perspective",
		"--provider", "filesystem", "--location", root)
	for _, id := range []string{"L1", "L2"} {
		mustCLI(t, "lens", "create", id,
			"--purpose", "sdk acceptance lens "+id,
			"--provider", "filesystem", "--location", root)
	}
}

// assertAcceptedReport asserts the AT-5 traceability posture: every entry
// accepted, every accepted entry carrying lineage continuation and a
// governance record, and the declared entry count.
func assertAcceptedReport(t *testing.T, report ImportReport, wantAccepted int) {
	t.Helper()
	accepted := 0
	for _, e := range report.Entries {
		if e.Outcome != "accepted" {
			t.Fatalf("unexpected refusal in acceptance assertion: %+v", e)
		}
		accepted++
		if e.LineageContinuation == "" {
			t.Fatalf("AT-5: accepted entry %s must carry lineage continuation: %+v", e.Record, e)
		}
		if e.GovernanceRecord == "" {
			t.Fatalf("AT-5: accepted entry %s must carry a governance record: %+v", e.Record, e)
		}
		if e.PersistedRef == "" {
			t.Fatalf("accepted entry %s must name its persisted reference: %+v", e.Record, e)
		}
	}
	if accepted != wantAccepted {
		t.Fatalf("accepted entries = %d, want %d", accepted, wantAccepted)
	}
	if !report.AgreementMatched {
		t.Fatalf("matched agreement must be disclosed: %+v", report)
	}
}

// mustExchange runs one lattice-exchange command and fails the test on
// non-zero exit (note: per-entry import refusals still exit 0 — the report
// is the outcome of record).
func mustExchange(t *testing.T, args ...string) {
	t.Helper()
	_, errb, code := runExchange(t, args...)
	if code != 0 {
		t.Fatalf("lattice-exchange %v: exit %d: %s", args, code, errb)
	}
}

// TestSDKExchangeManifestParity — AT-1: SDK and CLI exports over identical
// estates produce structurally identical manifests (identical modulo the
// execution timestamp): same stewards, agreement, alignment, register
// revision, and the same exported rows down to the artefact digests.
func TestSDKExchangeManifestParity(t *testing.T) {
	rootA := newEstate(t)
	rootB := newEstateNamedRoot(t)

	pointA := t.TempDir()
	mustExchange(t, "-mode", "export", "-provider", "filesystem", "-root", rootA,
		"-class", "FA-ASSERTION", "-exchange-point", pointA,
		"-steward", exchangeSteward, "-agreement", exchangeAgreement)

	s := openSession(t, rootB)
	pointB := t.TempDir()
	sdkManifest, err := s.ExchangeExport(ExchangeExportOptions{
		Class:         "FA-ASSERTION",
		ExchangePoint: pointB,
		Steward:       exchangeSteward,
		Agreement:     exchangeAgreement,
	})
	if err != nil {
		t.Fatalf("sdk export: %v", err)
	}

	cliManifest, err := ReadExchangeManifest(pointA)
	if err != nil {
		t.Fatalf("read CLI manifest: %v", err)
	}

	compareManifests(t, cliManifest, sdkManifest)

	// The SDK manifest reader reads the SDK-written point identically.
	sdkRead, err := ReadExchangeManifest(pointB)
	if err != nil {
		t.Fatalf("read SDK manifest: %v", err)
	}
	compareManifests(t, sdkManifest, sdkRead)
}

// newEstateNamedRoot is newEstateNamed with its own temp root.
func newEstateNamedRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	newEstateNamed(t, root)
	return root
}

// compareManifests asserts manifest equality modulo the execution
// timestamp (CreatedAt is per-execution by design).
func compareManifests(t *testing.T, a, b Manifest) {
	t.Helper()
	if a.ManifestVersion != b.ManifestVersion ||
		a.OriginSteward != b.OriginSteward ||
		a.AgreementReference != b.AgreementReference ||
		a.AlignmentLevel != b.AlignmentLevel ||
		a.AlignmentName != b.AlignmentName ||
		a.RegisterRevision != b.RegisterRevision {
		t.Fatalf("manifest posture divergence:\nCLI: %+v\nSDK: %+v", a, b)
	}
	if a.CreatedAt == "" || b.CreatedAt == "" {
		t.Fatalf("both manifests must carry their execution timestamps")
	}
	if len(a.Exported) != len(b.Exported) {
		t.Fatalf("exported row divergence: %d vs %d", len(a.Exported), len(b.Exported))
	}
	for i := range a.Exported {
		if a.Exported[i] != b.Exported[i] {
			t.Fatalf("exported row %d divergence:\n%+v\n%+v", i, a.Exported[i], b.Exported[i])
		}
	}
	if len(a.Refused) != len(b.Refused) {
		t.Fatalf("refused row divergence: %d vs %d", len(a.Refused), len(b.Refused))
	}
}

// TestSDKExchangeAgreementGate — AT-3: an importing steward whose declared
// agreement does not match the manifest is refused per entry: nothing is
// admitted silently, the report discloses every refusal, and the CLI
// surface behaves identically (exit 0 with refused rows — the report is
// the outcome of record).
func TestSDKExchangeAgreementGate(t *testing.T) {
	src := newEstate(t)
	point := t.TempDir()
	mustExchange(t, "-mode", "export", "-provider", "filesystem", "-root", src,
		"-class", "FA-ASSERTION", "-exchange-point", point,
		"-steward", exchangeSteward, "-agreement", exchangeAgreement)

	// SDK import with a mismatched agreement.
	target := openSession(t, t.TempDir())
	report, err := target.ExchangeImport(ExchangeImportOptions{
		ExchangePoint: point,
		Steward:       exchangeSteward,
		Agreement:     "AGREEMENT-OTHER",
	})
	if err != nil {
		t.Fatalf("mismatched agreement must surface as per-entry refusals, not a surface error: %v", err)
	}
	if len(report.Entries) == 0 {
		t.Fatalf("mismatched agreement must produce a report with refusal entries")
	}
	for _, e := range report.Entries {
		if e.Outcome == "accepted" {
			t.Fatalf("AT-3: an entry must never be admitted under a mismatched agreement: %+v", e)
		}
		if e.Reason == "" {
			t.Fatalf("refusal entries must disclose their reason: %+v", e)
		}
	}
	// The agreement gate is a pre-admission whole-run refusal (WSF-D4 §4.2):
	// it discloses the agreement reason and carries no AuthorityTrust failure
	// class — that is the runtime's honest posture, mirrored verbatim.
	if len(report.Entries) != 1 || report.Entries[0].FailureClass != "" {
		t.Fatalf("agreement gate must be one pre-admission refusal without a failure class: %+v", report.Entries)
	}
	if report.AgreementMatched {
		t.Fatalf("mismatched agreement must be disclosed: %+v", report)
	}
	// Nothing leaked into the estate.
	if _, err := target.ObjectQuery("assertion://A1", false); err == nil || !IsET2(err) {
		t.Fatalf("refused import must leave the estate untouched: %v", err)
	}

	// CLI parity: the same mismatched import through the CLI exits 0 with
	// refused rows (a fresh estate — everything is refused at the gate).
	cliTarget := t.TempDir()
	stdout, _, code := runExchange(t, "-mode", "import", "-provider", "filesystem",
		"-root", cliTarget, "-exchange-point", point, "-steward", exchangeSteward,
		"-agreement", "AGREEMENT-OTHER", "-report", point+"/import-report-cli.yaml")
	if code != 0 {
		t.Fatalf("CLI mismatched import must exit 0 with refused rows")
	}
	if !strings.Contains(stdout, "refused") || strings.Contains(stdout, "0 refused of 0") {
		t.Fatalf("CLI mismatched import must disclose refusals: %s", stdout)
	}
	// The CLI estate is untouched too.
	_, stderr, qcode := runCLI(t, "query", "assertion://A1",
		"--provider", "filesystem", "--location", cliTarget)
	if qcode == 0 || !strings.Contains(stderr, "NOT FOUND") {
		t.Fatalf("CLI refused import must leave the estate untouched")
	}
}
