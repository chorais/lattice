// Package dereference realises the ratified evidence dereference model of
// AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-DESIGN-04 (ratified by
// DISPOSITION-01; implementation commissioned by IMPLEMENTATION-04), closing
// CF-SYN-1 at the implementation level:
//
//	DP-1  Dereference-and-Project — declared corpus assertions are dereferenced
//	      into Assertion Blocks (statement, fact status, canonical confidence,
//	      provenance type, visibility classification, revision pin, content
//	      digest) and projected into formation.
//	DP-2  Dereference-by-Effect — corpus-scoped relationships whose declared
//	      participants both resolve inside the declared corpus are projected as
//	      Relationship Blocks; relationships reaching outside the declared
//	      corpus are excluded (no widening — discovery remains Pathfinder's).
//	DP-3  Identity-Only — every other artefact class (collections, engrams,
//	      perspectives, lenses, governance surfaces) enters formation as
//	      identity/conditioning only, never as dereferenced content.
//
// The Minimum Useful Context ratified by Design-04 is:
//
//	Assertion Blocks + Relationship Blocks + Declared Conditioning +
//	Instruction Envelope
//
// Both "project everything" and "identity only" were explicitly rejected.
//
// Every refusal here is typed and fail-closed (D04-D1 §8): phantom references,
// stale revision pins, content drift, visibility-restricted content and
// invalid projection chains are never defaulted, never silently dropped. The
// layer dereferences identity-to-content only; it never performs discovery,
// never expands beyond the declared corpus and never follows undeclared links
// (IMPLEMENTATION-04 §8). One-hop dereference depth per D04-A2: referenced
// evidence, lineage and relationship participants are projected as typed
// references and are never themselves dereferenced.
package dereference

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// Contract classes dereference participates with.
const (
	ClassAssertion    = "FA-ASSERTION"
	ClassRelationship = "FA-RELATIONSHIP"
)

// visibilityStandard is the only visibility classification the dereference
// layer admits into formation (D04-A posture; CAND-0118/ADR-0127 membership
// deferral). Anything else — including an empty marker — is refused
// fail-closed naming the observed value; no membership is invented and no
// restricted content is silently projected.
const visibilityStandard = "Standard"

// Typed dereference refusals (fail-closed; D04-D1 §8). Every refusal is
// carried through a store ET-1 error wrapping the sentinel, so callers can
// classify with errors.Is while the refusal remains a structural ET-1.
var (
	// ErrPhantomReference — a declared reference does not resolve in the
	// estate (NG-1). Closes the GAP1 W3 posture: phantom corpus references
	// are refused, never silently absorbed.
	ErrPhantomReference = errors.New("phantom reference")
	// ErrStaleRevisionPin — the record's current revision differs from the
	// revision observed at dereference (NG-2).
	ErrStaleRevisionPin = errors.New("stale revision pin")
	// ErrContentDrift — the record's content changed between dereference and
	// verification: the digest observed at dereference no longer matches the
	// record as read (NG-3).
	ErrContentDrift = errors.New("content drift")
	// ErrVisibilityRestricted — the record carries a visibility
	// classification the dereference layer does not admit (NG-4). Restricted
	// content never enters formation; the observed value is named, never
	// defaulted.
	ErrVisibilityRestricted = errors.New("visibility-restricted content")
	// ErrInvalidProjectionChain — the dereference manifest no longer derives:
	// a non-assertion corpus target, a non-decodable record, a changed
	// projection structure, or a re-resolution that no longer reproduces the
	// manifest of record (NG-5).
	ErrInvalidProjectionChain = errors.New("invalid projection chain")
)

// refuse builds the typed ET-1 refusal carrying the sentinel.
func refuse(field, detail string, sentinel error) *store.Error {
	e := store.ET1("dereference", "", field, detail)
	e.Err = sentinel
	return e
}

