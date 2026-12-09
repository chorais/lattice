package operator

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/chorais/lattice/internal/confidence"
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
	// WS-B-3 M-B3-1 (AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01): the declared
	// governance role record class. Role surfaces live in the operator
	// plane; the DM-9 access-path package set is untouched (AC-B3-5).
	ClassGovernanceRole = "FB-GOVERNANCE-ROLE"
	// WS-B-3 M-B3-2 (AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01 ADDENDUM-02):
	// the attributed role assignment record class — the transformation of
	// declared governance vocabulary into attributed governance facts
	// (BP-2/2A/2B). Assignment surfaces live in the operator plane too;
	// the DM-9 access-path package set remains untouched (AC-B3-2-10).
	ClassGovernanceRoleAssignment = "FB-GOVERNANCE-ROLE-ASSIGNMENT"
	// WS-B-3 M-B3-3 (AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01 ADDENDUM-03):
	// the authority binding record class — which declared governance role may
	// perform which operation, and nothing more (ADDENDUM-03 §4). The binding
	// is a governance constraint (Authority = Governance Evaluation), never a
	// credential, capability token, permission grant, authentication record
	// or trust verdict (INV-3); binding surfaces live in the operator plane
	// and the DM-9 access-path package set remains untouched (AC-B3-3-10).
	ClassGovernanceAuthorityBinding = "FB-GOVERNANCE-AUTHORITY-BINDING"
	// WS-B-3 M-B3-4 (AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01 ADDENDUM-04):
	// the operation permission record class — the final foundational element
	// of the Option-C chain Role → Role Assignment → Authority Binding →
	// Operation Permission. A permission answers May this assigned role
	// participate in this governance operation? and nothing more: it attaches
	// to operations, never meaning, and is never credential-based,
	// session-based or authentication-based (ADDENDUM-04 §3/§4). Permission
	// surfaces live in the operator plane; the DM-9 access-path package set
	// remains untouched (AC-B3-4-10).
	ClassGovernanceOperationPermission = "FB-GOVERNANCE-OPERATION-PERMISSION"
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
	case "role", ClassGovernanceRole:
		return ClassGovernanceRole, true
	case "role-assignment", ClassGovernanceRoleAssignment:
		return ClassGovernanceRoleAssignment, true
	case "authority-binding", ClassGovernanceAuthorityBinding:
		return ClassGovernanceAuthorityBinding, true
	case "operation-permission", ClassGovernanceOperationPermission:
		return ClassGovernanceOperationPermission, true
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
	// PC-02 assertion-level perspective confidence profiles (EXECUTION-01
	// §6; ADDENDUM-01 §2/§4): perspective-keyed profiles carrying the four
	// independent dimensions of record (Confidence Value, Confidence Family,
	// Evidence Basis, Knowledge Status) — declared, never derived, never
	// collapsed (ADDENDUM-02 §6; CFV-1..3). Optional-means-optional: nil
	// leaves the generated contract surface as the recorded empty map
	// (every recorded digest unchanged); a declared mapping is validated
	// fail-closed against the closed surface of record at craft
	// (confidence.NormaliseProfiles — CONFIDENCE FAILURE otherwise) and
	// materialises as typed profile structs inside the contract map.
	PerspectiveConfidenceProfiles map[string]confidence.Profile
	// PIR-D5 assertion-level perspective interpretations (PIR-D5 typed
	// contract; ratified by AUTHORITY-ECOS-F-15-LRV-GOVERNANCE-DISPOSITION-01
	// §2/§7): perspective interpretations carrying the four closed fields of
	// record (Perspective, Class, Rationale, Evidence Basis) with the class
	// drawn from the ratified eight-class vocabulary (Literal, Allegorical,
	// Instrumental, Narrative, Doctrinal, Empirical, Theoretical, Contested).
	// Optional-means-optional: nil leaves the generated contract surface as
	// the recorded empty slice (every recorded digest unchanged); a declared
	// slice is validated fail-closed against the closed surface of record at
	// craft (confidence.NormaliseInterpretations — CONFIDENCE FAILURE
	// otherwise) and materialises as validated canonical StructuredRecords in
	// the contract slice.
	PerspectiveInterpretations []confidence.Interpretation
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
	// never absence. Distinct from Confidence (Engram Confidence, ADR-0122 D-5
	// Trust Metadata) and from candidate Producer Confidence Recommendation
	// (DP-DA-G). No additional confidence class is introduced.
	UnderstandingConfidence *string
	// WS-B-3 M-B3-1 declared role carriage (BP-1): Role names the declared
	// governance role from the closed ADR-0124 role model set (F:7 §5) —
	// declared vocabulary, never a credential, never an authority grant
	// (AC-B3-9). DeclaredBasis names the declaration's governing basis (a
	// declaration without a recorded basis would be an unattributed
	// governance act). DeclaredAt grounds the declared posture (recorded,
	// never ambient; ADR-0136 D-11); empty uses the canonical corpus
	// instant (deterministic craft: the runtime never injects wall-clock
	// time). Only role-class craft consults these fields; all other
	// families ignore them. Role craft carries no attribution mandate:
	// roles are declared, not issued, and attribution is M-B3-2 assignment
	// scope (AC-B3-9 — authority and attribution remain separable).
	Role          string
	DeclaredBasis map[string]any
	DeclaredAt    string
	// WS-B-3 M-B3-2 role assignment carriage (BP-2/2A/2B): RoleRef names the
	// declared role record identity the assignment binds to (assignment
	// lineage: Declaration → Assignment reconstructable from persisted
	// records alone, BP-2B; AC-B3-2-9). The reference must resolve to an
	// ACTIVE declared role record whose declared Role equals the assignment
	// Role (role consistency, AC-B3-2-5) — missing, retired and divergent
	// references are refused typed (FF-4 typed-refusal posture at the
	// creation surface). Assignee is the declared identity of the principal
	// holding the role (who received); AssignedBy is the declared identity
	// of the assigning actor (who assigned — provenance attribution, never
	// an authority grant, never an authentication record); AssignmentBasis
	// records why the role was assigned and on what governing basis.
	// AssignedAt grounds the recorded posture (ADR-0136 D-11); empty uses
	// the canonical corpus instant (deterministic craft, never wall-clock).
	// Assignment records carry attribution — unlike declared role records
	// (M-B3-1), attribution is the assignment's substance (BP-2A).
	RoleRef         string
	Assignee        string
	AssignedBy      string
	AssignedAt      string
	AssignmentBasis map[string]any
	// WS-B-3 M-B3-3 authority binding carriage (ADDENDUM-03; BP-3): Operation
	// names the governed operation from the closed ADDENDUM-03 §6 catalogue
	// (transcribed verbatim into the contract enum); BoundBy is the declared
	// identity of the binding actor — provenance attribution of who declared
	// the binding, never an authority grant, never an authentication record
	// (AC-B3-3-5); BindingBasis records the governing determination under
	// which the role is bound to the operation (authority exists only after
	// governance evaluation, ADDENDUM-03 §3). BoundAt grounds the recorded
	// posture (ADR-0136 D-11); empty uses the canonical corpus instant
	// (deterministic craft, never wall-clock). Binding records carry no
	// provider-identity or confidence surface: provider identity never
	// becomes authority (AC-B3-3-7, RAT-B3-3F-1) and confidence never becomes
	// authority (AC-B3-3-8, RAT-B3-3F-2) — both are refused typed on the
	// binding craft path (INV-3/INV-4).
	Operation    string
	BoundBy      string
	BoundAt      string
	BindingBasis map[string]any
	// WS-B-3 M-B3-4 operation permission carriage (ADDENDUM-04; BP-3): the
	// permission realises the referenced authority binding — BindingRef names
	// the FB-GOVERNANCE-AUTHORITY-BINDING record the permission attaches to
	// (binding-permission consistency, AC-B3-4-4: the binding's Role and
	// Operation must equal the permission's, enforced at the session guard).
	// PermittedBy is the declared identity of the permission actor — provenance
	// attribution of who declared the permission, never an authority grant,
	// never an authentication record (AC-B3-4-8). PermissionBasis records the
	// governing determination under which the role is permitted to participate
	// in the operation (the permission records a governance evaluation,
	// ADDENDUM-04 §4). PermittedAt grounds the recorded posture (ADR-0136
	// D-11); empty uses the canonical corpus instant (deterministic craft,
	// never wall-clock). RoleRef, Role and Operation are reused from the
	// binding carriage above. Permission records carry no provider-identity or
	// confidence surface: provider identity never becomes authority (INV-4,
	// RAT-B3-4F-5 lineage) and confidence never becomes authority
	// (AC-B3-4-6, RAT-B3-4F-1) — both are refused typed on the permission
	// craft path. A permission never grants authority directly: authority
	// remains governance-evaluated through the binding chain, and the record
	// carries no authority-grant surface (INV-4; ADDENDUM-04 §11 RAT-B3-4F-5).
	PermittedBy     string
	PermittedAt     string
	PermissionBasis map[string]any
	BindingRef      string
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
	case gen.GovernanceRole:
		if o.Metadata == nil {
			o.Metadata = map[string]any{}
		}
		o.Metadata["repository-retirement"] = marker
	case gen.GovernanceRoleAssignment:
		if o.Metadata == nil {
			o.Metadata = map[string]any{}
		}
		o.Metadata["repository-retirement"] = marker
	case roleAssignmentObject:
		if o.Metadata == nil {
			o.Metadata = map[string]any{}
		}
		o.Metadata["repository-retirement"] = marker
	case authorityBindingObject:
		if o.Metadata == nil {
			o.Metadata = map[string]any{}
		}
		o.Metadata["repository-retirement"] = marker
	case operationPermissionObject:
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

