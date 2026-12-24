package trustfabric

import (
	"time"

	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/store"
)

// Execution resolution of record (F18-2-C): the accepted distinction
// between execute-as-service (a service principal acts under its own
// evaluated authority) and execute-on-behalf-of-user (a service acts under
// a valid, scoped delegation from an authorised principal). Every resolved
// execution preserves the full attribution chain: calling service,
// authenticated credential, credential owner, delegating principal, acting
// principal, effective scopes, delegation identity and the governance
// grants actually used (F18-2-AC-07/09).
//
// Binding rule (F18-2-B): effective authority is never greater than the
// intersection of the delegator's current authority (supplied by the
// caller as governance-evaluated grants), every delegation scope along the
// chain, the credential scope and the resource policy.

// ExecutionAttribution is the complete attribution record of a resolved
// execution. It carries no secret material.
type ExecutionAttribution struct {
	// ExecutionMode is the resolved mode: as-service or on-behalf-of-user.
	ExecutionMode identity.ExecutionMode
	// CallingPrincipalID is the principal that presented the credential.
	CallingPrincipalID string
	// CallingPrincipalKind is the calling principal's kind.
	CallingPrincipalKind string
	// CredentialID is the credential that authenticated the call.
	CredentialID string
	// CredentialOwnerID is the credential's owning principal (SA-02).
	CredentialOwnerID string
	// ActingPrincipalID is the principal whose authority the execution
	// exercises.
	ActingPrincipalID string
	// DelegatingPrincipalID is the chain-root delegator in delegated
	// execution; empty in as-service execution.
	DelegatingPrincipalID string
	// DelegationID is the leaf delegation identity in delegated execution;
	// empty in as-service execution.
	DelegationID string
	// EffectiveScopes is the granted scope after every intersection.
	EffectiveScopes []string
	// EffectiveResourceRestrictions is the union of resource restrictions
	// along the delegation chain.
	EffectiveResourceRestrictions []string
	// EffectiveExpiry is the earliest binding expiry (credential and
	// chain).
	EffectiveExpiry time.Time
	// GovernanceGrantsUsed are the governance-evaluated grants that
	// survived intersection. Authentication never grants authority: these
	// grants arrive from the caller's governance evaluation, never from
	// the credential (F18-2-AC-12).
	GovernanceGrantsUsed []string
}

// ServiceExecutionRequest declares an execute-as-service resolution.
type ServiceExecutionRequest struct {
	// Secret is the presented credential secret.
	Secret string
	// GrantedScopes are the governance-evaluated grants for the calling
	// principal (WS-B-3). They arrive from governance evaluation, never
	// from authentication.
	GrantedScopes []string
	// Now is the evaluation instant.
	Now time.Time
}

// DelegatedExecutionRequest declares an execute-on-behalf-of-user
// resolution.
type DelegatedExecutionRequest struct {
	// Secret is the calling service's credential secret.
	Secret string
	// DelegationID is the leaf delegation under which the service acts.
	DelegationID string
	// DelegatorGrantedScopes are the governance-evaluated grants of the
	// delegating principal (WS-B-3). They arrive from governance
	// evaluation, never from the delegation itself.
	DelegatorGrantedScopes []string
	// Now is the evaluation instant.
	Now time.Time
}

// uniformRefusal is the single, typed, oracle-free refusal for every
// delegated-execution failure path. The failure surface discloses no
// oracle about which credential, principal, delegation or chain state
// caused the refusal (SEC2-07 posture, matching the F18-1 authentication
// refusal); the precise internal reason is attributed in the audit stream
// instead.
func (ts *TrustStore) uniformRefusal(now time.Time, detail string) error {
	ts.appendAuditLocked(TrustAuditEvent{At: now.UTC(), Op: "execution-resolve",
		Outcome: auditOutcomeRefused, Detail: detail})
	return store.ET1("execution-resolve", ClassDelegation, "",
		"delegated execution refused: the presented execution context is not accepted")
}

// ResolveServiceExecution resolves an execute-as-service call (F18-2-C):
// the service principal acts under its own evaluated authority. The
// credential is verified through the F18-1 authentication boundary
// unchanged, and the effective scope is the intersection of the
// credential's scopes with the caller-supplied governance grants — a
// credential can never expand authority (EXEC-01, EXEC-07).
func (ts *TrustStore) ResolveServiceExecution(is *identity.IdentityStore, req ServiceExecutionRequest) (ExecutionAttribution, error) {
	if req.Now.IsZero() {
		return ExecutionAttribution{}, store.ET1("execution-resolve", ClassDelegation, "Now", "execution resolution requires a declared evaluation instant")
	}
	ctx, err := is.Authenticate(req.Secret, identity.ModeAsService, req.Now)
	if err != nil {
		// The F18-1 refusal is already uniform and typed; pass it through
		// unchanged rather than wrapping a second oracle surface.
		return ExecutionAttribution{}, err
	}
	granted := identity.EffectiveScopes(ctx.Scopes, req.GrantedScopes)
	if len(granted) == 0 {
		return ExecutionAttribution{}, store.ET1("execution-resolve", ClassDelegation, "GrantedScopes",
			"execution refused: no governance-granted authority intersects the credential scopes; authentication cannot establish authority")
	}
	c, err := is.GetCredential(ctx.CredentialID)
	if err != nil {
		return ExecutionAttribution{}, err
	}
	return ExecutionAttribution{
		ExecutionMode:        identity.ModeAsService,
		CallingPrincipalID:   ctx.PrincipalID,
		CallingPrincipalKind: ctx.Kind,
		CredentialID:         ctx.CredentialID,
		CredentialOwnerID:    c.PrincipalID,
		ActingPrincipalID:    ctx.PrincipalID,
		EffectiveScopes:      granted,
		EffectiveExpiry:      c.ExpiresAt,
		GovernanceGrantsUsed: append([]string(nil), granted...),
	}, nil
}

