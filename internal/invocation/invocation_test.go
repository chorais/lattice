// Invocation substrate tests (ECOS-F:6:1 S-3): the Scoped Runtime Invocation
// Surface hosting seam. The substrate implements no behaviour — the tests
// pin its fail-closed posture: an unregistered kind degrades explicitly
// (ErrNotRealised, never success-shaped), provider selection is ET-1
// fail-closed on unknown providers, and the enumeration capability gate
// refuses to open against an undeclared capability.
package invocation

import (
	"errors"
	"fmt"
	"testing"

	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/postgres"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

// stubExecutor is a registered behaviour stand-in: it proves the substrate
// routes to the executor and hands it the opened store, and nothing more.
type stubExecutor struct {
	kind Kind
	fn   func(st store.Store, payload []byte) ([]byte, error)
}

func (e stubExecutor) Kind() Kind { return e.kind }
func (e stubExecutor) Execute(st store.Store, payload []byte) ([]byte, error) {
	return e.fn(st, payload)
}

func openFilesystemRuntime(t *testing.T) *Runtime {
	t.Helper()
	rt, err := Open(ProviderSpec{Name: "filesystem", Location: t.TempDir()})
	if err != nil {
		t.Fatalf("open filesystem runtime: %v", err)
	}
	t.Cleanup(rt.Close)
	return rt
}

// The substrate hosts the store: capability is declared, never implied.
func TestOpenDeclaresEnumerationCapability(t *testing.T) {
	rt := openFilesystemRuntime(t)
	caps := rt.Store().Capabilities()
	if !caps.SupportsEnumeration {
		t.Fatalf("filesystem runtime opened with undeclared enumeration capability: %+v", caps)
	}
}

// Dispatch with no registered executor is an explicit degradation for every
// chartered kind (B-8, B-9): ErrNotRealised, zero response, never
// success-shaped.
func TestDispatchNotRealisedFailClosed(t *testing.T) {
	rt := openFilesystemRuntime(t)
	for _, kind := range []Kind{KindDiscovery, KindQuery} {
		resp, err := rt.Dispatch(Request{Kind: kind})
		if err == nil {
			t.Fatalf("dispatch %q succeeded without a registered executor", kind)
		}
		if !errors.Is(err, ErrNotRealised) {
			t.Fatalf("dispatch %q degraded with unexpected error: %v", kind, err)
		}
		if resp.Kind != "" || resp.Payload != nil {
			t.Fatalf("dispatch %q returned a success-shaped response: %+v", kind, resp)
		}
	}
}

// An unknown kind is also an explicit degradation, not a panic or a guess.
func TestDispatchUnknownKindFailClosed(t *testing.T) {
	rt := openFilesystemRuntime(t)
	resp, err := rt.Dispatch(Request{Kind: Kind("other")})
	if !errors.Is(err, ErrNotRealised) {
		t.Fatalf("unknown kind not degraded as not-realised: %v", err)
	}
	if resp.Kind != "" || resp.Payload != nil {
		t.Fatalf("unknown kind returned a success-shaped response: %+v", resp)
	}
}

// A registered executor receives the opened provider store; the substrate
// consumes its outcome verbatim.
func TestDispatchRegisteredExecutorReceivesStore(t *testing.T) {
	rt := openFilesystemRuntime(t)
	rt.Register(stubExecutor{
		kind: KindQuery,
		fn: func(st store.Store, payload []byte) ([]byte, error) {
			if st == nil {
				return nil, fmt.Errorf("executor received no store")
			}
			if !st.Capabilities().SupportsEnumeration {
				return nil, fmt.Errorf("executor received a store without declared enumeration capability")
			}
			refs, err := st.Enumerate("FA-ASSERTION")
			if err != nil {
				return nil, err
			}
			return []byte(fmt.Sprintf("enumerated=%d", len(refs))), nil
		},
	})
	resp, err := rt.Dispatch(Request{Kind: KindQuery})
	if err != nil {
		t.Fatalf("registered dispatch failed: %v", err)
	}
	if resp.Kind != KindQuery {
		t.Fatalf("response kind mismatch: %q", resp.Kind)
	}
	if string(resp.Payload) != "enumerated=0" {
		t.Fatalf("unexpected executor outcome: %q", resp.Payload)
	}
}

// An executor failure propagates verbatim — the substrate never converts a
// behavioural failure into success.
func TestDispatchExecutorFailurePropagates(t *testing.T) {
	rt := openFilesystemRuntime(t)
	sentinel := errors.New("behaviour failure")
	rt.Register(stubExecutor{kind: KindDiscovery, fn: func(store.Store, []byte) ([]byte, error) {
		return nil, sentinel
	}})
	resp, err := rt.Dispatch(Request{Kind: KindDiscovery})
	if !errors.Is(err, sentinel) {
		t.Fatalf("executor failure not propagated: %v", err)
	}
	if resp.Kind != "" || resp.Payload != nil {
		t.Fatalf("failed dispatch returned a success-shaped response: %+v", resp)
	}
}

// Provider selection is ET-1 fail-closed: unknown provider, empty location.
func TestOpenUnknownProviderFailClosed(t *testing.T) {
	_, err := Open(ProviderSpec{Name: "oracle", Location: t.TempDir()})
	if err == nil {
		t.Fatalf("unknown provider opened")
	}
	if !store.IsET1(err) {
		t.Fatalf("unknown provider not ET-1 fail closed: %v", err)
	}
	_, err = Open(ProviderSpec{Name: "filesystem", Location: ""})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("empty location not ET-1 fail closed: %v", err)
	}
}

