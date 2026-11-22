// Package invocation is the ECOS-F:6:1 S-3 invocation infrastructure
// substrate: the runtime hosting seam under the approved Scoped Runtime
// Invocation Surface (ECOS-F:6:0 D-4). It opens a certified provider, gates
// on the declared enumeration capability (fail-closed), and routes
// kind-dispatched requests to registered behaviour executors.
//
// The substrate implements no behaviour itself. Discovery (B-8) and query
// (B-9) remain future work units (ECOS-F:6:1 exclusions E-1, E-2): until an
// executor is registered for a kind, dispatch degrades explicitly —
// ErrNotRealised, never success-shaped — and no governance authority is
// exercised inside the runtime (Schema ≠ Governance; Engines Propose,
// Governance Decides).
package invocation

import (
	"errors"
	"fmt"

	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/store/postgres"
	"github.com/chorais/lattice/internal/store/sqlite"
)

// Kind identifies the behavioural family a request routes to.
type Kind string

const (
	KindDiscovery  Kind = "discovery"
	KindQuery      Kind = "query"
	KindAssess     Kind = "assess"
	KindPropose    Kind = "propose"
	KindDetermine  Kind = "determine"
	KindFoundation Kind = "foundation"
)

// ErrNotRealised is the explicit degradation for a kind with no registered
// executor. Callers detect it with errors.Is; it is never success-shaped.
var ErrNotRealised = errors.New("invocation: behaviour not realised for kind")

// Executor is the hosting seam for future behaviour units (ECOS-F:6:0 D-4):
// a behaviour registers an executor against its kind and receives the
// opened provider store for its execution. The substrate consumes the
// executor's outcome verbatim — the runtime decides nothing.
type Executor interface {
	Kind() Kind
	Execute(st store.Store, payload []byte) ([]byte, error)
}

// ProviderSpec selects one certified provider. Location is the storage root
// for filesystem and sqlite, the connection string for postgres.
type ProviderSpec struct {
	Name     string
	Location string
}

// Request is one kind-routed invocation payload.
type Request struct {
	Kind    Kind
	Payload []byte
}

// Response is the executor's outcome for one invocation.
type Response struct {
	Kind    Kind
	Payload []byte
}

// Runtime is the opened invocation hosting surface: one certified provider
// store plus the executor registry.
type Runtime struct {
	st        store.Store
	executors map[Kind]Executor
}

// Open opens the selected certified provider and gates on its declared
// enumeration capability. An undeclared capability is an explicit ET-2
// degradation — the invocation surface never opens against a provider that
// cannot support the scoped read path.
func Open(spec ProviderSpec) (*Runtime, error) {
	st, err := openStore(spec)
	if err != nil {
		return nil, err
	}
	if err := store.CheckEnumerationCapability(st.Capabilities()); err != nil {
		closeStore(st)
		return nil, fmt.Errorf("invocation: %w", err)
	}
	return &Runtime{st: st, executors: map[Kind]Executor{}}, nil
}

func openStore(spec ProviderSpec) (store.Store, error) {
	switch spec.Name {
	case "filesystem":
		return fs.Open(spec.Location)
	case "sqlite":
		return sqlite.Open(spec.Location)
	case "postgres":
		return postgres.Open(spec.Location)
	default:
		return nil, store.ET1("invocation-open", "", "", "unknown provider "+spec.Name)
	}
}

// Register hosts an executor for its kind. Registering two executors for
// one kind replaces the former — registration is hosting, not governance.
func (r *Runtime) Register(e Executor) {
	r.executors[e.Kind()] = e
}

// Dispatch routes a request to the registered executor for its kind. With
// no registered executor the request degrades explicitly (ErrNotRealised):
// the substrate never synthesises an outcome.
func (r *Runtime) Dispatch(req Request) (Response, error) {
	e, ok := r.executors[req.Kind]
	if !ok {
		return Response{}, fmt.Errorf("%w: %q", ErrNotRealised, req.Kind)
	}
	payload, err := e.Execute(r.st, req.Payload)
	if err != nil {
		return Response{}, err
	}
	return Response{Kind: req.Kind, Payload: payload}, nil
}

// Store exposes the opened provider store for inspection and tests.
func (r *Runtime) Store() store.Store { return r.st }

// Close releases the provider store.
func (r *Runtime) Close() { closeStore(r.st) }

func closeStore(st store.Store) {
	if c, ok := st.(interface{ Close() error }); ok {
		_ = c.Close()
	}
}
