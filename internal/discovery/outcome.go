// Discovery execution outcome (ECOS-F:6:2 S-7): the deterministic response
// payload emitted by one discovery execution. The outcome is a response, not
// a persisted record; the persisted artefact is the FD-DISCOVERY-RESULT-
// RECORDS document. No timestamp enters the outcome: identical executions
// render byte-identical payloads across every certified provider
// (cross-provider byte determinism).
package discovery

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"

	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// Outcome is the complete, deterministic record of one discovery execution.
// It is exported so independent verification surfaces (restart validation,
// cross-provider equivalence) can decode outcomes produced elsewhere.
type Outcome struct {
	// Kind is the behavioural kind ("discovery").
	Kind string `yaml:"kind"`
	// Request is the request identity the execution served.
	Request string `yaml:"request"`
	// RecordRef is the persisted discovery record reference
	// (FD-DISCOVERY-RESULT-RECORDS/<identity>).
	RecordRef string `yaml:"record_ref"`
	// RecordSHA256 is the SHA-256 of the persisted record document.
	RecordSHA256 string `yaml:"record_sha256"`
	// RoundTripVerified records that the persisted record was retrieved
	// back, byte-identical, and layer-1 valid (S-4 round-trip discipline).
	RoundTripVerified bool `yaml:"round_trip_verified"`
	// ScopeClasses are the requested scope classes in canonical order.
	ScopeClasses []string `yaml:"scope_classes"`
	// Enumerated counts the records enumerated across the scope.
	Enumerated int `yaml:"enumerated"`
	// VisibilityDenied counts records denied by the B-7 access gate,
	// content-free (counts only, never denied content identities).
	VisibilityDenied int `yaml:"visibility_denied"`
	// Evaluated counts the admitted records put through Layer-2 semantic
	// evaluation.
	Evaluated int `yaml:"evaluated"`
	// Results counts the admitted records carried into the discovery
	// record.
	Results int `yaml:"results"`
	// ResultRefs are the admitted record references in canonical order.
	ResultRefs []string `yaml:"result_refs"`
	// OrderingDigest is the SHA-256 over the canonical Class/ID result
	// lines — the ordering-evidence digest consumed by cross-provider
	// equivalence (CP3-C6 posture).
	OrderingDigest string `yaml:"ordering_digest"`
	// SemanticViolations tallies Layer-2 semantic violations observed over
	// admitted records (observational evidence only; the engine never
	// applies consequences — Engines Propose, Governance Decides).
	SemanticViolations int `yaml:"semantic_violations"`
	// SemanticObservations tallies Layer-2 semantic observations over
	// admitted records.
	SemanticObservations int `yaml:"semantic_observations"`
	// GovernanceProposals tallies the governance proposals emitted by the
	// B-7 visibility evaluations this execution consumed.
	GovernanceProposals int `yaml:"governance_proposals"`
	// Denial records the content-free denial posture for requests whose
	// scope falls outside the ratified discovery scope set (ADR-0126
	// posture: denied request, content-free record, never partial
	// results).
	Denial bool `yaml:"denial,omitempty"`
	// DenialReason is the deterministic, content-free denial statement.
	DenialReason string `yaml:"denial_reason,omitempty"`
}

// denialReasonScope is the deterministic, content-free denial statement for
// out-of-scope requests.
const denialReasonScope = "request scope contains classes outside the ratified discovery scope set " +
	"(ECOS-F:6 Scoped Read-Path Enumeration); no content evaluated, content-free denial record persisted"

// OrderingDigest computes the canonical ordering digest over record
// references: SHA-256 over one `Class/ID\n` line per reference in slice
// order. The caller is responsible for ordering the references canonically
// (store.SortRecordRefs) before digesting.
func OrderingDigest(refs []store.RecordRef) string {
	h := sha256.New()
	for _, r := range refs {
		h.Write([]byte(r.String()))
		h.Write([]byte{'\n'})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// marshalOutcome renders the outcome as deterministic YAML.
func marshalOutcome(o Outcome) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&o); err != nil {
		return nil, err
	}
	enc.Close()
	return buf.Bytes(), nil
}