// AssertionBlock is the DP-1 dereferenced projection of one declared corpus
// assertion: the Minimum Useful Context content an understanding formation
// actually reasons over (D04-D1 §4). Every field is the record's own content
// as read — nothing is derived, defaulted or enriched.
type AssertionBlock struct {
	// Reference is the typed record reference the block was dereferenced from.
	Reference gen.RecordReference
	// Statement is the assertion's declared statement content.
	Statement string
	// FactStatus is the assertion's declared fact status.
	FactStatus string
	// CanonicalConfidence is the assertion's declared canonical confidence.
	CanonicalConfidence string
	// Provenance is the assertion's declared provenance classification.
	Provenance string
	// VisibilityClassification is the assertion's declared visibility marker
	// (admitted only when exactly Standard).
	VisibilityClassification string
	// RevisionPin is the contract-register revision of the envelope the record
	// was read from (PCG-6). Required: unstamped content is refused.
	RevisionPin int
	// ContentDigest is the SHA-256 over the persisted document bytes as read
	// — the content identity that Verify re-derives to detect drift.
	ContentDigest string
	// DerivedFrom / Supersedes / Contradictions are the assertion's declared
	// lineage references, projected as typed references and never
	// dereferenced (one-hop depth, D04-A2).
	DerivedFrom    []gen.RecordReference
	Supersedes     []gen.RecordReference
	Contradictions []gen.RecordReference
	// Evidence is the assertion's declared evidence references (one-hop
	// USEFUL per D04-D1 §6): projected as references, never dereferenced.
	Evidence []gen.RecordReference
}

// RelationshipBlock is the DP-2 dereferenced-by-effect projection of one
// corpus-scoped relationship: both declared participants resolve inside the
// declared corpus, so the relationship's content enters formation (D04-D1
// §5). Direction is derived from the declared participant order (first
// participant → second); the contract carries no direction field, and the
// derivation is disclosed wherever the block is rendered.
type RelationshipBlock struct {
	// Reference is the typed record reference the block was dereferenced from.
	Reference gen.RecordReference
	// Type is the relationship's declared type (strategy vocabulary member).
	Type string
	// Direction is the derived participation direction, first declared
	// participant to second, rendered "from -> to" as typed reference strings.
	Direction string
	// Participants are the relationship's declared participants exactly as
	// declared (never dereferenced; participants outside the declared corpus
	// cause exclusion of the whole block — no widening).
	Participants []gen.RecordReference
	// RelationshipAcceptanceState is the relationship's declared acceptance
	// state, carried as content so formation reasons over the state itself.
	RelationshipAcceptanceState string
	// Confidence is the relationship's declared confidence.
	Confidence string
	// Strength is the relationship's declared strength.
	Strength string
	// RevisionPin / ContentDigest stamp the projected record (PCG-6).
	RevisionPin   int
	ContentDigest string
}

// Exclusion records one dereference-by-effect exclusion with its reason —
// the no-widening evidence surface (IMPLEMENTATION-04 AC-D04-I13/I21/I22:
// every exclusion is explainable, never silent).
type Exclusion struct {
	Reference gen.RecordReference
	Reason    string
}

// Manifest is the authoritative record of what content entered formation
// (IMPLEMENTATION-04 D4-I3): every projected block, every exclusion and the
// declared corpus the projection ran over, digest-stamped as a deterministic
// whole.
type Manifest struct {
	// Corpus is the declared corpus the projection ran over, in declared
	// order — the replay input of record for re-resolution.
	Corpus []gen.RecordReference
	// Assertions are the projected assertion blocks in declared corpus order.
	Assertions []AssertionBlock
	// Relationships are the projected relationship blocks in canonical
	// enumeration order (deterministic across runs).
	Relationships []RelationshipBlock
	// Exclusions are the dereference-by-effect exclusions with reasons.
	Exclusions []Exclusion
	// Digest is the canonical manifest digest: a SHA-256 over every projected
	// field of every block and every exclusion, in declared/enumeration
	// order. Deterministic, wall-clock-free (UR-F3).
	Digest string
}

