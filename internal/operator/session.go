package operator

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/chorais/lattice/internal/addressing"
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/registergen"
	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
	"gopkg.in/yaml.v3"
)

// Session is one opened operator session: a certified provider store, the
// repository layer in Registry Mode (the same construction the addressing
// resolver uses) and the resolution engine. Lifecycle operations enter the
// layer; inspection and verification enter the resolver. No Store semantics
// are added or altered (RC-11 posture preserved).
type Session struct {
	// Store is the opened certified provider store.
	Store store.Store
	// Layer is the repository layer in Registry Mode (F11 surface).
	Layer *repository.Layer
	// Seam is the registry seam sourcing register authority (RM-3).
	Seam *registryseam.Seam
	// Resolver is the certified resolution engine (addressability).
	Resolver *addressing.Resolver

	rt *invocation.Runtime
}

// Open opens an operator session over the requested provider.
func Open(spec invocation.ProviderSpec) (*Session, error) {
	// Path-rooted providers accept a root that does not yet exist: the
	// directory is created before the provider opens (AC-B3-7, configuration
	// only). Store semantics are untouched (RC-11 posture preserved); the
	// filesystem provider already creates its own subdirectories and the
	// postgres location is a connection string, not a path.
	switch spec.Name {
	case "filesystem", "sqlite":
		if spec.Location != "" {
			if err := os.MkdirAll(spec.Location, 0o755); err != nil {
				return nil, fmt.Errorf("operator: open %s: provider root: %w", spec.Name, err)
			}
		}
	}
	rt, err := invocation.Open(spec)
	if err != nil {
		return nil, fmt.Errorf("operator: open %s: %w", spec.Name, err)
	}
	src, err := registergen.LoadContractSource()
	if err != nil {
		rt.Close()
		return nil, fmt.Errorf("operator: register source: %w", err)
	}
	seam, err := registryseam.New(src)
	if err != nil {
		rt.Close()
		return nil, fmt.Errorf("operator: registry seam construction: %w", err)
	}
	layer, err := repository.New(rt.Store(), seam.Revision(), repository.WithRegistryMode())
	if err != nil {
		rt.Close()
		return nil, fmt.Errorf("operator: repository construction: %w", err)
	}
	resolver, err := addressing.NewResolver(rt.Store())
	if err != nil {
		rt.Close()
		return nil, fmt.Errorf("operator: resolver construction: %w", err)
	}
	return &Session{
		Store:    rt.Store(),
		Layer:    layer,
		Seam:     seam,
		Resolver: resolver,
		rt:       rt,
	}, nil
}

// Close releases the provider store.
func (s *Session) Close() { s.rt.Close() }

// Revision discloses the register revision in force (RM-3).
func (s *Session) Revision() int { return s.Seam.Revision() }

// Outcome discloses what a lifecycle operation did.
type Outcome string

const (
	// OutcomeCreated: a new record was persisted.
	OutcomeCreated Outcome = "CREATED"
	// OutcomeSuperseded: a successor record was persisted binding its
	// predecessor (UPS-1).
	OutcomeSuperseded Outcome = "SUPERSEDED"
	// OutcomeRetired: a tombstone retired the chain identity (DEL-1..4).
	OutcomeRetired Outcome = "RETIRED"
	// OutcomePresentIdentical: the record identity already exists with
	// byte-identical content; nothing was written (import round-trip
	// idempotency, E2E-10).
	OutcomePresentIdentical Outcome = "PRESENT-IDENTICAL"
)

// requireUnownedIdentity refuses a craft whose declared identity is already
// owned by an existing record (WS-B-2 M-B2-3, RAT-B2-3A). Two records
// claiming one identity compete for ownership (R-B2-2): the resulting
// attribution surface would be ambiguous — "who did this?" would have no
// single answer — so the refusal is typed ET-1 and fails closed, per the
// estate's ambiguity doctrine (ADR-0133 D-9: ambiguous determinations deny)
// and the IA-01 §9.3 duplicate-identity discipline. Resolution is the DG-08
// path only: one identity, one owner.
func (s *Session) requireUnownedIdentity(class, id string) error {
	if strings.TrimSpace(class) == "" || strings.TrimSpace(id) == "" {
		// Not a well-formed declared identity: defer to the DP-ID-A
		// declaration refusal inside CraftCreate (M-B2-1 refusal precedence).
		return nil
	}
	idref := store.RecordRef{Class: class, ID: id}
	present, err := s.Store.Exists(idref)
	if err != nil {
		return fmt.Errorf("operator: identity ownership check %s: %w", idref.String(), err)
	}
	if present {
		return store.ET1("identity-ambiguity", "", "Id",
			"declared identity "+idref.String()+" is already owned by an existing record; "+
				"competing ownership makes attribution ambiguous and is refused — one identity, one owner "+
				"(DG-08 R-B2-2; IA-01 §9.3; ADR-0133 D-9; WS-B-2 M-B2-3)")
	}
	return nil
}

