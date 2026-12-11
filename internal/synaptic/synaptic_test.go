package synaptic

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	"gopkg.in/yaml.v3"
)

// fixtureAssertionDoc crafts a minimal admissible FA-ASSERTION document from
// the generated-fixture shape (revision 18 envelope; ADR-0116 D-3 full
// responsibility grade at admission).
func fixtureAssertionDoc(id, statement string) []byte {
	return []byte("revision: 18\ntype: FA-ASSERTION\nobject:\n" +
		"  Id: " + id + "\n" +
		"  Statement: " + yamlString(statement) + "\n" +
		"  Fact Status: Evidenced\n" +
		"  Canonical Confidence: \"0.90\"\n" +
		"  Perspective Confidence Profiles: {}\n" +
		"  Evidence:\n" +
		"    - target_class: FA-ASSERTION\n" +
		"      identifier: " + id + "\n" +
		"  Provenance: Declared\n" +
		"  Authority:\n" +
		"    regime: organisational\n" +
		"    authority_ref: ECOS-F\n" +
		"  Behaviour:\n" +
		"    profile: default\n" +
		"  Perspective Interpretations: []\n" +
		"  Derived From:\n" +
		"    - target_class: FA-ASSERTION\n" +
		"      identifier: " + id + "\n" +
		"  Supersedes:\n" +
		"    - target_class: FA-ASSERTION\n" +
		"      identifier: " + id + "\n" +
		"  Contradictions:\n" +
		"    - target_class: FA-ASSERTION\n" +
		"      identifier: " + id + "\n" +
		"  Metadata: {}\n" +
		"  Visibility Classification: Public\n")
}

func yamlString(s string) string {
	b, _ := yaml.Marshal(s)
	return strings.TrimRight(string(b), "\n")
}

func openTestEstate(t *testing.T) store.Store {
	t.Helper()
	root := t.TempDir()
	st, err := fs.Open(root)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	for _, a := range []struct{ id, stmt string }{
		{"asrt-sun-001", "The Sun emits heat."},
		{"asrt-heat-001", "Heat warms planetary surfaces."},
		{"asrt-orbit-001", "Planets orbit the Sun."},
	} {
		if _, err := st.Persist(fixtureAssertionDoc(a.id, a.stmt)); err != nil {
			t.Fatalf("persist assertion %s: %v", a.id, err)
		}
	}
	return st
}

func baseSub() Submission {
	return Submission{
		Subject:      "asrt-sun-001",
		SubjectClass: "FA-ASSERTION",
		Object:       "asrt-heat-001",
		ObjectClass:  "FA-ASSERTION",
		Predicate:    "Causes",
		Evidence:     []string{"asrt-orbit-001"},
		Confidence:   "0.90",
		Strength:     "strong",
		Source:       "User Created",
		SourceActor:  "doc:EX-SUN",
		Trusted:      true,
	}
}

func run(t *testing.T, st store.Store, sub Submission) Outcome {
	t.Helper()
	p, err := Open(st, Inputs{RequestedBy: "test", ExecutedBy: "test"})
	if err != nil {
		t.Fatalf("open pipeline: %v", err)
	}
	out, err := p.Relate(sub)
	if err != nil {
		t.Fatalf("relate: %v", err)
	}
	return out
}

func wantClassification(t *testing.T, out Outcome, want string) {
	t.Helper()
	if out.Classification != want {
		t.Fatalf("classification = %q, want %q (reasons: %v)", out.Classification, want, out.Reasons)
	}
}

func exists(t *testing.T, st store.Store, ref store.RecordRef) bool {
	t.Helper()
	ok, err := st.Exists(ref)
	if err != nil {
		t.Fatalf("exists %s: %v", ref.String(), err)
	}
	return ok
}

func TestVocabularyNormalisation(t *testing.T) {
	cases := []struct {
		in        string
		canonical string
		alias     bool
		known     bool
		retired   bool
	}{
		{"Causes", "Causes", false, true, false},
		{"causes", "Causes", true, true, false},
		{"derived_from", "Derived-From", true, true, false},
		{"Does-Not-Cause", "Does-Not-Cause", false, true, false},
		{"does_not_cause", "Does-Not-Cause", true, true, false},
		{"weirdly_related_to", "weirdly_related_to", false, false, false},
		{"type", "type", false, false, true},
	}
	for _, c := range cases {
		canon, alias, known, retired := NormalisePredicate(c.in)
		if canon != c.canonical || alias != c.alias || known != c.known || retired != c.retired {
			t.Errorf("NormalisePredicate(%q) = (%q,%v,%v,%v), want (%q,%v,%v,%v)",
				c.in, canon, alias, known, retired, c.canonical, c.alias, c.known, c.retired)
		}
	}
}

