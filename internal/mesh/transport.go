package mesh

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/chorais/lattice/internal/distregistry"
	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/store"
)

// The mesh transport is a loopback-only HTTP adapter, separate from the
// accepted F18-3 service surface (internal/service), which is consumed
// unchanged. It mirrors the accepted edge posture: staged 401/403 refusals,
// closed envelopes, bounded request bodies and a secret-free audit stream.
// Non-loopback configuration and endpoints are refused by construction
// (MESH-10, commission §10-D transport restrictions).

const (
	meshExchangePath = "/v1/mesh/exchange"
	meshRecordsPath  = "/v1/mesh/records"

	headerMode       = "Lattice-Mesh-Mode"
	headerSecret     = "Lattice-Mesh-Secret"
	headerDelegation = "Lattice-Delegation-ID"

	// maxExchangeRecords bounds one synchronisation exchange (SYNC
	// boundedness); maxMeshBody bounds every request body.
	maxExchangeRecords = 16
	maxMeshBody        = 1 << 20

	meshAuditDir  = "audit"
	meshAuditFile = "mesh-audit.jsonl"
)

// Closed mesh-operation dispositions of record. Authentication-stage
// failures never fold into authorisation outcomes; every envelope is closed
// and secret-free.
const (
	dispUnauthenticated  = "unauthenticated"
	dispForbidden        = "forbidden"
	dispBadRequest       = "bad-request"
	dispUnknownEndpoint  = "unknown-endpoint"
	dispMethodNotAllowed = "method-not-allowed"
	dispInternal         = "internal"
)

// Per-record exchange outcomes beyond the registry's own deterministic
// dispositions. The registry outcomes (ADMITTED, DUPLICATE, STALE, CONFLICT,
// TERMINAL-REVOKED, REFUSED) are passed through unchanged.
const (
	outcomeProvenanceRefused = "REFUSED-PROVENANCE"
	outcomePolicyRefused     = "REFUSED-POLICY"
)

// meshEnvelope is the closed refusal envelope shared by every mesh refusal.
type meshEnvelope struct {
	Status      string   `json:"status"`
	Disposition string   `json:"disposition"`
	Detail      string   `json:"detail,omitempty"`
	Reasons     []string `json:"reasons,omitempty"`
}

// exchangeRequest is the closed synchronisation request body.
type exchangeRequest struct {
	Records []distregistry.Record `json:"records"`
}

// ExchangeOutcome is the deterministic disposition of one synchronised
// record update, attributed to its record identity.
type ExchangeOutcome struct {
	RecordID      string `json:"record_id"`
	PublisherNode string `json:"publisher_node,omitempty"`
	Outcome       string `json:"outcome"`
	Detail        string `json:"detail,omitempty"`
}

type exchangeResponse struct {
	Outcomes []ExchangeOutcome `json:"outcomes"`
}

type recordsResponse struct {
	Records []distregistry.Record `json:"records"`
}

// loopbackHost validates that addr is a loopback-only host:port declaration
// and returns the host component. The mesh binds loopback only; any other
// address family is refused (MESH-10).
func loopbackHost(addr string) (string, bool) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		// A bare loopback address without a port is still a valid
		// declaration of intent for validation purposes, but binding
		// requires a port; accept only the host check for bare forms.
		host = addr
	}
	switch host {
	case "127.0.0.1", "localhost", "::1":
		return host, true
	default:
		return "", false
	}
}

// Start opens the node's loopback listener and serves the mesh transport.
// The bind address was validated loopback-only at OpenNode; binding is
// performed on the declared address only.
func (n *Node) Start() error {
	const op = "mesh-node-start"
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.listener != nil {
		return store.ET1(op, "F18-4-NODE-LISTENER", "Listener", "the mesh node is already serving")
	}
	ln, err := net.Listen("tcp", n.cfg.BindAddress)
	if err != nil {
		return store.ET1(op, "F18-4-NODE-LISTENER", "BindAddress", "the loopback listener is not startable: "+err.Error())
	}
	srv := &http.Server{
		Handler:           n,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
	}
	n.listener = ln
	n.server = srv
	go func() { _ = srv.Serve(ln) }()
	return nil
}

// Endpoint returns the loopback endpoint the node is serving on.
func (n *Node) Endpoint() string {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.listener == nil {
		return ""
	}
	return n.listener.Addr().String()
}

// Stop closes the mesh transport. Closing the listener is the partition
// primitive of record: while stopped, the node is unreachable from peers
// but its local state, revocations and governance remain intact (FAIL4
// partition posture). Start may be called again after Stop to model
// recovery; every reconnection reauthenticates the peer and reevaluates
// trust because no peer session state exists.
func (n *Node) Stop() error {
	n.mu.Lock()
	srv, ln := n.server, n.listener
	n.server, n.listener = nil, nil
	n.mu.Unlock()
	if srv == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	_ = ln.Close()
	return nil
}

