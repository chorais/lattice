package service

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ATTR-01..03: disclosure-negative evidence. No credential material
// reaches any edge payload or any audit stream of record, whatever the
// admission outcome. ATTR-04 (CLI integration output) is dispositioned in
// cmd/lattice with the INT population.

// auditFile is one audit stream of record: identity, trust or service.
type auditFile struct {
	name string
	path string
}

// auditStreams returns the three audit streams of record for the fixture.
func auditStreams(f *testFixture) []auditFile {
	return []auditFile{
		{"identity", filepath.Join(f.identityDir, "audit", "audit.jsonl")},
		{"trust", filepath.Join(f.trustDir, "audit", "audit.jsonl")},
		{"service", filepath.Join(f.auditDir, "audit", "audit.jsonl")},
	}
}

// TestATTR01NoCredentialMaterialInRefusalPayloads — ATTR-01: every refusal
// class of the edge is one of the closed static envelopes and none carries
// credential material, an internal reason or any request-controlled value.
func TestATTR01NoCredentialMaterialInRefusalPayloads(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	mkUser(t, f, "user-attr01", []string{testScope})
	_, svcSecret := mkService(t, f, "svc-attr01", "user-attr01", []string{testScope})

	cases := []struct {
		name     string
		method   string
		headers  map[string]string
		wantCode int
		want     string
	}{
		{"missing credential", http.MethodGet, nil, http.StatusUnauthorized, uniform401},
		{"bad mode", http.MethodGet, map[string]string{
			"Lattice-Credential":     svcSecret,
			"Lattice-Execution-Mode": "root"}, http.StatusBadRequest, `{"status":"refused","disposition":"bad-request"}`},
		{"unknown delegation", http.MethodGet, map[string]string{
			"Lattice-Credential":     svcSecret,
			"Lattice-Execution-Mode": "on-behalf-of-user",
			"Lattice-Delegation-ID":  "del-absent"}, http.StatusForbidden, `{"status":"refused","disposition":"execution-refused"}`},
		{"unknown endpoint", http.MethodGet, map[string]string{
			"Lattice-Credential": svcSecret}, http.StatusNotFound, `{"status":"refused","disposition":"unknown-endpoint"}`},
	}
	for _, c := range cases {
		endpoint := f.endpoint
		if c.name == "unknown endpoint" {
			endpoint = strings.TrimSuffix(f.endpoint, PathAttribution) + "/v1/other"
		}
		code, body := doRequest(t, c.method, endpoint, c.headers, nil)
		if code != c.wantCode || string(body) != c.want {
			t.Fatalf("%s: status %d body %s want %d %s", c.name, code, body, c.wantCode, c.want)
		}
		if strings.Contains(string(body), svcSecret) {
			t.Fatalf("%s: refusal payload carries credential material", c.name)
		}
	}

	// Method refusal carries the closed envelope too.
	postCode, postBody := doRequest(t, http.MethodPost, f.endpoint, map[string]string{"Lattice-Credential": svcSecret}, nil)
	if postCode != http.StatusMethodNotAllowed ||
		string(postBody) != `{"status":"refused","disposition":"method-not-allowed"}` ||
		strings.Contains(string(postBody), svcSecret) {
		t.Fatalf("method refusal: status %d body %s", postCode, postBody)
	}
}

// TestATTR02NoSecretMaterialInServiceLogs — ATTR-02: the service
// attribution stream of record is restrictive (0600) and carries no secret
// material across accepted and refused admissions.
func TestATTR02NoSecretMaterialInServiceLogs(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	mkUser(t, f, "user-attr02", []string{testScope})
	_, svcSecret := mkService(t, f, "svc-attr02", "user-attr02", []string{testScope})
	mkDelegation(t, f, "del-attr02", "user-attr02", "svc-attr02", []string{testScope}, time.Hour)

	// Exercise accepted, refused and bad-request admissions.
	if code, _ := get(t, f.endpoint, map[string]string{"Lattice-Credential": svcSecret}); code != http.StatusOK {
		t.Fatalf("as-service admission refused: %d", code)
	}
	if code, _ := dexRequest(t, f, svcSecret, "del-attr02"); code != http.StatusOK {
		t.Fatalf("delegated admission refused: %d", code)
	}
	get(t, f.endpoint, nil)
	get(t, f.endpoint, map[string]string{"Lattice-Credential": svcSecret,
		"Lattice-Execution-Mode": "bogus"})

	path := filepath.Join(f.auditDir, "audit", "audit.jsonl")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat service audit stream: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("service audit stream permissions are not restrictive: %o", perm)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read service audit stream: %v", err)
	}
	if strings.Contains(string(raw), svcSecret) {
		t.Fatalf("service attribution stream carries credential material: %s", raw)
	}
	if !strings.Contains(string(raw), `"outcome":"accepted"`) || !strings.Contains(string(raw), `"outcome":"refused"`) {
		t.Fatalf("service attribution stream lacks both outcome classes: %s", raw)
	}
}

// TestATTR03NoSecretMaterialInReplayAndAuditRecords — ATTR-03: the
// identity and trust audit streams of record carry no secret material
// across the full boundary exercise.
func TestATTR03NoSecretMaterialInReplayAndAuditRecords(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	mkUser(t, f, "user-attr03", []string{testScope})
	_, svcSecret := mkService(t, f, "svc-attr03", "user-attr03", []string{testScope})
	mkDelegation(t, f, "del-attr03", "user-attr03", "svc-attr03", []string{testScope}, time.Hour)

	get(t, f.endpoint, map[string]string{"Lattice-Credential": svcSecret})
	dexRequest(t, f, svcSecret, "del-attr03")
	dexRequest(t, f, svcSecret, "del-absent")
	get(t, f.endpoint, map[string]string{"Lattice-Credential": "not-a-real-secret"})

	for _, s := range auditStreams(f) {
		raw, err := os.ReadFile(s.path)
		if err != nil {
			t.Fatalf("read %s audit stream: %v", s.name, err)
		}
		if strings.Contains(string(raw), svcSecret) || strings.Contains(string(raw), "not-a-real-secret") {
			t.Fatalf("%s audit stream carries credential material: %s", s.name, raw)
		}
	}
}