// Evidence is the dereference surface carried into a generation request:
// the manifest of record plus its digest, exposed additively for the
// ProviderExecution carriage (nil Evidence = identity-only legacy posture,
// byte-identical by construction).
type Evidence struct {
	Manifest *Manifest
	// Digest mirrors Manifest.Digest for additive carriage.
	Digest string
}

// envelope is the WP-04 record interchange envelope of every persisted
// contract document: revision, type, object (same shape the pathfinder and
// assertion runtimes decode).
type envelope[T any] struct {
	Revision int    `yaml:"revision"`
	Type     string `yaml:"type"`
	Object   T      `yaml:"object"`
}

// Resolve dereferences the declared corpus into the formation Evidence of
// record: DP-1 assertion projection in declared order, DP-2 corpus-scoped
// relationship projection in canonical enumeration order, and typed
// fail-closed refusal of everything the ratified model refuses. The store is
// only ever read; Resolve writes nothing.
func Resolve(s store.Store, corpus []gen.RecordReference) (*Evidence, error) {
	if s == nil {
		return nil, refuse("Provider", "dereference requires a store provider — the dereference layer reads the declared estate; nothing is defaulted", ErrInvalidProjectionChain)
	}
	for i, ref := range corpus {
		if ref.TargetClass == "" || ref.Identifier == "" {
			return nil, refuse("Corpus", fmt.Sprintf("declared corpus item %d carries an empty target class or identifier — every declared reference is typed and identified (DG-08 DP-ID-A)", i+1), ErrInvalidProjectionChain)
		}
		if ref.Locator != nil {
			return nil, refuse("Corpus", fmt.Sprintf("declared corpus item %d carries a persisted locator; locator-bearing linkage never resolves and never enters the runtime", i+1), ErrInvalidProjectionChain)
		}
	}

	m := &Manifest{Corpus: append([]gen.RecordReference(nil), corpus...)}

	// — DP-1: assertion projection in declared corpus order.
	for _, ref := range corpus {
		if ref.TargetClass != ClassAssertion {
			return nil, refuse("Corpus", fmt.Sprintf("declared corpus item %s/%s declares target class %q — the formation corpus is an assertion corpus (DP-1); dereference projects assertion blocks only, never other classes (DP-3 identity-only)",
				ref.TargetClass, ref.Identifier, ref.TargetClass), ErrInvalidProjectionChain)
		}
		a, pin, digest, err := resolveAssertion(s, ref)
		if err != nil {
			return nil, err
		}
		m.Assertions = append(m.Assertions, AssertionBlock{
			Reference:                ref,
			Statement:                a.Statement,
			FactStatus:               a.FactStatus,
			CanonicalConfidence:      a.CanonicalConfidence,
			Provenance:               a.Provenance,
			VisibilityClassification: a.VisibilityClassification,
			RevisionPin:              pin,
			ContentDigest:            digest,
			DerivedFrom:              append([]gen.RecordReference(nil), a.DerivedFrom...),
			Supersedes:               append([]gen.RecordReference(nil), a.Supersedes...),
			Contradictions:           append([]gen.RecordReference(nil), a.Contradictions...),
			Evidence:                 append([]gen.RecordReference(nil), a.Evidence...),
		})
	}

	// — DP-2: dereference-by-effect relationship projection over the corpus.
	// The enumeration is read-only and canonical; relationships reaching
	// outside the declared corpus are excluded with their reason (no
	// widening — discovery remains Pathfinder's).
	rels, err := s.Enumerate(ClassRelationship)
	if err != nil {
		return nil, fmt.Errorf("dereference: enumerate relationships: %w", err)
	}
	corpusIDs := make(map[string]bool, len(corpus))
	for _, ref := range corpus {
		if ref.TargetClass == ClassAssertion {
			corpusIDs[ref.Identifier] = true
		}
	}
	for _, rref := range rels {
		doc, err := s.Retrieve(rref)
		if err != nil {
			if store.IsET2(err) {
				return nil, refuse("Relationship", fmt.Sprintf("relationship %s enumerated but does not resolve at retrieval — enumeration and retrieval disagree; fail closed", rref.String()), ErrPhantomReference)
			}
			return nil, fmt.Errorf("dereference: retrieve %s: %w", rref.String(), err)
		}
		var e envelope[gen.Relationship]
		if err := yaml.Unmarshal(doc, &e); err != nil {
			return nil, refuse("Relationship", "relationship record "+rref.String()+" is not decodable: "+err.Error(), ErrInvalidProjectionChain)
		}
		rel := e.Object
		if e.Type != ClassRelationship {
			return nil, refuse("Relationship", "record "+rref.String()+" is not a relationship: "+e.Type, ErrInvalidProjectionChain)
		}
		rev, err := envelopeRevision(doc)
		if err != nil {
			return nil, refuse("Relationship", "relationship record "+rref.String()+": "+err.Error(), ErrInvalidProjectionChain)
		}
		if !bothParticipantsInCorpus(rel.Participants, corpusIDs) {
			m.Exclusions = append(m.Exclusions, Exclusion{
				Reference: gen.RecordReference{TargetClass: ClassRelationship, Identifier: rref.ID},
				Reason:    "participant outside declared corpus (PCG-9 no-widening)",
			})
			continue
		}
		m.Relationships = append(m.Relationships, RelationshipBlock{
			Reference:                   gen.RecordReference{TargetClass: ClassRelationship, Identifier: rref.ID},
			Type:                        rel.Type,
			Direction:                   deriveDirection(rel.Participants),
			Participants:                append([]gen.RecordReference(nil), rel.Participants...),
			RelationshipAcceptanceState: rel.RelationshipAcceptanceState,
			Confidence:                  rel.Confidence,
			Strength:                    rel.Strength,
			RevisionPin:                 rev,
			ContentDigest:               contentDigest(doc),
		})
	}

	m.Digest = manifestDigest(m)
	return &Evidence{Manifest: m, Digest: m.Digest}, nil
}