// governanceRoles is the closed declared role set (ADR-0124 role model,
// F:7 §5, transcribed verbatim; WS-B-3 BP-1). No new role may be introduced
// by any consumer.
var governanceRoles = []string{
	"Knowledge Curator",
	"Reviewer",
	"Approver",
	"Collection Owner",
	"Governance Officer",
	"Administrator",
}

// declaredRoleCanonicalInstant is the canonical corpus instant used when the
// operator does not supply Declared At (deterministic craft: the runtime
// never injects wall-clock time; same posture as the engram Generated At
// default).
const declaredRoleCanonicalInstant = "2026-01-01T00:00:00Z"

// craftGovernanceRole crafts the declared role object (WS-B-3 M-B3-1, BP-1).
// The refusals are typed ET-1 and fail closed: an unknown role name, an
// absent declared basis and an empty declared identity are fabrication
// attempts against the declaration discipline, never repairable — the
// runtime never invents a role, a basis or a declaration posture (PI-1).
func craftGovernanceRole(r CreateRequest) (gen.GovernanceRole, error) {
	if strings.TrimSpace(r.Role) == "" {
		return gen.GovernanceRole{}, store.ET1("craft", ClassGovernanceRole, "Role",
			"declared role record carries no Role: roles are declared, never issued "+
				"(WS-B-3 BP-1; AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01, M-B3-1)")
	}
	known := false
	for _, role := range governanceRoles {
		if r.Role == role {
			known = true
			break
		}
	}
	if !known {
		return gen.GovernanceRole{}, store.ET1("craft", ClassGovernanceRole, "Role",
			"role "+strconv.Quote(r.Role)+" is not a member of the closed ADR-0124 role "+
				"model set (F:7 §5): the taxonomy is closed and no new role may be "+
				"introduced (WS-B-3 BP-1; E-ENUM-MEMBERSHIP posture)")
	}
	if len(r.DeclaredBasis) == 0 {
		return gen.GovernanceRole{}, store.ET1("craft", ClassGovernanceRole, "Declared Basis",
			"declared role record carries no Declared Basis: a declaration without a "+
				"recorded basis is an unattributed governance act and is refused "+
				"(WS-B-3 BP-1; ADR-0136 D-3/D-11 recorded-posture doctrine)")
	}
	declaredAt := r.DeclaredAt
	if declaredAt == "" {
		declaredAt = declaredRoleCanonicalInstant
	}
	return gen.GovernanceRole{
		Id:            r.ID,
		Role:          r.Role,
		DeclaredBasis: r.DeclaredBasis,
		DeclaredAt:    declaredAt,
		Metadata:      map[string]any{},
	}, nil
}

