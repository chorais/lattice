// tension.go — the first derivation surface of the Tension primitive
// (AUTHORITY-ECOS-F-17-WS-G-TENSION-IMPLEMENTATION-01 TI-4): Relationship
// Tension derived over the Synaptic relationship graph of record.
//
// Doctrine posture of record (ADR-0160; TENSION-DEFINITION-01-DISPOSITION-01;
// TENSION-IMPLEMENTATION-DESIGN-01-DISPOSITION-01):
//
//   - Derivation Without Ownership: Synaptic observes, derives, emits and
//     exposes relationship tension; it never owns, scores, redefines or
//     persists the primitive. No FA-TENSION record class is written (TIT-10);
//     the surface is read-only over the estate (Enumerate/Retrieve only).
//   - The primitive is Derived and Recreatable: equivalent underlying state
//     produces equivalent assessments — the derivation is a pure function of
//     the estate bytes of record, with no wall clock, randomness or
//     environment dependence.
//   - Tension is an Advisory Signal: nothing here informs governance routing,
//     classification or persistence behaviour; the pipeline of record is
//     untouched.
//
// Derivation drivers realised (TDI-D6 accepted set, TI-4): contradiction,
// support/opposition balance, confidence reversal, provenance divergence.
// Temporal instability is deliberately NOT a contributor: temporally distinct
// claims declare disjoint validity windows and are distinct claims, not
// opposing influence (A1 CE-4) — the derivation declares no temporal driver.
package synaptic

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"sort"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/tension"
)

// TensionDerivationRevision is the derivation revision of record for the
// Synaptic relationship-tension surface. It is pinned by test to
// tension.DefaultPolicy().Revision — the two declarations are one revision of
// record, and a drift between them is a test failure, never a silent
// re-interpretation (TDI-D1 revision participation).
const TensionDerivationRevision = "tension-derivation-r1"

// TensionStage is the ET-1 operational stage of record for derivation
// failures. Derivation is a read-path operational surface: a failure is typed,
// never a silent empty derivation.
const TensionStage = "synaptic.tension"

// severityBase is the declared base weight of a contradiction entity's
// opposing influence by surfaced severity (A1 conflict model).
func severityBase(severity string) (float64, error) {
	switch severity {
	case "high":
		return 0.9, nil
	case "medium":
		return 0.6, nil
	case "low":
		return 0.3, nil
	}
	return 0, store.ET1(TensionStage, "ET-1", "derive", fmt.Sprintf("contradiction entity carries undeclared severity %q — severity of record is high, medium or low; unknown severity is a typed failure, never a silent default", severity))
}

// isNegationForm reports whether a relationship type is a governed negation
// spelling under the declared NegationPairs map of record. Written locally:
// the negation family is the oppose side of the balance driver.
func isNegationForm(t string) bool {
	for _, neg := range NegationPairs {
		if t == neg {
			return true
		}
	}
	return false
}

// balanceSide resolves the balance side of record for a relationship type:
// the support family affirms the connection, the oppose family and the
// governed negation spellings oppose it. A neutral type — including a
// pending-vocabulary spelling under review — declares no balance side: it
// contributes no affirmed or opposed influence to the scope.
func balanceSide(relType string) string {
	switch {
	case supportFamily[relType]:
		return tension.SideBalanceAffirm
	case opposeFamily[relType] || isNegationForm(relType):
		return tension.SideBalanceOppose
	}
	return ""
}

// isContradictionEntity reports whether a relationship record is a surfaced
// contradiction entity of record (WSG-SYNP4): an FA-RELATIONSHIP carrying a
// non-empty declared conflict_type in its Metadata.
func isContradictionEntity(rel gen.Relationship) bool {
	if rel.Metadata == nil {
		return false
	}
	v, ok := rel.Metadata["conflict_type"].(string)
	return ok && strings.TrimSpace(v) != ""
}

// relationshipScope renders the scope identity of record for a relationship
// record: the sorted class-qualified participant pair. The scope is the
// assessment identity anchor — two records of the same connection share one
// scope; different connections never do.
func relationshipScope(rel gen.Relationship) (string, error) {
	if len(rel.Participants) < 2 {
		return "", store.ET1(TensionStage, "ET-1", "derive", fmt.Sprintf("relationship %s declares %d participants — a relationship scope of record is the sorted participant pair; fewer than two participants is a typed failure", rel.Id, len(rel.Participants)))
	}
	parts := relationshipParticipantSet(rel)
	return parts[0] + "->" + parts[1], nil
}

