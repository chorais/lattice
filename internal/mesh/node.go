// Package mesh implements the F18-4 bounded Proof-of-Concept Mesh
// (AUTHORITY-ECOS-F-18-F18-4-DISTRIBUTED-REGISTRY-AND-POC-MESH-DIRECT-IMPLEMENTATION-COMMISSION-01,
// commission scope F18-4-D, F18-4-E and F18-4-F): independently identified
// local nodes that enrol explicitly, authenticate peers through the F18-1
// identity boundary, evaluate trust through the F18-2 trust fabric, exchange
// governed registry records and fail safe under partition and recovery.
//
// The mesh transport is a SEPARATE, explicitly scoped loopback-only adapter.
// The accepted F18-3 service surface (internal/service) is consumed
// unchanged and is not made remotely accessible by this package: mesh nodes
// bind loopback only, refuse non-loopback configuration and endpoints, and
// refuse any environment other than the PoC test environment (commission
// §10-D transport restrictions; no public-network deployment).
//
// Governing principle (commission §8): distribution must not create
// authority. Peer authentication, trust, registry presence and mesh
// membership never confer execution permission. Every protected distributed
// operation establishes the authenticated caller, the applicable trust
// relationship, the valid delegation where required, the effective
// credential scope, the local governance decision and the resource-policy
// permission — and a local governance refusal is decisive over any trust
// outcome (AUTH4-08, WS-B-3).
package mesh

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/chorais/lattice/internal/distregistry"
	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/trustfabric"
)

// Environment is the explicit environment declaration of a mesh node. The
// PoC operates within isolated local test infrastructure only (commission
// §10-D); production is refused fail closed.
type Environment string

// EnvTest is the only environment a mesh node admits.
const EnvTest Environment = "test"

// PeerTrustKind of record: mesh peers are lattice-to-lattice relationships
// evaluated through the F18-2 trust fabric.
const PeerTrustKind = trustfabric.TrustKindLattice

// NodeConfig declares a mesh node.
type NodeConfig struct {
	// NodeID is the stable node identity.
	NodeID string
	// Environment must be EnvTest; any other value is refused.
	Environment Environment
	// BindAddress is the loopback-only listener address.
	BindAddress string
	// IdentityRoot is the node's F18-1 identity boundary root.
	IdentityRoot string
	// TrustRoot is the node's F18-2 trust-fabric boundary root.
	TrustRoot string
	// RegistryRoot is the node's isolated distributed-registry root.
	RegistryRoot string
	// AuditRoot is the node's secret-free mesh audit stream root. It must
	// be distinct from the identity, trust and registry roots.
	AuditRoot string
	// GovernanceGrants evaluates the WS-B-3 governance grants of a
	// principal locally at this node. It is the governance evaluation of
	// record; a nil hook grants nothing.
	GovernanceGrants func(principalID string) []string
	// RegistryPolicy decides whether a publisher node may publish or
	// synchronise a record type at this node. It is a local governance
	// decision; a nil hook authorises nothing.
	RegistryPolicy func(publisherNodeID, recordType string) bool
	// ResourcePolicy decides whether a peer principal is permitted an
	// exchange operation on a record type at this node (resource
	// governance). A nil hook permits nothing.
	ResourcePolicy func(peerPrincipalID, op, recordType string) bool
}

// Peer is an enrolled peer relationship of record at this node.
type Peer struct {
	// NodeID is the peer's node identity.
	NodeID string
	// PrincipalID is the peer's registered principal in THIS node's
	// identity domain: the subject of the trust record. The peer
	// authenticates with the credential of exactly this principal.
	PrincipalID string
	// Endpoint is the peer's loopback endpoint.
	Endpoint string
	// TrustRecordID is the lattice-kind trust record issued by this
	// node's principal for the peer principal.
	TrustRecordID string
}

// Node is one independently identified mesh node with isolated storage
// domains: identity, trust, registry and audit roots never coincide.
type Node struct {
	cfg      NodeConfig
	Identity *identity.IdentityStore
	Trust    *trustfabric.TrustStore
	Registry *distregistry.Store

	mu              sync.Mutex
	peerMu          sync.RWMutex
	peers           map[string]Peer // by peer node ID
	byPrinc         map[string]Peer // by registered peer principal
	nodePrincipalID string
	listener        net.Listener
	server          *http.Server
}