// roleAssignmentObject mirrors the FB-GOVERNANCE-ROLE-ASSIGNMENT contract
// surface with faithful field types: "Declared Role" is a RecordReference
// mapping (ExactlyOne, typed FB-GOVERNANCE-ROLE), which the generated Go
// struct types as a scalar string and therefore cannot round-trip (same
// generated-type posture as the engramObject precedent).
type roleAssignmentObject struct {
	Id              string              `yaml:"Id"`
	Role            string              `yaml:"Role"`
	DeclaredRole    gen.RecordReference `yaml:"Declared Role"`
	Assignee        string              `yaml:"Assignee"`
	AssignedBy      string              `yaml:"Assigned By"`
	AssignedAt      string              `yaml:"Assigned At"`
	AssignmentBasis map[string]any      `yaml:"Assignment Basis"`
	Metadata        map[string]any      `yaml:"Metadata"`
}

// craftGovernanceRoleAssignment crafts the role assignment record (WS-B-3
// M-B3-2; AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01 ADDENDUM-02, BP-2/2A/2B).
// An assignment is an attributed governance fact: it must name who assigned,
// who received, why and on what basis — every missing attribution surface is
// refused typed, never defaulted (the runtime never invents an actor, a
// recipient or a governing basis; PI-1). The assigned Role must be a member
// of the closed ADR-0124 role model set (BP-1 vocabulary; E-ENUM-MEMBERSHIP).
// Reference existence, chain state and role consistency against the declared
// role record are verified at the session boundary (roleAssignmentGuard);
// this hop refuses only absent carriage.
func craftGovernanceRoleAssignment(r CreateRequest) (roleAssignmentObject, error) {
	if strings.TrimSpace(r.Role) == "" {
		return roleAssignmentObject{}, store.ET1("craft", ClassGovernanceRoleAssignment, "Role",
			"role assignment carries no Role: an assignment binds a declared governance "+
				"role and cannot exist without one (WS-B-3 BP-2; M-B3-2)")
	}
	known := false
	for _, role := range governanceRoles {
		if r.Role == role {
			known = true
			break
		}
	}
	if !known {
		return roleAssignmentObject{}, store.ET1("craft", ClassGovernanceRoleAssignment, "Role",
			"assigned role "+strconv.Quote(r.Role)+" is not a member of the closed ADR-0124 role "+
				"model set (F:7 §5): assignments may only bind declared vocabulary and no new role may "+
				"be introduced by any consumer (WS-B-3 BP-1; E-ENUM-MEMBERSHIP posture)")
	}
	if strings.TrimSpace(r.Assignee) == "" {
		return roleAssignmentObject{}, store.ET1("craft", ClassGovernanceRoleAssignment, "Assignee",
			"role assignment carries no Assignee: an assignment without a recorded recipient is not "+
				"an attributable governance fact (WS-B-3 BP-2A, AC-B3-2-1; M-B3-2)")
	}
	if strings.TrimSpace(r.AssignedBy) == "" {
		return roleAssignmentObject{}, store.ET1("craft", ClassGovernanceRoleAssignment, "Assigned By",
			"role assignment carries no Assigned By: an assignment without a recorded assigning actor "+
				"is an unattributed governance act and is refused (WS-B-3 BP-2A, AC-B3-2-1; M-B3-2)")
	}
	if len(r.AssignmentBasis) == 0 {
		return roleAssignmentObject{}, store.ET1("craft", ClassGovernanceRoleAssignment, "Assignment Basis",
			"role assignment carries no Assignment Basis: an assignment without a recorded governing "+
				"basis cannot answer why the role was assigned (WS-B-3 BP-2B; ADR-0136 D-3/D-11 "+
				"recorded-posture doctrine)")
	}
	if strings.TrimSpace(r.RoleRef) == "" {
		return roleAssignmentObject{}, store.ET1("craft", ClassGovernanceRoleAssignment, "Declared Role",
			"role assignment carries no Declared Role reference: assignment lineage "+
				"(Declaration → Assignment) must be reconstructable from persisted records alone "+
				"(WS-B-3 BP-2B, AC-B3-2-9; M-B3-2)")
	}
	assignedAt := r.AssignedAt
	if assignedAt == "" {
		assignedAt = declaredRoleCanonicalInstant
	}
	return roleAssignmentObject{
		Id:              r.ID,
		Role:            r.Role,
		DeclaredRole:    ref(ClassGovernanceRole, r.RoleRef),
		Assignee:        r.Assignee,
		AssignedBy:      r.AssignedBy,
		AssignedAt:      assignedAt,
		AssignmentBasis: nonNilMap(r.AssignmentBasis),
		Metadata:        map[string]any{},
	}, nil
}