// relRecord is one loaded FA-RELATIONSHIP record of the estate with its
// derivation-resolved facts of record.
type relRecord struct {
	ref    store.RecordRef
	rel    gen.Relationship
	digest string
	conf   float64
}

// storeDigestResolver adapts the estate to the primitive's DigestResolver
// contract: the content digest of record is sha256 over the store's raw
// record bytes — the digest convention of record. Resolution failure is a
// typed derivation failure, never a silent empty digest.
type storeDigestResolver struct{ st store.Store }

func (r storeDigestResolver) RecordDigest(recordType, recordID string) (string, error) {
	if recordType != "FA-RELATIONSHIP" {
		return "", store.ET1(TensionStage, "ET-1", "resolve", fmt.Sprintf("digest resolution requested for undeclared record class %q — the relationship derivation surface resolves FA-RELATIONSHIP records of record", recordType))
	}
	doc, err := r.st.Retrieve(store.RecordRef{Class: recordType, ID: recordID})
	if err != nil {
		return "", store.ET1(TensionStage, "ET-1", "resolve", fmt.Sprintf("digest resolution failed for %s/%s: %v", recordType, recordID, err))
	}
	sum := sha256.Sum256(doc)
	return hex.EncodeToString(sum[:]), nil
}

// loadRelationshipEstate loads the FA-RELATIONSHIP graph of record:
// enumerate (deterministic order), retrieve raw bytes, resolve digests,
// decode and parse declared confidence — fail-closed at every step.
func loadRelationshipEstate(st store.Store) ([]relRecord, error) {
	refs, err := st.Enumerate("FA-RELATIONSHIP")
	if err != nil {
		return nil, store.ET1(TensionStage, "ET-1", "enumerate", fmt.Sprintf("relationship graph enumeration failed: %v", err))
	}
	resolver := storeDigestResolver{st: st}
	records := make([]relRecord, 0, len(refs))
	for _, ref := range refs {
		digest, err := resolver.RecordDigest(ref.Class, ref.ID)
		if err != nil {
			return nil, err
		}
		doc, err := st.Retrieve(ref)
		if err != nil {
			return nil, store.ET1(TensionStage, "ET-1", "retrieve", fmt.Sprintf("relationship %s retrieval failed: %v", ref.ID, err))
		}
		rel, err := decodeRelationship(doc)
		if err != nil {
			return nil, store.ET1(TensionStage, "ET-1", "decode", fmt.Sprintf("relationship %s decode failed: %v", ref.ID, err))
		}
		conf, err := parseConfidence(rel.Confidence)
		if err != nil {
			return nil, store.ET1(TensionStage, "ET-1", "derive", fmt.Sprintf("relationship %s carries undeclared confidence %q — declared confidence of record is a decimal in [0.0, 1.0]; an unparseable confidence is a typed failure, never a silent coercion", ref.ID, rel.Confidence))
		}
		records = append(records, relRecord{ref: ref, rel: rel, digest: digest, conf: conf})
	}
	return records, nil
}

// contributor is the derivation surface's constructor for a primitive
// contributor of record. A zero-weight contribution carries no influence — a
// declared confidence of 0.0 contributes nothing to opposing influence — so a
// zero weight yields an empty contributor rather than a refusal at the
// assessment plane; add discards empty contributors.
func contributor(scope string, rec relRecord, side, driver string) tension.TensionContributor {
	if rec.conf <= 0 {
		return tension.TensionContributor{}
	}
	return tension.TensionContributor{
		RecordType: "FA-RELATIONSHIP",
		RecordID:   rec.rel.Id,
		Digest:     rec.digest,
		Side:       side,
		Weight:     rec.conf,
		Driver:     driver,
	}
}

