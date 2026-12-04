// WS-14-C canonical end-to-end acceptance demonstration
// (AUTHORITY-ECOS-F-14-3-ADDENDUM-05; F14-3B-D8, F14-3-D9, F14-3-D10):
// one behavioural sequence executed identically on all three certified
// providers — filesystem (Scenario A), sqlite (Scenario B) and postgres
// (Scenario C) — realising E2E-1 through E2E-10:
//
//	E2E-1  object creation (assertion, perspective, lens, engram)
//	E2E-2  registry registration
//	E2E-3  address assignment
//	E2E-4  discovery
//	E2E-5  resolution
//	E2E-6  verification
//	E2E-7  export
//	E2E-8  import (into a fresh estate)
//	E2E-9  retirement
//	E2E-10 round-trip integrity (idempotent re-import, honest RETIRED)
//
// Plus the WS-14-C operator-surface delegates (BL-X-6/7/8): E2E-8b executes
// the DM-1 discovery chain over active estate objects; E2E-11 executes the
// fidelity walk and the derived topology validation over the opened provider
// store (the audit/validate/diagnostics/doctor delegates).
//
// The sequence mirrors the commissioned CLI walkthroughs (ADDENDUM-05
// Scenarios A/B/C); the automated suite and the operator workflow prove the
// same behaviour. The postgres scenario skips gracefully, with a clear
// directive, when no local PostgreSQL is reachable at the maintenance DSN —
// the same provider-owned posture as the postgres provider certification
// suite (AC29 reproducibility from an empty local installation).
package tests

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/addressing"
	"github.com/chorais/lattice/internal/fidelity"
	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/operator"
	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/postgres"
	"github.com/chorais/lattice/internal/topology"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