// Create crafts and persists a new record of the requested family
// (AC-B3-1). The crafted document enters the layer's Registry Mode
// admission; conformance is decided exclusively by the certified pipeline.
// Identity ownership is enforced at this runtime boundary (M-B2-3): a
// declared identity already owned by an existing record is refused before
// any craft or admission work is performed.
func (s *Session) Create(class string, r CreateRequest) (store.RecordRef, error) {
	if err := s.requireUnownedIdentity(class, r.ID); err != nil {
		return store.RecordRef{}, err
	}
	if class == ClassEngram {
		stages, err := s.engramLensChain(r.UnderstandingEvent)
		if err != nil {
			return store.RecordRef{}, err
		}
		r.LensChain = stages
		conf, err := s.engramUnderstandingConfidence(r.UnderstandingEvent)
		if err != nil {
			return store.RecordRef{}, err
		}
		r.UnderstandingConfidence = conf
	}
	if class == ClassGovernanceRoleAssignment {
		if err := s.roleAssignmentGuard(r); err != nil {
			return store.RecordRef{}, err
		}
	}
	if class == ClassGovernanceAuthorityBinding {
		if err := s.authorityBindingGuard(r); err != nil {
			return store.RecordRef{}, err
		}
	}
	if class == ClassGovernanceOperationPermission {
		if err := s.operationPermissionGuard(r); err != nil {
			return store.RecordRef{}, err
		}
	}
	doc, err := CraftCreate(s.Revision(), class, r)
	if err != nil {
		return store.RecordRef{}, err
	}
	ref, err := s.Layer.Persist(doc)
	if err != nil {
		return store.RecordRef{}, fmt.Errorf("operator: create %s: %w", class, err)
	}
	return ref, nil
}

// CreateDocument persists an operator-supplied document (the family create
// path over raw craft output; used by import).
func (s *Session) CreateDocument(doc []byte) (store.RecordRef, error) {
	ref, err := s.Layer.Persist(doc)
	if err != nil {
		return store.RecordRef{}, fmt.Errorf("operator: persist: %w", err)
	}
	return ref, nil
}

// Update crafts and persists a successor record binding exactly one
// same-class predecessor (UPS-1). Only classes declaring the Supersedes
// binding field can supersede (UPS-9); other families are refused with the
// rule disclosed — the refusal is honest posture, never silently degraded.
func (s *Session) Update(class, id string, r CreateRequest) (store.RecordRef, Outcome, error) {
	tip, state, err := s.Layer.CurrentOf(store.RecordRef{Class: class, ID: id})
	if err != nil {
		return store.RecordRef{}, "", fmt.Errorf("operator: update %s/%s: %w", class, id, err)
	}
	if state != repository.ChainActive {
		return store.RecordRef{}, "", fmt.Errorf("operator: update %s/%s: chain state is %s; only an ACTIVE chain can be superseded (UPS-8 tip-only advance; DEL-3 retirement is terminal)", class, id, state)
	}
	if class == ClassEngram {
		stages, err := s.engramLensChain(r.UnderstandingEvent)
		if err != nil {
			return store.RecordRef{}, "", err
		}
		r.LensChain = stages
		conf, err := s.engramUnderstandingConfidence(r.UnderstandingEvent)
		if err != nil {
			return store.RecordRef{}, "", err
		}
		r.UnderstandingConfidence = conf
	}
	successorID, err := s.deriveID(class, id+"-2")
	if err != nil {
		return store.RecordRef{}, "", err
	}
	doc, err := CraftSuccessor(s.Revision(), class, r, successorID, tip)
	if err != nil {
		return store.RecordRef{}, "", err
	}
	ref, err := s.Layer.Update(doc)
	if err != nil {
		return store.RecordRef{}, "", fmt.Errorf("operator: update %s/%s: %w", class, id, err)
	}
	return ref, OutcomeSuperseded, nil
}

// Retire crafts a tombstone and retires the chain identity (DEL-1..4).
// Retirement is terminal (DEL-3): the tombstone binds the whole chain and
// retired chains contribute no current records. For engrams the tombstone
// carries the target record's own recorded provenance references (extracted
// from the stored document): the Understanding Event reference (WS-B-4
// M-B4-6 — never a craft-time placeholder, DP-UE-E/F) and, since the WS-B-5
// M-B5-5 Option B cutover, the recorded Perspective Contributor and Source
// Knowledge references (CA-25-1: provenance preserved, never substituted).
func (s *Session) Retire(class, id string) (store.RecordRef, error) {
	tip, _, err := s.Layer.CurrentOf(store.RecordRef{Class: class, ID: id})
	if err != nil {
		return store.RecordRef{}, fmt.Errorf("operator: retire %s/%s: %w", class, id, err)
	}
	eventRef, perspectiveRef, knowledgeRef, err := s.engramRecordedProvenanceOf(class, tip)
	if err != nil {
		return store.RecordRef{}, fmt.Errorf("operator: retire %s/%s: %w", class, id, err)
	}
	tombstoneID, err := s.deriveID(class, id+"-tomb")
	if err != nil {
		return store.RecordRef{}, err
	}
	doc, err := CraftTombstone(s.Revision(), class, tombstoneID, id, eventRef, perspectiveRef, knowledgeRef)
	if err != nil {
		return store.RecordRef{}, err
	}
	ref, err := s.Layer.Retire(doc)
	if err != nil {
		return store.RecordRef{}, fmt.Errorf("operator: retire %s/%s: %w", class, id, err)
	}
	return ref, nil
}