// DeriveRelationshipTensionSignals derives the relationship-tension signals
// of record over the estate's relationship graph. The derivation is read-only
// and deterministic: it is a pure function of the estate bytes, executed in
// the store's canonical enumeration order.
//
// Derivation passes of record (each entity-bearing record participates in the
// contradiction pass alone; ordinary records participate in the balance,
// provenance and reversal passes):
//
//  1. Contradiction pass — every surfaced contradiction entity contributes
//     its left and right claim sides over the entity's participant scope,
//     weighted by the declared severity base plus the entity's evidence
//     floor. A contradiction entity contributes to no other pass.
//  2. Balance pass — every ordinary record contributes its balance side
//     (support family affirms; oppose family and governed negation spellings
//     oppose) weighted by its declared confidence. Ordinary records are rung-
//     reduced (F3-FC1 posture, mirrored from Stage 4) within the provenance
//     chain of record: the candidate, assertion and accepted records of one
//     claim chain are ONE claim at three lifecycle rungs, and the Accepted
//     rung speaks for the chain when one stands. A rung of a divergent
//     provenance chain never reduces — provenance chains are retained in
//     full (A1 CE-7).
//  3. Provenance pass — over each (scope, type) claim group carrying two or
//     more distinct declared source actors, every record contributes its
//     provenance side. No provenance is never a side.
//  4. Reversal pass — (a) lineage: a record whose Derived From lineage
//     ancestor carries a confidence at or beyond the declared reversal delta
//     contributes prior/revised sides (dormant under the current pipeline
//     posture: revisions are never silently promoted); (b) claim group: over
//     each (scope, type, actor) group whose declared confidence spread is at
//     or beyond the reversal delta of record, the standing prior and the
//     challenger revised contribute their sides — the CE-3 posture, where the
//     accepted rung of record and the challenger both stand in the graph.
//
// A scope carries a signal only when two or more distinct sides stand in it:
// agreement, however loud, is not unresolved opposing influence.
func DeriveRelationshipTensionSignals(st store.Store) ([]tension.TensionSignal, error) {
	records, err := loadRelationshipEstate(st)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]*relRecord, len(records))
	for i := range records {
		byID[records[i].rel.Id] = &records[i]
	}

	// Lifecycle-rung reduction (F3-FC1 posture, mirrored from
	// classifyAgainstGraph), scoped to the provenance chain of record: the
	// candidate, assertion and accepted records of one claim chain are ONE
	// claim at three lifecycle rungs, not three competing claims — but only
	// within one declared provenance chain. Unresolved opposing influence
	// counts claims, never lifecycle duplicates of a claim: a lower rung of a
	// claim whose Accepted rung stands in the graph contributes nothing on its
	// own — the accepted record speaks for the claim — when it belongs to the
	// accepted rung's provenance chain (the same declared source actor) and
	// carries the accepted rung's declared confidence. Three postures stand
	// rather than reduce:
	//
	//   - A lower rung carrying a divergent declared confidence stands: it is
	//     the unresolved challenger posture of record (A1 CE-3) — the accepted
	//     record no longer speaks for it, and the confidence reversal between
	//     them is exactly what the reversal driver derives from.
	//   - A lower rung of a divergent provenance chain stands, whatever its
	//     confidence: it is a competing provenance declaration, never a
	//     lifecycle duplicate of the accepted record — provenance chains are
	//     retained in full, no provenance collapse (A1 CE-7). The divergent
	//     chain's divergence is exactly what the provenance driver derives
	//     from.
	//   - A claim with no accepted rung stands through every rung it holds.
	acceptedClaims := map[string]string{}
	for i := range records {
		rec := &records[i]
		if rec.rel.RelationshipAcceptanceState != RungAccepted {
			continue
		}
		key := claimKey(rec.rel)
		if prev, ok := acceptedClaims[key]; ok && rec.rel.Id < prev {
			acceptedClaims[key] = rec.rel.Id
		} else if !ok {
			acceptedClaims[key] = rec.rel.Id
		}
	}
	acceptedConf := map[string]float64{}
	acceptedActor := map[string]string{}
	for i := range records {
		rec := &records[i]
		key := claimKey(rec.rel)
		if rec.rel.RelationshipAcceptanceState != RungAccepted || acceptedClaims[key] != rec.rel.Id {
			continue
		}
		acceptedConf[key] = rec.conf
		acceptedActor[key] = provenanceString(rec.rel, "source_actor")
	}

	byScope := map[string][]tension.TensionContributor{}
	add := func(scope string, c tension.TensionContributor) {
		if c.Side == "" {
			return
		}
		byScope[scope] = append(byScope[scope], c)
	}

	// — Pass 1: contradiction entities.
	for i := range records {
		rec := &records[i]
		if !isContradictionEntity(rec.rel) {
			continue
		}
		scope, err := relationshipScope(rec.rel)
		if err != nil {
			return nil, err
		}
		severity, _ := rec.rel.Metadata["severity"].(string)
		base, err := severityBase(severity)
		if err != nil {
			return nil, err
		}
		weight := base + 0.05*float64(len(rec.rel.Evidence))
		if weight > 1 {
			weight = 1
		}
		if len(rec.rel.Contradictions) < 2 {
			return nil, store.ET1(TensionStage, "ET-1", "derive", fmt.Sprintf("contradiction entity %s declares %d contradiction references — the contradiction pair of record is a resolvable left/right pair, never a partial pair", rec.rel.Id, len(rec.rel.Contradictions)))
		}
		for _, ref := range []struct {
			side string
			r    gen.RecordReference
		}{
			{tension.SideContradictionLeft, rec.rel.Contradictions[0]},
			{tension.SideContradictionRight, rec.rel.Contradictions[1]},
		} {
			claim, ok := byID[ref.r.Identifier]
			if !ok {
				return nil, store.ET1(TensionStage, "ET-1", "derive", fmt.Sprintf("contradiction entity %s references relationship %s on side %s which does not resolve in the declared estate — the contradiction pair of record is a resolvable pair, never a phantom", rec.rel.Id, ref.r.Identifier, ref.side))
			}
			add(scope, tension.TensionContributor{
				RecordType: "FA-RELATIONSHIP",
				RecordID:   claim.rel.Id,
				Digest:     claim.digest,
				Side:       ref.side,
				Weight:     weight,
				Driver:     tension.DriverContradiction,
			})
		}
	}

	// Ordinary records partition for the remaining passes: non-entity records
	// that are not a confidence-agreeing lower rung of a claim whose Accepted
	// rung stands.
	ordinary := make([]*relRecord, 0, len(records))
	for i := range records {
		rec := &records[i]
		rel := rec.rel
		if isContradictionEntity(rel) {
			continue
		}
		key := claimKey(rel)
		if rel.RelationshipAcceptanceState != RungAccepted && acceptedClaims[key] != "" &&
			rec.conf == acceptedConf[key] &&
			provenanceString(rel, "source_actor") == acceptedActor[key] {
			continue
		}
		ordinary = append(ordinary, &records[i])
	}

	// — Pass 2: balance.
	for _, rec := range ordinary {
		scope, err := relationshipScope(rec.rel)
		if err != nil {
			return nil, err
		}
		side := balanceSide(strings.TrimSpace(rec.rel.Type))
		if side == "" {
			continue
		}
		add(scope, contributor(scope, *rec, side, tension.DriverBalance))
	}

	// — Pass 3: provenance divergence, grouped by (scope, type).
	provGroups := map[string][]*relRecord{}
	for _, rec := range ordinary {
		scope, err := relationshipScope(rec.rel)
		if err != nil {
			return nil, err
		}
		key := scope + "\x00" + strings.TrimSpace(rec.rel.Type)
		provGroups[key] = append(provGroups[key], rec)
	}
	provKeys := make([]string, 0, len(provGroups))
	for k := range provGroups {
		provKeys = append(provKeys, k)
	}
	sort.Strings(provKeys)
	for _, key := range provKeys {
		group := provGroups[key]
		actors := map[string]bool{}
		for _, rec := range group {
			if actor := provenanceString(rec.rel, "source_actor"); actor != "" {
				actors[actor] = true
			}
		}
		if len(actors) < 2 {
			continue
		}
		for _, rec := range group {
			actor := provenanceString(rec.rel, "source_actor")
			if actor == "" {
				continue
			}
			scope, err := relationshipScope(rec.rel)
			if err != nil {
				return nil, err
			}
			add(scope, contributor(scope, *rec, tension.SidePrefixProvenance+actor, tension.DriverProvenance))
		}
	}

	// — Pass 4a: reversal over declared lineage (Derived From).
	for _, rec := range ordinary {
		for _, ref := range rec.rel.DerivedFrom {
			if ref.TargetClass != "FA-RELATIONSHIP" {
				continue
			}
			ancestor, ok := byID[ref.Identifier]
			if !ok {
				return nil, store.ET1(TensionStage, "ET-1", "derive", fmt.Sprintf("relationship %s declares Derived From lineage reference %s which does not resolve in the declared estate — lineage of record is a resolvable chain, never a phantom", rec.rel.Id, ref.Identifier))
			}
			delta := math.Abs(rec.conf - ancestor.conf)
			if delta < ReversalDelta || ancestor.rel.Id == rec.rel.Id {
				continue
			}
			scope, err := relationshipScope(rec.rel)
			if err != nil {
				return nil, err
			}
			add(scope, contributor(scope, *ancestor, tension.SideReversalPrior, tension.DriverReversal))
			add(scope, contributor(scope, *rec, tension.SideReversalRevised, tension.DriverReversal))
		}
	}

	// — Pass 4b: reversal over claim groups (scope, type, actor) — the CE-3
	// posture of record.
	type claimGroup struct {
		recs []*relRecord
	}
	groups := map[string]*claimGroup{}
	groupOrder := make([]string, 0, len(ordinary))
	for _, rec := range ordinary {
		scope, err := relationshipScope(rec.rel)
		if err != nil {
			return nil, err
		}
		key := strings.Join([]string{
			scope, strings.TrimSpace(rec.rel.Type), provenanceString(rec.rel, "source_actor"),
		}, "\x00")
		if _, ok := groups[key]; !ok {
			groups[key] = &claimGroup{}
			groupOrder = append(groupOrder, key)
		}
		groups[key].recs = append(groups[key].recs, rec)
	}
	sort.Strings(groupOrder)
	for _, key := range groupOrder {
		group := groups[key].recs
		if len(group) < 2 {
			continue
		}
		min, max := group[0].conf, group[0].conf
		for _, rec := range group {
			if rec.conf < min {
				min = rec.conf
			}
			if rec.conf > max {
				max = rec.conf
			}
		}
		if max-min < ReversalDelta {
			continue
		}
		// The standing prior of record: the Accepted rung of the claim (lowest
		// identifier when several stand) when one stands in the group, else the
		// lowest record identifier of the group.
		prior := group[0]
		accepted := false
		for _, rec := range group {
			recAccepted := rec.rel.RelationshipAcceptanceState == RungAccepted
			switch {
			case recAccepted && !accepted:
				prior, accepted = rec, true
			case recAccepted == accepted && rec.rel.Id < prior.rel.Id:
				prior = rec
			}
		}
		// The challenger revised of record: the endpoint maximising the
		// declared confidence distance from the prior, lowest identifier on
		// ties.
		revised := group[0]
		if revised.rel.Id == prior.rel.Id && len(group) > 1 {
			revised = group[1]
		}
		best := math.Abs(revised.conf - prior.conf)
		for _, rec := range group {
			if rec.rel.Id == prior.rel.Id {
				continue
			}
			d := math.Abs(rec.conf - prior.conf)
			if d > best || (d == best && rec.rel.Id < revised.rel.Id) {
				revised = rec
				best = d
			}
		}
		if revised.rel.Id == prior.rel.Id {
			continue
		}
		scope, err := relationshipScope(prior.rel)
		if err != nil {
			return nil, err
		}
		add(scope, contributor(scope, *prior, tension.SideReversalPrior, tension.DriverReversal))
		add(scope, contributor(scope, *revised, tension.SideReversalRevised, tension.DriverReversal))
	}

	// — Signal assembly: a scope signals only with two or more distinct sides.
	scopes := make([]string, 0, len(byScope))
	for scope, contribs := range byScope {
		sides := map[string]bool{}
		for _, c := range contribs {
			sides[c.Side] = true
		}
		if len(sides) < 2 {
			continue
		}
		scopes = append(scopes, scope)
	}
	sort.Strings(scopes)
	signals := make([]tension.TensionSignal, 0, len(scopes))
	for _, scope := range scopes {
		contribs := byScope[scope]
		sortContributorSet(contribs)
		signals = append(signals, tension.TensionSignal{
			Scope:        scope,
			Axis:         tension.AxisRelationship,
			Contributors: contribs,
		})
	}
	return signals, nil
}

