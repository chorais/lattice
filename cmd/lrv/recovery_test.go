package main

// POSTURE-REVIEW-01 execution tests: the mechanical fidelity gate (PR-1),
// the explanation-shape finding (PR-8), the declared execution salt (PR-4),
// the completion-signal gate (PR-3), the transport-failure capture (PR-2)
// and the bounded recovery loop (PR-5). The echo path of record is asserted
// unchanged: no live-only disclosure may appear on an echo journal.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/generation"
	"github.com/chorais/lattice/internal/journal"
	"github.com/chorais/lattice/internal/perspective"
)

// ——— PR-1: quote-fidelity classifier ———

func TestClassifyQuoteFidelityGrades(t *testing.T) {
	declared := "The wheel has no memory of the road."
	cases := []struct {
		name  string
		quote string
		want  string
	}{
		{"verbatim", "The wheel has no memory of the road.", fidelityVerbatim},
		{"fringe punctuation", "The wheel has no memory of the road", fidelityFringe},
		{"fringe case", "the wheel has no memory of the road.", fidelityFringe},
		{"elided tail", "The wheel has no memory", fidelityElided},
		{"negation elision is substituted", "The wheel has a memory of the road.", fidelitySubstituted},
		{"word substitution", "The wheel has no recollection of the road.", fidelitySubstituted},
		{"invented addition", "Truly, the wheel has no memory of the road.", fidelitySubstituted},
	}
	for _, c := range cases {
		grade, detail := classifyQuoteFidelity(c.quote, declared)
		if grade != c.want {
			t.Fatalf("%s: grade %q, want %q (detail %q)", c.name, grade, c.want, detail)
		}
		if detail == "" {
			t.Fatalf("%s: empty classifier detail", c.name)
		}
	}
}

func TestFidelityHistogramCountsAndDefects(t *testing.T) {
	quotations := map[string]string{
		"FA-ASSERTION/asrt-a": "Alpha beta gamma.",
		"FA-ASSERTION/asrt-b": "Delta epsilon.",
	}
	out := generation.ProviderOutput{
		Evidence: []generation.ProviderEvidence{
			{Ordinal: 0, Reference: gen.RecordReference{TargetClass: "FA-ASSERTION", Identifier: "asrt-a"}, Quote: "Alpha beta gamma."},
			{Ordinal: 1, Reference: gen.RecordReference{TargetClass: "FA-ASSERTION", Identifier: "asrt-a"}, Quote: "Alpha beta."},
			{Ordinal: 2, Reference: gen.RecordReference{TargetClass: "FA-ASSERTION", Identifier: "asrt-b"}, Quote: "Delta zeta."},
		},
	}
	hist, defects := fidelityHistogram(out, quotations)
	if !strings.Contains(hist, "Verbatim=1") || !strings.Contains(hist, "Elided=1") || !strings.Contains(hist, "Substituted=1") {
		t.Fatalf("unexpected histogram %q", hist)
	}
	if len(defects) != 1 || !strings.Contains(defects[0], "asrt-b") {
		t.Fatalf("unexpected defects %v", defects)
	}
}

// ——— PR-8: explanation-shape finding ———

func TestClassifyExplanationShape(t *testing.T) {
	focused := "This run interpreted the admitted estate and proposed nothing."
	summary := "A short summary of the estate."
	class, _ := classifyExplanationShape(focused, summary)
	if class != shapeFocused {
		t.Fatalf("focused explanation graded %q", class)
	}
	dump := strings.Repeat("## Section\n\nBody text about the estate.\n\n", 40)
	class, detail := classifyExplanationShape(dump, summary)
	if class != shapeDump {
		t.Fatalf("dump explanation graded %q", class)
	}
	if !strings.Contains(detail, "section-header") {
		t.Fatalf("dump detail lacks header count: %q", detail)
	}
}

// ——— PR-4: declared execution salt ———

func TestNewLLMProviderRefusesEmptySalt(t *testing.T) {
	_, err := newLLMProvider(filepath.Join(t.TempDir(), "captures"), nil, "", llmTransportConfig{})
	if err == nil || !strings.Contains(err.Error(), "execution salt") {
		t.Fatalf("empty salt not refused: %v", err)
	}
}

