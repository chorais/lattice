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

// Trust Fabric foundation of record (F18-2-D): trust evaluation over
// services, systems, exchanges, lattice-to-lattice relationships and
// providers, with principal and service attestation. A trust evaluation is
// attributable and explainable without exposing secrets, and it is never a
// single unqualified Boolean: the decision distinguishes identity
// established, credential verified, attestation evaluated, authority
// evaluated, admission permitted/refused and delegation validated
// (F18-2-AC-10).
const (
	TrustKindService  = "service"
	TrustKindSystem   = "system"
	TrustKindExchange = "exchange"
	TrustKindLattice  = "lattice"
	TrustKindProvider = "provider"

	TrustStatusActive  = "active"
	TrustStatusRevoked = "revoked"

	// TrustPermitted and TrustRefused are the overall decision outcomes.
	// They are the only two values Overall may take; the explanation lives
	// in the components and reasons, never in a widened outcome space.
	TrustPermitted = "permitted"
	TrustRefused   = "refused"
)

// TrustRecord is a trust establishment between an issuer and a subject for
// one trust kind. The identifier is declared and never re-minted.
type TrustRecord struct {
	ID string
	// Kind is one of the five accepted trust kinds.
	Kind string
	// SubjectID is the trusted principal.
	SubjectID string
	// IssuerID is the trusting principal; issuer and subject are distinct.
	IssuerID string
	// PolicyID optionally names the governing TrustPolicy.
	PolicyID string
	// RequiresAttestation records whether a valid attestation is required
	// for the trust to evaluate as permitted.
	RequiresAttestation bool
	Status              string
	IssuedAt            time.Time
	ExpiresAt           time.Time
	RevokedAt           time.Time
	RevokedBy           string
}

// TrustPolicy is a named trust policy.
type TrustPolicy struct {
	ID                  string
	RequiresAttestation bool
	Status              string
}

// AttestationRecord is a principal/service attestation: an attestor
// asserts a statement about an attested principal. The statement is free
// text that must never carry credential material — any statement
// containing the Lattice credential secret prefix is refused at
// establishment (TRUST-08, SEC2-06).
type AttestationRecord struct {
	ID         string
	AttestedID string
	AttestorID string
	Statement  string
	Status     string
	IssuedAt   time.Time
	ExpiresAt  time.Time
	RevokedAt  time.Time
	RevokedBy  string
}

// TrustOptions declare a new trust establishment.
type TrustOptions struct {
	ID                  string
	Kind                string
	SubjectID           string
	IssuerID            string
	PolicyID            string
	RequiresAttestation bool
	IssuedBy            string
	IssuedAt            time.Time
	ExpiresAt           time.Time
}

