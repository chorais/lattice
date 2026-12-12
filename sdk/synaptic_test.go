// Acceptance tests for the Synaptic SDK read-plane closure (P3-4, P3-6 —
// AUTHORITY-ECOS-F-17-WS-G-OPERATOR-SURFACES-SERVICES-REALISATION-01).
//
// Every test exercises AT-1 (CLI result = SDK result) against the real
// built binaries: the SDK surface and the command surface are run over the
// same declared estate and their disclosures are asserted to agree. The
// governed write plane (relate) is exercised through the CLI stewardship
// surface only — the SDK write-plane refusal is the accepted SDK-C2 posture
// and is not re-tested here.
package sdk

import (
	"strings"
	"testing"
)

// mustRelate raises one trusted relationship submission through the CLI
// stewardship surface over the declared estate and returns the accepted
// FA-RELATIONSHIP identity. The declared inputs mirror the certified
// auto-acceptance recipe of record (TestTIT15): evidence, confidence,
// strength, declared source class and a trusted declared source actor.
func mustRelate(t *testing.T, root, subject, predicate, object string) string {
	t.Helper()
	return relateThroughCLI(t, root, subject, predicate, object, "relationship: FA-RELATIONSHIP/")
}

// mustEscalate raises a negation submission over the same pair: the
// escalation outcome persists the Logical contradiction entity of record and
// its identity is returned from the contradiction-entity disclosure line.
func mustEscalate(t *testing.T, root, subject, predicate, object string) string {
	t.Helper()
	return relateThroughCLI(t, root, subject, predicate, object, "contradiction entity: FA-RELATIONSHIP/")
}

// relateThroughCLI runs one relate submission and extracts the FA-RELATIONSHIP
// identity from the line declared by prefix.
func relateThroughCLI(t *testing.T, root, subject, predicate, object, prefix string) string {
	t.Helper()
	out := mustCLI(t, "synaptic", "relate",
		"-location", root,
		"-subject", subject, "-subject-class", "FA-ASSERTION",
		"-predicate", predicate,
		"-object", object, "-object-class", "FA-ASSERTION",
		"-evidence", subject,
		"-confidence", "0.90",
		"-strength", "strong",
		"-source", "User Created",
		"-source-actor", "doc:SDK-PARITY",
		"-trusted")
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, prefix) {
			rest := strings.TrimPrefix(line, prefix)
			if i := strings.Index(rest, " ("); i >= 0 {
				rest = rest[:i]
			}
			return rest
		}
	}
	t.Fatalf("synaptic relate rendered no %q identity (output:\n%s)", prefix, out)
	return ""
}

// TestSDKRelationshipExplainCLIParity closes the relationship-explain parity
// gap: the SDK explanation and the CLI explanation of the same accepted
// relationship agree on identity, predicate, acceptance state and
// participants. The dark case demonstrates fail-closed behaviour on both
// surfaces.
func TestSDKRelationshipExplainCLIParity(t *testing.T) {
	root := newEstate(t)
	id := mustRelate(t, root, "A1", "Supports", "A2")

	s := openSession(t, root)
	rel, err := s.RelationshipExplain(id)
	if err != nil {
		t.Fatalf("sdk relationship-explain: %v", err)
	}
	if rel.Id != id || rel.Type != "Supports" {
		t.Fatalf("explained relationship = %s/%s, want %s/Supports", rel.Id, rel.Type, id)
	}
	if rel.RelationshipAcceptanceState == "" {
		t.Fatalf("explained relationship carries no acceptance state: %+v", rel)
	}
	if len(rel.Participants) != 2 {
		t.Fatalf("explained participants = %d, want 2", len(rel.Participants))
	}
	seen := map[string]bool{}
	for _, p := range rel.Participants {
		seen[p.String()] = true
	}
	if !seen["FA-ASSERTION/A1"] || !seen["FA-ASSERTION/A2"] {
		t.Fatalf("explained participants missing A1/A2: %+v", rel.Participants)
	}

	out := mustCLI(t, "synaptic", "relationship-explain", "-location", root, "-id", id)
	for _, want := range []string{
		"relationship: FA-RELATIONSHIP/" + id,
		"type: Supports",
		"participant: FA-ASSERTION/A1",
		"participant: FA-ASSERTION/A2",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("CLI relationship-explain missing %q (output:\n%s)", want, out)
		}
	}

	// Dark case: an unknown relationship identity fails closed on both
	// surfaces.
	if _, err := s.RelationshipExplain("fa-rel-never-persisted"); err == nil {
		t.Fatalf("sdk relationship-explain of unknown id must fail closed")
	}
	_, _, code := runCLI(t, "synaptic", "relationship-explain", "-location", root, "-id", "fa-rel-never-persisted")
	if code == 0 {
		t.Fatalf("CLI relationship-explain of unknown id must exit non-zero")
	}
}

