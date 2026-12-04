package operator

import (
	"encoding/json"
	"fmt"

	"github.com/chorais/lattice/internal/repository"
)

// ExportEnvelope is the operator interchange envelope (F14-3B-D7, F14-3-D8,
// ADDENDUM-05 export/import demonstration). The envelope carries the
// declared class, the record identity and the byte-exact lattice document;
// export → import round trips preserve document bytes exactly (AC-B3-6).
type ExportEnvelope struct {
	// Class is the declared register class of the exported record.
	Class string `json:"class"`
	// ID is the record identity (IR-1).
	ID string `json:"id"`
	// Document is the byte-exact lattice document (WP-04 envelope YAML).
	Document string `json:"document"`
}

// Export renders the export envelope for one identity. Only an ACTIVE,
// visible chain may be exported: a retired identity names no active object
// (its content is withheld under the VG-2 fail-closed plane) and an absent
// identity is an honest ET-2 degradation — never an empty success.
func (s *Session) Export(class, id string) (ExportEnvelope, error) {
	st, err := s.Status(class, id)
	if err != nil {
		return ExportEnvelope{}, fmt.Errorf("operator: export %s/%s: %w", class, id, err)
	}
	if !st.Found {
		return ExportEnvelope{}, fmt.Errorf("operator: export %s/%s: record is not present (ET-2 honest degradation)", class, id)
	}
	if st.State != string(repository.ChainActive) {
		return ExportEnvelope{}, fmt.Errorf("operator: export %s/%s: chain state is %s; retired identities name no active object and their content is withheld (VG-2)", class, id, st.State)
	}
	if len(st.Document) == 0 {
		return ExportEnvelope{}, fmt.Errorf("operator: export %s/%s: content is withheld by the B-7 visibility gate (VG-2 fail-closed plane); the record is located and ACTIVE but its content is not deliverable at access under the certified behaviour estate (B-7 access behaviour is declared for FA-ASSERTION and FA-COLLECTION at Register Revision 17) — export is refused fail-closed", class, id)
	}
	// The envelope names the current record of the resolved identity —
	// the chain tip after supersession (UPS-8) — not the requested base.
	tip := st.Ref.ID
	if tip == "" {
		tip = id
	}
	return ExportEnvelope{Class: class, ID: tip, Document: string(st.Document)}, nil
}

// ParseImportEnvelope decodes an export envelope from file bytes. A
// malformed envelope is refused; the class match against the requested
// family is enforced by Import (class mismatch refuses).
func ParseImportEnvelope(data []byte) (ExportEnvelope, error) {
	var env ExportEnvelope
	if err := json.Unmarshal(data, &env); err != nil {
		return ExportEnvelope{}, fmt.Errorf("operator: import envelope is not parseable JSON: %w", err)
	}
	if env.Class == "" || env.ID == "" || env.Document == "" {
		return ExportEnvelope{}, fmt.Errorf("operator: import envelope is incomplete (class, id and document are required)")
	}
	return env, nil
}

// MarshalExportEnvelope renders the export envelope (deterministic field
// order: class, id, document).
func MarshalExportEnvelope(env ExportEnvelope) ([]byte, error) {
	data, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("operator: export envelope encode: %w", err)
	}
	return append(data, '\n'), nil
}