// OpenNode constructs a mesh node. Construction fails closed on any
// undeclared surface, non-test environment, non-loopback bind or co-located
// storage root.
func OpenNode(cfg NodeConfig) (*Node, error) {
	const op = "mesh-node-open"
	if strings.TrimSpace(cfg.NodeID) == "" || strings.Contains(cfg.NodeID, "/") || strings.Contains(cfg.NodeID, "..") {
		return nil, store.ET1(op, "F18-4-NODE-ID", "NodeID", "a mesh node must declare a stable identity without path separators")
	}
	if cfg.Environment != EnvTest {
		return nil, store.ET1(op, "F18-4-NODE-ENV", "Environment",
			"mesh nodes operate within isolated local test infrastructure only; environment "+quote(string(cfg.Environment))+" is refused (commission F18-4-D transport restrictions)")
	}
	if _, ok := loopbackHost(cfg.BindAddress); !ok {
		return nil, store.ET1(op, "F18-4-NODE-BIND", "BindAddress",
			"the declared bind address is not loopback-only: the mesh transport binds loopback only and refuses external exposure (MESH-10, commission §9)")
	}
	roots := map[string]string{
		"IdentityRoot": cfg.IdentityRoot, "TrustRoot": cfg.TrustRoot,
		"RegistryRoot": cfg.RegistryRoot, "AuditRoot": cfg.AuditRoot,
	}
	names := []string{"IdentityRoot", "TrustRoot", "RegistryRoot", "AuditRoot"}
	for _, name := range names {
		if strings.TrimSpace(roots[name]) == "" {
			return nil, store.ET1(op, "F18-4-NODE-ROOT", name, "the "+name+" surface is undeclared; there is no implicit default storage root and construction fails closed")
		}
	}
	for i, a := range names {
		for _, b := range names[i+1:] {
			if coLocated(roots[a], roots[b]) {
				return nil, store.ET1(op, "F18-4-NODE-ROOT", a,
					"mesh storage roots must be distinct: "+a+" and "+b+" coincide or nest; identity, trust, registry and audit state remain separate domains")
			}
		}
	}
	is, err := identity.OpenIdentityStore(cfg.IdentityRoot)
	if err != nil {
		return nil, err
	}
	ts, err := trustfabric.OpenTrustStore(cfg.TrustRoot)
	if err != nil {
		return nil, err
	}
	rs, err := distregistry.New(cfg.RegistryRoot, cfg.IdentityRoot, cfg.TrustRoot)
	if err != nil {
		return nil, err
	}
	n := &Node{cfg: cfg, Identity: is, Trust: ts, Registry: rs,
		peers: map[string]Peer{}, byPrinc: map[string]Peer{}}
	// Registry publication and ingest hooks are wired to the node's local
	// governance of record: publisher authorisation comes from
	// RegistryPolicy; publisher trust is evaluated against the local
	// trust fabric, never against a peer-asserted statement (TM4-06).
	rs.PublisherAuthorised = func(publisherNode, recordType string) bool {
		if cfg.RegistryPolicy == nil {
			return false
		}
		return cfg.RegistryPolicy(publisherNode, recordType)
	}
	rs.PublisherTrusted = func(publisherNode string, now time.Time) bool {
		return n.publisherTrusted(publisherNode, now)
	}
	if err := os.MkdirAll(cfg.AuditRoot, 0o700); err != nil {
		return nil, store.ET1(op, "F18-4-NODE-ROOT", "AuditRoot", "audit root is not creatable: "+err.Error())
	}
	return n, nil
}

// NodeID returns the node identity.
func (n *Node) NodeID() string { return n.cfg.NodeID }

// NodePrincipal returns the node's own service principal identifier once
// provisioned.
func (n *Node) NodePrincipal() string { return n.nodePrincipal() }

