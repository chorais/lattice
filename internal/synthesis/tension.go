// tension.go — the Understanding Tension derivation surface of record
// (AUTHORITY-ECOS-F-17-WS-G-UNDERSTANDING-TENSION-REALISATION-01): the
// understanding axis of the Tension primitive, derived over the Synthesis
// understanding estate (TDI-D3 §4 designates Synthesis the Understanding
// provider; TDI-D6 matrix Input 6).
//
// Doctrine posture of record (ADR-0160 §5; TDI-D6; the commission of record):
//
//   - Derivation Without Ownership: Synthesis observes, derives and exposes
//     understanding tension; it never owns, scores, redefines or persists
//     the primitive. No record class is written; the surface is read-only
//     over the estate (Enumerate/Retrieve only) — the same posture proven
//     for the relationship surface (TI-4/TI-6).
//   - The primitive is Derived and Recreatable: the derivation is a pure
//     function of the estate bytes of record — no wall clock, randomness or
//     environment dependence. Equivalent inputs produce equivalent tension
//     outputs with variance NONE (UTT-3/UTT-4/UTT-5).
//   - Tension is an Advisory Signal (UT-3): visibility influence YES,
//     decision influence NO. Nothing here changes corpus selection,
//     understanding selection, governance decisions or conditioning
//     behaviour; the formation pipeline of record is untouched.
//   - Understanding Divergence is the driver of record: competing formed
//     outcomes over the same formation scope, and recorded conceptual
//     opposition between formed outcomes. Engram candidates never feed
//     derivation (TR-D6-6); duplicates are certainty, never competition
//     (TDI-D6 rejected-inputs).
package synthesis

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/tension"
	understanding "github.com/chorais/lattice/internal/understanding"

	"gopkg.in/yaml.v3"
)

// UnderstandingDerivationRevision is the derivation revision of record for
// the Synthesis understanding-tension surface. It is pinned by test to
// tension.DefaultPolicy().Revision — the two declarations are one revision
// of record, and a drift between them is a test failure, never a silent
// re-interpretation (TDI-D1 revision participation; the synaptic surface
// declares the identical revision).
const UnderstandingDerivationRevision = "tension-derivation-r1"

// UnderstandingTensionStage is the ET-1 operational stage of record for
// derivation failures. Derivation is a read-path operational surface: a
// failure is typed, never a silent empty derivation.
const UnderstandingTensionStage = "synthesis.tension"

// UnderstandingDivergenceWeight is the declared influence magnitude of one
// formed understanding's standing posture within its scope of record. The
// weight is uniform: divergence-of-record is a fact of formation, not a
// confidence judgement — every formed outcome that stands competes with the
// same declared magnitude. Two canonical sides of one standing posture
// aggregate to 0.6 — the HIGH band of record (TDI-D6 band ladder).
const UnderstandingDivergenceWeight = 0.6

// oppositionMarkerKey is the declared Metadata key of recorded conceptual
// opposition (UT-2 recorded-opposition input). The marker value is either a
// single understanding identifier or a sequence of identifiers.
const oppositionMarkerKey = "conceptual-opposition"

// understandingDivergenceDigestInput is the divergence-digest input surface
// of record: the formed outcome of the understanding — its results, its
// signals and its canonical input digests — deliberately excluding record
// identity fields (Id, Namespace, Name, Version, lineage, provenance). Two
// formed outcomes with the same divergence digest are EQUIVALENT: equivalent
// formed outcomes never compete (duplicates are certainty, TDI-D6); record
// identity is not formation identity.
type understandingDivergenceDigestInput struct {
	UnderstandingResults  []map[string]any `yaml:"Understanding Results"`
	UnderstandingSignals  []map[string]any `yaml:"Understanding Signals"`
	CanonicalInputDigests map[string]any   `yaml:"Canonical Input Digests"`
}

