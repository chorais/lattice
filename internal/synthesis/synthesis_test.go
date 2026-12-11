// Synthesis Service package tests
// (AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-IMPLEMENTATION-03):
//
//   - ENG-1..ENG-7: candidate creation, ownership validation, the
//     governance/persistence/preservation boundaries, the derived-assertion
//     candidate audit and candidate explanation.
//   - ADDENDUM-01/ADDENDUM-02 replay fixtures: ENG-EQ-1 equivalence
//     (Fixture A), ENG-EQ-2 source-content mutation (Fixture B — the honest
//     echo-posture boundary of record), the relationship mutation (Fixture C)
//     and the conditioning mutation (Fixture D).
//   - ENG-N1..N4 negative space: typed refusals, no silent influence claims,
//     no unsupported candidate admissions (TD-SYN-11).
//
// Every document is crafted from the positive conformance fixtures — nothing
// is hand-modelled outside the contract layer.
package synthesis

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	dereference "github.com/chorais/lattice/internal/dereference"
	"github.com/chorais/lattice/internal/generation"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/tension"
	"github.com/chorais/lattice/internal/understandingevent"

	gen "github.com/chorais/lattice/internal/contract/gen"
)

const fixturesDir = "../../tests/fixtures/generated"

// --- Estate construction -----------------------------------------------------

func newStore(t *testing.T) *fs.Provider {
	t.Helper()
	st, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	return st
}

func readDoc(t *testing.T, file string) []byte {
	t.Helper()
	doc, err := os.ReadFile(fixturesDir + "/" + file)
	if err != nil {
		t.Fatalf("read %s/%s: %v", fixturesDir, file, err)
	}
	return doc
}

func persistDoc(t *testing.T, st *fs.Provider, doc []byte) {
	t.Helper()
	if _, err := st.Persist(doc); err != nil {
		t.Fatalf("persist fixture: %v", err)
	}
}

// craftPerspective crafts an executable perspective (fa-perspective-001) from
// the positive fixture at the governance-released posture (Lifecycle: Active),
// mirroring the estate pattern of record (scripts-pfr/build-estate.sh): the
// battery requires an executable perspective, and releasing one is a
// governance act (ADR-0121 D-9) — the fixture represents the post-act state.
func craftPerspective(t *testing.T) []byte {
	t.Helper()
	out := strings.Replace(string(readDoc(t, "fa-perspective-positive-full.yaml")), "Id: fa-perspective-001", "Id: fa-perspective-001", 1)
	return []byte(strings.Replace(out, "  Lifecycle: Draft", "  Lifecycle: Active", 1))
}

// craftLens crafts a lens (fa-lens-001) from the positive Draft fixture with a
// declared conditioning vocabulary (FA-LENS-VOCABULARY designations): the
// conditioned posture of record (LV-2 RL-2). Draft lenses execute under
// provisional posture (disclosed, never silent); the declared vocabulary
// resolves into runtime lens conditioning through the runtime (lens
// ResolveVocabulary/ResolveConditioning — declared designations, no store
// records), which is the conditioning carriage the Fixture D divergence pin
// (LensConditioningDigest) requires.
func craftLens(t *testing.T) []byte {
	t.Helper()
	out := strings.Replace(string(readDoc(t, "fa-lens-positive-full.yaml")),
		"  Vocabulary: []",
		"  Vocabulary:\n"+
			"    - target_class: FA-LENS-VOCABULARY\n"+
			"      identifier: preservation\n"+
			"    - target_class: FA-LENS-VOCABULARY\n"+
			"      identifier: continuity", 1)
	return []byte(out)
}

func craftAssertion(t *testing.T, id, statement string) []byte {
	t.Helper()
	out := strings.Replace(string(readDoc(t, "assertion-positive-full.yaml")), "Id: asrt-positive-001", "Id: "+id, 1)
	out = strings.Replace(out,
		"Statement: The Lattice filesystem provider persists assertions under the Canonical Contract Register envelope.",
		"Statement: "+statement, 1)
	out = strings.Replace(out,
		"  Supersedes:\n    - target_class: FA-ASSERTION\n      identifier: asrt-evidence-000",
		"  Supersedes: []", 1)
	return []byte(out)
}

// craftRelationship crafts a relationship document from the positive fixture
// with a declared identity, type, acceptance state and participants.
func craftRelationship(t *testing.T, id, relType, state string, participants ...store.RecordRef) []byte {
	t.Helper()
	out := string(readDoc(t, "fa-relationship-positive-full.yaml"))
	out = strings.Replace(out, "Id: fa-relationship-001", "Id: "+id, 1)
	out = strings.Replace(out, "  Type: type", "  Type: "+relType, 1)
	out = strings.Replace(out, "  Relationship Acceptance State: Proposed", "  Relationship Acceptance State: "+state, 1)
	var b strings.Builder
	b.WriteString("  Participants:\n")
	for _, p := range participants {
		fmt.Fprintf(&b, "    - target_class: %s\n      identifier: %s\n", p.Class, p.ID)
	}
	old := "  Participants:\n    - target_class: FA-ASSERTION\n      identifier: fa-assertion-000\n    - target_class: FA-ASSERTION\n      identifier: fa-assertion-001\n"
	out = strings.Replace(out, old, b.String(), 1)
	return []byte(out)
}

// seedKnowledgeEstate persists the canonical synthesis test estate: an
// executable perspective, one lens, the Bob/Alice assertion pair and the
// relationship between them (persisted for estate completeness; the
// formation chain consumes declared references verbatim and never reads
// estate content behind them).
func seedKnowledgeEstate(t *testing.T, bobStatement string) *fs.Provider {
	t.Helper()
	return seedKnowledgeEstateRel(t, bobStatement, "Supports")
}

