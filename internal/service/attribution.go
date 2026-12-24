package service

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/trustfabric"
)

// ClassAttribution is the refusal rule of the attribution surface.
const ClassAttribution = "service-attribution"

// opAdmission is the single operation class of the service attribution
// stream.
const opAdmission = "service-admission"

// Audit outcomes of record.
const (
	outcomeAccepted = "accepted"
	outcomeRefused  = "refused"
)

// Closed static detail set of the service audit stream. Every detail is a
// fixed literal of the admission boundary: no detail accepts request
// headers, bodies or any request-controlled value, so the stream carries
// no secret material by construction (ATTR-03, AC-13). The precise
// internal reasons of authentication and execution refusals are
// attributed in the identity and trust audit streams of record, which
// are themselves secret-free by construction.
const (
	detailNoCredential         = "no credential presented"
	detailAuthRefused          = "authentication refused"
	detailExecRefused          = "execution resolution refused"
	detailModeUndeclared       = "execution mode undeclared on the wire"
	detailDelegationUndeclared = "delegated mode without a declared delegation identity"
	detailQueryRefused         = "request query refused: the credential header is the only credential channel"
	detailBodyRefused          = "request body refused"
	detailEndpointUnknown      = "endpoint unknown"
	detailMethodRefused        = "method not allowed"
	detailAccepted             = "execution admitted"
)

// ServiceAuditEvent is one attribution event of the service stream. The
// field set is closed: attribution identifiers arrive only from accepted
// execution resolution, never from request headers or bodies (AC-12,
// ATTR-03).
type ServiceAuditEvent struct {
	At                    time.Time `json:"at"`
	Op                    string    `json:"op"`
	Outcome               string    `json:"outcome"`
	ExecutionMode         string    `json:"execution_mode,omitempty"`
	CallingPrincipalID    string    `json:"calling_principal_id,omitempty"`
	CredentialID          string    `json:"credential_id,omitempty"`
	CredentialOwnerID     string    `json:"credential_owner_id,omitempty"`
	ActingPrincipalID     string    `json:"acting_principal_id,omitempty"`
	DelegatingPrincipalID string    `json:"delegating_principal_id,omitempty"`
	DelegationID          string    `json:"delegation_id,omitempty"`
	Detail                string    `json:"detail,omitempty"`
}

// auditLog is the append-only attribution stream of record: JSON Lines
// under <AuditRoot>/audit/audit.jsonl, restrictive permissions (0700
// directory, 0600 file).
type auditLog struct {
	mu   sync.Mutex
	path string
	f    *os.File
}

func openAudit(root string) (*auditLog, error) {
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, store.ET1("service-audit", ClassAttribution, "AuditRoot",
			"the audit root is not usable: "+err.Error())
	}
	dir := filepath.Join(root, "audit")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, store.ET1("service-audit", ClassAttribution, "AuditRoot",
			"the audit directory is not usable: "+err.Error())
	}
	path := filepath.Join(dir, "audit.jsonl")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, store.ET1("service-audit", ClassAttribution, "AuditRoot",
			"the attribution stream of record is not openable: "+err.Error())
	}
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return nil, store.ET1("service-audit", ClassAttribution, "AuditRoot",
			"the attribution stream of record could not be restricted: "+err.Error())
	}
	return &auditLog{path: path, f: f}, nil
}

// append writes one attribution event. The event structure admits no
// secret material; a marshalling failure drops the event rather than
// writing a malformed line (the stream stays parseable and append-only).
func (a *auditLog) append(ev ServiceAuditEvent) {
	if a == nil {
		return
	}
	raw, err := json.Marshal(ev)
	if err != nil {
		return
	}
	raw = append(raw, '\n')
	a.mu.Lock()
	defer a.mu.Unlock()
	a.f.Write(raw)
}

// refusedEvent builds the refused-class audit event for the edge.
func refusedEvent(now time.Time, detail string) ServiceAuditEvent {
	return ServiceAuditEvent{At: now, Op: opAdmission, Outcome: outcomeRefused, Detail: detail}
}

// acceptedEvent builds the accepted-class audit event carrying the full
// execution attribution of record (AC-12).
func acceptedEvent(now time.Time, attr trustfabric.ExecutionAttribution) ServiceAuditEvent {
	return ServiceAuditEvent{
		At:                    now,
		Op:                    opAdmission,
		Outcome:               outcomeAccepted,
		ExecutionMode:         string(attr.ExecutionMode),
		CallingPrincipalID:    attr.CallingPrincipalID,
		CredentialID:          attr.CredentialID,
		CredentialOwnerID:     attr.CredentialOwnerID,
		ActingPrincipalID:     attr.ActingPrincipalID,
		DelegatingPrincipalID: attr.DelegatingPrincipalID,
		DelegationID:          attr.DelegationID,
		Detail:                detailAccepted,
	}
}

// refusalBody is the closed refusal envelope. Every refusal of a given
// class is byte-identical: no refusal carries an internal failure reason,
// a credential material echo or any request-controlled value (ADM-04,
// ATTR-01, SEC2-07 posture).
type refusalBody struct {
	Status      string `json:"status"`
	Disposition string `json:"disposition"`
}

func writeRefusal(w http.ResponseWriter, code int, disposition string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	raw, err := json.Marshal(refusalBody{Status: "refused", Disposition: disposition})
	if err != nil {
		return
	}
	w.Write(raw)
}

// attributionBody is the closed success envelope. Every field derives
// from the accepted execution attribution of record; none carries secret
// material (ATTR-01, AC-13).
type attributionBody struct {
	Status                        string    `json:"status"`
	ExecutionMode                 string    `json:"execution_mode"`
	CallingPrincipalID            string    `json:"calling_principal_id"`
	CallingPrincipalKind          string    `json:"calling_principal_kind"`
	CredentialID                  string    `json:"credential_id"`
	CredentialOwnerID             string    `json:"credential_owner_id"`
	ActingPrincipalID             string    `json:"acting_principal_id"`
	DelegatingPrincipalID         string    `json:"delegating_principal_id,omitempty"`
	DelegationID                  string    `json:"delegation_id,omitempty"`
	EffectiveScopes               []string  `json:"effective_scopes"`
	EffectiveResourceRestrictions []string  `json:"effective_resource_restrictions"`
	GovernanceGrantsUsed          []string  `json:"governance_grants_used"`
	EffectiveExpiry               time.Time `json:"effective_expiry"`
}

func writeAttribution(w http.ResponseWriter, attr trustfabric.ExecutionAttribution) {
	body := attributionBody{
		Status:                        "accepted",
		ExecutionMode:                 string(attr.ExecutionMode),
		CallingPrincipalID:            attr.CallingPrincipalID,
		CallingPrincipalKind:          attr.CallingPrincipalKind,
		CredentialID:                  attr.CredentialID,
		CredentialOwnerID:             attr.CredentialOwnerID,
		ActingPrincipalID:             attr.ActingPrincipalID,
		DelegatingPrincipalID:         attr.DelegatingPrincipalID,
		DelegationID:                  attr.DelegationID,
		EffectiveScopes:               attr.EffectiveScopes,
		EffectiveResourceRestrictions: attr.EffectiveResourceRestrictions,
		GovernanceGrantsUsed:          attr.GovernanceGrantsUsed,
		EffectiveExpiry:               attr.EffectiveExpiry,
	}
	raw, err := json.Marshal(body)
	if err != nil {
		writeRefusal(w, http.StatusForbidden, dispExecutionRefused)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(raw)
}
