// Executor pattern acceptance tests (AT-1 CLI↔SDK payload parity for the
// query executor; AT-2 replay determinism of dispatch; fail-closed
// classification of unrealised kinds; discovery chain parity, default
// disclosure posture and DM-8 narrowing).
package sdk

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

// queryPayloadIDs is the minimal valid IA-04 query document: one declared
// FROM class (a sequence — a scalar FROM is refused), ids materialisation.
const queryPayloadIDs = "from:\n  - FA-ASSERTION\nas: ids\n"

// TestSDKDispatchQueryCLIParity — AT-1: the SDK query dispatch routes
// through the same B-9 executor the CLI behaviour surface hosts: identical
// payloads produce byte-identical response payloads.
func TestSDKDispatchQueryCLIParity(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)

	// CLI parity: same payload, same estate, same executor.
	cliOut, _, code := runCLI(t, "query",
		"--provider", "filesystem", "--location", root,
		"--payload", queryPayloadIDs)
	if code != 0 {
		t.Fatalf("CLI query behaviour failed: %s", cliOut)
	}
	// The CLI stdout carries the behaviour banner ("LATTICE: query") above
	// the executor response payload; the SDK returns the payload alone. The
	// banner is surface carriage, not executor behaviour.
	if i := strings.Index(cliOut, "kind: query"); i >= 0 {
		cliOut = cliOut[i:]
	}
	cliOut = strings.TrimSpace(cliOut)

	res, err := s.Query([]byte(queryPayloadIDs))
	if err != nil {
		t.Fatalf("sdk query dispatch: %v", err)
	}
	if res.Kind != KindQuery {
		t.Fatalf("dispatch kind = %s, want %s", res.Kind, KindQuery)
	}
	sdkPayload := strings.TrimSpace(string(res.Payload))
	if sdkPayload != cliOut {
		t.Fatalf("AT-1 query payload divergence:\nCLI: %s\nSDK: %s", cliOut, sdkPayload)
	}

	// The ids materialisation must name the estate assertions (the ids
	// materialisation discloses bare identifiers under results:).
	for _, id := range []string{"A1", "A2", "A3"} {
		if !strings.Contains(sdkPayload, "- "+id) {
			t.Fatalf("query outcome must name %s: %s", id, sdkPayload)
		}
	}
}

// TestSDKDispatchReplayDeterminism — AT-2: dispatching the same payload
// twice yields byte-identical response payloads (the outcome is
// deterministic; query persists nothing).
func TestSDKDispatchReplayDeterminism(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)

	first, err := s.Query([]byte(queryPayloadIDs))
	if err != nil {
		t.Fatalf("sdk query (1): %v", err)
	}
	second, err := s.Query([]byte(queryPayloadIDs))
	if err != nil {
		t.Fatalf("sdk query (2): %v", err)
	}
	if string(first.Payload) != string(second.Payload) {
		t.Fatalf("AT-2 dispatch replay divergence")
	}
}

// TestSDKDispatchUnknownKindFailClosed — AT-3: an executor kind with no
// hosted executor degrades explicitly with ErrNotRealised (classifiable
// through errors.Is after SDK wrapping); the substrate never synthesises
// an outcome.
func TestSDKDispatchUnknownKindFailClosed(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)

	res, err := s.Dispatch("no-such-behaviour", []byte("anything"))
	if err == nil {
		t.Fatalf("unrealised kind must degrade, never synthesise an outcome: %+v", res)
	}
	if !errors.Is(err, ErrNotRealised) {
		t.Fatalf("unrealised kind must classify as ErrNotRealised: %v", err)
	}
}

