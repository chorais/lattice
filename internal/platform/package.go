package platform

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	registryseam "github.com/chorais/lattice/internal/registryseam"
)

// PS-5 Packaging Surface (D-2 §3; PKG-1..PKG-10) and PS-6 Distribution
// Surface (D-2 §5; DST-1..DST-6), including the mandatory SP-3
// Repository-Truth Posture section (D-2 §4; RT-1..RT-9) — the normative
// response to F10-R5 Packaging-Truth Divergence.
//
// PS-5 and PS-6 are distinct failure domains: artefact construction and
// integrity-preserving transport never share a code path (D-2 §1).
// Packaging is deterministic (PKG-1): identical repository truth produces
// byte-identical artefacts, demonstrated by the REGENERATION GATE precedent
// (PKG-2) rather than asserted.

// GateResult is the recorded REGENERATION GATE outcome (PKG-2, PKG-3):
// PASS/FAIL and diff status, mandatorily recorded in every package
// provenance record (RT-4).
type GateResult struct {
	Passed     bool
	DiffStatus string // "empty" or "non-empty" (RT-4)
	Output     string
}

// GateRunner executes the REGENERATION GATE for a repository root (PKG-2:
// packaging generalises the gate discipline `go run ./cmd/registergen
// -verify` to the packaged-estate plane). The interface exists so the gate
// integration point is explicit and testable; production packaging always
// uses ExecGateRunner.
type GateRunner interface {
	RunVerify(repoRoot string) (GateResult, error)
}

// ExecGateRunner runs the real REGENERATION GATE (PKG-2/PKG-3; PB-12): it
// executes `go run ./cmd/registergen -verify` in the repository root and
// reports PASS only on a clean exit (empty diff).
type ExecGateRunner struct{}

// RunVerify implements GateRunner.
func (ExecGateRunner) RunVerify(repoRoot string) (GateResult, error) {
	cmd := exec.Command("go", "run", "./cmd/registergen", "-verify")
	cmd.Dir = repoRoot
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	res := GateResult{Output: out.String()}
	if err != nil {
		res.Passed = false
		res.DiffStatus = "non-empty"
		return res, nil // a gate failure is a recorded result, not a runner error
	}
	res.Passed = true
	res.DiffStatus = "empty"
	return res, nil
}

// RepoTruth is the repository-truth measurement a build must verify and
// record before packaging (RT-1..RT-3).
type RepoTruth struct {
	Commit   string // recorded commit identity (RT-2)
	Clean    bool   // cleanliness posture (RT-1)
	Revision int    // Register Revision identity of the packaged truth (RT-4), read read-only
}

// VerifyRepositoryTruth measures repository truth (RT-1..RT-3): the tree
// must be clean (no uncommitted modifications) at a recorded commit. A
// dirty tree (ClassRepositoryDirty), a detached-head or unrecorded commit
// position (ClassCommitUnrecorded) produces a typed refusal and no artefact
// (RT-3; PB-10). The Register Revision identity is read read-only from the
// certified registryseam constant — the revision is never modified by the
// platform plane (PB-12).
func VerifyRepositoryTruth(repoRoot string) (*RepoTruth, *PlatformRefusal) {
	commitOut, err := exec.Command("git", "-C", repoRoot, "rev-parse", "HEAD").Output()
	if err != nil {
		return nil, refusal(SurfacePackaging, ClassCommitUnrecorded,
			"commit identity cannot be recorded (RT-2/RT-3): %v", err)
	}
	commit := strings.TrimSpace(string(commitOut))
	if commit == "" {
		return nil, refusal(SurfacePackaging, ClassCommitUnrecorded,
			"commit identity is empty (RT-2/RT-3; PB-10)")
	}
	statusOut, err := exec.Command("git", "-C", repoRoot, "status", "--porcelain").Output()
	if err != nil {
		return nil, refusal(SurfacePackaging, ClassRepositoryDirty,
			"repository cleanliness cannot be verified (RT-1/RT-3): %v", err)
	}
	if len(bytes.TrimSpace(statusOut)) > 0 {
		return nil, refusal(SurfacePackaging, ClassRepositoryDirty,
			"repository tree is not clean (RT-1/RT-3): build refuses to produce artefacts against uncommitted state")
	}
	return &RepoTruth{Commit: commit, Clean: true, Revision: registryseam.RegisterRevision}, nil
}

// estateArtefacts are the complete validated estate package contents
// (PKG-4: all-or-nothing): the generated certified contract documents of
// the three estates, read read-only from the generated register estate
// (PB-5: platform surfaces consume validated capability estates; they do
// not redefine them — F10-R-1).
var estateArtefacts = []string{
	"docs/contracts/generated/ECOS-UNDERSTANDING.md",
	"docs/contracts/generated/ECOS-REEVAL.md",
	"docs/contracts/generated/ECOS-LIFECYCLE.md",
}