// Verify re-resolves the declared corpus against the store and verifies the
// evidence of record: every revision pin must still hold (ErrStaleRevisionPin),
// every content digest must still match the record as read (ErrContentDrift),
// every record must still resolve (ErrPhantomReference) and the re-resolved
// manifest must reproduce the manifest digest of record (ErrInvalidProjection
// Chain). On success the re-resolved evidence is returned — the evidence an
// understanding formation verifies with is the evidence as it reads now.
func Verify(s store.Store, ev *Evidence) (*Evidence, error) {
	if ev == nil || ev.Manifest == nil {
		return nil, refuse("Evidence", "no dereference evidence of record to verify", ErrInvalidProjectionChain)
	}
	fresh, err := Resolve(s, ev.Manifest.Corpus)
	if err != nil {
		return nil, err
	}
	if len(fresh.Manifest.Assertions) != len(ev.Manifest.Assertions) ||
		len(fresh.Manifest.Relationships) != len(ev.Manifest.Relationships) {
		return nil, refuse("Manifest", "re-resolved projection structure differs from the manifest of record — the projection chain no longer derives", ErrInvalidProjectionChain)
	}
	for i, b := range ev.Manifest.Assertions {
		fb := fresh.Manifest.Assertions[i]
		if fb.RevisionPin != b.RevisionPin {
			return nil, refuse("Revision Pin", fmt.Sprintf("assertion %s revision pin %d no longer holds: record now at revision %d", refString(b.Reference), b.RevisionPin, fb.RevisionPin), ErrStaleRevisionPin)
		}
		if fb.ContentDigest != b.ContentDigest {
			return nil, refuse("Content Digest", fmt.Sprintf("assertion %s content drifted since dereference (pinned %s, now %s)", refString(b.Reference), b.ContentDigest, fb.ContentDigest), ErrContentDrift)
		}
	}
	for i, b := range ev.Manifest.Relationships {
		fb := fresh.Manifest.Relationships[i]
		if fb.RevisionPin != b.RevisionPin {
			return nil, refuse("Revision Pin", fmt.Sprintf("relationship %s revision pin %d no longer holds: record now at revision %d", refString(b.Reference), b.RevisionPin, fb.RevisionPin), ErrStaleRevisionPin)
		}
		if fb.ContentDigest != b.ContentDigest {
			return nil, refuse("Content Digest", fmt.Sprintf("relationship %s content drifted since dereference (pinned %s, now %s)", refString(b.Reference), b.ContentDigest, fb.ContentDigest), ErrContentDrift)
		}
	}
	if fresh.Manifest.Digest != ev.Manifest.Digest {
		return nil, refuse("Manifest", "re-resolved manifest digest does not reproduce the manifest of record — the projection chain changed", ErrInvalidProjectionChain)
	}
	return fresh, nil
}