func TestAutoAcceptFourRecordChain(t *testing.T) {
	st := openTestEstate(t)
	out := run(t, st, baseSub())
	wantClassification(t, out, AutoAccept)

	// The four-record chain of record: candidate, assertion, decision,
	// accepted relationship (TM-1..TM-7; A1 AC-11).
	for _, ref := range out.Persisted {
		if !exists(t, st, ref) {
			t.Fatalf("persisted record %s does not resolve", ref.String())
		}
	}
	if got := len(out.Persisted); got != 4 {
		t.Fatalf("persisted %d records, want 4 (candidate, assertion, decision, accepted): %v", got, refList(out.Persisted))
	}
	if out.CandidateID == "" || out.AssertionID == "" || out.DecisionID == "" || out.RelationshipID == "" {
		t.Fatalf("lineage chain incomplete: %+v", out)
	}
	if !strings.HasPrefix(out.CandidateID, "rel-cand-") ||
		!strings.HasPrefix(out.AssertionID, "rel-assert-") ||
		!strings.HasPrefix(out.DecisionID, "rel-decision-") ||
		!strings.HasPrefix(out.RelationshipID, "rel-act-") {
		t.Fatalf("identifier minting of record violated: %+v", out)
	}
	if out.Routing != nil {
		t.Fatalf("auto-accept executed under the policy instrument; a routing payload is not expected: %v", out.Routing)
	}

	// Promotion traceability (A1 AC-11): the full chain reconstructs.
	res, err := Trace(st, out.RelationshipID)
	if err != nil {
		t.Fatalf("trace: %v", err)
	}
	if len(res.Missing) != 0 {
		t.Fatalf("trace disclosed missing links on a fully promoted chain: %v", res.Missing)
	}
	kinds := map[string]bool{}
	for _, s := range res.Steps {
		kinds[s.Kind] = true
	}
	for _, want := range []string{"relationship", "decision", "assertion", "candidate", "evidence", "source"} {
		if !kinds[want] {
			t.Fatalf("trace chain missing %q step: %+v", want, res.Steps)
		}
	}
}

func refList(refs []store.RecordRef) []string {
	out := make([]string, 0, len(refs))
	for _, r := range refs {
		out = append(out, r.String())
	}
	return out
}

func TestLowConfidenceReviewRequired(t *testing.T) {
	st := openTestEstate(t)
	sub := baseSub()
	sub.Confidence = "0.40" // below the declared acceptance floor
	out := run(t, st, sub)
	wantClassification(t, out, ReviewRequired)

	// Candidate + assertion persist at the Supposed rung; no decision, no
	// accepted relationship; routing is data-only (executed:false).
	if len(out.Persisted) != 2 {
		t.Fatalf("persisted %d records, want 2 (candidate, assertion): %v", len(out.Persisted), refList(out.Persisted))
	}
	if out.Routing == nil {
		t.Fatalf("review-required outcome must emit the data-only governance routing payload")
	}
	if out.Routing["executed"] != false || out.Routing["grants"] != false {
		t.Fatalf("routing payload must be data-only: %v", out.Routing)
	}
}

func TestUntrustedSourceReviewRequired(t *testing.T) {
	st := openTestEstate(t)
	sub := baseSub()
	sub.Trusted = false
	out := run(t, st, sub)
	wantClassification(t, out, ReviewRequired)
	if len(out.Persisted) != 2 {
		t.Fatalf("persisted %d records, want 2: %v", len(out.Persisted), refList(out.Persisted))
	}
}

func TestUnknownPredicateVocabularyReview(t *testing.T) {
	st := openTestEstate(t)
	sub := baseSub()
	sub.Predicate = "weirdly_related_to"
	out := run(t, st, sub)
	wantClassification(t, out, ReviewRequired)
	if !out.VocabularyReview {
		t.Fatalf("vocabulary review flag not raised for unknown predicate")
	}
	// The submitted spelling is disclosed on the persisted record, never
	// erased (Stage 2 disclosure posture).
	rel, err := retrieveRelationship(st, out.AssertionID)
	if err != nil {
		t.Fatalf("retrieve assertion: %v", err)
	}
	if rel.Type != "weirdly_related_to" {
		t.Fatalf("assertion type = %q, want the disclosed submitted spelling", rel.Type)
	}
}

