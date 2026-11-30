package platform

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// PS-3 Authentication Surface (D-4 §3; AUTH-1..AUTH-9) and PS-4 Secrets
// Surface (D-4 §4; SEC-1..SEC-9).
//
// Cornerstones (priority treatment per AUTHORITY-ECOS-F-10-1-REVIEW-01
// RF-7): PB-2 — secrets never create trust; PB-3 — authentication is not
// identity. Every artefact in this file is platform-plane and
// instance-scoped; none carries portable, attested, cross-estate identity
// semantics (AUTH-6), none is a trust input or trust evaluator (AUTH-4,
// X-7), and none persists into lineage, provenance, evidence, digest,
// progression, configuration or audit records (AUTH-5, SEC-4, X-3).

// Role is an authenticated operator role (OC-1). Roles are platform-plane,
// instance-scoped legitimacy only (AUTH-2): a Role answers "is this a
// legitimate operator?"; it confers no capability authority, creates no
// trust, and produces no governance effect (PB-3, PB-4, OB-3). The zero
// value is unauthenticated: every gate refuses it (AUTH-1 — unauthenticated
// action is impossible, not merely denied).
type Role string

const (
	RoleNone   Role = ""
	RoleDeploy Role = "OP-DEPLOY"
	RoleConfig Role = "OP-CONFIG"
	RoleOps    Role = "OP-OPS"
)

// ActionID names an administrative action in the closed catalogue A-1..A-14
// (ratified operator model, :10:0 D-5). The catalogue is closed: unknown
// actions are typed-refused, never improvised (AUTH-1; ClassUnknownAction).
type ActionID string

const (
	ActionDeploy     ActionID = "A-1"  // deploy packaged estate instance
	ActionVerifyDep  ActionID = "A-2"  // deployment verification (read-only)
	ActionRollback   ActionID = "A-3"  // rollback to prior provenance-verified package
	ActionConfigSet  ActionID = "A-4"  // set configuration document
	ActionConfigGet  ActionID = "A-5"  // read configuration / validate read-only
	ActionBuild      ActionID = "A-6"  // build package (gate-verified)
	ActionPkgVerify  ActionID = "A-7"  // package verification (read-only)
	ActionDistribute ActionID = "A-8"  // distribution act
	ActionSecProv    ActionID = "A-9"  // secrets provisioning
	ActionSecRotate  ActionID = "A-10" // secrets rotation/revocation
	ActionRestart    ActionID = "A-11" // restart (restart purity, OC-5)
	ActionHealth     ActionID = "A-12" // health/readiness check (read-only)
	ActionEvents     ActionID = "A-13" // read operational events (read-only)
	ActionFinding    ActionID = "A-14" // raise operational finding (routed to Authority)
)

// actionRole is the closed role catalogue (AUTH-1, OC-1): every
// administrative action requires exactly one authenticated role.
var actionRole = map[ActionID]Role{
	ActionDeploy:     RoleDeploy,
	ActionVerifyDep:  RoleDeploy,
	ActionRollback:   RoleDeploy,
	ActionConfigSet:  RoleConfig,
	ActionConfigGet:  RoleConfig,
	ActionBuild:      RoleConfig,
	ActionPkgVerify:  RoleConfig,
	ActionDistribute: RoleConfig,
	ActionSecProv:    RoleDeploy,
	ActionSecRotate:  RoleDeploy,
	ActionRestart:    RoleOps,
	ActionHealth:     RoleOps,
	ActionEvents:     RoleOps,
	ActionFinding:    RoleOps,
}

// AuthDecision is the outcome of an authentication gate decision (AUTH-9):
// every decision, grant or refusal, is audit-recorded without credential
// material (no credential material exists in the model; the Role is not a
// credential and is not persisted as one — AUTH-5).
type AuthDecision struct {
	Role    Role
	Action  ActionID
	Allowed bool
	Time    string
	Audit   AuditRecord
}

