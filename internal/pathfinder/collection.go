package pathfinder

import (
	"fmt"
	"sort"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// Membership determination of record (G-5, PF-SV-1).
//
// ADR-0125 Determination 2 ratifies Collection Membership as an independent,
// typed, recorded reference between a Collection and a member artefact
// (Collection Id, Artefact Id, Artefact Type, Membership Type, ...),
// persisted independently of the query that produced it — and ADR-0125
// INV-2 fixes its epistemic posture: membership is a curation act, never an
// epistemic act. The register's FA-COLLECTION class realises the eleven
// ratified responsibilities but code generation for the membership reference
// set remains a declared standing pause (TA-01 D-7 exclusion): no register
// class and no FA-COLLECTION field realises the membership reference set
// today.
//
// The membership-determination mechanism of record therefore reads the
// ratified membership references from FA-COLLECTION Metadata under the
// declared key "Members" — the register's reserved extension area for
// operational and carrying metadata, never semantic (ADR-0125 D-6 Metadata;
// ADR-0140 D-2). Membership is curation, not epistemic content, so the
// carriage is register-conformant without any schema change, register
// revision bump or new class. Each entry carries exactly:
//
//	Class           member class  — {FA-ASSERTION, FA-RELATIONSHIP,
//	                FA-ENGRAM} (the closed member class set of the
//	                collection behaviour instrument B-4, CB-MEMBER-TYPE)
//	Id              member identifier (IR-1)
//	Membership Type — {Manual, Rule Derived, Query Derived, Hybrid}
//	                (the register Membership Rules enum of FA-COLLECTION,
//	                the same closed set B-4 validates, CB-MEMBERSHIP-TYPE)
//
// Every violation is fail closed (PF-E104): a malformed entry never narrows
// silently, and an unresolved member reference never widens membership
// (PF-E102) — membership references the authoritative artefact or the
// estate is inconsistent. When the register realises the membership
// reference set, this determination consumes it through a declared
// ScopeVersion change — never a silent convention swap.

// MembersMetadataKey is the declared FA-COLLECTION Metadata key carrying the
// ratified membership references (PF-SV-1).
const MembersMetadataKey = "Members"

// memberClasses is the closed member class set of the collection behaviour
// instrument (B-4, CB-MEMBER-TYPE): Perspectives, Lenses, Vocabulary
// entries, Understanding Events and Collections are never members
// (ADR-0125).
var memberClasses = map[string]bool{
	"FA-ASSERTION":    true,
	"FA-RELATIONSHIP": true,
	"FA-ENGRAM":       true,
}

// membershipTypes is the register Membership Rules enum of FA-COLLECTION
// (ADR-0125 D-6, F:8 Addendum A) — the same closed set the collection
// behaviour instrument validates (B-4, CB-MEMBERSHIP-TYPE).
var membershipTypes = map[string]bool{
	"Manual":        true,
	"Rule Derived":  true,
	"Query Derived": true,
	"Hybrid":        true,
}

// MemberEntry is one ratified membership reference of a collection.
type MemberEntry struct {
	Class          string
	ID             string
	MembershipType string
}

// Ref renders the member's record reference.
func (m MemberEntry) Ref() store.RecordRef { return store.RecordRef{Class: m.Class, ID: m.ID} }

// CollectionSummary is one collection's determination: the decoded
// contract object plus its validated membership references.
type CollectionSummary struct {
	Ref        store.RecordRef
	Collection gen.Collection
	Members    []MemberEntry
}

// MemberSet renders the member references as a sorted set of record
// references (deterministic membership-determination output).
func (c *CollectionSummary) MemberSet() []store.RecordRef {
	refs := make([]store.RecordRef, 0, len(c.Members))
	for _, m := range c.Members {
		refs = append(refs, m.Ref())
	}
	store.SortRecordRefs(refs)
	return refs
}

// IsMember reports whether a record reference is a declared member.
func (c *CollectionSummary) IsMember(ref store.RecordRef) bool {
	for _, m := range c.Members {
		if m.Class == ref.Class && m.ID == ref.ID {
			return true
		}
	}
	return false
}

// LoadCollection resolves and determines one collection: the record must
// resolve (PF-E100), be visible at access (PF-E108) and carry well-formed
// membership references (PF-E104); every member must resolve (PF-E102).
func LoadCollection(st store.Store, vis *VisibilitySession, id string) (*CollectionSummary, error) {
	const op = "collection"
	collectionRef := store.RecordRef{Class: "FA-COLLECTION", ID: id}
	exists, err := st.Exists(collectionRef)
	if err != nil {
		return nil, fmt.Errorf("pathfinder: resolve collection %s: %w", id, err)
	}
	if !exists {
		return nil, newError(op, CodeUnknownCollection,
			fmt.Sprintf("collection %s does not resolve in the estate (PF-SV-1 membership determination requires a resolved collection of record)", id))
	}
	collection, err := retrieveVisible[gen.Collection](st, vis, collectionRef)
	if err != nil {
		return nil, err
	}
	members, err := determineMembers(st, op, id, collection.Metadata)
	if err != nil {
		return nil, err
	}
	return &CollectionSummary{
		Ref:        collectionRef,
		Collection: collection,
		Members:    members,
	}, nil
}

// ListCollections enumerates and determines every collection in the estate,
// in canonical enumeration order.
func ListCollections(st store.Store, vis *VisibilitySession) ([]*CollectionSummary, error) {
	refs, err := st.Enumerate("FA-COLLECTION")
	if err != nil {
		return nil, fmt.Errorf("pathfinder: enumerate FA-COLLECTION: %w", err)
	}
	out := make([]*CollectionSummary, 0, len(refs))
	for _, ref := range refs {
		doc, err := st.Retrieve(ref)
		if err != nil {
			return nil, fmt.Errorf("pathfinder: retrieve %s: %w", ref.String(), err)
		}
		if err := vis.Observe(doc); err != nil {
			return nil, fmt.Errorf("pathfinder: corpus view build for %s: %w", ref.String(), err)
		}
		held, err := vis.Evaluate(ref, doc)
		if err != nil {
			return nil, err
		}
		if !held {
			// A visibility-denied collection is counted content-free and
			// excluded from the listing — the listing never widens past the
			// governance gate.
			continue
		}
		collection, err := decodeRecord[gen.Collection](doc)
		if err != nil {
			return nil, err
		}
		members, err := determineMembers(st, "collections", collection.Id, collection.Metadata)
		if err != nil {
			return nil, err
		}
		out = append(out, &CollectionSummary{
			Ref:        ref,
			Collection: collection,
			Members:    members,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Ref.ID < out[j].Ref.ID })
	return out, nil
}

// determineMembers extracts and validates the membership references of one
// collection from its Metadata extension area (PF-SV-1). Absent or empty
// membership is a legitimate determination (a collection is valid with zero
// members, ADR-0125 D-3 empty-validity). Every violation is fail closed.
func determineMembers(st store.Store, op, collectionID string, metadata map[string]any) ([]MemberEntry, error) {
	raw, ok := metadata[MembersMetadataKey]
	if !ok || raw == nil {
		return nil, nil
	}
	entries, ok := raw.([]any)
	if !ok {
		return nil, newError(op, CodeInvalidFilter,
			fmt.Sprintf("collection %s membership carriage is malformed: %q must be a sequence of membership reference mappings (PF-SV-1)", collectionID, MembersMetadataKey))
	}
	members := make([]MemberEntry, 0, len(entries))
	for i, e := range entries {
		entry, ok := e.(map[string]any)
		if !ok {
			return nil, newError(op, CodeInvalidFilter,
				fmt.Sprintf("collection %s membership entry [%d] is malformed: each entry must be a mapping with Class, Id and Membership Type (PF-SV-1)", collectionID, i))
		}
		class, _ := entry["Class"].(string)
		id, _ := entry["Id"].(string)
		mt, _ := entry["Membership Type"].(string)
		if class == "" || id == "" || mt == "" {
			return nil, newError(op, CodeInvalidFilter,
				fmt.Sprintf("collection %s membership entry [%d] is incomplete: Class, Id and Membership Type are all required (PF-SV-1)", collectionID, i))
		}
		if !memberClasses[class] {
			return nil, newError(op, CodeInvalidFilter,
				fmt.Sprintf("collection %s membership entry [%d] declares class %q which is not a member class; Perspectives, Lenses, Vocabulary entries, Understanding Events and Collections are never members (B-4 CB-MEMBER-TYPE; ADR-0125)", collectionID, i, class))
		}
		if !membershipTypes[mt] {
			return nil, newError(op, CodeInvalidFilter,
				fmt.Sprintf("collection %s membership entry [%d] declares membership type %q which is not a member of the register Membership Rules enum (B-4 CB-MEMBERSHIP-TYPE; ADR-0125 D-6)", collectionID, i, mt))
		}
		ref := store.RecordRef{Class: class, ID: id}
		exists, err := st.Exists(ref)
		if err != nil {
			return nil, fmt.Errorf("pathfinder: resolve member %s of collection %s: %w", ref.String(), collectionID, err)
		}
		if !exists {
			return nil, newError(op, CodeUnknownRecord,
				fmt.Sprintf("collection %s membership entry [%d] references %s which does not resolve in the estate; membership references the authoritative artefact (PF-SV-1; PF-E102)", collectionID, i, ref.String()))
		}
		members = append(members, MemberEntry{Class: class, ID: id, MembershipType: mt})
	}
	sort.Slice(members, func(i, j int) bool {
		if members[i].Class != members[j].Class {
			return members[i].Class < members[j].Class
		}
		return members[i].ID < members[j].ID
	})
	return members, nil
}