// engramRecordedProvenanceOf discloses the provenance references carried by
// a stored engram document (empty for every other family): the Understanding
// Event identifier plus the recorded Perspective Contributor and Source
// Knowledge references. The tombstone carries the retired record's own
// recorded provenance — preserved, never fabricated and never the retired
// corpus placeholders (PI-E2/PI-E3; WS-B-4 M-B4-6; WS-B-5 M-B5-5 CA-25-1).
// The stored document may render the event reference either as the
// craft-path mapping (target_class/identifier) or as the generated
// contract's scalar string; both shapes are decoded.
func (s *Session) engramRecordedProvenanceOf(class string, tip store.RecordRef) (eventID, perspectiveRef, knowledgeRef string, err error) {
	if class != ClassEngram {
		return "", "", "", nil
	}
	stored, err := s.Store.Retrieve(tip)
	if err != nil {
		return "", "", "", fmt.Errorf("engram target record retrieval: %w", err)
	}
	var doc struct {
		Object struct {
			UnderstandingEvent yaml.Node             `yaml:"Understanding Event"`
			Contributors       []gen.RecordReference `yaml:"Perspective Contributors"`
			Knowledge          []gen.RecordReference `yaml:"Source Knowledge"`
		} `yaml:"object"`
	}
	if err := yaml.Unmarshal(stored, &doc); err != nil {
		return "", "", "", fmt.Errorf("engram target document decode: %w", err)
	}
	node := doc.Object.UnderstandingEvent
	if node.Kind == yaml.ScalarNode {
		eventID = node.Value
	} else if node.Kind == yaml.MappingNode {
		var ref gen.RecordReference
		if err := node.Decode(&ref); err != nil {
			return "", "", "", fmt.Errorf("engram target event reference decode: %w", err)
		}
		eventID = ref.Identifier
	}
	if len(doc.Object.Contributors) > 0 {
		perspectiveRef = doc.Object.Contributors[0].Identifier
	}
	if len(doc.Object.Knowledge) > 0 {
		knowledgeRef = doc.Object.Knowledge[0].Identifier
	}
	return eventID, perspectiveRef, knowledgeRef, nil
}

// engramLensChain resolves the producing Understanding Event's declared
// Lens Chain for consumptive carriage on the engram document (WS-B-5-D1).
// The Event copy is authoritative; the Engram copy is consumptive (PI-1:
// provenance is carried, never invented — the runtime copies the event's
// declared stages verbatim and never derives or repairs them). Craft
// against an unresolvable event reference is refused typed (FF-4
// determination, WS-B-5 M-B5-6 disposition: typed refusal at creation
// time; present-but-empty remains only a historical replay disclosure).
// The retired placeholder is not resolved here — the craft hop refuses it
// with its precise DP-UE-E message (WS-B-4 M-B4-6 cutover posture
// preserved). A blank reference defers to the DP-UE-F craft precondition.
// Store errors are operational and propagate.
func (s *Session) engramLensChain(eventID string) ([]map[string]any, error) {
	if strings.TrimSpace(eventID) == "" || eventID == understandingevent.PlaceholderIdentity {
		return nil, nil
	}
	ref := store.RecordRef{Class: "FA-UNDERSTANDING-EVENT", ID: eventID}
	present, err := s.Store.Exists(ref)
	if err != nil {
		return nil, fmt.Errorf("operator: engram lens chain event lookup %s: %w", ref.String(), err)
	}
	if !present {
		return nil, store.ET1("engram-craft", "", "Understanding Event",
			"the declared Understanding Event reference "+ref.String()+" does not resolve in the estate; "+
				"engram craft against an unresolvable event is refused — present-but-empty is no longer an "+
				"admissible creation posture (FF-4 typed refusal; WS-B-5 M-B5-6 disposition)")
	}
	stored, err := s.Store.Retrieve(ref)
	if err != nil {
		return nil, fmt.Errorf("operator: engram lens chain event retrieval %s: %w", ref.String(), err)
	}
	var doc struct {
		Object struct {
			LensChain []map[string]any `yaml:"Lens Chain"`
		} `yaml:"object"`
	}
	if err := yaml.Unmarshal(stored, &doc); err != nil {
		return nil, fmt.Errorf("operator: engram lens chain event decode %s: %w", ref.String(), err)
	}
	return doc.Object.LensChain, nil
}

