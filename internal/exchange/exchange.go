// Package exchange implements the Model-1 two-participant knowledge exchange
// fabric (LRV2 P2 realisation of WSF-D7-OD1 "IMPLEMENT IN LATTICE").
//
// Lineage (AC-LRV2-22): every capability here traces to an accepted WS-F
// design model, never to unexplained emergence:
//
//	WSF-D3 §4.2 — exchange record composition (artefact identity, exchange
//	              mode, alignment level, provenance extension, lifecycle
//	              position, replay reference);
//	WSF-D4 §3    — exchange modes (Import); §4.1 alignment levels
//	              (level 1, Governance Equivalence); §4.2 agreement
//	              references; §5 lifecycle positions (Active);
//	WSF-D5       — operational governance: admission decisions at both
//	              participants are evaluated through the accepted
//	              Tranche-15 Layer A authority-trust gate
//	              (internal/authoritytrust) and recorded as real
//	              FB-GOVERNANCE-RECORDS documents in the receiving
//	              participant's store. The gate is stateless by design
//	              ("conditions, never records"): this exchange layer does
//	              all recording, inventing no new contract class.
//	WSF-D6       — cross-service lineage: the exchange point is a
//	              write-once evidence surface; every artefact carries a
//	              sha256 integrity digest, and import extends (never
//	              replaces) the artefact's declared Authority provenance
//	              mapping (KEM §10 extend-never-replace) with the exchange
//	              lineage continuation, preserving evidence lineage
//	              (Tranche-15 foundation) across the service boundary.
//
// Exchange records are exchange-layer YAML documents living only in the
// declared filesystem exchange point. They are deliberately NOT store
// contract records: introducing a new contract class would be unexplained
// architecture (AC-LRV2-21). Admission decisions persist as real
// FB-GOVERNANCE-RECORDS documents.
//
// All exchange-point writes are write-once (ET-1 discipline on collision):
// an exchange point is an evidence surface, never a mutable workspace.
package exchange

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/chorais/lattice/internal/authoritytrust"
	"github.com/chorais/lattice/internal/registry"
	"github.com/chorais/lattice/internal/store"
)

// Canonical exchange-layer constants (WSF-D3 §4.2, WSF-D4 §4.1/§5).
const (
	// ExchangeModeImport is the exchange mode declared by composed records
	// (WSF-D4 §3). Model-1 exchange is one-way: A exports, B imports.
	ExchangeModeImport = "Import"
	// AlignmentGovernanceEquivalenceLevel and its name are the alignment
	// level Model-1 operates at (WSF-D4 §4.1): the participants agree the
	// exchanged artefact means the same thing under the same governance.
	AlignmentGovernanceEquivalenceLevel = 1
	AlignmentGovernanceEquivalenceName  = "Governance Equivalence"
	// LifecycleActive is the lifecycle position of an exchanged artefact
	// (WSF-D4 §5): it enters the receiving estate as a live record.
	LifecycleActive = "Active"
	// ManifestVersion is the exchange-point manifest format version.
	ManifestVersion = 1
	// RecordVersion is the exchange record format version.
	RecordVersion = 1
)

// Refusal reasons for exchange entries. These are exchange-layer refusal
// classes; authority-trust refusals additionally carry the accepted gate
// classes FF-3/FF-9 and chain element PR-1..PR-6 verbatim.
const (
	ReasonIntegrity = "integrity" // artefact digest mismatch
	ReasonEnvelope  = "envelope"  // artefact/record identity or structure mismatch
	ReasonAgreement = "agreement" // agreement reference mismatch
	ReasonGate      = "gate"      // Layer A authority-trust refusal
	ReasonCollision = "collision" // identity already present at receiver
	ReasonPersist   = "persist"   // receiving store refused the document
)

// ExchangeRecord is the per-artefact exchange document (WSF-D3 §4.2). It is
// an exchange-layer document, not a store contract record.
type ExchangeRecord struct {
	RecordVersion      int    `yaml:"record_version"`
	Record             string `yaml:"record"`
	ArtefactClass      string `yaml:"artefact_class"`
	ArtefactID         string `yaml:"artefact_id"`
	ArtefactFile       string `yaml:"artefact_file"`
	ArtefactSHA256     string `yaml:"artefact_sha256"`
	ExchangeMode       string `yaml:"exchange_mode"`
	AlignmentLevel     int    `yaml:"alignment_level"`
	AlignmentName      string `yaml:"alignment_name"`
	AgreementReference string `yaml:"agreement_reference"`
	OriginSteward      string `yaml:"origin_steward"`
	AdmissionAt        string `yaml:"admission_at"`
	LifecyclePosition  string `yaml:"lifecycle_position"`
	ReplayReference    string `yaml:"replay_reference"`
	ExportedAt         string `yaml:"exported_at"`
}