// The sqlite leg of the runtime surface.
func TestOpenSQLite(t *testing.T) {
	rt, err := Open(ProviderSpec{Name: "sqlite", Location: t.TempDir()})
	if err != nil {
		t.Fatalf("open sqlite runtime: %v", err)
	}
	defer rt.Close()
	if !rt.Store().Capabilities().SupportsEnumeration {
		t.Fatalf("sqlite runtime opened with undeclared enumeration capability")
	}
}

// The postgres leg of the runtime surface, against an ephemeral
// certification database on the maintenance server (R-1 posture: when the
// local server is unreachable the skip records the precondition; no leg is
// silently excluded from certification evidence).
func TestOpenPostgres(t *testing.T) {
	base := postgres.BaseDSN()
	if !pgReachable(t, base) {
		t.Skipf("local PostgreSQL not reachable at maintenance DSN (start a local server or set %s): %s", postgres.BaseDSNEnv, base)
	}
	prov, name, err := postgres.ProvisionEphemeral(base)
	if err != nil {
		t.Fatalf("provision ephemeral certification database: %v", err)
	}
	t.Cleanup(func() {
		_ = prov.Close()
		if err := postgres.DropDatabase(base, name); err != nil {
			t.Logf("drop certification database %s: %v", name, err)
		}
	})
	cfg, err := pgx.ParseConfig(base)
	if err != nil {
		t.Fatalf("parse maintenance DSN: %v", err)
	}
	cfg.Database = name
	rt, err := Open(ProviderSpec{Name: "postgres", Location: stdlib.RegisterConnConfig(cfg)})
	if err != nil {
		t.Fatalf("open postgres runtime: %v", err)
	}
	defer rt.Close()
	if !rt.Store().Capabilities().SupportsEnumeration {
		t.Fatalf("postgres runtime opened with undeclared enumeration capability")
	}
	refs, err := rt.Store().Enumerate("FA-ASSERTION")
	if err != nil {
		t.Fatalf("postgres runtime enumeration: %v", err)
	}
	if len(refs) != 0 {
		t.Fatalf("fresh certification database enumerated %d refs, want 0", len(refs))
	}
}

func pgReachable(t *testing.T, base string) bool {
	t.Helper()
	cfg, err := pgx.ParseConfig(base)
	if err != nil {
		return false
	}
	conn, err := pgx.ConnectConfig(t.Context(), cfg)
	if err != nil {
		return false
	}
	defer conn.Close(t.Context())
	return true
}
