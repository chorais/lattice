package operator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// openTestSession opens a filesystem-provider session over a fresh
// temporary location.
func openTestSession(t *testing.T) *Session {
	t.Helper()
	loc := t.TempDir()
	s, err := Open(invocation.ProviderSpec{Name: "filesystem", Location: loc})
	if err != nil {
		t.Fatalf("open session: %v", err)
	}
	t.Cleanup(s.Close)
	return s
}

// TestCreateLifecycleFamilies crafts and persists one record of every
// lifecycle family over Registry Mode admission (AC-B3-1; the engram's
// Understanding Event reference resolves — FF-4 typed refusal, WS-B-5
// M-B5-6 — while the perspective/knowledge references remain dangling by
// design: reference existence is not an admission concern for them, as the
// tombstone corpus proves).
func TestCreateLifecycleFamilies(t *testing.T) {
	s := openTestSession(t)
	// FF-4 (WS-B-5 M-B5-6): the engram craft's declared event reference must
	// resolve in the session's estate — persist the producing event first.
	ec := completedAttributedEvent(t, "ue-op-001")
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}
	for _, tc := range []struct {
		class string
		req   CreateRequest
	}{
		{ClassAssertion, CreateRequest{ID: "asrt-op-001", Statement: "The operator estate crafts assertions."}},
		{ClassPerspective, CreateRequest{ID: "persp-op-001", Purpose: "Operator perspective."}},
		{ClassLens, CreateRequest{ID: "lens-op-001", Purpose: "Operator lens."}},
		{ClassEngram, attributedRequest(CreateRequest{ID: "engram-op-001", Name: "Operator engram", UnderstandingEvent: "ue-op-001"})},
	} {
		ref, err := s.Create(tc.class, tc.req)
		if err != nil {
			t.Fatalf("create %s: %v", tc.class, err)
		}
		if ref != (store.RecordRef{Class: tc.class, ID: tc.req.ID}) {
			t.Fatalf("create %s: ref = %s", tc.class, ref)
		}
	}
}

// TestUpdateAssertionSupersedes exercises the FA-ASSERTION update path:
// the successor binds exactly one same-class predecessor (UPS-1) and the
// chain advances at the tip (UPS-8).
func TestUpdateAssertionSupersedes(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassAssertion, CreateRequest{ID: "asrt-upd-001", Statement: "First statement."}); err != nil {
		t.Fatalf("create: %v", err)
	}
	ref, outcome, err := s.Update(ClassAssertion, "asrt-upd-001", CreateRequest{ID: "ignored", Statement: "Second statement."})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if outcome != OutcomeSuperseded {
		t.Fatalf("update outcome = %s", outcome)
	}
	if ref != (store.RecordRef{Class: ClassAssertion, ID: "asrt-upd-001-2"}) {
		t.Fatalf("successor ref = %s", ref)
	}
	st, err := s.Status(ClassAssertion, "asrt-upd-001")
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if !st.Found || st.State != string(repository.ChainActive) || st.Ref.ID != "asrt-upd-001-2" {
		t.Fatalf("status after update: found=%v state=%s ref=%s", st.Found, st.State, st.Ref)
	}
	if !strings.Contains(string(st.Document), "Second statement.") {
		t.Fatalf("successor document not delivered: %s", st.Document)
	}
}