// governanceOperations is the closed operation catalogue of
// AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01 ADDENDUM-03 §6, transcribed
// verbatim (Governance Operations · Runtime Operations · Administrative
// Operations). The catalogue is closed: bindings may only bind declared
// operations and no new operation may be introduced by any consumer
// (E-ENUM-MEMBERSHIP posture). The operation's declared category is carried
// by this catalogue and the governance operation review record, never
// re-declared per binding (contract field derivation).
var governanceOperations = []string{
	"Review", "Approve", "Promote", "Reject", "Retire", "Escalate",
	"Create Event", "Create Candidate", "Create Engram Candidate",
	"Replay", "Re-Evaluate",
	"Role Assignment", "Role Revocation", "Role Retirement",
}

// authorityBindingObject mirrors the FB-GOVERNANCE-AUTHORITY-BINDING contract
// surface with faithful field types: "Declared Role" is a RecordReference
// mapping (ExactlyOne, typed FB-GOVERNANCE-ROLE), which the generated Go
// struct types as a scalar string and therefore cannot round-trip (same
// generated-type posture as the engramObject and roleAssignmentObject
// precedents).
type authorityBindingObject struct {
	Id           string              `yaml:"Id"`
	Role         string              `yaml:"Role"`
	DeclaredRole gen.RecordReference `yaml:"Declared Role"`
	Operation    string              `yaml:"Operation"`
	BoundBy      string              `yaml:"Bound By"`
	BoundAt      string              `yaml:"Bound At"`
	BindingBasis map[string]any      `yaml:"Binding Basis"`
	Metadata     map[string]any      `yaml:"Metadata"`
}