// ServeHTTP is the mesh edge pipeline. Request order of record mirrors the
// accepted F18-3 posture: execution-mode parse, authentication stage, peer
// and trust authorisation stage, then endpoint, method and body handling.
func (n *Node) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer func() {
		// The mesh transport never leaks internal state through panics;
		// any unexpected edge failure degrades to the closed envelope.
		if rec := recover(); rec != nil {
			writeRefusal(w, http.StatusInternalServerError, meshEnvelope{
				Status: "refused", Disposition: dispInternal,
				Detail: "the mesh transport refused the operation internally",
			})
		}
	}()

	mode, delegationID, modeErr := parseMode(r)
	if modeErr != nil {
		writeRefusal(w, http.StatusBadRequest, meshEnvelope{
			Status: "refused", Disposition: dispBadRequest, Detail: modeErr.Error(),
		})
		return
	}

	now := time.Now()
	pc, ref := n.evaluatePeer(mode, r.Header.Get(headerSecret), delegationID, now)
	if ref != nil {
		n.audit(now, "mesh-edge", "refused", "", "", "",
			"mesh operation refused at the "+ref.stage+" stage")
		switch ref.stage {
		case stageAuthentication:
			writeRefusal(w, http.StatusUnauthorized, meshEnvelope{
				Status: "refused", Disposition: dispUnauthenticated, Detail: ref.detail,
			})
		default:
			env := meshEnvelope{Status: "refused", Disposition: dispForbidden, Detail: ref.detail}
			if ref.decision != nil {
				env.Reasons = ref.decision.Reasons
			}
			writeRefusal(w, http.StatusForbidden, env)
		}
		return
	}

	switch {
	case r.URL.Path == meshExchangePath && r.Method == http.MethodPost:
		n.serveExchange(w, r, pc, now)
	case r.URL.Path == meshRecordsPath && r.Method == http.MethodGet:
		n.serveFetch(w, r, pc, now)
	case r.URL.Path == meshExchangePath || r.URL.Path == meshRecordsPath:
		writeRefusal(w, http.StatusMethodNotAllowed, meshEnvelope{
			Status: "refused", Disposition: dispMethodNotAllowed,
			Detail: "the mesh endpoint does not accept the declared method",
		})
	default:
		writeRefusal(w, http.StatusNotFound, meshEnvelope{
			Status: "refused", Disposition: dispUnknownEndpoint,
			Detail: "the mesh transport exposes only the declared exchange and records endpoints",
		})
	}
}

// parseMode resolves the declared execution mode. Absent and as-service
// declarations resolve to as-service; on-behalf-of-user requires a declared
// delegation identifier; every other value is refused.
func parseMode(r *http.Request) (identity.ExecutionMode, string, error) {
	switch m := r.Header.Get(headerMode); m {
	case "", string(identity.ModeAsService):
		return identity.ModeAsService, "", nil
	case string(identity.ModeOnBehalfOfUser):
		d := r.Header.Get(headerDelegation)
		if d == "" {
			return "", "", errors.New("on-behalf-of-user execution requires a declared delegation identifier")
		}
		return identity.ModeOnBehalfOfUser, d, nil
	default:
		return "", "", errors.New("the declared execution mode is not one of the accepted execution modes")
	}
}

// serveExchange handles one bounded synchronisation exchange: each record is
// checked for provenance (the presenting peer may only push records it
// published itself — no provenance relaying), resource governance and then
// admitted through the deterministic registry ingest of record.
func (n *Node) serveExchange(w http.ResponseWriter, r *http.Request, pc *PeerContext, now time.Time) {
	// Operation scope: the effective-authority intersection must carry the
	// mesh exchange scope (AUTH4-06).
	if ref := requireScope(pc, ScopeMeshExchange); ref != nil {
		n.refuseForbidden(w, r, pc, now, "mesh-exchange", ref)
		return
	}

	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxMeshBody))
	dec.DisallowUnknownFields()
	var req exchangeRequest
	if err := dec.Decode(&req); err != nil {
		writeRefusal(w, http.StatusBadRequest, meshEnvelope{
			Status: "refused", Disposition: dispBadRequest,
			Detail: "the exchange body does not conform to the closed exchange schema or exceeds the bounded size",
		})
		return
	}
	if len(req.Records) == 0 || len(req.Records) > maxExchangeRecords {
		writeRefusal(w, http.StatusBadRequest, meshEnvelope{
			Status: "refused", Disposition: dispBadRequest,
			Detail: "an exchange must carry between one and sixteen records",
		})
		return
	}

	outcomes := make([]ExchangeOutcome, 0, len(req.Records))
	for _, rec := range req.Records {
		// Provenance: the presenting peer may only publish records whose
		// publishing node is itself. Relaying or laundering another node's
		// provenance is refused (SEC4-03, TM4-06).
		if rec.PublisherNode != pc.NodeID {
			outcomes = append(outcomes, ExchangeOutcome{
				RecordID: rec.ID, PublisherNode: rec.PublisherNode,
				Outcome: outcomeProvenanceRefused,
				Detail:  "a peer may only synchronise records it published itself; provenance relaying is refused",
			})
			continue
		}
		// Resource governance per record type: local governance is decisive
		// over any trust outcome (AUTH4-08).
		if ref := n.requireResourcePolicy(pc.PrincipalID, "exchange", rec.RecordType); ref != nil {
			outcomes = append(outcomes, ExchangeOutcome{
				RecordID: rec.ID, PublisherNode: rec.PublisherNode,
				Outcome: outcomePolicyRefused, Detail: ref.detail,
			})
			continue
		}
		out, err := n.Registry.Ingest(distregistry.IngestOptions{
			Record: rec, AuthenticatedPeer: pc.PrincipalID, Now: now,
		})
		if err != nil {
			outcomes = append(outcomes, ExchangeOutcome{
				RecordID: rec.ID, PublisherNode: rec.PublisherNode,
				Outcome: string(distregistry.IngestRefused), Detail: err.Error(),
			})
			continue
		}
		outcomes = append(outcomes, ExchangeOutcome{
			RecordID: rec.ID, PublisherNode: rec.PublisherNode,
			Outcome: string(out),
		})
	}
	n.audit(now, "mesh-exchange", "admitted", pc.NodeID, pc.PrincipalID, pc.CredentialID,
		"exchange evaluated with per-record deterministic dispositions")
	writeJSON(w, http.StatusOK, exchangeResponse{Outcomes: outcomes})
}

