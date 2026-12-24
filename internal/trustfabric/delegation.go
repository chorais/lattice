package trustfabric

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/store"
)

// Delegation lifecycle of record (F18-2-A/B). Delegation is a governed,
// revocable, expiring capability — never a substitute for governance and
// never a source of authority the delegating principal does not possess
// (F18-2-A: "Delegation must never create authority that the delegating
// principal does not possess"). Delegation records belong to the
// authority/trust domain, not the Lattice knowledge store.
const (
	// DelegationStatusActive is the only status a delegation validates in.
	DelegationStatusActive = "active"
	// DelegationStatusRevoked is terminal and fails closed.
	DelegationStatusRevoked = "revoked"

	// MaxDelegationChainDepth is the maximum number of delegation records
	// permitted in one delegation chain (F18-2-B: bounded chain depth).
	// Deeper chains fail closed.
	MaxDelegationChainDepth = 4
)

// DelegationRecord is one governed delegation: the delegating principal
// grants the acting principal an explicitly scoped, expiring, revocable
// capability. The record identifier is declared by the caller — delegation
// records are authority records of record, not derived infrastructure —
// and re-declaring an identifier is refused (declared identity is never
// re-minted).
type DelegationRecord struct {
	// ID is the declared, stable delegation identifier.
	ID string
	// DelegatorID is the principal whose authority is being exercised. The
	// effective authority of the delegation is bounded by the delegator's
	// CURRENT governance-evaluated authority.
	DelegatorID string
	// ActingID is the principal acting under the delegation.
	ActingID string
	// Capabilities are the explicitly delegated capabilities. Empty or
	// duplicate capabilities are refused at issuance.
	Capabilities []string
	// ResourceRestrictions are explicit resource restrictions placed on
	// the delegation.
	ResourceRestrictions []string
	// Status is active or revoked.
	Status string
	// ChainParentID names the delegation this delegation extends. Empty
	// means this is a root delegation. Chain continuity requires
	// parent.ActingID == child.DelegatorID.
	ChainParentID string
	// IssuedAt is the issuance instant.
	IssuedAt time.Time
	// ExpiresAt is the mandatory expiry; delegations without a future
	// expiry are refused at issuance.
	ExpiresAt time.Time
	// RevokedAt is the revocation instant, set only on revocation.
	RevokedAt time.Time
	// RevokedBy is the acting principal that revoked the delegation.
	RevokedBy string
	// ActorID is the acting principal that issued the delegation
	// (attribution of record).
	ActorID string
}

// DelegationOptions declare a new delegation.
type DelegationOptions struct {
	// ID is the declared delegation identifier; duplicates are refused.
	ID string
	// DelegatorID is the delegating principal; it must exist and be active
	// in the identity store.
	DelegatorID string
	// ActingID is the acting principal; it must exist and be active in the
	// identity store, and must differ from the delegator.
	ActingID string
	// Capabilities are the delegated capabilities; non-empty and
	// duplicate-free.
	Capabilities []string
	// ResourceRestrictions are optional explicit resource restrictions.
	ResourceRestrictions []string
	// ChainParentID optionally extends an existing active delegation.
	ChainParentID string
	// IssuedBy is the acting principal issuing the delegation (attribution
	// of record).
	IssuedBy string
	// IssuedAt is the evaluation instant (deterministic, injectable for
	// tests).
	IssuedAt time.Time
	// ExpiresAt is the mandatory expiry; it must lie after IssuedAt.
	ExpiresAt time.Time
}