// debugProviderRequest builds the minimal non-nil request the render path
// dereferences: Goal, Strategy and WorkingSet are always populated by the
// real RS-7/RS-8/RS-4 chain; a nil one is a test-only construction error
// (the render path dereferences them without guards, as every recorded run
// exercised).
func debugProviderRequest() generation.ProviderRequest {
	return generation.ProviderRequest{
		Goal:       &generation.ResolvedReasoningGoal{Aim: "debug aim", Digest: "debug-goal-digest"},
		Strategy:   &generation.ResolvedStrategy{Vocabularies: generation.StrategyVocabularies{FindingClasses: []string{"Structural"}}, Digest: "debug-strategy-digest"},
		WorkingSet: &perspective.WorkingSet{Digest: "debug-workingset-digest"},
	}
}

func TestSaltMetadataLineRendered(t *testing.T) {
	p := &llmProvider{salt: "SALT-123"}
	prompt, err := p.renderPrompt(debugProviderRequest())
	if err != nil {
		t.Fatalf("renderPrompt: %v", err)
	}
	if !strings.HasSuffix(prompt, "\nEXECUTION SALT: SALT-123\n") {
		t.Fatalf("salt metadata line not rendered as the prompt's final line: %q", prompt[len(prompt)-60:])
	}
}

func TestNewSaltUnique(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 32; i++ {
		s, err := newSalt()
		if err != nil {
			t.Fatalf("newSalt: %v", err)
		}
		if len(s) != 36 || s[8] != '-' || s[13] != '-' {
			t.Fatalf("salt %q is not UUID-format", s)
		}
		if seen[s] {
			t.Fatalf("salt %q minted twice", s)
		}
		seen[s] = true
	}
}

// ——— PR-2/PR-3: transport-error capture and completion gate ———

func TestTransportErrorCapturedOnNon200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()
	t.Setenv("WS_D_LLM_ENDPOINT", srv.URL)
	dir := filepath.Join(t.TempDir(), "captures")
	p, err := newLLMProvider(dir, map[string]string{}, "SALT-1", llmTransportConfig{})
	if err != nil {
		t.Fatalf("newLLMProvider: %v", err)
	}
	_, err = p.Execute(debugProviderRequest())
	if err == nil || !strings.Contains(err.Error(), "Transport") {
		t.Fatalf("transport refusal expected: %v", err)
	}
	data, readErr := os.ReadFile(filepath.Join(dir, "transport-error.json"))
	if readErr != nil {
		t.Fatalf("transport-error.json not captured: %v", readErr)
	}
	var te llmTransportError
	if jsonErr := json.Unmarshal(data, &te); jsonErr != nil {
		t.Fatalf("transport-error.json not valid JSON: %v", jsonErr)
	}
	if te.ErrorClass != "Transport" || te.Completed {
		t.Fatalf("unexpected transport-error content: %+v", te)
	}
}

