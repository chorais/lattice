// Knowledge Exchange SDK surface (approved OUTCOME-B capabilities:
// Exchange Export, Exchange Import).
//
// Governed knowledge exchange between stewards, exactly as realised in the
// accepted OUV-4 Model-1 Exchange Fabric and exercised by the canonical
// exchange example (EX-EXCH): export refuses rather than degrades (every
// refusal is disclosed on the manifest); import matches the agreement,
// verifies integrity and admits through the Registry Mode path with lineage
// continuation and governance records carried per entry.
//
// The SDK mirrors are pure-data copies of the accepted manifest/report
// structures; no exchange semantics are re-implemented here (the SDK is a
// surface over the runtime, never a second runtime).
package sdk

import (
	"fmt"
	"time"

	"github.com/chorais/lattice/internal/exchange"
)

// ExchangeExportOptions declares a governed export execution.
type ExchangeExportOptions struct {
	// Class is the declared export class.
	Class string
	// ExchangePoint is the filesystem exchange point directory.
	ExchangePoint string
	// Steward is the exporting steward identity.
	Steward string
	// Agreement is the declared agreement reference.
	Agreement string
	// ReplayReference optionally overrides the manifest replay locator.
	ReplayReference string
	// Now optionally pins the manifest timestamp (replay determinism).
	// When nil the manifest carries the execution-time timestamp, exactly
	// as the CLI does.
	Now func() time.Time
}

// ExchangeImportOptions declares a governed import execution.
type ExchangeImportOptions struct {
	// ExchangePoint is the filesystem exchange point directory.
	ExchangePoint string
	// Steward is the importing steward identity.
	Steward string
	// Agreement is the importing steward's declared agreement reference.
	Agreement string
	// Report optionally names a report output path.
	Report string
	// Now optionally pins the report timestamp (replay determinism).
	Now func() time.Time
}

// ManifestEntry is the SDK mirror of one exported artefact row.
type ManifestEntry struct {
	Record         string
	ArtefactClass  string
	ArtefactID     string
	ArtefactFile   string
	ArtefactSHA256 string
	ExchangeFile   string
}

// ManifestRefusal is the SDK mirror of one refused export row. Export
// refuses rather than degrades: every refusal is disclosed, never silent.
type ManifestRefusal struct {
	Record        string
	ArtefactClass string
	ArtefactID    string
	Reason        string
	FailureClass  string
	ElementID     string
	Detail        string
}

// Manifest is the SDK mirror of the export manifest.
type Manifest struct {
	ManifestVersion    int
	OriginSteward      string
	AgreementReference string
	AlignmentLevel     int
	AlignmentName      string
	CreatedAt          string
	RegisterRevision   int
	Exported           []ManifestEntry
	Refused            []ManifestRefusal
}

// ImportEntry is the SDK mirror of one import outcome row. Lineage
// continuation and governance record disclosure ride every accepted entry
// (traceability gate, AT-5).
type ImportEntry struct {
	Record              string
	ArtefactClass       string
	ArtefactID          string
	Outcome             string // "accepted" | "refused"
	Reason              string
	FailureClass        string
	ElementID           string
	Detail              string
	LineageContinuation string
	PersistedRef        string
	GovernanceRecord    string
}

// ImportReport is the SDK mirror of the import report.
type ImportReport struct {
	ImportingSteward   string
	ExchangePoint      string
	OriginSteward      string
	AgreementReference string
	AgreementMatched   bool
	RegisterRevision   int
	CompletedAt        string
	Entries            []ImportEntry
}