// ProvisionNodePrincipal creates the node's accountable owner user, the
// node's own service principal and its credential in the node's identity
// store. The secret is returned exactly once to the caller; it is never
// persisted in any registry, audit or knowledge surface.
func (n *Node) ProvisionNodePrincipal(ownerID, principalID, purpose string, scopes []string, now, expiresAt time.Time) (string, error) {
	if _, err := n.Identity.GetPrincipal(ownerID); err != nil {
		if _, err := n.Identity.CreatePrincipal(identity.Principal{ID: ownerID, Kind: identity.KindUser}); err != nil {
			return "", err
		}
	}
	if _, err := n.Identity.GetPrincipal(principalID); err != nil {
		if _, err := n.Identity.CreatePrincipal(identity.Principal{ID: principalID, Kind: identity.KindService,
			OwnerID: ownerID, Purpose: purpose}); err != nil {
			return "", err
		}
	}
	_, secret, err := n.Identity.CreateCredential(identity.CredentialOptions{
		PrincipalID: principalID, Scopes: scopes, ExpiresAt: expiresAt, Now: now,
	})
	if err != nil {
		return "", err
	}
	n.mu.Lock()
	n.nodePrincipalID = principalID
	n.mu.Unlock()
	return secret, nil
}

// PeerSpec declares a peer enrolment request.
type PeerSpec struct {
	NodeID       string
	PrincipalID  string
	Endpoint     string
	TrustID      string
	TrustExpires time.Time
}

// EnrolPeer enrols a peer explicitly: it establishes a lattice-kind trust
// record (issuer = this node's principal, subject = the peer's registered
// principal) and records the peer. Enrolment is a governed act attributed
// to an acting principal; it never happens implicitly through discovery or
// exchange (TM4-17). The peer registration principal must already exist in
// this node's identity domain.
func (n *Node) EnrolPeer(actor string, spec PeerSpec, now time.Time) (Peer, error) {
	const op = "mesh-enrol"
	if strings.TrimSpace(actor) == "" {
		return Peer{}, store.ET1(op, "F18-4-NODE-ACTOR", "Actor", "enrolment is attributed to an acting principal")
	}
	if now.IsZero() {
		return Peer{}, store.ET1(op, "F18-4-NODE-NOW", "Now", "enrolment requires a declared evaluation instant")
	}
	if strings.TrimSpace(spec.NodeID) == "" || strings.Contains(spec.NodeID, "/") || strings.Contains(spec.NodeID, "..") {
		return Peer{}, store.ET1(op, "F18-4-NODE-ID", "NodeID", "peer enrolment requires a stable peer node identity")
	}
	if _, ok := loopbackHost(spec.Endpoint); !ok {
		return Peer{}, store.ET1(op, "F18-4-NODE-ENDPOINT", "Endpoint",
			"peer endpoints are loopback-only; a non-loopback peer endpoint is refused (MESH-10)")
	}
	if spec.TrustExpires.IsZero() || !spec.TrustExpires.After(now) {
		return Peer{}, store.ET1(op, "F18-4-NODE-TRUST", "TrustExpires", "peer trust expiry is mandatory and must lie after the enrolment instant")
	}
	issuer := n.nodePrincipal()
	if issuer == "" {
		return Peer{}, store.ET1(op, "F18-4-NODE-PRINCIPAL", "NodePrincipal", "the node principal is not provisioned; enrolment fails closed")
	}
	if _, err := n.Identity.GetPrincipal(spec.PrincipalID); err != nil {
		return Peer{}, store.ET1(op, "F18-4-NODE-PEER", "PrincipalID",
			"the peer registration principal must exist in this node's identity domain; enrol a peer registration principal before enrolment")
	}
	rec, err := n.Trust.EstablishTrust(n.Identity, trustfabric.TrustOptions{
		ID: spec.TrustID, Kind: PeerTrustKind, SubjectID: spec.PrincipalID, IssuerID: issuer,
		IssuedBy: actor, IssuedAt: now, ExpiresAt: spec.TrustExpires,
	})
	if err != nil {
		return Peer{}, err
	}
	peer := Peer{NodeID: spec.NodeID, PrincipalID: spec.PrincipalID, Endpoint: spec.Endpoint, TrustRecordID: rec.ID}
	n.peerMu.Lock()
	defer n.peerMu.Unlock()
	if _, exists := n.peers[spec.NodeID]; exists {
		return Peer{}, store.ET1(op, "F18-4-NODE-PEER", "NodeID", "peer "+quote(spec.NodeID)+" is already enrolled; enrolment never re-mints a peer identity")
	}
	n.peers[spec.NodeID] = peer
	n.byPrinc[spec.PrincipalID] = peer
	return peer, nil
}