// engramUnderstandingConfidence resolves the producing Understanding Event's
// authoritative Understanding Confidence for consumptive carriage on the
// engram document (WS-B-5-M3; DP-UE-D Option C; D13 DP-5=B). The Event copy
// is authoritative; the Engram copy is consumptive (PI-1: copied verbatim,
// never invented, never repaired). Absence of the carriage on a resolved
// event is disclosed, not fabricated: it yields nil = Absent (ACM-1..6) —
// a carried "0.0" is copied as a judgement, never converted to absence
// (ACM-4). Craft against an unresolvable event reference is refused typed
// (FF-4 determination, WS-B-5 M-B5-6 disposition), matching the Lens Chain
// resolution posture; the retired placeholder is not resolved here (the
// craft hop refuses it with its precise DP-UE-E message) and a blank
// reference defers to the DP-UE-F craft precondition. Store errors are
// operational and propagate.
func (s *Session) engramUnderstandingConfidence(eventID string) (*string, error) {
	if strings.TrimSpace(eventID) == "" || eventID == understandingevent.PlaceholderIdentity {
		return nil, nil
	}
	ref := store.RecordRef{Class: "FA-UNDERSTANDING-EVENT", ID: eventID}
	present, err := s.Store.Exists(ref)
	if err != nil {
		return nil, fmt.Errorf("operator: engram understanding confidence event lookup %s: %w", ref.String(), err)
	}
	if !present {
		return nil, store.ET1("engram-craft", "", "Understanding Event",
			"the declared Understanding Event reference "+ref.String()+" does not resolve in the estate; "+
				"engram craft against an unresolvable event is refused — present-but-empty is no longer an "+
				"admissible creation posture (FF-4 typed refusal; WS-B-5 M-B5-6 disposition)")
	}
	stored, err := s.Store.Retrieve(ref)
	if err != nil {
		return nil, fmt.Errorf("operator: engram understanding confidence event retrieval %s: %w", ref.String(), err)
	}
	var doc struct {
		Object struct {
			UnderstandingConfidence *string `yaml:"Understanding Confidence"`
		} `yaml:"object"`
	}
	if err := yaml.Unmarshal(stored, &doc); err != nil {
		return nil, fmt.Errorf("operator: engram understanding confidence event decode %s: %w", ref.String(), err)
	}
	return doc.Object.UnderstandingConfidence, nil
}

// roleAssignmentGuard verifies assignment lineage against the declared role
// estate before craft (WS-B-3 M-B3-2; BP-2/2A/2B). Three postures are
// refused typed, matching the FF-4 typed-refusal posture established for
// engram craft (WS-B-5 M-B5-6): a Declared Role reference that does not
// resolve (Role Missing), a reference resolving to a retired role chain
// (Role Retired — DEL-3: retirement is terminal) and a reference whose
// declared Role diverges from the assigned Role (role consistency,
// AC-B3-2-5). Assignment lineage (Declaration → Assignment) must be
// reconstructable from persisted records alone (AC-B3-2-9) — the runtime
// never repairs, substitutes or infers lineage. A blank reference defers
// to the craft-hop refusal. Store errors are operational and propagate.
func (s *Session) roleAssignmentGuard(r CreateRequest) error {
	if strings.TrimSpace(r.RoleRef) == "" {
		return nil
	}
	roleRef := store.RecordRef{Class: ClassGovernanceRole, ID: r.RoleRef}
	present, err := s.Store.Exists(roleRef)
	if err != nil {
		return fmt.Errorf("operator: role assignment declared role lookup %s: %w", roleRef.String(), err)
	}
	if !present {
		return store.ET1("role-assignment", "", "Declared Role",
			"the declared role reference "+roleRef.String()+" does not resolve in the estate; "+
				"assignment against an unresolvable declared role record is refused — assignment lineage "+
				"(Declaration → Assignment) must be reconstructable from persisted records alone "+
				"(FF-4 typed refusal; WS-B-3 BP-2B, AC-B3-2-9; M-B3-2)")
	}
	_, state, err := s.Layer.CurrentOf(roleRef)
	if err != nil {
		return fmt.Errorf("operator: role assignment declared role chain state %s: %w", roleRef.String(), err)
	}
	if state != repository.ChainActive {
		return store.ET1("role-assignment", "", "Declared Role",
			"the declared role record "+roleRef.String()+" is "+string(state)+"; retirement is terminal "+
				"(DEL-3) and a retired role can no longer receive assignments (WS-B-3 BP-2; M-B3-2)")
	}
	stored, err := s.Store.Retrieve(roleRef)
	if err != nil {
		return fmt.Errorf("operator: role assignment declared role retrieval %s: %w", roleRef.String(), err)
	}
	var declared struct {
		Object struct {
			Role string `yaml:"Role"`
		} `yaml:"object"`
	}
	if err := yaml.Unmarshal(stored, &declared); err != nil {
		return fmt.Errorf("operator: role assignment declared role decode %s: %w", roleRef.String(), err)
	}
	if declared.Object.Role != r.Role {
		return store.ET1("role-assignment", "", "Role",
			"assignment Role "+strconv.Quote(r.Role)+" diverges from the declared role record's Role "+
				strconv.Quote(declared.Object.Role)+" at "+roleRef.String()+"; role consistency between an "+
				"assignment and its declared role record is mandatory (WS-B-3 AC-B3-2-5; M-B3-2)")
	}
	return s.requireNoActiveDuplicateAssignment(r)
}

