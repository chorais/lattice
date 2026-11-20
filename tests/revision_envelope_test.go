// Revision-envelope integration tests (ECOS-F:4:0 A-2). The generated
// validator must accept every revision inside the ratified supported_revisions
// envelope and reject every revision outside it, with the version rule
// reporting the failure. Fixture documents are mechanical variants of the
// generated positive fixture — no hand-authored contract assets.
package tests

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"

	latticecontracts "github.com/chorais/lattice/internal/contract/gen"
)

// registerHeader resolves the live register revision and envelope from
// contracts/register.yaml so envelope tests advance with register revisions
// rather than frozen constants (ECOS-F:4:1 A-7 register-truth discipline).
type registerHeader struct {
	Register struct {
		Revision           int   `yaml:"revision"`
		SupportedRevisions []int `yaml:"supported_revisions"`
	} `yaml:"register"`
}

func loadRegisterHeader(t *testing.T) registerHeader {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "contracts", "register.yaml"))
	if err != nil {
		t.Fatalf("read register.yaml: %v", err)
	}
	var rh registerHeader
	if err := yaml.Unmarshal(data, &rh); err != nil {
		t.Fatalf("parse register.yaml: %v", err)
	}
	return rh
}

// envelopeFixture re-renders the generated positive fixture at the given
// revision by swapping the envelope revision line.
func envelopeFixture(t *testing.T, revision int) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("fixtures", "generated", "assertion-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read positive fixture: %v", err)
	}
	idx := bytes.IndexByte(data, '\n')
	if idx < 0 {
		t.Fatalf("positive fixture has no revision line")
	}
	head := fmt.Sprintf("revision: %d\n", revision)
	out := append([]byte(head), data[idx+1:]...)
	return out
}

func runValidator(t *testing.T, doc []byte) (bool, []latticecontracts.ValidationViolation) {
	t.Helper()
	return latticecontracts.ValidateLatticeDocument(doc)
}

// AC-5 / ECOS-F:4:0: every revision inside the ratified supported_revisions
// envelope is accepted for a FA-ASSERTION document.
func TestRevisionEnvelopeAcceptsRatifiedRevisions(t *testing.T) {
	rh := loadRegisterHeader(t)
	for _, rev := range rh.Register.SupportedRevisions {
		t.Run(fmt.Sprintf("revision-%d", rev), func(t *testing.T) {
			ok, violations := runValidator(t, envelopeFixture(t, rev))
			if !ok {
				t.Fatalf("revision %d rejected inside envelope: %v", rev, violations)
			}
		})
	}
}

// AC-6 / AC-7: revisions outside the envelope are rejected by the version
// rule. Revision 0 is below the envelope floor; register-revision+1 is above
// the register revision; 99 is the generated version-violation probe revision.
func TestRevisionEnvelopeRejectsOutsideRevisions(t *testing.T) {
	rh := loadRegisterHeader(t)
	for _, rev := range []int{0, rh.Register.Revision + 1, 99} {
		t.Run(fmt.Sprintf("revision-%d", rev), func(t *testing.T) {
			ok, violations := runValidator(t, envelopeFixture(t, rev))
			if ok {
				t.Fatalf("revision %d accepted outside the ratified envelope", rev)
			}
			found := false
			for _, v := range violations {
				if v.Rule == latticecontracts.RuleVersion {
					found = true
				}
			}
			if !found {
				t.Fatalf("revision %d rejected without %s violation: %v", rev, latticecontracts.RuleVersion, violations)
			}
		})
	}
}

// ECOS-F:4:0 (A-5 corollary): a determined-no-derivation class must never be
// admissible through any validation path. FABRIC-FF-A has no generated class
// surface, so the envelope type check must reject the document as an unknown
// class.
func TestDeterminedNoDerivationClassNotAdmissible(t *testing.T) {
	rh := loadRegisterHeader(t)
	doc := envelopeFixture(t, rh.Register.Revision)
	// Swap the type line from FA-ASSERTION to the determined class.
	idx := bytes.IndexByte(doc, '\n')
	if idx < 0 {
		t.Fatalf("fixture missing revision line")
	}
	typeLine := []byte("type: FABRIC-FF-A\n")
	// Find the end of the type line in the remainder.
	rest := doc[idx+1:]
	tIdx := bytes.IndexByte(rest, '\n')
	if tIdx < 0 {
		t.Fatalf("fixture missing type line")
	}
	out := append(append(append([]byte{}, doc[:idx+1]...), typeLine...), rest[tIdx+1:]...)

	ok, violations := runValidator(t, out)
	if ok {
		t.Fatalf("determined-no-derivation class FABRIC-FF-A admitted through the validator")
	}
	found := false
	for _, v := range violations {
		if v.Rule == latticecontracts.RuleEnvelope {
			found = true
		}
	}
	if !found {
		t.Fatalf("FABRIC-FF-A rejection did not report %s: %v", latticecontracts.RuleEnvelope, violations)
	}
}
