// Package service implements the P5-R secure service foundation (F18-3):
// an authenticated, governance-gated HTTP service boundary through which
// principals access Lattice capabilities. The boundary consumes — and
// never extends — the accepted identity (F18-1), delegation/trust (F18-2)
// and governance (WS-B-3) contracts. The governing principle is
// unchanged: Identity = Declared. Attribution = Recorded. Authority =
// Governance Evaluated. A network boundary changes nothing about
// authority semantics.
//
// Transport/listener posture of record (F18-3.0 determination, AC-03,
// AC-14, R-1): the foundation speaks the declared loopback-only http
// posture on both sides. There is no implicit default binding (ADM-01,
// ADM-06) and no non-loopback listener: external exposure requires
// transport security that is reserved to a successor release and is not
// improvised here (no new dependency, no TLS improvised). This posture is
// the R-CLI1-4 reassessment evidence of record: external exposure is
// unreachable by construction until a successor release declares it.
package service

import (
	"errors"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/trustfabric"
)

// Environment is the explicit, declared environment of the service
// foundation. There is no default environment: admission fails closed
// without one.
type Environment string

const (
	// EnvTest declares the test environment. Profile integration is
	// permitted only here.
	EnvTest Environment = "test"
	// EnvProduction declares the production environment.
	EnvProduction Environment = "production"
)

// ClassAdmission is the refusal rule of the admission surface.
const ClassAdmission = "service-admission"

// PathAttribution is the single endpoint of the closed endpoint set.
const PathAttribution = "/v1/attribution"

// Closed request-header contract. Any header outside this set is ignored;
// the credential header is the only credential channel (SEC3-07).
const (
	headerCredential    = "Lattice-Credential"
	headerExecutionMode = "Lattice-Execution-Mode"
	headerDelegationID  = "Lattice-Delegation-ID"
)

// Wire values of the execution-mode header (the F18-2-C distinction).
const (
	modeWireAsService      = "as-service"
	modeWireOnBehalfOfUser = "on-behalf-of-user"
)

// Closed refusal dispositions of the edge envelope.
const (
	dispUnauthenticated  = "unauthenticated"
	dispBadRequest       = "bad-request"
	dispExecutionRefused = "execution-refused"
	dispUnknownEndpoint  = "unknown-endpoint"
	dispMethodNotAllowed = "method-not-allowed"
)

// Config is the explicit admission configuration. Every field that
// admission requires must be declared: there is no implicit default
// binding, no default environment and no privileged fallback.
type Config struct {
	// Environment is the explicit environment declaration.
	Environment Environment
	// BindAddress is the declared listener address. It must be
	// loopback-only (AC-03, R-1 posture).
	BindAddress string
	// IdentityStore is the F18-1 identity boundary of record.
	IdentityStore *identity.IdentityStore
	// TrustStore is the F18-2 trust-fabric boundary of record.
	TrustStore *trustfabric.TrustStore
	// GovernanceGrants evaluates the WS-B-3 governance grants of a
	// principal per request. Authentication never grants authority: the
	// grants arrive from this caller-supplied governance evaluation, never
	// from the credential or the admission itself (AC-10, AC-11). A nil
	// provider is admissible but refuses every execution — there is no
	// privileged fallback (SEC3-06).
	GovernanceGrants func(principalID string) []string
	// AuditRoot is the root of the service attribution stream of record.
	// It must not coincide with or nest within the identity or trust
	// record roots.
	AuditRoot string
	// ProfileIntegration declares the CLI/CI-2 test-mode integration
	// posture. It is a test-only declaration and is refused in the
	// production environment (SEC3-02).
	ProfileIntegration bool
}

// Service is the P5-R service foundation. It implements http.Handler; the
// ServeHTTP pipeline is the admission boundary of record.
type Service struct {
	cfg Config
	// audit is the service attribution stream (append-only, secret-free
	// by construction).
	audit *auditLog
	// dispatch counts capability dispatches. A dispatch is counted only
	// after identity evaluation has accepted the presented credential
	// (ADM-05): unauthenticated requests never advance it.
	dispatch atomic.Uint64
}