// seedKnowledgeEstateRel is seedKnowledgeEstate with the declared relationship
// type parameterised: the FX-C fixture mutates the relationship Type while
// every declared formation input stays identical, so relationship influence
// can only arise through dereference-by-effect (DP-2) — the ratified FX-C
// posture of IMPLEMENTATION-04.
func seedKnowledgeEstateRel(t *testing.T, bobStatement, relType string) *fs.Provider {
	t.Helper()
	st := newStore(t)
	persistDoc(t, st, craftPerspective(t))
	persistDoc(t, st, craftLens(t))
	persistDoc(t, st, craftAssertion(t, "asrt-bob-001", bobStatement))
	persistDoc(t, st, craftAssertion(t, "asrt-alice-001", "Alice owns a Blue car."))
	refOf := func(class, id string) store.RecordRef { return store.RecordRef{Class: class, ID: id} }
	persistDoc(t, st, craftRelationship(t, "fa-relationship-901", relType, "Accepted",
		refOf("FA-ASSERTION", "asrt-bob-001"), refOf("FA-ASSERTION", "asrt-alice-001")))
	return st
}

func declaredInputs() Inputs {
	return Inputs{
		PerspectiveID: "fa-perspective-001",
		Question:      "What does the estate assert about Bob and Alice?",
		Corpus: []gen.RecordReference{
			{TargetClass: "FA-ASSERTION", Identifier: "asrt-bob-001"},
			{TargetClass: "FA-ASSERTION", Identifier: "asrt-alice-001"},
		},
		ConfidenceBasis: []string{"0.9", "0.8"},
		RequestedBy:     "lattice-synthesis",
		ExecutedBy:      "lattice-synthesis",
	}
}

// estateBaseline snapshots the seeded estate's record counts per estate class
// so the zero-estate-write property is asserted baseline-relative: the seeded
// estate legitimately carries assertions and relationships; the synthesis
// chain must not add to them.
func estateBaseline(t *testing.T, st *fs.Provider) map[string]int {
	t.Helper()
	counts := make(map[string]int)
	for _, class := range []string{"FA-ENGRAM", "FA-UNDERSTANDING-EVENT", "FA-ASSERTION", "FA-RELATIONSHIP"} {
		refs, err := st.Enumerate(class)
		if err != nil {
			t.Fatalf("enumerate %s: %v", class, err)
		}
		counts[class] = len(refs)
	}
	return counts
}

// assertNoEstateWrites verifies the zero-estate-write structural property
// (TD-SYN-5; ENG-4/ENG-5) against the seeded baseline: the synthesis chain
// reads the estate and writes nothing — no Engram, no Understanding Event,
// no Assertion, no Relationship.
func assertNoEstateWrites(t *testing.T, st *fs.Provider, before map[string]int) {
	t.Helper()
	for _, class := range []string{"FA-ENGRAM", "FA-UNDERSTANDING-EVENT", "FA-ASSERTION", "FA-RELATIONSHIP"} {
		refs, err := st.Enumerate(class)
		if err != nil {
			t.Fatalf("enumerate %s: %v", class, err)
		}
		if len(refs) != before[class] {
			t.Fatalf("the synthesis chain wrote to the estate: %s grew from %d to %d records", class, before[class], len(refs))
		}
	}
}

// --- ENG-1..ENG-7: the full chain condition ----------------------------------