// EstablishTrust establishes trust between an issuer and a subject
// (F18-2-D). Refusals are typed ET-1 and fail closed: declared identifier
// never re-minted, accepted trust kinds only, issuer distinct from
// subject, both principals existing and active in the identity store,
// mandatory future expiry, and a referenced policy that must exist and be
// active — where the policy's attestation requirement governs the record
// (a policy that requires attestation cannot be sidestepped by an
// attestation-free trust record).
func (ts *TrustStore) EstablishTrust(is *identity.IdentityStore, opts TrustOptions) (TrustRecord, error) {
	const op = "trust-establish"
	if strings.TrimSpace(opts.ID) == "" {
		return TrustRecord{}, store.ET1(op, ClassTrust, "Id", "trust identity is declared by the caller and must be non-empty")
	}
	switch opts.Kind {
	case TrustKindService, TrustKindSystem, TrustKindExchange, TrustKindLattice, TrustKindProvider:
	default:
		return TrustRecord{}, store.ET1(op, ClassTrust, "Kind",
			"trust kind must be "+TrustKindService+", "+TrustKindSystem+", "+TrustKindExchange+", "+TrustKindLattice+" or "+TrustKindProvider+
				"; got "+quote(opts.Kind))
	}
	if strings.TrimSpace(opts.SubjectID) == "" || strings.TrimSpace(opts.IssuerID) == "" {
		return TrustRecord{}, store.ET1(op, ClassTrust, "SubjectId", "trust must name both a subject and an issuer")
	}
	if opts.SubjectID == opts.IssuerID {
		return TrustRecord{}, store.ET1(op, ClassTrust, "IssuerId", "an issuer cannot establish trust in itself")
	}
	if strings.TrimSpace(opts.IssuedBy) == "" {
		return TrustRecord{}, store.ET1(op, ClassTrust, "IssuedBy", "establishment is attributed to an acting principal (F18-2-AC-09)")
	}
	if opts.IssuedAt.IsZero() {
		return TrustRecord{}, store.ET1(op, ClassTrust, "IssuedAt", "establishment requires a declared evaluation instant")
	}
	if opts.ExpiresAt.IsZero() {
		return TrustRecord{}, store.ET1(op, ClassTrust, "ExpiresAt", "trust expiry is mandatory; unbounded trust is refused (F18-2-D)")
	}
	if !opts.ExpiresAt.After(opts.IssuedAt) {
		return TrustRecord{}, store.ET1(op, ClassTrust, "ExpiresAt", "trust expiry must lie after the declared establishment instant")
	}
	for _, pid := range []string{opts.SubjectID, opts.IssuerID} {
		p, err := is.GetPrincipal(pid)
		if err != nil {
			return TrustRecord{}, store.ET1(op, ClassTrust, "SubjectId",
				"trust principals must exist in the identity store; no principal "+quote(pid)+" is recorded")
		}
		if p.Status != identity.StatusActive {
			return TrustRecord{}, store.ET1(op, ClassTrust, "SubjectId",
				"trust principals must be active; principal "+quote(pid)+" status is "+quote(p.Status))
		}
	}
	requiresAttestation := opts.RequiresAttestation
	if strings.TrimSpace(opts.PolicyID) != "" {
		policy, err := ts.GetTrustPolicy(opts.PolicyID)
		if err != nil {
			return TrustRecord{}, store.ET1(op, ClassTrust, "PolicyId",
				"a referenced trust policy must exist and be active")
		}
		if policy.Status != TrustStatusActive {
			return TrustRecord{}, store.ET1(op, ClassTrust, "PolicyId",
				"a referenced trust policy must exist and be active")
		}
		if policy.RequiresAttestation {
			requiresAttestation = true
		}
	}

	record := TrustRecord{
		ID:                  opts.ID,
		Kind:                opts.Kind,
		SubjectID:           opts.SubjectID,
		IssuerID:            opts.IssuerID,
		PolicyID:            opts.PolicyID,
		RequiresAttestation: requiresAttestation,
		Status:              TrustStatusActive,
		IssuedAt:            opts.IssuedAt.UTC(),
		ExpiresAt:           opts.ExpiresAt.UTC(),
	}
	ts.mu.Lock()
	defer ts.mu.Unlock()
	if err := refuseForeignClass(ClassTrust); err != nil {
		return TrustRecord{}, err
	}
	path := ts.trustPath(record.ID)
	if _, err := os.Stat(path); err == nil {
		return TrustRecord{}, store.ET1(op, ClassTrust, "Id",
			"trust record "+quote(record.ID)+" already exists; declared identity is never re-minted")
	}
	if err := writeJSON(path, record); err != nil {
		return TrustRecord{}, err
	}
	ts.appendAuditLocked(TrustAuditEvent{At: opts.IssuedAt.UTC(), Op: op, Outcome: auditOutcomeAccepted,
		Actor: opts.IssuedBy, PrincipalID: opts.SubjectID, RecordID: record.ID,
		Detail: "kind=" + opts.Kind + "; issuer=" + opts.IssuerID + attestationDetail(requiresAttestation)})
	return record, nil
}

