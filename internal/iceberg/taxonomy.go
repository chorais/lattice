package iceberg

// taxonomy.go — the preservation taxonomy of record (IPD-PD-2): Classes A–F
// (IPD-D1 §3), nine artefact kinds, per-class rehydration entitlements and
// replay tiers (IPD-D1 §5 matrix), policy levels PL-0..PL-3 (IPD-D3 §3) and
// rehydration classes RH-1..RH-5 (IPD-D4 §4). Classification is fail-closed:
// an unknown artefact kind is never classified by inference.

import (
	"github.com/chorais/lattice/internal/store"
)

// Class is a preservation taxonomy class of record (IPD-D1 §3).
type Class string

const (
	// ClassAuthorityAct: commission instruments, dispositions, ratifications,
	// tranche-boundary acts, preservation acts themselves. Preserve Forever.
	ClassAuthorityAct Class = "A"
	// ClassADR: accepted architecture decision records and their
	// supersession chains. Preserve Forever.
	ClassADR Class = "B"
	// ClassDetermination: programme determinations of record, accepted
	// doctrine statements. Preserve Forever.
	ClassDetermination Class = "C"
	// ClassRuntimeRecord: registry records, relationships, understandings,
	// tension artefacts. Preserve Conditioned.
	ClassRuntimeRecord Class = "D"
	// ClassEvidence: evidence corpora, replay provenance, audit outputs,
	// certification records. Preserve Conditioned.
	ClassEvidence Class = "E"
	// ClassDerived: candidate generations, rendered reports, query results.
	// Preserve Temporarily — regenerable from preserved inputs.
	ClassDerived Class = "F"
)

// PreservationStatus is the per-class preservation status (IPD-D1 §3).
type PreservationStatus string

const (
	StatusPreserveForever     PreservationStatus = "PRESERVE-FOREVER"
	StatusPreserveConditioned PreservationStatus = "PRESERVE-CONDITIONED"
	StatusPreserveTemporary   PreservationStatus = "PRESERVE-TEMPORARY"
)

// ArtefactKind is the nine-kind artefact inventory of record (IPD-D1 §5
// matrix rows plus the A/B/C instrument contents).
type ArtefactKind string

const (
	KindAuthorityAct   ArtefactKind = "authority-act"
	KindADR            ArtefactKind = "adr"
	KindDetermination  ArtefactKind = "determination"
	KindRegistryRecord ArtefactKind = "registry-record"
	KindRelationship   ArtefactKind = "relationship"
	KindUnderstanding  ArtefactKind = "understanding"
	KindTension        ArtefactKind = "tension"
	KindEvidence       ArtefactKind = "evidence"
	KindDerived        ArtefactKind = "derived"
)

// Classify maps an artefact kind to its preservation class of record.
// Unknown kinds fail closed (never inferred).
func Classify(kind ArtefactKind) (Class, error) {
	if p, err := ProfileOf(kind); err != nil {
		return "", err
	} else {
		return p.Class, nil
	}
}

// PolicyLevel is an archival policy level of record (IPD-D3 §3).
type PolicyLevel string

const (
	// PolicyLevelNotPreserved: not held as an artefact; lawful only for
	// Class F post-window (inputs remain preserved as Class E).
	PolicyLevelNotPreserved PolicyLevel = "PL-0"
	// PolicyLevelActive: live runtime state; Iceberg tracks obligations.
	PolicyLevelActive PolicyLevel = "PL-1"
	// PolicyLevelArchived: left operational service but fully present,
	// addressable by resolution, rehydratable on demand.
	PolicyLevelArchived PolicyLevel = "PL-2"
	// PolicyLevelDark: archived under restricted access (governance hold;
	// post-WS-S encrypted protected archival). Present, not freely readable.
	PolicyLevelDark PolicyLevel = "PL-3"
)

// rank orders the levels; PL-0 is the weakest posture.
func (l PolicyLevel) rank() int {
	switch l {
	case PolicyLevelNotPreserved:
		return 0
	case PolicyLevelActive:
		return 1
	case PolicyLevelArchived:
		return 2
	case PolicyLevelDark:
		return 3
	}
	return -1
}

// RehydrationClass is a rehydration class of record (IPD-D4 §4).
type RehydrationClass string

const (
	// RHCurrentState: recover the latest authoritative state of a chain.
	// Never serves superseded or retired content as current.
	RHCurrentState RehydrationClass = "RH-1"
	// RHHistoricalState: recover point-in-time state from revision chains.
	// Reconstruct State; cannot Restore without T1/T2.
	RHHistoricalState RehydrationClass = "RH-2"
	// RHReplay: recover sufficient state for deterministic replay of a
	// recorded act. Corruption fails explicitly (RAT-B2-F-1).
	RHReplay RehydrationClass = "RH-3"
	// RHEvidence: recover supporting evidence without recovering
	// operational state. Yields Reference State only.
	RHEvidence RehydrationClass = "RH-4"
	// RHLineage: recover causality chains. Discloses the chain; does not
	// re-execute it.
	RHLineage RehydrationClass = "RH-5"
)

// ReplayTier is a replay preservation tier of record (IPD-D7 §3).
type ReplayTier string

const (
	// RPPerpetual: equivalent preserved inputs → equivalent reconstructed
	// act, variance NONE, forever. Registry and Understanding replay floor.
	RPPerpetual ReplayTier = "RP-1"
	// RPCustodyWindow: deterministic replay for the life of the artefact's
	// active governance (Tension replay).
	RPCustodyWindow ReplayTier = "RP-2"
	// RPArchivalReference: no re-execution entitlement; citable and
	// disclosable (RH-4/RH-5), not replayable.
	RPArchivalReference ReplayTier = "RP-3"
	// RPNotObligated: regenerable Class F material; preserved Class E inputs
	// carry the traceability duty.
	RPNotObligated ReplayTier = "RP-4"
)

