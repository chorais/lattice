package platform

import "fmt"

// RefusalClass is the typed class of a platform refusal (PB-10: fail-closed
// operations — every refusal names its class; no silent fallback, no
// degraded mode, no auto-repair exists anywhere in this package).
type RefusalClass string

const (
	// ClassUnknownKey — CFG-13(a): a key not present in the schema.
	ClassUnknownKey RefusalClass = "unknown-key"
	// ClassOutOfDomain — CFG-3/CFG-13(b): a value outside its declared domain.
	ClassOutOfDomain RefusalClass = "out-of-domain"
	// ClassUnknownSchemaVersion — CFG-2/CFG-13(c): unknown or unsupported
	// schema version.
	ClassUnknownSchemaVersion RefusalClass = "unknown-schema-version"
	// ClassMissingSchemaVersion — CFG-13(d): a document lacking schema
	// version identity.
	ClassMissingSchemaVersion RefusalClass = "missing-schema-version"
	// ClassFrozenKernel — CFG-13(e): a key referencing an F-kernel concern
	// (D-1 §3 frozen kernel; X-2).
	ClassFrozenKernel RefusalClass = "frozen-kernel"
	// ClassProvenanceAbsent — CFG-12/CFG-13(f): application of a validated
	// document whose provenance record is absent, incomplete or
	// unverifiable.
	ClassProvenanceAbsent RefusalClass = "provenance-absent"
	// ClassRepositoryDirty — RT-3: build against an unclean tree.
	ClassRepositoryDirty RefusalClass = "repository-dirty"
	// ClassCommitUnrecorded — RT-3: detached head or unrecorded commit
	// position.
	ClassCommitUnrecorded RefusalClass = "commit-unrecorded"
	// ClassGateNonEmptyDiff — PKG-3/RT-7: REGENERATION GATE failure
	// (non-empty diff); no artefact is produced (F10-R-5, gate-based).
	ClassGateNonEmptyDiff RefusalClass = "gate-nonempty-diff"
	// ClassEstateArtefactMissing — PKG-4: the complete validated estate is
	// not available; no partial artefact exists.
	ClassEstateArtefactMissing RefusalClass = "estate-artefact-missing"
	// ClassProvenanceIncomplete — RT-6: a provenance record lacking the
	// gate result or Register Revision identity; unverifiable.
	ClassProvenanceIncomplete RefusalClass = "provenance-incomplete"
	// ClassDigestMismatch — RT-7/DST-3: recomputed digest does not match
	// the recorded digest (typed divergence / receipt refusal).
	ClassDigestMismatch RefusalClass = "digest-mismatch"
	// ClassUnverifiable — DEP-2/DEP-13: deployment or rollback of an
	// unverifiable artefact (fail-closed both directions, RT-8).
	ClassUnverifiable RefusalClass = "unverifiable"
	// ClassSeamUnresponsive — DEP-7/DEP-9: a verified deployment whose
	// estate seam does not respond; typed failure, never silently retried.
	ClassSeamUnresponsive RefusalClass = "seam-unresponsive"
	// ClassUnauthenticated — AUTH-1/AUTH-3: no authenticated role
	// legitimacy for an administrative action.
	ClassUnauthenticated RefusalClass = "unauthenticated"
	// ClassRoleMismatch — AUTH-1/AUTH-3: the authenticated role is not the
	// role the action requires.
	ClassRoleMismatch RefusalClass = "role-mismatch"
	// ClassUnknownAction — AUTH-1: an action outside the closed catalogue
	// A-1..A-14.
	ClassUnknownAction RefusalClass = "unknown-action"
	// ClassMarkerAbsent — OBS-1: an operational/telemetry record emitted
	// without the SP-4 non-assessment marker; malformed, refused at
	// emission.
	ClassMarkerAbsent RefusalClass = "marker-absent"
	// ClassSecretMaterial — SEC-5/SEC-7/X-3: an attempt to place secret or
	// secret-derived material into a record, digest or artefact.
	ClassSecretMaterial RefusalClass = "secret-material"
	// ClassFindingUnactionable — OPS-14: an attempt to act on, resolve or
	// triage away an A-14 finding on the operator plane.
	ClassFindingUnactionable RefusalClass = "finding-unactionable"
)

// Surface names the platform surface raising a refusal (PS-1..PS-8).
type Surface string

const (
	SurfaceConfiguration  Surface = "PS-2 Configuration"
	SurfacePackaging      Surface = "PS-5 Packaging"
	SurfaceDistribution   Surface = "PS-6 Distribution"
	SurfaceDeployment     Surface = "PS-1 Deployment"
	SurfaceAuthentication Surface = "PS-3 Authentication"
	SurfaceSecrets        Surface = "PS-4 Secrets"
	SurfaceOperations     Surface = "PS-7 Operations"
	SurfaceObservability  Surface = "PS-8 Observability"
)

// PlatformRefusal is the typed refusal/failure type for the entire platform
// plane (PB-10). Refusals name the surface, the typed class and the detail;
// they never carry secret material (SEC-5: error surfaces never echo secret
// values) and never carry identity semantics (PB-3).
type PlatformRefusal struct {
	Surface Surface
	Class   RefusalClass
	Detail  string
}

// Error implements error.
func (r *PlatformRefusal) Error() string {
	return fmt.Sprintf("platform refusal [%s/%s]: %s", r.Surface, r.Class, r.Detail)
}

func refusal(s Surface, c RefusalClass, format string, args ...any) *PlatformRefusal {
	return &PlatformRefusal{Surface: s, Class: c, Detail: fmt.Sprintf(format, args...)}
}