// resolveAssertion retrieves, decodes and stamps one declared corpus
// assertion, refusing everything the ratified model refuses — phantom
// reference, undecodable record, non-assertion payload, unstamped revision,
// visibility-restricted content.
func resolveAssertion(s store.Store, ref gen.RecordReference) (gen.Assertion, int, string, error) {
	doc, err := s.Retrieve(store.RecordRef{Class: ref.TargetClass, ID: ref.Identifier})
	if err != nil {
		if store.IsET2(err) {
			return gen.Assertion{}, 0, "", refuse("Assertion", fmt.Sprintf("declared corpus reference %s/%s does not resolve in the estate — a phantom reference is refused, never silently absorbed (NG-1; GAP1 W3 closure)", ref.TargetClass, ref.Identifier), ErrPhantomReference)
		}
		return gen.Assertion{}, 0, "", fmt.Errorf("dereference: retrieve %s/%s: %w", ref.TargetClass, ref.Identifier, err)
	}
	var e envelope[gen.Assertion]
	if err := yaml.Unmarshal(doc, &e); err != nil {
		return gen.Assertion{}, 0, "", refuse("Assertion", "record "+ref.TargetClass+"/"+ref.Identifier+" is not decodable: "+err.Error(), ErrInvalidProjectionChain)
	}
	if e.Type != ClassAssertion {
		return gen.Assertion{}, 0, "", refuse("Assertion", "record "+ref.TargetClass+"/"+ref.Identifier+" is not an assertion: "+e.Type, ErrInvalidProjectionChain)
	}
	rev, err := envelopeRevision(doc)
	if err != nil {
		return gen.Assertion{}, 0, "", refuse("Revision Pin", "record "+ref.TargetClass+"/"+ref.Identifier+": "+err.Error(), ErrInvalidProjectionChain)
	}
	if e.Object.VisibilityClassification != visibilityStandard {
		return gen.Assertion{}, 0, "", refuse("Visibility Classification", fmt.Sprintf("assertion %s/%s carries visibility classification %q — only %q is admitted into formation; restricted content never enters understanding and no membership is invented (NG-4; CAND-0118/ADR-0127 deferral)",
			ref.TargetClass, ref.Identifier, e.Object.VisibilityClassification, visibilityStandard), ErrVisibilityRestricted)
	}
	return e.Object, rev, contentDigest(doc), nil
}

// envelopeRevision extracts the envelope revision (PCG-6 revision pin) from a
// persisted document.
func envelopeRevision(doc []byte) (int, error) {
	env, err := store.ParseEnvelope(doc)
	if err != nil {
		return 0, err
	}
	return env.Revision, nil
}

// contentDigest is the SHA-256 over the persisted document bytes as read —
// the content identity Verify re-derives to detect drift.
func contentDigest(doc []byte) string {
	sum := sha256.Sum256(doc)
	return hex.EncodeToString(sum[:])
}

// bothParticipantsInCorpus reports whether every declared participant
// references an assertion inside the declared corpus. A participant
// referencing anything else — another assertion, an engram, any other class —
// places the relationship outside the corpus (no widening, PCG-9).
func bothParticipantsInCorpus(participants []gen.RecordReference, corpusIDs map[string]bool) bool {
	if len(participants) == 0 {
		return false
	}
	for _, p := range participants {
		if p.TargetClass != ClassAssertion || !corpusIDs[p.Identifier] {
			return false
		}
	}
	return true
}