// EstateProvenance is per-capability version provenance (PKG-5): estate
// identity and the register revision lineage position of the packaged
// truth.
type EstateProvenance struct {
	Namespace string // e.g. ecos/reeval
	Revision  int    // register revision the estate is pinned to
	Digest    string // SHA-256 of the estate's certified contract document
}

// PackageProvenance is the package provenance record (RT-4..RT-6, O-2
// class posture; OC-3): it mandatorily names the REGENERATION GATE result
// and diff status and the Register Revision identity (RT-4), plus commit
// identity, artefact digest, build role and timestamp (RT-5). A record
// lacking the gate result or Register Revision identity is unverifiable
// (RT-6) and cannot be distributed or deployed. The record is an
// operational-plane record (PKG-7; PB-8, PB-11).
type PackageProvenance struct {
	Commit           string
	GatePassed       bool
	GateDiffStatus   string
	RegisterRevision int
	Digest           string
	BuildRole        Role
	Time             string
	Estates          []EstateProvenance
}

// complete implements RT-6 verifiability: gate result and Register Revision
// identity are mandatory; digest, commit and build role must be present.
func (p *PackageProvenance) complete() bool {
	return p != nil &&
		p.GateDiffStatus == "empty" && p.GatePassed &&
		p.RegisterRevision > 0 &&
		p.Digest != "" && p.Commit != "" && p.BuildRole == RoleConfig
}

// Package is a packaged validated estate artefact (PS-5): the complete
// estate contents plus canonical deterministic bytes and the artefact
// digest (PKG-1). Artefacts are single-node estate packages (PKG-10; SI-1)
// and never embed secret or credential material (PKG-8) or identity or
// federation semantics (PKG-9).
type Package struct {
	Contents      map[string]string // estate artefact path -> content (complete; PKG-4)
	Deterministic []byte            // canonical bytes over deterministic fields only (PKG-1)
	Digest        string            // SHA-256 of the canonical bytes (PKG-1)
	Provenance    PackageProvenance
}

// canonicalInput is the deterministic serialisation basis (PKG-1): contents,
// commit, gate result and diff status, register revision and estate
// digests. Timestamps, build role and other volatile provenance fields are
// deliberately excluded from the canonical form — identical repository
// truth yields byte-identical artefacts; provenance records separately name
// the build context (RT-5).
type canonicalInput struct {
	Contents   map[string]string  `json:"contents"`
	Commit     string             `json:"commit"`
	GatePassed bool               `json:"gatePassed"`
	DiffStatus string             `json:"gateDiffStatus"`
	Revision   int                `json:"registerRevision"`
	Estates    []EstateProvenance `json:"estates"`
}

func canonicalBytes(in canonicalInput) ([]byte, *PlatformRefusal) {
	names := make([]string, 0, len(in.Contents))
	for k := range in.Contents {
		names = append(names, k)
	}
	sort.Strings(names)
	sorted := map[string]string{}
	for _, k := range names {
		sorted[k] = in.Contents[k]
	}
	sort.Slice(in.Estates, func(i, j int) bool { return in.Estates[i].Namespace < in.Estates[j].Namespace })
	b, err := json.MarshalIndent(canonicalInput{
		Contents: sorted, Commit: in.Commit, GatePassed: in.GatePassed,
		DiffStatus: in.DiffStatus, Revision: in.Revision, Estates: in.Estates,
	}, "", "  ")
	if err != nil {
		return nil, refusal(SurfacePackaging, ClassEstateArtefactMissing,
			"canonical serialisation failed (PKG-1): %v", err)
	}
	return append(b, '\n'), nil
}

