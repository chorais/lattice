package main

// BUILD-REALISATION-01 BR-2 execution tests: the live transport's operational
// parameters are declared configuration surfaces resolved under flag > env >
// default precedence. A no-flag, no-env invocation reproduces the historical
// posture exactly (AC-BR-7/AC-BR-8); invalid declarations are typed refusals;
// the closed model set (ADDENDUM-05) and the PR-5 recovery bound are
// governance of record, not configuration.

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestTransportConfigDefaultsReproduceHistoricalPosture(t *testing.T) {
	// An empty environment resolves every parameter to the declared default
	// of record — the no-flag invocation posture (AC-BR-7).
	t.Setenv("WS_D_LLM_ENDPOINT", "")
	t.Setenv("WS_D_LLM_MODEL", "")
	t.Setenv("LATTICE_TEST_LLM_NUM_CTX", "")
	t.Setenv("LATTICE_TEST_LLM_NUM_PREDICT", "")
	tc, err := resolveLLMTransport(llmTransportConfig{})
	if err != nil {
		t.Fatalf("resolveLLMTransport: %v", err)
	}
	if tc.endpoint != llmEndpointDefault || tc.model != llmModelDefault {
		t.Fatalf("default endpoint/model drifted: %q/%q", tc.endpoint, tc.model)
	}
	if tc.numCtx != llmNumCtxDefault || tc.numPredict != llmNumPredDefault {
		t.Fatalf("default budget drifted: %d/%d", tc.numCtx, tc.numPredict)
	}
	if tc.maxAttempts != llmMaxAttempts {
		t.Fatalf("default attempt bound drifted: %d", tc.maxAttempts)
	}
}

func TestTransportConfigPrecedenceFlagOverEnvOverDefault(t *testing.T) {
	t.Setenv("WS_D_LLM_ENDPOINT", "http://env-endpoint:11434")
	t.Setenv("WS_D_LLM_MODEL", "gemma4:12b")
	t.Setenv("LATTICE_TEST_LLM_NUM_CTX", "4096")
	tc, err := resolveLLMTransport(llmTransportConfig{
		endpoint: "http://flag-endpoint:11434", numCtx: 16384,
	})
	if err != nil {
		t.Fatalf("resolveLLMTransport: %v", err)
	}
	if tc.endpoint != "http://flag-endpoint:11434" {
		t.Fatalf("flag endpoint lost to env: %q", tc.endpoint)
	}
	if tc.model != "gemma4:12b" {
		t.Fatalf("env model lost: %q", tc.model)
	}
	if tc.numCtx != 16384 {
		t.Fatalf("flag numCtx lost to env: %d", tc.numCtx)
	}
	if tc.numPredict != llmNumPredDefault {
		t.Fatalf("undeclared numPredict drifted from default: %d", tc.numPredict)
	}
	// Env fallback where the flag is silent: model and endpoint resolve from
	// the environment when the flags are undeclared.
	tc, err = resolveLLMTransport(llmTransportConfig{})
	if err != nil {
		t.Fatalf("resolveLLMTransport: %v", err)
	}
	if tc.endpoint != "http://env-endpoint:11434" {
		t.Fatalf("env endpoint fallback lost: %q", tc.endpoint)
	}
}

func TestTransportConfigFlagModelBoundByClosedSet(t *testing.T) {
	t.Setenv("WS_D_LLM_MODEL", "")
	_, err := resolveLLMTransport(llmTransportConfig{model: "claude:latest"})
	if err == nil || !strings.Contains(err.Error(), "-llm-model") {
		t.Fatalf("unauthorised flag model not refused with flag surface named: %v", err)
	}
}

func TestTransportConfigMaxAttemptsGovernedBound(t *testing.T) {
	for _, bad := range []int{-1, 4} {
		_, err := resolveLLMTransport(llmTransportConfig{maxAttempts: bad})
		if err == nil || !strings.Contains(err.Error(), "PR-5") {
			t.Fatalf("attempt bound %d not refused against the governed range: %v", bad, err)
		}
	}
	tc, err := resolveLLMTransport(llmTransportConfig{maxAttempts: 1})
	if err != nil || tc.maxAttempts != 1 {
		t.Fatalf("tightened bound 1 must be admissible: %v %+v", err, tc)
	}
}

func TestRecoveryTightenedBoundExecutesAndDiscloses(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()
	t.Setenv("WS_D_LLM_ENDPOINT", srv.URL)
	cfg := runConfig{
		journalOut:   filepath.Join(t.TempDir(), "journal.yaml"),
		llmTransport: llmTransportConfig{maxAttempts: 1},
	}
	_, rec, err := executeLLMWithRecovery(cfg, map[string]string{}, debugProviderRequest())
	if err == nil {
		t.Fatal("an all-attempts-refused run must fail closed")
	}
	if calls != 1 {
		t.Fatalf("tightened bound executed %d attempts, want 1", calls)
	}
	if rec.Bound != 1 || len(rec.Attempts) != 1 {
		t.Fatalf("lineage does not reflect the tightened bound: %+v", rec)
	}
	disc := rec.disclosure()
	if !strings.Contains(disc, "max 1 attempts") {
		t.Fatalf("disclosure does not render the runtime bound: %s", disc)
	}
}