// TestFormulateFullChainCondition realises ENG-1..ENG-7 over one formation:
// Understanding Event → Result → Proposals → Candidates → Engram Candidate →
// Governance Handoff, with ownership, boundary and evidence audits.
func TestFormulateFullChainCondition(t *testing.T) {
	st := seedKnowledgeEstate(t, "Bob's favourite colour is Blue.")
	baseline := estateBaseline(t, st)
	f, err := Formulate(st, declaredInputs())
	if err != nil {
		t.Fatalf("formulate: %v", err)
	}

	// ENG-1 — the chain condition exists end to end.
	if f.X == nil || f.X.Result == nil || f.E == nil || f.C == nil || f.EC == nil || f.H == nil {
		t.Fatalf("the formation chain did not realise every stage: RS-9..RS-15 all required")
	}

	// ENG-1 — the event identity is the derived lineage identity of record.
	if want := EventIdentity(f.G, f.S, f.WS, f.X); f.EventID != want || f.Event.Id != want {
		t.Fatalf("event identity divergence: derived %s, carried %s/%s", want, f.EventID, f.Event.Id)
	}
	if f.EventID == "fa-understanding-event-000" {
		t.Fatalf("the retired placeholder identity (DP-UE-F) is unreachable by construction")
	}

	// ENG-2 — ownership: the Engram Candidate carries the Synthesis Service
	// lineage (attribution inherited from the chain) and the event provenance
	// carries the Synthesis Service identity of record (AC-SYN-1).
	if f.EC.RequestedBy != "lattice-synthesis" || f.EC.ExecutedBy != "lattice-synthesis" {
		t.Fatalf("engram candidate attribution: %s/%s — the DP-ID-E lineage attribution must be carried throughout", f.EC.RequestedBy, f.EC.ExecutedBy)
	}
	prov := f.Event.Provenance
	if prov["Stewardship Service"] != StewardshipService || prov["Service Realisation"] != ServiceRealisation {
		t.Fatalf("event provenance does not carry the Synthesis Service identity of record: %v", prov)
	}

	// ENG-3 — the governance boundary is disclosed, never implied: candidates
	// and the Engram Candidate carry the ratified boundary constants, and the
	// handoff delivers the Engram Candidate unchanged (RS-15 carries, never
	// decides).
	if f.C.GovernanceBoundary != generation.CandidateGovernanceBoundary {
		t.Fatalf("candidate estate governance boundary not disclosed: %q", f.C.GovernanceBoundary)
	}
	if f.EC.GovernanceBoundary != generation.EngramGovernanceBoundary {
		t.Fatalf("engram candidate governance boundary not disclosed: %q", f.EC.GovernanceBoundary)
	}
	if f.H.EngramDigest != f.EC.Digest || f.H.UnderstandingEvent != f.EventID {
		t.Fatalf("governance handoff does not pin the consumed engram candidate and event unchanged")
	}

	// Lineage pins — one lineage throughout (EI-5/GI-3).
	if f.EC.ResultDigest != f.X.Result.Digest || f.EC.GoalDigest != f.X.GoalDigest ||
		f.EC.StrategyDigest != f.X.StrategyDigest || f.EC.WorkingSetDigest != f.X.WorkingSetDigest {
		t.Fatalf("engram candidate lineage pins diverge from the provider execution lineage")
	}

	// ENG-4/ENG-5 — the persistence and preservation boundaries: nothing was
	// written to the estate (Synthesis cannot persist or preserve accepted
	// Engrams — persistence is Lattice's, preservation Iceberg's).
	assertNoEstateWrites(t, st, baseline)

	// ENG-6 — derived assertion candidate audit: every candidate carries its
	// lineage (event identity, producer attribution), pins its generation
	// lineage, and anchors its evidence citations to admitted §Evidence
	// entries with verbatim quotes (lineage, evidence, confidence,
	// perspective, lens, reasoning goal carriage).
	admitted := map[string]string{}
	for _, ev := range f.X.Result.Output.Evidence {
		admitted[ev.Reference.TargetClass+"/"+ev.Reference.Identifier] = ev.Quote
	}
	if len(f.C.Candidates) == 0 {
		t.Fatalf("the formation produced no candidates — the exercised estate must form candidates for the audit")
	}
	for i, c := range f.C.Candidates {
		if c.Ordinal != i {
			t.Fatalf("candidate ordinal %d out of construction order", c.Ordinal)
		}
		if c.Lineage.UnderstandingEvent != f.EventID {
			t.Fatalf("candidate %d lineage does not pin the source Understanding Event", i)
		}
		if c.Lineage.ProducedBy == "" {
			t.Fatalf("candidate %d carries anonymous producer attribution", i)
		}
		if c.ResultDigest != f.X.Result.Digest || c.StrategyDigest != f.X.StrategyDigest {
			t.Fatalf("candidate %d lineage pins diverge", i)
		}
		if len(c.Lineage.EvidenceReferences) == 0 {
			t.Fatalf("candidate %d carries no evidence references — an unanchored candidate is an unsupported candidate", i)
		}
		for _, er := range c.Lineage.EvidenceReferences {
			quote, ok := admitted[er.Reference.TargetClass+"/"+er.Reference.Identifier]
			if !ok {
				t.Fatalf("candidate %d cites %s/%s which is not an admitted §Evidence entry (TD-SYN-11)",
					i, er.Reference.TargetClass, er.Reference.Identifier)
			}
			if er.Quote == "" || er.Quote != quote {
				t.Fatalf("candidate %d evidence quote is not the verbatim admitted quotation (quotation-only evidence)", i)
			}
		}
	}

	// ENG-6 — the proposal → candidate carriage is verbatim (constructed,
	// never invented): every candidate's Content is its proposal's Statement.
	if len(f.E.Proposals) != len(f.C.Candidates) {
		t.Fatalf("proposal/candidate count divergence: %d vs %d", len(f.E.Proposals), len(f.C.Candidates))
	}
	for i := range f.E.Proposals {
		if f.E.Proposals[i].Statement != f.C.Candidates[i].Content {
			t.Fatalf("candidate %d content is not the proposal statement carried verbatim (ADDENDUM-08 §5)", i)
		}
		if f.E.Proposals[i].StatusRecommendation != f.C.Candidates[i].Status {
			t.Fatalf("candidate %d status is not the proposal recommendation carried verbatim", i)
		}
	}

	// ENG-7 — candidate explanation: "why was this candidate formed?" is
	// answerable from the artefacts alone — the event identity, the lineage
	// pins, the producer attribution and the anchored evidence references.
	// The assertion here is structural: every field the explanation requires
	// is present and pinned (exercised further by the battery's rendering).

	// Attribution disclosure of record: the DP-ID-E Reviewed-By/Approved-By
	// roles are NOT carried (the Synthesis Service does not review or
	// approve — fabricating governance roles is a governance bypass); the
	// completion boundary is untouched (constructed, never completed).
	if len(f.Event.Attribution) != 0 {
		t.Fatalf("the event carries attribution roles the surface does not declare: %v", f.Event.Attribution)
	}
	if understandingevent.IsCompleted(f.Event) {
		t.Fatalf("the constructed event is Completed — the completion boundary (M-B4-4) is reached only through Complete")
	}
}

// TestEventCarriageDisclosures verifies the disclosed carriages and absences
// of the constructed event: driving perspective, lens chain, input knowledge,
// signal carriage.
func TestEventCarriageDisclosures(t *testing.T) {
	st := seedKnowledgeEstate(t, "Bob's favourite colour is Blue.")
	in := declaredInputs()
	in.LensIDs = []string{"fa-lens-001"}
	f, err := Formulate(st, in)
	if err != nil {
		t.Fatalf("formulate: %v", err)
	}

	// Driving perspective carried as declared.
	if f.Event.DrivingPerspective == nil ||
		f.Event.DrivingPerspective.TargetClass != "FA-PERSPECTIVE" ||
		f.Event.DrivingPerspective.Identifier != "fa-perspective-001" {
		t.Fatalf("driving perspective not carried as declared: %v", f.Event.DrivingPerspective)
	}
	// Lens chain carried as declared (position 1, Serial flow, verbatim lens
	// record identity and version).
	if len(f.Event.LensChain) != 1 {
		t.Fatalf("lens chain not carried: %v", f.Event.LensChain)
	}
	entry := f.Event.LensChain[0]
	if entry["lens"] != "fa-lens-001" || entry["position"] != 1 || entry["flow-type"] != "Serial" {
		t.Fatalf("lens chain entry not carried as declared: %v", entry)
	}
	// Input knowledge carried as declared.
	if len(f.Event.InputKnowledge) != len(in.Corpus) {
		t.Fatalf("input knowledge not carried: %v", f.Event.InputKnowledge)
	}
	// Signal carriage: the disclosed absence — empty carriage, never
	// fabricated signals (no stimulus source exists at this surface).
	if len(f.Event.SignalCarriage) != 0 {
		t.Fatalf("signal carriage fabricated: %v", f.Event.SignalCarriage)
	}
}