// New constructs the service foundation. Every undeclared or out-of-
// posture surface is refused with a typed failure naming the surface
// (ADM-01, ADM-06, AC-02). There is no zero-value service: an
// unconfigured Config fails closed.
func New(cfg Config) (*Service, error) {
	// ADM-01/ADM-06 (R-1 posture): the listener surface must be declared.
	if strings.TrimSpace(cfg.BindAddress) == "" {
		return nil, store.ET1("service-admission", ClassAdmission, "BindAddress",
			"the service listener is undeclared: there is no implicit default binding and admission fails closed naming the undeclared listener surface (ADM-01, ADM-06, R-1 posture)")
	}
	if _, ok := loopbackHost(cfg.BindAddress); !ok {
		return nil, store.ET1("service-admission", ClassAdmission, "BindAddress",
			"the declared bind address is not loopback-only: external exposure requires transport security reserved to a successor release, so admission refuses the non-loopback listener (AC-03, R-1 posture)")
	}
	switch cfg.Environment {
	case EnvTest, EnvProduction:
	default:
		return nil, store.ET1("service-admission", ClassAdmission, "Environment",
			"the service environment is undeclared: admission requires an explicit test or production environment (AC-02)")
	}
	if cfg.IdentityStore == nil {
		return nil, store.ET1("service-admission", ClassAdmission, "IdentityStore",
			"the identity store is undeclared: the F18-1 authentication boundary of record is required (AC-05)")
	}
	if cfg.TrustStore == nil {
		return nil, store.ET1("service-admission", ClassAdmission, "TrustStore",
			"the trust store is undeclared: the F18-2 execution-resolution boundary of record is required (AC-07)")
	}
	if strings.TrimSpace(cfg.AuditRoot) == "" {
		return nil, store.ET1("service-admission", ClassAdmission, "AuditRoot",
			"the audit root is undeclared: the attribution stream of record cannot be established (AC-12)")
	}
	if coLocated(cfg.AuditRoot, cfg.IdentityStore.Root()) || coLocated(cfg.IdentityStore.Root(), cfg.AuditRoot) {
		return nil, store.ET1("service-admission", ClassAdmission, "AuditRoot",
			"the audit root coincides with or nests within the identity record root; record domains remain separated (F18-2 storage-separation posture)")
	}
	if coLocated(cfg.AuditRoot, cfg.TrustStore.Root()) || coLocated(cfg.TrustStore.Root(), cfg.AuditRoot) {
		return nil, store.ET1("service-admission", ClassAdmission, "AuditRoot",
			"the audit root coincides with or nests within the trust record root; record domains remain separated (F18-2 storage-separation posture)")
	}
	if cfg.ProfileIntegration && cfg.Environment != EnvTest {
		return nil, store.ET1("service-admission", ClassAdmission, "ProfileIntegration",
			"profile integration is a test-only posture and is refused in the production environment (SEC3-02)")
	}
	audit, err := openAudit(cfg.AuditRoot)
	if err != nil {
		return nil, err
	}
	return &Service{cfg: cfg, audit: audit}, nil
}

// BindAddress returns the declared listener address of the service.
func (s *Service) BindAddress() string { return s.cfg.BindAddress }

// AuditPath returns the path of the service attribution stream of record.
func (s *Service) AuditPath() string { return s.audit.path }

// DispatchCount returns the number of capability dispatches performed. A
// dispatch is counted only after identity evaluation accepted the
// presented credential (ADM-05).
func (s *Service) DispatchCount() uint64 { return s.dispatch.Load() }

// Handler returns the admission boundary as an http.Handler.
func (s *Service) Handler() http.Handler { return s }

// grants evaluates the governance grants of a principal. A nil provider
// refuses everything: authentication and admission can never establish
// authority by themselves (WS-B-3, SEC3-06).
func (s *Service) grants(principalID string) []string {
	if s.cfg.GovernanceGrants == nil {
		return nil
	}
	return s.cfg.GovernanceGrants(principalID)
}