// craftGovernanceAuthorityBinding crafts the authority binding record
// (WS-B-3 M-B3-3; AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01 ADDENDUM-03).
// A binding is a governance constraint: it records which declared role may
// perform which operation after governance evaluation, and nothing more
// (ADDENDUM-03 §4). Every missing carriage surface is refused typed, never
// defaulted (the runtime never invents a role, an operation, a binding
// actor or a governing basis; PI-1). The bound Role must be a member of the
// closed ADR-0124 role set and the Operation a member of the closed §6
// catalogue (INV-2, E-ENUM-MEMBERSHIP). Provider identity and confidence
// are refused outright on the binding path: provider identity never becomes
// authority (AC-B3-3-7, RAT-B3-3F-1) and confidence never becomes authority
// (AC-B3-3-8, RAT-B3-3F-2) — a binding carrying either surface would be an
// authority leak (INV-3/INV-4). Reference existence, chain state and role
// consistency against the declared role record are verified at the session
// boundary (authorityBindingGuard); this hop refuses only absent carriage.
func craftGovernanceAuthorityBinding(r CreateRequest) (authorityBindingObject, error) {
	if strings.TrimSpace(r.Role) == "" {
		return authorityBindingObject{}, store.ET1("craft", ClassGovernanceAuthorityBinding, "Role",
			"authority binding carries no Role: a binding binds a declared governance "+
				"role and cannot exist without one (WS-B-3 BP-3; M-B3-3)")
	}
	knownRole := false
	for _, role := range governanceRoles {
		if r.Role == role {
			knownRole = true
			break
		}
	}
	if !knownRole {
		return authorityBindingObject{}, store.ET1("craft", ClassGovernanceAuthorityBinding, "Role",
			"bound role "+strconv.Quote(r.Role)+" is not a member of the closed ADR-0124 role "+
				"model set (F:7 §5): bindings may only bind declared vocabulary and no new role may "+
				"be introduced by any consumer (WS-B-3 BP-1; E-ENUM-MEMBERSHIP posture)")
	}
	if strings.TrimSpace(r.Operation) == "" {
		return authorityBindingObject{}, store.ET1("craft", ClassGovernanceAuthorityBinding, "Operation",
			"authority binding carries no Operation: a binding answers which role may perform "+
				"which operation and cannot exist without one (WS-B-3 BP-3; M-B3-3)")
	}
	knownOperation := false
	for _, op := range governanceOperations {
		if r.Operation == op {
			knownOperation = true
			break
		}
	}
	if !knownOperation {
		return authorityBindingObject{}, store.ET1("craft", ClassGovernanceAuthorityBinding, "Operation",
			"bound operation "+strconv.Quote(r.Operation)+" is not a member of the closed "+
				"ADDENDUM-03 §6 operation catalogue: bindings may only bind declared operations "+
				"and no new operation may be introduced by any consumer (WS-B-3 BP-3; "+
				"E-ENUM-MEMBERSHIP posture)")
	}
	if strings.TrimSpace(r.ProviderIdentity) != "" {
		return authorityBindingObject{}, store.ET1("craft", ClassGovernanceAuthorityBinding, "Provider Identity",
			"authority binding carries a Provider Identity surface: provider identity is provenance, "+
				"never authority (DP-ID-C) and a binding is a governance constraint, never a provider "+
				"authority grant — the surface is refused fail-closed (WS-B-3 AC-B3-3-7; RAT-B3-3F-1)")
	}
	if strings.TrimSpace(r.Confidence) != "" {
		return authorityBindingObject{}, store.ET1("craft", ClassGovernanceAuthorityBinding, "Confidence",
			"authority binding carries a Confidence surface: confidence never becomes authority "+
				"(D13; IA-07 §8.3) and a binding is a governance constraint, never a confidence-derived "+
				"grant — the surface is refused fail-closed (WS-B-3 AC-B3-3-8; RAT-B3-3F-2)")
	}
	if strings.TrimSpace(r.BoundBy) == "" {
		return authorityBindingObject{}, store.ET1("craft", ClassGovernanceAuthorityBinding, "Bound By",
			"authority binding carries no Bound By: a binding without a recorded binding actor "+
				"is an unattributed governance act and is refused (WS-B-3 AC-B3-3-2; M-B3-3)")
	}
	if len(r.BindingBasis) == 0 {
		return authorityBindingObject{}, store.ET1("craft", ClassGovernanceAuthorityBinding, "Binding Basis",
			"authority binding carries no Binding Basis: authority exists only after governance "+
				"evaluation and a binding without a recorded governing basis records no evaluation "+
				"(WS-B-3 ADDENDUM-03 §3; ADR-0136 D-3/D-11 recorded-posture doctrine)")
	}
	if strings.TrimSpace(r.RoleRef) == "" {
		return authorityBindingObject{}, store.ET1("craft", ClassGovernanceAuthorityBinding, "Declared Role",
			"authority binding carries no Declared Role reference: binding lineage "+
				"(Declaration → Binding) must be reconstructable from persisted records alone "+
				"(WS-B-3 AC-B3-3-9; M-B3-3)")
	}
	boundAt := r.BoundAt
	if boundAt == "" {
		boundAt = declaredRoleCanonicalInstant
	}
	return authorityBindingObject{
		Id:           r.ID,
		Role:         r.Role,
		DeclaredRole: ref(ClassGovernanceRole, r.RoleRef),
		Operation:    r.Operation,
		BoundBy:      r.BoundBy,
		BoundAt:      boundAt,
		BindingBasis: nonNilMap(r.BindingBasis),
		Metadata:     map[string]any{},
	}, nil
}

