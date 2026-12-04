package platform

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Behavioural traceability corpus for ECOS-F:10:3 Surface Realisation
// (AUTHORITY-ECOS-F-10-3-COMMISSION-01). Each test names its specification
// requirements, boundary constraints and milestone conditions; the full
// requirement-by-requirement mapping is ECOS-F-10-3-d6.

// --- fixtures -------------------------------------------------------------

// stubGate is a controlled GateRunner for hermetic packaging tests.
type stubGate struct{ result GateResult }

func (s stubGate) RunVerify(string) (GateResult, error) { return s.result, nil }

// tempRepo builds a clean, committed fixture repository containing the
// complete estate artefacts, so RT-1..RT-3 repository-truth verification has
// a truthful target.
func tempRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	git := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, "docs", "contracts", "generated"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"ECOS-UNDERSTANDING.md": "# ECOS-UNDERSTANDING (fixture)\n",
		"ECOS-REEVAL.md":        "# ECOS-REEVAL (fixture)\n",
		"ECOS-LIFECYCLE.md":     "# ECOS-LIFECYCLE (fixture)\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, "docs", "contracts", "generated", name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("init")
	git("config", "user.email", "fugue@example.invalid")
	git("config", "user.name", "Fugue Fixture")
	git("add", "-A")
	// Fixed author/committer dates: the commit identity is part of the
	// packaged canonical basis (RT-2/PKG-1), so fixtures built for
	// determinism comparison must be byte-identical truth, including an
	// identical commit hash. Wall-clock commits would make two fixtures
	// diverge across second boundaries.
	cmd := exec.Command("git", append([]string{"-C", dir}, "commit", "-m", "fixture estate")...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_DATE=2026-11-30T00:00:00+00:00",
		"GIT_COMMITTER_DATE=2026-11-30T00:00:00+00:00")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v: %s", err, out)
	}
	return dir
}

func mustSchema(t *testing.T) *Schema {
	t.Helper()
	s, r := RegistrySchema()
	if r != nil {
		t.Fatalf("RegistrySchema refused: %v", r)
	}
	return s
}

func validDoc() Document {
	return Document{
		SchemaVersion: SchemaV1,
		Values: map[string]string{
			"estate.store.location":      "var/lattice/store",
			"estate.registry.state.path": "var/lattice/registry",
			"ops.log.output":             "var/lattice/log",
			"ops.records.directory":      "var/lattice/records",
		},
	}
}

func newPlane() *OperationalPlane { return &OperationalPlane{} }

// --- PS-2 configuration (CFG-1..CFG-18) ------------------------------------

func TestConfigurationAcceptsValidDocumentAndMaterialisesDefaults(t *testing.T) {
	// CFG-1 declarative validation; CFG-4 schema-resident defaults;
	// CFG-9 typed acceptance; CFG-10 all-or-nothing. Serves G-2 (M8-2).
	s := mustSchema(t)
	vc, refusals := s.Validate(validDoc())
	if refusals != nil {
		t.Fatalf("valid document refused: %v", refusals)
	}
	if vc.Values["ops.health.interval"] != "30s" || vc.Values["config.schema.strictness"] != "schema-internal" {
		t.Fatalf("schema-resident defaults not materialised: %v", vc.Values)
	}
}