// ResolveDelegatedExecution resolves an execute-on-behalf-of-user call
// (F18-2-C). The calling service's credential is verified directly —
// identity.Authenticate refuses the delegated mode everywhere and that
// F18-1 posture is preserved, not weakened — and the delegation chain is
// validated in full. Binding rules:
//
//   - the acting principal of the execution is exactly the credential's
//     owning principal: a service credential can never act as an arbitrary
//     user, and no cross-principal confusion is possible (EXEC-03,
//     SEC2-05);
//   - the delegation chain must be complete, bounded, acyclic, active,
//     unexpired and continuously linked (F18-2-B);
//   - effective authority is the intersection of the delegator's current
//     governance grants, every chain scope and the credential scope, minus
//     the chain's resource restrictions (EXEC-07, EXEC-08);
//   - an empty effective intersection fails closed (DEL-06, EXEC-08);
//   - every failure folds into one uniform typed refusal (no oracle).
func (ts *TrustStore) ResolveDelegatedExecution(is *identity.IdentityStore, req DelegatedExecutionRequest) (ExecutionAttribution, error) {
	if req.Now.IsZero() {
		return ExecutionAttribution{}, store.ET1("execution-resolve", ClassDelegation, "Now", "execution resolution requires a declared evaluation instant")
	}
	ts.mu.Lock()
	defer ts.mu.Unlock()

	refuse := func(detail string) (ExecutionAttribution, error) {
		return ExecutionAttribution{}, ts.uniformRefusal(req.Now, detail)
	}
	if req.Secret == "" {
		return refuse("empty credential secret")
	}
	// Verify the calling service's credential directly (the F18-1
	// delegated-mode refusal in identity.Authenticate is preserved; this
	// is the F18-2 delegation path, not a bypass of it).
	digest := identity.SecretDigest(req.Secret)
	c, err := is.FindCredentialByDigest(digest)
	if err != nil {
		return refuse("credential verification failed")
	}
	if c.Status != identity.CredentialStatusActive {
		return refuse("credential not active")
	}
	if !req.Now.Before(c.ExpiresAt) {
		return refuse("credential expired")
	}
	caller, err := is.GetPrincipal(c.PrincipalID)
	if err != nil {
		return refuse("calling principal not recorded")
	}
	if caller.Status != identity.StatusActive {
		return refuse("calling principal not active")
	}
	if req.DelegationID == "" {
		return refuse("no delegation declared: a service credential alone cannot impersonate a user (EXEC-03, SA-04)")
	}
	leaf, err := ts.getDelegation(req.DelegationID)
	if err != nil {
		return refuse("delegation not resolvable")
	}
	// The acting principal of the delegation must be exactly the
	// credential's owning principal (SEC2-05): no service credential can
	// ride a delegation issued to a different principal.
	if leaf.ActingID != c.PrincipalID {
		return refuse("delegation acting principal does not match the credential owner")
	}
	chain, err := EvaluateDelegationChain(ts, is, req.DelegationID, req.Now)
	if err != nil {
		return refuse("delegation chain validation failed")
	}
	// Effective scope: delegator's current governance grants ∩ every chain
	// scope ∩ credential scope, minus the chain's resource restrictions.
	granted := identity.EffectiveScopes(c.Scopes, identity.EffectiveScopes(chain.EffectiveCapabilities, req.DelegatorGrantedScopes))
	restricted := map[string]bool{}
	for _, r := range chain.EffectiveRestrictions {
		restricted[r] = true
	}
	var effective []string
	for _, s := range granted {
		if !restricted[s] {
			effective = append(effective, s)
		}
	}
	if len(effective) == 0 {
		return refuse("no effective authority survives the intersection of delegator grants, chain scopes, credential scopes and resource policy")
	}
	effectiveExpiry := chain.EffectiveExpiry
	if c.ExpiresAt.Before(effectiveExpiry) {
		effectiveExpiry = c.ExpiresAt
	}
	is.RecordCredentialUse(c, req.Now)
	ts.appendAuditLocked(TrustAuditEvent{At: req.Now.UTC(), Op: "execution-resolve", Outcome: auditOutcomeAccepted,
		Actor: caller.ID, PrincipalID: chain.RootDelegatorID, RecordID: leaf.ID,
		Detail: "mode=" + string(identity.ModeOnBehalfOfUser) + "; acting=" + caller.ID + "; credential=" + c.ID})
	return ExecutionAttribution{
		ExecutionMode:                 identity.ModeOnBehalfOfUser,
		CallingPrincipalID:            caller.ID,
		CallingPrincipalKind:          caller.Kind,
		CredentialID:                  c.ID,
		CredentialOwnerID:             c.PrincipalID,
		ActingPrincipalID:             caller.ID,
		DelegatingPrincipalID:         chain.RootDelegatorID,
		DelegationID:                  leaf.ID,
		EffectiveScopes:               effective,
		EffectiveResourceRestrictions: append([]string(nil), chain.EffectiveRestrictions...),
		EffectiveExpiry:               effectiveExpiry,
		GovernanceGrantsUsed:          append([]string(nil), req.DelegatorGrantedScopes...),
	}, nil
}
