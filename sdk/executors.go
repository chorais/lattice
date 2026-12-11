// Executor pattern surface (approved OUTCOME-B capability): deterministic
// dispatch of the accepted behaviour executors over the invocation runtime,
// with CLI parity. The SDK hosts exactly the executor registration set the
// CLI behaviour command hosts; no additional executor exists and no
// executor internals are exposed (SDK-C1).
package sdk

import (
	"fmt"

	"github.com/chorais/lattice/internal/addressing"
	"github.com/chorais/lattice/internal/assessment"
	"github.com/chorais/lattice/internal/determination"
	"github.com/chorais/lattice/internal/discovery"
	"github.com/chorais/lattice/internal/evolution"
	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/query"
)

// Declared executor kinds of record (invocation.Kind values). These are the
// vocabulary strings the runtime dispatch accepts; the SDK adds none.
const (
	KindDiscovery  = "discovery"
	KindQuery      = "query"
	KindAssess     = "assess"
	KindPropose    = "propose"
	KindDetermine  = "determine"
	KindFoundation = "foundation"
)

// registerBehaviourExecutors hosts the accepted executor set — the same
// registration set the CLI behaviour command hosts (cmd/lattice
// behaviourCommand parity). Registering two executors for one kind replaces
// the former (hosting, not governance).
func registerBehaviourExecutors(rt *invocation.Runtime) error {
	registrations := []struct {
		kind      string
		construct func() (invocation.Executor, error)
	}{
		{"discovery", func() (invocation.Executor, error) { return discovery.NewExecutor() }},
		{"query", func() (invocation.Executor, error) { return query.NewExecutor() }},
		{"assess", func() (invocation.Executor, error) { return assessment.NewExecutor() }},
		{"propose", func() (invocation.Executor, error) { return determination.NewProposeExecutor() }},
		{"determine", func() (invocation.Executor, error) { return determination.NewDetermineExecutor() }},
		{"foundation", func() (invocation.Executor, error) { return evolution.NewFoundationExecutor() }},
	}
	for _, r := range registrations {
		ex, err := r.construct()
		if err != nil {
			return fmt.Errorf("sdk: %s executor: %w", r.kind, err)
		}
		rt.Register(ex)
	}
	return nil
}

// DispatchResult is the SDK mirror of the invocation response: the routed
// kind and the executor's payload. Pure data; no internal types.
type DispatchResult struct {
	Kind    string
	Payload []byte
}

// Dispatch routes a request to the registered executor for the declared
// kind and executes it deterministically over the runtime store. A kind
// with no hosted executor degrades explicitly with ErrNotRealised (the
// substrate never synthesises an outcome); unknown kinds are refused the
// same way — the SDK declares no executor of its own (SDK-C3).
func (s *Session) Dispatch(kind string, payload []byte) (DispatchResult, error) {
	resp, err := s.rt.Dispatch(invocation.Request{Kind: invocation.Kind(kind), Payload: payload})
	if err != nil {
		// Wrapped with %w so ErrNotRealised (and any executor-declared
		// ET-1/ET-2 sentinel) survives classification by errors.Is.
		return DispatchResult{}, fmt.Errorf("sdk: dispatch %q: %w", kind, err)
	}
	return DispatchResult{Kind: string(resp.Kind), Payload: resp.Payload}, nil
}

// Query dispatches the declared query payload through the query executor —
// the SDK mirror of the CLI query behaviour surface.
func (s *Session) Query(payload []byte) (DispatchResult, error) {
	return s.Dispatch(KindQuery, payload)
}

// DefaultDiscoveryScope is the default declared discovery scope of the
// operator discovery surface (CLI parity).
var DefaultDiscoveryScope = []string{"FA-ASSERTION", "FA-COLLECTION", "FA-ENGRAM", "FA-RELATIONSHIP"}

// DiscoverRequest declares a governed discovery chain execution.
type DiscoverRequest struct {
	// RequestID is the request identity of the discovery record. When empty
	// the SDK defaults it exactly as the CLI does (UTC timestamp in the
	// discover-<timestamp> form) and discloses the defaulting through
	// RequestIDDefaulted in the result.
	RequestID string
	// Classes is the declared discovery scope; empty defaults to
	// DefaultDiscoveryScope (CLI parity).
	Classes []string
	// CollectionFilter is the optional declared collection filter.
	CollectionFilter []string
}

// DiscoverStage is the SDK mirror of one rendered discovery chain stage.
type DiscoverStage struct {
	Name        string
	Description string
	In          int
	Out         int
	Lines       []string
}

// DiscoverResult is the SDK mirror of the discovery chain trace. Every
// field the CLI renders is carried structurally; Rendered carries the
// byte-identical trace rendering the CLI prints.
type DiscoverResult struct {
	RequestID string
	// RequestIDDefaulted records that the request identity was defaulted by
	// the SDK (disclosed, never silent).
	RequestIDDefaulted bool
	// Classes is the scope actually executed (post-default).
	Classes []string

	Stages []DiscoverStage

	Enumerated         int
	GovernanceAdmitted int
	Collected          int
	Discovered         int
	Designated         int
	Resolved           int
	VisibilityDenied   int

	OrderingDigest  string
	DiscoveryRecord string
	DiscoveryRef    RecordRef
	Resolutions     []Resolution
	Monotonic       bool
	Rendered        string
}

// Discover executes the governed discovery chain over the session estate,
// mirroring the CLI discover command (same default scope, same default
// request-identity posture, same chain execution, same rendering).
func (s *Session) Discover(req DiscoverRequest) (DiscoverResult, error) {
	if len(req.Classes) == 0 {
		req.Classes = append([]string(nil), DefaultDiscoveryScope...)
	}
	defaulted := false
	if req.RequestID == "" {
		req.RequestID = "discover-" + timestampUTC()
		defaulted = true
	}
	creq := addressing.ChainRequest{
		RequestID:        req.RequestID,
		Classes:          req.Classes,
		CollectionFilter: req.CollectionFilter,
	}
	trace, err := addressing.RunChain(s.sess.Store, creq, s.sess.Resolver)
	if err != nil {
		return DiscoverResult{}, fmt.Errorf("sdk: discover: %w", err)
	}
	out := DiscoverResult{
		RequestID:          req.RequestID,
		RequestIDDefaulted: defaulted,
		Classes:            append([]string(nil), req.Classes...),
		OrderingDigest:     trace.OrderingDigest,
		DiscoveryRecord:    trace.DiscoveryRecord,
		Monotonic:          trace.Monotonic,
		Rendered:           trace.Render(),
	}
	for _, st := range trace.Stages {
		out.Stages = append(out.Stages, DiscoverStage{
			Name:        st.Name,
			Description: st.Description,
			In:          st.In,
			Out:         st.Out,
			Lines:       append([]string(nil), st.Lines...),
		})
	}
	out.Enumerated = trace.Enumerated
	out.GovernanceAdmitted = trace.GovernanceAdmitted
	out.Collected = trace.Collected
	out.Discovered = trace.Discovered
	out.Designated = trace.Designated
	out.Resolved = trace.Resolved
	out.VisibilityDenied = trace.VisibilityDenied
	for _, res := range trace.Resolutions {
		out.Resolutions = append(out.Resolutions, mirrorResolution(res))
	}
	return out, nil
}