func attestationDetail(requires bool) string {
	if requires {
		return "; attestation=required"
	}
	return ""
}

// GetTrust returns the trust record with the declared identifier.
func (ts *TrustStore) GetTrust(id string) (TrustRecord, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	return ts.getTrust(id)
}

func (ts *TrustStore) getTrust(id string) (TrustRecord, error) {
	return readRecord[TrustRecord](ts.trustPath(id), "trust-read", ClassTrust, "no trust record "+quote(id)+" is recorded")
}

// RevokeTrust revokes trust fail closed; revocation is terminal and
// attributed (TRUST-04).
func (ts *TrustStore) RevokeTrust(id, actor string, now time.Time) error {
	const op = "trust-revoke"
	if err := revokePreconditions(actor, now, op); err != nil {
		return err
	}
	ts.mu.Lock()
	defer ts.mu.Unlock()
	rec, err := ts.getTrust(id)
	if err != nil {
		return err
	}
	if rec.Status == TrustStatusRevoked {
		return store.ET1(op, ClassTrust, "Status", "trust "+quote(id)+" is already revoked; revocation is terminal")
	}
	rec.Status = TrustStatusRevoked
	rec.RevokedAt = now.UTC()
	rec.RevokedBy = actor
	if err := writeJSON(ts.trustPath(id), rec); err != nil {
		return err
	}
	ts.appendAuditLocked(TrustAuditEvent{At: now.UTC(), Op: op, Outcome: auditOutcomeAccepted, Actor: actor, RecordID: id})
	return nil
}

// revokePreconditions enforces the attributed-instant contract shared by
// every terminal revocation.
func revokePreconditions(actor string, now time.Time, op string) error {
	if strings.TrimSpace(actor) == "" {
		return store.ET1(op, ClassTrust, "Actor", "revocation is attributed to an acting principal (F18-2-AC-09)")
	}
	if now.IsZero() {
		return store.ET1(op, ClassTrust, "Now", "revocation requires a declared evaluation instant")
	}
	return nil
}

// AttestationOptions declare a new attestation.
type AttestationOptions struct {
	ID         string
	AttestedID string
	AttestorID string
	Statement  string
	IssuedBy   string
	IssuedAt   time.Time
	ExpiresAt  time.Time
}

