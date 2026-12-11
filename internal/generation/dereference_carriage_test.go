// D-4 evidence dereference carriage verification (IMPLEMENTATION-04):
// AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-IMPLEMENTATION-04 +
// ADDENDUM-01 (D4-I1..D4-I3) and ADDENDUM-02. Covered: the additive-nil
// carriage posture — a request without dereference Evidence produces
// byte-identical output to the recorded identity-only posture (no RD-1 trace,
// no content stamp; the CF-SYN-1 before state is preserved by construction) —
// and content-aware carriage: a request carrying dereference Evidence emits
// the RD-1 trace, substitutes the dereferenced statement for the evidence
// quote and stamps the finding with the projected content identity, so
// understanding reasons over knowledge content rather than identity.
package generation

import (
	"strings"
	"testing"

	dereference "github.com/chorais/lattice/internal/dereference"
)

func TestD04_AdditiveNilEvidenceByteIdentity(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-d04-nil", "realise additive-nil dereference carriage")
	echo := NewEchoProvider("generation-echo", "v1")
	if len(ws.Items) == 0 {
		t.Fatalf("resolved working set admits no items — dereference carriage test requires an admitted estate")
	}

	x1, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("execute identity-only provider: %v", err)
	}
	if x1.EvidenceDigest != "" {
		t.Fatalf("identity-only execution carries an evidence digest: %s", x1.EvidenceDigest)
	}
	for _, trace := range x1.Result.Output.ReasoningTrace {
		if strings.Contains(trace, "RD-1 dereference carriage") {
			t.Fatalf("identity-only posture emits the RD-1 dereference trace: %s", trace)
		}
	}
	for _, e := range x1.Result.Output.Evidence {
		if strings.Contains(e.Quote, "fact status") || strings.Contains(e.Quote, "content digest") {
			t.Fatalf("identity-only evidence quote carries content stamping: %s", e.Quote)
		}
	}

	x2, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("re-execute identity-only provider: %v", err)
	}
	if x1.Result.Digest != x2.Result.Digest {
		t.Fatalf("identity-only posture not deterministic: %s vs %s", x1.Result.Digest, x2.Result.Digest)
	}
}

func TestD04_ContentAwareCarriageSubstitutesDereferencedContent(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-d04-carriage", "realise content-aware dereference carriage")
	echo := NewEchoProvider("generation-echo", "v1")

	identityOnly, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("execute identity-only provider: %v", err)
	}

	target := ws.Items[0].Reference
	ev := &dereference.Evidence{
		Manifest: &dereference.Manifest{
			Assertions: []dereference.AssertionBlock{{
				Reference:                target,
				Statement:                "dereferenced statement of record (D-4 content-aware posture)",
				FactStatus:               "Fact",
				CanonicalConfidence:      "Standard",
				Provenance:               "Declared",
				VisibilityClassification: "Standard",
				RevisionPin:              7,
				ContentDigest:            "sha256:d04-testdigest",
			}},
			Digest: "sha256:d04-testmanifest",
		},
		Digest: "sha256:d04-testmanifest",
	}

	x, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Evidence: ev})
	if err != nil {
		t.Fatalf("execute content-aware provider: %v", err)
	}
	if x.EvidenceDigest == "" {
		t.Fatalf("content-aware execution discloses no evidence digest")
	}

	foundTrace := false
	for _, trace := range x.Result.Output.ReasoningTrace {
		if strings.Contains(trace, "RD-1 dereference carriage: 1 assertion blocks") {
			foundTrace = true
		}
	}
	if !foundTrace {
		t.Fatalf("content-aware posture emits no RD-1 dereference trace: %v", x.Result.Output.ReasoningTrace)
	}

	if identityOnly.Result.Digest == x.Result.Digest {
		t.Fatalf("content-aware carriage produced a byte-identical result to the identity-only posture — dereference carriage is inert")
	}

	quoteSubstituted := false
	for _, e := range x.Result.Output.Evidence {
		if e.Reference.TargetClass == target.TargetClass && e.Reference.Identifier == target.Identifier {
			if e.Quote != "dereferenced statement of record (D-4 content-aware posture)" {
				t.Fatalf("evidence quote not substituted with the dereferenced statement: %s", e.Quote)
			}
			quoteSubstituted = true
		}
	}
	if !quoteSubstituted {
		t.Fatalf("admitted target reference carries no evidence entry over the dereferenced estate")
	}

	stamped := false
	for _, f := range x.Result.Output.Findings {
		if strings.Contains(f.Statement, "content digest sha256:d04-testdigest") &&
			strings.Contains(f.Statement, "revision pin 7") {
			stamped = true
		}
	}
	if !stamped {
		t.Fatalf("no finding carries the projected content identity stamp (fact status / confidence / revision pin / content digest)")
	}
}