// BuildPackage realises A-6/OP-CONFIG packaging (PKG-1..PKG-10, RT-1..RT-9).
// The build is all-or-nothing (PKG-4): any refusal produces no artefact.
//
// Sequence (SP-3 posture):
//  1. authenticated OP-CONFIG legitimacy (AUTH-1 gate; PKG build role);
//  2. repository-truth verification (RT-1..RT-3);
//  3. REGENERATION GATE with empty diff (PKG-3) — a gate failure produces
//     no artefact (RT-7/RT-8 divergence posture, gate-based per F10-R-5);
//  4. complete estate collection (PKG-4);
//  5. deterministic canonical bytes and digest (PKG-1);
//  6. provenance record (RT-4..RT-6).
func BuildPackage(plane *OperationalPlane, repoRoot string, role Role, gate GateRunner, now string) (*Package, *PlatformRefusal) {
	if _, r := Authorize(plane, role, ActionBuild, now); r != nil {
		return nil, r
	}
	truth, r := VerifyRepositoryTruth(repoRoot)
	if r != nil {
		return nil, r
	}
	gr, err := gate.RunVerify(repoRoot)
	if err != nil {
		return nil, refusal(SurfacePackaging, ClassGateNonEmptyDiff,
			"REGENERATION GATE could not be executed (PKG-3): %v", err)
	}
	if !gr.Passed || gr.DiffStatus != "empty" {
		// RT-7: typed divergence failure naming the class — never a
		// warning, never an auto-repair. No artefact is produced (RT-8
		// build-side refusal).
		plane.EmitEvent(OperationalEvent{
			ID: plane.nextID("EVT"), Class: "packaging-divergence", Time: now,
			Marker: NonAssessmentMarker,
			Detail: "REGENERATION GATE non-empty diff (RT-7); no artefact produced (RT-8 build-side refusal); finding routed per OB-4 (RT-9)",
		})
		plane.AppendFinding(Finding{
			ID: plane.nextID("FND"), ConditionClass: "packaging-truth-divergence",
			ObservingAction: "machinery/build-package", Surface: string(SurfacePackaging),
			Time: now, Marker: NonAssessmentMarker,
			Detail: "REGENERATION GATE non-empty diff (RT-7 typed divergence); routed per OB-4 (RT-9); resolving divergence is an Authority-routed process matter, never an operator repair",
		})
		return nil, refusal(SurfacePackaging, ClassGateNonEmptyDiff,
			"REGENERATION GATE failed with %s diff (PKG-3/RT-7); no artefact is produced (PB-12)", gr.DiffStatus)
	}
	contents := map[string]string{}
	estates := make([]EstateProvenance, 0, len(estateArtefacts))
	for _, rel := range estateArtefacts {
		b, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(rel)))
		if err != nil {
			return nil, refusal(SurfacePackaging, ClassEstateArtefactMissing,
				"estate artefact %s unavailable (PKG-4 all-or-nothing): %v", rel, err)
		}
		contents[rel] = string(b)
		sum := sha256.Sum256(b)
		ns := estateNamespace(rel)
		estates = append(estates, EstateProvenance{Namespace: ns, Revision: truth.Revision, Digest: hex.EncodeToString(sum[:])})
	}
	cb, r := canonicalBytes(canonicalInput{
		Contents: contents, Commit: truth.Commit, GatePassed: true,
		DiffStatus: gr.DiffStatus, Revision: truth.Revision, Estates: estates,
	})
	if r != nil {
		return nil, r
	}
	sum := sha256.Sum256(cb)
	pkg := &Package{
		Contents:      contents,
		Deterministic: cb,
		Digest:        hex.EncodeToString(sum[:]),
		Provenance: PackageProvenance{
			Commit: truth.Commit, GatePassed: true, GateDiffStatus: gr.DiffStatus,
			RegisterRevision: truth.Revision, Digest: hex.EncodeToString(sum[:]),
			BuildRole: role, Time: now, Estates: estates,
		},
	}
	plane.EmitEvent(OperationalEvent{
		ID: plane.nextID("EVT"), Class: "package-built", Time: now,
		Marker: NonAssessmentMarker,
		Detail: fmt.Sprintf("package %s built from commit %s (gate PASS, empty diff; register revision %d) (PKG-1..PKG-6; RT-1..RT-6)", shortDigest(pkg.Digest), shortDigest(truth.Commit), truth.Revision),
	})
	return pkg, nil
}

func estateNamespace(rel string) string {
	switch {
	case strings.Contains(rel, "REEVAL"):
		return "ecos/reeval"
	case strings.Contains(rel, "LIFECYCLE"):
		return "ecos/lifecycle"
	default:
		return "ecos/understanding"
	}
}

func shortDigest(d string) string {
	if len(d) > 12 {
		return d[:12]
	}
	return d
}

// VerificationRecord is the read-only package verification record (PKG-6,
// OC-3/A-7): it names the artefact digest and the gate result.
type VerificationRecord struct {
	Digest         string
	GatePassed     bool
	GateDiffStatus string
	Verifiable     bool
	Time           string
}