// IssueDelegation issues a governed delegation record (F18-2-A). Refusals
// are typed ET-1 and fail closed:
//
//   - the delegation identifier is declared and never re-minted;
//   - anonymous delegation is refused — both delegator and acting
//     principals must be named (DEL-05);
//   - self-authorising delegation is refused — a principal cannot
//     delegate to itself (DEL-05 posture);
//   - capabilities are mandatory, explicit and duplicate-free;
//   - expiry is mandatory and must lie in the future;
//   - both principals must exist and be active in the identity store;
//   - a chain parent, when declared, must be an existing active unexpired
//     delegation whose acting principal is the child's delegator (chain
//     continuity prevents grafting arbitrary records into a chain).
func (ts *TrustStore) IssueDelegation(is *identity.IdentityStore, opts DelegationOptions) (DelegationRecord, error) {
	const op = "delegation-issue"
	if strings.TrimSpace(opts.ID) == "" {
		return DelegationRecord{}, store.ET1(op, ClassDelegation, "Id", "delegation identity is declared by the caller and must be non-empty")
	}
	if strings.TrimSpace(opts.DelegatorID) == "" || strings.TrimSpace(opts.ActingID) == "" {
		return DelegationRecord{}, store.ET1(op, ClassDelegation, "DelegatorId",
			"delegation must name both a delegating and an acting principal; anonymous delegation is refused (DEL-05)")
	}
	if opts.DelegatorID == opts.ActingID {
		return DelegationRecord{}, store.ET1(op, ClassDelegation, "ActingId",
			"a principal cannot delegate to itself; self-authorising delegation is refused (F18-2-A)")
	}
	if strings.TrimSpace(opts.IssuedBy) == "" {
		return DelegationRecord{}, store.ET1(op, ClassDelegation, "IssuedBy", "issuance is attributed to an acting principal (F18-2-AC-09)")
	}
	if opts.IssuedAt.IsZero() {
		return DelegationRecord{}, store.ET1(op, ClassDelegation, "IssuedAt", "issuance requires a declared evaluation instant")
	}
	if opts.ExpiresAt.IsZero() {
		return DelegationRecord{}, store.ET1(op, ClassDelegation, "ExpiresAt",
			"delegation expiry is mandatory; unbounded delegations are refused (F18-2-A)")
	}
	if !opts.ExpiresAt.After(opts.IssuedAt) {
		return DelegationRecord{}, store.ET1(op, ClassDelegation, "ExpiresAt", "delegation expiry must lie after the declared issuance instant")
	}
	if len(opts.Capabilities) == 0 {
		return DelegationRecord{}, store.ET1(op, ClassDelegation, "Capabilities",
			"a delegation must declare at least one explicit capability; unscoped delegations are refused (F18-2-A)")
	}
	seen := map[string]bool{}
	for _, cap := range opts.Capabilities {
		if strings.TrimSpace(cap) == "" {
			return DelegationRecord{}, store.ET1(op, ClassDelegation, "Capabilities", "delegated capabilities must be non-empty")
		}
		if seen[cap] {
			return DelegationRecord{}, store.ET1(op, ClassDelegation, "Capabilities", "duplicate delegated capability "+quote(cap))
		}
		seen[cap] = true
	}
	for _, r := range opts.ResourceRestrictions {
		if strings.TrimSpace(r) == "" {
			return DelegationRecord{}, store.ET1(op, ClassDelegation, "ResourceRestrictions", "resource restrictions must be non-empty")
		}
	}

	record := DelegationRecord{
		ID:                   opts.ID,
		DelegatorID:          opts.DelegatorID,
		ActingID:             opts.ActingID,
		Capabilities:         append([]string(nil), opts.Capabilities...),
		ResourceRestrictions: append([]string(nil), opts.ResourceRestrictions...),
		Status:               DelegationStatusActive,
		ChainParentID:        opts.ChainParentID,
		IssuedAt:             opts.IssuedAt.UTC(),
		ExpiresAt:            opts.ExpiresAt.UTC(),
		ActorID:              opts.IssuedBy,
	}

	ts.mu.Lock()
	defer ts.mu.Unlock()
	if err := refuseForeignClass(ClassDelegation); err != nil {
		return DelegationRecord{}, err
	}
	path := ts.delegationPath(record.ID)
	if _, err := os.Stat(path); err == nil {
		return DelegationRecord{}, store.ET1(op, ClassDelegation, "Id",
			"delegation "+quote(record.ID)+" already exists; declared identity is never re-minted")
	}
	// Chain continuity: an extending delegation may only extend an
	// existing, active, unexpired delegation whose acting principal is the
	// child's delegator (F18-2-B).
	if opts.ChainParentID != "" {
		parent, err := ts.getDelegation(opts.ChainParentID)
		if err != nil {
			return DelegationRecord{}, store.ET1(op, ClassDelegation, "ChainParentId",
				"a delegation chain may only extend an existing delegation record")
		}
		if parent.Status != DelegationStatusActive || !parent.ExpiresAt.After(opts.IssuedAt) {
			return DelegationRecord{}, store.ET1(op, ClassDelegation, "ChainParentId",
				"a delegation chain may only extend an active, unexpired delegation")
		}
		if parent.ActingID != opts.DelegatorID {
			return DelegationRecord{}, store.ET1(op, ClassDelegation, "ChainParentId",
				"chain continuity violated: the parent delegation's acting principal must be the extending delegation's delegator (F18-2-B)")
		}
	}
	// Both principals must exist and be active in the identity store.
	for _, pid := range []string{opts.DelegatorID, opts.ActingID} {
		p, err := is.GetPrincipal(pid)
		if err != nil {
			return DelegationRecord{}, store.ET1(op, ClassDelegation, "PrincipalId",
				"delegation principals must exist in the identity store; no principal "+quote(pid)+" is recorded")
		}
		if p.Status != identity.StatusActive {
			return DelegationRecord{}, store.ET1(op, ClassDelegation, "PrincipalId",
				"delegation principals must be active; principal "+quote(pid)+" status is "+quote(p.Status))
		}
	}
	if err := writeJSON(path, record); err != nil {
		return DelegationRecord{}, err
	}
	ts.appendAuditLocked(TrustAuditEvent{At: opts.IssuedAt.UTC(), Op: op, Outcome: auditOutcomeAccepted,
		Actor: opts.IssuedBy, PrincipalID: opts.DelegatorID, RecordID: record.ID,
		Detail: "acting=" + opts.ActingID + "; capabilities=" + strings.Join(opts.Capabilities, ",") + chainDetail(opts.ChainParentID)})
	return record, nil
}

