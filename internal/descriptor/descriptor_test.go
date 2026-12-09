package descriptor

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/chorais/lattice/internal/store"
)

// validDescriptor is a schema-v1 descriptor of record used across the battery.
const validDescriptor = `id: EX-K1
schema_version: 1
title: Eclipses
domain: knowledge
category: knowledge-model
purpose: Harness verification descriptor for the descriptor bridge.
questions:
  - What causes an eclipse?
perspectives:
  - observational
  - historical
lenses:
  - evidential
evidence:
  - id: E1
    source: observational record
    content: A declared observational record.
expected:
  contradictions_visible: true
  governance_bypass_count: 0
  lineage_required: true
`

func mustParse(t *testing.T, data string) *Descriptor {
	t.Helper()
	d, err := Parse([]byte(data))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return d
}

func wantRefusal(t *testing.T, err error, context string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected typed refusal, got success", context)
	}
	if !store.IsET1(err) {
		t.Fatalf("%s: expected ET-1 structural refusal, got: %v", context, err)
	}
}

// ——— Golden battery ———

// RAT-A1-R-G1 — a valid descriptor loads, validates and digests.
func TestG1ValidDescriptorLoadsValidatesDigests(t *testing.T) {
	d := mustParse(t, validDescriptor)
	if err := d.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	digest, err := d.Digest()
	if err != nil {
		t.Fatalf("digest: %v", err)
	}
	if len(digest) != 64 {
		t.Fatalf("digest is not a SHA-256 hex digest: %s", digest)
	}
	if d.Evidence.Posture != EvidencePostureDeclared || len(d.Evidence.Records) != 1 {
		t.Fatalf("evidence posture not bound as declared: %+v", d.Evidence)
	}
}

// RAT-A1-R-G2 — the descriptor digest is stable: it depends only on descriptor
// content, never on file formatting, comments or repeated load.
func TestG2DigestStableAcrossFormattingAndReload(t *testing.T) {
	a := mustParse(t, validDescriptor)
	formatted := `# a comment that must not enter the digest
id: "EX-K1"          # inline comments are content-neutral
schema_version: 1
title: Eclipses
domain: knowledge
category: knowledge-model
purpose: Harness verification descriptor for the descriptor bridge.
questions: ["What causes an eclipse?"]
perspectives: [observational, historical]
lenses: [evidential]
evidence:
  - id: E1
    source: observational record
    content: A declared observational record.
expected:
  lineage_required: true
  governance_bypass_count: 0
  contradictions_visible: true
`
	b := mustParse(t, formatted)
	da, err := a.Digest()
	if err != nil {
		t.Fatalf("digest a: %v", err)
	}
	db, err := b.Digest()
	if err != nil {
		t.Fatalf("digest b: %v", err)
	}
	if da != db {
		t.Fatalf("descriptor digest is not content-only: %s vs %s (formatting, comments and key order must never enter the digest)", da, db)
	}
	// Re-digest of the same parsed descriptor reproduces exactly.
	again, err := a.Digest()
	if err != nil || again != da {
		t.Fatalf("digest not reproducible on the same content: %s vs %s (%v)", da, again, err)
	}
}

// RAT-A1-R-G2 (supplement) — Load + Validate + Digest via LoadValidated
// reproduces the same digest of record.
func TestG2LoadValidatedReproducesDigest(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "descriptor.yaml")
	if err := os.WriteFile(path, []byte(validDescriptor), 0o644); err != nil {
		t.Fatal(err)
	}
	d1, digest1, err := LoadValidated(path)
	if err != nil {
		t.Fatalf("load validated: %v", err)
	}
	d2, digest2, err := LoadValidated(path)
	if err != nil {
		t.Fatalf("load validated (replay): %v", err)
	}
	if digest1 != digest2 || d1.ID != d2.ID {
		t.Fatalf("descriptor of record not replayable: %s vs %s", digest1, digest2)
	}
}

// ——— DV posture battery ———

// DV-3 — the declared No-Evidence posture is a legitimate declared datum.
func TestDV3NoEvidencePostureDeclared(t *testing.T) {
	d := mustParse(t, `id: EX-NOEV
schema_version: 1
title: No-Evidence posture
domain: philosophy
purpose: Declared No-Evidence test posture.
questions:
  - Can a belief be justified without evidence?
perspectives:
  - sceptical
evidence: none
expected:
  lineage_required: true
`)
	if err := d.Validate(); err != nil {
		t.Fatalf("declared No-Evidence posture refused: %v", err)
	}
	if d.Evidence.Posture != EvidencePostureNone {
		t.Fatalf("posture not bound: %+v", d.Evidence)
	}
}

// DV-3 — a silently absent evidence declaration is refused, never defaulted.
func TestDV3AbsentEvidenceRefused(t *testing.T) {
	d := mustParse(t, `id: EX-NOEV
schema_version: 1
title: Silent absence
domain: philosophy
purpose: Missing evidence declaration.
questions:
  - What is evidence?
perspectives:
  - sceptical
expected:
  lineage_required: true
`)
	wantRefusal(t, d.Validate(), "absent evidence")
}

// DV-3 — an empty evidence sequence is refused (not defaulted to none).
func TestDV3EmptyEvidenceSequenceRefused(t *testing.T) {
	_, err := Parse([]byte(`id: EX-NOEV
schema_version: 1
title: Empty sequence
domain: philosophy
purpose: Empty evidence sequence.
questions:
  - What is evidence?
perspectives:
  - sceptical
evidence: []
expected:
  lineage_required: true
`))
	wantRefusal(t, err, "empty evidence sequence")
}

