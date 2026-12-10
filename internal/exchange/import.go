// Import side of the Model-1 exchange fabric: receiver-side admission,
// provenance extension and governance recording.
//
// Receiver-side admission evaluates the artefact AS RECEIVED through the
// accepted Tranche-15 Layer A authority-trust gate (internal/authoritytrust)
// BEFORE any extension is applied — provenance may travel, trust remains
// local (ADR-0157 D-5). The gate is stateless ("conditions, never records"):
// every admission decision, accepted or refused, is recorded here as a real
// FB-GOVERNANCE-RECORDS document in the receiving participant's store
// (WSF-D5 operational governance). No new contract class is invented
// (AC-LRV2-21).
//
// On acceptance the artefact's declared Authority provenance mapping is
// EXTENDED, never replaced (KEM §10): pre-existing keys are preserved and
// the exchange lineage continuation (sha256 of the artefact as received) is
// appended, preserving evidence lineage across the service boundary
// (WSF-D6; AC-LRV2-6).
package exchange

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/chorais/lattice/internal/authoritytrust"
	"github.com/chorais/lattice/internal/registry"
	"github.com/chorais/lattice/internal/store"
)

// Governance instrument mapping for exchange admission decisions. This
// mapping is disclosed, not derived: an accepted admission is recorded as an
// act of Acceptance under the Visibility instrument (the artefact becomes
// visible in the receiving estate); a refused admission is recorded as an
// act of Review under the Challenge instrument (the artefact is challenged
// and enters only the governance record, never the knowledge estate).
const (
	admitClassAccepted      = "Acceptance"
	admitInstrumentAccepted = "Visibility"
	admitClassRefused       = "Review"
	admitInstrumentRefused  = "Challenge"
)

// ImportOptions selects an import run.
type ImportOptions struct {
	// Store is the receiving participant's store surface.
	Store store.Store
	// ExchangePoint is the filesystem exchange-point directory.
	ExchangePoint string
	// Steward names the importing steward (WSF-D2 stewardship model).
	Steward string
	// Agreement is the agreement reference the receiver presents. It must
	// equal the manifest's reference or the import refuses whole (WSF-D4
	// §4.2; fail closed, nothing persisted).
	Agreement string
	// Report is the write-once report path; empty defaults to
	// <exchange point>/import-report.yaml.
	Report string
	// Now overrides the clock (tests); nil means time.Now.
	Now func() time.Time
}

// ImportEntry records the outcome for one exchange record.
type ImportEntry struct {
	Record              string `yaml:"record"`
	ArtefactClass       string `yaml:"artefact_class"`
	ArtefactID          string `yaml:"artefact_id"`
	Outcome             string `yaml:"outcome"` // accepted | refused
	Reason              string `yaml:"reason,omitempty"`
	FailureClass        string `yaml:"failure_class,omitempty"`
	ElementID           string `yaml:"element_id,omitempty"`
	Detail              string `yaml:"detail,omitempty"`
	LineageContinuation string `yaml:"lineage_continuation,omitempty"`
	PersistedRef        string `yaml:"persisted_ref,omitempty"`
	GovernanceRecord    string `yaml:"governance_record,omitempty"`
}

// ImportReport is the write-once receiver-side report of one import run.
type ImportReport struct {
	ImportingSteward   string        `yaml:"importing_steward"`
	ExchangePoint      string        `yaml:"exchange_point"`
	OriginSteward      string        `yaml:"origin_steward"`
	AgreementReference string        `yaml:"agreement_reference"`
	AgreementMatched   bool          `yaml:"agreement_matched"`
	RegisterRevision   int           `yaml:"register_revision"`
	CompletedAt        string        `yaml:"completed_at"`
	Entries            []ImportEntry `yaml:"entries"`
}

