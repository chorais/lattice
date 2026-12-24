package mesh

import (
	"time"

	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/trustfabric"
)

// Mesh operation scopes. These are ordinary capability scopes: they must
// survive the full effective-authority intersection (credential scope ∩
// governance grants, and for delegated execution the delegation chain and
// delegator grants) before a distributed operation is permitted. They are
// scope labels only; they never confer governance authority by themselves.
const (
	ScopeMeshExchange = "mesh:exchange"
	ScopeMeshFetch    = "mesh:fetch"
)

// refusal is a staged authority refusal internal to the mesh transport. The
// authentication stage and the authorisation stage remain distinct — the
// F18-3 stage split is preserved at the mesh boundary and authentication
// failures are never folded into an authorisation outcome.
type refusal struct {
	// stage is "authentication" or "authorisation".
	stage string
	// detail is a closed, secret-free explanation.
	detail string
	// decision carries the attributable trust decision when the refusal
	// occurred at the trust component of the authorisation stage.
	decision *trustfabric.TrustDecision
}

const (
	stageAuthentication = "authentication"
	stageAuthorisation  = "authorisation"
)

// governanceDetail is the closed governance attribution detail presented to
// the trust evaluation: governance for a mesh operation is evaluated locally
// by this node before trust is consulted.
const governanceDetail = "mesh-operation-governance-evaluated-locally"

// PeerContext is the fully evaluated execution context of one authenticated
// peer operation. It preserves the complete attribution of record: calling
// principal, credential, peer node identity, trust decision, execution mode
// and effective scopes (commission §10-E).
type PeerContext struct {
	NodeID          string
	Peer            Peer
	PrincipalID     string
	Kind            string
	CredentialID    string
	Mode            identity.ExecutionMode
	DelegationID    string
	EffectiveScopes []string
	Attribution     *trustfabric.ExecutionAttribution
	TrustDecision   trustfabric.TrustDecision
}

// governanceGrants returns the node's governance-evaluated grants for a
// principal. It arrives from the local governance hook of record (WS-B-3),
// never from authentication or peer assertion; a nil hook grants nothing.
func (n *Node) governanceGrants(principalID string) []string {
	if n.cfg.GovernanceGrants == nil {
		return nil
	}
	return append([]string(nil), n.cfg.GovernanceGrants(principalID)...)
}

// peerByPrincipal resolves the enrolled peer whose registration principal is
// principalID. Identity at the mesh boundary comes only from credential
// verification against this node's identity domain — never from an asserted
// node identity (SEC4-03).
func (n *Node) peerByPrincipal(principalID string) (Peer, bool) {
	n.peerMu.RLock()
	defer n.peerMu.RUnlock()
	p, ok := n.byPrinc[principalID]
	return p, ok
}