// ManifestEntry identifies one exported artefact inside the manifest.
type ManifestEntry struct {
	Record         string `yaml:"record"`
	ArtefactClass  string `yaml:"artefact_class"`
	ArtefactID     string `yaml:"artefact_id"`
	ArtefactFile   string `yaml:"artefact_file"`
	ArtefactSHA256 string `yaml:"artefact_sha256"`
	ExchangeFile   string `yaml:"exchange_file"`
}

// ManifestRefusal records an artefact the origin gate refused (FAILURE
// EVIDENCE per the P2 authorisation: captured, explained, governed,
// traceable — the refused artefact is NOT exported).
type ManifestRefusal struct {
	Record        string `yaml:"record"`
	ArtefactClass string `yaml:"artefact_class"`
	ArtefactID    string `yaml:"artefact_id"`
	Reason        string `yaml:"reason"`
	FailureClass  string `yaml:"failure_class,omitempty"`
	ElementID     string `yaml:"element_id,omitempty"`
	Detail        string `yaml:"detail"`
}

// Manifest is the exchange-point index: the single authoritative locator
// for an export run (write-once with the run it describes).
type Manifest struct {
	ManifestVersion    int               `yaml:"manifest_version"`
	OriginSteward      string            `yaml:"origin_steward"`
	AgreementReference string            `yaml:"agreement_reference"`
	AlignmentLevel     int               `yaml:"alignment_level"`
	AlignmentName      string            `yaml:"alignment_name"`
	CreatedAt          string            `yaml:"created_at"`
	RegisterRevision   int               `yaml:"register_revision"`
	Exported           []ManifestEntry   `yaml:"exported"`
	Refused            []ManifestRefusal `yaml:"refused"`
}

// ExportOptions selects the export run.
type ExportOptions struct {
	// Store is the origin participant's store surface.
	Store store.Store
	// Class is the contract class to export.
	Class string
	// ExchangePoint is the filesystem exchange-point directory.
	ExchangePoint string
	// Steward names the origin steward (WSF-D2 stewardship model).
	Steward string
	// Agreement is the agreement reference (WSF-D4 §4.2). The receiver
	// must present the identical reference or the import refuses whole.
	Agreement string
	// ReplayReference locates the replayable source of the export (WSF-D3
	// §4.2 replay reference, Tranche-15 replay doctrine). Empty defaults
	// to the manifest locator.
	ReplayReference string
	// Now overrides the clock (tests); nil means time.Now.
	Now func() time.Time
}