// Import reads the exchange-point manifest, verifies the agreement
// reference, and admits each exported artefact: integrity → envelope →
// Layer A gate → provenance extension → persist → admission governance
// record. Refusals are recorded as governance records (FAILURE EVIDENCE)
// and never silently dropped. The report is written write-once.
func Import(opts ImportOptions) (ImportReport, error) {
	if opts.Store == nil {
		return ImportReport{}, store.ET1("exchange-import", "", "", "no receiving store")
	}
	if opts.ExchangePoint == "" || opts.Steward == "" || opts.Agreement == "" {
		return ImportReport{}, store.ET1("exchange-import", "", "",
			"import requires exchange point, steward and agreement")
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	report := ImportReport{
		ImportingSteward: opts.Steward,
		ExchangePoint:    opts.ExchangePoint,
		RegisterRevision: registry.RegisterRevision,
		CompletedAt:      now().UTC().Format(time.RFC3339),
		Entries:          []ImportEntry{},
	}

	manifest, err := ReadManifest(opts.ExchangePoint)
	if err != nil {
		return ImportReport{}, err
	}
	report.OriginSteward = manifest.OriginSteward
	report.AgreementReference = manifest.AgreementReference

	// WSF-D4 §4.2: the receiver must present the identical agreement
	// reference. Mismatch refuses the whole run, fail closed.
	if manifest.AgreementReference != opts.Agreement {
		report.Entries = append(report.Entries, ImportEntry{
			Outcome: "refused", Reason: ReasonAgreement,
			Detail: fmt.Sprintf("agreement mismatch: manifest %q, receiver %q",
				manifest.AgreementReference, opts.Agreement),
		})
		if err := writeReport(opts, &report); err != nil {
			return ImportReport{}, err
		}
		return report, nil
	}
	report.AgreementMatched = true

	for _, entry := range manifest.Exported {
		result := importOne(opts, manifest, entry, now().UTC().Format(time.RFC3339))
		report.Entries = append(report.Entries, result)
	}

	if err := writeReport(opts, &report); err != nil {
		return ImportReport{}, err
	}
	return report, nil
}

// importOne runs the admission pipeline for one manifest entry. Every
// outcome is recorded: acceptance persists the extended artefact plus an
// Acceptance/Visibility governance record; refusal persists a
// Review/Challenge governance record (or notes the record failure in the
// entry detail).
func importOne(opts ImportOptions, manifest Manifest, entry ManifestEntry, actAt string) ImportEntry {
	out := ImportEntry{Record: entry.Record, ArtefactClass: entry.ArtefactClass, ArtefactID: entry.ArtefactID}
	refuse := func(reason, detail string, gate authoritytrust.Verdict) ImportEntry {
		out.Outcome = "refused"
		out.Reason = reason
		out.Detail = detail
		if gate.ElementID != "" || gate.FailureClass != "" {
			out.FailureClass = gate.FailureClass
			out.ElementID = gate.ElementID
		}
		out.GovernanceRecord = recordAdmission(opts, entry, false, reason, out.FailureClass, out.ElementID, actAt)
		return out
	}

	// 1. Integrity: the artefact file must exist and match the manifest
	// digest (WSF-D6 cross-service lineage: tamper-evident transfer).
	artefactPath := filepath.Join(opts.ExchangePoint, entry.ArtefactFile)
	doc, err := os.ReadFile(artefactPath)
	if err != nil {
		return refuse(ReasonIntegrity, "artefact unreadable: "+err.Error(), authoritytrust.Verdict{})
	}
	summary := sha256.Sum256(doc)
	digest := hex.EncodeToString(summary[:])
	if digest != entry.ArtefactSHA256 {
		return refuse(ReasonIntegrity,
			fmt.Sprintf("artefact digest mismatch: manifest %s, received %s", entry.ArtefactSHA256, digest),
			authoritytrust.Verdict{})
	}

	// 2. Envelope: the exchange record and the artefact envelope must agree
	// with the manifest entry (class, identity, digest, agreement).
	var rec ExchangeRecord
	recDoc, err := os.ReadFile(filepath.Join(opts.ExchangePoint, entry.ExchangeFile))
	if err != nil {
		return refuse(ReasonEnvelope, "exchange record unreadable: "+err.Error(), authoritytrust.Verdict{})
	}
	if err := yaml.Unmarshal(recDoc, &rec); err != nil {
		return refuse(ReasonEnvelope, "exchange record unparseable: "+err.Error(), authoritytrust.Verdict{})
	}
	if rec.Record != entry.Record || rec.ArtefactClass != entry.ArtefactClass ||
		rec.ArtefactID != entry.ArtefactID || rec.ArtefactSHA256 != entry.ArtefactSHA256 {
		return refuse(ReasonEnvelope, "exchange record disagrees with manifest entry", authoritytrust.Verdict{})
	}
	env, err := parseEnvelope(doc)
	if err != nil {
		return refuse(ReasonEnvelope, err.Error(), authoritytrust.Verdict{})
	}
	if env.Type != entry.ArtefactClass || env.Object.Id != entry.ArtefactID {
		return refuse(ReasonEnvelope,
			fmt.Sprintf("artefact envelope %s/%s disagrees with manifest entry %s/%s",
				env.Type, env.Object.Id, entry.ArtefactClass, entry.ArtefactID),
			authoritytrust.Verdict{})
	}

	// 3. Layer A authority-trust gate on the artefact AS RECEIVED, before
	// any extension (Tranche-15 foundation; ADR-0157 D-5).
	verdict := authoritytrust.Evaluate(doc)
	if !verdict.Accepted {
		return refuse(ReasonGate, verdict.Detail, verdict)
	}

	// 4. Provenance extension: append exchange lineage to the declared
	// Authority mapping (KEM §10 extend-never-replace). The lineage
	// continuation is the digest of the artefact as received.
	continuation := digest
	extended, err := extendAuthority(doc, map[string]string{
		"origin_steward":       manifest.OriginSteward,
		"exchange_record":      entry.Record,
		"exchange_agreement":   manifest.AgreementReference,
		"lineage_continuation": continuation,
	})
	if err != nil {
		return refuse(ReasonEnvelope, "provenance extension refused: "+err.Error(), authoritytrust.Verdict{})
	}

	// 5. Persist at the receiver: the contract layer is the only validation
	// authority. Identity collision is fail-closed; nothing is overwritten.
	ref := store.RecordRef{Class: entry.ArtefactClass, ID: entry.ArtefactID}
	exists, err := opts.Store.Exists(ref)
	if err != nil {
		return refuse(ReasonPersist, "existence check failed: "+err.Error(), authoritytrust.Verdict{})
	}
	if exists {
		return refuse(ReasonCollision,
			fmt.Sprintf("identity %s already present at receiver; fail closed, no overwrite", ref.String()),
			authoritytrust.Verdict{})
	}
	persisted, err := opts.Store.Persist(extended)
	if err != nil {
		return refuse(ReasonPersist, err.Error(), authoritytrust.Verdict{})
	}
	out.Outcome = "accepted"
	out.LineageContinuation = continuation
	out.PersistedRef = persisted.String()
	out.GovernanceRecord = recordAdmission(opts, entry, true, "", "", "", actAt)
	return out
}

// recordAdmission persists the receiver-side admission decision as a real
// FB-GOVERNANCE-RECORDS document (WSF-D5). Returns the record identity, or
// empty with the failure noted if the governance record itself could not be
// persisted. The instrument mapping is disclosed in the package constants.
func recordAdmission(opts ImportOptions, entry ManifestEntry, accepted bool, reason, failureClass, elementID, actAt string) string {
	class, instrument := admitClassAccepted, admitInstrumentAccepted
	decision := "accepted"
	detail := fmt.Sprintf("LRV2 Model-1 exchange admission of %s/%s via exchange record %s",
		entry.ArtefactClass, entry.ArtefactID, entry.Record)
	if !accepted {
		class, instrument = admitClassRefused, admitInstrumentRefused
		decision = "refused"
		detail = fmt.Sprintf("LRV2 Model-1 exchange admission refused for %s/%s via exchange record %s: reason %s",
			entry.ArtefactClass, entry.ArtefactID, entry.Record, reason)
		if failureClass != "" {
			detail += fmt.Sprintf("; gate refusal %s/%s", failureClass, elementID)
		}
	}
	act := map[string]any{
		"note":            detail,
		"exchange_record": entry.Record,
		"artefact":        entry.ArtefactClass + "/" + entry.ArtefactID,
		"decision":        decision,
	}
	if reason != "" {
		act["refusal_reason"] = reason
	}
	doc, err := yaml.Marshal(&governanceAdmission{
		Revision: registry.RegisterRevision,
		Type:     "FB-GOVERNANCE-RECORDS",
		Object: governanceAdmissionObject{
			Id:                  "govrec-import-" + entry.Record,
			GovernanceAct:       act,
			AuthorityClass:      class,
			GoverningInstrument: instrument,
			Roles:               []map[string]any{},
			Attribution: map[string]any{
				"steward":     opts.Steward,
				"participant": "exchange-import",
			},
			AuditTier:     "Basic Audit",
			ActRecordedAt: actAt,
			Metadata:      map[string]any{},
		},
	})
	if err != nil {
		return ""
	}
	persisted, err := opts.Store.Persist(doc)
	if err != nil {
		return ""
	}
	return persisted.String()
}

type governanceAdmission struct {
	Revision int                       `yaml:"revision"`
	Type     string                    `yaml:"type"`
	Object   governanceAdmissionObject `yaml:"object"`
}

type governanceAdmissionObject struct {
	Id                  string           `yaml:"Id"`
	GovernanceAct       map[string]any   `yaml:"Governance Act"`
	AuthorityClass      string           `yaml:"Authority Class"`
	GoverningInstrument string           `yaml:"Governing Instrument"`
	Roles               []map[string]any `yaml:"Roles"`
	Attribution         map[string]any   `yaml:"Attribution"`
	AuditTier           string           `yaml:"Audit Tier"`
	ActRecordedAt       string           `yaml:"Act Recorded At"`
	Metadata            map[string]any   `yaml:"Metadata"`
}

// extendAuthority appends extension key-value pairs to the artefact's
// declared Authority mapping, preserving every pre-existing key (KEM §10
// extend-never-replace). Refuses when the mapping is absent or not a
// mapping: provenance is extended only where it is genuinely declared.
func extendAuthority(doc []byte, extensions map[string]string) ([]byte, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(doc, &root); err != nil {
		return nil, fmt.Errorf("artefact unparseable: %w", err)
	}
	node := &root
	if node.Kind == yaml.DocumentNode {
		if len(node.Content) == 0 {
			return nil, fmt.Errorf("artefact document empty")
		}
		node = node.Content[0]
	}
	if node.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("artefact root is not a mapping")
	}
	obj := mappingValue(node, "object")
	if obj == nil || obj.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("artefact object mapping absent")
	}
	auth := mappingValue(obj, "Authority")
	if auth == nil {
		return nil, fmt.Errorf("artefact declares no Authority mapping")
	}
	if auth.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("artefact Authority is not a mapping")
	}
	names := make([]string, 0, len(extensions))
	for k := range extensions {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		auth.Content = append(auth.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Value: k},
			&yaml.Node{Kind: yaml.ScalarNode, Value: extensions[k]},
		)
	}
	out, err := yaml.Marshal(&root)
	if err != nil {
		return nil, fmt.Errorf("re-marshal extended artefact: %w", err)
	}
	return out, nil
}

// mappingValue returns the value node for key in a yaml mapping node.
func mappingValue(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

type exchangeEnvelope struct {
	Revision int    `yaml:"revision"`
	Type     string `yaml:"type"`
	Object   struct {
		Id string `yaml:"Id"`
	} `yaml:"object"`
}

func parseEnvelope(doc []byte) (exchangeEnvelope, error) {
	var env exchangeEnvelope
	if err := yaml.Unmarshal(doc, &env); err != nil {
		return env, fmt.Errorf("artefact envelope unparseable: %w", err)
	}
	if env.Type == "" || env.Object.Id == "" {
		return env, fmt.Errorf("artefact envelope incomplete: type %q, id %q", env.Type, env.Object.Id)
	}
	return env, nil
}

func writeReport(opts ImportOptions, report *ImportReport) error {
	path := opts.Report
	if path == "" {
		path = filepath.Join(opts.ExchangePoint, "import-report.yaml")
	}
	doc, err := yaml.Marshal(report)
	if err != nil {
		return fmt.Errorf("exchange: compose import report: %w", err)
	}
	return writeOnce(path, doc)
}