// --- Fixture A (ENG-EQ-1): equivalence re-formation ---------------------------

// TestFixtureAEquivalence (AC-SYN-14/15/16/21/29): two formations over
// identical declared inputs derive identical event identities and identical
// digests at every stage — the Engram Candidate is a reconstructable
// understanding state, not an opaque snapshot. No permitted difference
// (identifier, timestamp, salt) exists at this surface because every identity
// is already a deterministic function of the lineage of record.
func TestFixtureAEquivalence(t *testing.T) {
	st := seedKnowledgeEstate(t, "Bob's favourite colour is Blue.")
	f1, err := Formulate(st, declaredInputs())
	if err != nil {
		t.Fatalf("formulate run A: %v", err)
	}
	f2, err := Formulate(st, declaredInputs())
	if err != nil {
		t.Fatalf("formulate run B: %v", err)
	}
	if f1.EventID != f2.EventID {
		t.Fatalf("event identities diverge over identical declared inputs: %s vs %s", f1.EventID, f2.EventID)
	}
	type pin struct{ name, a, b string }
	pins := []pin{
		{"provider execution", f1.X.Digest, f2.X.Digest},
		{"understanding result", f1.X.Result.Digest, f2.X.Result.Digest},
		{"proposal estate", f1.E.Digest, f2.E.Digest},
		{"candidate estate", f1.C.Digest, f2.C.Digest},
		{"engram candidate", f1.EC.Digest, f2.EC.Digest},
		{"governance handoff", f1.H.Digest, f2.H.Digest},
	}
	for _, p := range pins {
		if p.a != p.b {
			t.Fatalf("%s digests diverge over identical declared inputs: %s vs %s (AC-SYN-14 candidate equivalence)", p.name, p.a, p.b)
		}
	}
}

// --- Fixture B (ENG-EQ-2): source-content mutation — the honest posture ------

// TestFixtureBSourceContentMutation exercises ENG-EQ-2 (AC-SYN-17..20, 25,
// 32) in the IMPLEMENTATION-04 posture — the principal acceptance gate
// (AC-D04-I8/I9):
//
//	Run A: "Bob's favourite colour is Blue." → Engram Candidate A
//	Run B: "Bob's favourite colour is Red."  → Engram Candidate B
//
// with every identifier, reference and relationship unchanged — only estate
// content behind the declared identifiers changes.
//
// Posture transition of record: under IMPLEMENTATION-03 the divergence did
// NOT manifest — the formation chain reasoned over knowledge identity, not
// knowledge content (WSG-SYN-GAP1, CF-SYN-1; the preserved canonical before
// state). DESIGN-04 ratified the dereference-and-project posture and
// IMPLEMENTATION-04 realises it: the dereferenced assertion block now enters
// the materialised request, the echo substitutes the dereferenced statement,
// and the divergence MUST manifest — with the explanation of record: the
// mutated assertion content changed the materialised request.
func TestFixtureBSourceContentMutation(t *testing.T) {
	stA := seedKnowledgeEstate(t, "Bob's favourite colour is Blue.")
	stB := seedKnowledgeEstate(t, "Bob's favourite colour is Red.")
	fA, err := Formulate(stA, declaredInputs())
	if err != nil {
		t.Fatalf("formulate run A: %v", err)
	}
	fB, err := Formulate(stB, declaredInputs())
	if err != nil {
		t.Fatalf("formulate run B: %v", err)
	}
	// The dereference posture is content-aware on both runs: the declared
	// corpus is non-empty, so both materialised requests carry assertion
	// blocks (never a silent fallback to identity-only, TD-D04-I4).
	if fA.Deref == nil || fB.Deref == nil {
		t.Fatalf("non-empty corpus must dereference: the identity-only posture is not reachable on this surface (TD-D04-I4)")
	}
	// The materialised requests carry the respective dereferenced statements.
	if !strings.Contains(fA.RequestRender, "Bob's favourite colour is Blue.") {
		t.Fatalf("run A materialised request must carry the dereferenced Blue statement")
	}
	if !strings.Contains(fB.RequestRender, "Bob's favourite colour is Red.") {
		t.Fatalf("run B materialised request must carry the dereferenced Red statement")
	}
	// Attribution of record: the divergence is attributable to the mutated
	// assertion asrt-bob-001 — its projected block differs, nothing else does.
	blockA, okA := dereferenceBlockForTest(fA.Deref, "FA-ASSERTION/asrt-bob-001")
	blockB, okB := dereferenceBlockForTest(fB.Deref, "FA-ASSERTION/asrt-bob-001")
	if !okA || !okB {
		t.Fatalf("asrt-bob-001 must project an assertion block in both runs")
	}
	if blockA.Statement != "Bob's favourite colour is Blue." || blockB.Statement != "Bob's favourite colour is Red." {
		t.Fatalf("asrt-bob-001 projected statements must carry the mutated content (%q vs %q)", blockA.Statement, blockB.Statement)
	}
	if blockA.ContentDigest == blockB.ContentDigest {
		t.Fatalf("asrt-bob-001 content digests must diverge — the source content changed")
	}
	// The required divergence (AC-D04-I8/I9): different materialised request,
	// different understanding, different candidate, different event identity.
	if fA.RequestDigest == fB.RequestDigest {
		t.Fatalf("FX-B must produce different materialised requests under content mutation")
	}
	if fA.X.Result.Digest == fB.X.Result.Digest {
		t.Fatalf("FX-B must produce divergent understanding outcomes under content mutation")
	}
	if fA.EC.Digest == fB.EC.Digest {
		t.Fatalf("FX-B must produce divergent Engram Candidates under content mutation")
	}
	if fA.EventID == fB.EventID {
		t.Fatalf("FX-B must derive divergent event identities under content mutation (%s vs %s)", fA.EventID, fB.EventID)
	}
}