// deriveDirection renders the derived participation direction from the
// declared participant order: first declared participant -> second. The
// contract carries no direction field; the derivation is disclosed wherever
// the block is rendered (mandatory disclosure of record).
func deriveDirection(participants []gen.RecordReference) string {
	if len(participants) == 0 {
		return ""
	}
	d := refString(participants[0])
	if len(participants) > 1 {
		d += " -> " + refString(participants[1])
	}
	return d
}

// refString renders a typed reference as its canonical compound string.
func refString(r gen.RecordReference) string {
	return r.TargetClass + "/" + r.Identifier
}

// digestLine writes one canonical digest line — key, NUL, value, NUL — the
// same convention the perspective, lens and generation runtimes use.
func digestLine(h interface{ Write([]byte) (int, error) }, key, value string) {
	_, _ = h.Write([]byte(key))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(value))
	_, _ = h.Write([]byte{0})
}

// manifestDigest derives the canonical manifest digest: a SHA-256 over every
// projected field of every block, and every exclusion, in
// declared/enumeration order. Deterministic and wall-clock-free (UR-F3): the
// same declared corpus over the same estate records always derives the same
// manifest digest, and any content, stamp or exclusion change derives a
// different one.
func manifestDigest(m *Manifest) string {
	h := sha256.New()
	digestLine(h, "manifest-corpus-count", strconv.Itoa(len(m.Corpus)))
	for _, ref := range m.Corpus {
		digestLine(h, "manifest-corpus-ref", refString(ref))
	}
	digestLine(h, "manifest-assertion-count", strconv.Itoa(len(m.Assertions)))
	for _, b := range m.Assertions {
		digestLine(h, "assertion-reference", refString(b.Reference))
		digestLine(h, "assertion-statement", b.Statement)
		digestLine(h, "assertion-fact-status", b.FactStatus)
		digestLine(h, "assertion-canonical-confidence", b.CanonicalConfidence)
		digestLine(h, "assertion-provenance", b.Provenance)
		digestLine(h, "assertion-visibility", b.VisibilityClassification)
		digestLine(h, "assertion-revision-pin", strconv.Itoa(b.RevisionPin))
		digestLine(h, "assertion-content-digest", b.ContentDigest)
		digestLine(h, "assertion-derived-from", refListString(b.DerivedFrom))
		digestLine(h, "assertion-supersedes", refListString(b.Supersedes))
		digestLine(h, "assertion-contradictions", refListString(b.Contradictions))
		digestLine(h, "assertion-evidence", refListString(b.Evidence))
	}
	digestLine(h, "manifest-relationship-count", strconv.Itoa(len(m.Relationships)))
	for _, b := range m.Relationships {
		digestLine(h, "relationship-reference", refString(b.Reference))
		digestLine(h, "relationship-type", b.Type)
		digestLine(h, "relationship-direction", b.Direction)
		for _, p := range b.Participants {
			digestLine(h, "relationship-participant", refString(p))
		}
		digestLine(h, "relationship-acceptance-state", b.RelationshipAcceptanceState)
		digestLine(h, "relationship-confidence", b.Confidence)
		digestLine(h, "relationship-strength", b.Strength)
		digestLine(h, "relationship-revision-pin", strconv.Itoa(b.RevisionPin))
		digestLine(h, "relationship-content-digest", b.ContentDigest)
	}
	digestLine(h, "manifest-exclusion-count", strconv.Itoa(len(m.Exclusions)))
	for _, x := range m.Exclusions {
		digestLine(h, "exclusion-reference", refString(x.Reference))
		digestLine(h, "exclusion-reason", x.Reason)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// refListString renders a typed reference list as a deterministic
// comma-joined string for manifest digest coverage.
func refListString(refs []gen.RecordReference) string {
	s := ""
	for i, r := range refs {
		if i > 0 {
			s += ","
		}
		s += refString(r)
	}
	return s
}