// craftGovernanceOperationPermission crafts the operation permission record
// (WS-B-3 M-B3-4; AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01 ADDENDUM-04).
// A permission is a declared, attributed, replayable, auditable governance
// record answering one question — may this assigned role participate in
// this governance operation? — and nothing more (ADDENDUM-04 §4). Every
// missing carriage surface is refused typed, never defaulted (the runtime
// never invents a role, an operation, a permission actor, a governing basis
// or a lineage reference; PI-1). The permitted Role must be a member of the
// closed ADR-0124 role set and the Operation a member of the closed §6
// catalogue (INV-2, E-ENUM-MEMBERSHIP). Provider identity and confidence
// are refused outright on the permission path: a permission never carries a
// provider, confidence, authentication, capability, ACL or requester-evaluated
// access surface (INV-4; AC-B3-4-6, AC-B3-4-10; RAT-B3-4F-1). The permission
// never grants authority directly: authority remains governance-evaluated
// through the referenced binding chain (INV-4; RAT-B3-4F-5), and the record
// structurally carries no authority-grant field. Reference existence, chain
// state, role consistency and binding-permission consistency are verified at
// the session boundary (operationPermissionGuard); this hop refuses only
// absent carriage.
func craftGovernanceOperationPermission(r CreateRequest) (operationPermissionObject, error) {
	if strings.TrimSpace(r.Role) == "" {
		return operationPermissionObject{}, store.ET1("craft", ClassGovernanceOperationPermission, "Role",
			"operation permission carries no Role: a permission permits a declared governance "+
				"role and cannot exist without one (WS-B-3 BP-3; M-B3-4)")
	}
	knownRole := false
	for _, role := range governanceRoles {
		if r.Role == role {
			knownRole = true
			break
		}
	}
	if !knownRole {
		return operationPermissionObject{}, store.ET1("craft", ClassGovernanceOperationPermission, "Role",
			"permitted role "+strconv.Quote(r.Role)+" is not a member of the closed ADR-0124 role "+
				"model set (F:7 §5): permissions may only permit declared vocabulary and no new role may "+
				"be introduced by any consumer (WS-B-3 BP-1; E-ENUM-MEMBERSHIP posture; M-B3-4)")
	}
	if strings.TrimSpace(r.Operation) == "" {
		return operationPermissionObject{}, store.ET1("craft", ClassGovernanceOperationPermission, "Operation",
			"operation permission carries no Operation: a permission answers which role may "+
				"participate in which operation and cannot exist without one (WS-B-3 BP-3; M-B3-4)")
	}
	knownOperation := false
	for _, op := range governanceOperations {
		if r.Operation == op {
			knownOperation = true
			break
		}
	}
	if !knownOperation {
		return operationPermissionObject{}, store.ET1("craft", ClassGovernanceOperationPermission, "Operation",
			"permitted operation "+strconv.Quote(r.Operation)+" is not a member of the closed "+
				"ADDENDUM-03 §6 operation catalogue: permissions may only permit declared operations "+
				"and no new operation may be introduced by any consumer (WS-B-3 BP-3; "+
				"E-ENUM-MEMBERSHIP posture; M-B3-4)")
	}
	if strings.TrimSpace(r.ProviderIdentity) != "" {
		return operationPermissionObject{}, store.ET1("craft", ClassGovernanceOperationPermission, "Provider Identity",
			"operation permission carries a Provider Identity surface: provider identity is provenance, "+
				"never authority (DP-ID-C) and a permission is an operation-participation constraint, "+
				"never a provider authority grant — the surface is refused fail-closed "+
				"(WS-B-3 ADDENDUM-04 INV-4; AC-B3-4-10; M-B3-4)")
	}
	if strings.TrimSpace(r.Confidence) != "" {
		return operationPermissionObject{}, store.ET1("craft", ClassGovernanceOperationPermission, "Confidence",
			"operation permission carries a Confidence surface: permissions never influence "+
				"confidence (WS-B-3 AC-B3-4-6; RAT-B3-4F-1) and a permission is a governance record, "+
				"never a confidence-derived grant — the surface is refused fail-closed "+
				"(WS-B-3 ADDENDUM-04 INV-4/INV-5; M-B3-4)")
	}
	if strings.TrimSpace(r.PermittedBy) == "" {
		return operationPermissionObject{}, store.ET1("craft", ClassGovernanceOperationPermission, "Permitted By",
			"operation permission carries no Permitted By: a permission without a recorded "+
				"permission actor is an unattributed governance act and is refused "+
				"(WS-B-3 AC-B3-4-2; M-B3-4)")
	}
	if len(r.PermissionBasis) == 0 {
		return operationPermissionObject{}, store.ET1("craft", ClassGovernanceOperationPermission, "Permission Basis",
			"operation permission carries no Permission Basis: a permission records a governance "+
				"evaluation (ADDENDUM-04 §4) and a permission without a recorded governing basis "+
				"records none (WS-B-3 ADR-0136 D-3/D-11 recorded-posture doctrine; M-B3-4)")
	}
	if strings.TrimSpace(r.RoleRef) == "" {
		return operationPermissionObject{}, store.ET1("craft", ClassGovernanceOperationPermission, "Declared Role",
			"operation permission carries no Declared Role reference: permission lineage "+
				"(Declaration → Binding → Permission) must be reconstructable from persisted records "+
				"alone (WS-B-3 AC-B3-4-3; M-B3-4)")
	}
	if strings.TrimSpace(r.BindingRef) == "" {
		return operationPermissionObject{}, store.ET1("craft", ClassGovernanceOperationPermission, "Authority Binding",
			"operation permission carries no Authority Binding reference: a permission realises a "+
				"declared governance constraint and never stands alone — authority remains "+
				"governance-evaluated through the binding chain (WS-B-3 AC-B3-4-4; ADDENDUM-04 INV-4; M-B3-4)")
	}
	permittedAt := r.PermittedAt
	if permittedAt == "" {
		permittedAt = declaredRoleCanonicalInstant
	}
	return operationPermissionObject{
		Id:               r.ID,
		Role:             r.Role,
		DeclaredRole:     ref(ClassGovernanceRole, r.RoleRef),
		AuthorityBinding: ref(ClassGovernanceAuthorityBinding, r.BindingRef),
		Operation:        r.Operation,
		PermittedBy:      r.PermittedBy,
		PermittedAt:      permittedAt,
		PermissionBasis:  nonNilMap(r.PermissionBasis),
		Metadata:         map[string]any{},
	}, nil
}