func chainDetail(parentID string) string {
	if parentID == "" {
		return "; chain=root"
	}
	return "; chain=extends " + parentID
}

// GetDelegation returns the delegation record with the declared identifier.
// Absence is a typed ET-2 degradation; a malformed record is a typed ET-1
// refusal (DEL-08).
func (ts *TrustStore) GetDelegation(id string) (DelegationRecord, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	return ts.getDelegation(id)
}

func (ts *TrustStore) getDelegation(id string) (DelegationRecord, error) {
	raw, err := os.ReadFile(ts.delegationPath(id))
	if err != nil {
		if os.IsNotExist(err) {
			return DelegationRecord{}, store.ET2("delegation-read", "no delegation "+quote(id)+" is recorded")
		}
		return DelegationRecord{}, store.ET1("delegation-read", ClassDelegation, "Id", "delegation record is not readable: "+err.Error())
	}
	var d DelegationRecord
	if err := json.Unmarshal(raw, &d); err != nil {
		return DelegationRecord{}, store.ET1("delegation-read", ClassDelegation, "Id",
			"delegation record is malformed and is refused fail closed (DEL-08): "+err.Error())
	}
	return d, nil
}

// RevokeDelegation revokes a delegation fail closed (F18-2-A): revoked
// delegations never validate again, revocation is attributed to an acting
// principal, and double revocation is refused rather than silently
// absorbed (DEL-04).
func (ts *TrustStore) RevokeDelegation(id, actor string, now time.Time) error {
	const op = "delegation-revoke"
	if strings.TrimSpace(actor) == "" {
		return store.ET1(op, ClassDelegation, "Actor", "revocation is attributed to an acting principal (F18-2-AC-09)")
	}
	if now.IsZero() {
		return store.ET1(op, ClassDelegation, "Now", "revocation requires a declared evaluation instant")
	}
	ts.mu.Lock()
	defer ts.mu.Unlock()
	d, err := ts.getDelegation(id)
	if err != nil {
		return err
	}
	if d.Status == DelegationStatusRevoked {
		return store.ET1(op, ClassDelegation, "Status",
			"delegation "+quote(id)+" is already revoked; revocation is terminal")
	}
	d.Status = DelegationStatusRevoked
	d.RevokedAt = now.UTC()
	d.RevokedBy = actor
	if err := writeJSON(ts.delegationPath(id), d); err != nil {
		return err
	}
	ts.appendAuditLocked(TrustAuditEvent{At: now.UTC(), Op: op, Outcome: auditOutcomeAccepted,
		Actor: actor, PrincipalID: d.DelegatorID, RecordID: id})
	return nil
}

// ChainEvaluation is the result of validating a delegation chain:
// the ordered records (leaf first), the intersected effective capabilities
// and restrictions, and the earliest effective expiry along the chain.
type ChainEvaluation struct {
	// Records are the chain's delegation records, leaf first.
	Records []DelegationRecord
	// EffectiveCapabilities is the scope intersection along the chain
	// (CHAIN-04): effective authority is never greater than the
	// intersection of every delegation scope in the chain.
	EffectiveCapabilities []string
	// EffectiveRestrictions is the union of resource restrictions along
	// the chain.
	EffectiveRestrictions []string
	// EffectiveExpiry is the earliest expiry along the chain (CHAIN-05).
	EffectiveExpiry time.Time
	// RootDelegatorID is the delegating principal at the chain root — the
	// original user on whose behalf the chain acts.
	RootDelegatorID string
}