// dereferenceBlockForTest resolves one projected block by reference for the
// fixture attribution assertions (test-local mirror of the generation
// carriage lookup, over the dereference evidence of record).
func dereferenceBlockForTest(e *dereference.Evidence, ref string) (dereference.AssertionBlock, bool) {
	if e == nil {
		return dereference.AssertionBlock{}, false
	}
	for _, b := range e.Manifest.Assertions {
		if b.Reference.TargetClass+"/"+b.Reference.Identifier == ref {
			return b, true
		}
	}
	return dereference.AssertionBlock{}, false
}

// --- Fixture C: relationship mutation -----------------------------------------

// TestFixtureCRelationshipMutation (AC-SYN-33, AC-D04-I10): relationship
// content enters formation through dereference-by-effect (DP-2) — the
// IMPLEMENTATION-04 posture. Run A and Run B declare IDENTICAL inputs (the
// assertion corpus only — a relationship reference in the declared corpus
// refuses typed under DP-1, the NG-5 posture); only the estate relationship
// Type behind fa-relationship-901 changes (Supports → Contradicts). The
// dereference manifest projects the relationship block because both
// participants sit within the declared corpus, so the materialised request,
// the understanding and the Engram Candidate diverge — with the explanation
// of record: the relationship content changed, the declared inputs did not.
func TestFixtureCRelationshipMutation(t *testing.T) {
	stA := seedKnowledgeEstateRel(t, "Bob's favourite colour is Blue.", "Supports")
	stB := seedKnowledgeEstateRel(t, "Bob's favourite colour is Blue.", "Contradicts")
	fA, err := Formulate(stA, declaredInputs())
	if err != nil {
		t.Fatalf("formulate run A: %v", err)
	}
	fB, err := Formulate(stB, declaredInputs())
	if err != nil {
		t.Fatalf("formulate run B: %v", err)
	}
	// The declared inputs are identical: the working set is identical — the
	// divergence cannot be attributed to corpus membership.
	if fA.WS.Digest != fB.WS.Digest {
		t.Fatalf("identical declared inputs must derive identical working sets — relationship influence must arise through dereference, not corpus widening")
	}
	// Attribution of record: the relationship blocks differ, both by type and
	// manifest digest.
	if len(fA.Deref.Manifest.Relationships) != 1 || len(fB.Deref.Manifest.Relationships) != 1 {
		t.Fatalf("both runs must project exactly one relationship block by effect")
	}
	if fA.Deref.Manifest.Relationships[0].Type != "Supports" || fB.Deref.Manifest.Relationships[0].Type != "Contradicts" {
		t.Fatalf("projected relationship blocks must carry the mutated types (%q vs %q)",
			fA.Deref.Manifest.Relationships[0].Type, fB.Deref.Manifest.Relationships[0].Type)
	}
	if fA.Deref.Manifest.Digest == fB.Deref.Manifest.Digest {
		t.Fatalf("relationship mutation must diverge the dereference manifests")
	}
	if !strings.Contains(fA.RequestRender, "Supports") || !strings.Contains(fB.RequestRender, "Contradicts") {
		t.Fatalf("materialised requests must carry the respective relationship blocks")
	}
	// The required divergence (AC-D04-I10): relationship content demonstrably
	// influences formation.
	if fA.RequestDigest == fB.RequestDigest {
		t.Fatalf("relationship mutation must produce different materialised requests")
	}
	if fA.X.Result.Digest == fB.X.Result.Digest {
		t.Fatalf("relationship mutation must produce divergent understanding outcomes (AC-SYN-33)")
	}
	if fA.EC.Digest == fB.EC.Digest || fA.EventID == fB.EventID {
		t.Fatalf("relationship mutation must produce divergent candidates and event identities (AC-SYN-33)")
	}
}

// --- Fixture D: conditioning mutation ------------------------------------------

// TestFixtureDConditioningMutation (AC-SYN-34): the declared conditioning —
// here the lens chain — changes while the source artefacts remain unchanged,
// and the understanding diverges with the divergence explainable through the
// conditioning carriages (lens conditioning digest; lens chain carriage).
func TestFixtureDConditioningMutation(t *testing.T) {
	st := seedKnowledgeEstate(t, "Bob's favourite colour is Blue.")
	inA := declaredInputs()
	inB := declaredInputs()
	inB.LensIDs = []string{"fa-lens-001"}
	fA, err := Formulate(st, inA)
	if err != nil {
		t.Fatalf("formulate run A: %v", err)
	}
	fB, err := Formulate(st, inB)
	if err != nil {
		t.Fatalf("formulate run B: %v", err)
	}
	if fA.EventID == fB.EventID || fA.EC.Digest == fB.EC.Digest || fA.X.Result.Digest == fB.X.Result.Digest {
		t.Fatalf("conditioning mutation must produce divergent understanding (AC-SYN-34)")
	}
	// The divergence is explainable: run A discloses the absent lens
	// conditioning (optional-means-optional), run B carries the lens
	// conditioning digest and the lens-chain carriage.
	for _, c := range fA.C.Candidates {
		if c.LensConditioningDigest != "" {
			t.Fatalf("unconditioned run must disclose the absent lens conditioning, never default it")
		}
	}
	saw := false
	for _, c := range fB.C.Candidates {
		if c.LensConditioningDigest != "" {
			saw = true
		}
	}
	if !saw {
		t.Fatalf("conditioned run must carry the lens conditioning digest as the explainable divergence pin")
	}
	if len(fB.Event.LensChain) != 1 {
		t.Fatalf("conditioned run must carry the lens chain carriage")
	}
	if len(fA.Event.LensChain) != 0 {
		t.Fatalf("unconditioned run must carry the disclosed empty-chain posture")
	}
}