// TestUpdateBindinglessFamiliesRefused discloses the UPS-9 posture: only
// classes declaring the Supersedes binding field can supersede. The
// refusal is honest, typed and routed — never a silent no-op.
func TestUpdateBindinglessFamiliesRefused(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassPerspective, CreateRequest{ID: "persp-upd-001"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	_, _, err := s.Update(ClassPerspective, "persp-upd-001", CreateRequest{})
	if err == nil {
		t.Fatalf("update of FA-PERSPECTIVE must be refused (UPS-9: no declared binding field)")
	}
	if !strings.Contains(err.Error(), "UPS-9") && !strings.Contains(err.Error(), "Supersedes") {
		t.Fatalf("refusal does not disclose the binding rule: %v", err)
	}
}

// TestRetireTerminality exercises the retirement path (DEL-1..4): the
// tombstone retires the whole chain, current surfaces disclose RETIRED,
// content is withheld (VG-2) and further supersession is refused (DEL-3).
func TestRetireTerminality(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassAssertion, CreateRequest{ID: "asrt-ret-001", Statement: "To be retired."}); err != nil {
		t.Fatalf("create: %v", err)
	}
	tomb, err := s.Retire(ClassAssertion, "asrt-ret-001")
	if err != nil {
		t.Fatalf("retire: %v", err)
	}
	if tomb.Class != ClassAssertion || !strings.HasPrefix(tomb.ID, "asrt-ret-001-tomb") {
		t.Fatalf("tombstone ref = %s", tomb)
	}
	st, err := s.Status(ClassAssertion, "asrt-ret-001")
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if !st.Found || st.State != string(repository.ChainRetired) {
		t.Fatalf("status after retire: found=%v state=%s", st.Found, st.State)
	}
	if st.Document != nil {
		t.Fatalf("retired content must be withheld (VG-2): %s", st.Document)
	}
	if _, _, err := s.Update(ClassAssertion, "asrt-ret-001", CreateRequest{}); err == nil {
		t.Fatalf("supersession of a retired chain must be refused (DEL-3)")
	}
	// Retirement is terminal and single-current: a second retire refuses.
	if _, err := s.Retire(ClassAssertion, "asrt-ret-001"); err == nil {
		t.Fatalf("second retirement of one chain must be refused (DEL-3/INV-11-3)")
	}
}

// TestExportImportRoundTrip exercises the commissioned round trip
// (ADDENDUM-05, E2E-10, AC-B3-6): export renders the active document,
// import re-admits it. Import before retirement CREATES nothing (identity
// present) and discloses PRESENT-IDENTICAL; import of divergent content
// refuses ET-1.
func TestExportImportRoundTrip(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassAssertion, CreateRequest{ID: "asrt-rt-001", Statement: "Round trip."}); err != nil {
		t.Fatalf("create: %v", err)
	}
	env, err := s.Export(ClassAssertion, "asrt-rt-001")
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if env.Class != ClassAssertion || env.ID != "asrt-rt-001" {
		t.Fatalf("envelope identity = %s/%s", env.Class, env.ID)
	}
	ref, outcome, err := s.Import(ClassAssertion, []byte(env.Document))
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if outcome != OutcomePresentIdentical {
		t.Fatalf("import outcome = %s, want PRESENT-IDENTICAL", outcome)
	}
	if ref != (store.RecordRef{Class: ClassAssertion, ID: "asrt-rt-001"}) {
		t.Fatalf("import ref = %s", ref)
	}
	// Divergent content refuses.
	divergent := "revision: 14\ntype: FA-ASSERTION\nobject:\n  Id: asrt-rt-001\n  Statement: divergent\n"
	if _, _, err := s.Import(ClassAssertion, []byte(divergent)); err == nil {
		t.Fatalf("import of divergent content must refuse (IA-01 §9.3)")
	}
	// Class mismatch refuses.
	if _, _, err := s.Import(ClassPerspective, []byte(env.Document)); err == nil {
		t.Fatalf("import class mismatch must refuse")
	}
	// Import of a new identity creates through Registry Mode admission.
	doc2 := strings.Replace(env.Document, "Id: asrt-rt-001", "Id: asrt-rt-002", 1)
	ref2, outcome2, err := s.Import(ClassAssertion, []byte(doc2))
	if err != nil {
		t.Fatalf("import new identity: %v", err)
	}
	if outcome2 != OutcomeCreated || ref2.ID != "asrt-rt-002" {
		t.Fatalf("import new identity: ref=%s outcome=%s", ref2, outcome2)
	}
}