// EvaluateDelegationChain validates the complete delegation chain rooted at
// the declared delegation (F18-2-B) and returns the intersected effective
// scope. Validation fails closed:
//
//   - a missing, malformed or ambiguous chain record is refused (CHAIN-07,
//     CHAIN-08, DEL-08);
//   - a chain deeper than MaxDelegationChainDepth is refused (CHAIN-02);
//   - a cyclic chain is refused (CHAIN-03);
//   - any revoked or expired record invalidates the whole chain
//     (CHAIN-06, DEL-03, DEL-04);
//   - chain continuity (parent acting principal == child delegator) is
//     enforced at every hop;
//   - every principal in the chain must currently exist and be active in
//     the identity store — a suspended or deactivated principal anywhere
//     in the chain refuses the chain (CHAIN-07, SEC2-03).
func EvaluateDelegationChain(ts *TrustStore, is *identity.IdentityStore, delegationID string, now time.Time) (ChainEvaluation, error) {
	if now.IsZero() {
		return ChainEvaluation{}, store.ET1("delegation-chain", ClassDelegation, "Now", "chain evaluation requires a declared evaluation instant")
	}
	var chain []DelegationRecord
	visited := map[string]bool{}
	effective := []string(nil)
	restrictions := []string(nil)
	var effectiveExpiry time.Time
	currentID := delegationID
	for {
		if visited[currentID] {
			return ChainEvaluation{}, store.ET1("delegation-chain", ClassDelegation, "ChainParentId",
				"delegation chain is cyclic and is refused fail closed (CHAIN-03)")
		}
		visited[currentID] = true
		if len(chain) >= MaxDelegationChainDepth {
			return ChainEvaluation{}, store.ET1("delegation-chain", ClassDelegation, "ChainParentId",
				"delegation chain exceeds the maximum permitted depth; bounded chains are enforced (CHAIN-02)")
		}
		// The unexported lockless reader is used deliberately: chain
		// evaluation also runs while a writer holds ts.mu (delegated
		// execution resolution), and the store mutex is not reentrant.
		d, err := ts.getDelegation(currentID)
		if err != nil {
			if store.IsET2(err) {
				return ChainEvaluation{}, store.ET1("delegation-chain", ClassDelegation, "ChainParentId",
					"delegation chain is incomplete: a referenced delegation record is absent and the chain fails closed (CHAIN-08)")
			}
			return ChainEvaluation{}, err
		}
		if d.Status != DelegationStatusActive {
			return ChainEvaluation{}, store.ET1("delegation-chain", ClassDelegation, "Status",
				"delegation "+quote(d.ID)+" in the chain is not active; a revoked delegation invalidates its chain (CHAIN-06)")
		}
		if !d.ExpiresAt.After(now) {
			return ChainEvaluation{}, store.ET1("delegation-chain", ClassDelegation, "ExpiresAt",
				"delegation "+quote(d.ID)+" in the chain has expired (CHAIN-05/DEL-03)")
		}
		// Every principal in the chain must currently exist and be active.
		for _, pid := range []string{d.DelegatorID, d.ActingID} {
			p, err := is.GetPrincipal(pid)
			if err != nil {
				return ChainEvaluation{}, store.ET1("delegation-chain", ClassDelegation, "PrincipalId",
					"chain principal "+quote(pid)+" is not recorded in the identity store; the chain fails closed (CHAIN-07)")
			}
			if p.Status != identity.StatusActive {
				return ChainEvaluation{}, store.ET1("delegation-chain", ClassDelegation, "PrincipalId",
					"chain principal "+quote(pid)+" is not active (status "+quote(p.Status)+"); the chain fails closed (CHAIN-07, SEC2-03)")
			}
		}
		if len(chain) > 0 {
			// The walk proceeds leaf-to-root: the last appended record is
			// the child of the record d now being visited, so continuity
			// requires d.ActingID == child.DelegatorID (F18-2-B).
			child := chain[len(chain)-1]
			if d.ActingID != child.DelegatorID {
				return ChainEvaluation{}, store.ET1("delegation-chain", ClassDelegation, "ChainParentId",
					"chain continuity violated: each delegation must be exercised by the principal that issued the next (F18-2-B)")
			}
		}
		chain = append(chain, d)
		if len(chain) == 1 {
			effective = append([]string(nil), d.Capabilities...)
		} else {
			effective = IntersectScopes(effective, d.Capabilities)
		}
		restrictions = append(restrictions, d.ResourceRestrictions...)
		if effectiveExpiry.IsZero() || d.ExpiresAt.Before(effectiveExpiry) {
			effectiveExpiry = d.ExpiresAt
		}
		if d.ChainParentID == "" {
			return ChainEvaluation{Records: chain, EffectiveCapabilities: effective,
				EffectiveRestrictions: restrictions, EffectiveExpiry: effectiveExpiry,
				RootDelegatorID: d.DelegatorID}, nil
		}
		currentID = d.ChainParentID
	}
}

// IntersectScopes returns the scopes present in both lists, preserving a's
// order and de-duplicating the result. An empty a yields empty (the
// identity element for scope intersection is the empty set — never "all").
func IntersectScopes(a, b []string) []string {
	set := map[string]bool{}
	for _, s := range b {
		set[s] = true
	}
	var out []string
	seen := map[string]bool{}
	for _, s := range a {
		if set[s] && !seen[s] {
			out = append(out, s)
			seen[s] = true
		}
	}
	return out
}

func (ts *TrustStore) delegationPath(id string) string {
	return filepath.Join(ts.delegationsDir(), id+".json")
}
