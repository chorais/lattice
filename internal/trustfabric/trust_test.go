package trustfabric

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/identity"
)

// TRUST population: trust evaluation, attestation and revocation over the
// Trust Fabric foundation (F18-2-D).

// trustFixture builds the shared fixture: an issuer, a trusted service, a
// plain trust record, an attestation-required policy and a valid
// attestation from the issuer.
type trustFixture struct {
	is    *identity.IdentityStore
	ts    *TrustStore
	trust TrustRecord
}

func newTrustFixture(t *testing.T) *trustFixture {
	is, ts := newStores(t)
	mkUser(t, is, "u-issuer")
	mkService(t, is, "svc-trusted", "u-issuer")

	trust := mkTrust(t, ts, is, TrustOptions{ID: "tr-1",
		Kind: TrustKindService, SubjectID: "svc-trusted", IssuerID: "u-issuer"})
	att := mkAttestation(t, ts, is, AttestationOptions{ID: "att-1",
		AttestedID: "svc-trusted", AttestorID: "u-issuer", Statement: "svc-trusted is a governed F18-2 test service"})
	_ = att
	mkPolicy(t, ts, TrustPolicyOptions{ID: "pol-attest", RequiresAttestation: true})

	return &trustFixture{is: is, ts: ts, trust: trust}
}

func mkTrust(t *testing.T, ts *TrustStore, is *identity.IdentityStore, opts TrustOptions) TrustRecord {
	t.Helper()
	if opts.IssuedBy == "" {
		opts.IssuedBy = "issuer-of-record"
	}
	if opts.IssuedAt.IsZero() {
		opts.IssuedAt = matrixNow
	}
	if opts.ExpiresAt.IsZero() {
		opts.ExpiresAt = matrixNow.Add(2 * time.Hour)
	}
	rec, err := ts.EstablishTrust(is, opts)
	if err != nil {
		t.Fatalf("establish trust %s: %v", opts.ID, err)
	}
	return rec
}

func mkAttestation(t *testing.T, ts *TrustStore, is *identity.IdentityStore, opts AttestationOptions) AttestationRecord {
	t.Helper()
	if opts.IssuedBy == "" {
		opts.IssuedBy = "issuer-of-record"
	}
	if opts.IssuedAt.IsZero() {
		opts.IssuedAt = matrixNow
	}
	if opts.ExpiresAt.IsZero() {
		opts.ExpiresAt = matrixNow.Add(2 * time.Hour)
	}
	rec, err := ts.EstablishAttestation(is, opts)
	if err != nil {
		t.Fatalf("establish attestation %s: %v", opts.ID, err)
	}
	return rec
}

func TestTRUST01ValidTrustDecisionAttributable(t *testing.T) {
	f := newTrustFixture(t)

	d, err := f.ts.EvaluateTrust(f.is, TrustRequest{
		TrustID: "tr-1", SubjectID: "svc-trusted", Kind: TrustKindService,
		CredentialVerified: true, GovernancePermitted: true,
		GovernanceDetail: "operation knowledge:write permitted by role assignment",
		Now:              matrixNow,
	})
	mustAccept(t, err, "permitted trust evaluation")
	if d.Overall != TrustPermitted {
		t.Fatalf("valid trust must be permitted, got %q (%v)", d.Overall, d.Reasons)
	}
	// The decision is never a single Boolean: every applicable component is
	// explained (F18-2-AC-10).
	if d.IdentityEstablished.Outcome != "established" {
		t.Fatalf("identity component must be established: %+v", d.IdentityEstablished)
	}
	if d.CredentialVerified.Outcome != "verified" {
		t.Fatalf("credential component must be verified: %+v", d.CredentialVerified)
	}
	if d.AttestationEvaluated.Outcome != "not-required" {
		t.Fatalf("attestation component must be not-required: %+v", d.AttestationEvaluated)
	}
	if d.AuthorityEvaluated.Outcome != "permitted" {
		t.Fatalf("authority component must be permitted: %+v", d.AuthorityEvaluated)
	}
	if d.DelegationValidated.Outcome != "not-applicable" {
		t.Fatalf("delegation component must be not-applicable: %+v", d.DelegationValidated)
	}
	if len(d.Reasons) != 0 {
		t.Fatalf("permitted decision must carry no reasons, got %v", d.Reasons)
	}

	// The evaluation is audited and attributable.
	var audited bool
	for _, ev := range readAudit(t, f.ts) {
		if ev.Op == "trust-evaluate" && ev.Outcome == "accepted" && ev.RecordID == "tr-1" && ev.PrincipalID == "svc-trusted" {
			audited = true
		}
	}
	if !audited {
		t.Fatalf("permitted trust evaluation must be audited")
	}
}