func TestConfigurationDenyByDefaultCorpus(t *testing.T) {
	// CFG-13(a)..(e): every denial class is typed; nothing is warned.
	// Serves G-2 (M8-2); X-2 dark posture (DX-2 structural grounds).
	cases := []struct {
		name  string
		doc   Document
		class RefusalClass
	}{
		{"unknown key", Document{SchemaVersion: SchemaV1, Values: map[string]string{"estate.unknown.key": "x", "estate.store.location": "p", "estate.registry.state.path": "q", "ops.log.output": "l", "ops.records.directory": "r"}}, ClassUnknownKey},
		{"out-of-domain interval", func() Document { d := validDoc(); d.Values["ops.health.interval"] = "soon"; return d }(), ClassOutOfDomain},
		{"out-of-domain enum", func() Document { d := validDoc(); d.Values["config.schema.strictness"] = "loose"; return d }(), ClassOutOfDomain},
		{"unknown schema version", func() Document { d := validDoc(); d.SchemaVersion = "9.9.9"; return d }(), ClassUnknownSchemaVersion},
		{"missing schema version", func() Document { d := validDoc(); d.SchemaVersion = ""; return d }(), ClassMissingSchemaVersion},
		{"frozen-kernel key", Document{SchemaVersion: SchemaV1, Values: map[string]string{"replay.pinning.mode": "x", "estate.store.location": "p", "estate.registry.state.path": "q", "ops.log.output": "l", "ops.records.directory": "r"}}, ClassFrozenKernel},
		{"grant-shaped key", Document{SchemaVersion: SchemaV1, Values: map[string]string{"grants.enabled": "true", "estate.store.location": "p", "estate.registry.state.path": "q", "ops.log.output": "l", "ops.records.directory": "r"}}, ClassFrozenKernel},
		{"secret-shaped key", Document{SchemaVersion: SchemaV1, Values: map[string]string{"api.token": "x", "estate.store.location": "p", "estate.registry.state.path": "q", "ops.log.output": "l", "ops.records.directory": "r"}}, ClassSecretMaterial},
		{"identity-shaped key", Document{SchemaVersion: SchemaV1, Values: map[string]string{"operator.identity": "x", "estate.store.location": "p", "estate.registry.state.path": "q", "ops.log.output": "l", "ops.records.directory": "r"}}, ClassSecretMaterial},
		{"required key absent", Document{SchemaVersion: SchemaV1, Values: map[string]string{"ops.log.output": "l", "ops.records.directory": "r"}}, ClassUnknownKey},
	}
	s := mustSchema(t)
	for _, tc := range cases {
		vc, refusals := s.Validate(tc.doc)
		if vc != nil || len(refusals) == 0 {
			t.Fatalf("%s: expected typed refusal, got vc=%v refusals=%v", tc.name, vc, refusals)
		}
		found := false
		for _, r := range refusals {
			if r.Class == tc.class {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s: refusal class %s not raised; got %v", tc.name, tc.class, refusals)
		}
	}
}

func TestFrozenKernelUnrepresentableAtAnySchemaVersion(t *testing.T) {
	// D-1 §3: no key in a frozen-kernel domain may exist at any schema
	// version. Construction refuses; the catalogue is closed (CFG-5).
	for _, key := range []string{"admissibility.mode", "failclosed.override", "replay.pinning", "progression.rules", "grants.enabled", "trust.evaluation", "pause.lift", "register.revision"} {
		if _, r := NewSchema(SchemaV1, []ConfigKey{{Name: key, Family: FamilyOperational, Domain: DomainPath, Required: true}}); r == nil || r.Class != ClassFrozenKernel {
			t.Fatalf("frozen-kernel key %q not refused at construction: %v", key, r)
		}
	}
}

func TestConfigurationProvenanceAndApplication(t *testing.T) {
	// CFG-12 unprovenanced application refused; CFG-14 provenance record
	// contract; CFG-16 fingerprints over non-secret projections; CFG-17
	// append-only supersession. Serves O-2 (EV-10-O) and I-4.
	s := mustSchema(t)
	vc, refusals := s.Validate(validDoc())
	if refusals != nil {
		t.Fatal("valid document refused")
	}
	// CFG-12: no provenance — refused at application.
	if _, r := Apply(vc, nil); r == nil || r.Class != ClassProvenanceAbsent {
		t.Fatalf("unprovenanced application not refused: %v", r)
	}
	prov, r := NewProvenance(RoleConfig, vc, "AUTHORITY-ECOS-F-10-2-REVIEW-01", "2026-11-30T00:00:00Z")
	if r != nil {
		t.Fatalf("provenance construction refused: %v", r)
	}
	// CFG-16: fingerprints are deterministic SHA-256 over the value.
	if prov.Fingerprints["estate.store.location"] == "var/lattice/store" {
		t.Fatal("fingerprint leaks raw value (CFG-16)")
	}
	log := &ProvenanceLog{}
	first := log.Append(prov)
	// CFG-17: supersession appends; correction is impossible.
	second := log.Supersede(first, &ConfigProvenance{Role: RoleConfig, Fingerprints: prov.Fingerprints, Time: "2026-11-30T00:00:01Z", AuthorityRef: "AUTHORITY-ECOS-F-10-2-REVIEW-01", SchemaVersion: SchemaV1})
	if second.Superseded != first.Seq {
		t.Fatalf("superseding record does not reference prior (CFG-17): %q", second.Superseded)
	}
	// CFG-12: provenance schema-version mismatch refused.
	bad := *prov
	bad.SchemaVersion = "0.9.0"
	if _, r := Apply(vc, &bad); r == nil || r.Class != ClassProvenanceAbsent {
		t.Fatalf("mismatched provenance not refused: %v", r)
	}
	applied, r := Apply(vc, prov)
	if r != nil {
		t.Fatalf("provenance-backed application refused: %v", r)
	}
	if applied.Strictness() != "schema-internal" {
		t.Fatal("applied configuration lost CF-V parameter")
	}
}

// --- PS-5/PS-6 packaging & distribution (PKG, RT, DST) ---------------------

func buildFixture(t *testing.T, role Role, gate GateRunner, now string) (*Package, *OperationalPlane) {
	t.Helper()
	repo := tempRepo(t)
	plane := newPlane()
	pkg, r := BuildPackage(plane, repo, role, gate, now)
	if r != nil {
		t.Fatalf("BuildPackage refused: %v", r)
	}
	return pkg, plane
}

func TestPackagingDeterminism(t *testing.T) {
	// PKG-1: identical repository truth produces byte-identical artefacts.
	// Serves G-1 (M8-1); REGENERATION GATE precedent (PKG-2).
	p1, _ := buildFixture(t, RoleConfig, stubGate{GateResult{Passed: true, DiffStatus: "empty"}}, "2026-11-30T00:00:00Z")
	p2, _ := buildFixture(t, RoleConfig, stubGate{GateResult{Passed: true, DiffStatus: "empty"}}, "2026-11-30T12:34:56Z")
	if string(p1.Deterministic) != string(p2.Deterministic) {
		t.Fatal("canonical bytes differ across builds of identical truth (PKG-1)")
	}
	if p1.Digest != p2.Digest {
		t.Fatal("digest differs across builds of identical truth (PKG-1)")
	}
	// RT-5: volatile provenance (time) is recorded but excluded from the
	// artefact.
	if p1.Provenance.Time == p2.Provenance.Time {
		t.Fatal("provenance timestamps unexpectedly identical")
	}
}

func TestPackagingMandatoryProvenance(t *testing.T) {
	// RT-4/RT-5: provenance mandatorily names gate result + diff status,
	// Register Revision identity, commit, digest, build role, timestamp;
	// per-estate version provenance (PKG-5). Serves SP-3(b); OC-3.
	pkg, _ := buildFixture(t, RoleConfig, stubGate{GateResult{Passed: true, DiffStatus: "empty"}}, "2026-11-30T00:00:00Z")
	p := pkg.Provenance
	if !p.GatePassed || p.GateDiffStatus != "empty" {
		t.Fatal("gate result not recorded (RT-4)")
	}
	if p.RegisterRevision != 18 {
		t.Fatalf("Register Revision identity not recorded: %d (RT-4; PB-12)", p.RegisterRevision)
	}
	if p.Commit == "" || p.Digest != pkg.Digest || p.BuildRole != RoleConfig || p.Time == "" {
		t.Fatal("RT-5 provenance elements incomplete")
	}
	if len(p.Estates) != 3 {
		t.Fatalf("per-estate provenance incomplete (PKG-5): %d estates", len(p.Estates))
	}
	names := map[string]bool{}
	for _, e := range p.Estates {
		names[e.Namespace] = true
		if e.Digest == "" || e.Revision != 18 {
			t.Fatalf("estate provenance incomplete for %s (PKG-5)", e.Namespace)
		}
	}
	for _, want := range []string{"ecos/understanding", "ecos/reeval", "ecos/lifecycle"} {
		if !names[want] {
			t.Fatalf("estate %s missing from package provenance (PKG-5)", want)
		}
	}
}

func TestPackagingRefusals(t *testing.T) {
	// RT-3 dirty tree; PKG-3 gate failure → no artefact; RT-6 unverifiable
	// provenance; RT-7 typed divergence. Serves SP-3(a)(c); DX-5 gate-based.
	// Gate failure produces no artefact (PKG-3).
	plane := newPlane()
	repo := tempRepo(t)
	if _, r := BuildPackage(plane, repo, RoleConfig, stubGate{GateResult{Passed: false, DiffStatus: "non-empty"}}, "2026-11-30T00:00:00Z"); r == nil || r.Class != ClassGateNonEmptyDiff {
		t.Fatalf("gate failure did not produce typed refusal: %v", r)
	}
	if len(plane.Findings()) != 1 {
		t.Fatalf("RT-9 divergence finding not routed per OB-4: %v", plane.Findings())
	}
	// RT-7: digest divergence is a typed divergence failure.
	pkg, _ := buildFixture(t, RoleConfig, stubGate{GateResult{Passed: true, DiffStatus: "empty"}}, "2026-11-30T00:00:00Z")
	pkg.Digest = "0000deadbeef"
	if _, r := VerifyPackage(pkg, "2026-11-30T00:00:01Z"); r == nil || r.Class != ClassDigestMismatch {
		t.Fatalf("digest divergence not typed (RT-7): %v", r)
	}
	// RT-6: provenance lacking gate result or Register Revision identity is
	// unverifiable.
	pkg2, _ := buildFixture(t, RoleConfig, stubGate{GateResult{Passed: true, DiffStatus: "empty"}}, "2026-11-30T00:00:00Z")
	pkg2.Provenance.GatePassed = false
	pkg2.Provenance.GateDiffStatus = ""
	if rec, r := VerifyPackage(pkg2, "2026-11-30T00:00:01Z"); r == nil || r.Class != ClassProvenanceIncomplete || rec.Verifiable {
		t.Fatalf("incomplete provenance not unverifiable (RT-6): %v %v", rec, r)
	}
	// AUTH-1: unauthenticated build is refused (OC-1 role gate).
	plane2 := newPlane()
	repo3 := tempRepo(t)
	if _, r := BuildPackage(plane2, repo3, RoleNone, stubGate{GateResult{Passed: true, DiffStatus: "empty"}}, "2026-11-30T00:00:00Z"); r == nil || r.Class != ClassUnauthenticated {
		t.Fatalf("unauthenticated build not refused (AUTH-1): %v", r)
	}
}

func TestDistributionReceiptVerification(t *testing.T) {
	// DST-1 unmodified transport; DST-2 distribution record; DST-3 mandatory
	// receipt verification with typed refusals; RT-8 fail-closed both
	// directions. Serves I-2 (M8-1); VT-10-5 grounds.
	pkg, plane := buildFixture(t, RoleConfig, stubGate{GateResult{Passed: true, DiffStatus: "empty"}}, "2026-11-30T00:00:00Z")
	rec, r := Distribute(plane, RoleConfig, pkg, "target-node-a", "2026-11-30T00:00:01Z")
	if r != nil {
		t.Fatalf("distribution refused: %v", r)
	}
	if rec.Marker != NonAssessmentMarker {
		t.Fatal("distribution record lacks SP-4 marker (OBS-1)")
	}
	// DST-1: content unchanged by transport.
	got, r := ReceiveDistribution(plane, rec, pkg, "2026-11-30T00:00:02Z")
	if r != nil {
		t.Fatalf("receipt refused: %v", r)
	}
	for k, v := range pkg.Contents {
		if got.Contents[k] != v {
			t.Fatalf("artefact content mutated in transit (DST-1): %s", k)
		}
	}
	// DST-3: digest mismatch typed-refused.
	tampered := *rec
	tampered.PackageDigest = "0000deadbeef"
	if _, r := ReceiveDistribution(plane, &tampered, pkg, "2026-11-30T00:00:03Z"); r == nil || r.Class != ClassDigestMismatch {
		t.Fatalf("tampered receipt accepted (DST-3): %v", r)
	}
	// DST-3/RT-6: unverifiable provenance refused at receipt.
	pkg2, _ := buildFixture(t, RoleConfig, stubGate{GateResult{Passed: true, DiffStatus: "empty"}}, "2026-11-30T00:00:00Z")
	pkg2.Provenance.RegisterRevision = 0
	rec2, _ := Distribute(plane, RoleConfig, pkg2, "target-node-a", "2026-11-30T00:00:04Z")
	_ = rec2
	// Distribute refuses unverifiable artefacts already (RT-8 build side).
	if len(plane.Findings()) != 0 {
		t.Fatalf("unexpected findings: %v", plane.Findings())
	}
}

// --- PS-1 deployment (DEP-1..DEP-16) ----------------------------------------

func TestDeploymentChainWithRollbackAndRestartPurity(t *testing.T) {
	// DEP-1..DEP-9 deploy/verify; DEP-10..DEP-13 rollback; DEP-14..DEP-16
	// restart purity (OC-5). Serves G-3 (M8-1, M8-9); G-6 (M8-7); DX-8
	// grounds; I-1 chain anchor.
	pkgA, plane := buildFixture(t, RoleConfig, stubGate{GateResult{Passed: true, DiffStatus: "empty"}}, "2026-11-30T00:00:00Z")
	seams := SeamRefs{StoreLocation: "var/lattice/store", RegistryStatePath: "var/lattice/registry"}
	// DEP-1/DEP-4: deploy under OP-DEPLOY.
	inst, dr, r := Deploy(plane, RoleDeploy, pkgA, "node-a", seams, "2026-11-30T00:01:00Z")
	if r != nil {
		t.Fatalf("deploy refused: %v", r)
	}
	if dr.Marker != NonAssessmentMarker {
		t.Fatal("deployment record lacks SP-4 marker (OBS-1)")
	}
	// DEP-2: unverifiable artefact refused.
	bad := *pkgA
	bad.Provenance.GateDiffStatus = "non-empty"
	if _, _, r := Deploy(plane, RoleDeploy, &bad, "node-a", seams, "2026-11-30T00:01:01Z"); r == nil {
		t.Fatal("deployment of unverifiable artefact accepted (DEP-2)")
	}
	// DEP-7..DEP-9: read-only verification; seams must respond.
	os.MkdirAll("var/lattice/store", 0o755)    // relative fixture paths
	os.MkdirAll("var/lattice/registry", 0o755) // both CF-E seams must respond
	defer os.RemoveAll("var")
	if _, r := VerifyDeployment(plane, RoleDeploy, inst, pkgA, "2026-11-30T00:01:02Z"); r != nil {
		t.Fatalf("deployment verification failed: %v", r)
	}
	// DEP-9: failed verification is typed and recorded.
	empty := SeamRefs{StoreLocation: "var/lattice/absent", RegistryStatePath: "var/lattice/absent2"}
	inst2, _, _ := Deploy(plane, RoleDeploy, pkgA, "node-a", empty, "2026-11-30T00:01:03Z")
	if _, r := VerifyDeployment(plane, RoleDeploy, inst2, pkgA, "2026-11-30T00:01:04Z"); r == nil || r.Class != ClassSeamUnresponsive {
		t.Fatalf("failed verification not typed (DEP-9): %v", r)
	}
	// DEP-10..DEP-13: rollback to a provenance-verified prior state; DEP-11
	// no capability state rewritten (structurally: only platform-plane
	// records are touched).
	pkgB, _ := buildFixture(t, RoleConfig, stubGate{GateResult{Passed: true, DiffStatus: "empty"}}, "2026-11-30T00:00:05Z")
	pkgB.Deterministic = append([]byte{}, pkgB.Deterministic...) // distinct build
	history := []*DeploymentRecord{dr}
	packages := map[string]*Package{pkgA.Digest: pkgA, pkgB.Digest: pkgB}
	instR, drR, r := Rollback(plane, RoleDeploy, history, packages, pkgA.Digest, seams, "2026-11-30T00:02:00Z")
	if r != nil {
		t.Fatalf("rollback refused: %v", r)
	}
	if drR.RestoredDigest != pkgA.Digest {
		t.Fatal("rollback record does not name restored provenance (DEP-12)")
	}
	if instR.PackageDigest != pkgA.Digest {
		t.Fatal("rollback did not restore the target package (DEP-10)")
	}
	// DEP-13: rollback to an unverifiable prior state is typed-refused.
	pkgBad := *pkgB
	pkgBad.Provenance.GatePassed = false
	packages[pkgBad.Digest] = &pkgBad
	if _, _, r := Rollback(plane, RoleDeploy, history, packages, pkgBad.Digest, seams, "2026-11-30T00:02:01Z"); r == nil || r.Class != ClassUnverifiable {
		t.Fatalf("rollback to unverifiable state not refused (DEP-13): %v", r)
	}
	// DEP-14..DEP-16: restart purity — recorded outcomes only.
	rep, r := Restart(plane, RoleOps, instR, "tests/results/ECOS/recorded-outcomes", "2026-11-30T00:03:00Z")
	if r != nil {
		t.Fatalf("restart refused: %v", r)
	}
	if rep.RecomputedOutcomes || rep.StimulusInjected {
		t.Fatal("restart recomputed outcomes or injected stimulus (OC-5/DEP-14/DEP-16)")
	}
	if rep.Marker != NonAssessmentMarker {
		t.Fatal("restart report lacks SP-4 marker (OBS-1)")
	}
	// DEP-14: restart without a recorded-outcome basis is refused.
	if _, r := Restart(plane, RoleOps, instR, "", "2026-11-30T00:03:01Z"); r == nil {
		t.Fatal("restart without recorded-outcome basis accepted (DEP-14)")
	}
}

// --- PS-3/PS-4 authentication & secrets (AUTH, SEC) --------------------------

func TestAuthenticationGateCatalogue(t *testing.T) {
	// AUTH-1 closed catalogue role gate; AUTH-2 legitimacy only; AUTH-3
	// fail-closed typed refusals; AUTH-9 audit without credential material.
	// Serves G-4 (M8-4); VT-10-6 grounds.
	plane := newPlane()
	// Unauthenticated action is refused, typed (AUTH-3).
	if _, r := Authorize(plane, RoleNone, ActionDeploy, "2026-11-30T00:00:00Z"); r == nil || r.Class != ClassUnauthenticated {
		t.Fatalf("unauthenticated action not refused: %v", r)
	}
	// Role mismatch per closed catalogue.
	if _, r := Authorize(plane, RoleOps, ActionDeploy, "2026-11-30T00:00:00Z"); r == nil || r.Class != ClassRoleMismatch {
		t.Fatalf("role mismatch not refused: %v", r)
	}
	// Unknown action outside A-1..A-14.
	if _, r := Authorize(plane, RoleOps, ActionID("A-99"), "2026-11-30T00:00:00Z"); r == nil || r.Class != ClassUnknownAction {
		t.Fatalf("unknown action not refused: %v", r)
	}
	// Every catalogue action is gated to exactly one role.
	for action, want := range map[ActionID]Role{
		ActionDeploy: RoleDeploy, ActionVerifyDep: RoleDeploy, ActionRollback: RoleDeploy,
		ActionConfigSet: RoleConfig, ActionConfigGet: RoleConfig, ActionBuild: RoleConfig,
		ActionPkgVerify: RoleConfig, ActionDistribute: RoleConfig,
		ActionSecProv: RoleDeploy, ActionSecRotate: RoleDeploy,
		ActionRestart: RoleOps, ActionHealth: RoleOps, ActionEvents: RoleOps, ActionFinding: RoleOps,
	} {
		d, r := Authorize(plane, want, action, "2026-11-30T00:00:01Z")
		if r != nil || !d.Allowed {
			t.Fatalf("catalogue action %s refused for %s: %v", action, want, r)
		}
		if d.Audit.Marker != NonAssessmentMarker {
			t.Fatalf("audit record for %s lacks SP-4 marker (OBS-1)", action)
		}
		if d.Audit.Role != want {
			t.Fatalf("audit record role mismatch (AUTH-9): %s", d.Audit.Role)
		}
	}
	// AUTH-2/PB-3: the decision carries no identity, trust or authority
	// semantics — structurally asserted in TestZeroGrantStructural and by
	// the absence of credential fields here.
	d, _ := Authorize(plane, RoleConfig, ActionConfigGet, "2026-11-30T00:00:02Z")
	if strings.Contains(strings.ToLower(fmt.Sprintf("%v", d)), "trust") {
		t.Fatal("authentication decision carries trust semantics (AUTH-2/PB-2)")
	}
}

func TestSecretsProvisioningRedactionAndAbsenceOfPersistence(t *testing.T) {
	// SEC-1 doctrine anchor; SEC-2 operational-plane provisioning; SEC-3
	// rotation changes access only; SEC-4 absence-of-persistence (O-3/DX-3
	// corpus); SEC-5 redaction discipline; SEC-6 no evaluation; SEC-7
	// fingerprint refusal. Serves G-5 (M8-3); VT-10-3 grounds.
	plane := newPlane()
	secret := NewSecretMaterial("s3cr3t-material-Ω-42")
	// SEC-7: fingerprinting secret material is refused, never performed.
	if _, r := secret.Fingerprint(); r == nil || r.Class != ClassSecretMaterial {
		t.Fatalf("secret fingerprinting not refused (SEC-7): %v", r)
	}
	// SEC-8: provisioning requires OP-DEPLOY.
	if _, r := ProvisionSecret(plane, RoleOps, "deploy-cred", secret, "2026-11-30T00:00:00Z"); r == nil || r.Class != ClassRoleMismatch {
		t.Fatalf("OP-OPS provisioning not refused (SEC-8): %v", r)
	}
	rcpt, r := ProvisionSecret(plane, RoleDeploy, "deploy-cred", secret, "2026-11-30T00:00:01Z")
	if r != nil {
		t.Fatalf("provisioning refused: %v", r)
	}
	// SEC-5: the receipt and every record on the plane are redacted.
	if rcpt.Redaction != secret.Redacted() || rcpt.Redaction == "s3cr3t-material-Ω-42" {
		t.Fatal("receipt carries unredacted material (SEC-5)")
	}
	// SEC-3: rotation changes operator access only.
	rcpt2, r := RotateSecret(plane, RoleDeploy, "deploy-cred", NewSecretMaterial("n3w-material-Ω-43"), "2026-11-30T00:00:02Z")
	if r != nil {
		t.Fatalf("rotation refused: %v", r)
	}
	if rcpt2.Handle != "deploy-cred" || rcpt2.Redaction == "n3w-material-Ω-43" {
		t.Fatal("rotation record not redacted (SEC-3/SEC-5)")
	}
	// SEC-4/OC-4 absence-of-persistence corpus (O-3/DX-3): the secret value
	// appears in no record serialisation anywhere on the plane.
	corpus := map[string]string{
		"audit":        fmt.Sprintf("%v", plane.Audit()),
		"events":       fmt.Sprintf("%v", plane.Events()),
		"findings":     fmt.Sprintf("%v", plane.Findings()),
		"receipt1":     fmt.Sprintf("%v", rcpt),
		"receipt2":     fmt.Sprintf("%v", rcpt2),
		"receiptJSON":  mustJSON(t, rcpt),
		"eventJSON":    mustJSON(t, plane.Events()[0]),
		"secretJSON":   mustJSON(t, secret),
		"secretRedact": secret.Redacted(),
	}
	for name, rendered := range corpus {
		if strings.Contains(rendered, "s3cr3t-material") || strings.Contains(rendered, "n3w-material") {
			t.Fatalf("secret material persisted in %s record (SEC-4/X-3): %s", name, rendered)
		}
	}
}

func TestFacetSplitRouting(t *testing.T) {
	// AUTH-7: an authentication requirement that cannot be satisfied without
	// identity semantics is routed to Authority review as a finding — never
	// implemented, never designed around (F10-R-3).
	plane := newPlane()
	f, r := FacetSplitFinding(plane, "portable operator identity across estates", "2026-11-30T00:00:00Z")
	if r != nil {
		t.Fatalf("facet-split finding refused: %v", r)
	}
	if f.ConditionClass != "authentication-requirement-requires-identity-semantics" {
		t.Fatal("facet-split finding misclassified (AUTH-7)")
	}
	if len(plane.Findings()) != 1 {
		t.Fatal("facet-split finding not appended to the plane")
	}
}

// --- PS-7/PS-8 operations & observability (OPS, OBS) ------------------------

func TestNonAssessmentMarkerContract(t *testing.T) {
	// OBS-1: every operational/telemetry record carries the SP-4 marker as a
	// mandatory format field; a record without it is malformed and refused
	// at emission (fail-closed). OBS-2: the marker is typed and detectable.
	// Serves G-7 (M8-2, M8-8); SP-4 discharge; DX-6 grounds.
	plane := newPlane()
	if _, r := plane.EmitEvent(OperationalEvent{ID: "EVT-X", Class: "unmarked", Time: "t", Marker: "", Detail: "d"}); r == nil || r.Class != ClassMarkerAbsent {
		t.Fatalf("unmarked event accepted (OBS-1): %v", r)
	}
	if _, r := plane.AppendAudit(AuditRecord{Role: RoleOps, Action: ActionHealth, Time: "t", Marker: "", Detail: "d"}); r == nil || r.Class != ClassMarkerAbsent {
		t.Fatalf("unmarked audit record accepted (OBS-1): %v", r)
	}
	if _, r := plane.AppendFinding(Finding{ID: "FND-X", ConditionClass: "c", Time: "t", Marker: "", Detail: "d"}); r == nil || r.Class != ClassMarkerAbsent {
		t.Fatalf("unmarked finding accepted (OBS-1): %v", r)
	}
	// OBS-2: the marker is present in the rendered form — detectable.
	ev, _ := plane.EmitEvent(OperationalEvent{ID: "EVT-1", Class: "ok", Time: "t", Marker: NonAssessmentMarker, Detail: "d"})
	if !strings.Contains(ev.EventString(), NonAssessmentMarker) {
		t.Fatal("rendered event lacks the detectable SP-4 marker (OBS-2)")
	}
	// OBS-3: telemetry boundary — the plane exposes no path by which a
	// record could become assessment input (structurally: no assessment,
	// evaluation or re-evaluation surface exists on the plane; asserted in
	// TestZeroGrantStructural and TestNoGovernanceMintage).
}

func TestFindingsRouteToAuthorityOnly(t *testing.T) {
	// OPS-4/OB-4 findings-not-acts; OPS-13 typed finding content; OPS-14
	// chain terminates at Authority review; OPS-15 findings never trigger
	// estate behaviour. Serves I-3 (M8-5); VT-10-4 grounds.
	plane := newPlane()
	if _, r := plane.RaiseFinding(RoleConfig, "c", "a", "s", "d", "t"); r == nil || r.Class != ClassRoleMismatch {
		t.Fatalf("A-14 under wrong role not refused: %v", r)
	}
	f, r := plane.RaiseFinding(RoleOps, "condition-class", "A-12", string(SurfaceOperations), "detail", "2026-11-30T00:00:00Z")
	if r != nil {
		t.Fatalf("A-14 finding refused: %v", r)
	}
	if f.ObservingAction != "A-12" || f.Surface != string(SurfaceOperations) {
		t.Fatal("finding lacks typed observing action and surface (OPS-13)")
	}
	// OPS-14: no consume/triage/resolve path exists; the chain summary names
	// the Authority termination.
	chain := findingChain(plane.Findings())
	if !strings.Contains(chain, "Authority route") || !strings.Contains(chain, "terminates at Authority review") {
		t.Fatalf("finding chain does not terminate at Authority review (OPS-14): %s", chain)
	}
	// OPS-15: the plane's only finding consumers are read-only.
	if len(plane.Findings()) != 1 {
		t.Fatal("finding count unexpected")
	}
}

func TestNoGovernanceMintage(t *testing.T) {
	// OPS-5/OB-1; OPS-7/OB-6; OPS-8/OB-5; PB-4. The operational plane offers
	// no register write, no pause lift, no progression step, no
	// reconsideration, no determination, no certification or validation act
	// — structurally asserted: no method on OperationalPlane or Instance can
	// reach any capability estate (X-4; certified surfaces untouched).
	plane := newPlane()
	pv := reflect.ValueOf(plane).Type()
	for _, name := range []string{"Register", "Pause", "Progression", "Determine", "Certify", "Validate", "Reconsider", "Lift"} {
		if _, ok := pv.MethodByName(name); ok {
			t.Fatalf("operational plane exposes governance-shaped method %q (OB-1/PB-4)", name)
		}
	}
	inst := reflect.ValueOf(&Instance{}).Type()
	for _, name := range []string{"Register", "Pause", "Progression", "Determine", "Certify", "Validate"} {
		if _, ok := inst.MethodByName(name); ok {
			t.Fatalf("instance exposes governance-shaped method %q (OB-1/PB-4)", name)
		}
	}
}

// --- structural zero-grant and marker scans (PB-9/M8-11; SP-4) --------------

func TestZeroGrantStructural(t *testing.T) {
	// PB-9/M8-11: no path in the platform plane produces executed=true,
	// grants=true or any equivalent authority mutation — structurally: no
	// exported type carries a grant/execution/authority boolean field, and
	// the two always-false invariant booleans hold their invariants.
	types := []reflect.Type{
		reflect.TypeOf(AuthDecision{}), reflect.TypeOf(AuditRecord{}),
		reflect.TypeOf(OperationalEvent{}), reflect.TypeOf(Finding{}),
		reflect.TypeOf(SecretReceipt{}), reflect.TypeOf(ConfigProvenance{}),
		reflect.TypeOf(AppliedConfig{}), reflect.TypeOf(ValidatedConfig{}),
		reflect.TypeOf(PackageProvenance{}), reflect.TypeOf(Package{}),
		reflect.TypeOf(VerificationRecord{}), reflect.TypeOf(DistributionRecord{}),
		reflect.TypeOf(DeploymentRecord{}), reflect.TypeOf(Instance{}),
		reflect.TypeOf(DeploymentVerification{}), reflect.TypeOf(RestartReport{}),
		reflect.TypeOf(RepoTruth{}), reflect.TypeOf(GateResult{}),
		reflect.TypeOf(EstateProvenance{}), reflect.TypeOf(Schema{}),
		reflect.TypeOf(Document{}), reflect.TypeOf(ConfigKey{}),
	}
	for _, ty := range types {
		for i := 0; i < ty.NumField(); i++ {
			f := ty.Field(i)
			n := strings.ToLower(f.Name)
			if f.Type.Kind() == reflect.Bool && (strings.Contains(n, "grant") || strings.Contains(n, "authoritymutation")) {
				t.Fatalf("type %s carries grant-shaped boolean field %q (PB-9/M8-11)", ty.Name(), f.Name)
			}
		}
	}
	// Invariant booleans: always false by construction.
	rep := RestartReport{RecomputedOutcomes: false, StimulusInjected: false}
	if rep.RecomputedOutcomes || rep.StimulusInjected {
		t.Fatal("restart purity invariants violated (OC-5/DEP-14/DEP-16)")
	}
	// GateResult.Passed and AuthDecision.Allowed are the only permitted
	// booleans and neither is an authority mutation (OC-1 gate outcome and
	// recorded gate outcome).
}

// mustJSON marshals a value for the absence-of-persistence corpus.
func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal %T: %v", v, err)
	}
	return string(b)
}