// DivergenceDigest computes the divergence digest of record for one formed
// understanding: the SHA-256 digest over the canonical rendering of the
// divergence-input surface (hex-encoded). It is the identity of the formed
// OUTCOME, not of the record — the side discriminator of the understanding
// axis (tension.SidePrefixUnderstanding).
func DivergenceDigest(a gen.Understanding) (string, error) {
	data, err := yaml.Marshal(understandingDivergenceDigestInput{
		UnderstandingResults:  a.UnderstandingResults,
		UnderstandingSignals:  a.UnderstandingSignals,
		CanonicalInputDigests: a.CanonicalInputDigests,
	})
	if err != nil {
		return "", store.ET1(UnderstandingTensionStage, "ET-1", "derive",
			fmt.Sprintf("understanding %s divergence-digest rendering failed: %v", a.Id, err))
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// formationScopeOf resolves the formation scope of record for one formed
// understanding: the declared reasoning-goal replay pin — the question of
// record the understanding was formed against. Understandings formed over
// the same reasoning-goal compete within one scope; understandings formed
// over different reasoning-goals never do. A missing, non-string or empty
// pin is a typed refusal: without a question of record the understanding has
// no formation scope, and an unscoped outcome can never stand in opposition.
func formationScopeOf(a gen.Understanding) (string, error) {
	v, ok := a.ReplayPins["reasoning-goal"]
	if !ok {
		return "", store.ET1(UnderstandingTensionStage, "ET-1", "derive",
			fmt.Sprintf("understanding %s declares no reasoning-goal replay pin — the formation scope of record is the declared reasoning-goal; an understanding without a question of record cannot participate in divergence derivation", a.Id))
	}
	goal, ok := v.(string)
	if !ok || strings.TrimSpace(goal) == "" {
		return "", store.ET1(UnderstandingTensionStage, "ET-1", "derive",
			fmt.Sprintf("understanding %s carries a non-string or empty reasoning-goal replay pin — the formation scope of record is a declared non-empty reasoning-goal; an unpinnable scope is a typed failure, never a silent default", a.Id))
	}
	return strings.TrimSpace(goal), nil
}

// oppositionTargets resolves the recorded conceptual opposition of one
// formed understanding: the understanding identifiers it declares opposition
// against, in sorted order. The marker is declared Metadata under
// oppositionMarkerKey — either a single identifier string or a sequence of
// identifier strings. A malformed marker (non-string element, empty
// identifier) is a typed refusal: opposition of record is a declared fact,
// never a silently dropped declaration.
func oppositionTargets(a gen.Understanding) ([]string, error) {
	if a.Metadata == nil {
		return nil, nil
	}
	v, ok := a.Metadata[oppositionMarkerKey]
	if !ok {
		return nil, nil
	}
	switch m := v.(type) {
	case string:
		id := strings.TrimSpace(m)
		if id == "" {
			return nil, store.ET1(UnderstandingTensionStage, "ET-1", "derive",
				fmt.Sprintf("understanding %s declares an empty conceptual-opposition target — recorded opposition of record names a resolvable understanding, never a phantom", a.Id))
		}
		return []string{id}, nil
	case []any:
		seen := map[string]bool{}
		targets := make([]string, 0, len(m))
		for _, e := range m {
			id, ok := e.(string)
			if !ok || strings.TrimSpace(id) == "" {
				return nil, store.ET1(UnderstandingTensionStage, "ET-1", "derive",
					fmt.Sprintf("understanding %s declares a malformed conceptual-opposition marker (non-string or empty element) — recorded opposition of record is a declared identifier sequence, never a partial or malformed declaration", a.Id))
			}
			id = strings.TrimSpace(id)
			if !seen[id] {
				seen[id] = true
				targets = append(targets, id)
			}
		}
		sort.Strings(targets)
		return targets, nil
	default:
		return nil, store.ET1(UnderstandingTensionStage, "ET-1", "derive",
			fmt.Sprintf("understanding %s declares a conceptual-opposition marker of undeclared type %T — recorded opposition of record is a declared identifier or identifier sequence; an undeclared type is a typed failure, never a silent coercion", a.Id, v))
	}
}

// oppositionPair is one resolved recorded-opposition pair of record: the
// marker holder and the target it declares against, carried with the sorted
// pair identity of record — the unordered resolution that lets mutual
// declarations dedupe to one scope (UTT-N4).
type oppositionPair struct {
	holder *understandingRecord
	target *understandingRecord
	first  string
	second string
}

// understandingRecord is one loaded ECOS-UNDERSTANDING record of the estate
// with its derivation-resolved facts of record.
type understandingRecord struct {
	a          gen.Understanding
	divergence string
	scope      string
	superseded bool
}

// loadUnderstandingEstate loads the understanding estate of record:
// enumerate (deterministic order), verify each record's carried canonical
// production digest against its recomputed digest-input surface (the
// replay-metadata integrity of record — a corrupted digest is a typed
// refusal, never a derivation over unverified state), resolve the divergence
// digest and formation scope, and mark the superseded set of record: any
// understanding targeted by a Supersedes reference of an admitted
// understanding is superseded, and a superseded understanding stands in no
// derivation (supersession is the resolution of record — historical truth is
// preserved forever and disclosed; current truth alone is served,
// IPD-PD-10). Fail-closed at every step.
func loadUnderstandingEstate(st store.Store) ([]understandingRecord, error) {
	upath, err := understanding.New(st, registryseam.RegisterRevision)
	if err != nil {
		return nil, store.ET1(UnderstandingTensionStage, "ET-1", "open", fmt.Sprintf("understanding path construction failed: %v", err))
	}
	records, err := upath.Enumerate()
	if err != nil {
		return nil, store.ET1(UnderstandingTensionStage, "ET-1", "enumerate", fmt.Sprintf("understanding estate enumeration failed: %v", err))
	}
	out := make([]understandingRecord, 0, len(records))
	superseded := map[string]bool{}
	for _, a := range records {
		for _, ref := range a.Supersedes {
			if ref.TargetClass == understanding.ClassUnderstanding {
				superseded[ref.Identifier] = true
			}
		}
	}
	for _, a := range records {
		computed, err := understanding.ComputeDigest(a)
		if err != nil {
			return nil, store.ET1(UnderstandingTensionStage, "ET-1", "derive", fmt.Sprintf("understanding %s digest recomputation failed: %v", a.Id, err))
		}
		if a.CanonicalProductionDigest != computed {
			return nil, store.ET1(UnderstandingTensionStage, "ET-1", "derive",
				fmt.Sprintf("understanding %s carries a canonical production digest that does not verify against its digest-input surface — derivation proceeds only over verified replay metadata of record; corrupt metadata is a typed failure, never a derivation over unverified state", a.Id))
		}
		divergence, err := DivergenceDigest(a)
		if err != nil {
			return nil, err
		}
		scope, err := formationScopeOf(a)
		if err != nil {
			return nil, err
		}
		out = append(out, understandingRecord{a: a, divergence: divergence, scope: scope, superseded: superseded[a.Id]})
	}
	return out, nil
}

// understandingContributor constructs a primitive contributor of record for
// one formed understanding: the record of record, witnessed by its carried
// canonical production digest, standing on its divergence side within a
// scope, at the uniform declared divergence weight, under the
// understanding-divergence driver.
func understandingContributor(rec understandingRecord, side string) tension.TensionContributor {
	return tension.TensionContributor{
		RecordType: understanding.ClassUnderstanding,
		RecordID:   rec.a.Id,
		Digest:     rec.a.CanonicalProductionDigest,
		Side:       side,
		Weight:     UnderstandingDivergenceWeight,
		Driver:     tension.DriverUnderstandingDivergence,
	}
}

// DeriveUnderstandingTensionSignals derives the understanding-tension signals
// of record over the estate's understanding graph. The derivation is
// read-only and deterministic: it is a pure function of the estate bytes,
// executed in the store's canonical enumeration order.
//
// Derivation passes of record (UT-1/UT-2):
//
//  1. Formation-scope pass — over each formation scope of record (the
//     declared reasoning-goal), every standing (non-superseded) formed
//     understanding contributes its divergence side. A scope signals only
//     when two or more DISTINCT divergence digests stand in it: equivalent
//     formed outcomes are duplicates — certainty, never competition — and
//     contribute no opposing influence (TDI-D6 rejected inputs; UTT-1).
//  2. Recorded-opposition pass — over each declared conceptual-opposition
//     pair, the holder and the target contribute their divergence sides over
//     the pair scope of record (the sorted class-qualified identifier pair).
//     A target that does not resolve in the estate is a typed refusal; a
//     target that stands superseded does not stand — no contributors arise
//     (UTT-N5); a pair whose sides carry equal divergence digests produces
//     no contributors — divergence-of-record governs opposition, never the
//     declaration alone. Mutual declarations (A declares B, B declares A)
//     resolve to the same unordered pair scope and produce one assessment,
//     never an infinite traversal (UTT-N4).
//
// A scope carries a signal only when two or more distinct sides stand in it:
// agreement, however loud, is not unresolved opposing influence.
func DeriveUnderstandingTensionSignals(st store.Store) ([]tension.TensionSignal, error) {
	records, err := loadUnderstandingEstate(st)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]*understandingRecord, len(records))
	for i := range records {
		byID[records[i].a.Id] = &records[i]
	}

	byScope := map[string][]tension.TensionContributor{}
	add := func(scope string, c tension.TensionContributor) {
		if c.Side == "" {
			return
		}
		byScope[scope] = append(byScope[scope], c)
	}

	// — Pass 1: formation-scope divergence. The scope identity of record is
	// the class-namespaced declared reasoning-goal.
	scopeGroups := map[string][]*understandingRecord{}
	for i := range records {
		rec := &records[i]
		if rec.superseded {
			continue
		}
		scopeGroups[rec.scope] = append(scopeGroups[rec.scope], rec)
	}
	scopeKeys := make([]string, 0, len(scopeGroups))
	for k := range scopeGroups {
		scopeKeys = append(scopeKeys, k)
	}
	sort.Strings(scopeKeys)
	for _, scope := range scopeKeys {
		group := scopeGroups[scope]
		digests := map[string]bool{}
		for _, rec := range group {
			digests[rec.divergence] = true
		}
		if len(digests) < 2 {
			continue
		}
		scopeID := understanding.ClassUnderstanding + "-SCOPE:" + scope
		for _, rec := range group {
			add(scopeID, understandingContributor(*rec, tension.SidePrefixUnderstanding+rec.divergence))
		}
	}

	// — Pass 2: recorded conceptual opposition, resolved over the unordered
	// pair of record so mutual declarations dedupe to one scope.
	pairs := map[string]oppositionPair{}
	for i := range records {
		rec := &records[i]
		if rec.superseded {
			continue
		}
		targets, err := oppositionTargets(rec.a)
		if err != nil {
			return nil, err
		}
		for _, targetID := range targets {
			target, ok := byID[targetID]
			if !ok {
				return nil, store.ET1(UnderstandingTensionStage, "ET-1", "derive",
					fmt.Sprintf("understanding %s declares conceptual opposition against %s which does not resolve in the declared estate — recorded opposition of record is a resolvable declaration, never a phantom", rec.a.Id, targetID))
			}
			if target.superseded {
				continue
			}
			first, second := rec.a.Id, target.a.Id
			if second < first {
				first, second = second, first
			}
			pairs[first+"\x00"+second] = oppositionPair{holder: rec, target: target, first: first, second: second}
		}
	}
	pairKeys := make([]string, 0, len(pairs))
	for k := range pairs {
		pairKeys = append(pairKeys, k)
	}
	sort.Strings(pairKeys)
	for _, key := range pairKeys {
		pair := pairs[key]
		holder, target := pair.holder, pair.target
		if holder.divergence == target.divergence {
			continue
		}
		scope := understanding.ClassUnderstanding + ":" + pair.first + "->" + understanding.ClassUnderstanding + ":" + pair.second
		add(scope, understandingContributor(*holder, tension.SidePrefixUnderstanding+holder.divergence))
		add(scope, understandingContributor(*target, tension.SidePrefixUnderstanding+target.divergence))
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
			Axis:         tension.AxisUnderstanding,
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

// AssessUnderstandingTension derives and assesses the understanding tension
// of record over the estate — the read-only surfacing posture of record
// (UT-5). The result is the assessment set of record: one assessment per
// signalling scope, band of record (scopes assessing NONE are not
// surfaced), sorted by scope. Nothing is persisted; no governance state is
// touched; the derivation never changes understanding selection, corpus
// selection, governance decisions or conditioning behaviour (UT-3 advisory
// integrity).
func AssessUnderstandingTension(st store.Store) ([]tension.TensionAssessment, error) {
	signals, err := DeriveUnderstandingTensionSignals(st)
	if err != nil {
		return nil, err
	}
	policy := tension.Policy{Revision: UnderstandingDerivationRevision}
	out := make([]tension.TensionAssessment, 0, len(signals))
	for _, sig := range signals {
		a, err := tension.Assess(policy, sig)
		if err != nil {
			return nil, store.ET1(UnderstandingTensionStage, "ET-1", "assess", fmt.Sprintf("assessment of scope %q failed: %v", sig.Scope, err))
		}
		if a.Band == tension.BandNone {
			continue
		}
		out = append(out, a)
	}
	return out, nil
}