// EstablishAttestation records a principal/service attestation (F18-2-D).
// The attestor must differ from the attested principal, both principals
// must exist and be active, expiry is mandatory and future, and the
// statement must never carry credential material: any statement containing
// the Lattice credential secret prefix is refused (TRUST-08, SEC2-06).
func (ts *TrustStore) EstablishAttestation(is *identity.IdentityStore, opts AttestationOptions) (AttestationRecord, error) {
	const op = "attestation-establish"
	if strings.TrimSpace(opts.ID) == "" {
		return AttestationRecord{}, store.ET1(op, ClassAttestation, "Id", "attestation identity is declared by the caller and must be non-empty")
	}
	if strings.TrimSpace(opts.AttestedID) == "" || strings.TrimSpace(opts.AttestorID) == "" {
		return AttestationRecord{}, store.ET1(op, ClassAttestation, "AttestedId", "an attestation must name both an attested and an attestor principal")
	}
	if opts.AttestedID == opts.AttestorID {
		return AttestationRecord{}, store.ET1(op, ClassAttestation, "AttestorID", "a principal cannot attest itself")
	}
	if strings.TrimSpace(opts.Statement) == "" {
		return AttestationRecord{}, store.ET1(op, ClassAttestation, "Statement", "an attestation must carry a non-empty statement")
	}
	if strings.Contains(opts.Statement, identity.SecretPrefix) {
		return AttestationRecord{}, store.ET1(op, ClassAttestation, "Statement",
			"an attestation statement must never carry credential material; statements containing the credential secret prefix are refused (TRUST-08, SEC2-06)")
	}
	if strings.TrimSpace(opts.IssuedBy) == "" {
		return AttestationRecord{}, store.ET1(op, ClassAttestation, "IssuedBy", "attestation is attributed to an acting principal (F18-2-AC-09)")
	}
	if opts.IssuedAt.IsZero() {
		return AttestationRecord{}, store.ET1(op, ClassAttestation, "IssuedAt", "attestation requires a declared evaluation instant")
	}
	if opts.ExpiresAt.IsZero() {
		return AttestationRecord{}, store.ET1(op, ClassAttestation, "ExpiresAt", "attestation expiry is mandatory; unbounded attestations are refused (F18-2-D)")
	}
	if !opts.ExpiresAt.After(opts.IssuedAt) {
		return AttestationRecord{}, store.ET1(op, ClassAttestation, "ExpiresAt", "attestation expiry must lie after the declared issuance instant")
	}
	for _, pid := range []string{opts.AttestedID, opts.AttestorID} {
		p, err := is.GetPrincipal(pid)
		if err != nil {
			return AttestationRecord{}, store.ET1(op, ClassAttestation, "AttestedId",
				"attestation principals must exist in the identity store; no principal "+quote(pid)+" is recorded")
		}
		if p.Status != identity.StatusActive {
			return AttestationRecord{}, store.ET1(op, ClassAttestation, "AttestedId",
				"attestation principals must be active; principal "+quote(pid)+" status is "+quote(p.Status))
		}
	}
	record := AttestationRecord{
		ID:         opts.ID,
		AttestedID: opts.AttestedID,
		AttestorID: opts.AttestorID,
		Statement:  opts.Statement,
		Status:     TrustStatusActive,
		IssuedAt:   opts.IssuedAt.UTC(),
		ExpiresAt:  opts.ExpiresAt.UTC(),
	}
	ts.mu.Lock()
	defer ts.mu.Unlock()
	if err := refuseForeignClass(ClassAttestation); err != nil {
		return AttestationRecord{}, err
	}
	path := ts.attestationPath(record.ID)
	if _, err := os.Stat(path); err == nil {
		return AttestationRecord{}, store.ET1(op, ClassAttestation, "Id",
			"attestation "+quote(record.ID)+" already exists; declared identity is never re-minted")
	}
	if err := writeJSON(path, record); err != nil {
		return AttestationRecord{}, err
	}
	ts.appendAuditLocked(TrustAuditEvent{At: opts.IssuedAt.UTC(), Op: op, Outcome: auditOutcomeAccepted,
		Actor: opts.IssuedBy, PrincipalID: opts.AttestedID, RecordID: record.ID,
		Detail: "attestor=" + opts.AttestorID})
	return record, nil
}

// GetAttestation returns the attestation with the declared identifier.
func (ts *TrustStore) GetAttestation(id string) (AttestationRecord, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	return ts.getAttestation(id)
}

func (ts *TrustStore) getAttestation(id string) (AttestationRecord, error) {
	return readRecord[AttestationRecord](ts.attestationPath(id), "attestation-read", ClassAttestation,
		"no attestation "+quote(id)+" is recorded")
}

// RevokeAttestation revokes an attestation fail closed; revocation is
// terminal and attributed (TRUST-06).
func (ts *TrustStore) RevokeAttestation(id, actor string, now time.Time) error {
	const op = "attestation-revoke"
	if err := revokePreconditions(actor, now, op); err != nil {
		return err
	}
	ts.mu.Lock()
	defer ts.mu.Unlock()
	rec, err := ts.getAttestation(id)
	if err != nil {
		return err
	}
	if rec.Status == TrustStatusRevoked {
		return store.ET1(op, ClassAttestation, "Status", "attestation "+quote(id)+" is already revoked; revocation is terminal")
	}
	rec.Status = TrustStatusRevoked
	rec.RevokedAt = now.UTC()
	rec.RevokedBy = actor
	if err := writeJSON(ts.attestationPath(id), rec); err != nil {
		return err
	}
	ts.appendAuditLocked(TrustAuditEvent{At: now.UTC(), Op: op, Outcome: auditOutcomeAccepted, Actor: actor, RecordID: id})
	return nil
}

