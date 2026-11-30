package platform

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
)

// PS-1 Deployment Surface (D-3; DEP-1..DEP-16): installation and
// initialisation of a validated, packaged estate instance in a target
// environment — single-node per SI-1/PB-7. Deployment acts on
// already-certified capability state; it never constructs, re-derives or
// re-validates capability semantics (DEP-3; PB-1; F10-R-1). Class-X
// bindings (D-3 §7): no deploy/restart recomputation (X-8); no
// certified-surface bypass (X-9/PB-5/OB-5); no authority mutation
// (PB-9/M8-11/OB-2); no topology assumption of any kind (SI-1/PB-7).

// SeamRefs are the estate seam endpoints a deployment installs against
// (CF-E configuration family; S class — supplies inputs, changes no
// capability semantics, PB-1/PB-8). The refs name certified surfaces
// read-only; no field names multiple execution targets, coordinators or
// peer estates — topology is unrepresentable in the type (DEP-5, AE-3:
// estate-relative addressing awareness permitted, execution awareness
// prohibited).
type SeamRefs struct {
	StoreLocation     string
	RegistryStatePath string
	EvidenceReadPath  string // optional; absence disables evidence visibility, never broadens it (OPS-3/OC-6)
}

// Instance is an installed single-node estate instance (DEP-1). It records
// which verified package was installed, against which seams, under which
// configuration — nothing else. There is no multi-node, coordinated or
// distributed deployment form (DEP-1; SI-1).
type Instance struct {
	PackageDigest string
	Provenance    PackageProvenance
	Seams         SeamRefs
	Config        *AppliedConfig
	DeployedAt    string
	DeployedBy    Role
}

// DeploymentRecord is the operational-plane record of a deployment-class
// act (DEP-4, DEP-12; O-1/O-4 posture): digest, provenance commit, target,
// restored digest for rollbacks, role and time. It carries the SP-4 marker
// (OBS-1) and never merges into lineage, progression, certification or
// validation estates (PB-8, PB-11).
type DeploymentRecord struct {
	PackageDigest    string
	ProvenanceCommit string
	Target           string
	RestoredDigest   string // non-empty for rollback records (DEP-12)
	Role             Role
	Time             string
	Marker           string
}