// --- Replay (AC-SYN-9/15/23) ---------------------------------------------------

// TestReplayComplete re-derives every downstream stage against the pinned
// artefacts: full-chain replay with zero divergence.
func TestReplayComplete(t *testing.T) {
	st := seedKnowledgeEstate(t, "Bob's favourite colour is Blue.")
	baseline := estateBaseline(t, st)
	f, err := Formulate(st, declaredInputs())
	if err != nil {
		t.Fatalf("formulate: %v", err)
	}
	r, err := Replay(f)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if !r.Complete() {
		for _, s := range r.Stages {
			t.Logf("stage %s: pinned=%s replay=%s match=%v (%s)", s.Stage, s.Pinned, s.Replay, s.Match, s.Detail)
		}
		t.Fatalf("replay did not complete with zero divergence (TD-SYN-7)")
	}
	assertNoEstateWrites(t, st, baseline)
}

// TestReplayDetectsTamperedPin (ENG-N2): a tampered pinned Engram Candidate
// digest is refused by the runtime replay surface — typed, fail closed, never
// silently accepted. The typed classification of record is RAT-RS14-F5 (the
// ReplayEngramCandidate replay-drift refusal): the runtime replay surface
// owns the pinned-digest semantics, and the Synthesis replay reports that
// refusal verbatim rather than paraphrasing it.
func TestReplayDetectsTamperedPin(t *testing.T) {
	st := seedKnowledgeEstate(t, "Bob's favourite colour is Blue.")
	f, err := Formulate(st, declaredInputs())
	if err != nil {
		t.Fatalf("formulate: %v", err)
	}
	tampered := *f.EC
	tampered.Digest = "tampered-digest"
	f.EC = &tampered
	r, err := Replay(f)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if r.Complete() {
		t.Fatalf("replay accepted a tampered pinned digest (RAT-RS14-F1 refusal expected)")
	}
	found := false
	for _, s := range r.Stages {
		if strings.Contains(s.Detail, "RAT-RS14-F5") {
			found = true
		}
	}
	if !found {
		t.Fatalf("the tampered-pin refusal was not reported with its typed classification of record (RAT-RS14-F5)")
	}
}

// --- ENG-N2/N3/N4 negative space -----------------------------------------------

// TestNegativeRefusals exercises the typed refusal space over the RS-14
// assembly: tampered estate digest, tampered candidate digest, injected
// governance semantics, nil inputs.
func TestNegativeRefusals(t *testing.T) {
	st := seedKnowledgeEstate(t, "Bob's favourite colour is Blue.")
	f, err := Formulate(st, declaredInputs())
	if err != nil {
		t.Fatalf("formulate: %v", err)
	}

	// Tampered estate digest — RAT-RS14-F1.
	tamperedEstate := *f.C
	tamperedEstate.Digest = "tampered-estate-digest"
	if _, err := generation.GenerateEngramCandidate(f.Event, &tamperedEstate); err == nil {
		t.Fatalf("a tampered candidate estate digest was accepted (RAT-RS14-F1)")
	} else if !strings.Contains(err.Error(), "RAT-RS14-F1") {
		t.Fatalf("tampered estate refusal not typed as RAT-RS14-F1: %v", err)
	}

	// Tampered candidate digest — RAT-RS14-F1.
	tamperedCandidates := *f.C
	tamperedCandidates.Candidates = append([]generation.DerivedAssertionCandidate{}, f.C.Candidates...)
	tamperedCandidates.Candidates[0].Digest = "tampered-candidate-digest"
	if _, err := generation.GenerateEngramCandidate(f.Event, &tamperedCandidates); err == nil {
		t.Fatalf("a tampered candidate digest was accepted (RAT-RS14-F1)")
	} else if !strings.Contains(err.Error(), "RAT-RS14-F1") {
		t.Fatalf("tampered candidate refusal not typed as RAT-RS14-F1: %v", err)
	}

	// Injected governance semantics — RAT-RS14-F4.
	injected := *f.C
	injected.GovernanceBoundary = "injected governance semantics"
	if _, err := generation.GenerateEngramCandidate(f.Event, &injected); err == nil {
		t.Fatalf("an estate carrying injected governance semantics was accepted (RAT-RS14-F4)")
	} else if !strings.Contains(err.Error(), "RAT-RS14-F4") {
		t.Fatalf("injected-governance refusal not typed as RAT-RS14-F4: %v", err)
	}

	// Nil inputs — nothing is defaulted (RS-11 floors).
	if _, err := generation.GenerateProposals(nil, f.X); err == nil {
		t.Fatalf("a nil strategy was accepted at RS-11")
	}
	if _, err := generation.GenerateProposals(f.S, nil); err == nil {
		t.Fatalf("a nil provider execution was accepted at RS-11")
	}
}

