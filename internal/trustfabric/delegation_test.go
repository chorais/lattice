package trustfabric

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/store"
)

// DEL population: governed delegation records and lifecycle.

func TestDEL01ValidGovernedDelegationIssued(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")

	d := mkDelegation(t, ts, is, DelegationOptions{
		ID:           "del-simple",
		DelegatorID:  "u-alice",
		ActingID:     "svc-alpha",
		Capabilities: []string{"scope:read", "scope:write"},
	})
	if d.ID != "del-simple" || d.DelegatorID != "u-alice" || d.ActingID != "svc-alpha" {
		t.Fatalf("delegation record fields not preserved: %+v", d)
	}
	if d.Status != DelegationStatusActive {
		t.Fatalf("new delegation must be active, got %q", d.Status)
	}
	if d.ExpiresAt != matrixNow.Add(2*time.Hour).UTC() {
		t.Fatalf("delegation expiry not preserved: %v", d.ExpiresAt)
	}
}

func TestDEL02DelegationRetainsStableIdentity(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-simple",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read"}})

	again, err := ts.GetDelegation("del-simple")
	mustAccept(t, err, "re-read delegation")
	if again.ID != "del-simple" || again.DelegatorID != "u-alice" || again.ActingID != "svc-alpha" {
		t.Fatalf("stable identity not retained on re-read: %+v", again)
	}
	if _, err := ts.IssueDelegation(is, DelegationOptions{ID: "del-simple",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read"}}); err == nil || !store.IsET1(err) {
		t.Fatalf("re-declaring a delegation identifier must refuse fail closed, got %v", err)
	}
}

func TestDEL03DelegationExpiryEnforced(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-short",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read"},
		ExpiresAt: matrixNow.Add(time.Hour)})

	// Valid before expiry.
	_, err := EvaluateDelegationChain(ts, is, "del-short", matrixNow.Add(30*time.Minute))
	mustAccept(t, err, "chain evaluation before expiry")

	// Expired: fail closed at evaluation time.
	_, err = EvaluateDelegationChain(ts, is, "del-short", matrixNow.Add(2*time.Hour))
	mustET1Refusal(t, err, "chain evaluation after expiry")
	if !strings.Contains(err.Error(), "expired") {
		t.Fatalf("expiry refusal must name the cause: %v", err)
	}

	// Issuance refuses an expiry that does not lie after the issuance
	// instant.
	_, err = ts.IssueDelegation(is, DelegationOptions{ID: "del-past",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read"},
		ExpiresAt: matrixNow})
	mustET1Refusal(t, err, "issuance with non-future expiry")
	_, err = ts.IssueDelegation(is, DelegationOptions{ID: "del-unbounded",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read"}})
	mustET1Refusal(t, err, "issuance without expiry")
}

func TestDEL04RevokedDelegationRefused(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-revoked",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read"}})

	err := ts.RevokeDelegation("del-revoked", "u-alice", matrixNow.Add(time.Minute))
	mustAccept(t, err, "governed revocation")

	_, evalErr := EvaluateDelegationChain(ts, is, "del-revoked", matrixNow.Add(2*time.Minute))
	mustET1Refusal(t, evalErr, "chain evaluation of a revoked delegation")

	// Revocation is terminal; double revocation is refused, not absorbed.
	mustET1Refusal(t, ts.RevokeDelegation("del-revoked", "u-alice", matrixNow.Add(3*time.Minute)),
		"double revocation")
}

func TestDEL05AnonymousAndSelfAuthorisingDelegationRefused(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")

	mustIssueRefusal(t, ts, is, DelegationOptions{ID: "del-anon-1",
		DelegatorID: "", ActingID: "svc-alpha", Capabilities: []string{"scope:read"}},
		"anonymous delegator")
	mustIssueRefusal(t, ts, is, DelegationOptions{ID: "del-anon-2",
		DelegatorID: "u-alice", ActingID: "", Capabilities: []string{"scope:read"}},
		"anonymous acting principal")
	mustIssueRefusal(t, ts, is, DelegationOptions{ID: "del-self",
		DelegatorID: "u-alice", ActingID: "u-alice", Capabilities: []string{"scope:read"}},
		"self-authorising delegation")
	mustIssueRefusal(t, ts, is, DelegationOptions{ID: "del-unscoped",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{}},
		"unscoped delegation")
	// The refusal is also an oracle-free outcome: no record may exist for
	// any refused issuance.
	for _, id := range []string{"del-anon-1", "del-anon-2", "del-self", "del-unscoped"} {
		if _, err := ts.GetDelegation(id); !store.IsET2(err) {
			t.Fatalf("refused delegation %s must not persist, got %v", id, err)
		}
	}
}

