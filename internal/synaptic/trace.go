// trace.go — read-only stewardship surfaces of the Synaptic Service:
// relationship explanation (SYNP6 provenance model), relationship trace
// (A1 Part II / AC-11 promotion-traceability reconstruction) and contradiction
// listing with downstream impact assessment (A1 CE-6).
//
// Disclosure posture: a trace reports every link it can reconstruct and
// discloses every link it cannot — missing links are explicitly disclosed,
// never fabricated, never silently elided. The surfaces are read-only: they
// enumerate and retrieve the declared estate through the certified store and
// never persist.
package synaptic

import (
	"fmt"
	"sort"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// TraceStep is one reconstructed link of a promotion-traceability chain.
type TraceStep struct {
	// Kind is the chain role of the record: relationship | decision |
	// assertion | candidate | evidence | source.
	Kind string
	// Ref is the record reference of the link ("CLASS/id").
	Ref string
	// Detail is the reconstructed provenance detail of the link.
	Detail string
}

// TraceResult is the reconstructed promotion chain for one relationship.
type TraceResult struct {
	Subject string
	Steps   []TraceStep
	// Missing are the chain links that could not be reconstructed in the
	// declared estate — disclosed explicitly, never fabricated (A1 AC-11).
	Missing []string
}

// Trace reconstructs the full promotion chain of an active relationship:
//
//	Relationship → Decision → Assertion → Candidate → Evidence → Source
//
// (A1 AC-11). Any accepted relationship shall support the reconstruction
// without external investigation; where a link is absent from the declared
// estate it is disclosed in Missing, never invented.
func Trace(st store.Store, id string) (TraceResult, error) {
	res := TraceResult{Subject: "FA-RELATIONSHIP/" + id}

	rel, err := retrieveRelationship(st, id)
	if err != nil {
		return res, err
	}
	res.Steps = append(res.Steps, TraceStep{
		Kind: "relationship",
		Ref:  "FA-RELATIONSHIP/" + rel.Id,
		Detail: fmt.Sprintf("type %q, acceptance state %q, lifecycle %q, confidence %q, source actor %q",
			rel.Type, rel.RelationshipAcceptanceState, rel.Lifecycle, rel.Confidence, provenanceString(rel, "source_actor")),
	})

	// Decision link (accepted relationships): the Authority map carries the
	// decision reference of record.
	if decisionRef := authorityString(rel, "decision"); decisionRef != "" {
		class, decID, ok := splitRef(decisionRef)
		if !ok {
			res.Missing = append(res.Missing, fmt.Sprintf("decision reference %q is not a parseable record reference", decisionRef))
		} else {
			dec, err := retrieveGovernance(st, decID)
			if err != nil {
				res.Missing = append(res.Missing, fmt.Sprintf("decision record %s: %v", decisionRef, err))
			} else {
				subject := governanceString(dec, "subject")
				res.Steps = append(res.Steps, TraceStep{
					Kind: "decision",
					Ref:  decisionRef,
					Detail: fmt.Sprintf("authority class %q, instrument %q, policy %q, attribution %q, subject %s, recorded %q",
						dec.AuthorityClass, dec.GoverningInstrument,
						governanceString(dec, "policy"), attributionString(dec), subject, dec.ActRecordedAt),
				})
				if class == "FB-GOVERNANCE-RECORDS" {
					// The decision's subject is the assertion of the chain.
					if _, sID, ok := splitRef(subject); ok && sID != id {
						if err := traceRecord(st, sID, &res, 0); err != nil {
							res.Missing = append(res.Missing, err.Error())
						}
					}
				}
			}
		}
	}

	// Derived-From links (assertion / candidate / revision lineage).
	for _, df := range rel.DerivedFrom {
		if df.TargetClass != "FA-RELATIONSHIP" {
			continue
		}
		if err := traceRecord(st, df.Identifier, &res, 0); err != nil {
			res.Missing = append(res.Missing, err.Error())
		}
	}

	// Evidence and source links: the declared evidence of the relationship
	// itself, and the declared source actor.
	for _, ev := range rel.Evidence {
		exists, err := st.Exists(store.RecordRef{Class: ev.TargetClass, ID: ev.Identifier})
		if err != nil {
			return res, store.ET1("synaptic.trace", "ET-1", "exists", fmt.Sprintf("evidence existence check failed: %v", err))
		}
		if exists {
			res.Steps = append(res.Steps, TraceStep{
				Kind:   "evidence",
				Ref:    ev.TargetClass + "/" + ev.Identifier,
				Detail: "declared supporting evidence of the relationship",
			})
		} else {
			res.Missing = append(res.Missing, fmt.Sprintf("declared evidence %s/%s does not resolve in the declared estate", ev.TargetClass, ev.Identifier))
		}
	}
	if actor := provenanceString(rel, "source_actor"); actor != "" {
		res.Steps = append(res.Steps, TraceStep{
			Kind:   "source",
			Ref:    actor,
			Detail: fmt.Sprintf("declared source actor (provenance class %q, created %q)", provenanceString(rel, "source_class"), provenanceString(rel, "created_at")),
		})
	}

	return res, nil
}

// traceRecord walks one FA-RELATIONSHIP link of the chain (assertion →
// candidate) recursively with depth protection, recording steps or disclosing
// missing links. The result is carried by pointer: reconstructed links append
// into the caller's result, never into a discarded copy.
func traceRecord(st store.Store, id string, res *TraceResult, depth int) error {
	if depth > 8 {
		res.Missing = append(res.Missing, fmt.Sprintf("lineage walk beyond declared depth at FA-RELATIONSHIP/%s — cycle or corruption disclosed, never traversed silently", id))
		return nil
	}
	rel, err := retrieveRelationship(st, id)
	if err != nil {
		return fmt.Errorf("lineage record FA-RELATIONSHIP/%s: %v", id, err)
	}
	kind := "assertion"
	if strings.Contains(rel.Id, "rel-cand-") {
		kind = "candidate"
	}
	res.Steps = append(res.Steps, TraceStep{
		Kind: kind,
		Ref:  "FA-RELATIONSHIP/" + rel.Id,
		Detail: fmt.Sprintf("acceptance state %q, type %q, confidence %q, source actor %q",
			rel.RelationshipAcceptanceState, rel.Type, rel.Confidence, provenanceString(rel, "source_actor")),
	})
	for _, df := range rel.DerivedFrom {
		if df.TargetClass != "FA-RELATIONSHIP" {
			continue
		}
		if err := traceRecord(st, df.Identifier, res, depth+1); err != nil {
			res.Missing = append(res.Missing, err.Error())
		}
	}
	return nil
}

// Explain renders the full provenance and lineage explanation of one
// relationship record (SYNP6-T1/T2/T3): original source, full lineage on
// revised records, competing provenance on contradiction entities.
func Explain(st store.Store, id string) (gen.Relationship, error) {
	return retrieveRelationship(st, id)
}

// ListContradictions enumerates the contradiction entities of record in the
// declared estate (WSG-SYNP4): FA-RELATIONSHIP documents carrying a declared
// conflict classification in Metadata. With withImpact set, the downstream
// impact of each contradiction is assessed (A1 CE-6): every relationship whose
// lineage references a contradicted record and every understanding event whose
// input knowledge references one is reported.
func ListContradictions(st store.Store, withImpact bool) ([]*gen.Relationship, map[string][]string, error) {
	refs, err := st.Enumerate("FA-RELATIONSHIP")
	if err != nil {
		return nil, nil, store.ET1("synaptic.contradictions", "ET-1", "enumerate", fmt.Sprintf("relationship enumeration failed: %v", err))
	}
	var entities []*gen.Relationship
	for _, ref := range refs {
		doc, err := st.Retrieve(ref)
		if err != nil {
			return nil, nil, store.ET1("synaptic.contradictions", "ET-1", "retrieve", fmt.Sprintf("relationship retrieval failed: %v", err))
		}
		rel, err := decodeRelationship(doc)
		if err != nil {
			return nil, nil, store.ET1("synaptic.contradictions", "ET-1", "decode", fmt.Sprintf("relationship decode failed: %v", err))
		}
		if ct, ok := rel.Metadata["conflict_type"].(string); ok && ct != "" {
			entities = append(entities, &rel)
		}
	}
	sort.Slice(entities, func(i, j int) bool { return entities[i].Id < entities[j].Id })

	impacts := map[string][]string{}
	if withImpact {
		impacts, err = contradictionImpact(st, entities)
		if err != nil {
			return nil, nil, err
		}
	}
	return entities, impacts, nil
}

// contradictionImpact assesses downstream impact for each contradiction
// entity (A1 CE-6): the conflicting relationships are the entity's
// Contradictions references; dependents are —
//
//   - FA-RELATIONSHIP records whose Derived From or Contradictions reference a
//     conflicting record, and
//   - FA-UNDERSTANDING-EVENT records whose Input Knowledge references a
//     conflicting record.
//
// Contradictions never remain local: their downstream impact is visible.
func contradictionImpact(st store.Store, entities []*gen.Relationship) (map[string][]string, error) {
	impacted := map[string][]string{}

	// Collect the conflicting relationship identifiers per entity.
	pairs := map[string][]string{}
	for _, e := range entities {
		var ids []string
		for _, c := range e.Contradictions {
			if c.TargetClass == "FA-RELATIONSHIP" {
				ids = append(ids, c.Identifier)
			}
		}
		pairs[e.Id] = ids
	}
	conflicting := map[string]bool{}
	for _, ids := range pairs {
		for _, id := range ids {
			conflicting[id] = true
		}
	}

	// The claims in tension are themselves the minimum visible footprint of a
	// contradiction (A1 CE-6: the contradiction never remains local — at
	// minimum, the conflicting relationships of record are visible as the
	// impact surface of the entity). Downstream dependents are reported
	// additionally below.
	for eid, ids := range pairs {
		for _, id := range ids {
			impacted[eid] = append(impacted[eid], "FA-RELATIONSHIP/"+id+" (claim in tension — conflicting relationship of record)")
		}
	}

	// Relationship-plane dependents.
	relRefs, err := st.Enumerate("FA-RELATIONSHIP")
	if err != nil {
		return nil, store.ET1("synaptic.contradictions", "ET-1", "enumerate", fmt.Sprintf("relationship enumeration failed: %v", err))
	}
	for _, ref := range relRefs {
		doc, err := st.Retrieve(ref)
		if err != nil {
			return nil, store.ET1("synaptic.contradictions", "ET-1", "retrieve", fmt.Sprintf("relationship retrieval failed: %v", err))
		}
		rel, err := decodeRelationship(doc)
		if err != nil {
			return nil, store.ET1("synaptic.contradictions", "ET-1", "decode", fmt.Sprintf("relationship decode failed: %v", err))
		}
		for _, df := range rel.DerivedFrom {
			if df.TargetClass == "FA-RELATIONSHIP" && conflicting[df.Identifier] {
				for eid := range pairs {
					if containsID(pairs[eid], df.Identifier) {
						impacted[eid] = append(impacted[eid], "FA-RELATIONSHIP/"+rel.Id+" (derived from a conflicting relationship)")
					}
				}
			}
		}
		for _, c := range rel.Contradictions {
			if c.TargetClass == "FA-RELATIONSHIP" && conflicting[c.Identifier] && rel.Metadata["conflict_type"] == nil {
				for eid := range pairs {
					if containsID(pairs[eid], c.Identifier) {
						impacted[eid] = append(impacted[eid], "FA-RELATIONSHIP/"+rel.Id+" (declares contradiction with a conflicting relationship)")
					}
				}
			}
		}
	}

	// Understanding-plane dependents (A1 CE-6: downstream impact visible to
	// understanding formation). An estate with no understanding events
	// enumerates empty and carries no understanding-plane impact.
	ueRefs, err := st.Enumerate("FA-UNDERSTANDING-EVENT")
	if err != nil {
		return nil, store.ET1("synaptic.contradictions", "ET-1", "enumerate", fmt.Sprintf("understanding-event enumeration failed: %v", err))
	}
	for _, ref := range ueRefs {
		doc, err := st.Retrieve(ref)
		if err != nil {
			return nil, store.ET1("synaptic.contradictions", "ET-1", "retrieve", fmt.Sprintf("understanding-event retrieval failed: %v", err))
		}
		var e struct {
			Object gen.UnderstandingEvent `yaml:"object"`
		}
		if err := yaml.Unmarshal(doc, &e); err != nil {
			return nil, store.ET1("synaptic.contradictions", "ET-1", "decode", fmt.Sprintf("understanding-event decode failed: %v", err))
		}
		for _, ik := range e.Object.InputKnowledge {
			if ik.TargetClass == "FA-RELATIONSHIP" && conflicting[ik.Identifier] {
				for eid := range pairs {
					if containsID(pairs[eid], ik.Identifier) {
						impacted[eid] = append(impacted[eid], "FA-UNDERSTANDING-EVENT/"+e.Object.Id+" (input knowledge references a conflicting relationship)")
					}
				}
			}
		}
	}
	return impacted, nil
}

func containsID(ids []string, id string) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

// — estate readers ————————————————————————————————————————————————————————

func retrieveRelationship(st store.Store, id string) (gen.Relationship, error) {
	ref := store.RecordRef{Class: "FA-RELATIONSHIP", ID: id}
	doc, err := st.Retrieve(ref)
	if err != nil {
		return gen.Relationship{}, err
	}
	return decodeRelationship(doc)
}

func retrieveGovernance(st store.Store, id string) (gen.GovernanceRecords, error) {
	ref := store.RecordRef{Class: "FB-GOVERNANCE-RECORDS", ID: id}
	doc, err := st.Retrieve(ref)
	if err != nil {
		return gen.GovernanceRecords{}, err
	}
	var e struct {
		Object gen.GovernanceRecords `yaml:"object"`
	}
	if err := yaml.Unmarshal(doc, &e); err != nil {
		return gen.GovernanceRecords{}, fmt.Errorf("synaptic: governance decode: %w", err)
	}
	return e.Object, nil
}

func splitRef(s string) (class, id string, ok bool) {
	parts := strings.SplitN(s, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func authorityString(rel gen.Relationship, key string) string {
	if rel.Authority == nil {
		return ""
	}
	if v, ok := rel.Authority[key].(string); ok {
		return v
	}
	return ""
}

func governanceString(rec gen.GovernanceRecords, key string) string {
	if rec.GovernanceAct == nil {
		return ""
	}
	if v, ok := rec.GovernanceAct[key].(string); ok {
		return v
	}
	return ""
}

func attributionString(rec gen.GovernanceRecords) string {
	if len(rec.Attribution) == 0 {
		return "(none — policy instrument act)"
	}
	keys := make([]string, 0, len(rec.Attribution))
	for k := range rec.Attribution {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%v", k, rec.Attribution[k]))
	}
	return strings.Join(parts, "; ")
}
