package operator

import (
	"fmt"
	"strconv"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
	"gopkg.in/yaml.v3"
)

// The four lifecycle object families commissioned for WS-14-C
// (ADDENDUM-01 object lifecycle requirement, F14-3B-D3..D6). Class ids are
// the declared register classes; the family command names map onto them.
const (
	ClassAssertion   = "FA-ASSERTION"
	ClassPerspective = "FA-PERSPECTIVE"
	ClassLens        = "FA-LENS"
	ClassEngram      = "FA-ENGRAM"
)

// SchemeForClass maps an operator family name (or full register class) to
// its declared register class. The register is never mutated (RM-12): the
// mapping is over declared classes only; an unknown family is refused.
func SchemeForClass(name string) (string, bool) {
	switch name {
	case "assertion", ClassAssertion:
		return ClassAssertion, true
	case "perspective", ClassPerspective:
		return ClassPerspective, true
	case "lens", ClassLens:
		return ClassLens, true
	case "engram", ClassEngram:
		return ClassEngram, true
	default:
		return "", false
	}
}

// CreateRequest carries the operator-supplied craft content for one
// lifecycle document.
type CreateRequest struct {
	// ID is the record identity (IR-1: the object's scalar Id).
	ID string
	// Statement (assertion), Purpose (perspective, lens) and Name (engram)
	// carry the family's primary content field.
	Statement string
	Purpose   string
	Name      string
	// PerspectiveRef and KnowledgeRef name the engram's perspective
	// contributor and source-knowledge references. Empty values fall back
	// to the reference-lattice placeholders retained from the certified
	// positive corpus (reference existence is not an admission concern;
	// dangling references are admitted, as the tombstone corpus proves).
	// The Understanding Event placeholder is NOT retained: DP-UE-E retired
	// it and DP-UE-F binds it (no Understanding Event = no Engram).
	PerspectiveRef string
	KnowledgeRef   string
	// UnderstandingEvent names the engram's Understanding Event reference
	// (the FA-UNDERSTANDING-EVENT record identity). It is mandatory for
	// engram craft (DP-UE-F: no Understanding Event = no Engram) and must
	// be a real event identity — the corpus placeholder is retired
	// (DP-UE-E) and refused on every craft path (WS-B-4 M-B4-6 runtime
	// cutover). Other families ignore it.
	UnderstandingEvent string
	// Confidence overrides the canonical confidence (assertion) or engram
	// confidence; empty uses the corpus default 0.86.
	Confidence string
}

// envelope is the WP-04 canonical interchange envelope.
type envelope struct {
	Revision int    `yaml:"revision"`
	Type     string `yaml:"type"`
	Object   any    `yaml:"object"`
}

// confidenceDefault is the canonical confidence retained from the certified
// positive corpus.
const confidenceDefault = "0.86"

func confidenceOf(requested string) (string, error) {
	if requested == "" {
		return confidenceDefault, nil
	}
	v, err := strconv.ParseFloat(requested, 64)
	if err != nil || v < 0 || v > 1 {
		return "", fmt.Errorf("operator: confidence %q is not a value in [0,1]", requested)
	}
	return requested, nil
}

// document renders an envelope deterministically (document order is the
// declared field order of the generated contract types).
func document(revision int, class string, object any) ([]byte, error) {
	data, err := yaml.Marshal(envelope{Revision: revision, Type: class, Object: object})
	if err != nil {
		return nil, fmt.Errorf("operator: craft %s: %w", class, err)
	}
	return data, nil
}

// CraftCreate crafts a create document for the requested family (AC-B3-1:
// lifecycle operations; SUPersedes carries no binding — a create starts a
// chain, it never supersedes). Revision is sourced from register authority
// (RM-3: sourced, never invented).
func CraftCreate(revision int, class string, r CreateRequest) ([]byte, error) {
	obj, err := craftObject(class, r)
	if err != nil {
		return nil, err
	}
	return document(revision, class, obj)
}

// CraftSuccessor crafts an update document: a successor record of the same
// class binding exactly one same-class predecessor through the declared
// Supersedes field (UPS-1). Only classes that declare the binding field can
// supersede (UPS-9); the caller must have verified that.
func CraftSuccessor(revision int, class string, r CreateRequest, successorID string, predecessor store.RecordRef) ([]byte, error) {
	obj, err := craftObject(class, r)
	if err != nil {
		return nil, err
	}
	assertion, ok := obj.(gen.Assertion)
	if !ok {
		return nil, fmt.Errorf("operator: class %s does not declare a Supersedes binding (UPS-9)", class)
	}
	assertion.Id = successorID
	assertion.Supersedes = []gen.RecordReference{{TargetClass: predecessor.Class, Identifier: predecessor.ID}}
	return document(revision, class, assertion)
}

