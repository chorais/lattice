// Governed write SDK surface (approved OUTCOME-B capabilities: Record
// Persist, Knowledge Import, Knowledge Export).
//
// Two distinct write paths of record, never conflated:
//
//   - Persist routes through the invocation runtime store (CLI parity:
//     validated, atomic admission; the B-9/behaviour-plane posture).
//   - Import routes through the operator session's Registry Mode admission
//     (no bypass): persist only when the identity is absent;
//     PRESENT-IDENTICAL as a disclosed no-op; ET-1 refusal when present
//     with different content; retirement is never reversed.
//
// Export renders the byte-exact export envelope of an ACTIVE, visible chain
// tip (round-trip integrity, E2E-10). Every write path remains
// admission-wrapped and governance-preserving (SDK-C2); no SDK call bypasses
// admission, AuthorityTrust or provenance mechanisms.
package sdk

import (
	"fmt"

	"github.com/chorais/lattice/internal/operator"
	"github.com/chorais/lattice/internal/store"
)

// Envelope is the SDK mirror of the export/import envelope. The JSON tags
// are identical to the internal envelope so SDK-rendered envelopes are
// byte-identical to CLI-rendered envelopes.
type Envelope struct {
	Class    string `json:"class"`
	ID       string `json:"id"`
	Document string `json:"document"`
}

// Persist admits one document through the invocation runtime store — the
// SDK mirror of the CLI persist surface (validated, atomic; NOT the
// Registry Mode import path).
func (s *Session) Persist(document []byte) (RecordRef, error) {
	ref, err := s.rt.Store().Persist(document)
	if err != nil {
		return RecordRef{}, fmt.Errorf("sdk: persist: %w", err)
	}
	return mirrorRef(ref), nil
}

// ImportRecord admits an operator-supplied document of the requested class
// through the Registry Mode admission path. Returns the record reference,
// the disclosed outcome and an error only for refusals (byte-divergent
// presence refuses ET-1; use IsET1 to classify).
func (s *Session) ImportRecord(class string, doc []byte) (RecordRef, Outcome, error) {
	ref, outcome, err := s.sess.Import(class, doc)
	if err != nil {
		return RecordRef{}, "", fmt.Errorf("sdk: import %s: %w", class, err)
	}
	return mirrorRef(ref), Outcome(outcome), nil
}

// ExportRecord renders the export envelope for one identity: only an
// ACTIVE, visible chain may be exported, and the envelope names the chain
// tip (not the requested base identifier). Absence is an ET-2-classified
// error: the absence posture is classified at the facade boundary through
// the status surface so callers can test IsET2(err) without depending on
// the operator's error wording. Withheld content (retired chains, B-7
// denials) is refused fail-closed — never an empty success.
func (s *Session) ExportRecord(class, id string) (Envelope, error) {
	pre, err := s.sess.Status(class, id)
	if err != nil {
		return Envelope{}, fmt.Errorf("sdk: export %s/%s: %w", class, id, err)
	}
	if !pre.Found {
		return Envelope{}, fmt.Errorf("sdk: export: %w", store.ET2("sdk-export", fmt.Sprintf("%s not found (ET-2 honest degradation; the estate never synthesises presence)", pre.Address)))
	}
	env, err := s.sess.Export(class, id)
	if err != nil {
		return Envelope{}, fmt.Errorf("sdk: export %s/%s: %w", class, id, err)
	}
	return Envelope{Class: env.Class, ID: env.ID, Document: env.Document}, nil
}

// ParseImportEnvelope decodes an export envelope from bytes. Malformed or
// incomplete envelopes are refused; the class match against the requested
// family is enforced by ImportRecord. Byte-identical in behaviour to the
// CLI envelope parser (the internal parser is invoked under the hood).
func ParseImportEnvelope(data []byte) (Envelope, error) {
	env, err := operator.ParseImportEnvelope(data)
	if err != nil {
		return Envelope{}, fmt.Errorf("sdk: import envelope: %w", err)
	}
	return Envelope{Class: env.Class, ID: env.ID, Document: env.Document}, nil
}

// MarshalExportEnvelope renders an export envelope exactly as the CLI
// renders envelopes (MarshalIndent + trailing newline) so SDK-produced
// envelope files are byte-identical to CLI-produced ones.
func MarshalExportEnvelope(env Envelope) ([]byte, error) {
	out, err := operator.MarshalExportEnvelope(operator.ExportEnvelope{
		Class:    env.Class,
		ID:       env.ID,
		Document: env.Document,
	})
	if err != nil {
		return nil, fmt.Errorf("sdk: export envelope: %w", err)
	}
	return out, nil
}