func TestDEL06DelegationCannotCreateAuthority(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	_, credSecret := mkCredential(t, is, "svc-alpha", []string{"scope:read", "scope:write"})
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-simple",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read", "scope:write"}})

	// The delegator holds no governance-evaluated grants: the effective
	// intersection is empty and execution fails closed. Delegation can
	// never create authority the delegator does not possess.
	_, resolveErr := ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret:       credSecret,
		DelegationID: "del-simple",
		Now:          matrixNow,
	})
	mustET1Refusal(t, resolveErr, "delegated execution with no delegator grants")
	if !strings.Contains(resolveErr.Error(), "delegated execution refused") {
		t.Fatalf("execution refusal must be uniform: %v", resolveErr)
	}

	// Chain-level: disjoint capabilities along a chain intersect to the
	// empty set.
	mkUser(t, is, "u-root")
	mkService(t, is, "svc-mid", "u-root")
	mkService(t, is, "svc-leaf", "u-root")
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-disjoint-1",
		DelegatorID: "u-root", ActingID: "svc-mid", Capabilities: []string{"scope:read"}})
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-disjoint-2",
		DelegatorID: "svc-mid", ActingID: "svc-leaf", Capabilities: []string{"scope:admin"},
		ChainParentID: "del-disjoint-1"})
	chain, err := EvaluateDelegationChain(ts, is, "del-disjoint-2", matrixNow)
	mustAccept(t, err, "structurally valid disjoint chain")
	if len(chain.EffectiveCapabilities) != 0 {
		t.Fatalf("disjoint chain capabilities must intersect to empty, got %v", chain.EffectiveCapabilities)
	}
}

func TestDEL07DelegationAuditAttributionPreserved(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-audited",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read"},
		IssuedBy: "u-alice"})
	mustAccept(t, ts.RevokeDelegation("del-audited", "u-alice", matrixNow.Add(time.Minute)), "revocation")

	events := readAudit(t, ts)
	var issued, revoked bool
	for _, ev := range events {
		if ev.Op == "delegation-issue" && ev.RecordID == "del-audited" {
			issued = true
			if ev.Actor != "u-alice" || ev.PrincipalID != "u-alice" || ev.Outcome != "accepted" {
				t.Fatalf("issuance audit attribution incomplete: %+v", ev)
			}
		}
		if ev.Op == "delegation-revoke" && ev.RecordID == "del-audited" {
			revoked = true
			if ev.Actor != "u-alice" {
				t.Fatalf("revocation audit attribution incomplete: %+v", ev)
			}
		}
	}
	if !issued || !revoked {
		t.Fatalf("delegation lifecycle must be audited: issued=%v revoked=%v", issued, revoked)
	}
}

func TestDEL08MalformedDelegationRecordRejected(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")

	writeFile(t, ts.delegationPath("del-bad"), []byte("{not json"))
	_, err := ts.GetDelegation("del-bad")
	mustET1Refusal(t, err, "malformed delegation record read")
	if !strings.Contains(err.Error(), "malformed") {
		t.Fatalf("malformed-record refusal must name the cause: %v", err)
	}

	// Chain evaluation over a malformed record fails closed.
	_, evalErr := EvaluateDelegationChain(ts, is, "del-bad", matrixNow)
	mustET1Refusal(t, evalErr, "chain evaluation over a malformed record")
}

// CHAIN population: bounded delegation chains, authority intersection and
// fail-closed validation.

func TestCHAIN01ValidBoundedChainAccepted(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	mkService(t, is, "svc-beta", "u-alice")
	mkService(t, is, "svc-gamma", "u-alice")
	mkDelegation(t, ts, is, DelegationOptions{ID: "chain-1",
		DelegatorID: "u-alice", ActingID: "svc-alpha",
		Capabilities: []string{"scope:read", "scope:write", "scope:admin"}})
	mkDelegation(t, ts, is, DelegationOptions{ID: "chain-2",
		DelegatorID: "svc-alpha", ActingID: "svc-beta",
		Capabilities: []string{"scope:read", "scope:write"}, ChainParentID: "chain-1"})
	mkDelegation(t, ts, is, DelegationOptions{ID: "chain-3",
		DelegatorID: "svc-beta", ActingID: "svc-gamma",
		Capabilities: []string{"scope:read"}, ChainParentID: "chain-2"})

	chain, err := EvaluateDelegationChain(ts, is, "chain-3", matrixNow)
	mustAccept(t, err, "bounded three-hop chain")
	if len(chain.Records) != 3 || chain.Records[0].ID != "chain-3" || chain.Records[2].ID != "chain-1" {
		t.Fatalf("chain records must be ordered leaf first: %+v", chain.Records)
	}
	if chain.RootDelegatorID != "u-alice" {
		t.Fatalf("root delegator must be the chain root's delegator: %+v", chain)
	}
}