// ServeHTTP is the admission pipeline of record:
//
//  1. identity evaluation precedes every capability dispatch (ADM-05);
//     every unauthenticated request receives the one uniform, typed,
//     non-secret-bearing 401 envelope (ADM-03, ADM-04, SEC2-07 posture);
//  2. the request shape is validated against the closed header contract;
//  3. the closed endpoint set is enforced;
//  4. execution is resolved per request through the accepted F18-2
//     contracts with per-request governance grants — revocation is
//     inherently effective for subsequent requests because nothing is
//     cached (AC-09);
//  5. admitted execution is attributed in full and audited without
//     secrets (AC-12, AC-13).
func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	now := time.Now().UTC()

	secret := r.Header.Get(headerCredential)
	if secret == "" {
		s.audit.append(ServiceAuditEvent{At: now, Op: opAdmission, Outcome: outcomeRefused,
			Detail: detailNoCredential})
		writeRefusal(w, http.StatusUnauthorized, dispUnauthenticated)
		return
	}

	mode := strings.TrimSpace(r.Header.Get(headerExecutionMode))
	delegationID := strings.TrimSpace(r.Header.Get(headerDelegationID))
	executionMode := identity.ModeAsService
	switch mode {
	case "", modeWireAsService:
	case modeWireOnBehalfOfUser:
		executionMode = identity.ModeOnBehalfOfUser
		if delegationID == "" {
			s.audit.append(ServiceAuditEvent{At: now, Op: opAdmission, Outcome: outcomeRefused,
				Detail: detailDelegationUndeclared})
			writeRefusal(w, http.StatusBadRequest, dispBadRequest)
			return
		}
	default:
		s.audit.append(ServiceAuditEvent{At: now, Op: opAdmission, Outcome: outcomeRefused,
			Detail: detailModeUndeclared})
		writeRefusal(w, http.StatusBadRequest, dispBadRequest)
		return
	}

	// SEC3-07: the credential header is the only credential channel. A
	// request carrying material on any other channel is refused as a bad
	// request and the material is never echoed back.
	if r.URL.RawQuery != "" {
		s.audit.append(ServiceAuditEvent{At: now, Op: opAdmission, Outcome: outcomeRefused,
			Detail: detailQueryRefused})
		writeRefusal(w, http.StatusBadRequest, dispBadRequest)
		return
	}
	if r.ContentLength > 0 {
		s.audit.append(ServiceAuditEvent{At: now, Op: opAdmission, Outcome: outcomeRefused,
			Detail: detailBodyRefused})
		writeRefusal(w, http.StatusBadRequest, dispBadRequest)
		return
	}

	// Closed endpoint set (SEC3-05): traversal, encoded variants and
	// unknown endpoints all fail closed as unknown-endpoint after identity
	// evaluation.
	if r.URL.Path != PathAttribution {
		s.audit.append(ServiceAuditEvent{At: now, Op: opAdmission, Outcome: outcomeRefused,
			Detail: detailEndpointUnknown})
		writeRefusal(w, http.StatusNotFound, dispUnknownEndpoint)
		return
	}
	if r.Method != http.MethodGet {
		s.audit.append(ServiceAuditEvent{At: now, Op: opAdmission, Outcome: outcomeRefused,
			Detail: detailMethodRefused})
		writeRefusal(w, http.StatusMethodNotAllowed, dispMethodNotAllowed)
		return
	}

	attr, outcome := s.resolve(secret, executionMode, delegationID, now)
	switch outcome {
	case resolveUnauthenticated:
		// F18-1 authentication-stage refusals project as the one uniform
		// unauthenticated envelope (ADM-04, SVC-02..06).
		writeRefusal(w, http.StatusUnauthorized, dispUnauthenticated)
		return
	case resolveExecutionRefused:
		// Trust-stage execution refusals fold into the one uniform
		// execution-refused envelope (ADM-04, DEX/SEC3 negative paths).
		writeRefusal(w, http.StatusForbidden, dispExecutionRefused)
		return
	}
	s.dispatch.Add(1)
	s.audit.append(acceptedEvent(now, attr))
	writeAttribution(w, attr)
}

// Resolution outcome classes at the edge: authentication-stage refusals
// project as the uniform 401 envelope; trust-stage execution refusals
// project as the uniform 403 envelope (ADM-04).
type resolveOutcome int

const (
	resolveAdmitted resolveOutcome = iota
	resolveUnauthenticated
	resolveExecutionRefused
)