// TrustPolicyOptions declare a new trust policy.
type TrustPolicyOptions struct {
	ID                  string
	RequiresAttestation bool
	Now                 time.Time
}

// CreateTrustPolicy records a named trust policy.
func (ts *TrustStore) CreateTrustPolicy(opts TrustPolicyOptions) (TrustPolicy, error) {
	const op = "trust-policy-create"
	if strings.TrimSpace(opts.ID) == "" {
		return TrustPolicy{}, store.ET1(op, ClassTrustPolicy, "Id", "policy identity is declared by the caller and must be non-empty")
	}
	if opts.Now.IsZero() {
		return TrustPolicy{}, store.ET1(op, ClassTrustPolicy, "Now", "policy creation requires a declared evaluation instant")
	}
	policy := TrustPolicy{ID: opts.ID, RequiresAttestation: opts.RequiresAttestation, Status: TrustStatusActive}
	ts.mu.Lock()
	defer ts.mu.Unlock()
	if err := refuseForeignClass(ClassTrustPolicy); err != nil {
		return TrustPolicy{}, err
	}
	path := ts.policyPath(policy.ID)
	if _, err := os.Stat(path); err == nil {
		return TrustPolicy{}, store.ET1(op, ClassTrustPolicy, "Id",
			"trust policy "+quote(policy.ID)+" already exists; declared identity is never re-minted")
	}
	if err := writeJSON(path, policy); err != nil {
		return TrustPolicy{}, err
	}
	ts.appendAuditLocked(TrustAuditEvent{At: opts.Now.UTC(), Op: op, Outcome: auditOutcomeAccepted, RecordID: policy.ID})
	return policy, nil
}

// GetTrustPolicy returns the policy with the declared identifier.
func (ts *TrustStore) GetTrustPolicy(id string) (TrustPolicy, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	return ts.getTrustPolicy(id)
}

func (ts *TrustStore) getTrustPolicy(id string) (TrustPolicy, error) {
	return readRecord[TrustPolicy](ts.policyPath(id), "policy-read", ClassTrustPolicy, "no trust policy "+quote(id)+" is recorded")
}

// TrustRequest declares the inputs to a trust evaluation. Authority is a
// governance decision and arrives from the caller's governance evaluation
// — never from the trust record itself (TRUST-07: a governance refusal
// overrides otherwise-valid trust).
type TrustRequest struct {
	// TrustID is the trust record under evaluation.
	TrustID string
	// SubjectID is the principal whose trust is being evaluated; it must
	// match the record's subject.
	SubjectID string
	// Kind must match the record's kind.
	Kind string
	// CredentialVerified reports whether the caller's credential
	// verification accepted the subject's credential this evaluation.
	CredentialVerified bool
	// GovernancePermitted reports the caller's governance-evaluated
	// authority outcome for the operation at hand.
	GovernancePermitted bool
	// GovernanceDetail is the caller's governance attribution detail.
	GovernanceDetail string
	// DelegationID optionally names a delegation whose validity the
	// evaluation should attest; empty means no delegation applies.
	DelegationID string
	// AttestationID names the attestation to evaluate when the trust
	// record requires one.
	AttestationID string
	// Now is the evaluation instant.
	Now time.Time
}

// ComponentOutcome is one explained component of a trust decision. The
// components together form the attributable, explainable decision; no
// single Boolean carries the outcome (F18-2-AC-10).
type ComponentOutcome struct {
	// Outcome is the component's own outcome value (e.g. "established",
	// "verified", "evaluated", "validated", "permitted", "refused",
	// "not-required", "not-applicable").
	Outcome string
	// Detail is the explainable attribution for the component outcome.
	Detail string
}