// operationPermissionObject mirrors the FB-GOVERNANCE-OPERATION-PERMISSION
// contract surface with faithful field types: "Declared Role" and "Authority
// Binding" are RecordReference mappings (ExactlyOne, typed
// FB-GOVERNANCE-ROLE / FB-GOVERNANCE-AUTHORITY-BINDING), which the generated
// Go struct types as scalar strings and therefore cannot round-trip (same
// generated-type posture as the authorityBindingObject precedent).
type operationPermissionObject struct {
	Id               string              `yaml:"Id"`
	Role             string              `yaml:"Role"`
	DeclaredRole     gen.RecordReference `yaml:"Declared Role"`
	AuthorityBinding gen.RecordReference `yaml:"Authority Binding"`
	Operation        string              `yaml:"Operation"`
	PermittedBy      string              `yaml:"Permitted By"`
	PermittedAt      string              `yaml:"Permitted At"`
	PermissionBasis  map[string]any      `yaml:"Permission Basis"`
	Metadata         map[string]any      `yaml:"Metadata"`
}

// craftObject crafts the family object with corpus-faithful defaults. Every
// declared field is present (the generated validator enforces the declared
// field set); declared-set fields that the operator does not supply carry
// the certified corpus defaults.
// declaredProfiles lifts the typed declared profiles into the any-typed
// contract surface, preserving the undeclared empty-map posture of record
// (every recorded digest unchanged — optional-means-optional).
func declaredProfiles(profiles map[string]confidence.Profile) map[string]any {
	if len(profiles) == 0 {
		return map[string]any{}
	}
	out := make(map[string]any, len(profiles))
	for perspective, profile := range profiles {
		out[perspective] = profile
	}
	return out
}