// requireNoActiveDuplicateAssignment refuses a second ACTIVE assignment
// binding the same principal to the same role (WS-B-3 M-B3-2 dark posture:
// Duplicate Assignment). Role standing changes are recorded as new
// governance facts through supersession or retirement paths, never by
// silently re-declaring standing — a duplicate would make "who currently
// holds this role?" ambiguous (ADR-0133 D-9: ambiguous determinations
// deny). Retired assignment chains contribute no current records and are
// skipped. Store errors are operational and propagate.
func (s *Session) requireNoActiveDuplicateAssignment(r CreateRequest) error {
	refs, err := s.Layer.EnumerateClass(ClassGovernanceRoleAssignment)
	if err != nil {
		return fmt.Errorf("operator: role assignment duplicate enumeration: %w", err)
	}
	for _, eref := range refs {
		_, state, err := s.Layer.CurrentOf(eref)
		if err != nil {
			return fmt.Errorf("operator: role assignment duplicate chain state %s: %w", eref.String(), err)
		}
		if state != repository.ChainActive {
			continue
		}
		stored, err := s.Store.Retrieve(eref)
		if err != nil {
			return fmt.Errorf("operator: role assignment duplicate retrieval %s: %w", eref.String(), err)
		}
		var existing struct {
			Object struct {
				Assignee string `yaml:"Assignee"`
				Role     string `yaml:"Role"`
			} `yaml:"object"`
		}
		if err := yaml.Unmarshal(stored, &existing); err != nil {
			return fmt.Errorf("operator: role assignment duplicate decode %s: %w", eref.String(), err)
		}
		if existing.Object.Assignee == r.Assignee && existing.Object.Role == r.Role {
			return store.ET1("role-assignment", "", "Assignee",
				"an active role assignment for principal "+strconv.Quote(r.Assignee)+" holding role "+
					strconv.Quote(r.Role)+" already exists at "+eref.String()+"; duplicate assignment is "+
					"refused — role standing changes are recorded as new governance facts, never silently "+
					"re-declared (WS-B-3 BP-2A; M-B3-2)")
		}
	}
	return nil
}

// authorityBindingGuard verifies binding lineage against the declared role
// estate before craft (WS-B-3 M-B3-3; ADDENDUM-03). Matching the FF-4
// typed-refusal posture established for engram and role-assignment craft: a
// Declared Role reference that does not resolve (Role Missing) is refused
// typed, a reference resolving to a retired role chain is refused (DEL-3:
// retirement is terminal; defence-in-depth — the operator surface cannot
// retire governance-role chains, so the posture is disclosed as unreachable
// through the commissioned surfaces) and a reference whose declared Role
// diverges from the bound Role is refused (role consistency, INV-2, AC-B3-2-5
// lineage posture). Additionally, a second ACTIVE binding for the same Role
// and Operation is refused: binding standing changes are recorded as new
// governance facts through supersession or retirement paths, never by
// silently re-declaring authority — a duplicate would make "which binding
// governs this role/operation pair?" ambiguous (ADR-0133 D-9: ambiguous
// determinations deny). Binding lineage (Declaration → Binding) must be
// reconstructable from persisted records alone (AC-B3-3-9) — the runtime
// never repairs, substitutes or infers lineage. A blank reference defers to
// the craft-hop refusal. Store errors are operational and propagate.
func (s *Session) authorityBindingGuard(r CreateRequest) error {
	if strings.TrimSpace(r.RoleRef) == "" {
		return nil
	}
	roleRef := store.RecordRef{Class: ClassGovernanceRole, ID: r.RoleRef}
	present, err := s.Store.Exists(roleRef)
	if err != nil {
		return fmt.Errorf("operator: authority binding declared role lookup %s: %w", roleRef.String(), err)
	}
	if !present {
		return store.ET1("authority-binding", "", "Declared Role",
			"the declared role reference "+roleRef.String()+" does not resolve in the estate; "+
				"binding against an unresolvable declared role record is refused — binding lineage "+
				"(Declaration → Binding) must be reconstructable from persisted records alone "+
				"(FF-4 typed refusal; WS-B-3 AC-B3-3-9; M-B3-3)")
	}
	_, state, err := s.Layer.CurrentOf(roleRef)
	if err != nil {
		return fmt.Errorf("operator: authority binding declared role chain state %s: %w", roleRef.String(), err)
	}
	if state != repository.ChainActive {
		return store.ET1("authority-binding", "", "Declared Role",
			"the declared role record "+roleRef.String()+" is "+string(state)+"; retirement is terminal "+
				"(DEL-3) and a retired role can no longer receive authority bindings (WS-B-3 BP-3; M-B3-3)")
	}
	stored, err := s.Store.Retrieve(roleRef)
	if err != nil {
		return fmt.Errorf("operator: authority binding declared role retrieval %s: %w", roleRef.String(), err)
	}
	var declared struct {
		Object struct {
			Role string `yaml:"Role"`
		} `yaml:"object"`
	}
	if err := yaml.Unmarshal(stored, &declared); err != nil {
		return fmt.Errorf("operator: authority binding declared role decode %s: %w", roleRef.String(), err)
	}
	if declared.Object.Role != r.Role {
		return store.ET1("authority-binding", "", "Role",
			"binding Role "+strconv.Quote(r.Role)+" diverges from the declared role record's Role "+
				strconv.Quote(declared.Object.Role)+" at "+roleRef.String()+"; role consistency between a "+
				"binding and its declared role record is mandatory (WS-B-3 INV-2; M-B3-3)")
	}
	return s.requireNoActiveDuplicateBinding(r)
}