// TestExportRetiredWithheld discloses the export posture for retired
// identities: content is withheld (VG-2); the refusal is honest.
func TestExportRetiredWithheld(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassAssertion, CreateRequest{ID: "asrt-exp-001"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := s.Retire(ClassAssertion, "asrt-exp-001"); err != nil {
		t.Fatalf("retire: %v", err)
	}
	if _, err := s.Export(ClassAssertion, "asrt-exp-001"); err == nil {
		t.Fatalf("export of a retired identity must be withheld (VG-2)")
	}
	if _, err := s.Export(ClassAssertion, "asrt-exp-absent"); err == nil {
		t.Fatalf("export of an absent identity must refuse (ET-2)")
	}
}

// TestRetiredImportPresentIdentical exercises the ADDENDUM-05 canonical
// sequence tail: export → retire → import → verify. The retired record is
// present with byte-identical content, so import succeeds as a disclosed
// no-op (nothing is written; DEL-3 terminality is untouched) and verify
// passes with the RETIRED state disclosed.
func TestRetiredImportPresentIdentical(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassAssertion, CreateRequest{ID: "asrt-e2e-001", Statement: "Canonical scenario."}); err != nil {
		t.Fatalf("create: %v", err)
	}
	env, err := s.Export(ClassAssertion, "asrt-e2e-001")
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	exported := env.Document
	if _, err := s.Retire(ClassAssertion, "asrt-e2e-001"); err != nil {
		t.Fatalf("retire: %v", err)
	}
	_, outcome, err := s.Import(ClassAssertion, []byte(exported))
	if err != nil {
		t.Fatalf("import after retire: %v", err)
	}
	if outcome != OutcomePresentIdentical {
		t.Fatalf("import outcome = %s, want PRESENT-IDENTICAL", outcome)
	}
	st, err := s.Verify(ClassAssertion, "asrt-e2e-001")
	if err != nil {
		t.Fatalf("verify after retire: %v", err)
	}
	if !st.Found || st.State != string(repository.ChainRetired) {
		t.Fatalf("verify after retire: found=%v state=%s", st.Found, st.State)
	}
}

// TestConfigResolution exercises the declared precedence order: flags >
// environment > configuration file > defaults (AC-CLI-7, AC-B3-7).
func TestConfigResolution(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := SaveConfigFile(cfgPath, Config{Provider: "sqlite", Location: filepath.Join(dir, "l.db")}); err != nil {
		t.Fatalf("save config: %v", err)
	}
	t.Setenv(EnvLocation, "")
	t.Setenv(EnvProvider, "")
	// Defaults when no file exists.
	cfg, err := ResolveConfig("", "", filepath.Join(dir, "absent.yaml"))
	if err != nil || cfg.Provider != DefaultProvider || cfg.Location != "" {
		t.Fatalf("default resolution = %+v err %v", cfg, err)
	}
	// File applies.
	cfg, err = ResolveConfig("", "", cfgPath)
	if err != nil || cfg.Provider != "sqlite" || cfg.Location == "" {
		t.Fatalf("file resolution = %+v err %v", cfg, err)
	}
	// Environment overrides file.
	t.Setenv(EnvProvider, "postgres")
	cfg, err = ResolveConfig("", "", cfgPath)
	if err != nil || cfg.Provider != "postgres" || cfg.Location == "" {
		t.Fatalf("env resolution = %+v err %v", cfg, err)
	}
	// Flags override environment.
	cfg, err = ResolveConfig("sqlite", "", cfgPath)
	if err != nil || cfg.Provider != "sqlite" {
		t.Fatalf("flag resolution = %+v err %v", cfg, err)
	}
	// Undeclared provider refuses.
	if _, err := ResolveConfig("oracle", "", cfgPath); err == nil {
		t.Fatalf("undeclared provider must refuse")
	}
	if _, err := ResolveConfig("", "", cfgPath); err != nil {
		t.Fatalf("env-declared provider refused: %v", err)
	}
}

// TestMalformedConfigRefused discloses the fail-closed config posture.
func TestMalformedConfigRefused(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("provider: [unclosed"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := ResolveConfig("", "", cfgPath); err == nil {
		t.Fatalf("malformed config must refuse")
	}
}