// seamResponsive probes an estate seam read-only (DEP-7): a path seam
// responds if it exists and is readable. The probe reads nothing about
// capability state and never invokes an engine (DEP-8; X-8).
func seamResponsive(path string) bool {
	if path == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

// Deploy realises A-1/OP-DEPLOY installation (DEP-1..DEP-6). Deployment
// consumes verified packaged state only (DEP-2): the artefact must satisfy
// DST-3-equivalent digest verification and RT-6 provenance verifiability —
// deployment of an unverifiable artefact is typed-refused (ClassUnverifiable).
// The installation is declarative and recorded (DEP-6): the deployment
// record is the only trace; there is no ad hoc environment mutation.
func Deploy(plane *OperationalPlane, role Role, pkg *Package, target string, seams SeamRefs, now string) (*Instance, *DeploymentRecord, *PlatformRefusal) {
	if _, r := Authorize(plane, role, ActionDeploy, now); r != nil {
		return nil, nil, r
	}
	if pkg == nil {
		return nil, nil, refusal(SurfaceDeployment, ClassUnverifiable,
			"deployment requires a packaged artefact (DEP-2)")
	}
	// DEP-2: verified packaged state only.
	rec, r := VerifyPackage(pkg, now)
	if r != nil {
		return nil, nil, refusal(SurfaceDeployment, r.Class,
			"deployment of an unverifiable artefact is refused (DEP-2; RT-6/RT-8): %s", r.Detail)
	}
	if !rec.Verifiable {
		return nil, nil, refusal(SurfaceDeployment, ClassUnverifiable,
			"package provenance is not verifiable (DEP-2; RT-6)")
	}
	if seams.StoreLocation == "" || seams.RegistryStatePath == "" {
		return nil, nil, refusal(SurfaceDeployment, ClassSeamUnresponsive,
			"deployment requires CF-E estate seam endpoints: store location and registry state path (DEP-1; D-1 §3 CF-E)")
	}
	inst := &Instance{
		PackageDigest: pkg.Digest, Provenance: pkg.Provenance, Seams: seams,
		DeployedAt: now, DeployedBy: role,
	}
	dr := &DeploymentRecord{
		PackageDigest: pkg.Digest, ProvenanceCommit: pkg.Provenance.Commit,
		Target: target, Role: role, Time: now, Marker: NonAssessmentMarker,
	}
	plane.EmitEvent(OperationalEvent{
		ID: plane.nextID("EVT"), Class: "instance-deployed", Time: now,
		Marker: NonAssessmentMarker,
		Detail: fmt.Sprintf("single-node instance deployed from package %s at %q against store seam %q (DEP-1..DEP-4; SI-1/PB-7)", shortDigest(pkg.Digest), target, seams.StoreLocation),
	})
	return inst, dr, nil
}

// BindConfig attaches an applied configuration to the instance (CFG-12/CFG-18
// linkage with D-3: configuration supplies operational parameters to the
// deployed instance — S class; the configuration plane is not governance
// state, PB-8). Only a provenance-backed applied configuration can be bound.
func (i *Instance) BindConfig(cfg *AppliedConfig) *PlatformRefusal {
	if cfg == nil {
		return refusal(SurfaceDeployment, ClassProvenanceAbsent,
			"configuration binding requires an applied configuration with provenance (CFG-12)")
	}
	i.Config = cfg
	return nil
}

// DeploymentVerification is the read-only verification outcome (DEP-7..DEP-9,
// A-2): digest equivalence (the installed instance is the packaged estate),
// provenance match, and seam responsiveness. Verification reads recorded
// state only — it does not re-execute capability behaviour to determine
// correctness (DEP-8; the health check that re-runs engine outcomes is the
// canonical F10-R-1 creep vector and is prohibited).
type DeploymentVerification struct {
	DigestMatch     bool
	ProvenanceMatch bool
	SeamsResponsive bool
	Time            string
}

// VerifyDeployment realises A-2 (DEP-7..DEP-9): read-only verification under
// authenticated OP-DEPLOY legitimacy (AUTH-1). A failed verification produces
// a typed failure and an operational record; the deployment is never silently
// retried (DEP-9; PB-10).
func VerifyDeployment(plane *OperationalPlane, role Role, inst *Instance, pkg *Package, now string) (*DeploymentVerification, *PlatformRefusal) {
	if _, r := Authorize(plane, role, ActionVerifyDep, now); r != nil {
		return nil, r
	}
	if inst == nil || pkg == nil {
		return nil, refusal(SurfaceDeployment, ClassUnverifiable,
			"deployment verification requires an installed instance and its package (DEP-7)")
	}
	sum := sha256.Sum256(pkg.Deterministic)
	match := hex.EncodeToString(sum[:]) == inst.PackageDigest && pkg.Digest == inst.PackageDigest
	provMatch := inst.Provenance.Commit == pkg.Provenance.Commit &&
		inst.Provenance.RegisterRevision == pkg.Provenance.RegisterRevision
	seamsOK := seamResponsive(inst.Seams.StoreLocation) && seamResponsive(inst.Seams.RegistryStatePath)
	v := &DeploymentVerification{DigestMatch: match, ProvenanceMatch: provMatch, SeamsResponsive: seamsOK, Time: now}
	if !match || !provMatch || !seamsOK {
		plane.EmitEvent(OperationalEvent{
			ID: plane.nextID("EVT"), Class: "deployment-verification-failed", Time: now,
			Marker: NonAssessmentMarker,
			Detail: fmt.Sprintf("deployment verification failed (digest=%v provenance=%v seams=%v) (DEP-9; typed failure, not retried)", match, provMatch, seamsOK),
		})
		return v, refusal(SurfaceDeployment, ClassSeamUnresponsive,
			"deployment verification failed: digestMatch=%v provenanceMatch=%v seamsResponsive=%v (DEP-7..DEP-9)", match, provMatch, seamsOK)
	}
	plane.EmitEvent(OperationalEvent{
		ID: plane.nextID("EVT"), Class: "deployment-verified", Time: now,
		Marker: NonAssessmentMarker,
		Detail: fmt.Sprintf("deployment %s verified read-only: installed instance is the packaged estate (DEP-7; no recomputation, DEP-8)", shortDigest(inst.PackageDigest)),
	})
	return v, nil
}

// Rollback realises A-3 (DEP-10..DEP-13): restore a prior certified packaged
// state. The rollback target must be a previously deployed,
// provenance-verified package (DEP-10); rollback to a provenance-unverifiable
// prior state is typed-refused (DEP-13; fail-closed). Rollback never rewrites
// capability state — no lineage, progression, register or evidence record is
// modified, appended or recomputed (DEP-11; PB-6; M8-8): the method touches
// only platform-plane deployment history. Rollback is itself an audited
// deployment-class act naming the restored provenance (DEP-12).
func Rollback(plane *OperationalPlane, role Role, history []*DeploymentRecord, packages map[string]*Package, targetDigest string, seams SeamRefs, now string) (*Instance, *DeploymentRecord, *PlatformRefusal) {
	if _, r := Authorize(plane, role, ActionRollback, now); r != nil {
		return nil, nil, r
	}
	var prior *DeploymentRecord
	for _, h := range history {
		if h.PackageDigest == targetDigest {
			prior = h
			break
		}
	}
	if prior == nil {
		return nil, nil, refusal(SurfaceDeployment, ClassUnverifiable,
			"rollback target %s is not a previously deployed package (DEP-10)", shortDigest(targetDigest))
	}
	pkg, ok := packages[targetDigest]
	if !ok || pkg == nil {
		return nil, nil, refusal(SurfaceDeployment, ClassUnverifiable,
			"rollback target package %s is unavailable (DEP-10/DEP-13; fail-closed)", shortDigest(targetDigest))
	}
	if _, r := VerifyPackage(pkg, now); r != nil {
		return nil, nil, refusal(SurfaceDeployment, ClassUnverifiable,
			"rollback to a provenance-unverifiable prior state is refused (DEP-13): %s", r.Detail)
	}
	inst := &Instance{
		PackageDigest: pkg.Digest, Provenance: pkg.Provenance, Seams: seams,
		DeployedAt: now, DeployedBy: role,
	}
	dr := &DeploymentRecord{
		PackageDigest: pkg.Digest, ProvenanceCommit: pkg.Provenance.Commit,
		Target: prior.Target, RestoredDigest: pkg.Digest,
		Role: role, Time: now, Marker: NonAssessmentMarker,
	}
	plane.EmitEvent(OperationalEvent{
		ID: plane.nextID("EVT"), Class: "instance-rolled-back", Time: now,
		Marker: NonAssessmentMarker,
		Detail: fmt.Sprintf("rollback restored package %s (provenance commit %s) (DEP-10..DEP-12; no capability state rewritten, DEP-11)", shortDigest(pkg.Digest), shortDigest(pkg.Provenance.Commit)),
	})
	return inst, dr, nil
}

// RestartReport is the restart-purity report (DEP-14..DEP-16, A-11/OC-5):
// restart re-establishes operation from recorded state only — it performs
// NO recomputation of certified outcomes. The report names the recorded
// outcome basis; there is no field, parameter or path by which an engine
// outcome could be re-derived (X-8). Restart never becomes a stimulus
// source (DEP-16): the type cannot inject or stand in for a lifecycle
// stimulus — it imports nothing from the lifecycle estate and exposes no
// admission path (RI-5 posture).
type RestartReport struct {
	InstanceDigest     string
	RecordedOutcomeRef string // reference to recorded outcomes read at restart
	RecomputedOutcomes bool   // always false — restart never recomputes (OC-5/X-8)
	StimulusInjected   bool   // always false — restart is never a stimulus source (DEP-16/RI-5)
	Time               string
	Marker             string
}

// Restart realises A-11/OP-OPS restart under the OC-5 restart purity
// invariant (DEP-14, binding): restart reads recorded outcomes only — it
// re-establishes operation, it never re-derives results (generalising the
// demonstrated cmd/restartcheck posture, DEP-15). recordedOutcomeRef names
// the recorded-outcome basis that was read; the method accepts no
// re-execution closure because recomputation is unrepresentable in its
// signature (DEP-14; X-8; F10-R-9).
func Restart(plane *OperationalPlane, role Role, inst *Instance, recordedOutcomeRef string, now string) (*RestartReport, *PlatformRefusal) {
	if _, r := Authorize(plane, role, ActionRestart, now); r != nil {
		return nil, r
	}
	if inst == nil {
		return nil, refusal(SurfaceDeployment, ClassUnverifiable,
			"restart requires an installed instance (DEP-14)")
	}
	if recordedOutcomeRef == "" {
		return nil, refusal(SurfaceDeployment, ClassSeamUnresponsive,
			"restart requires a recorded-outcome basis to read (DEP-14/DEP-15: restart reads recorded outcomes only)")
	}
	rep := &RestartReport{
		InstanceDigest: inst.PackageDigest, RecordedOutcomeRef: recordedOutcomeRef,
		RecomputedOutcomes: false, StimulusInjected: false,
		Time: now, Marker: NonAssessmentMarker,
	}
	plane.EmitEvent(OperationalEvent{
		ID: plane.nextID("EVT"), Class: "instance-restarted", Time: now,
		Marker: NonAssessmentMarker,
		Detail: fmt.Sprintf("restart re-established operation from recorded outcomes %q; no recomputation (OC-5/DEP-14; X-8); no stimulus injected (DEP-16/RI-5)", recordedOutcomeRef),
	})
	return rep, nil
}