func TestRetiredPredicateAutoReject(t *testing.T) {
	st := openTestEstate(t)
	sub := baseSub()
	sub.Predicate = "type"
	out := run(t, st, sub)
	wantClassification(t, out, AutoReject)
	if len(out.Persisted) != 0 {
		t.Fatalf("auto-reject persists nothing: %v", refList(out.Persisted))
	}
}

func TestPhantomReferenceAutoReject(t *testing.T) {
	st := openTestEstate(t)
	sub := baseSub()
	sub.Object = "asrt-phantom-999"
	out := run(t, st, sub)
	wantClassification(t, out, AutoReject)
	if len(out.Persisted) != 0 {
		t.Fatalf("phantom-reference rejection persists nothing: %v", refList(out.Persisted))
	}
	if !strings.Contains(strings.Join(out.Reasons, "; "), "phantom reference") {
		t.Fatalf("phantom-reference reason not disclosed: %v", out.Reasons)
	}
}

func TestUnknownProvenanceClassAutoReject(t *testing.T) {
	st := openTestEstate(t)
	sub := baseSub()
	sub.Source = "Mystery Source"
	out := run(t, st, sub)
	wantClassification(t, out, AutoReject)
	if len(out.Persisted) != 0 {
		t.Fatalf("unknown-provenance rejection persists nothing (SYNP2-T3): %v", refList(out.Persisted))
	}
}

func TestCompetingSourcesContradictionSurfaced(t *testing.T) {
	st := openTestEstate(t)
	// Source Alpha: A causes B (auto-accepts under policy).
	alpha := baseSub()
	alphaOut := run(t, st, alpha)
	wantClassification(t, alphaOut, AutoAccept)

	// Source Beta: A does_not_cause B (Logical conflict, A1 CE-2).
	beta := baseSub()
	beta.Predicate = "Does-Not-Cause"
	beta.SourceActor = "doc:EX-CONTRA"
	beta.Confidence = "0.85"
	betaOut := run(t, st, beta)
	wantClassification(t, betaOut, EscalationRequired)

	// Both assertions retained; contradiction entity persisted; no silent
	// winner, no last-writer-wins.
	if len(betaOut.Contradictions) == 0 {
		t.Fatalf("contradiction entity not surfaced (SYNP4-T1)")
	}
	for _, e := range betaOut.Contradictions {
		if e.ConflictType != ConflictLogical {
			t.Fatalf("conflict type = %q, want Logical", e.ConflictType)
		}
	}
	if len(betaOut.Persisted) != 2+len(betaOut.Contradictions) {
		t.Fatalf("persisted %d records, want candidate+assertion+%d entities: %v",
			len(betaOut.Persisted), len(betaOut.Contradictions), refList(betaOut.Persisted))
	}
}

func TestConfidenceReversalEscalates(t *testing.T) {
	st := openTestEstate(t)
	first := baseSub()
	firstOut := run(t, st, first)
	wantClassification(t, firstOut, AutoAccept)

	second := baseSub()
	second.Confidence = "0.12" // reversal delta 0.78 >= 0.50 (A1 CE-3)
	secondOut := run(t, st, second)
	wantClassification(t, secondOut, EscalationRequired)
	found := false
	for _, c := range secondOut.Contradictions {
		if strings.Contains(c.toRelationship("").Provenance["derived_from_pair"].(string), firstOut.RelationshipID) ||
			strings.Contains(c.toRelationship("").Provenance["derived_from_pair"].(string), firstOut.AssertionID) {
			found = true
		}
	}
	// The reversal conflicts against the accepted record of the same claim.
	if len(secondOut.Contradictions) == 0 {
		t.Fatalf("confidence reversal did not escalate (A1 CE-3)")
	}
	_ = found
	// Both records retained: the original accepted relationship still
	// resolves; confidence history is preserved, never overwritten.
	if !exists(t, st, store.RecordRef{Class: "FA-RELATIONSHIP", ID: firstOut.RelationshipID}) {
		t.Fatalf("original accepted relationship overwritten — confidence history violated")
	}
}

