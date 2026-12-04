package operator

import (
	"fmt"
	"strconv"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/identity"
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
	// contributor and source-knowledge references. Both are mandatory on
	// engram craft: empty values are refused typed (WS-B-5 M-B5-5, F-MB25-A
	// determination Option B refuse-and-require, CA-25-2/CA-25-3) — the
	// certified corpus placeholders fa-perspective-000 / fa-assertion-000
	// are retired as craft defaults and the runtime never substitutes a
	// lineage-bearing reference (PI-1: explicit provenance or typed
	// refusal, no third path). Reference existence is not an admission
	// concern; dangling references are admitted, as the tombstone corpus
	// proves. The Understanding Event placeholder is NOT retained: DP-UE-E
	// retired it and DP-UE-F binds it (no Understanding Event = no Engram).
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
	// DP-ID-E attribution capture (WS-B-2 M-B2-2). Mandatory in full on
	// engram craft (the understanding artefact): RequestedBy/ExecutedBy/
	// ReviewedBy/ApprovedBy are the attribution roles; ProviderIdentity and
	// DeterminismProfile ride the document's Provenance mapping (DP-ID-C:
	// provider identity is provenance, never authority). Assertion,
	// perspective and lens craft ignore these fields — their attribution
	// linkage is a later WS-B-2 milestone. Tombstone craft is exempt
	// (retirement records are not interpretation-capable surfaces).
	RequestedBy        string
	ExecutedBy         string
	ReviewedBy         string
	ApprovedBy         string
	ProviderIdentity   string
	DeterminismProfile string
	// WS-B-5-D1 lens lineage: the consumptive Lens Chain copied from the
	// producing Understanding Event's declared chain. The runtime fills this
	// (Session.Create/Update resolve the event document); operators do not
	// supply lens provenance — it is copied, never invented (PI-1). Empty
	// when the event reference is unresolvable (FF-4: dangling references
	// are admitted and fail typed at use, never repaired proactively).
	LensChain []map[string]any
	// WS-B-5-D2 evidence carriage: operator-supplied provenance-grade
	// references and posture records. All optional; zero values render as
	// present-but-empty contract carriage (zero-or-more declared fields are
	// present at admission). References never embed (INV-1).
	EvidenceReferences  []gen.RecordReference
	SupportingArtefacts []gen.RecordReference
	InputProvenance     map[string]any
	SourceLineage       map[string]any
	// WS-B-5-D3 derived assertion candidate carriage (DG-04 DP-DA-E=A):
	// operator-supplied encapsulated candidates, materialised from Event
	// completion + Result into Engram construction inputs. Optional;
	// zero values render present-but-empty. Entries are structurally
	// validated at craft (validateDerivedAssertions) — the runtime never
	// fabricates, repairs or infers candidate content (PI-1).
	DerivedAssertions []map[string]any
	// WS-B-5-M3 understanding confidence carriage (DP-UE-D Option C; D13
	// DP-5=B): the consumptive copy of the producing Understanding Event's
	// authoritative Understanding Confidence. The runtime fills this
	// (Session.Create/Update resolve the event document); operators do not
	// supply it — it is copied verbatim, never invented, never repaired
	// (PI-1). Nil = Absent (ACM-1..6): a carried "0.0" is a judgement, never
	// absence. Distinct from Confidence (Engram Confidence, ADR-0122 D-5
	// Trust Metadata) and from candidate Producer Confidence Recommendation
	// (DP-DA-G). No additional confidence class is introduced.
	UnderstandingConfidence *string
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
	if _, err := identity.Declare(class, r.ID); err != nil {
		return nil, err
	}
	obj, err := craftObject(class, r)
	if err != nil {
		return nil, err
	}
	// No anonymous creation (WS-B-2 M-B2-2, DP-ID-E): the engram is an
	// interpretation-capable surface. The checks run after craftObject so
	// the DP-UE-E/DP-UE-F event preconditions keep their established
	// refusal precedence; the explicit-lineage-reference mandate (WS-B-5
	// M-B5-5, CA-25-2/3) follows the attribution mandate.
	if class == ClassEngram {
		if err := requireEngramAttribution(r); err != nil {
			return nil, err
		}
		if err := requireEngramLineageRefs(r); err != nil {
			return nil, err
		}
	}
	return document(revision, class, obj)
}