func TestTRUST02UnknownTrustSourceRefused(t *testing.T) {
	f := newTrustFixture(t)

	// A refused decision is a valid outcome: nil error, refused overall.
	d, err := f.ts.EvaluateTrust(f.is, TrustRequest{
		TrustID: "tr-unknown", SubjectID: "svc-trusted", Kind: TrustKindService,
		CredentialVerified: true, GovernancePermitted: true, Now: matrixNow,
	})
	mustAccept(t, err, "refusal is a valid evaluation outcome")
	if d.Overall != TrustRefused {
		t.Fatalf("unknown trust source must refuse, got %q", d.Overall)
	}
	found := false
	for _, r := range d.Reasons {
		if strings.Contains(r, "unknown trust source") {
			found = true
		}
	}
	if !found {
		t.Fatalf("refusal must name the unknown trust source: %v", d.Reasons)
	}
}

func TestTRUST03ExpiredTrustRefused(t *testing.T) {
	f := newTrustFixture(t)

	d, err := f.ts.EvaluateTrust(f.is, TrustRequest{
		TrustID: "tr-1", SubjectID: "svc-trusted", Kind: TrustKindService,
		CredentialVerified: true, GovernancePermitted: true,
		Now: matrixNow.Add(3 * time.Hour),
	})
	mustAccept(t, err, "expired-trust refusal is a valid outcome")
	if d.Overall != TrustRefused {
		t.Fatalf("expired trust must refuse, got %q", d.Overall)
	}
	found := false
	for _, r := range d.Reasons {
		if strings.Contains(r, "trust expired") {
			found = true
		}
	}
	if !found {
		t.Fatalf("refusal must name expiry: %v", d.Reasons)
	}
}

func TestTRUST04RevokedTrustRefused(t *testing.T) {
	f := newTrustFixture(t)

	mustAccept(t, f.ts.RevokeTrust("tr-1", "u-issuer", matrixNow.Add(time.Minute)), "governed trust revocation")

	d, err := f.ts.EvaluateTrust(f.is, TrustRequest{
		TrustID: "tr-1", SubjectID: "svc-trusted", Kind: TrustKindService,
		CredentialVerified: true, GovernancePermitted: true,
		Now: matrixNow.Add(2 * time.Minute),
	})
	mustAccept(t, err, "revoked-trust refusal is a valid outcome")
	if d.Overall != TrustRefused {
		t.Fatalf("revoked trust must refuse, got %q", d.Overall)
	}
	found := false
	for _, r := range d.Reasons {
		if strings.Contains(r, "trust revoked") {
			found = true
		}
	}
	if !found {
		t.Fatalf("refusal must name revocation: %v", d.Reasons)
	}
}