// StateKind distinguishes the four rehydration states of record (IPD-D4 §3)
// under the precedence discipline Reference → Replay → Reconstruct →
// Restore.
type StateKind string

const (
	StateReference   StateKind = "REFERENCE"
	StateReplay      StateKind = "REPLAY"
	StateReconstruct StateKind = "RECONSTRUCT"
	StateRestore     StateKind = "RESTORE"
)

// Profile is the classification profile of an artefact kind: class,
// preservation status, replay tier and lawful rehydration entitlements.
type Profile struct {
	Kind         ArtefactKind
	Class        Class
	Status       PreservationStatus
	ReplayTier   ReplayTier
	Entitlements []RehydrationClass
}

// ProfileOf returns the classification profile of record for a kind. The
// entitlements and tiers bind IPD-D1 §5; no entitlement exists that the
// matrix does not grant. Unknown kinds fail closed.
func ProfileOf(kind ArtefactKind) (Profile, error) {
	p, ok := profiles[kind]
	if !ok {
		return Profile{}, store.ET1(opIceberg, RuleTaxonomy, "kind",
			"artefact kind "+string(kind)+" is not a member of the preservation taxonomy of record (IPD-D1 §3); classification refused, never inferred")
	}
	return p, nil
}

// profiles is the per-kind classification table of record. Class A/B/C
// instruments disclose at RH-4/RH-5 (determination-level, not runtime
// replay — no instrument descends below RP-3, IPD-D7 §5). Registry,
// relationship and understanding records carry the RP-1 perpetual floor
// with RH-1..RH-3/RH-5; tension carries RP-2 custody-window replay; Class E
// evidence is RH-4 primary; Class F outputs are RH-5 lineage only — the
// inputs preserve (Class E), the outputs do not (IPD-D1 §4).
var profiles = map[ArtefactKind]Profile{
	KindAuthorityAct: {
		Kind: KindAuthorityAct, Class: ClassAuthorityAct,
		Status: StatusPreserveForever, ReplayTier: RPArchivalReference,
		Entitlements: []RehydrationClass{RHEvidence, RHLineage},
	},
	KindADR: {
		Kind: KindADR, Class: ClassADR,
		Status: StatusPreserveForever, ReplayTier: RPArchivalReference,
		Entitlements: []RehydrationClass{RHEvidence, RHLineage},
	},
	KindDetermination: {
		Kind: KindDetermination, Class: ClassDetermination,
		Status: StatusPreserveForever, ReplayTier: RPArchivalReference,
		Entitlements: []RehydrationClass{RHEvidence, RHLineage},
	},
	KindRegistryRecord: {
		Kind: KindRegistryRecord, Class: ClassRuntimeRecord,
		Status: StatusPreserveConditioned, ReplayTier: RPPerpetual,
		Entitlements: []RehydrationClass{RHCurrentState, RHHistoricalState, RHReplay, RHLineage},
	},
	KindRelationship: {
		Kind: KindRelationship, Class: ClassRuntimeRecord,
		Status: StatusPreserveConditioned, ReplayTier: RPPerpetual,
		Entitlements: []RehydrationClass{RHCurrentState, RHHistoricalState, RHReplay, RHLineage},
	},
	KindUnderstanding: {
		Kind: KindUnderstanding, Class: ClassRuntimeRecord,
		Status: StatusPreserveConditioned, ReplayTier: RPPerpetual,
		Entitlements: []RehydrationClass{RHCurrentState, RHHistoricalState, RHReplay, RHLineage},
	},
	KindTension: {
		Kind: KindTension, Class: ClassRuntimeRecord,
		Status: StatusPreserveConditioned, ReplayTier: RPCustodyWindow,
		Entitlements: []RehydrationClass{RHCurrentState, RHHistoricalState, RHLineage},
	},
	KindEvidence: {
		Kind: KindEvidence, Class: ClassEvidence,
		Status: StatusPreserveConditioned, ReplayTier: RPArchivalReference,
		Entitlements: []RehydrationClass{RHEvidence, RHLineage},
	},
	KindDerived: {
		Kind: KindDerived, Class: ClassDerived,
		Status: StatusPreserveTemporary, ReplayTier: RPNotObligated,
		Entitlements: []RehydrationClass{RHLineage},
	},
}

// registryBackedKinds are the artefact kinds whose preserved material lives
// in the Lattice operational store under a resolvable chain identity
// (Class D runtime records). Their rehydration resolves through Registry
// truth; all other kinds preserve their material in the catalogue itself.
var registryBackedKinds = map[ArtefactKind]bool{
	KindRegistryRecord: true,
	KindRelationship:   true,
	KindUnderstanding:  true,
	KindTension:        true,
}

// isRegistryBacked reports whether a kind's material is store-resident.
func isRegistryBacked(kind ArtefactKind) bool { return registryBackedKinds[kind] }

// canReachNotPreserved is the taxonomy's permanent floor: only Class F
// derived artefacts may reach PL-0, and only because their preserved Class E
// inputs carry the traceability duty (IPD-D3 §3; IPD-D1 §4). Nothing in
// Classes A/B/C/D/E is ever destroyed.
func canReachNotPreserved(class Class) bool { return class == ClassDerived }
