package mesh

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/chorais/lattice/internal/distregistry"
	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/store"
)

// The mesh client mirrors the accepted F18-3 client posture: an explicit
// absolute http URL on loopback only, a declared positive timeout, bounded
// response reads and closed envelopes. Client errors carry the URL only —
// never headers, credential secrets or response bodies.

// ClientConfig declares a mesh client.
type ClientConfig struct {
	// Endpoint is the peer node's loopback endpoint as an absolute
	// http:// URL. Non-loopback and https endpoints are refused.
	Endpoint string
	// Timeout must be declared and positive.
	Timeout time.Duration
}

// Client is a bounded loopback-only client for one peer node endpoint.
type Client struct {
	endpoint *url.URL
	hc       *http.Client
}

// Refusal is the closed refusal envelope as returned by a peer node.
type Refusal struct {
	Status      string   `json:"status"`
	Disposition string   `json:"disposition"`
	Detail      string   `json:"detail,omitempty"`
	Reasons     []string `json:"reasons,omitempty"`
}

// NewClient constructs a mesh client. Construction fails closed on any
// non-http scheme, non-loopback host or undeclared timeout.
func NewClient(cfg ClientConfig) (*Client, error) {
	const op = "mesh-client-new"
	u, err := url.Parse(cfg.Endpoint)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, store.ET1(op, "F18-4-CLIENT-ENDPOINT", "Endpoint",
			"the mesh endpoint must be an absolute URL")
	}
	if u.Scheme != "http" {
		return nil, store.ET1(op, "F18-4-CLIENT-ENDPOINT", "Endpoint",
			"the mesh endpoint scheme must be http: mesh transport is loopback-only and unencrypted within the isolated local test infrastructure")
	}
	if _, ok := loopbackHost(u.Host); !ok {
		return nil, store.ET1(op, "F18-4-CLIENT-ENDPOINT", "Endpoint",
			"the mesh endpoint host is not loopback-only: mesh clients refuse external endpoints (MESH-10)")
	}
	if cfg.Timeout <= 0 {
		return nil, store.ET1(op, "F18-4-CLIENT-TIMEOUT", "Timeout",
			"the mesh client timeout must be declared and positive")
	}
	return &Client{endpoint: u, hc: &http.Client{Timeout: cfg.Timeout}}, nil
}

// Push performs one bounded synchronisation exchange against the peer node.
// The peer credential secret is the peer registration principal's credential
// in the RECEIVING node's identity domain. mode may be empty (as-service) or
// the declared on-behalf-of-user mode with a delegation identifier.
func (c *Client) Push(secret, mode, delegationID string, records []distregistry.Record) ([]ExchangeOutcome, *Refusal, error) {
	body, err := json.Marshal(exchangeRequest{Records: records})
	if err != nil {
		return nil, nil, store.ET1("mesh-client-push", "F18-4-CLIENT-SCHEMA", "Records",
			"the exchange request is not serialisable: "+err.Error())
	}
	respBody, ref, err := c.call(http.MethodPost, meshExchangePath, secret, mode, delegationID, body)
	if err != nil || ref != nil {
		return nil, ref, err
	}
	var out exchangeResponse
	if err := strictDecode(respBody, &out); err != nil {
		return nil, nil, store.ET1("mesh-client-push", "F18-4-CLIENT-SCHEMA", "Response",
			"the exchange response does not conform to the closed exchange schema")
	}
	return out.Outcomes, nil, nil
}

// Fetch performs a bounded discovery request against the peer node and
// returns the peer's locally admitted, currently valid records. Discovery
// returns information only; it never confers authority on this node
// (REG4-09).
func (c *Client) Fetch(secret, mode, delegationID, recordType, subjectID string) ([]distregistry.Record, *Refusal, error) {
	q := url.Values{}
	q.Set("type", recordType)
	if subjectID != "" {
		q.Set("subject", subjectID)
	}
	path := meshRecordsPath + "?" + q.Encode()
	respBody, ref, err := c.call(http.MethodGet, path, secret, mode, delegationID, nil)
	if err != nil || ref != nil {
		return nil, ref, err
	}
	var out recordsResponse
	if err := strictDecode(respBody, &out); err != nil {
		return nil, nil, store.ET1("mesh-client-fetch", "F18-4-CLIENT-SCHEMA", "Response",
			"the discovery response does not conform to the closed records schema")
	}
	return out.Records, nil, nil
}

// call performs one bounded request. Errors carry the URL only.
func (c *Client) call(method, pathWithQuery, secret, mode, delegationID string, body []byte) ([]byte, *Refusal, error) {
	u := *c.endpoint
	u.Path, u.RawQuery = splitPathQuery(pathWithQuery)
	req, err := http.NewRequest(method, u.String(), bytes.NewReader(body))
	if err != nil {
		return nil, nil, store.ET1("mesh-client-call", "F18-4-CLIENT-REQUEST", "Request",
			"the mesh request is not constructable against "+u.String())
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(headerSecret, secret)
	if mode != "" && mode != string(identity.ModeAsService) {
		req.Header.Set(headerMode, mode)
		if delegationID != "" {
			req.Header.Set(headerDelegation, delegationID)
		}
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, nil, store.ET1("mesh-client-call", "F18-4-CLIENT-TRANSPORT", "Endpoint",
			"the mesh request to "+u.String()+" did not complete")
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxMeshBody))
	if err != nil {
		return nil, nil, store.ET1("mesh-client-call", "F18-4-CLIENT-TRANSPORT", "Endpoint",
			"the mesh response from "+u.String()+" is not readable")
	}
	if resp.StatusCode == http.StatusOK {
		return respBody, nil, nil
	}
	var ref Refusal
	if err := strictDecode(respBody, &ref); err != nil {
		return nil, nil, store.ET1("mesh-client-call", "F18-4-CLIENT-SCHEMA", "Response",
			fmt.Sprintf("the refusal from %s does not conform to the closed refusal envelope (status %d)", u.String(), resp.StatusCode))
	}
	return nil, &ref, nil
}

// splitPathQuery splits "path?query" without re-parsing errors.
func splitPathQuery(pq string) (path, query string) {
	if i := strings.IndexByte(pq, '?'); i >= 0 {
		return pq[:i], pq[i+1:]
	}
	return pq, ""
}

// strictDecode decodes a closed-schema response body.
func strictDecode(raw []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}