// CraftSuccessor crafts an update document: a successor record of the same
// class binding exactly one same-class predecessor through the declared
// Supersedes field (UPS-1). Only classes that declare the binding field can
// supersede (UPS-9); the caller must have verified that.
func CraftSuccessor(revision int, class string, r CreateRequest, successorID string, predecessor store.RecordRef) ([]byte, error) {
	// The successor identity overwrites r.Id below, so the declared identity
	// is successorID, not r.ID (WS-B-2 M-B2-1, DP-ID-A).
	if _, err := identity.Declare(class, successorID); err != nil {
		return nil, err
	}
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
// supplies the target's own recorded provenance references (session.Retire
// extracts them from the stored record): the Understanding Event reference
// (WS-B-4 M-B4-6 — the tombstone carries the retired record's real event
// provenance, never the retired placeholder, DP-UE-E/F) and, since the
// WS-B-5 M-B5-5 Option B cutover, the retired record's own Perspective
// Contributor and Source Knowledge references (CA-25-1: no runtime default
// — the tombstone preserves recorded provenance, never substitutes the
// retired corpus placeholders). Other families ignore the references.
func CraftTombstone(revision int, class, tombstoneID, targetID, understandingEvent, perspectiveRef, knowledgeRef string) ([]byte, error) {
	if _, err := identity.Declare(class, tombstoneID); err != nil {
		return nil, err
	}
	obj, err := craftObject(class, CreateRequest{
		ID:                 tombstoneID,
		UnderstandingEvent: understandingEvent,
		PerspectiveRef:     perspectiveRef,
		KnowledgeRef:       knowledgeRef,
	})
	if err != nil {
		return nil, err
	}
	// WS-B-5 M-B5-5 (CA-25-1): an engram tombstone carries the retired
	// record's own recorded provenance references (extracted by session.
	// Retire) — an empty extraction means the target record carries no
	// recorded lineage, which is refused rather than silently substituted.
	if class == ClassEngram && (strings.TrimSpace(perspectiveRef) == "" || strings.TrimSpace(knowledgeRef) == "") {
		return nil, store.ET1("engram-attribution", "", "Perspective Contributors",
			"engram tombstone requires the retired record's recorded PerspectiveRef "+
				"and KnowledgeRef: the certified defaults fa-perspective-000 / "+
				"fa-assertion-000 are retired and provenance is never substituted "+
				"(F-MB25-A determination, WS-B-5 M-B5-5, Option B refuse-and-require; CA-25-1)")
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

// nonNilStages/nonNilRefs/nonNilMap render zero-value WS-B-5-D1/D2 carriage
// as present-but-empty contract content: a declared zero-or-more field is
// present at admission (E-MISSING-REQUIRED), so absence is never rendered
// as a missing field.
func nonNilStages(stages []map[string]any) []map[string]any {
	if stages == nil {
		return []map[string]any{}
	}
	return stages
}

// validateDerivedAssertions structurally validates operator-supplied
// encapsulated Derived Assertion Candidate entries at engram craft time
// (WS-B-5-D3; DG-04 DP-DA-E=A). The declared candidate shape mirrors the
// register value_rule: Content, Status, producer confidence recommendation
// (optional; disclosed absence lawful — RAT-B5-2D-2) and provenance-grade
// Lineage (source Understanding Event and producer attribution required;
// evidence references optional). Refusals are typed ET-1 and disclose the
// failing requirement — nothing is repaired, defaulted or fabricated
// (PI-1; F-MB25-A lesson honoured: no silent provenance defaulting).
func validateDerivedAssertions(candidates []map[string]any) error {
	for i, c := range candidates {
		if c == nil {
			return store.ET1("craft", "FA-ENGRAM", "Derived Assertions",
				fmt.Sprintf("derived assertion candidate %d is not a mapping (WS-B-5-D3; DG-04 DP-DA-E)", i+1))
		}
		if !nonEmptyString(c["Content"]) {
			return store.ET1("craft", "FA-ENGRAM", "Derived Assertions",
				fmt.Sprintf("derived assertion candidate %d carries no declared Content (WS-B-5-D3)", i+1))
		}
		if !nonEmptyString(c["Status"]) {
			return store.ET1("craft", "FA-ENGRAM", "Derived Assertions",
				fmt.Sprintf("derived assertion candidate %d carries no candidate Status class (WS-B-5-D3)", i+1))
		}
		if rec, present := c["Producer Confidence Recommendation"]; present && !nonEmptyString(rec) {
			return store.ET1("craft", "FA-ENGRAM", "Derived Assertions",
				fmt.Sprintf("derived assertion candidate %d carries a malformed Producer Confidence Recommendation (present but empty; WS-B-5-D3; DP-DA-G)", i+1))
		}
		lineage, ok := c["Lineage"].(map[string]any)
		if !ok {
			return store.ET1("craft", "FA-ENGRAM", "Derived Assertions",
				fmt.Sprintf("derived assertion candidate %d carries no Lineage mapping (WS-B-5-D3; DP-DA-F mandatory lineage)", i+1))
		}
		if !nonEmptyString(lineage["Understanding Event"]) {
			return store.ET1("craft", "FA-ENGRAM", "Derived Assertions",
				fmt.Sprintf("derived assertion candidate %d carries no source Understanding Event lineage (WS-B-5-D3; RAT-B5-2D-1)", i+1))
		}
		if !nonEmptyString(lineage["Produced By"]) {
			return store.ET1("craft", "FA-ENGRAM", "Derived Assertions",
				fmt.Sprintf("derived assertion candidate %d carries no producer attribution (WS-B-5-D3; no anonymous derivation)", i+1))
		}
		if refs, present := lineage["Evidence References"]; present {
			list, ok := refs.([]any)
			if !ok {
				return store.ET1("craft", "FA-ENGRAM", "Derived Assertions",
					fmt.Sprintf("derived assertion candidate %d carries malformed evidence references (not a sequence; WS-B-5-D3)", i+1))
			}
			for j, r := range list {
				if _, ok := r.(map[string]any); !ok {
					return store.ET1("craft", "FA-ENGRAM", "Derived Assertions",
						fmt.Sprintf("derived assertion candidate %d evidence reference %d is not a mapping (INV-1; IR-3)", i+1, j+1))
				}
			}
		}
	}
	return nil
}

// nonEmptyString reports whether v carries a non-empty bounded scalar
// string value (whitespace-only values are absent, M-B2-3-F3 posture).
func nonEmptyString(v any) bool {
	s, ok := v.(string)
	return ok && strings.TrimSpace(s) != ""
}

func nonNilRefs(refs []gen.RecordReference) []gen.RecordReference {
	if refs == nil {
		return []gen.RecordReference{}
	}
	return refs
}

func nonNilMap(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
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
	LensChain               []map[string]any      `yaml:"Lens Chain"`
	EvidenceReferences      []gen.RecordReference `yaml:"Evidence References"`
	SupportingArtefacts     []gen.RecordReference `yaml:"Supporting Artefacts"`
	InputProvenance         map[string]any        `yaml:"Input Provenance"`
	SourceLineage           map[string]any        `yaml:"Source Lineage"`
	DerivedAssertions       []map[string]any      `yaml:"Derived Assertions"`
	UnderstandingConfidence *string               `yaml:"Understanding Confidence"`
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
		knowledge := r.KnowledgeRef
		perspective := r.PerspectiveRef
		// DP-UE-E/DP-UE-F runtime cutover (WS-B-4 M-B4-6): the craft path
		// no longer emits the retired placeholder. An engram is only crafted
		// against a real Understanding Event identity.
		if r.UnderstandingEvent == understandingevent.PlaceholderIdentity {
			return nil, fmt.Errorf("operator: engram craft refuses the retired Understanding Event placeholder %q (DP-UE-E; WS-B-4 M-B4-6 cutover)", r.UnderstandingEvent)
		}
		if r.UnderstandingEvent == "" {
			return nil, fmt.Errorf("operator: engram craft requires an Understanding Event reference (DP-UE-F: no Understanding Event = no Engram)")
		}
		// WS-B-5-D3 (M-B5-2): encapsulated Derived Assertion Candidates are
		// structurally validated at craft — the runtime never fabricates,
		// repairs or infers candidate content or lineage (PI-1); an
		// incomplete candidate is a fabrication attempt and is refused
		// typed (RAT-B5-2F-1).
		if err := validateDerivedAssertions(r.DerivedAssertions); err != nil {
			return nil, err
		}
		// DP-ID-E attribution capture (WS-B-2 M-B2-2): an attribution-bearing
		// craft renders the full set — the four roles into Attribution,
		// provider identity and determinism profile into Provenance. A
		// partially-filled set is refused (all-or-nothing carriage, ER-A4).
		attribution := map[string]any{"note": "Attribution"}
		provenance := map[string]any{"note": "Provenance"}
		if carriesAttribution(r) {
			a, err := attributionOf(r)
			if err != nil {
				return nil, err
			}
			prov, err := craftProvenanceOf(r)
			if err != nil {
				return nil, err
			}
			attribution = a.Record()
			provenance = prov
		}
		return engramObject{
			Id:                      r.ID,
			Name:                    name,
			Version:                 "version",
			PerspectiveContributors: []gen.RecordReference{ref(ClassPerspective, perspective)},
			SourceKnowledge:         []gen.RecordReference{ref(ClassAssertion, knowledge)},
			UnderstandingEvent:      ref("FA-UNDERSTANDING-EVENT", r.UnderstandingEvent),
			// WS-B-5-D1/D2: the lens chain arrives consumptively from the
			// producing event (session-resolved); evidence carriage is
			// operator-supplied. Zero values render as present-but-empty
			// sequences/mappings — declared zero-or-more fields are present
			// at admission, never absent.
			LensChain:           nonNilStages(r.LensChain),
			EvidenceReferences:  nonNilRefs(r.EvidenceReferences),
			SupportingArtefacts: nonNilRefs(r.SupportingArtefacts),
			InputProvenance:     nonNilMap(r.InputProvenance),
			SourceLineage:       nonNilMap(r.SourceLineage),
			DerivedAssertions:   nonNilStages(r.DerivedAssertions),
			// WS-B-5-M3: the consumptive Understanding Confidence copy is
			// runtime-resolved from the producing event before craft; nil
			// renders as a present-but-null disclosed absence (zero-or-one
			// required field), never a fabricated value.
			UnderstandingConfidence: r.UnderstandingConfidence,
			Provenance:              provenance,
			Attribution:             attribution,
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
