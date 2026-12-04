package operator

import (
	"bytes"
	"fmt"
	"os"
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