func TestTRUST05ValidAttestationAccepted(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-issuer")
	mkService(t, is, "svc-trusted", "u-issuer")
	mkPolicy(t, ts, TrustPolicyOptions{ID: "pol-attest", RequiresAttestation: true})

	// A policy that requires attestation governs the record: the
	// attestation requirement cannot be sidestepped.
	trust := mkTrust(t, ts, is, TrustOptions{ID: "tr-attested",
		Kind: TrustKindService, SubjectID: "svc-trusted", IssuerID: "u-issuer",
		PolicyID: "pol-attest"})
	if !trust.RequiresAttestation {
		t.Fatalf("policy attestation requirement must govern the record")
	}
	mkAttestation(t, ts, is, AttestationOptions{ID: "att-1",
		AttestedID: "svc-trusted", AttestorID: "u-issuer",
		Statement: "svc-trusted is a governed F18-2 test service"})

	// Without the attestation the evaluation refuses (TRUST-06 posture).
	d, err := ts.EvaluateTrust(is, TrustRequest{
		TrustID: "tr-attested", SubjectID: "svc-trusted", Kind: TrustKindService,
		CredentialVerified: true, GovernancePermitted: true, Now: matrixNow,
	})
	mustAccept(t, err, "attestation-absent refusal is a valid outcome")
	if d.Overall != TrustRefused {
		t.Fatalf("attestation-required trust without attestation must refuse, got %q", d.Overall)
	}

	// With the valid attestation the evaluation is permitted.
	d, err = ts.EvaluateTrust(is, TrustRequest{
		TrustID: "tr-attested", SubjectID: "svc-trusted", Kind: TrustKindService,
		CredentialVerified: true, GovernancePermitted: true, AttestationID: "att-1",
		Now: matrixNow,
	})
	mustAccept(t, err, "attested trust evaluation")
	if d.Overall != TrustPermitted {
		t.Fatalf("attested trust must be permitted, got %q (%v)", d.Overall, d.Reasons)
	}
	if d.AttestationEvaluated.Outcome != "evaluated" {
		t.Fatalf("attestation component must be evaluated: %+v", d.AttestationEvaluated)
	}
}

func TestTRUST06InvalidAttestationRefused(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-issuer")
	mkService(t, is, "svc-trusted", "u-issuer")
	mkService(t, is, "svc-other", "u-issuer")
	mkPolicy(t, ts, TrustPolicyOptions{ID: "pol-attest", RequiresAttestation: true})
	mkTrust(t, ts, is, TrustOptions{ID: "tr-attested",
		Kind: TrustKindService, SubjectID: "svc-trusted", IssuerID: "u-issuer",
		PolicyID: "pol-attest"})
	mkAttestation(t, ts, is, AttestationOptions{ID: "att-other",
		AttestedID: "svc-other", AttestorID: "u-issuer", Statement: "attests the wrong service"})
	mkAttestation(t, ts, is, AttestationOptions{ID: "att-short",
		AttestedID: "svc-trusted", AttestorID: "u-issuer",
		Statement: "expires within the hour", ExpiresAt: matrixNow.Add(30 * time.Minute)})

	// Unknown attestation.
	d, err := ts.EvaluateTrust(is, TrustRequest{
		TrustID: "tr-attested", SubjectID: "svc-trusted", Kind: TrustKindService,
		CredentialVerified: true, GovernancePermitted: true, AttestationID: "att-unknown",
		Now: matrixNow,
	})
	mustAccept(t, err, "unknown-attestation refusal is a valid outcome")
	if d.Overall != TrustRefused {
		t.Fatalf("unknown attestation must refuse, got %q", d.Overall)
	}

	// Attestation of a different principal cannot ride this subject's
	// evaluation.
	d, err = ts.EvaluateTrust(is, TrustRequest{
		TrustID: "tr-attested", SubjectID: "svc-trusted", Kind: TrustKindService,
		CredentialVerified: true, GovernancePermitted: true, AttestationID: "att-other",
		Now: matrixNow,
	})
	mustAccept(t, err, "mismatched-attestation refusal is a valid outcome")
	if d.Overall != TrustRefused {
		t.Fatalf("mismatched attestation must refuse, got %q", d.Overall)
	}

	// An expired attestation is refused.
	d, err = ts.EvaluateTrust(is, TrustRequest{
		TrustID: "tr-attested", SubjectID: "svc-trusted", Kind: TrustKindService,
		CredentialVerified: true, GovernancePermitted: true, AttestationID: "att-short",
		Now: matrixNow.Add(2 * time.Hour),
	})
	mustAccept(t, err, "expired-attestation refusal is a valid outcome")
	if d.Overall != TrustRefused {
		t.Fatalf("expired attestation must refuse, got %q", d.Overall)
	}
}

