package journal

import (
	"bytes"
	"encoding/hex"
	"strconv"
	"strings"

	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// strconvItoa is a local integer formatter for refusal details.
func strconvItoa(i int) string { return strconv.Itoa(i) }

// quoteOrEmpty safely renders a stage designation in a refusal detail.
func quoteOrEmpty(s string) string {
	if s == "" {
		return "(empty)"
	}
	return "'" + s + "'"
}

// digestOK reports whether s is a SHA-256 hex digest in the runtime's form
// of record: 64 lowercase hex characters.
func digestOK(s string) bool {
	if len(s) != sha256HexSize {
		return false
	}
	raw, err := hex.DecodeString(s)
	if err != nil {
		return false
	}
	return hex.EncodeToString(raw) == s && strings.ToLower(s) == s
}

const sha256HexSize = 64

// Render produces the journal's canonical YAML document — the evidence
// artefact an independent reviewer receives (LRV-H1 §6; IR-1..IR-10).
func Render(j *Journal) ([]byte, error) {
	if j == nil {
		return nil, store.ET1("journal.Render", "", "Journal", "cannot render a nil journal")
	}
	if j.Digest == "" {
		return nil, store.ET1("journal.Render", "", "Journal Digest",
			"the journal carries no digest — an undigested journal is refused; every journal carries its digest of record (LRV-H1 §4)")
	}
	data, err := yaml.Marshal(j)
	if err != nil {
		return nil, store.ET1("journal.Render", "", "Journal", "render journal document: "+err.Error())
	}
	return data, nil
}

// Verify decodes a rendered journal document and re-derives its completeness
// and digest from the document alone — the independent reviewer's assessment
// path (LRV-H1 §6; RAT-H1-G5). The reviewer never re-runs Lattice and never
// reads its source: everything assessed here comes from the journal
// document itself.
func Verify(data []byte) (*Journal, error) {
	const op = "journal.Verify"
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, store.ET1(op, "", "Journal", "empty journal document — nothing to assess")
	}
	var j Journal
	if err := yaml.Unmarshal(data, &j); err != nil {
		return nil, store.ET1(op, "", "Journal", "decode journal document: "+err.Error())
	}
	if j.Schema != Schema {
		return nil, store.ET1(op, "", "Schema", "journal document schema "+quoteOrEmpty(j.Schema)+" is not the journal schema of record "+Schema)
	}
	if j.Identity.ExampleID == "" || j.Identity.CorpusVersion == "" || j.Identity.ExecutedAt == "" {
		return nil, store.ET1(op, "", "J-1 Example Identity", "journal document lacks complete J-1..J-3 identity — independent review is refused (IR-1)")
	}
	if len(j.Inputs.Records) == 0 {
		return nil, store.ET1(op, "", "J-4 Input Artefacts", "journal document records no input artefacts — independent review is refused (IR-2)")
	}
	if j.Digest == "" {
		return nil, store.ET1(op, "", "Journal Digest", "journal document carries no digest — the assessment cannot be verified")
	}
	if !digestOK(j.Digest) {
		return nil, store.ET1(op, "", "Journal Digest", "journal digest is not a SHA-256 hex digest of record")
	}
	expected := j.computeDigest()
	if expected != j.Digest {
		return nil, store.ET1(op, "", "Journal Digest",
			"journal digest does not reproduce: the recorded digest does not match the digest derived from the document — journal evidence is internally inconsistent and the assessment is refused")
	}
	if len(j.Replay) == 0 {
		return nil, store.ET1(op, "", "J-14 Replay Transcript", "journal document records no replay evidence — independent review of replayability is refused (IR-9)")
	}
	return &j, nil
}