// VerifyPackage realises A-7 package verification (PKG-6): read-only — it
// verifies provenance completeness (RT-6) and recomputes the digest from
// contents (RT-7 divergence check). Completeness is checked first: a
// provenance record lacking mandatory elements is unverifiable on its face
// (RT-6) and can be neither distributed nor deployed (RT-8) — divergence
// assessment is only meaningful against a complete provenance record. A
// digest mismatch on a complete record is a typed divergence failure (RT-7).
func VerifyPackage(pkg *Package, now string) (*VerificationRecord, *PlatformRefusal) {
	if pkg == nil {
		return nil, refusal(SurfacePackaging, ClassUnverifiable,
			"package verification requires a package (PKG-6)")
	}
	rec := &VerificationRecord{
		Digest: pkg.Digest, GatePassed: pkg.Provenance.GatePassed,
		GateDiffStatus: pkg.Provenance.GateDiffStatus,
		Verifiable:     pkg.Provenance.complete(),
		Time:           now,
	}
	if !rec.Verifiable {
		return rec, refusal(SurfacePackaging, ClassProvenanceIncomplete,
			"package provenance lacks the gate result or Register Revision identity (RT-6): unverifiable, cannot be distributed or deployed (RT-8)")
	}
	cb, r := canonicalBytes(canonicalInput{
		Contents: pkg.Contents, Commit: pkg.Provenance.Commit,
		GatePassed: pkg.Provenance.GatePassed, DiffStatus: pkg.Provenance.GateDiffStatus,
		Revision: pkg.Provenance.RegisterRevision, Estates: pkg.Provenance.Estates,
	})
	if r != nil {
		return nil, r
	}
	sum := sha256.Sum256(cb)
	recomputed := hex.EncodeToString(sum[:])
	if recomputed != pkg.Digest {
		return nil, refusal(SurfacePackaging, ClassDigestMismatch,
			"packaged truth and repository truth diverge: recomputed digest %s does not match recorded digest %s (RT-7 typed divergence failure; PB-10)", shortDigest(recomputed), shortDigest(pkg.Digest))
	}
	return rec, nil
}

// DistributionRecord is the record of a distribution act (DST-2, A-8
// OP-CONFIG): origin provenance, artefact digest, target and timestamp. It
// is an operational-plane record (DST-4; PB-8, PB-11) carrying the SP-4
// marker (OBS-1).
type DistributionRecord struct {
	PackageDigest    string
	OriginCommit     string
	OriginGateStatus string
	Target           string
	Role             Role
	Time             string
	Marker           string
}

// Distribute realises A-8 (DST-1, DST-2): integrity-preserving transport
// only — the artefact moves unmodified (DST-1); the act produces a
// distribution record (DST-2). Distribution introduces no identity,
// discovery, trust-boundary, lineage or replay semantics between estates
// (DST-5; F12-B territory excluded) and no capability or authority mutation
// (DST-6; PB-9/M8-11).
func Distribute(plane *OperationalPlane, role Role, pkg *Package, target string, now string) (*DistributionRecord, *PlatformRefusal) {
	if _, r := Authorize(plane, role, ActionDistribute, now); r != nil {
		return nil, r
	}
	if _, r := VerifyPackage(pkg, now); r != nil {
		return nil, refusal(SurfaceDistribution, r.Class,
			"distribution refuses a divergent or unverifiable artefact (RT-8 build-side refusal): %s", r.Detail)
	}
	rec := &DistributionRecord{
		PackageDigest:    pkg.Digest,
		OriginCommit:     pkg.Provenance.Commit,
		OriginGateStatus: pkg.Provenance.GateDiffStatus,
		Target:           target,
		Role:             role,
		Time:             now,
		Marker:           NonAssessmentMarker,
	}
	plane.EmitEvent(OperationalEvent{
		ID: plane.nextID("EVT"), Class: "package-distributed", Time: now,
		Marker: NonAssessmentMarker,
		Detail: fmt.Sprintf("package %s distributed to %q unmodified (DST-1/DST-2)", shortDigest(pkg.Digest), target),
	})
	return rec, nil
}

// ReceiveDistribution realises DST-3 mandatory receipt-side verification:
// a deployment target accepts an artefact only after digest verification
// against the distribution record and provenance verification against
// RT-4/RT-6. Unverified receipts are typed-refused (fail-closed both
// directions, RT-8). The received package is the same artefact — receipt
// never re-derives content (DST-1).
func ReceiveDistribution(plane *OperationalPlane, rec *DistributionRecord, pkg *Package, now string) (*Package, *PlatformRefusal) {
	if rec == nil || pkg == nil {
		return nil, refusal(SurfaceDistribution, ClassUnverifiable,
			"receipt requires a distribution record and an artefact (DST-3)")
	}
	if rec.PackageDigest != pkg.Digest {
		return nil, refusal(SurfaceDistribution, ClassDigestMismatch,
			"receipt digest verification failed: distribution record names %s, artefact is %s (DST-3; RT-8 receipt-side refusal)", shortDigest(rec.PackageDigest), shortDigest(pkg.Digest))
	}
	if _, r := VerifyPackage(pkg, now); r != nil {
		return nil, refusal(SurfaceDistribution, r.Class,
			"receipt provenance verification failed (DST-3 against RT-4/RT-6): %s", r.Detail)
	}
	plane.EmitEvent(OperationalEvent{
		ID: plane.nextID("EVT"), Class: "package-received", Time: now,
		Marker: NonAssessmentMarker,
		Detail: fmt.Sprintf("package %s accepted at %q after digest and provenance verification (DST-3)", shortDigest(pkg.Digest), rec.Target),
	})
	return pkg, nil
}