// sortContributorSet orders a contributor set with the same total
// deterministic order the assessment plane applies — identical contributor
// sets always render identical signals.
func sortContributorSet(contribs []tension.TensionContributor) {
	sort.Slice(contribs, func(i, j int) bool {
		a, b := contribs[i], contribs[j]
		if a.RecordType != b.RecordType {
			return a.RecordType < b.RecordType
		}
		if a.RecordID != b.RecordID {
			return a.RecordID < b.RecordID
		}
		if a.Side != b.Side {
			return a.Side < b.Side
		}
		if a.Driver != b.Driver {
			return a.Driver < b.Driver
		}
		return a.Digest < b.Digest
	})
}

// AssessRelationshipTension derives and assesses the relationship tension of
// record over the estate — the read-only surfacing posture of record (TI-6).
// The result is the assessment set of record: one assessment per signalling
// scope, band of record (scopes assessing NONE are not surfaced), sorted by
// scope. Nothing is persisted; no governance state is touched.
func AssessRelationshipTension(st store.Store) ([]tension.TensionAssessment, error) {
	signals, err := DeriveRelationshipTensionSignals(st)
	if err != nil {
		return nil, err
	}
	policy := tension.Policy{Revision: TensionDerivationRevision}
	out := make([]tension.TensionAssessment, 0, len(signals))
	for _, sig := range signals {
		a, err := tension.Assess(policy, sig)
		if err != nil {
			return nil, store.ET1(TensionStage, "ET-1", "assess", fmt.Sprintf("assessment of scope %q failed: %v", sig.Scope, err))
		}
		if a.Band == tension.BandNone {
			continue
		}
		out = append(out, a)
	}
	return out, nil
}