// declaredInterpretations lifts the typed declared interpretations into the
// StructuredRecord posture the generated contract slice carries, preserving
// the undeclared empty-slice posture of record (every recorded digest
// unchanged — optional-means-optional).
func declaredInterpretations(interpretations []confidence.Interpretation) []map[string]any {
	if len(interpretations) == 0 {
		return []map[string]any{}
	}
	out := make([]map[string]any, 0, len(interpretations))
	for _, interpretation := range interpretations {
		out = append(out, map[string]any{
			"Perspective":    interpretation.Perspective,
			"Class":          string(interpretation.Class),
			"Rationale":      interpretation.Rationale,
			"Evidence Basis": interpretation.EvidenceBasis,
		})
	}
	return out
}

func craftObject(class string, r CreateRequest) (any, error) {
	switch class {
	case ClassAssertion:
		conf, err := confidenceOf(r.Confidence)
		if err != nil {
			return nil, err
		}
		// PC-02 assertion-level perspective confidence profiles (EXECUTION-01
		// §6): declared profiles are validated against the closed surface of
		// record and materialise as typed profile structs inside the contract
		// map; undeclared craft keeps the recorded empty map — every recorded
		// digest unchanged (optional-means-optional; ADDENDUM-02 §6).
		profiles, err := confidence.NormaliseProfiles(declaredProfiles(r.PerspectiveConfidenceProfiles))
		if err != nil {
			return nil, err
		}
		// PIR-D5 assertion-level perspective interpretations (PIR-D5;
		// GOVERNANCE-DISPOSITION-01 §2/§7): declared interpretations are
		// validated against the closed eight-class surface of record and
		// materialise as validated canonical StructuredRecords in the contract
		// slice; undeclared craft keeps the recorded empty slice — every
		// recorded digest unchanged (optional-means-optional).
		interpretations, err := confidence.NormaliseInterpretations(declaredInterpretations(r.PerspectiveInterpretations))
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
			PerspectiveConfidenceProfiles: profiles,
			Evidence:                      []gen.RecordReference{ref(ClassAssertion, r.ID+"-evidence-000")},
			Provenance:                    "Declared",
			Authority:                     map[string]any{"regime": "organisational", "authority_ref": "ECOS-F"},
			Behaviour:                     map[string]any{"profile": "default"},
			PerspectiveInterpretations:    interpretations,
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
	case ClassGovernanceRole:
		return craftGovernanceRole(r)
	case ClassGovernanceRoleAssignment:
		return craftGovernanceRoleAssignment(r)
	case ClassGovernanceAuthorityBinding:
		return craftGovernanceAuthorityBinding(r)
	case ClassGovernanceOperationPermission:
		return craftGovernanceOperationPermission(r)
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
