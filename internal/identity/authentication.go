package identity

import (
	"time"

	"github.com/chorais/lattice/internal/store"
)

// Execution modes (F18-1-D): F18-1 establishes the representation of the
// two accepted execution modes. Execute-as-service is the only mode
// implemented by F18-1; execute-on-behalf-of-user (delegated as-user
// execution) is F18-2 scope and is refused fail closed — no partially
// governed impersonation pathway exists.
type ExecutionMode string

const (
	// ModeAsService executes under the credential's own principal.
	ModeAsService ExecutionMode = "as-service"
	// ModeOnBehalfOfUser requests execution under a validated, scoped user
	// delegation. F18-1 refuses this mode everywhere: delegation semantics
	// are implemented by F18-2 and are not partially previewable.
	ModeOnBehalfOfUser ExecutionMode = "on-behalf-of-user"
)

// AuthContext is what successful authentication yields (F18-1-E). It
// carries identity and credential attribution only — it deliberately
// carries NO authority. Authority is a separate governance decision
// evaluated over persisted governance records (WS-B-3 M-B3-3): Identity =
// Declared. Attribution = Recorded. Authority = Governance Evaluated.
// A caller that treats authentication as authority has no field to read
// (GOV-01).
type AuthContext struct {
	// PrincipalID is the authenticated principal.
	PrincipalID string
	// Kind is the principal kind (KindUser or KindService).
	Kind string
	// CredentialID is the credential that authenticated the principal.
	CredentialID string
	// Scopes are the credential's declared scopes. Scopes constrain what
	// the caller may ask governance for; they never grant it.
	Scopes []string
	// Mode is the declared execution mode.
	Mode ExecutionMode
}

// EffectiveScopes intersects the credential's declared scopes with the
// authority granted by governance evaluation (KEY-06, SEC-16 posture): a
// credential scope that governance has not granted is excluded, and a
// credential can never exceed its principal's effective authority. The
// result preserves the credential's scope order.
func EffectiveScopes(credentialScopes, grantedScopes []string) []string {
	granted := map[string]bool{}
	for _, g := range grantedScopes {
		granted[g] = true
	}
	var out []string
	for _, c := range credentialScopes {
		if granted[c] {
			out = append(out, c)
		}
	}
	return out
}

// Authenticate verifies a presented credential secret and, only on full
// acceptance, returns the identity-bearing AuthContext. The boundary is
// fail closed in every direction (F18-1-E):
//
//   - unknown, malformed or wrong-prefix secrets are refused;
//   - expired, revoked, already-invalid credentials are refused;
//   - unknown, suspended or deactivated principals are refused;
//   - ModeOnBehalfOfUser is refused — delegated as-user execution is
//     F18-2 scope and a service credential can never act as an arbitrary
//     user (SA-04, SEC-07);
//   - an undeclared execution mode is refused.
//
// Every refusal carries the same uniform, typed detail: the failure
// surface discloses no oracle about which credential or principal state
// caused the refusal (SEC-04/SEC-14 posture). The precise internal reason
// is attributed in the audit stream instead.
func (s *IdentityStore) Authenticate(secret string, mode ExecutionMode, now time.Time) (AuthContext, error) {
	refuse := func() (AuthContext, error) {
		return AuthContext{}, store.ET1("authenticate", ClassCredentialVerifier, "",
			"authentication refused: the presented credential or principal is not accepted")
	}
	if secret == "" {
		return refuse()
	}
	if mode != ModeAsService && mode != ModeOnBehalfOfUser {
		return refuse()
	}
	c, err := s.FindCredentialByDigest(SecretDigest(secret))
	if err != nil {
		return refuse()
	}
	if mode == ModeOnBehalfOfUser {
		// Delegated as-user execution has no F18-1 implementation: no
		// partially governed impersonation pathway is authorised. A
		// service credential must never permit arbitrary user
		// impersonation (F18-1-C binding limitation; SA-04).
		s.appendAudit(AuditEvent{At: now.UTC(), Op: "authenticate", Outcome: auditOutcomeRefused,
			PrincipalID: c.PrincipalID, CredentialID: c.ID,
			Detail: "delegated as-user execution is not implemented (F18-2 scope); service credentials cannot impersonate arbitrary users"})
		return refuse()
	}
	if now.After(c.ExpiresAt) || now.Equal(c.ExpiresAt) {
		s.appendAudit(AuditEvent{At: now.UTC(), Op: "authenticate", Outcome: auditOutcomeRefused,
			PrincipalID: c.PrincipalID, CredentialID: c.ID, Detail: "credential expired"})
		return refuse()
	}
	if c.Status != CredentialStatusActive {
		s.appendAudit(AuditEvent{At: now.UTC(), Op: "authenticate", Outcome: auditOutcomeRefused,
			PrincipalID: c.PrincipalID, CredentialID: c.ID, Detail: "credential not active"})
		return refuse()
	}
	p, err := s.GetPrincipal(c.PrincipalID)
	if err != nil {
		return refuse()
	}
	if p.Status != StatusActive {
		s.appendAudit(AuditEvent{At: now.UTC(), Op: "authenticate", Outcome: auditOutcomeRefused,
			PrincipalID: c.PrincipalID, CredentialID: c.ID,
			Detail: "principal not active: " + p.Status})
		return refuse()
	}
	s.RecordCredentialUse(c, now.UTC())
	return AuthContext{
		PrincipalID:  p.ID,
		Kind:         p.Kind,
		CredentialID: c.ID,
		Scopes:       append([]string(nil), c.Scopes...),
		Mode:         mode,
	}, nil
}