// Export enumerates the origin store for the declared class, evaluates every
// artefact through the Layer A authority-trust gate AT THE ORIGIN, and
// composes the exchange point: one artefact file, one exchange record and a
// single manifest per run. Gate-refused artefacts are recorded as manifest
// refusals and are NOT exported (FAILURE EVIDENCE discipline).
func Export(opts ExportOptions) (Manifest, error) {
	if opts.Store == nil {
		return Manifest{}, store.ET1("exchange-export", "", "", "no origin store")
	}
	if opts.Class == "" || opts.ExchangePoint == "" || opts.Steward == "" || opts.Agreement == "" {
		return Manifest{}, store.ET1("exchange-export", "", "",
			"export requires class, exchange point, steward and agreement")
	}
	if err := sanitiseID(opts.Class); err != nil {
		return Manifest{}, err
	}
	if err := os.MkdirAll(opts.ExchangePoint, 0o755); err != nil {
		return Manifest{}, fmt.Errorf("exchange: exchange point: %w", err)
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}

	refs, err := opts.Store.Enumerate(opts.Class)
	if err != nil {
		return Manifest{}, fmt.Errorf("exchange: enumerate %s: %w", opts.Class, err)
	}

	manifest := Manifest{
		ManifestVersion:    ManifestVersion,
		OriginSteward:      opts.Steward,
		AgreementReference: opts.Agreement,
		AlignmentLevel:     AlignmentGovernanceEquivalenceLevel,
		AlignmentName:      AlignmentGovernanceEquivalenceName,
		CreatedAt:          now().UTC().Format(time.RFC3339),
		RegisterRevision:   registry.RegisterRevision,
		Exported:           []ManifestEntry{},
		Refused:            []ManifestRefusal{},
	}

	for i, ref := range refs {
		record := fmt.Sprintf("XCHG-%03d", i+1)
		doc, err := opts.Store.Retrieve(ref)
		if err != nil {
			manifest.Refused = append(manifest.Refused, ManifestRefusal{
				Record: record, ArtefactClass: ref.Class, ArtefactID: ref.ID,
				Reason: ReasonPersist, Detail: err.Error(),
			})
			continue
		}
		// Layer A gate at the origin: admission conditions, never records.
		// The exchange layer records the outcome in the manifest.
		verdict := authoritytrust.Evaluate(doc)
		if !verdict.Accepted {
			manifest.Refused = append(manifest.Refused, ManifestRefusal{
				Record: record, ArtefactClass: ref.Class, ArtefactID: ref.ID,
				Reason: ReasonGate, FailureClass: verdict.FailureClass,
				ElementID: verdict.ElementID, Detail: verdict.Detail,
			})
			continue
		}
		if err := sanitiseID(ref.ID); err != nil {
			return Manifest{}, err
		}

		artefactFile := ref.ID + ".artefact.yaml"
		exchangeFile := record + ".exchange.yaml"
		summary := sha256.Sum256(doc)
		digest := hex.EncodeToString(summary[:])

		rec := ExchangeRecord{
			RecordVersion:      RecordVersion,
			Record:             record,
			ArtefactClass:      ref.Class,
			ArtefactID:         ref.ID,
			ArtefactFile:       artefactFile,
			ArtefactSHA256:     digest,
			ExchangeMode:       ExchangeModeImport,
			AlignmentLevel:     AlignmentGovernanceEquivalenceLevel,
			AlignmentName:      AlignmentGovernanceEquivalenceName,
			AgreementReference: opts.Agreement,
			OriginSteward:      opts.Steward,
			// AdmissionAt records when the origin gate admitted the
			// artefact (the origin side of the admission decision whose
			// receiver side is recorded as FB-GOVERNANCE-RECORDS at import).
			AdmissionAt:       manifest.CreatedAt,
			LifecyclePosition: LifecycleActive,
			ReplayReference:   opts.ReplayReference,
			ExportedAt:        manifest.CreatedAt,
		}
		if rec.ReplayReference == "" {
			rec.ReplayReference = "manifest.yaml"
		}

		// Write-once evidence discipline: artefact, exchange record, then
		// manifest last (the manifest locates the completed run).
		if err := writeOnce(filepath.Join(opts.ExchangePoint, artefactFile), doc); err != nil {
			return Manifest{}, err
		}
		recDoc, err := yaml.Marshal(&rec)
		if err != nil {
			return Manifest{}, fmt.Errorf("exchange: compose record %s: %w", record, err)
		}
		if err := writeOnce(filepath.Join(opts.ExchangePoint, exchangeFile), recDoc); err != nil {
			return Manifest{}, err
		}
		manifest.Exported = append(manifest.Exported, ManifestEntry{
			Record:         record,
			ArtefactClass:  ref.Class,
			ArtefactID:     ref.ID,
			ArtefactFile:   artefactFile,
			ArtefactSHA256: digest,
			ExchangeFile:   exchangeFile,
		})
	}

	manDoc, err := yaml.Marshal(&manifest)
	if err != nil {
		return Manifest{}, fmt.Errorf("exchange: compose manifest: %w", err)
	}
	if err := writeOnce(filepath.Join(opts.ExchangePoint, "manifest.yaml"), manDoc); err != nil {
		return Manifest{}, err
	}
	return manifest, nil
}

// ReadManifest loads the manifest from an exchange point.
func ReadManifest(point string) (Manifest, error) {
	doc, err := os.ReadFile(filepath.Join(point, "manifest.yaml"))
	if err != nil {
		return Manifest{}, fmt.Errorf("exchange: read manifest: %w", err)
	}
	var m Manifest
	if err := yaml.Unmarshal(doc, &m); err != nil {
		return Manifest{}, fmt.Errorf("exchange: parse manifest: %w", err)
	}
	return m, nil
}

// sanitiseID refuses identities that could escape the exchange-point
// directory layout. IR-1 identities are plain tokens; this is a fail-closed
// guard, not a validation authority.
func sanitiseID(id string) error {
	if id == "" || id != filepath.Base(id) || id == "." || id == ".." ||
		filepath.IsAbs(id) {
		return store.ET1("exchange", "", "Id", "identity is not a safe path token: "+id)
	}
	return nil
}

// writeOnce writes path refusing any pre-existing file: an exchange point
// and its reports are evidence surfaces, never mutable workspaces (ET-1 on
// collision, fail closed).
func writeOnce(path string, doc []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return store.ET1("exchange-write", "", "", "write-once refusal: "+path+" ("+err.Error()+")")
	}
	defer f.Close()
	if _, err := f.Write(doc); err != nil {
		return fmt.Errorf("exchange: write %s: %w", path, err)
	}
	return nil
}