// evaluatePeer performs the complete distributed-authority evaluation for
// one peer operation (commission §10-E): authentication stage, execution
// resolution, peer enrolment check, trust evaluation and attribution.
// Scope and resource-policy checks are operation-specific and applied by the
// transport once the operation is known.
func (n *Node) evaluatePeer(mode identity.ExecutionMode, secret, delegationID string, now time.Time) (*PeerContext, *refusal) {
	const op = "mesh-authority"
	if secret == "" {
		return nil, &refusal{stage: stageAuthentication,
			detail: "the presented mesh credential is empty; unauthenticated operations are refused"}
	}
	if mode != identity.ModeAsService && mode != identity.ModeOnBehalfOfUser {
		return nil, &refusal{stage: stageAuthentication,
			detail: "the declared execution mode is not one of the accepted execution modes"}
	}

	// Authentication stage: the credential is verified directly through the
	// F18-1 identity boundary in both execution modes. Every authentication
	// failure is a uniform, secret-free refusal (no cause leakage).
	ctx, err := n.Identity.Authenticate(secret, identity.ModeAsService, now)
	if err != nil {
		return nil, &refusal{stage: stageAuthentication,
			detail: "the presented credential is not accepted by the identity boundary"}
	}

	var (
		attr  trustfabric.ExecutionAttribution
		scope []string
	)
	if mode == identity.ModeAsService {
		// Execute-as-service: the peer registration principal acts under its
		// own evaluated authority. Governance grants arrive from the local
		// hook of record; an empty intersection is a governance refusal.
		attr, err = n.Trust.ResolveServiceExecution(n.Identity, trustfabric.ServiceExecutionRequest{
			Secret: secret, GrantedScopes: n.governanceGrants(ctx.PrincipalID), Now: now,
		})
	} else {
		// Execute-on-behalf-of-user: a valid, unexpired, unrevoked
		// delegation from a principal of this node's domain is mandatory
		// (F18-2-C). The delegator's current governance grants bound the
		// effective authority; a delegation can never create authority the
		// delegator does not possess.
		d, derr := n.Trust.GetDelegation(delegationID)
		if derr != nil {
			return nil, &refusal{stage: stageAuthorisation,
				detail: "the declared delegation is unknown to this node; delegated execution fails closed"}
		}
		attr, err = n.Trust.ResolveDelegatedExecution(n.Identity, trustfabric.DelegatedExecutionRequest{
			Secret: secret, DelegationID: delegationID,
			DelegatorGrantedScopes: n.governanceGrants(d.DelegatorID), Now: now,
		})
	}
	if err != nil {
		return nil, &refusal{stage: stageAuthorisation,
			detail: "execution resolution refused: the requested authority is not within the caller's evaluated authority"}
	}
	scope = attr.EffectiveScopes

	// Peer enrolment: the authenticated principal must be an explicitly
	// enrolled peer of this node. Discovery, exchange attempts and mesh
	// presence never enrol a peer (TM4-17, MESH-04).
	peer, ok := n.peerByPrincipal(ctx.PrincipalID)
	if !ok {
		return nil, &refusal{stage: stageAuthorisation,
			detail: "the authenticated principal is not an enrolled peer of this node; unknown peers fail closed"}
	}

	// Trust evaluation against the LOCAL trust fabric of record (F18-2-D):
	// the decision distinguishes identity, credential, attestation,
	// authority and delegation components and is attributable without
	// exposing secrets. Governance has already been evaluated locally; a
	// governance refusal above never reaches a permitted decision here.
	decision, terr := n.Trust.EvaluateTrust(n.Identity, trustfabric.TrustRequest{
		TrustID: peer.TrustRecordID, SubjectID: peer.PrincipalID, Kind: PeerTrustKind,
		CredentialVerified: true, GovernancePermitted: true, GovernanceDetail: governanceDetail,
		DelegationID: delegationID, Now: now,
	})
	if terr != nil {
		return nil, &refusal{stage: stageAuthorisation,
			detail: "trust evaluation failed closed: missing trust data never produces a permitted decision"}
	}
	if decision.Overall != trustfabric.TrustPermitted {
		return nil, &refusal{stage: stageAuthorisation,
			detail: "trust evaluation refused the peer relationship", decision: &decision}
	}

	return &PeerContext{
		NodeID: peer.NodeID, Peer: peer,
		PrincipalID: ctx.PrincipalID, Kind: ctx.Kind, CredentialID: ctx.CredentialID,
		Mode: mode, DelegationID: delegationID,
		EffectiveScopes: scope, Attribution: &attr, TrustDecision: decision,
	}, nil
}

// requireScope enforces the operation scope against the effective-authority
// intersection. A peer credential, grant or delegation that does not carry
// the required scope is refused; scope escalation across nodes fails closed
// (AUTH4-06).
func requireScope(pc *PeerContext, scope string) *refusal {
	for _, s := range pc.EffectiveScopes {
		if s == scope {
			return nil
		}
	}
	return &refusal{stage: stageAuthorisation,
		detail: "the effective authority of the caller does not include the required operation scope; scope escalation is refused"}
}

// requireResourcePolicy enforces the node's resource governance for one peer
// operation on one record type. A nil hook permits nothing (AUTH4-08
// posture: local governance is decisive over any trust outcome).
func (n *Node) requireResourcePolicy(peerPrincipalID, op, recordType string) *refusal {
	if n.cfg.ResourcePolicy == nil {
		return &refusal{stage: stageAuthorisation,
			detail: "the node declares no resource policy for mesh operations; a nil hook permits nothing"}
	}
	if !n.cfg.ResourcePolicy(peerPrincipalID, op, recordType) {
		return &refusal{stage: stageAuthorisation,
			detail: "resource governance refused the mesh operation for the peer and record type"}
	}
	return nil
}

// refusedError converts a staged refusal into the canonical typed error for
// direct (non-transport) callers. The detail is secret-free by construction.
func (r *refusal) refusedError() error {
	return store.ET1("mesh-authority", "F18-4-MESH-"+r.stage, "", r.detail)
}