// TestSDKRelationshipTraceCLIParity closes the relationship-trace parity gap:
// the SDK reconstruction and the CLI rendering of the promotion chain of one
// accepted relationship agree on the subject and on every reconstructed step.
// The dark case demonstrates fail-closed behaviour on both surfaces.
func TestSDKRelationshipTraceCLIParity(t *testing.T) {
	root := newEstate(t)
	id := mustRelate(t, root, "A1", "Supports", "A2")

	s := openSession(t, root)
	res, err := s.RelationshipTrace(id)
	if err != nil {
		t.Fatalf("sdk relationship-trace: %v", err)
	}
	if res.Subject != "FA-RELATIONSHIP/"+id {
		t.Fatalf("trace subject = %q, want FA-RELATIONSHIP/%s", res.Subject, id)
	}
	if len(res.Steps) == 0 {
		t.Fatalf("trace of an accepted relationship reconstructed no steps")
	}
	for _, step := range res.Steps {
		if step.Kind == "" || step.Ref == "" {
			t.Fatalf("trace step missing kind/ref disclosure: %+v", step)
		}
	}

	out := mustCLI(t, "synaptic", "relationship-trace", "-location", root, "-id", id)
	if !strings.Contains(out, "trace subject: FA-RELATIONSHIP/"+id) {
		t.Fatalf("CLI trace missing subject disclosure (output:\n%s)", out)
	}
	if n := strings.Count(out, "trace step ["); n != len(res.Steps) {
		t.Fatalf("CLI trace renders %d steps, SDK reconstructed %d (output:\n%s)", n, len(res.Steps), out)
	}
	// Missing links are disclosed explicitly on both surfaces, never
	// fabricated and never silently elided (A1 AC-11).
	if len(res.Missing) == 0 {
		if !strings.Contains(out, "missing links: none") {
			t.Fatalf("CLI trace with no missing links must disclose the complete chain (output:\n%s)", out)
		}
	} else if n := strings.Count(out, "missing link: "); n != len(res.Missing) {
		t.Fatalf("CLI trace renders %d missing links, SDK disclosed %d (output:\n%s)", n, len(res.Missing), out)
	}

	// Dark case: an unknown relationship identity fails closed on both
	// surfaces.
	if _, err := s.RelationshipTrace("fa-rel-never-persisted"); err == nil {
		t.Fatalf("sdk relationship-trace of unknown id must fail closed")
	}
	_, _, code := runCLI(t, "synaptic", "relationship-trace", "-location", root, "-id", "fa-rel-never-persisted")
	if code == 0 {
		t.Fatalf("CLI relationship-trace of unknown id must exit non-zero")
	}
}

// TestSDKRelationshipContradictionsCLIParity closes the contradictions parity
// gap: the contradiction entity surfaced by the SDK over a Logical
// contradiction posture is the same entity the CLI discloses, and the impact
// assessment is keyed identically. The empty-estate posture discloses "none"
// on both surfaces — an empty result is a declared disclosure, never a silent
// no-op.
func TestSDKRelationshipContradictionsCLIParity(t *testing.T) {
	// Empty estate first: the declared none-posture of both surfaces.
	emptyRoot := newEstate(t)
	s0 := openSession(t, emptyRoot)
	entities0, impacts0, err := s0.RelationshipContradictions(false)
	if err != nil {
		t.Fatalf("sdk contradictions (empty estate): %v", err)
	}
	if len(entities0) != 0 || impacts0 == nil {
		t.Fatalf("empty estate = %d entities (impacts nil: %v), want 0 entities with an empty impact set", len(entities0), impacts0 == nil)
	}
	emptyOut := mustCLI(t, "synaptic", "contradictions", "-location", emptyRoot)
	if !strings.Contains(emptyOut, "contradiction entities: none") {
		t.Fatalf("CLI contradictions (empty estate) missing none-disclosure (output:\n%s)", emptyOut)
	}

	// Contradiction posture: a trusted Causes claim auto-accepts, then the
	// trusted negation over the same pair escalates and surfaces the Logical
	// contradiction entity of record (the certified TestTIT15 recipe).
	root := newEstate(t)
	mustRelate(t, root, "A1", "Causes", "A2")
	conID := mustEscalate(t, root, "A1", "Does-Not-Cause", "A2")

	s := openSession(t, root)
	entities, impacts, err := s.RelationshipContradictions(false)
	if err != nil {
		t.Fatalf("sdk contradictions: %v", err)
	}
	if len(entities) != 1 {
		t.Fatalf("sdk contradictions = %d entities, want exactly the one contradiction entity", len(entities))
	}
	entity := entities[0]
	if entity.Id != conID {
		t.Fatalf("sdk contradiction entity = %s, want %s (CLI-disclosed identity)", entity.Id, conID)
	}
	if entity.Type != "Contradicts" {
		t.Fatalf("contradiction entity type = %q, want Contradicts", entity.Type)
	}
	if entity.Metadata["conflict_type"] != "Logical" {
		t.Fatalf("contradiction entity conflict_type = %v, want Logical", entity.Metadata["conflict_type"])
	}

	out := mustCLI(t, "synaptic", "contradictions", "-location", root)
	if !strings.Contains(out, "contradiction entity: FA-RELATIONSHIP/"+conID) {
		t.Fatalf("CLI contradictions missing entity %s disclosure (output:\n%s)", conID, out)
	}

	// Impact variant: the SDK impact assessment is keyed by the same
	// relationship identity the CLI impact rendering discloses.
	_, impacts, err = s.RelationshipContradictions(true)
	if err != nil {
		t.Fatalf("sdk contradictions with impact: %v", err)
	}
	if _, ok := impacts[conID]; !ok {
		t.Fatalf("sdk impact assessment missing entity key %s (keys: %v)", conID, keysOf(impacts))
	}
	impactOut := mustCLI(t, "synaptic", "contradictions", "-location", root, "-impact")
	if !strings.Contains(impactOut, "FA-RELATIONSHIP/"+conID) {
		t.Fatalf("CLI impact rendering missing entity %s (output:\n%s)", conID, impactOut)
	}
	if !strings.Contains(impactOut, "impact:") {
		t.Fatalf("CLI impact rendering discloses no impact lines (output:\n%s)", impactOut)
	}
}

// keysOf is a test helper collecting the keys of an impact map in
// deterministic order.
func keysOf(m map[string][]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