// pgReachable reports whether the maintenance PostgreSQL server is
// reachable (same posture as the provider certification suite).
func pgReachable(t *testing.T, base string) bool {
	t.Helper()
	db, err := sql.Open("pgx", base)
	if err != nil {
		return false
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return db.PingContext(ctx) == nil
}

// TestFilesystemEndToEnd executes ADDENDUM-05 Scenario A.
func TestFilesystemEndToEnd(t *testing.T) {
	root := t.TempDir()
	runEndToEnd(t,
		invocation.ProviderSpec{Name: "filesystem", Location: filepath.Join(root, "estate")},
		invocation.ProviderSpec{Name: "filesystem", Location: filepath.Join(root, "import-estate")})
}

// TestSQLiteEndToEnd executes ADDENDUM-05 Scenario B.
func TestSQLiteEndToEnd(t *testing.T) {
	root := t.TempDir()
	runEndToEnd(t,
		invocation.ProviderSpec{Name: "sqlite", Location: filepath.Join(root, "estate")},
		invocation.ProviderSpec{Name: "sqlite", Location: filepath.Join(root, "import-estate")})
}

// TestPostgresEndToEnd executes ADDENDUM-05 Scenario C against
// provider-owned, disposable certification databases (source and importing
// estates).
func TestPostgresEndToEnd(t *testing.T) {
	base := postgres.BaseDSN()
	if !pgReachable(t, base) {
		t.Skipf("local PostgreSQL not reachable at maintenance DSN (start a local server or set %s): %s", postgres.BaseDSNEnv, base)
	}
	dbDSN := func() (string, string) {
		prov, name, err := postgres.ProvisionEphemeral(base)
		if err != nil {
			t.Fatalf("provision certification database: %v", err)
		}
		_ = prov.Close()
		cfg, err := pgx.ParseConfig(base)
		if err != nil {
			t.Fatalf("parse maintenance DSN: %v", err)
		}
		cfg.Database = name
		dsn := stdlib.RegisterConnConfig(cfg)
		t.Cleanup(func() {
			if err := postgres.DropDatabase(base, name); err != nil {
				t.Logf("drop certification database %s: %v", name, err)
			}
		})
		return dsn, name
	}
	srcDSN, _ := dbDSN()
	dstDSN, _ := dbDSN()
	runEndToEnd(t,
		invocation.ProviderSpec{Name: "postgres", Location: srcDSN},
		invocation.ProviderSpec{Name: "postgres", Location: dstDSN})
}

// runEndToEnd executes the canonical behavioural sequence against one
// provider estate and its fresh importing estate.
func runEndToEnd(t *testing.T, spec, dstSpec invocation.ProviderSpec) {
	t.Helper()
	s := openOperatorOn(t, spec.Name, spec.Location)

	// FF-4 (WS-B-5 M-B5-6): the engram craft's declared Understanding Event
	// reference must resolve in the session's estate — persist the producing
	// event through its own event layer first.
	persistUnderstandingEvent(t, s, "ue-e2e-001")

	// E2E-1 — object creation across the commissioned families.
	if _, err := s.Create(operator.ClassAssertion, operator.CreateRequest{
		ID:        "sample-assertion",
		Statement: "The operator estate crafts assertions.",
	}); err != nil {
		t.Fatalf("E2E-1 %s assertion create: %v", spec.Name, err)
	}
	if _, err := s.Create(operator.ClassPerspective, operator.CreateRequest{ID: "sample-perspective"}); err != nil {
		t.Fatalf("E2E-1 %s perspective create: %v", spec.Name, err)
	}
	if _, err := s.Create(operator.ClassLens, operator.CreateRequest{ID: "sample-lens"}); err != nil {
		t.Fatalf("E2E-1 %s lens create: %v", spec.Name, err)
	}
	if _, err := s.Create(operator.ClassEngram, attributedRequest(operator.CreateRequest{
		ID:                 "sample-engram",
		PerspectiveRef:     "sample-perspective",
		KnowledgeRef:       "sample-assertion",
		UnderstandingEvent: "ue-e2e-001",
	})); err != nil {
		t.Fatalf("E2E-1 %s engram create: %v", spec.Name, err)
	}

	// E2E-2 — registry registration: every created object is enumerated.
	recs, err := s.Resolver.LookupAddresses("", "")
	if err != nil {
		t.Fatalf("E2E-2 %s lookup addresses: %v", spec.Name, err)
	}
	registered := map[string]bool{}
	for _, r := range recs {
		registered[r.Ref.ID] = true
	}
	for _, id := range []string{"sample-assertion", "sample-perspective", "sample-lens", "sample-engram"} {
		if !registered[id] {
			t.Fatalf("E2E-2 %s: object %s absent from registry registration (%d records)", spec.Name, id, len(recs))
		}
	}

	// E2E-3 — address assignment: the canonical address resolves onto the
	// created record.
	res := s.Resolver.Resolve("assertion://sample-assertion")
	if !res.Found || res.Ref != (refOf(operator.ClassAssertion, "sample-assertion")) {
		t.Fatalf("E2E-3 %s: address resolution found=%v ref=%s", spec.Name, res.Found, res.Ref)
	}

	// E2E-4 — discovery: the object query surface finds the record.
	st, err := s.Status(operator.ClassAssertion, "sample-assertion")
	if err != nil || !st.Found || st.State != string(repository.ChainActive) {
		t.Fatalf("E2E-4 %s: discovery found=%v state=%q err=%v", spec.Name, st.Found, st.State, err)
	}

	// E2E-5 — resolution: the engine delivers the materialised document.
	if len(res.Document) == 0 || !res.Visible {
		t.Fatalf("E2E-5 %s: resolution delivered no visible document", spec.Name)
	}

	// E2E-6 — verification: the stored record revalidates ACTIVE.
	v, err := s.Verify(operator.ClassAssertion, "sample-assertion")
	if err != nil || v.State != string(repository.ChainActive) {
		t.Fatalf("E2E-6 %s: verification state=%q err=%v", spec.Name, v.State, err)
	}

	// E2E-7 — export: byte-exact document envelope.
	env, err := s.Export(operator.ClassAssertion, "sample-assertion")
	if err != nil {
		t.Fatalf("E2E-7 %s: export: %v", spec.Name, err)
	}
	if env.Class != operator.ClassAssertion || env.ID != "sample-assertion" || len(env.Document) == 0 {
		t.Fatalf("E2E-7 %s: envelope class=%s id=%s", spec.Name, env.Class, env.ID)
	}

	// E2E-8 — import into a fresh estate: the object becomes created,
	// queryable and resolvable there (AC-B3-5, AC-B3-6 inbound leg).
	dst := openOperatorOn(t, dstSpec.Name, dstSpec.Location)
	ref, outcome, err := dst.Import(operator.ClassAssertion, []byte(env.Document))
	if err != nil || outcome != operator.OutcomeCreated {
		t.Fatalf("E2E-8 %s: import outcome=%v err=%v", spec.Name, outcome, err)
	}
	if ref != refOf(operator.ClassAssertion, "sample-assertion") {
		t.Fatalf("E2E-8 %s: imported ref=%s", spec.Name, ref)
	}
	dstRes := dst.Resolver.Resolve("assertion://sample-assertion")
	if !dstRes.Found || dstRes.State != repository.ChainActive {
		t.Fatalf("E2E-8 %s: imported object not resolvable in destination", spec.Name)
	}

	// E2E-8b — the DM-1 chain (discover delegate) executes and persists its
	// discovery record while the estate objects are active. Post-retirement
	// resolution withholds content fail-closed (DEL-4), so the chain runs
	// here, not at the end of the sequence.
	ct, err := addressing.RunChain(s.Store, addressing.ChainRequest{
		RequestID: "e2e-discover-" + spec.Name,
		Classes:   []string{"FA-ASSERTION", "FA-COLLECTION", "FA-ENGRAM", "FA-RELATIONSHIP"},
	}, s.Resolver)
	if err != nil {
		t.Fatalf("E2E-8b %s: discovery chain: %v", spec.Name, err)
	}
	if !ct.Monotonic {
		t.Fatalf("E2E-8b %s: discovery chain narrowing not monotonic", spec.Name)
	}

	// E2E-9 — retirement of the source object: terminal, disclosed.
	if _, err := s.Retire(operator.ClassAssertion, "sample-assertion"); err != nil {
		t.Fatalf("E2E-9 %s: retire: %v", spec.Name, err)
	}
	v, err = s.Verify(operator.ClassAssertion, "sample-assertion")
	if err != nil {
		t.Fatalf("E2E-9 %s: verify after retire errored (retirement is a state, not a defect): %v", spec.Name, err)
	}
	if v.State != string(repository.ChainRetired) {
		t.Fatalf("E2E-9 %s: verify after retire state=%q, want RETIRED", spec.Name, v.State)
	}

	// E2E-10 — round-trip integrity: re-import of the exported bytes is a
	// disclosed no-op against the present identity (IA-01 §9.3; DEL-3
	// terminality untouched), and the retired source estate still verifies
	// with its RETIRED state disclosed.
	_, outcome, err = s.Import(operator.ClassAssertion, []byte(env.Document))
	if err != nil || outcome != operator.OutcomePresentIdentical {
		t.Fatalf("E2E-10 %s: re-import into source estate outcome=%v err=%v", spec.Name, outcome, err)
	}
	_, outcome, err = dst.Import(operator.ClassAssertion, []byte(env.Document))
	if err != nil || outcome != operator.OutcomePresentIdentical {
		t.Fatalf("E2E-10 %s: re-import into destination estate outcome=%v err=%v", spec.Name, outcome, err)
	}
	v, err = s.Verify(operator.ClassAssertion, "sample-assertion")
	if err != nil || v.State != string(repository.ChainRetired) {
		t.Fatalf("E2E-10 %s: final verification state=%q err=%v", spec.Name, v.State, err)
	}

	// AC-B3-11 / AC-CLI-12 — provider behavioural equivalence is proven by
	// the identical sequence executing to identical outcomes here; the
	// cross-provider digest equivalence is asserted in
	// TestLifecycleProviderEquivalence.

	// E2E-11 — operator verification instruments (BL-X-7/BL-X-8 delegates):
	// the fidelity walk (audit/diagnostics/doctor delegate) and the derived
	// topology validation (validate/diagnostics/doctor delegate) execute
	// over the opened provider store — provider-independent, never the
	// filesystem-only fidelity.Run entry point.
	fid, err := fidelity.RunAgainst(s.Store)
	if err != nil {
		t.Fatalf("E2E-11 %s: fidelity walk: %v", spec.Name, err)
	}
	if !fid.Pass {
		t.Fatalf("E2E-11 %s: fidelity report failed: %d checks", spec.Name, len(fid.Checks))
	}
	ts, err := topology.Derive(s.Store)
	if err != nil {
		t.Fatalf("E2E-11 %s: topology derive: %v", spec.Name, err)
	}
	vr := ts.Validate()
	if !vr.Conformant {
		t.Fatalf("E2E-11 %s: topology validation non-conformant", spec.Name)
	}
}

func refOf(class, id string) store.RecordRef {
	return store.RecordRef{Class: class, ID: id}
}