// TestEvidenceGrounding (ENG-N3/N4 structural posture): under the echo
// posture of record every proposal and candidate is citation-grounded —
// content flows verbatim from the provider document, anchored to admitted
// working-set references with verbatim quotes — so unsupported claims and
// lens-induced interpretation cannot enter silently. The test verifies the
// grounding structure of the exercised formation.
func TestEvidenceGrounding(t *testing.T) {
	st := seedKnowledgeEstate(t, "Bob's favourite colour is Blue.")
	in := declaredInputs()
	in.LensIDs = []string{"fa-lens-001"}
	f, err := Formulate(st, in)
	if err != nil {
		t.Fatalf("formulate: %v", err)
	}
	admitted := map[int]bool{}
	for _, ev := range f.X.Result.Output.Evidence {
		admitted[ev.Ordinal] = true
	}
	if len(f.E.Proposals) == 0 {
		t.Fatalf("the exercised estate proposed nothing — the grounding audit requires proposals")
	}
	for _, p := range f.E.Proposals {
		if len(p.EvidenceOrdinals) == 0 {
			t.Fatalf("proposal %d carries no evidence citations — an uncited proposal is an unsupported claim (TD-SYN-11)", p.Ordinal)
		}
		for _, o := range p.EvidenceOrdinals {
			if !admitted[o] {
				t.Fatalf("proposal %d cites §Evidence ordinal %d which is not admitted (fail-closed anchoring)", p.Ordinal, o)
			}
		}
	}
}

// --- TI-5A advisory carriage: TIT-16..TIT-19, TIT-21, TIT-22 ------------------
//
// The TI-5A amendment to TENSION-IMPLEMENTATION-01 binds the carriage of
// tension into understanding formation to the advisory context role only:
// TensionContext is caller-supplied context metadata that must be disclosed
// at the surface yet may participate in no digest, no replay stage, no corpus
// selection, no weighting, no selection and no conditioning behaviour
// (PT-1..PT-6 prohibited materialisation forms). The battery below proves
// formation invariance behaviourally, not by observation.

// tensionContextForTest fabricates one advisory TensionAssessment carriage
// for the invariance battery. Fabrication is legitimate here and only here:
// the carriage is caller-supplied metadata (TI-5A) — the formation chain
// validates nothing about it and consumes nothing from it. Primitive-plane
// validity (side namespace, scoring, identity) is proven by the
// internal/tension and internal/synaptic suites.
func tensionContextForTest(band tension.TensionBand) []tension.TensionAssessment {
	return []tension.TensionAssessment{{
		Revision: tension.DefaultPolicy().Revision,
		Scope:    "fa-assertion|asrt-alice-001->fa-assertion|asrt-bob-001",
		Axis:     tension.AxisRelationship,
		Score:    0.70,
		Band:     band,
		Identity: "carriage-proof-" + string(band),
		Contributors: []tension.TensionContributor{
			{RecordType: "FA-RELATIONSHIP", RecordID: "fa-relationship-901",
				Digest: "carriage-witness", Side: tension.SideBalanceAffirm,
				Weight: 0.90, Driver: tension.DriverContradiction},
			{RecordType: "FA-RELATIONSHIP", RecordID: "fa-relationship-901",
				Digest: "carriage-witness", Side: tension.SideBalanceOppose,
				Weight: 0.40, Driver: tension.DriverBalance},
		},
		Drivers: []string{tension.DriverContradiction, tension.DriverBalance},
	}}
}

// fingerprintOf reduces one formation to the digest- and render-level
// fingerprints of record — every chain-derived value the formation produces.
// The TI-5A battery asserts pairwise equality of this fingerprint with and
// without tension carriage: any participation of tension in formation
// behaviour must manifest as a fingerprint divergence.
func fingerprintOf(f *Formation) map[string]string {
	return map[string]string{
		"EventID":            f.EventID,
		"X.WorkingSetDigest": f.X.WorkingSetDigest,
		"X.GoalDigest":       f.X.GoalDigest,
		"X.StrategyDigest":   f.X.StrategyDigest,
		"X.LensConditioning": f.X.LensConditioningDigest,
		"X.PerspectiveSet":   f.X.PerspectiveSetDigest,
		"X.Result.Digest":    f.X.Result.Digest,
		"X.Digest":           f.X.Digest,
		"RequestDigest":      f.RequestDigest,
		"RequestRender":      f.RequestRender,
		"E.Digest":           f.E.Digest,
		"C.Digest":           f.C.Digest,
		"EC.Digest":          f.EC.Digest,
		"H.Digest":           f.H.Digest,
	}
}

func assertFingerprintsEqual(t *testing.T, a, b map[string]string) {
	t.Helper()
	for k, v := range a {
		if b[k] != v {
			t.Fatalf("fingerprint divergence %s: without=%s with=%s — tension participated in formation behaviour (TI-5A PT violation)", k, v, b[k])
		}
	}
}

// TestTIT16CorpusInvariance (TI-5A TIT-16): the corpus is identical with and
// without tension disclosure — same dereference evidence, same record set,
// same count, same ordering. Zero estate writes either way.
func TestTIT16CorpusInvariance(t *testing.T) {
	st := seedKnowledgeEstate(t, "Bob's favourite colour is Blue.")
	baseline := estateBaseline(t, st)
	in := declaredInputs()
	fA, err := Formulate(st, in)
	if err != nil {
		t.Fatalf("formulate without tension: %v", err)
	}
	in.TensionContext = tensionContextForTest(tension.BandHigh)
	fB, err := Formulate(st, in)
	if err != nil {
		t.Fatalf("formulate with tension: %v", err)
	}
	if len(fA.TensionContext) != 0 || len(fB.TensionContext) != 1 {
		t.Fatalf("advisory carriage not carried verbatim: without=%d with=%d", len(fA.TensionContext), len(fB.TensionContext))
	}
	if !reflect.DeepEqual(fA.Deref, fB.Deref) {
		t.Fatalf("dereference evidence diverged with tension disclosure — corpus modification (PT-1 prohibited)")
	}
	assertFingerprintsEqual(t, fingerprintOf(fA), fingerprintOf(fB))
	assertNoEstateWrites(t, st, baseline)
}