func TestTRUST07GovernanceRefusalOverridesTrust(t *testing.T) {
	f := newTrustFixture(t)

	// Valid trust and valid credential, but governance refuses: the
	// refusal overrides (TRUST-07). Authority is never implied by trust.
	d, err := f.ts.EvaluateTrust(f.is, TrustRequest{
		TrustID: "tr-1", SubjectID: "svc-trusted", Kind: TrustKindService,
		CredentialVerified: true, GovernancePermitted: false,
		GovernanceDetail: "operation refused: no ACTIVE role assignment",
		Now:              matrixNow,
	})
	mustAccept(t, err, "governance-refusal outcome is valid")
	if d.Overall != TrustRefused {
		t.Fatalf("governance refusal must override valid trust, got %q", d.Overall)
	}
	if d.AuthorityEvaluated.Outcome != "refused" {
		t.Fatalf("authority component must be refused: %+v", d.AuthorityEvaluated)
	}
	found := false
	for _, r := range d.Reasons {
		if strings.Contains(r, "governance refusal overrides trust") {
			found = true
		}
	}
	if !found {
		t.Fatalf("refusal must name the governance override: %v", d.Reasons)
	}
}

func TestTRUST08SecretsExcludedFromTrustEvidence(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-issuer")
	mkService(t, is, "svc-trusted", "u-issuer")

	// A credential secret exists in the session; its full string must
	// never enter any trust record or audit event.
	_, secret := mkCredential(t, is, "svc-trusted", []string{"scope:read"})

	// An attestation statement carrying credential material is refused at
	// establishment (TRUST-08).
	_, err := ts.EstablishAttestation(is, AttestationOptions{ID: "att-secret",
		AttestedID: "svc-trusted", AttestorID: "u-issuer",
		Statement: "verifier material " + secret, IssuedAt: matrixNow,
		ExpiresAt: matrixNow.Add(2 * time.Hour)})
	mustET1Refusal(t, err, "attestation statement carrying credential material")

	// Establish ordinary trust and audit traffic, then sweep the whole
	// trust root: no file may contain the secret or the bare secret body.
	mkTrust(t, ts, is, TrustOptions{ID: "tr-1",
		Kind: TrustKindService, SubjectID: "svc-trusted", IssuerID: "u-issuer"})
	_, evalErr := ts.EvaluateTrust(is, TrustRequest{
		TrustID: "tr-1", SubjectID: "svc-trusted", Kind: TrustKindService,
		CredentialVerified: true, GovernancePermitted: true, Now: matrixNow,
	})
	mustAccept(t, evalErr, "evaluation for the disclosure sweep")

	secretBody := strings.TrimPrefix(secret, identity.SecretPrefix)
	err = filepath.Walk(ts.Root(), func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil || info.IsDir() {
			return walkErr
		}
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if strings.Contains(string(raw), secret) || strings.Contains(string(raw), secretBody) {
			t.Fatalf("credential secret material found in trust-root file %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("trust-root disclosure sweep: %v", err)
	}
}

func mkPolicy(t *testing.T, ts *TrustStore, opts TrustPolicyOptions) TrustPolicy {
	t.Helper()
	if opts.Now.IsZero() {
		opts.Now = matrixNow
	}
	p, err := ts.CreateTrustPolicy(opts)
	if err != nil {
		t.Fatalf("create trust policy %s: %v", opts.ID, err)
	}
	return p
}