// requireNoActiveDuplicateBinding refuses a second ACTIVE authority binding
// for the same declared role and operation pair (WS-B-3 M-B3-3 dark posture,
// ADR-0133 D-9: ambiguous determinations deny). Binding standing changes are
// recorded as new governance facts through supersession or retirement paths,
// never by silently re-declaring authority. Retired binding chains
// contribute no current records and are skipped. Store errors are
// operational and propagate.
func (s *Session) requireNoActiveDuplicateBinding(r CreateRequest) error {
	refs, err := s.Layer.EnumerateClass(ClassGovernanceAuthorityBinding)
	if err != nil {
		return fmt.Errorf("operator: authority binding duplicate enumeration: %w", err)
	}
	for _, eref := range refs {
		_, state, err := s.Layer.CurrentOf(eref)
		if err != nil {
			return fmt.Errorf("operator: authority binding duplicate chain state %s: %w", eref.String(), err)
		}
		if state != repository.ChainActive {
			continue
		}
		stored, err := s.Store.Retrieve(eref)
		if err != nil {
			return fmt.Errorf("operator: authority binding duplicate retrieval %s: %w", eref.String(), err)
		}
		var existing struct {
			Object struct {
				Role      string `yaml:"Role"`
				Operation string `yaml:"Operation"`
			} `yaml:"object"`
		}
		if err := yaml.Unmarshal(stored, &existing); err != nil {
			return fmt.Errorf("operator: authority binding duplicate decode %s: %w", eref.String(), err)
		}
		if existing.Object.Role == r.Role && existing.Object.Operation == r.Operation {
			return store.ET1("authority-binding", "", "Operation",
				"an active authority binding for role "+strconv.Quote(r.Role)+" and operation "+
					strconv.Quote(r.Operation)+" already exists at "+eref.String()+"; duplicate binding is "+
					"refused — binding standing changes are recorded as new governance facts, never silently "+
					"re-declared (WS-B-3 BP-3; ADR-0133 D-9; M-B3-3)")
		}
	}
	return nil
}