// serveFetch handles a bounded discovery request. Discovery returns
// information only: every returned record is already a locally admitted,
// integrity-verified, unexpired, unrevoked record, and the response confers
// no authority on the requester (REG4-09, commission §10-B).
func (n *Node) serveFetch(w http.ResponseWriter, r *http.Request, pc *PeerContext, now time.Time) {
	if r.URL.RawQuery == "" {
		writeRefusal(w, http.StatusBadRequest, meshEnvelope{
			Status: "refused", Disposition: dispBadRequest,
			Detail: "a discovery request must declare the record type to discover",
		})
		return
	}
	q := r.URL.Query()
	recordType := q.Get("type")
	subject := q.Get("subject")

	// Operation scope (AUTH4-06).
	if ref := requireScope(pc, ScopeMeshFetch); ref != nil {
		n.refuseForbidden(w, r, pc, now, "mesh-fetch", ref)
		return
	}
	// Resource governance for the discovery operation and record type.
	if ref := n.requireResourcePolicy(pc.PrincipalID, "fetch", recordType); ref != nil {
		n.refuseForbidden(w, r, pc, now, "mesh-fetch", ref)
		return
	}

	records, err := n.Registry.Discover(recordType, subject, now)
	if err != nil {
		// Unknown record types and undeclared queries fail closed with the
		// closed bad-request envelope; no silent fallback exists.
		writeRefusal(w, http.StatusBadRequest, meshEnvelope{
			Status: "refused", Disposition: dispBadRequest,
			Detail: "the discovery request is not resolvable against the closed record-type set",
		})
		return
	}
	n.audit(now, "mesh-fetch", "admitted", pc.NodeID, pc.PrincipalID, pc.CredentialID,
		"discovery resolved against locally admitted records only")
	writeJSON(w, http.StatusOK, recordsResponse{Records: records})
}

// refuseForbidden records and emits an authorisation-stage refusal envelope.
func (n *Node) refuseForbidden(w http.ResponseWriter, r *http.Request, pc *PeerContext, now time.Time, op string, ref *refusal) {
	n.audit(now, op, "refused", pc.NodeID, pc.PrincipalID, pc.CredentialID, ref.detail)
	env := meshEnvelope{Status: "refused", Disposition: dispForbidden, Detail: ref.detail}
	if ref.decision != nil {
		env.Reasons = ref.decision.Reasons
	}
	writeRefusal(w, http.StatusForbidden, env)
}

func writeRefusal(w http.ResponseWriter, code int, env meshEnvelope) {
	writeJSON(w, code, env)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"status":"refused","disposition":"internal"}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write(b)
}

// AuditPath returns the node's mesh audit stream path (evidence surface).
func (n *Node) AuditPath() string {
	return filepath.Join(n.cfg.AuditRoot, meshAuditDir, meshAuditFile)
}

// audit appends one secret-free mesh audit event. The closed event field
// set carries node identity, principal identity, credential identity and
// closed detail strings — never credential secrets or record content.
func (n *Node) audit(at time.Time, op, outcome, peerNode, peerPrincipal, credentialID, detail string) {
	type meshAuditEvent struct {
		At            time.Time `json:"at"`
		Op            string    `json:"op"`
		Outcome       string    `json:"outcome"`
		PeerNodeID    string    `json:"peer_node_id,omitempty"`
		PeerPrincipal string    `json:"peer_principal,omitempty"`
		CredentialID  string    `json:"credential_id,omitempty"`
		Detail        string    `json:"detail,omitempty"`
	}
	ev := meshAuditEvent{At: at.UTC(), Op: op, Outcome: outcome,
		PeerNodeID: peerNode, PeerPrincipal: peerPrincipal,
		CredentialID: credentialID, Detail: detail}
	b, err := json.Marshal(ev)
	if err != nil {
		return
	}
	dir := filepath.Join(n.cfg.AuditRoot, meshAuditDir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(dir, meshAuditFile), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(b, '\n'))
}