// CraftTombstone crafts a retirement document: a full document of the
// carrier class whose Metadata carries the typed repository-retirement
// marker naming the target (DEL-1). The tombstone must not supersede
// (DEL-1) and its own identity must be unique. For engrams the caller
// supplies the target's own Understanding Event reference (session.Retire
// extracts it from the stored record): the tombstone carries the retired
// record's real event provenance, never the retired placeholder (DP-UE-E/F,
// WS-B-4 M-B4-6). Other families ignore the event reference.
func CraftTombstone(revision int, class, tombstoneID, targetID, understandingEvent string) ([]byte, error) {
	obj, err := craftObject(class, CreateRequest{ID: tombstoneID, UnderstandingEvent: understandingEvent})
	if err != nil {
		return nil, err
	}
	mark(obj, map[string]any{
		"target_class": class,
		"target_id":    targetID,
	})
	return document(revision, class, obj)
}

// mark sets the repository-retirement marker on a crafted object's
// Metadata mapping (path-layer convention, AQ-1 precedent).
func mark(obj any, marker map[string]any) {
	switch o := obj.(type) {
	case gen.Assertion:
		if o.Metadata == nil {
			o.Metadata = map[string]any{}
		}
		o.Metadata["repository-retirement"] = marker
	case gen.Perspective:
		if o.Metadata == nil {
			o.Metadata = map[string]any{}
		}
		o.Metadata["repository-retirement"] = marker
	case gen.Lens:
		if o.Metadata == nil {
			o.Metadata = map[string]any{}
		}
		o.Metadata["repository-retirement"] = marker
	case gen.Engram:
		if o.Metadata == nil {
			o.Metadata = map[string]any{}
		}
		o.Metadata["repository-retirement"] = marker
	case engramObject:
		if o.Metadata == nil {
			o.Metadata = map[string]any{}
		}
		o.Metadata["repository-retirement"] = marker
	}
}

// ref builds a record reference (no locator, no designation: the identity
// path is deterministic; locator/designation layers are additive and are
// not required for admission).
func ref(class, id string) gen.RecordReference {
	return gen.RecordReference{TargetClass: class, Identifier: id}
}

// engramObject mirrors the FA-ENGRAM contract surface with faithful field
// types: "Understanding Event" is a RecordReference mapping (ExactlyOne,
// typed FA-UNDERSTANDING-EVENT), which the generated Go struct types as a
// scalar string and therefore cannot round-trip. "Perspective Identity"
// (RecordReference, not ExactlyOne) is omitted when unset, matching the
// certified null-valued corpus posture.
type engramObject struct {
	Id                      string                `yaml:"Id"`
	Name                    string                `yaml:"Name"`
	Version                 string                `yaml:"Version"`
	PerspectiveIdentity     any                   `yaml:"Perspective Identity"`
	PerspectiveContributors []gen.RecordReference `yaml:"Perspective Contributors"`
	SourceKnowledge         []gen.RecordReference `yaml:"Source Knowledge"`
	UnderstandingEvent      gen.RecordReference   `yaml:"Understanding Event"`
	Provenance              map[string]any        `yaml:"Provenance"`
	Attribution             map[string]any        `yaml:"Attribution"`
	EngramConfidence        string                `yaml:"Engram Confidence"`
	EngramAcceptanceState   string                `yaml:"Engram Acceptance State"`
	Authority               map[string]any        `yaml:"Authority"`
	ApprovalState           string                `yaml:"Approval State"`
	PreservationMode        string                `yaml:"Preservation Mode"`
	Materialisation         string                `yaml:"Materialisation"`
	Reconstructability      string                `yaml:"Reconstructability"`
	Validity                string                `yaml:"Validity"`
	Lineage                 map[string]any        `yaml:"Lineage"`
	GeneratedAt             string                `yaml:"Generated At"`
	Metadata                map[string]any        `yaml:"Metadata"`
}

