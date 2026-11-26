package admission

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/store"
)

// The tests in this file are observation-only: they assert the behaviour the
// pipeline inherited from the fused provider Persist sequences (REAL-LAT-02
// PL-3). They introduce no new admission semantics.

func runGate(ref store.RecordRef) error { return nil }

// runTrustGate is the test's Layer A authority-trust gate: it accepts
// everything and records that it saw the admission (observation only — the
// real gate is authoritytrust.AdmitGate, exercised in internal/authoritytrust
// and the estate tests).
func runTrustGate(ref store.RecordRef, document []byte) error {
	trustGated = append(trustGated, ref)
	return nil
}

var trustGated []store.RecordRef

func runPipeline(t *testing.T, document []byte) (Outcome, error, *store.RecordRef) {
	t.Helper()
	gated := &store.RecordRef{}
	p := Pipeline{
		Arbitration: func(ref store.RecordRef) error {
			*gated = ref
			return nil
		},
		AuthorityTrustGate: runTrustGate,
	}
	out, err := p.Run(document)
	return out, err, gated
}

// TestStageNames asserts the canonical ADR-0154 D-2 stage vocabulary is the
// declared pipeline surface.
func TestStageNames(t *testing.T) {
	for stage, want := range map[Stage]string{
		StageConstruct: "construct",
		StageIngest:    "ingest",
		StageValidate:  "validate",
		StageArbitrate: "arbitrate",
		StageCoerce:    "coerce",
	} {
		if string(stage) != want {
			t.Fatalf("stage %q misnamed: %q", want, string(stage))
		}
	}
}

// TestRunAdmitsConformantDocument asserts the admit path: a conformant
// document constructs to its envelope reference, arbitrates through the
// supplied gate, and commits its document byte-exact (coerce stage is the
// identity normal-form on the raw path).
func TestRunAdmitsConformantDocument(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "generated", "assertion-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	out, err, gated := runPipeline(t, data)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if out.Ref.Class != "FA-ASSERTION" || out.Ref.ID == "" {
		t.Fatalf("admitted ref unexpected: %s", out.Ref.String())
	}
	if *gated != out.Ref {
		t.Fatalf("arbitrate gate saw %s, want %s", gated.String(), out.Ref.String())
	}
	if string(out.Document) != string(data) {
		t.Fatalf("coerce stage rewrote the document (identity-preserving posture violated)")
	}
}

// TestValidateVerdictPrecedesConstructFailure asserts the fail-closed
// precedence rule: for a document that fails both construct and validate,
// the validate stage's error wins — byte-identical to the fused sequence in
// which validation ran before envelope construction.
func TestValidateVerdictPrecedesConstructFailure(t *testing.T) {
	// Fails construct (missing type → "envelope missing type") and validate
	// (unknown envelope key "bogus" → first violation "unknown envelope key").
	document := []byte("revision: 12\nbogus: x\nobject:\n  Id: 01ARZ3NDEKTSV4RRFFQ69G5FAV\n")
	_, err, _ := runPipeline(t, document)
	if err == nil {
		t.Fatalf("expected fail-closed rejection")
	}
	if !store.IsET1(err) {
		t.Fatalf("rejection is not ET-1: %v", err)
	}
	if got := store.ViolationRule(err); got != "E-ENVELOPE" {
		t.Fatalf("rule = %q, want E-ENVELOPE (validate verdict must win)", got)
	}
	if !strings.Contains(err.Error(), "unknown envelope key") {
		t.Fatalf("validate detail lost: %v", err)
	}
	if strings.Contains(err.Error(), "envelope missing type") {
		t.Fatalf("construct error surfaced ahead of the validate verdict: %v", err)
	}
}

// TestConstructErrorIdentity asserts the construct stage preserves the
// store.ParseEnvelope error identity exactly (ET-1, IR-1 absence
// classification), asserted on the stage directly: through Run the validate
// verdict takes precedence over a construction failure (precedence rule),
// so a construction failure surfaces only when validation passes.
func TestConstructErrorIdentity(t *testing.T) {
	document := []byte("revision: 12\ntype: FA-ASSERTION\nobject: {}\n")
	_, err := (Pipeline{}).Construct(document)
	if err == nil {
		t.Fatalf("expected fail-closed rejection")
	}
	if !store.IsET1(err) {
		t.Fatalf("rejection is not ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "record identity absent (IR-1)") {
		t.Fatalf("IR-1 absence classification lost: %v", err)
	}
}

// TestArbitrateGateFailClosed asserts the arbitrate stage returns the
// admitting surface's fail-closed decision unchanged (the provider's
// identity-conflict discipline; IA-01 §9.3).
func TestArbitrateGateFailClosed(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "generated", "assertion-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	duplicate := store.ET1("persist", "", "", "record already exists: FA-ASSERTION/x")
	p := Pipeline{Arbitration: func(ref store.RecordRef) error { return duplicate }, AuthorityTrustGate: runTrustGate}
	out, err := p.Run(data)
	if err != duplicate {
		t.Fatalf("arbitrate decision not returned unchanged: %v", err)
	}
	if out.Ref != (store.RecordRef{}) {
		t.Fatalf("failed admission produced an outcome ref: %s", out.Ref.String())
	}
}

// TestCoerceStageIsIdentity asserts the raw-path coerce stage is the
// identity normal-form (invalid degrades, never coerced — L-17).
func TestCoerceStageIsIdentity(t *testing.T) {
	document := []byte("anything: at all\n")
	if got := (Pipeline{}).Coerce(document); string(got) != string(document) {
		t.Fatalf("coerce stage rewrote the document")
	}
}

// TestAuthorityTrustGateMustBeSupplied asserts the Layer A gate is
// mandatory: a pipeline without an authority-trust gate refuses to run at
// all — admission never proceeds without Layer A (fail-closed; ADR-0157 D-2,
// REGISTRY-ARCHITECTURE PL-4 M-L5).
func TestAuthorityTrustGateMustBeSupplied(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "generated", "assertion-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	_, err = Pipeline{Arbitration: runGate}.Run(data)
	if err == nil {
		t.Fatalf("pipeline ran without a Layer A authority-trust gate")
	}
	if !strings.Contains(err.Error(), "authority trust gate must be supplied") {
		t.Fatalf("unexpected refusal: %v", err)
	}
}

// TestAuthorityTrustStageOrdering asserts the Layer A stage is layered
// above the canonical sequence — it runs after arbitrate and before coerce
// — and that its refusal blocks the admission (additive and tightening;
// PL-4 M-L5).
func TestAuthorityTrustStageOrdering(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "generated", "assertion-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	refusal := store.ET1("persist", "FF-9", "PR-3", "required provenance unanswerable")
	order := []string{}
	p := Pipeline{
		Arbitration: func(ref store.RecordRef) error {
			order = append(order, "arbitrate")
			return nil
		},
		AuthorityTrustGate: func(ref store.RecordRef, document []byte) error {
			order = append(order, "authority-trust")
			return refusal
		},
	}
	_, err = p.Run(data)
	if err != refusal {
		t.Fatalf("Layer A refusal not returned unchanged: %v", err)
	}
	if len(order) != 2 || order[0] != "arbitrate" || order[1] != "authority-trust" {
		t.Fatalf("Layer A stage order unexpected: %v", order)
	}
}