// TestSDKDispatchMalformedPayloadFailClosed — AT-3: executor-level ET-1
// refusals surface as classified errors through the SDK (the SDK adds no
// repair, no tolerance).
func TestSDKDispatchMalformedPayloadFailClosed(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)

	// A scalar FROM clause is refused by the B-9 executor (fail closed).
	_, err := s.Dispatch(KindQuery, []byte("from: FA-ASSERTION\nas: ids\n"))
	if err == nil {
		t.Fatalf("scalar from clause must refuse")
	}
	if !IsET1(err) {
		t.Fatalf("scalar from refusal must classify as ET-1: %v", err)
	}
}

// normaliseRendered replaces the request identity of a rendered discovery
// chain so two executions under distinct request identities can be compared
// byte-for-byte. The request identity enters the render twice: the header
// line (— request <ID>) and the discovery record identity
// (FD-DISCOVERY-RESULT-RECORDS/<ID>) disclosed in the DISCOVERY stage and
// the DISCOVERY RECORD line — both are identity carriage, not behaviour.
func normaliseRendered(rendered, requestID string) string {
	r := strings.Replace(rendered, "— request "+requestID, "— request <ID>", 1)
	return strings.ReplaceAll(r, "FD-DISCOVERY-RESULT-RECORDS/"+requestID, "FD-DISCOVERY-RESULT-RECORDS/<ID>")
}

// TestSDKDiscoverCLIParity — AT-1: the SDK discovery chain over an estate
// renders byte-identically to the CLI discover surface (modulo the request
// identity, which is unique per execution by design — the discovery record
// identity is the request identity verbatim and a collision fails closed).
func TestSDKDiscoverCLIParity(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)

	cliOut := mustCLI(t, "discover", "--id", "discover-cli",
		"--provider", "filesystem", "--location", root)
	// CLI stdout = rendered chain + DONE line (explicit -id, no defaulted
	// disclosure).
	cliRendered := strings.TrimSuffix(cliOut, "DISCOVER: DONE (DM-1 chain executed and its discovery record persisted)\n")
	cliRendered = strings.TrimRight(cliRendered, "\n")

	res, err := s.Discover(DiscoverRequest{RequestID: "discover-sdk"})
	if err != nil {
		t.Fatalf("sdk discover: %v", err)
	}
	if res.RequestIDDefaulted {
		t.Fatalf("explicit request identity must not be disclosed as defaulted")
	}
	if !res.Monotonic {
		t.Fatalf("DM-1 chain must narrow monotonically")
	}
	if got, want := strings.TrimRight(normaliseRendered(res.Rendered, "discover-sdk"), "\n"), strings.TrimRight(normaliseRendered(cliRendered, "discover-cli"), "\n"); got != want {
		t.Fatalf("AT-1 discovery chain divergence:\nCLI:\n%s\nSDK:\n%s",
			want, got)
	}
	if len(res.Stages) == 0 {
		t.Fatalf("discovery chain must carry stages")
	}
}

// TestSDKDiscoverDefaultsAndStructure — the default scope and the default
// request identity are disclosed, never silent; the structural result
// matches the declared default scope; distinct request identities over the
// same estate produce structurally identical chains (AT-2 determinism of
// the chain itself, identity collision excluded by distinct IDs).
func TestSDKDiscoverDefaultsAndStructure(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)

	res, err := s.Discover(DiscoverRequest{})
	if err != nil {
		t.Fatalf("sdk discover (defaults): %v", err)
	}
	if !res.RequestIDDefaulted {
		t.Fatalf("defaulted request identity must be disclosed")
	}
	if res.RequestID == "" || !strings.HasPrefix(res.RequestID, "discover-") {
		t.Fatalf("defaulted request identity must use the discover- form: %q", res.RequestID)
	}
	if strings.Join(res.Classes, ",") != strings.Join(DefaultDiscoveryScope, ",") {
		t.Fatalf("default scope must be the declared discovery-effective scope: %v", res.Classes)
	}

	// Structural replay with a distinct identity (the discovery record
	// identity is the request identity verbatim; equal IDs collide
	// fail-closed).
	res2, err := s.Discover(DiscoverRequest{RequestID: "discover-structural"})
	if err != nil {
		t.Fatalf("sdk discover (structural): %v", err)
	}
	if res.RequestIDDefaulted == false || res2.RequestIDDefaulted {
		t.Fatalf("defaulting disclosure must follow the declaration")
	}
	if len(res.Stages) != len(res2.Stages) ||
		res.OrderingDigest != res2.OrderingDigest ||
		res.Enumerated != res2.Enumerated ||
		res.GovernanceAdmitted != res2.GovernanceAdmitted ||
		res.Collected != res2.Collected ||
		res.Discovered != res2.Discovered ||
		res.Designated != res2.Designated ||
		res.Resolved != res2.Resolved ||
		res.Monotonic != res2.Monotonic {
		t.Fatalf("AT-2 chain structure divergence between executions")
	}
	for i := range res.Stages {
		if res.Stages[i].Name != res2.Stages[i].Name ||
			res.Stages[i].In != res2.Stages[i].In ||
			res.Stages[i].Out != res2.Stages[i].Out {
			t.Fatalf("AT-2 stage divergence at stage %d", i)
		}
	}
}