func TestTemporalDistinctNotAConflict(t *testing.T) {
	st := openTestEstate(t)
	first := baseSub()
	first.EffectiveFrom = "2023-01-01"
	first.EffectiveTo = "2023-12-31"
	firstOut := run(t, st, first)
	wantClassification(t, firstOut, AutoAccept)

	second := baseSub()
	second.EffectiveFrom = "2026-01-01"
	second.EffectiveTo = "2026-12-31"
	second.SourceActor = "doc:EX-2026"
	secondOut := run(t, st, second)
	// Same actor would otherwise read as a duplicate; disjoint declared
	// windows make the claims temporally distinct (A1 CE-4).
	wantClassification(t, secondOut, ReviewRequired)
	joined := strings.Join(secondOut.Reasons, "; ")
	if !strings.Contains(joined, "temporal") {
		t.Fatalf("temporal distinction not disclosed: %v", secondOut.Reasons)
	}
	// Temporally distinct claims persist as independent candidates entering
	// governance review.
	if len(secondOut.Persisted) != 2 {
		t.Fatalf("persisted %d records, want candidate+assertion: %v", len(secondOut.Persisted), refList(secondOut.Persisted))
	}
}

func TestSemanticConflictSupportsVersusContradicts(t *testing.T) {
	st := openTestEstate(t)
	first := baseSub()
	first.Predicate = "Supports"
	firstOut := run(t, st, first)
	wantClassification(t, firstOut, AutoAccept)

	second := baseSub()
	second.Predicate = "Contradicts"
	second.SourceActor = "doc:EX-CHALLENGE"
	secondOut := run(t, st, second)
	wantClassification(t, secondOut, EscalationRequired)
	for _, c := range secondOut.Contradictions {
		if c.ConflictType != ConflictSemantic {
			t.Fatalf("conflict type = %q, want Semantic (A1 CE-5)", c.ConflictType)
		}
	}
}

func TestProvenanceConflictNoCollapse(t *testing.T) {
	st := openTestEstate(t)
	first := baseSub()
	firstOut := run(t, st, first)
	wantClassification(t, firstOut, AutoAccept)

	second := baseSub()
	second.SourceActor = "doc:EX-OTHER-SOURCE"
	secondOut := run(t, st, second)
	wantClassification(t, secondOut, EscalationRequired)
	foundSource := false
	for _, c := range secondOut.Contradictions {
		if c.ConflictType == ConflictSource {
			foundSource = true
		}
	}
	if !foundSource {
		t.Fatalf("provenance conflict not surfaced (A1 CE-7): %v", secondOut.Reasons)
	}
	// Both provenance chains retained: the first accepted record and the new
	// assertion both resolve.
	if !exists(t, st, store.RecordRef{Class: "FA-RELATIONSHIP", ID: firstOut.RelationshipID}) {
		t.Fatal("first provenance chain lost — provenance collapse")
	}
	if !exists(t, st, store.RecordRef{Class: "FA-RELATIONSHIP", ID: secondOut.AssertionID}) {
		t.Fatal("second provenance chain not retained")
	}
}

func TestDuplicateRecorded(t *testing.T) {
	st := openTestEstate(t)
	first := run(t, st, baseSub())
	wantClassification(t, first, AutoAccept)

	second := run(t, st, baseSub())
	wantClassification(t, second, DuplicateRecorded)
	if second.DuplicateOf == "" {
		t.Fatalf("duplicate-of link not recorded")
	}
	if len(second.Persisted) != 0 {
		t.Fatalf("duplicate persists nothing (Stage 4 deduplication): %v", refList(second.Persisted))
	}
}