// resolve resolves execution per request through the accepted F18-1/F18-2
// contracts (AC-07, AC-10). Authentication-stage failures fold into one
// uniform 401 envelope; trust-stage execution failures fold into one
// uniform 403 envelope; the precise internal reason is attributed in the
// audit streams of record (identity, trust and service) and never at the
// edge (ADM-04). Resolution is per request — nothing is cached — so
// credential, delegation and trust revocation are effective for
// subsequent requests (AC-09).
func (s *Service) resolve(secret string, mode identity.ExecutionMode, delegationID string, now time.Time) (trustfabric.ExecutionAttribution, resolveOutcome) {
	is := s.cfg.IdentityStore
	ts := s.cfg.TrustStore
	if mode == identity.ModeAsService {
		if _, err := is.Authenticate(secret, identity.ModeAsService, now); err != nil {
			// The F18-1 refusal is already uniform and typed, and its
			// precise reason is already attributed in the identity audit
			// stream; the edge folds every cause into one envelope.
			s.audit.append(refusedEvent(now, detailAuthRefused))
			return trustfabric.ExecutionAttribution{}, resolveUnauthenticated
		}
		// The credential owner is needed to query governance grants
		// (WS-B-3): grants follow the principal, never the credential.
		c, err := is.FindCredentialByDigest(identity.SecretDigest(secret))
		if err != nil {
			s.audit.append(refusedEvent(now, detailAuthRefused))
			return trustfabric.ExecutionAttribution{}, resolveUnauthenticated
		}
		attr, err := ts.ResolveServiceExecution(is, trustfabric.ServiceExecutionRequest{
			Secret:        secret,
			GrantedScopes: s.grants(c.PrincipalID),
			Now:           now,
		})
		if err != nil {
			s.audit.append(refusedEvent(now, refusalDetail(err)))
			return trustfabric.ExecutionAttribution{}, resolveExecutionRefused
		}
		return attr, resolveAdmitted
	}
	// Delegated execution: the calling credential is first authenticated
	// through the F18-1 boundary unchanged (as-service verification of the
	// credential itself), so an invalid, expired, revoked or suspended
	// caller is refused at the authentication stage (SVC-02..06 at the
	// delegated mode too). Then the chain-root delegator must be known
	// before governance grants can be evaluated — grants follow the
	// delegator, and a service key alone can never act as a user (AC-08).
	if _, err := is.Authenticate(secret, identity.ModeAsService, now); err != nil {
		s.audit.append(refusedEvent(now, detailAuthRefused))
		return trustfabric.ExecutionAttribution{}, resolveUnauthenticated
	}
	chain, err := trustfabric.EvaluateDelegationChain(ts, is, delegationID, now)
	if err != nil {
		s.audit.append(refusedEvent(now, refusalDetail(err)))
		return trustfabric.ExecutionAttribution{}, resolveExecutionRefused
	}
	attr, err := ts.ResolveDelegatedExecution(is, trustfabric.DelegatedExecutionRequest{
		Secret:                 secret,
		DelegationID:           delegationID,
		DelegatorGrantedScopes: s.grants(chain.RootDelegatorID),
		Now:                    now,
	})
	if err != nil {
		s.audit.append(refusedEvent(now, refusalDetail(err)))
		return trustfabric.ExecutionAttribution{}, resolveExecutionRefused
	}
	return attr, resolveAdmitted
}

// refusalDetail attributes a typed refusal in the service audit stream.
// Only the static detail of an accepted typed refusal is recorded — it is
// emitted by the closed refusal sets of the identity, trust and store
// layers, never derived from request content, so it carries no secret
// material and no request-controlled value (ATTR-03).
func refusalDetail(err error) string {
	var se *store.Error
	if errors.As(err, &se) && se.Detail != "" {
		return se.Detail
	}
	return detailExecRefused
}

// loopbackHost reports whether the address binds a loopback interface
// only, and returns the host part. The closed accepted set is exactly
// 127.0.0.1, localhost and ::1; a missing host part (":port") binds every
// interface and is refused.
func loopbackHost(addr string) (string, bool) {
	addr = strings.TrimSpace(addr)
	host := addr
	if h, _, err := net.SplitHostPort(addr); err == nil {
		host = h
	}
	switch host {
	case "127.0.0.1", "localhost", "::1":
		return host, true
	}
	return host, false
}

// coLocated reports whether either path coincides with or nests within
// the other (the record-domain separation posture, projected to the
// service audit root).
func coLocated(a, b string) bool {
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