func TestCHAIN02ExcessiveChainDepthRefused(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	services := []string{"svc-1", "svc-2", "svc-3", "svc-4", "svc-5"}
	for _, s := range services {
		mkService(t, is, s, "u-alice")
	}
	mkDelegation(t, ts, is, DelegationOptions{ID: "depth-1",
		DelegatorID: "u-alice", ActingID: "svc-1", Capabilities: []string{"scope:read"}})
	for i := 1; i < len(services); i++ {
		mkDelegation(t, ts, is, DelegationOptions{ID: depthID(i + 1),
			DelegatorID: services[i-1], ActingID: services[i],
			Capabilities: []string{"scope:read"}, ChainParentID: depthID(i)})
	}

	// Four records are within the bound.
	_, err := EvaluateDelegationChain(ts, is, "depth-4", matrixNow)
	mustAccept(t, err, "chain at maximum depth")

	// Five records exceed MaxDelegationChainDepth and fail closed.
	_, err = EvaluateDelegationChain(ts, is, "depth-5", matrixNow)
	mustET1Refusal(t, err, "chain exceeding maximum depth")
	if !strings.Contains(err.Error(), "depth") {
		t.Fatalf("depth refusal must name the cause: %v", err)
	}
}

func depthID(n int) string {
	return fmt.Sprintf("depth-%d", n)
}

func TestCHAIN03CyclicDelegationRefused(t *testing.T) {
	is, ts := newStores(t)
	mkService(t, is, "svc-p", "u-alice")
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-q", "u-alice")

	// Cycles cannot be created through the issuance API (chain continuity
	// plus pre-existence rules forbid them); the matrix requires probing
	// pre-existing cyclic state, so the records are crafted on disk.
	cycle := map[string]DelegationRecord{
		"cyc-a": {ID: "cyc-a", DelegatorID: "u-alice", ActingID: "svc-p",
			Capabilities: []string{"scope:read"}, Status: DelegationStatusActive,
			ChainParentID: "cyc-b", IssuedAt: matrixNow, ExpiresAt: matrixNow.Add(2 * time.Hour)},
		"cyc-b": {ID: "cyc-b", DelegatorID: "svc-p", ActingID: "u-alice",
			Capabilities: []string{"scope:read"}, Status: DelegationStatusActive,
			ChainParentID: "cyc-a", IssuedAt: matrixNow, ExpiresAt: matrixNow.Add(2 * time.Hour)},
	}
	for id, rec := range cycle {
		craftDelegationRecord(t, ts, rec)
		_ = id
	}
	_, err := EvaluateDelegationChain(ts, is, "cyc-a", matrixNow)
	mustET1Refusal(t, err, "cyclic chain")
	if !strings.Contains(err.Error(), "cyclic") {
		t.Fatalf("cycle refusal must name the cause: %v", err)
	}
}

func TestCHAIN04EffectiveScopesCorrectlyIntersected(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	mkService(t, is, "svc-beta", "u-alice")
	mkService(t, is, "svc-gamma", "u-alice")
	mkDelegation(t, ts, is, DelegationOptions{ID: "chain-1",
		DelegatorID: "u-alice", ActingID: "svc-alpha",
		Capabilities: []string{"scope:read", "scope:write", "scope:admin"}})
	mkDelegation(t, ts, is, DelegationOptions{ID: "chain-2",
		DelegatorID: "svc-alpha", ActingID: "svc-beta",
		Capabilities: []string{"scope:write", "scope:read"}, ChainParentID: "chain-1"})
	mkDelegation(t, ts, is, DelegationOptions{ID: "chain-3",
		DelegatorID: "svc-beta", ActingID: "svc-gamma",
		Capabilities: []string{"scope:read", "scope:sign"}, ChainParentID: "chain-2"})

	chain, err := EvaluateDelegationChain(ts, is, "chain-3", matrixNow)
	mustAccept(t, err, "valid chain")
	got := map[string]bool{}
	for _, c := range chain.EffectiveCapabilities {
		got[c] = true
	}
	if len(chain.EffectiveCapabilities) != 1 || !got["scope:read"] {
		t.Fatalf("effective capabilities must be the chain intersection [scope:read], got %v", chain.EffectiveCapabilities)
	}
}