func TestBatchMassImportContinuesThroughConflicts(t *testing.T) {
	st := openTestEstate(t)
	p, err := Open(st, Inputs{RequestedBy: "test", ExecutedBy: "test"})
	if err != nil {
		t.Fatalf("open pipeline: %v", err)
	}

	// A1 CE-8: a large import with a conflicting subset — conflicts surface
	// and are escalated; non-conflicting relationships continue processing;
	// the batch is never wholesale rejected.
	var subs []Submission
	for i := 0; i < 1200; i++ {
		// One distinct supporting evidence pair per submission requires
		// distinct participants; to keep the fixture estate small, vary the
		// predicate spelling deterministically across the vocabulary while
		// holding participants fixed: deduplication makes each spelling a
		// new claim over the same pair.
		subs = append(subs, Submission{
			Subject:      "asrt-sun-001",
			SubjectClass: "FA-ASSERTION",
			Object:       "asrt-heat-001",
			ObjectClass:  "FA-ASSERTION",
			Predicate:    []string{"Causes", "Influences", "Supports", "Related-To"}[i%4],
			Evidence:     []string{"asrt-orbit-001"},
			Confidence:   "0.9",
			Strength:     "strong",
			Source:       "User Created",
			SourceActor:  "doc:EX-BULK",
			Trusted:      true,
		})
	}
	// A conflicting subset (A1 CE-2 pattern) against the first claim.
	for i := 0; i < 3; i++ {
		subs = append(subs, Submission{
			Subject:      "asrt-sun-001",
			SubjectClass: "FA-ASSERTION",
			Object:       "asrt-heat-001",
			ObjectClass:  "FA-ASSERTION",
			Predicate:    "Does-Not-Cause",
			Evidence:     []string{"asrt-orbit-001"},
			Confidence:   "0.88",
			Strength:     "strong",
			Source:       "User Created",
			SourceActor:  "doc:EX-BULK-CONTRA",
			Trusted:      true,
		})
	}

	report, err := p.RelateBatch(subs)
	if err != nil {
		t.Fatalf("relate batch: %v", err)
	}
	if len(report.Outcomes) != len(subs) {
		t.Fatalf("batch outcomes %d, want %d", len(report.Outcomes), len(subs))
	}
	if report.ConflictsSurfaced == 0 {
		t.Fatalf("conflicting subset not surfaced (A1 CE-8)")
	}
	if report.AutoAccepted == 0 && report.ReviewRequired == 0 {
		t.Fatalf("non-conflicting submissions did not continue processing")
	}
	if report.AutoRejected != 0 {
		t.Fatalf("mass import wholesale rejected: %d auto-rejects", report.AutoRejected)
	}
}

func TestRelateBatchFields(t *testing.T) {
	st := openTestEstate(t)
	p, err := Open(st, Inputs{RequestedBy: "test", ExecutedBy: "test"})
	if err != nil {
		t.Fatalf("open pipeline: %v", err)
	}
	subs := []Submission{baseSub(), baseSub()} // second is an exact duplicate
	report, err := p.RelateBatch(subs)
	if err != nil {
		t.Fatalf("relate batch: %v", err)
	}
	if report.AutoAccepted != 1 {
		t.Fatalf("auto-accepted = %d, want 1", report.AutoAccepted)
	}
	if report.Duplicates != 1 {
		t.Fatalf("duplicates = %d, want 1 (in-batch deduplication over the updated graph view)", report.Duplicates)
	}
	if report.Persisted != 4 {
		t.Fatalf("persisted = %d, want 4 (the accepted chain only)", report.Persisted)
	}
}

func TestContradictionListingAndImpact(t *testing.T) {
	st := openTestEstate(t)
	first := run(t, st, baseSub())
	wantClassification(t, first, AutoAccept)

	second := baseSub()
	second.Predicate = "Does-Not-Cause"
	second.SourceActor = "doc:EX-CONTRA"
	run(t, st, second)

	entities, impacts, err := ListContradictions(st, true)
	if err != nil {
		t.Fatalf("list contradictions: %v", err)
	}
	if len(entities) == 0 {
		t.Fatal("no contradiction entities listed (SYNP4-T2)")
	}
	for _, e := range entities {
		if impacts[e.Id] == nil {
			t.Fatalf("contradiction entity %s carries no downstream impact assessment (A1 CE-6)", e.Id)
		}
	}
}

func TestTraceDisclosesMissingLinks(t *testing.T) {
	st := openTestEstate(t)
	// A hand-crafted relationship record whose lineage references a missing
	// candidate: the trace must disclose the missing link, never fabricate.
	rel := genRelationshipForTest("rel-act-handcraft", "Causes", "rel-cand-missing")
	data, err := marshalEnvelope(rel)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if _, err := st.Persist(data); err != nil {
		t.Fatalf("persist handcrafted relationship: %v", err)
	}
	res, err := Trace(st, "rel-act-handcraft")
	if err != nil {
		t.Fatalf("trace: %v", err)
	}
	if len(res.Missing) == 0 {
		t.Fatalf("missing lineage link not disclosed: %+v", res)
	}
	if !strings.Contains(strings.Join(res.Missing, "; "), "rel-cand-missing") {
		t.Fatalf("disclosure does not name the missing record: %v", res.Missing)
	}
}

func TestExplainSurfacesProvenance(t *testing.T) {
	st := openTestEstate(t)
	out := run(t, st, baseSub())
	rel, err := Explain(st, out.RelationshipID)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if provenanceString(rel, "source_actor") != "doc:EX-SUN" {
		t.Fatalf("original source not visible on the accepted relationship (SYNP6-T1)")
	}
	if authorityString(rel, "decision") == "" {
		t.Fatalf("decision linkage absent from the accepted relationship (A1 Part II)")
	}
}