// TestSDKDiscoverCollectionNarrowing — AT-4: the DM-8 collection
// accelerator narrows the chain (never widens it): stage 2 out with the
// filter is bounded by the unfiltered execution.
func TestSDKDiscoverCollectionNarrowing(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)

	unfiltered, err := s.Discover(DiscoverRequest{RequestID: "discover-wide"})
	if err != nil {
		t.Fatalf("sdk discover (wide): %v", err)
	}
	narrow, err := s.Discover(DiscoverRequest{
		RequestID:        "discover-narrow",
		Classes:          []string{"FA-ASSERTION", "FA-COLLECTION", "FA-ENGRAM", "FA-RELATIONSHIP"},
		CollectionFilter: []string{"FA-COLLECTION"},
	})
	if err != nil {
		t.Fatalf("sdk discover (narrow): %v", err)
	}
	if len(narrow.Stages) != len(unfiltered.Stages) {
		t.Fatalf("the accelerator narrows stages, never adds them")
	}
	for i := range narrow.Stages {
		if narrow.Stages[i].Out > unfiltered.Stages[i].Out {
			t.Fatalf("DM-8 violation: filtered stage %s out=%d exceeds unfiltered out=%d",
				narrow.Stages[i].Name, narrow.Stages[i].Out, unfiltered.Stages[i].Out)
		}
	}
}

// TestSDKDispatchDiscoveryAgreement — the executor-pattern discovery
// dispatch and the SDK discovery surface agree structurally over the same
// estate (one discovery capability, two declared surfaces — never two
// behaviours).
func TestSDKDispatchDiscoveryAgreement(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)

	chain, err := s.Discover(DiscoverRequest{RequestID: "discover-agree-chain"})
	if err != nil {
		t.Fatalf("sdk discover: %v", err)
	}

	payload := "request: discover-agree-exec\nscope:\n  classes:\n    - FA-ASSERTION\n    - FA-COLLECTION\n    - FA-ENGRAM\n    - FA-RELATIONSHIP\n"
	dispatched, err := s.Dispatch(KindDiscovery, []byte(payload))
	if err != nil {
		t.Fatalf("sdk discovery dispatch: %v", err)
	}
	if dispatched.Kind != KindDiscovery {
		t.Fatalf("dispatch kind = %s, want %s", dispatched.Kind, KindDiscovery)
	}

	// The executor outcome discloses the same enumeration count as the
	// chain over the same estate scope (the narrowing stages differ by
	// surface; the enumeration is the shared estate read).
	want := "enumerated: " + strconv.Itoa(chain.Enumerated)
	if !strings.Contains(string(dispatched.Payload), want) {
		t.Fatalf("discovery dispatch outcome missing %q:\n%s", want, dispatched.Payload)
	}
}