// mirrorManifest converts the internal manifest into the SDK mirror.
func mirrorManifest(m exchange.Manifest) Manifest {
	out := Manifest{
		ManifestVersion:    m.ManifestVersion,
		OriginSteward:      m.OriginSteward,
		AgreementReference: m.AgreementReference,
		AlignmentLevel:     m.AlignmentLevel,
		AlignmentName:      m.AlignmentName,
		CreatedAt:          m.CreatedAt,
		RegisterRevision:   m.RegisterRevision,
	}
	for _, e := range m.Exported {
		out.Exported = append(out.Exported, ManifestEntry{
			Record:         e.Record,
			ArtefactClass:  e.ArtefactClass,
			ArtefactID:     e.ArtefactID,
			ArtefactFile:   e.ArtefactFile,
			ArtefactSHA256: e.ArtefactSHA256,
			ExchangeFile:   e.ExchangeFile,
		})
	}
	for _, r := range m.Refused {
		out.Refused = append(out.Refused, ManifestRefusal{
			Record:        r.Record,
			ArtefactClass: r.ArtefactClass,
			ArtefactID:    r.ArtefactID,
			Reason:        r.Reason,
			FailureClass:  r.FailureClass,
			ElementID:     r.ElementID,
			Detail:        r.Detail,
		})
	}
	return out
}

// mirrorImportReport converts the internal import report into the SDK mirror.
func mirrorImportReport(r exchange.ImportReport) ImportReport {
	out := ImportReport{
		ImportingSteward:   r.ImportingSteward,
		ExchangePoint:      r.ExchangePoint,
		OriginSteward:      r.OriginSteward,
		AgreementReference: r.AgreementReference,
		AgreementMatched:   r.AgreementMatched,
		RegisterRevision:   r.RegisterRevision,
		CompletedAt:        r.CompletedAt,
	}
	for _, e := range r.Entries {
		out.Entries = append(out.Entries, ImportEntry{
			Record:              e.Record,
			ArtefactClass:       e.ArtefactClass,
			ArtefactID:          e.ArtefactID,
			Outcome:             e.Outcome,
			Reason:              e.Reason,
			FailureClass:        e.FailureClass,
			ElementID:           e.ElementID,
			Detail:              e.Detail,
			LineageContinuation: e.LineageContinuation,
			PersistedRef:        e.PersistedRef,
			GovernanceRecord:    e.GovernanceRecord,
		})
	}
	return out
}

// ExchangeExport exports the declared class's records to the declared
// exchange point through the accepted exchange fabric, riding the session's
// runtime store. Refusals are disclosed on the manifest, never silent; a
// wholly refused export still yields a manifest (disclosure posture).
func (s *Session) ExchangeExport(opts ExchangeExportOptions) (Manifest, error) {
	m, err := exchange.Export(exchange.ExportOptions{
		Store:           s.rt.Store(),
		Class:           opts.Class,
		ExchangePoint:   opts.ExchangePoint,
		Steward:         opts.Steward,
		Agreement:       opts.Agreement,
		ReplayReference: opts.ReplayReference,
		Now:             opts.Now,
	})
	if err != nil {
		return Manifest{}, fmt.Errorf("sdk: exchange export: %w", err)
	}
	return mirrorManifest(m), nil
}

// ExchangeImport imports the declared exchange point through the accepted
// exchange fabric, riding the session's runtime store. Per-entry refusals
// are disclosed on the report; the report is always the outcome of record.
func (s *Session) ExchangeImport(opts ExchangeImportOptions) (ImportReport, error) {
	r, err := exchange.Import(exchange.ImportOptions{
		Store:         s.rt.Store(),
		ExchangePoint: opts.ExchangePoint,
		Steward:       opts.Steward,
		Agreement:     opts.Agreement,
		Report:        opts.Report,
		Now:           opts.Now,
	})
	if err != nil {
		return ImportReport{}, fmt.Errorf("sdk: exchange import: %w", err)
	}
	return mirrorImportReport(r), nil
}

// ReadExchangeManifest reads a manifest from a declared exchange point
// without opening a session — the SDK mirror of the exchange manifest read
// surface.
func ReadExchangeManifest(point string) (Manifest, error) {
	m, err := exchange.ReadManifest(point)
	if err != nil {
		return Manifest{}, fmt.Errorf("sdk: exchange manifest: %w", err)
	}
	return mirrorManifest(m), nil
}