// TestTIT17RelationshipInvariance (TI-5A TIT-17): relationship selection is
// unchanged by tension — no relationship added, removed or reprioritised.
func TestTIT17RelationshipInvariance(t *testing.T) {
	st := seedKnowledgeEstate(t, "Bob's favourite colour is Blue.")
	relsBefore, err := st.Enumerate("FA-RELATIONSHIP")
	if err != nil {
		t.Fatalf("enumerate relationships: %v", err)
	}
	in := declaredInputs()
	fA, err := Formulate(st, in)
	if err != nil {
		t.Fatalf("formulate without tension: %v", err)
	}
	in.TensionContext = tensionContextForTest(tension.BandCritical)
	fB, err := Formulate(st, in)
	if err != nil {
		t.Fatalf("formulate with tension: %v", err)
	}
	relsAfter, err := st.Enumerate("FA-RELATIONSHIP")
	if err != nil {
		t.Fatalf("enumerate relationships: %v", err)
	}
	if !reflect.DeepEqual(relsBefore, relsAfter) {
		t.Fatalf("relationship enumeration diverged under tension disclosure — relationship weighting (PT-3 prohibited)")
	}
	assertFingerprintsEqual(t, fingerprintOf(fA), fingerprintOf(fB))
}

// TestTIT18PromptConstructionInvariance (TI-5A TIT-18): the prompt of record
// is byte-identical with and without tension — the disclosure lives at the
// surface report, never inside the prompt construction.
func TestTIT18PromptConstructionInvariance(t *testing.T) {
	st := seedKnowledgeEstate(t, "Bob's favourite colour is Blue.")
	in := declaredInputs()
	fA, err := Formulate(st, in)
	if err != nil {
		t.Fatalf("formulate without tension: %v", err)
	}
	in.TensionContext = tensionContextForTest(tension.BandHigh)
	fB, err := Formulate(st, in)
	if err != nil {
		t.Fatalf("formulate with tension: %v", err)
	}
	if fA.RequestDigest != fB.RequestDigest {
		t.Fatalf("request identity diverged with tension disclosure — prompt construction consumed tension (PT violation)")
	}
	if fA.RequestRender != fB.RequestRender {
		t.Fatalf("request render diverged with tension disclosure — the materialised prompt must be byte-identical (TIT-18)")
	}
}

// TestTIT19FormationIndependence (TI-5A TIT-19): the formation pipeline is
// identical with and without tension — identical fingerprints, replay of the
// tension-carried formation completes with zero divergence (replay never
// reflects over Inputs), and the carriage is additive only.
func TestTIT19FormationIndependence(t *testing.T) {
	st := seedKnowledgeEstate(t, "Bob's favourite colour is Blue.")
	in := declaredInputs()
	fA, err := Formulate(st, in)
	if err != nil {
		t.Fatalf("formulate without tension: %v", err)
	}
	in.TensionContext = tensionContextForTest(tension.BandHigh)
	fB, err := Formulate(st, in)
	if err != nil {
		t.Fatalf("formulate with tension: %v", err)
	}
	assertFingerprintsEqual(t, fingerprintOf(fA), fingerprintOf(fB))
	r, err := Replay(fB)
	if err != nil {
		t.Fatalf("replay of tension-carried formation: %v", err)
	}
	if !r.Complete() {
		for _, s := range r.Stages {
			t.Logf("stage %s: pinned=%s replay=%s match=%v (%s)", s.Stage, s.Pinned, s.Replay, s.Match, s.Detail)
		}
		t.Fatalf("replay of the tension-carried formation diverged — tension participated in a replay stage (PT violation)")
	}
}

// TestTIT21SelectionNeutrality (TI-5A TIT-21): LOW, HIGH and CRITICAL tension
// contexts produce formations identical to the untensioned formation — the
// assessment band never enters selection logic.
func TestTIT21SelectionNeutrality(t *testing.T) {
	st := seedKnowledgeEstate(t, "Bob's favourite colour is Blue.")
	bands := []tension.TensionBand{tension.BandLow, tension.BandHigh, tension.BandCritical}
	fs := make(map[string]map[string]string)
	in := declaredInputs()
	f, err := Formulate(st, in)
	if err != nil {
		t.Fatalf("formulate without tension: %v", err)
	}
	fs["none"] = fingerprintOf(f)
	for _, band := range bands {
		in.TensionContext = tensionContextForTest(band)
		f, err := Formulate(st, in)
		if err != nil {
			t.Fatalf("formulate with %s tension: %v", band, err)
		}
		fs[string(band)] = fingerprintOf(f)
	}
	for _, a := range bands {
		for _, b := range bands {
			if a >= b {
				continue
			}
			assertFingerprintsEqual(t, fs[string(a)], fs[string(b)])
		}
	}
	assertFingerprintsEqual(t, fs["none"], fs[string(tension.BandCritical)])
}

// TestTIT22ConditioningNeutrality (TI-5A TIT-22): perspective conditioning is
// invariant to tension — the lens-conditioning digest is identical with and
// without a HIGH tension carriage.
func TestTIT22ConditioningNeutrality(t *testing.T) {
	st := seedKnowledgeEstate(t, "Bob's favourite colour is Blue.")
	in := declaredInputs()
	in.LensIDs = []string{"fa-lens-001"}
	fA, err := Formulate(st, in)
	if err != nil {
		t.Fatalf("formulate without tension: %v", err)
	}
	in.TensionContext = tensionContextForTest(tension.BandHigh)
	fB, err := Formulate(st, in)
	if err != nil {
		t.Fatalf("formulate with tension: %v", err)
	}
	if fA.X.LensConditioningDigest != fB.X.LensConditioningDigest {
		t.Fatalf("lens conditioning digest diverged with tension disclosure — conditioning influence (PT-6 prohibited)")
	}
	assertFingerprintsEqual(t, fingerprintOf(fA), fingerprintOf(fB))
}
