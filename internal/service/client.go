package service

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/chorais/lattice/internal/store"
)

// ClassClient is the refusal rule of the client surface.
const ClassClient = "service-client"

// Client wire-mode values. The empty mode means execute-as-service: the
// boundary's declared default.
const (
	ModeAsService      = modeWireAsService
	ModeOnBehalfOfUser = modeWireOnBehalfOfUser
)

// maxResponseBytes bounds every client response read (CI-SEC posture:
// no unbounded read on the integration path).
const maxResponseBytes = 1 << 16

// ClientConfig declares the client of record. The endpoint posture
// mirrors the boundary (AC-03, AC-14, R-1): an explicit, absolute http
// URL whose host is loopback-only. https and non-loopback hosts are
// refused: external exposure requires transport security that is reserved
// to a successor release and is not improvised here.
type ClientConfig struct {
	// Endpoint is the full attribution endpoint URL, e.g.
	// http://127.0.0.1:PORT/v1/attribution. Required and explicit.
	Endpoint string
	// Timeout is the declared request timeout. Required and explicit.
	Timeout time.Duration
}

// Client is the authenticated CLI-to-service client of record (TS-15).
type Client struct {
	endpoint *url.URL
	hc       *http.Client
}

// NewClient constructs the client. Every undeclared surface fails closed
// with a typed refusal naming the surface; no network I/O occurs.
func NewClient(cfg ClientConfig) (*Client, error) {
	raw := strings.TrimSpace(cfg.Endpoint)
	if raw == "" {
		return nil, store.ET1("service-client", ClassClient, "Endpoint",
			"the service endpoint is undeclared: the client fails closed naming the undeclared endpoint surface (ADM-01 posture)")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, store.ET1("service-client", ClassClient, "Endpoint",
			"the service endpoint is malformed: an absolute http URL naming the attribution endpoint is required")
	}
	if u.Scheme != "http" {
		return nil, store.ET1("service-client", ClassClient, "Endpoint",
			"the client speaks the declared loopback http posture only: transport security for external exposure is reserved to a successor release and is not improvised here (AC-03, AC-14)")
	}
	if _, ok := loopbackHost(u.Host); !ok {
		return nil, store.ET1("service-client", ClassClient, "Endpoint",
			"the service endpoint host is not loopback-only: the client refuses to reach a non-loopback service (AC-03, R-1 posture)")
	}
	if cfg.Timeout <= 0 {
		return nil, store.ET1("service-client", ClassClient, "Timeout",
			"the client timeout is undeclared: declare an explicit bound")
	}
	return &Client{endpoint: u, hc: &http.Client{Timeout: cfg.Timeout}}, nil
}

// CallOptions declare one authenticated call.
type CallOptions struct {
	// Secret is the presented credential secret. Required: the client
	// fails closed before any network I/O without one.
	Secret string
	// Mode is the execution mode. Empty means execute-as-service.
	Mode string
	// DelegationID is the leaf delegation identity for
	// execute-on-behalf-of-user calls.
	DelegationID string
}

// Attribution is the decoded success envelope of the boundary.
type Attribution struct {
	Status                        string    `json:"status"`
	ExecutionMode                 string    `json:"execution_mode"`
	CallingPrincipalID            string    `json:"calling_principal_id"`
	CallingPrincipalKind          string    `json:"calling_principal_kind"`
	CredentialID                  string    `json:"credential_id"`
	CredentialOwnerID             string    `json:"credential_owner_id"`
	ActingPrincipalID             string    `json:"acting_principal_id"`
	DelegatingPrincipalID         string    `json:"delegating_principal_id"`
	DelegationID                  string    `json:"delegation_id"`
	EffectiveScopes               []string  `json:"effective_scopes"`
	EffectiveResourceRestrictions []string  `json:"effective_resource_restrictions"`
	GovernanceGrantsUsed          []string  `json:"governance_grants_used"`
	EffectiveExpiry               time.Time `json:"effective_expiry"`
}

// Refusal is the decoded refusal envelope of the boundary. Refusal bodies
// are closed and never carry the presented credential material (ATTR-01).
type Refusal struct {
	HTTPStatus  int
	Status      string
	Disposition string
}

// Call performs one authenticated call to the boundary. A successful call
// returns the attribution; a refusal returns the decoded refusal; a
// transport or protocol failure returns an error. Errors carry the
// endpoint URL only — the presented secret is never part of any error
// (ATTR-04).
func (c *Client) Call(opts CallOptions) (*Attribution, *Refusal, error) {
	if strings.TrimSpace(opts.Secret) == "" {
		return nil, nil, store.ET1("service-client", ClassClient, "Secret",
			"the credential secret is undeclared: the client fails closed before any network I/O")
	}
	switch opts.Mode {
	case "", ModeAsService, ModeOnBehalfOfUser:
	default:
		return nil, nil, store.ET1("service-client", ClassClient, "Mode",
			"the execution mode is undeclared on the client contract: only as-service and on-behalf-of-user exist")
	}
	req, err := http.NewRequest(http.MethodGet, c.endpoint.String(), nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set(headerCredential, opts.Secret)
	if opts.Mode != "" {
		req.Header.Set(headerExecutionMode, opts.Mode)
	}
	if opts.DelegationID != "" {
		req.Header.Set(headerDelegationID, opts.DelegationID)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode == http.StatusOK {
		var a Attribution
		if err := json.Unmarshal(body, &a); err != nil {
			return nil, nil, store.ET1("service-client", ClassClient, "Response",
				"the attribution response is malformed and cannot be decoded")
		}
		return &a, nil, nil
	}
	var rf refusalBody
	if err := json.Unmarshal(body, &rf); err != nil {
		rf = refusalBody{}
	}
	return nil, &Refusal{HTTPStatus: resp.StatusCode, Status: rf.Status, Disposition: rf.Disposition}, nil
}