// TrustDecision is the complete trust evaluation result. Overall is
// permitted only when every applicable component is accepted; each refused
// component names its reason. The decision is attributable in the audit
// stream without exposing any secret.
type TrustDecision struct {
	SubjectID            string
	Kind                 string
	Overall              string
	IdentityEstablished  ComponentOutcome
	CredentialVerified   ComponentOutcome
	AttestationEvaluated ComponentOutcome
	AuthorityEvaluated   ComponentOutcome
	DelegationValidated  ComponentOutcome
	// Reasons name every refused component, in component order.
	Reasons []string
}

// EvaluateTrust evaluates trust for a subject against the declared trust
// record (F18-2-D). Fail closed throughout: an unknown trust record or
// subject is refused (TRUST-02, SEC2-08), an expired or revoked trust
// record is refused (TRUST-03, TRUST-04), a required attestation that is
// missing, expired, revoked or mismatched is refused (TRUST-05, TRUST-06),
// and a governance refusal overrides otherwise-valid trust (TRUST-07).
// Missing trust data never produces a permitted decision (SEC2-08).
func (ts *TrustStore) EvaluateTrust(is *identity.IdentityStore, req TrustRequest) (TrustDecision, error) {
	const op = "trust-evaluate"
	if req.Now.IsZero() {
		return TrustDecision{}, store.ET1(op, ClassTrust, "Now", "trust evaluation requires a declared evaluation instant")
	}
	decision := TrustDecision{SubjectID: req.SubjectID, Kind: req.Kind, Overall: TrustRefused}
	// A refused decision is a valid evaluation outcome, not an exception:
	// the returned error is nil and the refusal lives in the decision's
	// components and reasons (attributable, explainable, no secret).
	refuse := func(reason string) (TrustDecision, error) {
		decision.Reasons = append(decision.Reasons, reason)
		ts.appendAuditLocked(TrustAuditEvent{At: req.Now.UTC(), Op: op, Outcome: auditOutcomeRefused,
			PrincipalID: req.SubjectID, RecordID: req.TrustID, Detail: reason})
		return decision, nil
	}

	// Identity: the subject must exist and be active in the identity store.
	subject, err := is.GetPrincipal(req.SubjectID)
	if err != nil || subject.Status != identity.StatusActive {
		decision.IdentityEstablished = ComponentOutcome{Outcome: "refused",
			Detail: "subject principal is unknown or not active"}
		return refuse("identity not established")
	}
	decision.IdentityEstablished = ComponentOutcome{Outcome: "established",
		Detail: "subject " + req.SubjectID + " is recorded and active"}

	// The trust record itself: unknown source, kind/subject mismatch,
	// revoked and expired trust all refuse.
	record, err := ts.GetTrust(req.TrustID)
	if err != nil {
		decision.AttestationEvaluated = ComponentOutcome{Outcome: "refused",
			Detail: "trust record unknown; missing trust data fails closed (TRUST-02, SEC2-08)"}
		return refuse("unknown trust source")
	}
	if record.Kind != req.Kind {
		return refuse("trust kind mismatch")
	}
	if record.SubjectID != req.SubjectID {
		return refuse("trust subject mismatch")
	}
	if record.Status != TrustStatusActive {
		decision.AttestationEvaluated = ComponentOutcome{Outcome: "refused", Detail: "trust record is not active"}
		return refuse("trust revoked (TRUST-04)")
	}
	if !record.ExpiresAt.After(req.Now) {
		decision.AttestationEvaluated = ComponentOutcome{Outcome: "refused", Detail: "trust record has expired"}
		return refuse("trust expired (TRUST-03)")
	}

	// Attestation: required or supplied, it must be valid for this
	// subject; otherwise the trust evaluation is refused.
	if record.RequiresAttestation || req.AttestationID != "" {
		if req.AttestationID == "" {
			decision.AttestationEvaluated = ComponentOutcome{Outcome: "refused",
				Detail: "trust requires a valid attestation and none was supplied (TRUST-06)"}
			return refuse("required attestation absent")
		}
		att, err := ts.GetAttestation(req.AttestationID)
		if err != nil || att.Status != TrustStatusActive || !att.ExpiresAt.After(req.Now) || att.AttestedID != req.SubjectID {
			decision.AttestationEvaluated = ComponentOutcome{Outcome: "refused",
				Detail: "supplied attestation is unknown, expired, revoked or does not attest this subject (TRUST-06)"}
			return refuse("attestation invalid")
		}
		decision.AttestationEvaluated = ComponentOutcome{Outcome: "evaluated",
			Detail: "attestation " + att.ID + " by " + att.AttestorID + " is valid for this subject"}
	} else {
		decision.AttestationEvaluated = ComponentOutcome{Outcome: "not-required",
			Detail: "trust record requires no attestation"}
	}

	// Credential verification arrives from the caller's verification of
	// the subject's credential.
	if req.CredentialVerified {
		decision.CredentialVerified = ComponentOutcome{Outcome: "verified", Detail: "caller-verified credential accepted"}
	} else {
		decision.CredentialVerified = ComponentOutcome{Outcome: "refused", Detail: "credential not verified"}
		return refuse("credential not verified")
	}

	// Authority is a governance decision and arrives from the caller
	// (TRUST-07: a governance refusal overrides valid trust).
	if req.GovernancePermitted {
		decision.AuthorityEvaluated = ComponentOutcome{Outcome: "permitted", Detail: req.GovernanceDetail}
	} else {
		decision.AuthorityEvaluated = ComponentOutcome{Outcome: "refused", Detail: req.GovernanceDetail}
		return refuse("governance refusal overrides trust (TRUST-07): " + req.GovernanceDetail)
	}

	// Delegation validation, where a delegation applies.
	if req.DelegationID == "" {
		decision.DelegationValidated = ComponentOutcome{Outcome: "not-applicable", Detail: "no delegation applies to this evaluation"}
	} else {
		d, err := ts.GetDelegation(req.DelegationID)
		if err != nil || d.Status != DelegationStatusActive || !d.ExpiresAt.After(req.Now) {
			decision.DelegationValidated = ComponentOutcome{Outcome: "refused",
				Detail: "declared delegation is unknown, revoked or expired"}
			return refuse("delegation not validated")
		}
		decision.DelegationValidated = ComponentOutcome{Outcome: "validated", Detail: "delegation " + d.ID + " is active and unexpired"}
	}

	decision.Overall = TrustPermitted
	ts.appendAuditLocked(TrustAuditEvent{At: req.Now.UTC(), Op: op, Outcome: auditOutcomeAccepted,
		PrincipalID: req.SubjectID, RecordID: req.TrustID, Detail: "trust permitted"})
	return decision, nil
}

// readRecord is the shared record reader: absence is a typed ET-2
// degradation; a malformed record is a typed ET-1 refusal.
func readRecord[T any](path, op, class, absentDetail string) (T, error) {
	var zero T
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return zero, store.ET2(op, absentDetail)
		}
		return zero, store.ET1(op, class, "Id", "record is not readable: "+err.Error())
	}
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		return zero, store.ET1(op, class, "Id", "record is malformed and is refused fail closed: "+err.Error())
	}
	return v, nil
}

func (ts *TrustStore) trustPath(id string) string { return filepath.Join(ts.trustDir(), id+".json") }
func (ts *TrustStore) attestationPath(id string) string {
	return filepath.Join(ts.attestationsDir(), id+".json")
}
func (ts *TrustStore) policyPath(id string) string {
	return filepath.Join(ts.policiesDir(), id+".json")
}