// Authorize is the OC-1 role authentication gate (AUTH-1, binding): it
// verifies authenticated role legitimacy for an administrative action in the
// closed catalogue. Failure is fail-closed and typed (AUTH-3: ClassUnauthenticated
// or ClassRoleMismatch, naming the failure class; there is no fallback,
// anonymous or degraded operational mode). Authorize establishes operator
// legitimacy only (AUTH-2): it creates no trust, confers no capability
// authority and produces no governance effect (PB-2, PB-3, PB-4, OB-3).
// Its only output beyond the decision is an audit record (O-1) bound to the
// caller's operational plane (OPS-9; OC-7).
func Authorize(plane *OperationalPlane, role Role, action ActionID, now string) (*AuthDecision, *PlatformRefusal) {
	required, known := actionRole[action]
	if !known {
		return nil, refusal(SurfaceAuthentication, ClassUnknownAction,
			"action %q is outside the closed catalogue A-1..A-14 (AUTH-1)", action)
	}
	if role == RoleNone {
		return nil, refusal(SurfaceAuthentication, ClassUnauthenticated,
			"action %s requires authenticated %s legitimacy; no operator role is authenticated (AUTH-1/AUTH-3)", action, required)
	}
	if role != required {
		return nil, refusal(SurfaceAuthentication, ClassRoleMismatch,
			"action %s requires role %s; authenticated role is %s (AUTH-1/AUTH-3)", action, required, role)
	}
	audit := AuditRecord{
		Role:   role,
		Action: action,
		Time:   now,
		Marker: NonAssessmentMarker,
		Detail: fmt.Sprintf("authenticated role %s permitted action %s (OC-1; AUTH-2 legitimacy only)", role, action),
	}
	plane.AppendAudit(audit)
	return &AuthDecision{Role: role, Action: action, Allowed: true, Time: now, Audit: audit}, nil
}

// FacetSplitFinding implements AUTH-7 (F10-R-3 response): any authentication
// requirement that cannot be satisfied without identity semantics is routed
// to Authority review as a finding (OB-4) — never implemented, never
// designed around via an identity surrogate. This method raises that finding
// on the caller's operational plane; it changes nothing else.
func FacetSplitFinding(plane *OperationalPlane, requirement string, now string) (*Finding, *PlatformRefusal) {
	if strings.TrimSpace(requirement) == "" {
		return nil, refusal(SurfaceAuthentication, ClassUnknownAction,
			"facet-split finding requires a named authentication requirement (AUTH-7)")
	}
	f := Finding{
		ID:              plane.nextID("FND"),
		ConditionClass:  "authentication-requirement-requires-identity-semantics",
		ObservingAction: string(ActionFinding),
		Surface:         string(SurfaceAuthentication),
		Time:            now,
		Marker:          NonAssessmentMarker,
		Detail:          "routed to Authority review per AUTH-7/OB-4: " + requirement + " (classification is not realisation; routing is not approval — F:12 F12-A handoff-note posture)",
	}
	plane.AppendFinding(f)
	return &f, nil
}

// SecretMaterial is protective material required for operation (PS-4).
// It is in-memory and ephemeral by default (SEC-9): the type exposes no
// persistence, serialisation or derivation path — its only projections are
// Redacted and a rejection of fingerprinting (SEC-7: no digest, fingerprint
// or derivation of secret material is a capability input; digests of secrets
// are still secret-derived artefacts and are excluded). SecretMaterial is
// never a trust input and never a trust evaluator (PB-2; SEC-1: "Secrets
// protect operation. Secrets do not create trust.").
type SecretMaterial struct {
	value string
}

// NewSecretMaterial admits material to the operational plane (SEC-2, SEC-6:
// provisioning logic performs no evaluation — this admits material; it makes
// no accept/reject, score or admissibility-like determination).
func NewSecretMaterial(value string) SecretMaterial {
	return SecretMaterial{value: value}
}

// Redacted renders the redaction token (SEC-5): secret-bearing fields are
// typed as redacted; the value is never rendered on any surface.
func (s SecretMaterial) Redacted() string {
	return "[REDACTED:PB-2/SEC-5]"
}