// operationPermissionGuard verifies permission lineage against the declared
// role and authority-binding estate before craft (WS-B-3 M-B3-4;
// ADDENDUM-04). Matching the FF-4 typed-refusal posture established for
// engram, role-assignment and authority-binding craft: a Declared Role or
// Authority Binding reference that does not resolve is refused typed, a
// reference resolving to a retired chain is refused (DEL-3: retirement is
// terminal; defence-in-depth — the operator surface cannot retire
// governance-role or authority-binding chains, so the posture is disclosed
// as unreachable through the commissioned surfaces), a declared role whose
// Role diverges from the permission's Role is refused (role consistency,
// INV-2 lineage posture) and a referenced binding whose Role or Operation
// diverges from the permission's is refused (binding-permission
// consistency, AC-B3-4-4 — a permission realises a declared governance
// constraint; it never stands alone). Additionally, a second ACTIVE
// permission for the same Role and Operation pair is refused: permission
// standing changes are recorded as new governance facts through supersession
// or retirement paths, never by silently re-declaring participation standing
// — a duplicate would make "which permission governs this role/operation
// pair?" ambiguous (ADR-0133 D-9: ambiguous determinations deny).
// Permission lineage (Declaration → Binding → Permission) must be
// reconstructable from persisted records alone (AC-B3-4-3) — the runtime
// never repairs, substitutes or infers lineage. A blank reference defers to
// the craft-hop refusal. Store errors are operational and propagate.
func (s *Session) operationPermissionGuard(r CreateRequest) error {
	if strings.TrimSpace(r.RoleRef) == "" || strings.TrimSpace(r.BindingRef) == "" {
		return nil
	}
	roleRef := store.RecordRef{Class: ClassGovernanceRole, ID: r.RoleRef}
	present, err := s.Store.Exists(roleRef)
	if err != nil {
		return fmt.Errorf("operator: operation permission declared role lookup %s: %w", roleRef.String(), err)
	}
	if !present {
		return store.ET1("operation-permission", "", "Declared Role",
			"the declared role reference "+roleRef.String()+" does not resolve in the estate; "+
				"permission against an unresolvable declared role record is refused — permission lineage "+
				"(Declaration → Binding → Permission) must be reconstructable from persisted records alone "+
				"(FF-4 typed refusal; WS-B-3 AC-B3-4-3; M-B3-4)")
	}
	_, state, err := s.Layer.CurrentOf(roleRef)
	if err != nil {
		return fmt.Errorf("operator: operation permission declared role chain state %s: %w", roleRef.String(), err)
	}
	if state != repository.ChainActive {
		return store.ET1("operation-permission", "", "Declared Role",
			"the declared role record "+roleRef.String()+" is "+string(state)+"; retirement is terminal "+
				"(DEL-3) and a retired role can no longer receive operation permissions (WS-B-3 BP-3; M-B3-4)")
	}
	stored, err := s.Store.Retrieve(roleRef)
	if err != nil {
		return fmt.Errorf("operator: operation permission declared role retrieval %s: %w", roleRef.String(), err)
	}
	var declared struct {
		Object struct {
			Role string `yaml:"Role"`
		} `yaml:"object"`
	}
	if err := yaml.Unmarshal(stored, &declared); err != nil {
		return fmt.Errorf("operator: operation permission declared role decode %s: %w", roleRef.String(), err)
	}
	if declared.Object.Role != r.Role {
		return store.ET1("operation-permission", "", "Role",
			"permission Role "+strconv.Quote(r.Role)+" diverges from the declared role record's Role "+
				strconv.Quote(declared.Object.Role)+" at "+roleRef.String()+"; role consistency between a "+
				"permission and its declared role record is mandatory (WS-B-3 INV-2; M-B3-4)")
	}
	bindingRef := store.RecordRef{Class: ClassGovernanceAuthorityBinding, ID: r.BindingRef}
	present, err = s.Store.Exists(bindingRef)
	if err != nil {
		return fmt.Errorf("operator: operation permission authority binding lookup %s: %w", bindingRef.String(), err)
	}
	if !present {
		return store.ET1("operation-permission", "", "Authority Binding",
			"the authority binding reference "+bindingRef.String()+" does not resolve in the estate; "+
				"a permission realises a declared governance constraint and never stands alone — "+
				"permission lineage must be reconstructable from persisted records alone "+
				"(FF-4 typed refusal; WS-B-3 AC-B3-4-3/AC-B3-4-4; M-B3-4)")
	}
	_, state, err = s.Layer.CurrentOf(bindingRef)
	if err != nil {
		return fmt.Errorf("operator: operation permission authority binding chain state %s: %w", bindingRef.String(), err)
	}
	if state != repository.ChainActive {
		return store.ET1("operation-permission", "", "Authority Binding",
			"the authority binding record "+bindingRef.String()+" is "+string(state)+"; retirement is terminal "+
				"(DEL-3) and a retired binding can no longer be realised by an operation permission "+
				"(WS-B-3 BP-3; M-B3-4)")
	}
	bindingStored, err := s.Store.Retrieve(bindingRef)
	if err != nil {
		return fmt.Errorf("operator: operation permission authority binding retrieval %s: %w", bindingRef.String(), err)
	}
	var binding struct {
		Object struct {
			Role      string `yaml:"Role"`
			Operation string `yaml:"Operation"`
		} `yaml:"object"`
	}
	if err := yaml.Unmarshal(bindingStored, &binding); err != nil {
		return fmt.Errorf("operator: operation permission authority binding decode %s: %w", bindingRef.String(), err)
	}
	if binding.Object.Role != r.Role {
		return store.ET1("operation-permission", "", "Role",
			"permission Role "+strconv.Quote(r.Role)+" diverges from the referenced authority binding's Role "+
				strconv.Quote(binding.Object.Role)+" at "+bindingRef.String()+"; a permission realises the "+
				"binding it references and binding-permission consistency is mandatory "+
				"(WS-B-3 AC-B3-4-4; ADDENDUM-04 INV-2; M-B3-4)")
	}
	if binding.Object.Operation != r.Operation {
		return store.ET1("operation-permission", "", "Operation",
			"permission Operation "+strconv.Quote(r.Operation)+" diverges from the referenced authority binding's "+
				"Operation "+strconv.Quote(binding.Object.Operation)+" at "+bindingRef.String()+"; a permission "+
				"realises the binding it references and binding-permission consistency is mandatory "+
				"(WS-B-3 AC-B3-4-4; ADDENDUM-04 INV-2; M-B3-4)")
	}
	return s.requireNoActiveDuplicatePermission(r)
}

// requireNoActiveDuplicatePermission refuses a second ACTIVE operation
// permission for the same declared role and operation pair (WS-B-3 M-B3-4
// dark posture, ADR-0133 D-9: ambiguous determinations deny). Permission
// standing changes are recorded as new governance facts through supersession
// or retirement paths, never by silently re-declaring participation standing.
// Retired permission chains contribute no current records and are skipped.
// Store errors are operational and propagate.
func (s *Session) requireNoActiveDuplicatePermission(r CreateRequest) error {
	refs, err := s.Layer.EnumerateClass(ClassGovernanceOperationPermission)
	if err != nil {
		return fmt.Errorf("operator: operation permission duplicate enumeration: %w", err)
	}
	for _, eref := range refs {
		_, state, err := s.Layer.CurrentOf(eref)
		if err != nil {
			return fmt.Errorf("operator: operation permission duplicate chain state %s: %w", eref.String(), err)
		}
		if state != repository.ChainActive {
			continue
		}
		stored, err := s.Store.Retrieve(eref)
		if err != nil {
			return fmt.Errorf("operator: operation permission duplicate retrieval %s: %w", eref.String(), err)
		}
		var existing struct {
			Object struct {
				Role      string `yaml:"Role"`
				Operation string `yaml:"Operation"`
			} `yaml:"object"`
		}
		if err := yaml.Unmarshal(stored, &existing); err != nil {
			return fmt.Errorf("operator: operation permission duplicate decode %s: %w", eref.String(), err)
		}
		if existing.Object.Role == r.Role && existing.Object.Operation == r.Operation {
			return store.ET1("operation-permission", "", "Operation",
				"an active operation permission for role "+strconv.Quote(r.Role)+" and operation "+
					strconv.Quote(r.Operation)+" already exists at "+eref.String()+"; duplicate permission is "+
					"refused — permission standing changes are recorded as new governance facts, never silently "+
					"re-declared (WS-B-3 BP-3; ADR-0133 D-9; M-B3-4)")
		}
	}
	return nil
}