func TestCompletionGateRefusesNonStop(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"model":"gemma4:26b","done_reason":"length","done":true,"eval_count":42,"prompt_eval_count":7,"message":{"content":"{\"schema_version\":\"ur-1\"}"}}`))
	}))
	defer srv.Close()
	t.Setenv("WS_D_LLM_ENDPOINT", srv.URL)
	dir := filepath.Join(t.TempDir(), "captures")
	p, err := newLLMProvider(dir, map[string]string{}, "SALT-1", llmTransportConfig{})
	if err != nil {
		t.Fatalf("newLLMProvider: %v", err)
	}
	_, err = p.Execute(debugProviderRequest())
	if err == nil || !strings.Contains(err.Error(), "completion signal") {
		t.Fatalf("completion refusal expected: %v", err)
	}
	data, readErr := os.ReadFile(filepath.Join(dir, "completion.json"))
	if readErr != nil {
		t.Fatalf("completion.json not captured: %v", readErr)
	}
	var comp llmCompletion
	if jsonErr := json.Unmarshal(data, &comp); jsonErr != nil {
		t.Fatalf("completion.json not valid JSON: %v", jsonErr)
	}
	if comp.DoneReason != "length" || comp.EvalCount != 42 || comp.PromptEvalCount != 7 {
		t.Fatalf("unexpected completion capture: %+v", comp)
	}
}

// ——— PR-5: bounded recovery loop ———

func TestRecoveryLoopBoundedAndDisclosed(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()
	t.Setenv("WS_D_LLM_ENDPOINT", srv.URL)
	base := filepath.Join(t.TempDir(), "journal.yaml")
	cfg := runConfig{journalOut: base}
	_, rec, err := executeLLMWithRecovery(cfg, map[string]string{}, debugProviderRequest())
	if err == nil {
		t.Fatal("an all-attempts-refused run must fail closed")
	}
	if calls != llmMaxAttempts {
		t.Fatalf("provider called %d times, want %d (bounded retry)", calls, llmMaxAttempts)
	}
	if len(rec.Attempts) != llmMaxAttempts {
		t.Fatalf("attempt lineage has %d entries, want %d", len(rec.Attempts), llmMaxAttempts)
	}
	// Attempt 1 captures into the plain base capture dir; retries into
	// suffixed dirs; every capture exists with its transport-error evidence;
	// salts are declared and distinct.
	salts := map[string]bool{}
	for i, a := range rec.Attempts {
		wantDir := deriveCaptureDir(base)
		if i > 0 {
			wantDir += "-a" + fmt.Sprintf("%d", i+1)
		}
		if a.CaptureDir != wantDir {
			t.Fatalf("attempt %d capture dir %q, want %q", a.Index, a.CaptureDir, wantDir)
		}
		if _, statErr := os.Stat(filepath.Join(a.CaptureDir, "transport-error.json")); statErr != nil {
			t.Fatalf("attempt %d transport evidence missing: %v", a.Index, statErr)
		}
		if a.Outcome != "provider-refused" || a.Trigger != "Transport" {
			t.Fatalf("attempt %d lineage %+v", a.Index, a)
		}
		if salts[a.Salt] {
			t.Fatalf("salt %s reused across attempts", a.Salt)
		}
		salts[a.Salt] = true
	}
	if rec.Accepted != 0 {
		t.Fatalf("no attempt may be recorded accepted: %d", rec.Accepted)
	}
	disc := rec.disclosure()
	for _, want := range []string{"attempt 1", "attempt 2", "attempt 3", "provider-refused"} {
		if !strings.Contains(disc, want) {
			t.Fatalf("disclosure lacks %q: %s", want, disc)
		}
	}
}

// ——— Journal carriage ———

func TestRecoveryOptionalStagesInVocabulary(t *testing.T) {
	found := 0
	for _, s := range journal.OptionalStageNames() {
		if s == journal.StageProviderRecovery || s == journal.StageQuestionCoverage {
			found++
		}
	}
	if found != 2 {
		t.Fatalf("POSTURE-REVIEW-01 optional stages not in the closed vocabulary (found %d)", found)
	}
	b := journal.NewBuilder()
	if err := b.SetOptional(journal.StageProviderRecovery, journal.OptionalPresent, "lineage"); err != nil {
		t.Fatalf("Provider Recovery stage refused: %v", err)
	}
	if err := b.SetOptional(journal.StageQuestionCoverage, journal.OptionalPresent, "coverage"); err != nil {
		t.Fatalf("Question Coverage stage refused: %v", err)
	}
}

func TestEchoJournalCarriesNoLiveDisclosure(t *testing.T) {
	out := filepath.Join(t.TempDir(), "journal.yaml")
	err := run(runConfig{
		journalOut: out, example: "EX-K1-HARNESS", corpusVersion: "lrv-corpus-v1",
		executedAt: "2026-12-07T00:00:00Z", provider: "echo",
	})
	if err != nil {
		t.Fatalf("echo run: %v", err)
	}
	data, readErr := os.ReadFile(out)
	if readErr != nil {
		t.Fatalf("read journal: %v", readErr)
	}
	for _, stage := range []string{journal.StageProviderRecovery, journal.StageQuestionCoverage} {
		if strings.Contains(string(data), stage) {
			t.Fatalf("echo journal carries live-only disclosure %q — the echo path must remain byte-identical to every recorded run (AC-PR-1)", stage)
		}
	}
	if _, verr := journal.Verify(data); verr != nil {
		t.Fatalf("echo journal no longer verifies: %v", verr)
	}
}