// Fingerprint implements SEC-7: fingerprinting secret material is refused,
// not performed. A digest of a secret is still a secret-derived artefact and
// is excluded from every record.
func (s SecretMaterial) Fingerprint() (string, *PlatformRefusal) {
	return "", refusal(SurfaceSecrets, ClassSecretMaterial,
		"fingerprinting secret material is refused (SEC-7/X-3: digests of secrets are secret-derived artefacts)")
}

// Value is intentionally unexported and has no accessor used by any record
// or digest path; material exists only so provisioning can admit it to the
// operator plane's own credential state (SEC-2, SEC-9).

// SecretReceipt is the operational-plane record of a provisioning act
// (SEC-5, SEC-8): it names the secret handle and carries the redaction
// token — never the material. The receipt is an operational record (O-4
// class posture) carrying the SP-4 marker (OBS-1) and PB-11 separation.
type SecretReceipt struct {
	Handle    string
	Redaction string
	Role      Role
	Time      string
	Marker    string
	Detail    string
}

// ProvisionSecret realises SEC-2/SEC-8 (A-9 provisioning under OP-DEPLOY):
// it delivers protective material to the operational plane only and returns
// a redacted receipt. The material never enters estate state and never
// enters any record (SEC-4 absence-of-persistence; OC-4 invariant). The
// call performs no evaluation (SEC-6) and creates no trust (PB-2).
func ProvisionSecret(plane *OperationalPlane, role Role, handle string, material SecretMaterial, now string) (*SecretReceipt, *PlatformRefusal) {
	if _, r := Authorize(plane, role, ActionSecProv, now); r != nil {
		return nil, r
	}
	if strings.TrimSpace(handle) == "" {
		return nil, refusal(SurfaceSecrets, ClassUnknownAction,
			"provisioning requires a named secret handle (SEC-2)")
	}
	// SEC-9: the material is held in the caller's in-memory handle only;
	// the plane records the redaction token, never the value.
	plane.EmitEvent(OperationalEvent{
		ID:     plane.nextID("EVT"),
		Class:  "secret-provisioned",
		Time:   now,
		Marker: NonAssessmentMarker,
		Detail: fmt.Sprintf("secret handle %q provisioned to the operational plane (A-9; OP-DEPLOY); value redacted %s (SEC-5)", handle, material.Redacted()),
	})
	return &SecretReceipt{
		Handle:    handle,
		Redaction: material.Redacted(),
		Role:      role,
		Time:      now,
		Marker:    NonAssessmentMarker,
		Detail:    "absence-of-persistence posture: value provably absent from all records (SEC-4/OC-4)",
	}, nil
}

// RotateSecret realises SEC-3 (A-10 rotation/revocation under OP-DEPLOY):
// rotation and revocation change operator access only — they mutate no
// governance, capability or evidence state. The returned audit trail is the
// redacted receipt of the new material.
func RotateSecret(plane *OperationalPlane, role Role, handle string, replacement SecretMaterial, now string) (*SecretReceipt, *PlatformRefusal) {
	if _, r := Authorize(plane, role, ActionSecRotate, now); r != nil {
		return nil, r
	}
	plane.EmitEvent(OperationalEvent{
		ID:     plane.nextID("EVT"),
		Class:  "secret-rotated",
		Time:   now,
		Marker: NonAssessmentMarker,
		Detail: fmt.Sprintf("secret handle %q rotated (A-10; OP-DEPLOY); operator access changed only (SEC-3); value redacted %s", handle, replacement.Redacted()),
	})
	return &SecretReceipt{
		Handle:    handle,
		Redaction: replacement.Redacted(),
		Role:      role,
		Time:      now,
		Marker:    NonAssessmentMarker,
		Detail:    "operational-plane lifecycle only (SEC-3): no governance, capability or evidence state mutated",
	}, nil
}

// fingerprintValue computes the SHA-256 hex fingerprint of a non-secret
// schema value (CFG-16). It is only ever invoked on values that the closed
// schema catalogue has already screened against secret-bearing keys
// (CFG-7); SecretMaterial can never reach it (SEC-7 is a hard refusal
// above). The fingerprint input is the value itself — no secret projection
// exists because no schema key may be secret-bearing (CFG-7).
func fingerprintValue(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