// Peer returns the enrolled peer with the declared node identity.
func (n *Node) Peer(nodeID string) (Peer, bool) {
	n.peerMu.RLock()
	defer n.peerMu.RUnlock()
	p, ok := n.peers[nodeID]
	return p, ok
}

// WithdrawPeer revokes the peer's trust record and removes the peer from
// the enrolled set: a withdrawn node is no longer discoverable as an active
// peer (MESH-09).
func (n *Node) WithdrawPeer(nodeID, actor string, now time.Time) error {
	const op = "mesh-withdraw-peer"
	if strings.TrimSpace(actor) == "" || now.IsZero() {
		return store.ET1(op, "F18-4-NODE-ACTOR", "Actor", "peer withdrawal is attributed to an acting principal at a declared instant")
	}
	n.peerMu.Lock()
	peer, ok := n.peers[nodeID]
	if ok {
		delete(n.peers, nodeID)
		delete(n.byPrinc, peer.PrincipalID)
	}
	n.peerMu.Unlock()
	if !ok {
		return store.ET2(op, "no peer "+quote(nodeID)+" is enrolled")
	}
	return n.Trust.RevokeTrust(peer.TrustRecordID, actor, now)
}

// RevokePeerTrust revokes the peer's trust record while retaining the
// enrolment record: a revoked peer is refused on every subsequent operation
// (MESH-05) and the revocation survives partition and recovery.
func (n *Node) RevokePeerTrust(nodeID, actor string, now time.Time) error {
	peer, ok := n.Peer(nodeID)
	if !ok {
		return store.ET2("mesh-revoke-peer", "no peer "+quote(nodeID)+" is enrolled")
	}
	return n.Trust.RevokeTrust(peer.TrustRecordID, actor, now)
}

// publisherTrusted decides whether a publishing node identity is known and
// trusted at the declared instant, evaluated against the local trust fabric
// of record (never against a peer-asserted statement).
func (n *Node) publisherTrusted(publisherNode string, now time.Time) bool {
	peer, ok := n.Peer(publisherNode)
	if !ok {
		return false
	}
	rec, err := n.Trust.GetTrust(peer.TrustRecordID)
	if err != nil {
		return false
	}
	if rec.Status != trustfabric.TrustStatusActive {
		return false
	}
	return rec.ExpiresAt.After(now)
}

func (n *Node) nodePrincipal() string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.nodePrincipalID
}

// RegistryAuditPath returns the node's registry audit stream path.
func (n *Node) RegistryAuditPath() string { return n.Registry.AuditPath() }

// PublishRecord performs a locally governed publication: the presenting
// principal must authenticate through the identity boundary and its
// credential owner must match the claimed publisher identity, and the
// publication must be authorised by the node's registry policy. Publication
// creates information only; it confers no authority (REG4-09, SEC4-03).
func (n *Node) PublishRecord(presentingPrincipalID, secret string, rec distregistry.Record, now time.Time) (distregistry.Record, error) {
	ctx, err := n.Identity.Authenticate(secret, identity.ModeAsService, now)
	if err != nil {
		return distregistry.Record{}, err
	}
	if ctx.PrincipalID != presentingPrincipalID {
		return distregistry.Record{}, store.ET1("mesh-publish", "F18-4-NODE-AUTH", "Principal",
			"publication is performed by the authenticated principal; a claimed publisher identity that does not match the credential owner is refused (SEC4-03)")
	}
	return n.Registry.Publish(distregistry.PublishOptions{
		Record:                 rec,
		AuthenticatedPublisher: ctx.PrincipalID,
		Now:                    now,
	})
}

func coLocated(a, b string) bool {
	if strings.TrimSpace(b) == "" {
		return false
	}
	return isWithin(a, b) || isWithin(b, a)
}

func isWithin(candidate, dir string) bool {
	cand, err := filepath.Abs(filepath.Clean(candidate))
	if err != nil {
		return false
	}
	root, err := filepath.Abs(filepath.Clean(dir))
	if err != nil {
		return false
	}
	if cand == root {
		return true
	}
	return strings.HasPrefix(cand, root+string(filepath.Separator))
}

func quote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