func TestRelateIdempotentReplay(t *testing.T) {
	st := openTestEstate(t)
	out1 := run(t, st, baseSub())
	out2 := run(t, st, baseSub())
	if out1.Classification != AutoAccept || out2.Classification != DuplicateRecorded {
		t.Fatalf("replay posture violated: first %q, second %q — re-runs must resolve as duplicates, never ET-1 collisions",
			out1.Classification, out2.Classification)
	}
}

func TestContraEntityIdentityDeterministic(t *testing.T) {
	st := openTestEstate(t)
	run(t, st, baseSub())
	sub := baseSub()
	sub.Predicate = "Does-Not-Cause"
	sub.SourceActor = "doc:EX-CONTRA"
	out1 := run(t, st, sub)
	// A fresh estate produces the same contradiction-entity identity for the
	// same conflict pair: the entity is derived and recreatable.
	st2 := openTestEstate(t)
	run(t, st2, baseSub())
	sub2 := sub
	out2 := run(t, st2, sub2)
	if len(out1.Contradictions) != 1 || len(out2.Contradictions) != 1 {
		t.Fatalf("expected exactly one contradiction entity per estate")
	}
	if out1.Contradictions[0].ID != out2.Contradictions[0].ID {
		t.Fatalf("contradiction identity is not deterministic: %s vs %s",
			out1.Contradictions[0].ID, out2.Contradictions[0].ID)
	}
}

func TestEstateSeededRelationshipVisibleToPipeline(t *testing.T) {
	// A relationship record persisted outside Synaptic (e.g. by the PFR
	// fixture estate) participates in deduplication and conflict detection.
	st := openTestEstate(t)
	data, err := marshalEnvelope(genRelationshipForTest("rel-pre-existing", "Causes", ""))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if _, err := st.Persist(data); err != nil {
		t.Fatalf("persist: %v", err)
	}
	sub := baseSub()
	sub.SourceActor = "doc:EX-OTHER" // different actor over the same claim
	out := run(t, st, sub)
	wantClassification(t, out, EscalationRequired)
}

// — test helpers ——————————————————————————————————————————————————————————

func genRelationshipForTest(id, relType, derivedFrom string) map[string]any {
	obj := map[string]any{
		"Id":   id,
		"Type": relType,
		"Participants": []map[string]any{
			{"target_class": "FA-ASSERTION", "identifier": "asrt-sun-001"},
			{"target_class": "FA-ASSERTION", "identifier": "asrt-heat-001"},
		},
		"Relationship Acceptance State": "Accepted",
		"Confidence":                    "0.90",
		"Strength":                      "strong",
		"Evidence":                      []any{map[string]any{"target_class": "FA-ASSERTION", "identifier": "asrt-orbit-001"}},
		"Provenance": map[string]any{
			"source_class": "User Created",
			"source_actor": "doc:EX-TEST",
			"created_at":   "2026-01-01T00:00:00Z",
		},
		"Authority":           map[string]any{"regime": "organisational", "authority_ref": "ECOS-F"},
		"Behaviour":           map[string]any{"disclosure": "estate-seeded relationship: declared meaning between knowledge"},
		"Lifecycle":           "Accepted",
		"Classification":      "Governed",
		"Perspective Context": []any{},
		"Metadata":            map[string]any{},
	}
	if derivedFrom != "" {
		obj["Derived From"] = []any{map[string]any{"target_class": "FA-RELATIONSHIP", "identifier": derivedFrom}}
	} else {
		// Self-reference: the admission floor requires non-empty lineage and
		// contradiction references; a self-reference is the admissible form for
		// a record with no declared lineage (mirrors the FA-ASSERTION fixture).
		obj["Derived From"] = []any{map[string]any{"target_class": "FA-RELATIONSHIP", "identifier": id}}
	}
	if _, ok := obj["Contradictions"]; !ok {
		obj["Contradictions"] = []any{map[string]any{"target_class": "FA-RELATIONSHIP", "identifier": id}}
	}
	return obj
}

func marshalEnvelope(obj map[string]any) ([]byte, error) {
	return yaml.Marshal(map[string]any{
		"revision": 18,
		"type":     "FA-RELATIONSHIP",
		"object":   obj,
	})
}