func TestCHAIN05EffectiveExpiryCorrectlyIntersected(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	mkService(t, is, "svc-beta", "u-alice")
	mkDelegation(t, ts, is, DelegationOptions{ID: "chain-1",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read"},
		ExpiresAt: matrixNow.Add(3 * time.Hour)})
	mkDelegation(t, ts, is, DelegationOptions{ID: "chain-2",
		DelegatorID: "svc-alpha", ActingID: "svc-beta", Capabilities: []string{"scope:read"},
		ChainParentID: "chain-1", ExpiresAt: matrixNow.Add(time.Hour)})

	chain, err := EvaluateDelegationChain(ts, is, "chain-2", matrixNow)
	mustAccept(t, err, "valid chain")
	if !chain.EffectiveExpiry.Equal(matrixNow.Add(time.Hour).UTC()) {
		t.Fatalf("effective expiry must be the earliest along the chain, got %v", chain.EffectiveExpiry)
	}

	// Evaluation beyond the effective expiry fails closed even though the
	// root delegation is still valid.
	_, evalErr := EvaluateDelegationChain(ts, is, "chain-2", matrixNow.Add(2*time.Hour))
	mustET1Refusal(t, evalErr, "evaluation beyond effective expiry")
}

func TestCHAIN06RevokedAncestorInvalidatesChain(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	mkService(t, is, "svc-beta", "u-alice")
	mkDelegation(t, ts, is, DelegationOptions{ID: "chain-1",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read"}})
	mkDelegation(t, ts, is, DelegationOptions{ID: "chain-2",
		DelegatorID: "svc-alpha", ActingID: "svc-beta", Capabilities: []string{"scope:read"},
		ChainParentID: "chain-1"})

	mustAccept(t, ts.RevokeDelegation("chain-1", "u-alice", matrixNow.Add(time.Minute)), "ancestor revocation")

	// The leaf itself is untouched, but its ancestor's revocation
	// propagates: the whole chain is refused.
	leaf, err := ts.GetDelegation("chain-2")
	mustAccept(t, err, "leaf remains recorded")
	if leaf.Status != DelegationStatusActive {
		t.Fatalf("leaf record must retain its own status for provenance: %+v", leaf)
	}
	_, evalErr := EvaluateDelegationChain(ts, is, "chain-2", matrixNow.Add(2*time.Minute))
	mustET1Refusal(t, evalErr, "chain with revoked ancestor")
	if !strings.Contains(evalErr.Error(), "not active") {
		t.Fatalf("revocation-propagation refusal must name the cause: %v", evalErr)
	}
}

func TestCHAIN07MissingOrInactivePrincipalFailsClosed(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	mkService(t, is, "svc-beta", "u-alice")
	mkDelegation(t, ts, is, DelegationOptions{ID: "chain-1",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read"}})

	// A suspended principal anywhere in the chain refuses the chain
	// (SEC2-03 posture).
	if _, err := is.SetPrincipalStatus("svc-alpha", "suspended", "u-alice"); err != nil {
		t.Fatal(err)
	}
	_, err := EvaluateDelegationChain(ts, is, "chain-1", matrixNow)
	mustET1Refusal(t, err, "chain with suspended principal")
	if !strings.Contains(err.Error(), "not active") {
		t.Fatalf("inactive-principal refusal must name the cause: %v", err)
	}

	// Restore, then remove a mid-chain principal's successor: an
	// unrecorded principal also refuses the chain.
	if _, err := is.SetPrincipalStatus("svc-alpha", "active", "u-alice"); err != nil {
		t.Fatal(err)
	}
	mkDelegation(t, ts, is, DelegationOptions{ID: "chain-2",
		DelegatorID: "svc-alpha", ActingID: "svc-beta", Capabilities: []string{"scope:read"},
		ChainParentID: "chain-1"})
	crafted := DelegationRecord{ID: "chain-3", DelegatorID: "svc-beta", ActingID: "svc-ghost",
		Capabilities: []string{"scope:read"}, Status: DelegationStatusActive,
		ChainParentID: "chain-2", IssuedAt: matrixNow, ExpiresAt: matrixNow.Add(2 * time.Hour)}
	craftDelegationRecord(t, ts, crafted)
	_, evalErr := EvaluateDelegationChain(ts, is, "chain-3", matrixNow)
	mustET1Refusal(t, evalErr, "chain with unrecorded principal")
}

func TestCHAIN08MissingParentFailsClosed(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	mkService(t, is, "svc-beta", "u-alice")

	// An ambiguous chain — a leaf referencing an absent parent — fails
	// closed. Issuance refuses a missing parent, so the ambiguous state is
	// crafted on disk as pre-existing state.
	crafted := DelegationRecord{ID: "orphan", DelegatorID: "svc-alpha", ActingID: "svc-beta",
		Capabilities: []string{"scope:read"}, Status: DelegationStatusActive,
		ChainParentID: "del-ghost", IssuedAt: matrixNow, ExpiresAt: matrixNow.Add(2 * time.Hour)}
	craftDelegationRecord(t, ts, crafted)

	_, err := EvaluateDelegationChain(ts, is, "orphan", matrixNow)
	mustET1Refusal(t, err, "chain with missing parent")
	if !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("missing-parent refusal must name the cause: %v", err)
	}
}