// deriveID derives a unique identity in the class namespace (store
// fail-closed duplicate discipline, IA-01 §9.3).
func (s *Session) deriveID(class, base string) (string, error) {
	return DeriveID(base, func(id string) (bool, error) {
		return s.Store.Exists(store.RecordRef{Class: class, ID: id})
	})
}

// Status is the operator-visible state of one object identity (AC-B3-3,
// AC-CLI-14: created objects are addressable and queryable).
type Status struct {
	// Class and ID name the consulted identity.
	Class, ID string
	// Address is the canonical object address rendering.
	Address string
	// Found reports whether the identity exists in the estate.
	Found bool
	// State is the chain state (ACTIVE / RETIRED); empty when absent.
	State string
	// Ref is the resolved record reference (the active tip, or the retired
	// tip disclosure).
	Ref store.RecordRef
	// Document is the materialised document — present only for ACTIVE,
	// visible chains (VG-2 fail-closed plane).
	Document []byte
	// Trace is the certified resolution procedure trace.
	Trace []string
}

// Status resolves one identity through the certified resolution engine
// (addressability is consulted exactly as the addressing surface consults
// it — same parse, same seam consultation, same B-7 visibility gate).
func (s *Session) Status(class, id string) (Status, error) {
	res := s.Resolver.Resolve(schemeAddress(class, id))
	st := Status{
		Class:   class,
		ID:      id,
		Address: schemeAddress(class, id),
		Found:   res.Found,
		Ref:     res.Ref,
		State:   string(res.State),
		Trace:   res.Trace,
	}
	if res.Deliverable() {
		st.Document = res.Document
	}
	if !res.Found {
		return st, nil
	}
	return st, nil
}

// Verify verifies one identity: the record must exist, the stored document
// must revalidate on retrieval (layer-1 revalidation through Store.Retrieve)
// and the chain state must be disclosed. A retired chain verifies PASS with
// its RETIRED state disclosed — the record exists and is structurally
// valid; retirement is a state, not a defect (DEL-10 disclosure posture).
func (s *Session) Verify(class, id string) (Status, error) {
	st, err := s.Status(class, id)
	if err != nil {
		return st, err
	}
	if !st.Found {
		return st, fmt.Errorf("operator: verify %s/%s: record is not present (ET-2 honest degradation)", class, id)
	}
	if _, err := s.Store.Retrieve(st.Ref); err != nil {
		return st, fmt.Errorf("operator: verify %s/%s: stored document failed revalidation: %w", class, id, err)
	}
	return st, nil
}

// ImportOutcome reports what an import did (CREATED / PRESENT-IDENTICAL).
type ImportOutcome = Outcome

// Import admits an operator-supplied document of the requested class.
// Import persists only when the identity is absent (through the layer's
// Registry Mode admission — no bypass). When the identity is present and
// byte-identical, import succeeds as a disclosed no-op (PRESENT-IDENTICAL);
// when present with different content, import refuses ET-1 (no silent
// overwrite, IA-01 §9.3; retirement is never reversed, DEL-3).
func (s *Session) Import(class string, doc []byte) (store.RecordRef, ImportOutcome, error) {
	env, err := store.ParseEnvelope(doc)
	if err != nil {
		return store.RecordRef{}, "", fmt.Errorf("operator: import %s: %w", class, err)
	}
	if env.Type != class {
		return store.RecordRef{}, "", fmt.Errorf("operator: import %s: document declares class %s; class mismatch", class, env.Type)
	}
	ref := store.RecordRef{Class: env.Type, ID: env.ObjectID}
	present, err := s.Store.Exists(ref)
	if err != nil {
		return store.RecordRef{}, "", fmt.Errorf("operator: import %s: %w", class, err)
	}
	if present {
		stored, err := s.Store.Retrieve(ref)
		if err != nil {
			return store.RecordRef{}, "", fmt.Errorf("operator: import %s: present record failed retrieval: %w", class, err)
		}
		if !bytes.Equal(stored, doc) {
			return store.RecordRef{}, "", fmt.Errorf("operator: import %s: record %s already exists with different content; refusing (IA-01 §9.3 conflict discipline)", class, ref)
		}
		return ref, OutcomePresentIdentical, nil
	}
	admitted, err := s.Layer.Persist(doc)
	if err != nil {
		return store.RecordRef{}, "", fmt.Errorf("operator: import %s: %w", class, err)
	}
	return admitted, OutcomeCreated, nil
}

// schemeAddress renders the canonical object address for an identity
// (AC-22: canonical address format; the scheme rendering tracks the
// addressing estate's declared scheme for the class).
func schemeAddress(class, id string) string {
	return addressing.SchemeForClass(class) + "://" + id
}