// DV-4 — no declared expected outcome is refused.
func TestDV4NoExpectedOutcomeRefused(t *testing.T) {
	d := mustParse(t, `id: EX-K1
schema_version: 1
title: No expectations
domain: knowledge
purpose: Missing expected outcomes.
questions:
  - What causes an eclipse?
perspectives:
  - observational
evidence: none
expected: {}
`)
	wantRefusal(t, d.Validate(), "empty expected estate")
}

// ——— Failure battery ———

// RAT-A1-R-F1 — a missing required field is refused (each of DV-1/DV-2).
func TestF1MissingRequiredFieldRefused(t *testing.T) {
	cases := map[string]string{
		"missing id": `schema_version: 1
title: T
domain: knowledge
purpose: P
questions: [Q]
perspectives: [P1]
evidence: none
expected: {lineage_required: true}
`,
		"missing title": `id: EX-K1
schema_version: 1
domain: knowledge
purpose: P
questions: [Q]
perspectives: [P1]
evidence: none
expected: {lineage_required: true}
`,
		"missing purpose": `id: EX-K1
schema_version: 1
title: T
domain: knowledge
questions: [Q]
perspectives: [P1]
evidence: none
expected: {lineage_required: true}
`,
		"missing questions": `id: EX-K1
schema_version: 1
title: T
domain: knowledge
purpose: P
perspectives: [P1]
evidence: none
expected: {lineage_required: true}
`,
		"missing perspectives": `id: EX-K1
schema_version: 1
title: T
domain: knowledge
purpose: P
questions: [Q]
evidence: none
expected: {lineage_required: true}
`,
	}
	for name, data := range cases {
		d := mustParse(t, data)
		wantRefusal(t, d.Validate(), name)
	}
}

// RAT-A1-R-F2 — an unknown or missing schema version is refused, never
// defaulted to the known version of record (SE-2/SE-4).
func TestF2UnknownSchemaVersionRefused(t *testing.T) {
	for _, v := range []string{"2", "0"} {
		data := `id: EX-K1
schema_version: ` + v + `
title: T
domain: knowledge
purpose: P
questions: [Q]
perspectives: [P1]
evidence: none
expected: {lineage_required: true}
`
		d := mustParse(t, data)
		wantRefusal(t, d.Validate(), "schema version "+v)
	}
	// Missing schema_version decodes as 0 and is refused.
	d := mustParse(t, `id: EX-K1
title: T
domain: knowledge
purpose: P
questions: [Q]
perspectives: [P1]
evidence: none
expected: {lineage_required: true}
`)
	wantRefusal(t, d.Validate(), "missing schema version")
}

// RAT-A1-R-F3 — an unknown capability declaration is refused at decode time:
// nothing outside schema v1 of record is silently dropped.
func TestF3UnknownCapabilityRefused(t *testing.T) {
	_, err := Parse([]byte(validDescriptor + `coverage:
  maturity: required
`))
	wantRefusal(t, err, "unknown top-level capability declaration")
	_, err = Parse([]byte(`id: EX-K1
schema_version: 1
title: T
domain: knowledge
purpose: P
questions: [Q]
perspectives: [P1]
evidence: none
expected:
  lineage_required: true
  auto_knowledge: true
`))
	wantRefusal(t, err, "unknown expected capability")
}

// RAT-A1-R-F4 posture — declared values outside the closed vocabularies are
// refused: id vocabulary, domain vocabulary, risk class, validation class.
func TestF4VocabularyMismatchRefused(t *testing.T) {
	base := `id: %s
schema_version: 1
title: T
domain: %s
purpose: P
questions: [Q]
perspectives: [P1]
evidence: none
expected: {lineage_required: true}
`
	d := mustParse(t, `id: BADGE-1
schema_version: 1
title: T
domain: knowledge
purpose: P
questions: [Q]
perspectives: [P1]
evidence: none
expected: {lineage_required: true}
`)
	wantRefusal(t, d.Validate(), "id outside vocabulary")
	d = mustParse(t, `id: EX-K1
schema_version: 1
title: T
domain: weather
purpose: P
questions: [Q]
perspectives: [P1]
evidence: none
expected: {lineage_required: true}
`)
	wantRefusal(t, d.Validate(), "domain outside vocabulary")
	d = mustParse(t, `id: EX-K1
schema_version: 1
title: T
domain: knowledge
purpose: P
questions: [Q]
perspectives: [P1]
evidence: none
expected: {lineage_required: true}
risk_class: extreme
`)
	wantRefusal(t, d.Validate(), "risk class outside vocabulary")
	d = mustParse(t, `id: EX-K1
schema_version: 1
title: T
domain: knowledge
purpose: P
questions: [Q]
perspectives: [P1]
evidence: none
expected: {lineage_required: true}
validation_class: smoke
`)
	wantRefusal(t, d.Validate(), "validation class outside vocabulary")
	_ = base
}

// RAT-A1-R-F1 posture — an incomplete evidence record is refused.
func TestF1IncompleteEvidenceRecordRefused(t *testing.T) {
	d := mustParse(t, `id: EX-K1
schema_version: 1
title: T
domain: knowledge
purpose: P
questions: [Q]
perspectives: [P1]
evidence:
  - id: E1
    source: observational record
expected: {lineage_required: true}
`)
	wantRefusal(t, d.Validate(), "evidence record missing content")
}