// craftObject crafts the family object with corpus-faithful defaults. Every
// declared field is present (the generated validator enforces the declared
// field set); declared-set fields that the operator does not supply carry
// the certified corpus defaults.
func craftObject(class string, r CreateRequest) (any, error) {
	switch class {
	case ClassAssertion:
		conf, err := confidenceOf(r.Confidence)
		if err != nil {
			return nil, err
		}
		statement := r.Statement
		if statement == "" {
			statement = "Operator-crafted assertion " + r.ID
		}
		return gen.Assertion{
			Id:                            r.ID,
			Statement:                     statement,
			FactStatus:                    "Evidenced",
			CanonicalConfidence:           conf,
			PerspectiveConfidenceProfiles: map[string]any{},
			Evidence:                      []gen.RecordReference{ref(ClassAssertion, r.ID+"-evidence-000")},
			Provenance:                    "Declared",
			Authority:                     map[string]any{"regime": "organisational", "authority_ref": "ECOS-F"},
			Behaviour:                     map[string]any{"profile": "default"},
			PerspectiveInterpretations:    []map[string]any{},
			DerivedFrom:                   []gen.RecordReference{},
			Supersedes:                    []gen.RecordReference{},
			Contradictions:                []gen.RecordReference{},
			Metadata:                      map[string]any{},
			VisibilityClassification:      "Standard",
		}, nil
	case ClassPerspective:
		purpose := r.Purpose
		if purpose == "" {
			purpose = "Operator-crafted perspective " + r.ID
		}
		return gen.Perspective{
			Id:              r.ID,
			Version:         "version",
			Purpose:         purpose,
			Configuration:   map[string]any{"note": "Configuration"},
			GovernanceRules: map[string]any{"note": "Governance Rules"},
			Scope:           map[string]any{"note": "Scope"},
			Lifecycle:       "Draft",
			Lineage:         map[string]any{},
			Metadata:        map[string]any{},
		}, nil
	case ClassLens:
		purpose := r.Purpose
		if purpose == "" {
			purpose = "Operator-crafted lens " + r.ID
		}
		return gen.Lens{
			Id:              r.ID,
			Version:         "version",
			Purpose:         purpose,
			Configuration:   map[string]any{"note": "Configuration"},
			GovernanceRules: map[string]any{"note": "Governance Rules"},
			Scope:           map[string]any{"note": "Scope"},
			Vocabulary:      []gen.RecordReference{},
			Lifecycle:       "Draft",
			Lineage:         map[string]any{},
			Metadata:        map[string]any{},
		}, nil
	case ClassEngram:
		conf, err := confidenceOf(r.Confidence)
		if err != nil {
			return nil, err
		}
		name := r.Name
		if name == "" {
			name = "Operator-crafted engram " + r.ID
		}
		perspective := r.PerspectiveRef
		if perspective == "" {
			perspective = "fa-perspective-000"
		}
		knowledge := r.KnowledgeRef
		if knowledge == "" {
			knowledge = "fa-assertion-000"
		}
		// DP-UE-E/DP-UE-F runtime cutover (WS-B-4 M-B4-6): the craft path
		// no longer emits the retired placeholder. An engram is only crafted
		// against a real Understanding Event identity.
		if r.UnderstandingEvent == understandingevent.PlaceholderIdentity {
			return nil, fmt.Errorf("operator: engram craft refuses the retired Understanding Event placeholder %q (DP-UE-E; WS-B-4 M-B4-6 cutover)", r.UnderstandingEvent)
		}
		if r.UnderstandingEvent == "" {
			return nil, fmt.Errorf("operator: engram craft requires an Understanding Event reference (DP-UE-F: no Understanding Event = no Engram)")
		}
		return engramObject{
			Id:                      r.ID,
			Name:                    name,
			Version:                 "version",
			PerspectiveContributors: []gen.RecordReference{ref(ClassPerspective, perspective)},
			SourceKnowledge:         []gen.RecordReference{ref(ClassAssertion, knowledge)},
			UnderstandingEvent:      ref("FA-UNDERSTANDING-EVENT", r.UnderstandingEvent),
			Provenance:              map[string]any{"note": "Provenance"},
			Attribution:             map[string]any{"note": "Attribution"},
			EngramConfidence:        conf,
			EngramAcceptanceState:   "engram-acceptance-state",
			Authority:               map[string]any{"note": "Authority"},
			ApprovalState:           "approval-state",
			PreservationMode:        "Mutable",
			Materialisation:         "transient",
			Reconstructability:      "rebuildable",
			Validity:                "Valid",
			Lineage:                 map[string]any{},
			GeneratedAt:             "2026-01-01T00:00:00Z",
			Metadata:                map[string]any{},
		}, nil
	default:
		return nil, fmt.Errorf("operator: family %q is not a lifecycle-realised class", class)
	}
}

// DeriveID derives a unique successor/tombstone identity for a chain:
// base, base-2, base-3, ... The existence function is consulted so the
// derived identity is refused-safe against the store's fail-closed
// duplicate discipline (IA-01 §9.3).
func DeriveID(base string, exists func(id string) (bool, error)) (string, error) {
	candidate := base
	for n := 2; ; n++ {
		present, err := exists(candidate)
		if err != nil {
			return "", fmt.Errorf("operator: derive identity %s: %w", candidate, err)
		}
		if !present {
			return candidate, nil
		}
		candidate = base + "-" + strconv.Itoa(n)
	}
}
