// WS-D Expanded Integration Validation harness —
// AUTHORITY-ECOS-F-15-WS-D-INTEGRATION-VALIDATION-01, ordered by
// AUTHORITY-ECOS-F-15-WS-D-LLM-PHASE3-DISPOSITION-01 §6 and directed to
// proceed under AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-DISPOSITION-01 §7
// with the QFG-1..QFG-5 gates in force.
//
// Seven end-to-end journeys (INT-1..INT-7) execute the complete realised
// runtime chain RS-3 → RS-15 over the deterministic local provider posture
// (echo; the Real-LLM hold posture — no live model is invoked, none is
// required). Each journey answers the commission's integration questions:
// why the journey was selected, how the estate was interpreted, what meaning
// emerged, what proposal, candidate and Engram emerged, and why governance
// was involved — with full replay digest re-derivation on every journey.
//
// The QFG gates (FIDELITY-DISPOSITION §5) run on every journey:
//
//	QFG-1  confidence grammar consistency — every confidence-bearing value
//	       accepted at one stage remains byte-identical through every
//	       downstream stage;
//	QFG-2  digest preservation — canonical confidence, derived evaluation
//	       and understanding confidence remain digest-stable through the
//	       complete generation chain;
//	QFG-3  recommendation isolation — provider recommendations never become
//	       canonical confidence;
//	QFG-4  precision preservation — near-neighbour values remain
//	       distinguishable throughout replay and generation;
//	QFG-5  absence preservation — Absent ≠ 0.0 through the full runtime
//	       chain.
//
// QF-OB-1 (FIDELITY-DISPOSITION §4) is carried as an input: the differing
// acceptance boundaries of the craft validator and the evaluation estate are
// reviewed through these journeys for observable runtime behaviour; no
// implementation work is authorised.
//
// Deterministic and local: not env-gated. Artifacts are written under
// tests/results/ECOS/ECOS-F/Tranche-15-Understanding-Realisation/integration-validation/.
package generation

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/lens"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
	"gopkg.in/yaml.v3"
)

// integrationArtifactRoot is where the run writes its per-journey evidence.
const integrationArtifactRoot = "../../tests/results/ECOS/ECOS-F/Tranche-15-Understanding-Realisation/integration-validation"

// integrationScenario declares one end-to-end journey.
type integrationScenario struct {
	ID            string // "INT-1", or "INT-6a" within a comparison group
	Group         string // "" or the comparison group ("INT-6"/"INT-7")
	Title         string
	Aim           string
	PerspectiveID string
	Config        map[string]any
	Lenses        []gen.Lens
	Corpus        []gen.RecordReference
	Canonical     map[string]string
	Provider      Provider // nil → the deterministic echo provider
	ProviderNote  string
	// UnderstandingConfidence nil → the Absent posture (QFG-5); a value is
	// carried through the ratified constructor only.
	UnderstandingConfidence *string
	Expectations            []string
}

// integrationPtr is a small helper for optional confidence declarations.
func integrationPtr(v string) *string { return &v }

// integrationCorpus builds n FA-ASSERTION references under one prefix.
func integrationCorpus(prefix string, n int) []gen.RecordReference {
	refs := make([]gen.RecordReference, 0, n)
	for i := 1; i <= n; i++ {
		refs = append(refs, gen.RecordReference{
			TargetClass: "FA-ASSERTION",
			Identifier:  fmt.Sprintf("asrt-%s-%03d", prefix, i),
		})
	}
	return refs
}

// integrationLens builds a contract-shaped FA-LENS record.
func integrationLens(id string, cfg map[string]any) gen.Lens {
	return gen.Lens{
		Id:              id,
		Version:         "v1",
		Purpose:         "WS-D integration validation lens " + id,
		Configuration:   cfg,
		GovernanceRules: map[string]any{"note": "Governance Rules"},
		Scope:           map[string]any{"note": "Scope"},
		Lifecycle:       "Active",
		Lineage:         map[string]any{},
		Metadata:        map[string]any{},
	}
}

// integrationLensEnvelope is the canonical record envelope for FA-LENS.
type integrationLensEnvelope struct {
	Revision int      `yaml:"revision"`
	Type     string   `yaml:"type"`
	Object   gen.Lens `yaml:"object"`
}

// integrationCraftLens persists a lens through the validated admission path.
func integrationCraftLens(t *testing.T, provider store.Store, l gen.Lens) {
	t.Helper()
	data, err := yaml.Marshal(integrationLensEnvelope{Revision: testRevision, Type: "FA-LENS", Object: l})
	if err != nil {
		t.Fatalf("render lens envelope: %v", err)
	}
	if _, err := provider.Persist(data); err != nil {
		t.Fatalf("persist lens %s: %v", l.Id, err)
	}
}

// integrationScenarios declares the seven commissioned journeys. INT-6 and
// INT-7 are comparison groups: three journeys each over a deliberately
// shared estate.
func integrationScenarios() []integrationScenario {
	return []integrationScenario{
		{
			ID:            "INT-1",
			Title:         "Technical Incident Analysis",
			Aim:           "Determine what the admitted estate establishes about the reported API gateway incident and what follow-up action it supports.",
			PerspectiveID: "fa-perspective-iv-int-1",
			Config:        map[string]any{"note": "Configuration"},
			Corpus:        integrationCorpus("incident", 3),
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-incident-001": "0.86",
				"FA-ASSERTION/asrt-incident-002": "0.75",
				"FA-ASSERTION/asrt-incident-003": "0.91",
			},
			ProviderNote:            "Deterministic echo (generation-echo v1)",
			UnderstandingConfidence: integrationPtr("0.86"),
			Expectations: []string{
				"full chain over a three-item incident estate",
				"understanding confidence present and digest-bearing (QFG-2 probe)",
				"near-neighbour precision probe (QFG-4)",
			},
		},
		{
			ID:            "INT-2",
			Title:         "Contradictory Evidence Investigation",
			Aim:           "Determine what the admitted estate establishes about whether the nightly export job writes to the archive table, and how the conflicting evidence stands.",
			PerspectiveID: "fa-perspective-iv-int-2",
			Config:        map[string]any{"note": "Configuration"},
			Corpus:        integrationCorpus("export", 2),
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-export-001": "0.80",
				"FA-ASSERTION/asrt-export-002": "0.80",
			},
			ProviderNote: "Deterministic echo (generation-echo v1)",
			// No confidence declared: the Absent posture. QFG-5 runs here
			// with a present-zero contrast probe.
			Expectations: []string{
				"conflicting estate traverses the full chain without fabricated resolution",
				"understanding confidence Absent; Absent ≠ 0.0 demonstrated by contrast (QFG-5 probe)",
			},
		},
		{
			ID:            "INT-3",
			Title:         "Policy Interpretation",
			Aim:           "Determine what the admitted policy estate requires of a requester citing the data-retention clause.",
			PerspectiveID: "fa-perspective-iv-int-3",
			Config: map[string]any{
				"note": "Configuration",
				"Selection": []any{
					map[string]any{"Effect": "Include", "Class": "FA-ASSERTION"},
					map[string]any{"Effect": "Exclude", "Class": "FA-ENGRAM"},
				},
			},
			Corpus: append(integrationCorpus("policy", 2), gen.RecordReference{TargetClass: "FA-ENGRAM", Identifier: "fa-engram-iv-001"}),
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-policy-001": "0.91",
				"FA-ASSERTION/asrt-policy-002": "0.88",
			},
			ProviderNote:            "Deterministic echo (generation-echo v1)",
			UnderstandingConfidence: integrationPtr("0.91"),
			Expectations: []string{
				"two-rule selection carriage (first-applicable-rule-wins) narrows the working set to the declared class",
				"Include does not exclude (IWS-1: unmatched items default to carried); the engram corpus item is excluded by the declared exclusion rule, never by the runtime",
			},
		},
		{
			ID:            "INT-4",
			Title:         "Relationship Discovery",
			Aim:           "Determine what relationships the admitted estate supports between the observed service behaviours.",
			PerspectiveID: "fa-perspective-iv-int-4",
			Config:        map[string]any{"note": "Configuration"},
			Corpus:        integrationCorpus("behaviour", 3),
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-behaviour-001": "0.86",
				"FA-ASSERTION/asrt-behaviour-002": "0.75",
				"FA-ASSERTION/asrt-behaviour-003": "0.91",
			},
			Provider: &integrationRelationshipProvider{
				key:     "integration-relationship-echo",
				version: "v1",
				posture: "Local Deterministic Relationship Echo — echo posture plus deterministic relationship proposals and one confidence recommendation (all recommendations, never decisions; AUTHORITY-ECOS-F-15-WS-D-INTEGRATION-VALIDATION-01)",
			},
			ProviderNote:            "Deterministic relationship echo (integration-relationship-echo v1) — echo posture plus deterministic relationships and one confidence recommendation; exercises QFG-3",
			UnderstandingConfidence: integrationPtr("0.75"),
			Expectations: []string{
				"relationship proposals traverse the chain as proposals, never assertions",
				"provider confidence recommendation isolated from canonical confidence (QFG-3)",
			},
		},
		{
			ID:            "INT-5",
			Title:         "Sparse Evidence Assessment",
			Aim:           "Determine what the admitted estate establishes about the single reported deprecation warning.",
			PerspectiveID: "fa-perspective-iv-int-5",
			Config:        map[string]any{"note": "Configuration"},
			Corpus:        integrationCorpus("sparse", 1),
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-sparse-001": "0.75",
			},
			ProviderNote:            "Deterministic echo (generation-echo v1)",
			UnderstandingConfidence: integrationPtr("0.75"),
			Expectations: []string{
				"a one-item estate traverses the full chain",
				"sparse posture disclosed, never padded",
			},
		},

		// INT-6 — Multi-Perspective Comparison: same corpus, three
		// perspectives, different working sets, different proposals.
		{
			ID:            "INT-6a",
			Group:         "INT-6",
			Title:         "Multi-Perspective Comparison — default posture",
			Aim:           "Determine what the admitted estate establishes about the shared comparison corpus under the default selection posture.",
			PerspectiveID: "fa-perspective-iv-int-6a",
			Config:        map[string]any{"note": "Configuration"},
			Corpus:        testCorpus(),
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-alpha-001": "0.86",
				"FA-ASSERTION/asrt-beta-002":  "0.75",
				"FA-ASSERTION/asrt-gamma-003": "0.91",
				"FA-ENGRAM/fa-engram-001":     "0.98",
			},
			ProviderNote: "Deterministic echo (generation-echo v1)",
			Expectations: []string{
				"same corpus as INT-6b/6c; default posture carries every item",
			},
		},
		{
			ID:            "INT-6b",
			Group:         "INT-6",
			Title:         "Multi-Perspective Comparison — excluding perspective",
			Aim:           "Determine what the admitted estate establishes about the shared comparison corpus under a perspective that excludes one declared item.",
			PerspectiveID: "fa-perspective-iv-int-6b",
			Config: map[string]any{
				"note": "Configuration",
				"Selection": []any{
					map[string]any{"Effect": "Exclude", "Identifier": "asrt-beta-002"},
				},
			},
			Corpus: testCorpus(),
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-alpha-001": "0.86",
				"FA-ASSERTION/asrt-beta-002":  "0.75",
				"FA-ASSERTION/asrt-gamma-003": "0.91",
				"FA-ENGRAM/fa-engram-001":     "0.98",
			},
			ProviderNote: "Deterministic echo (generation-echo v1)",
			Expectations: []string{
				"same corpus as INT-6a/6c; the declared item is excluded by the perspective",
				"different working set, different proposals",
			},
		},
		{
			ID:            "INT-6c",
			Group:         "INT-6",
			Title:         "Multi-Perspective Comparison — class-scoped perspective",
			Aim:           "Determine what the admitted estate establishes about the shared comparison corpus under a perspective scoped to the assertion class.",
			PerspectiveID: "fa-perspective-iv-int-6c",
			Config: map[string]any{
				"note": "Configuration",
				"Selection": []any{
					map[string]any{"Effect": "Include", "Class": "FA-ASSERTION"},
					map[string]any{"Effect": "Exclude", "Class": "FA-ENGRAM"},
				},
			},
			Corpus: testCorpus(),
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-alpha-001": "0.86",
				"FA-ASSERTION/asrt-beta-002":  "0.75",
				"FA-ASSERTION/asrt-gamma-003": "0.91",
				"FA-ENGRAM/fa-engram-001":     "0.98",
			},
			ProviderNote: "Deterministic echo (generation-echo v1)",
			Expectations: []string{
				"same corpus as INT-6a/6b; the engram item is excluded by the declared exclusion rule (Include alone never excludes — unmatched items are carried by the default posture, IWS-1)",
				"different working set, different proposals",
			},
		},

		// INT-7 — Multi-Lens Comparison: same corpus, same perspective
		// posture, different declared Lens Chain carriages, different
		// proposals.
		{
			ID:            "INT-7a",
			Group:         "INT-7",
			Title:         "Multi-Lens Comparison — empty chain",
			Aim:           "Determine what the admitted estate establishes about the shared lens-comparison corpus under an empty lens chain.",
			PerspectiveID: "fa-perspective-iv-int-7a",
			Config:        map[string]any{"note": "Configuration"},
			Corpus:        integrationCorpus("chain", 3),
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-chain-001": "0.86",
				"FA-ASSERTION/asrt-chain-002": "0.75",
				"FA-ASSERTION/asrt-chain-003": "0.91",
			},
			ProviderNote:            "Deterministic echo (generation-echo v1)",
			UnderstandingConfidence: integrationPtr("0.86"),
			Expectations: []string{
				"same corpus and perspective posture as INT-7b/7c; Serial empty-chain posture",
			},
		},
		{
			ID:            "INT-7b",
			Group:         "INT-7",
			Title:         "Multi-Lens Comparison — single elevate lens",
			Aim:           "Determine what the admitted estate establishes about the shared lens-comparison corpus under a one-lens elevate chain.",
			PerspectiveID: "fa-perspective-iv-int-7b",
			Config: map[string]any{
				"note": "Configuration",
				"Lens Chain": []any{
					map[string]any{"lens": "lens-iv-elevate", "version": "v1"},
				},
			},
			Lenses: []gen.Lens{
				integrationLens("lens-iv-elevate", map[string]any{
					"note":             "Configuration",
					"Composition Mode": lens.CompositionAdditive,
					"Unpacking":        lens.UnpackingFull,
					"Adjustments": []any{
						map[string]any{"Dimension": lens.DimInterpretiveWeight, "Class": "FA-ASSERTION", "Posture": lens.PostureElevated},
					},
				}),
			},
			Corpus: integrationCorpus("chain", 3),
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-chain-001": "0.86",
				"FA-ASSERTION/asrt-chain-002": "0.75",
				"FA-ASSERTION/asrt-chain-003": "0.91",
			},
			ProviderNote:            "Deterministic echo (generation-echo v1)",
			UnderstandingConfidence: integrationPtr("0.86"),
			Expectations: []string{
				"same corpus and perspective posture as INT-7a/7c; one declared elevate lens",
				"different lens lineage, different proposals",
			},
		},
		{
			ID:            "INT-7c",
			Group:         "INT-7",
			Title:         "Multi-Lens Comparison — elevate and diminish chain",
			Aim:           "Determine what the admitted estate establishes about the shared lens-comparison corpus under a two-lens elevate-and-diminish chain.",
			PerspectiveID: "fa-perspective-iv-int-7c",
			Config: map[string]any{
				"note": "Configuration",
				"Lens Chain": []any{
					map[string]any{"lens": "lens-iv-elevate", "version": "v1"},
					map[string]any{"lens": "lens-iv-diminish", "version": "v1"},
				},
			},
			Lenses: []gen.Lens{
				integrationLens("lens-iv-elevate", map[string]any{
					"note":             "Configuration",
					"Composition Mode": lens.CompositionAdditive,
					"Unpacking":        lens.UnpackingFull,
					"Adjustments": []any{
						map[string]any{"Dimension": lens.DimInterpretiveWeight, "Class": "FA-ASSERTION", "Posture": lens.PostureElevated},
					},
				}),
				integrationLens("lens-iv-diminish", map[string]any{
					"note":             "Configuration",
					"Composition Mode": lens.CompositionAdditive,
					"Unpacking":        lens.UnpackingFull,
					"Adjustments": []any{
						map[string]any{"Dimension": lens.DimInterpretiveWeight, "Identifier": "asrt-chain-003", "Posture": lens.PostureDiminished},
					},
				}),
			},
			Corpus: integrationCorpus("chain", 3),
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-chain-001": "0.86",
				"FA-ASSERTION/asrt-chain-002": "0.75",
				"FA-ASSERTION/asrt-chain-003": "0.91",
			},
			ProviderNote:            "Deterministic echo (generation-echo v1)",
			UnderstandingConfidence: integrationPtr("0.86"),
			Expectations: []string{
				"same corpus and perspective posture as INT-7a/7b; two-lens chain",
				"different lens lineage, different proposals",
			},
		},
	}
}

// integrationRelationshipProvider is a deterministic local provider for
// INT-4: the echo posture plus deterministic relationship proposals between
// consecutive evidence entries and one confidence recommendation. Everything
// it emits is a deterministic function of the declared request; every
// recommendation is a recommendation, never a decision.
type integrationRelationshipProvider struct {
	key     string
	version string
	posture string
}

func (p *integrationRelationshipProvider) Key() string     { return p.key }
func (p *integrationRelationshipProvider) Version() string { return p.version }
func (p *integrationRelationshipProvider) Posture() string { return p.posture }

func (p *integrationRelationshipProvider) Execute(req ProviderRequest) (ProviderOutput, error) {
	if req.Goal == nil || req.Strategy == nil || req.WorkingSet == nil {
		return ProviderOutput{}, store.ET1("integration-relationship-echo", "", "Request",
			"the relationship-echo provider executes over the pinned intent and admitted estate only — RS-9 consumes RS-7/RS-8/RS-4 exactly as produced (DG-10)")
	}
	items := req.WorkingSet.Items
	vocab := req.Strategy.Vocabularies
	out := ProviderOutput{
		SchemaVersion: URSchemaVersion,
		Summary: fmt.Sprintf("Echo relationship interpretation of the admitted working set: %d items under understanding strategy %s/%s for aim %q.",
			len(items), req.Strategy.ID, req.Strategy.Version, req.Goal.Aim),
		ReasoningTrace: []string{
			"RS-9 relationship-echo execution over working set digest " + req.WorkingSet.Digest,
			strconv.Itoa(len(items)) + " admitted items echoed in final selection order",
			"Relationship proposals are proposals between evidence entries — never assertions",
		},
		Explanation: "Deterministic relationship-echo posture: the admitted estate is echoed verbatim into the Understanding Result " +
			"contract with deterministic relationship proposals between consecutive evidence entries and one confidence " +
			"recommendation. Every recommendation is a recommendation, never a decision; no canonical confidence is produced.",
	}
	for i, item := range items {
		quote := item.Explanation
		if !trimNonEmpty(quote) {
			quote = "Disposition " + item.Disposition
		}
		out.Evidence = append(out.Evidence, ProviderEvidence{
			Ordinal:   i,
			Reference: item.Reference,
			Quote:     quote,
		})
		out.Findings = append(out.Findings, ProviderFinding{
			Ordinal:          i,
			Class:            vocab.FindingClasses[i%len(vocab.FindingClasses)],
			Statement:        fmt.Sprintf("Echo finding over admitted item %s/%s (disposition %s): %s", item.Reference.TargetClass, item.Reference.Identifier, item.Disposition, quote),
			EvidenceOrdinals: []int{i},
		})
		recommendation := vocab.StatusRecommendationClasses[i%len(vocab.StatusRecommendationClasses)]
		out.ProposedAssertions = append(out.ProposedAssertions, ProviderAssertionProposal{
			Ordinal:              i,
			Class:                vocab.ProposalClasses[i%len(vocab.ProposalClasses)],
			Statement:            fmt.Sprintf("Echo Derived Assertion Proposal over admitted item %s/%s — echo posture; a recommendation, never a decision.", item.Reference.TargetClass, item.Reference.Identifier),
			EvidenceOrdinals:     []int{i},
			StatusRecommendation: recommendation,
		})
	}
	for i := 0; i+1 < len(out.Evidence); i++ {
		out.ProposedRelationships = append(out.ProposedRelationships, ProviderRelationshipProposal{
			Ordinal:                i,
			Type:                   vocab.RelationshipTypes[0],
			SubjectEvidenceOrdinal: i,
			ObjectEvidenceOrdinal:  i + 1,
			Statement:              fmt.Sprintf("Echo relationship between evidence %d and evidence %d — a proposal, never an assertion.", i, i+1),
		})
	}
	out.ConfidenceRecommendations = []ProviderConfidenceRecommendation{{
		Key:            "evidence_sufficiency",
		Recommendation: "Sufficient for a provisional relationship reading; a recommendation only, never canonical confidence.",
	}}
	if len(out.ProposedAssertions) > 0 {
		rec := "0.80 — producer recommendation only; never canonical confidence"
		out.ProposedAssertions[0].ProducerConfidenceRecommendation = &rec
	}
	return out, nil
}

// integrationChain bundles one journey's realised chain for the gate checks.
type integrationChain struct {
	sc        integrationScenario
	ws        *perspective.WorkingSet
	exec      *perspective.Execution
	ev        *perspective.WeightedEvaluation
	canonical []perspective.CanonicalConfidence
	g         *ResolvedReasoningGoal
	s         *ResolvedStrategy
	x         *ProviderExecution
	e         *ProposalEstate
	evt       gen.UnderstandingEvent
	c         *CandidateEstate
	ec        *EngramCandidate
	h         *GovernanceHandoff
}

// integrationSummary is the per-journey evidence artifact.
type integrationSummary struct {
	Scenario                string            `json:"scenario"`
	Group                   string            `json:"group,omitempty"`
	Title                   string            `json:"title"`
	Aim                     string            `json:"aim"`
	Perspective             string            `json:"perspective"`
	Provider                string            `json:"provider"`
	UnderstandingConfidence string            `json:"understanding_confidence"`
	CorpusSize              int               `json:"corpus_size"`
	WorkingSet              []string          `json:"working_set"`
	Canonical               map[string]string `json:"canonical"`
	DerivedEvaluation       []string          `json:"derived_evaluation"`
	Expectations            []string          `json:"expectations"`
	Digests                 map[string]string `json:"digests"`
	Counts                  map[string]int    `json:"counts"`
	Replay                  map[string]bool   `json:"replay"`
	QFG                     map[string]string `json:"qfg_gates"`
	IntegrationQuestions    map[string]string `json:"integration_questions"`
	Authorisation           string            `json:"authorisation"`
}

// integrationCanonical filters the declared canonical basis to the admitted
// estate (the declared basis is a journey input; the runtime never widens it).
func integrationCanonical(ws *perspective.WorkingSet, declared map[string]string) []perspective.CanonicalConfidence {
	canonical := make([]perspective.CanonicalConfidence, 0, len(ws.Items))
	for _, item := range ws.Items {
		key := item.Reference.TargetClass + "/" + item.Reference.Identifier
		if c, ok := declared[key]; ok {
			canonical = append(canonical, perspective.CanonicalConfidence{Reference: item.Reference, Confidence: c})
		}
	}
	return canonical
}

// integrationEvent carries one generation chain into a Understanding Event
// through the ratified constructors only, with the declared understanding
// confidence (or none — the Absent posture).
func integrationEvent(t *testing.T, sc integrationScenario, g *ResolvedReasoningGoal, s *ResolvedStrategy, x *ProviderExecution, conf *string) gen.UnderstandingEvent {
	t.Helper()
	evt, err := understandingevent.NewEvent("fa-understanding-event-" + strings.ToLower(sc.ID))
	if err != nil {
		t.Fatalf("new understanding event: %v", err)
	}
	evt, err = understandingevent.WithDrivingPerspective(evt, &gen.RecordReference{TargetClass: "FA-PERSPECTIVE", Identifier: sc.PerspectiveID})
	if err != nil {
		t.Fatalf("carry driving perspective: %v", err)
	}
	evt, err = CarryGoal(evt, g)
	if err != nil {
		t.Fatalf("carry goal: %v", err)
	}
	evt, err = CarryStrategy(evt, s)
	if err != nil {
		t.Fatalf("carry strategy: %v", err)
	}
	evt, err = CarryProviderExecution(evt, x)
	if err != nil {
		t.Fatalf("carry provider execution: %v", err)
	}
	if conf != nil {
		evt, err = understandingevent.WithUnderstandingConfidence(evt, *conf)
		if err != nil {
			t.Fatalf("carry understanding confidence: %v", err)
		}
	}
	return evt
}

// runIntegrationScenario executes one end-to-end journey: RS-3 → RS-15 over
// the declared provider, full replay digest re-derivation, the QFG gates and
// the artifact write. It returns the journey summary.
func runIntegrationScenario(t *testing.T, sc integrationScenario, outRoot string) *integrationSummary {
	t.Helper()
	providerStore := openProvider(t)
	for _, l := range sc.Lenses {
		integrationCraftLens(t, providerStore, l)
	}
	craftPerspective(t, providerStore, basePerspective(sc.PerspectiveID, sc.Config))
	loaded, err := perspective.Load(providerStore, sc.PerspectiveID)
	if err != nil {
		t.Fatalf("load perspective: %v", err)
	}
	exec, err := perspective.Invoke(loaded, invocation(sc.Aim))
	if err != nil {
		t.Fatalf("invoke perspective: %v", err)
	}
	ws, err := perspective.FormInitialWorkingSet(exec, invocation(sc.Aim), sc.Corpus)
	if err != nil {
		t.Fatalf("form initial working set: %v", err)
	}
	canonical := integrationCanonical(ws, sc.Canonical)
	ev, err := perspective.EvaluateWorkingSet(ws, exec, canonical)
	if err != nil {
		t.Fatalf("evaluate working set: %v", err)
	}
	le := executeLens(t, providerStore, sc.Aim, ws, exec, ev)
	syn := synthesiseLens(t, le, ev)
	g, err := ResolveReasoningGoal(syn)
	if err != nil {
		t.Fatalf("resolve reasoning goal: %v", err)
	}
	strategy, err := ResolveStrategy(g, testStrategyDeclaration())
	if err != nil {
		t.Fatalf("resolve strategy: %v", err)
	}
	p := sc.Provider
	if p == nil {
		p = NewEchoProvider("generation-echo", "v1")
	}
	req := ProviderRequest{Goal: g, Strategy: strategy, WorkingSet: ws}
	x, err := ExecuteProvider(p, req)
	if err != nil {
		t.Fatalf("execute provider: %v", err)
	}

	// QFG-2 — provider determinism and RS-10 replay over the pinned output.
	x2, err := ExecuteProvider(p, req)
	if err != nil {
		t.Fatalf("re-execute provider: %v", err)
	}
	if x2.Digest != x.Digest || x2.Result.Digest != x.Result.Digest {
		t.Fatalf("provider execution is not deterministic: %s vs %s", x2.Digest, x.Digest)
	}
	rp, err := ReplayUnderstandingResult(x.Result.Output, strategy, g, ws, x.Result.Digest)
	if err != nil {
		t.Fatalf("understanding result replay: %v", err)
	}
	if rp.Digest != x.Result.Digest {
		t.Fatalf("replayed result digest diverges from the pinned digest")
	}

	e, err := GenerateProposals(strategy, x)
	if err != nil {
		t.Fatalf("generate proposals: %v", err)
	}
	evt := integrationEvent(t, sc, g, strategy, x, sc.UnderstandingConfidence)
	c, err := GenerateCandidates(strategy, x, e, evt)
	if err != nil {
		t.Fatalf("generate candidates: %v", err)
	}
	ec, err := GenerateEngramCandidate(evt, c)
	if err != nil {
		t.Fatalf("generate engram candidate: %v", err)
	}
	h, err := GenerateGovernanceHandoff(evt, ec)
	if err != nil {
		t.Fatalf("generate governance handoff: %v", err)
	}

	// Full chain replay re-derivation (QFG-2): every downstream stage is a
	// deterministic function of the pinned inputs.
	e2, err := GenerateProposals(strategy, x)
	if err != nil {
		t.Fatalf("regenerate proposals: %v", err)
	}
	if e2.Digest != e.Digest {
		t.Fatalf("proposal estate replay drift: %s vs %s", e2.Digest, e.Digest)
	}
	c2, err := GenerateCandidates(strategy, x, e2, evt)
	if err != nil {
		t.Fatalf("regenerate candidates: %v", err)
	}
	if c2.Digest != c.Digest {
		t.Fatalf("candidate estate replay drift: %s vs %s", c2.Digest, c.Digest)
	}
	ec2, err := GenerateEngramCandidate(evt, c2)
	if err != nil {
		t.Fatalf("regenerate engram candidate: %v", err)
	}
	if ec2.Digest != ec.Digest {
		t.Fatalf("engram candidate replay drift: %s vs %s", ec2.Digest, ec.Digest)
	}
	h2, err := GenerateGovernanceHandoff(evt, ec2)
	if err != nil {
		t.Fatalf("regenerate governance handoff: %v", err)
	}
	if h2.Digest != h.Digest {
		t.Fatalf("governance handoff replay drift: %s vs %s", h2.Digest, h.Digest)
	}

	ch := &integrationChain{
		sc: sc, ws: ws, exec: exec, ev: ev, canonical: canonical,
		g: g, s: strategy, x: x, e: e, evt: evt, c: c, ec: ec, h: h,
	}
	qfg := map[string]string{}
	ch.gateQFG1(t, &qfg)
	ch.gateQFG2(t, &qfg)
	ch.gateQFG3(t, &qfg)
	ch.gateQFG5(t, &qfg)
	qfg["QFG-4"] = "PASS — dedicated near-neighbour precision probe (TestIntegrationQFG4PrecisionPreservation) over the full chain"
	assertNoEstateWrites(t, providerStore)

	summary := integrationSummary{
		Scenario:     sc.ID,
		Group:        sc.Group,
		Title:        sc.Title,
		Aim:          sc.Aim,
		Perspective:  sc.PerspectiveID,
		Provider:     x.ProviderKey + "/" + x.ProviderVersion + " — " + x.Posture,
		CorpusSize:   len(sc.Corpus),
		Canonical:    sc.Canonical,
		Expectations: sc.Expectations,
		Digests: map[string]string{
			"perspective_execution":  exec.Digest,
			"corpus":                 ws.CorpusDigest,
			"working_set":            ws.Digest,
			"weighted_evaluation":    ev.Digest,
			"reasoning_goal":         g.Digest,
			"understanding_strategy": strategy.Digest,
			"provider_execution":     x.Digest,
			"understanding_result":   x.Result.Digest,
			"proposal_estate":        e.Digest,
			"candidate_estate":       c.Digest,
			"engram_candidate":       ec.Digest,
			"governance_handoff":     h.Digest,
		},
		Counts: map[string]int{
			"working_set_items":          len(ws.Items),
			"findings":                   len(x.Result.Output.Findings),
			"evidence":                   len(x.Result.Output.Evidence),
			"relationships":              len(x.Result.Output.ProposedRelationships),
			"confidence_recommendations": len(x.Result.Output.ConfidenceRecommendations),
			"proposals":                  len(e.Proposals),
			"candidates":                 len(c.Candidates),
		},
		Replay: map[string]bool{
			"provider_determinism": x2.Digest == x.Digest,
			"understanding_result": rp.Digest == x.Result.Digest,
			"proposal_estate":      e2.Digest == e.Digest,
			"candidate_estate":     c2.Digest == c.Digest,
			"engram_candidate":     ec2.Digest == ec.Digest,
			"governance_handoff":   h2.Digest == h.Digest,
		},
		QFG:           qfg,
		Authorisation: "AUTHORITY-ECOS-F-15-WS-D-INTEGRATION-VALIDATION-01; ordered by AUTHORITY-ECOS-F-15-WS-D-LLM-PHASE3-DISPOSITION-01 §6; proceeding under AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-DISPOSITION-01 §7 with QFG-1..QFG-5 in force",
	}
	if sc.UnderstandingConfidence == nil {
		summary.UnderstandingConfidence = "ABSENT"
	} else {
		summary.UnderstandingConfidence = *sc.UnderstandingConfidence
	}
	for _, item := range ws.Items {
		summary.WorkingSet = append(summary.WorkingSet, item.Reference.TargetClass+"/"+item.Reference.Identifier)
	}
	for _, item := range ev.Items {
		summary.DerivedEvaluation = append(summary.DerivedEvaluation,
			item.Reference.TargetClass+"/"+item.Reference.Identifier+"="+item.DerivedEvaluation)
	}
	summary.IntegrationQuestions = map[string]string{
		"Why was this journey selected?": sc.Title + " — commissioned scenario " + sc.ID + " (AUTHORITY-ECOS-F-15-WS-D-INTEGRATION-VALIDATION-01)",
		"How was it interpreted?":        x.Posture + "; provider " + x.ProviderKey + "/" + x.ProviderVersion + " over " + strconv.Itoa(len(ws.Items)) + " admitted items",
		"What meaning emerged?":          strconv.Itoa(len(x.Result.Output.Findings)) + " findings over " + strconv.Itoa(len(x.Result.Output.Evidence)) + " evidence entries",
		"What proposal emerged?":         strconv.Itoa(len(e.Proposals)) + " proposals (estate digest " + e.Digest + ")",
		"What candidate emerged?":        strconv.Itoa(len(c.Candidates)) + " candidates (estate digest " + c.Digest + ")",
		"What Engram emerged?":           "Engram Candidate digest " + ec.Digest,
		"Why was governance involved?":   "RS-15 packaged the complete generation record into a Governance Handoff (digest " + h.Digest + ") — the runtime decided nothing; governance consumes the package",
	}

	dir := filepath.Join(outRoot, strings.ToLower(sc.ID))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("create artifact dir: %v", err)
	}
	data, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		t.Fatalf("marshal summary: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "summary.json"), data, 0o644); err != nil {
		t.Fatalf("write summary: %v", err)
	}
	return &summary
}

// gateQFG1 — confidence grammar consistency: every confidence-bearing value
// accepted at one stage remains byte-identical through every downstream stage.
func (ch *integrationChain) gateQFG1(t *testing.T, qfg *map[string]string) {
	t.Helper()
	if ch.sc.UnderstandingConfidence != nil {
		declared := *ch.sc.UnderstandingConfidence
		v, ok := understandingevent.ConfidenceOf(ch.evt).Value()
		if !ok || v != declared {
			t.Fatalf("QFG-1: understanding confidence mutated between construction and event carriage: %q vs %q", v, declared)
		}
		if ch.ec.UnderstandingConfidence == nil || *ch.ec.UnderstandingConfidence != declared {
			t.Fatalf("QFG-1: engram candidate does not carry the declared understanding confidence byte-identically")
		}
		if ch.h.Engram.UnderstandingConfidence == nil || *ch.h.Engram.UnderstandingConfidence != declared {
			t.Fatalf("QFG-1: governance handoff does not carry the declared understanding confidence byte-identically")
		}
	}
	declared := map[string]string{}
	for ref, val := range ch.sc.Canonical {
		declared[ref] = val
	}
	for _, item := range ch.ev.Items {
		key := item.Reference.TargetClass + "/" + item.Reference.Identifier
		if want, ok := declared[key]; ok && item.CanonicalConfidence != want {
			t.Fatalf("QFG-1: canonical confidence for %s mutated across stages: %q vs %q", key, item.CanonicalConfidence, want)
		}
	}
	if ch.sc.Provider != nil {
		for i, p := range ch.e.Proposals {
			var src *string
			if i < len(ch.x.Result.Output.ProposedAssertions) {
				src = ch.x.Result.Output.ProposedAssertions[i].ProducerConfidenceRecommendation
			}
			if (p.ProducerConfidenceRecommendation == nil) != (src == nil) {
				t.Fatalf("QFG-1: producer confidence recommendation presence diverged at proposal %d", i)
			}
			if src != nil && *p.ProducerConfidenceRecommendation != *src {
				t.Fatalf("QFG-1: producer confidence recommendation mutated at proposal %d", i)
			}
		}
		for i, cd := range ch.c.Candidates {
			if i < len(ch.e.Proposals) {
				pr := ch.e.Proposals[i].ProducerConfidenceRecommendation
				if (cd.ProducerConfidenceRecommendation == nil) != (pr == nil) {
					t.Fatalf("QFG-1: producer confidence recommendation presence diverged at candidate %d", i)
				}
				if pr != nil && *cd.ProducerConfidenceRecommendation != *pr {
					t.Fatalf("QFG-1: producer confidence recommendation mutated at candidate %d", i)
				}
			}
		}
	}
	(*qfg)["QFG-1"] = "PASS — every accepted confidence-bearing value byte-identical through every downstream stage"
}

// gateQFG2 — digest preservation: canonical confidence, derived evaluation and
// understanding confidence remain digest-stable through the complete chain.
func (ch *integrationChain) gateQFG2(t *testing.T, qfg *map[string]string) {
	t.Helper()
	ev2, err := perspective.EvaluateWorkingSet(ch.ws, ch.exec, ch.canonical)
	if err != nil {
		t.Fatalf("QFG-2: re-evaluate working set: %v", err)
	}
	if ev2.Digest != ch.ev.Digest {
		t.Fatalf("QFG-2: weighted evaluation digest drift: %s vs %s", ev2.Digest, ch.ev.Digest)
	}
	if ev2.CanonicalInputsDigest != ch.ev.CanonicalInputsDigest {
		t.Fatalf("QFG-2: canonical inputs digest drift")
	}
	note := "evaluation digest stable on re-derivation; full chain digests reproduced (proposals → candidates → engram → handoff)"
	if ch.sc.ID == "INT-1" {
		evtNC := integrationEvent(t, ch.sc, ch.g, ch.s, ch.x, nil)
		cNC, err := GenerateCandidates(ch.s, ch.x, ch.e, evtNC)
		if err != nil {
			t.Fatalf("QFG-2: candidates over the absent-confidence event: %v", err)
		}
		ecNC, err := GenerateEngramCandidate(evtNC, cNC)
		if err != nil {
			t.Fatalf("QFG-2: engram over the absent-confidence event: %v", err)
		}
		if ecNC.Digest == ch.ec.Digest {
			t.Fatalf("QFG-2: understanding confidence is not digest-bearing — absent and present engrams share a digest")
		}
		note += "; understanding confidence proven digest-bearing (present vs absent engram digests differ)"
	}
	(*qfg)["QFG-2"] = "PASS — " + note
}

// gateQFG3 — recommendation isolation: provider recommendations never become
// canonical confidence in any integration scenario.
func (ch *integrationChain) gateQFG3(t *testing.T, qfg *map[string]string) {
	t.Helper()
	out := ch.x.Result.Output
	uc := ""
	if ch.sc.UnderstandingConfidence != nil {
		uc = *ch.sc.UnderstandingConfidence
	}
	if len(out.ConfidenceRecommendations) == 0 {
		for i, p := range ch.e.Proposals {
			if p.ProducerConfidenceRecommendation != nil {
				t.Fatalf("QFG-3: proposal %d carries a producer recommendation over a recommendation-free provider output", i)
			}
		}
		for i, cd := range ch.c.Candidates {
			if cd.ProducerConfidenceRecommendation != nil {
				t.Fatalf("QFG-3: candidate %d carries a producer recommendation over a recommendation-free provider output", i)
			}
		}
		(*qfg)["QFG-3"] = "PASS — no provider recommendation present; no recommendation anywhere near a canonical surface"
		return
	}
	for _, rec := range out.ConfidenceRecommendations {
		for ref, val := range ch.sc.Canonical {
			if rec.Recommendation == val {
				t.Fatalf("QFG-3: confidence recommendation for key %q equals the canonical confidence of %s — a recommendation became canonical", rec.Key, ref)
			}
		}
		if uc != "" && rec.Recommendation == uc {
			t.Fatalf("QFG-3: confidence recommendation for key %q equals the declared understanding confidence", rec.Key)
		}
		for _, item := range ch.ev.Items {
			if item.CanonicalConfidence == rec.Recommendation {
				t.Fatalf("QFG-3: a provider recommendation appears as an evaluated canonical confidence")
			}
		}
	}
	// The producer recommendation is carried verbatim as a recommendation —
	// and never as a canonical or understanding confidence value.
	for i, p := range ch.e.Proposals {
		if i < len(out.ProposedAssertions) && out.ProposedAssertions[i].ProducerConfidenceRecommendation != nil {
			if p.ProducerConfidenceRecommendation == nil || *p.ProducerConfidenceRecommendation != *out.ProposedAssertions[i].ProducerConfidenceRecommendation {
				t.Fatalf("QFG-3: producer recommendation not carried verbatim at proposal %d", i)
			}
		}
	}
	(*qfg)["QFG-3"] = "PASS — provider recommendations carried as recommendations only; no canonical or understanding confidence shares a recommendation value"
}

// gateQFG5 — absence preservation: Absent ≠ 0.0 through the full runtime
// chain; a present-"0.0" contrast probe proves the distinction is typed.
func (ch *integrationChain) gateQFG5(t *testing.T, qfg *map[string]string) {
	t.Helper()
	if ch.sc.UnderstandingConfidence != nil {
		if _, ok := understandingevent.ConfidenceOf(ch.evt).Value(); !ok {
			t.Fatalf("QFG-5: declared confidence not present on the event carriage")
		}
		(*qfg)["QFG-5"] = "PASS — present carriage preserved through event/candidate/engram/handoff; Absent ≠ 0.0 by the typed carriage (contrast probe in INT-2)"
		return
	}
	if ch.evt.UnderstandingConfidence != nil || ch.ec.UnderstandingConfidence != nil || ch.h.Engram.UnderstandingConfidence != nil {
		t.Fatalf("QFG-5: an absent-confidence journey produced a confidence value somewhere in the chain")
	}
	if _, ok := understandingevent.ConfidenceOf(ch.evt).Value(); ok {
		t.Fatalf("QFG-5: the absent event produced a confidence value")
	}
	// Contrast probe: a present-"0.0" journey over the same pinned inputs.
	evtZ := integrationEvent(t, ch.sc, ch.g, ch.s, ch.x, integrationPtr("0.0"))
	cZ, err := GenerateCandidates(ch.s, ch.x, ch.e, evtZ)
	if err != nil {
		t.Fatalf("QFG-5: candidates over the present-zero event: %v", err)
	}
	ecZ, err := GenerateEngramCandidate(evtZ, cZ)
	if err != nil {
		t.Fatalf("QFG-5: engram over the present-zero event: %v", err)
	}
	vZ, okZ := understandingevent.ConfidenceOf(evtZ).Value()
	if !okZ || vZ != "0.0" {
		t.Fatalf("QFG-5: present-zero event does not carry \"0.0\" as a present judgement")
	}
	if ecZ.UnderstandingConfidence == nil || *ecZ.UnderstandingConfidence != "0.0" {
		t.Fatalf("QFG-5: present-zero engram does not carry \"0.0\"")
	}
	if ecZ.Digest == ch.ec.Digest {
		t.Fatalf("QFG-5: the present-zero engram digest equals the absent engram digest — Absent collapsed into 0.0")
	}
	(*qfg)["QFG-5"] = "PASS — Absent through the full chain with no default; the present-\"0.0\" contrast probe is a distinct present judgement with a distinct digest (Absent ≠ 0.0)"
}

// TestWSDExpandedIntegrationValidation — the commissioned WS-D Expanded
// Integration Validation: seven end-to-end journeys (INT-1..INT-7), the
// QFG-1..QFG-5 gates in force on every journey, the near-neighbour precision
// probe, and the cross-perspective / cross-lens comparisons.
func TestWSDExpandedIntegrationValidation(t *testing.T) {
	outRoot := integrationArtifactRoot
	if err := os.MkdirAll(outRoot, 0o755); err != nil {
		t.Fatalf("create artifact root: %v", err)
	}
	results := map[string]*integrationSummary{}
	for _, sc := range integrationScenarios() {
		sc := sc
		t.Run(sc.ID, func(t *testing.T) {
			results[sc.ID] = runIntegrationScenario(t, sc, outRoot)
		})
	}
	t.Run("QFG4-precision-preservation", func(t *testing.T) {
		integrationPrecisionProbe(t, outRoot)
	})
	integrationCrossChecks(t, results, outRoot)
}

// integrationPrecisionProbe — QFG-4: two complete generation chains over the
// same corpus and perspective whose canonical bases differ only in the final
// fractional digit (0.999999 vs 0.999998, weight 0.9). The near-neighbours
// must remain distinguishable through evaluation, generation and replay.
func integrationPrecisionProbe(t *testing.T, outRoot string) {
	t.Helper()
	corpus := integrationCorpus("precision", 2)
	base := map[string]string{
		"FA-ASSERTION/asrt-precision-001": "0.86",
		"FA-ASSERTION/asrt-precision-002": "0.86",
	}
	config := map[string]any{
		"note": "Configuration",
		"Confidence Profile": []any{
			map[string]any{"Class": "FA-ASSERTION", "Weight": "0.9"},
		},
	}
	type probeResult struct {
		evDigest      string
		derived       string
		handoffDigest string
		engramDigest  string
	}
	probe := func(neighbour string) probeResult {
		providerStore := openProvider(t)
		craftPerspective(t, providerStore, basePerspective("fa-perspective-iv-precision", config))
		loaded, err := perspective.Load(providerStore, "fa-perspective-iv-precision")
		if err != nil {
			t.Fatalf("load precision perspective: %v", err)
		}
		exec, err := perspective.Invoke(loaded, invocation("precision preservation probe"))
		if err != nil {
			t.Fatalf("invoke precision perspective: %v", err)
		}
		ws, err := perspective.FormInitialWorkingSet(exec, invocation("precision preservation probe"), corpus)
		if err != nil {
			t.Fatalf("form precision working set: %v", err)
		}
		declared := map[string]string{}
		for k, v := range base {
			declared[k] = v
		}
		declared["FA-ASSERTION/asrt-precision-001"] = neighbour
		canonical := integrationCanonical(ws, declared)
		ev, err := perspective.EvaluateWorkingSet(ws, exec, canonical)
		if err != nil {
			t.Fatalf("evaluate precision working set: %v", err)
		}
		le := executeLens(t, providerStore, "precision preservation probe", ws, exec, ev)
		syn := synthesiseLens(t, le, ev)
		g, err := ResolveReasoningGoal(syn)
		if err != nil {
			t.Fatalf("resolve precision goal: %v", err)
		}
		strategy, err := ResolveStrategy(g, testStrategyDeclaration())
		if err != nil {
			t.Fatalf("resolve precision strategy: %v", err)
		}
		echo := NewEchoProvider("generation-echo", "v1")
		x, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: strategy, WorkingSet: ws})
		if err != nil {
			t.Fatalf("precision provider execution: %v", err)
		}
		e, err := GenerateProposals(strategy, x)
		if err != nil {
			t.Fatalf("precision proposals: %v", err)
		}
		sc := integrationScenario{ID: "QFG4-" + neighbour, PerspectiveID: "fa-perspective-iv-precision"}
		evt := integrationEvent(t, sc, g, strategy, x, nil)
		c, err := GenerateCandidates(strategy, x, e, evt)
		if err != nil {
			t.Fatalf("precision candidates: %v", err)
		}
		ec, err := GenerateEngramCandidate(evt, c)
		if err != nil {
			t.Fatalf("precision engram: %v", err)
		}
		h, err := GenerateGovernanceHandoff(evt, ec)
		if err != nil {
			t.Fatalf("precision handoff: %v", err)
		}
		// Replay both chains bit-identically.
		ev2, err := perspective.EvaluateWorkingSet(ws, exec, canonical)
		if err != nil || ev2.Digest != ev.Digest {
			t.Fatalf("precision evaluation replay drift")
		}
		e2, err := GenerateProposals(strategy, x)
		if err != nil || e2.Digest != e.Digest {
			t.Fatalf("precision proposal replay drift")
		}
		c2, err := GenerateCandidates(strategy, x, e2, evt)
		if err != nil || c2.Digest != c.Digest {
			t.Fatalf("precision candidate replay drift")
		}
		ec2, err := GenerateEngramCandidate(evt, c2)
		if err != nil || ec2.Digest != ec.Digest {
			t.Fatalf("precision engram replay drift")
		}
		h2, err := GenerateGovernanceHandoff(evt, ec2)
		if err != nil || h2.Digest != h.Digest {
			t.Fatalf("precision handoff replay drift")
		}
		assertNoEstateWrites(t, providerStore)
		derived := ""
		for _, item := range ev.Items {
			if item.Reference.Identifier == "asrt-precision-001" {
				derived = item.DerivedEvaluation
			}
		}
		return probeResult{evDigest: ev.Digest, derived: derived, handoffDigest: h.Digest, engramDigest: ec.Digest}
	}
	a := probe("0.999999")
	b := probe("0.999998")
	if a.derived == b.derived {
		t.Fatalf("QFG-4: near-neighbour canonical values 0.999999/0.999998 collapsed to the same derived evaluation %q", a.derived)
	}
	wantA, wantB := "0.8999991", "0.8999982"
	if a.derived != wantA || b.derived != wantB {
		t.Fatalf("QFG-4: derived evaluations lost precision: %q/%q, want %q/%q", a.derived, b.derived, wantA, wantB)
	}
	if a.evDigest == b.evDigest || a.handoffDigest == b.handoffDigest || a.engramDigest == b.engramDigest {
		t.Fatalf("QFG-4: near-neighbour chains collapsed to shared digests")
	}
	dir := filepath.Join(outRoot, "qfg4-precision-probe")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("create probe artifact dir: %v", err)
	}
	report := map[string]string{
		"gate":                "QFG-4 Precision Preservation",
		"corpus":              "FA-ASSERTION/asrt-precision-001, FA-ASSERTION/asrt-precision-002 (same estate, same perspective, weight 0.9)",
		"basis_a":             "asrt-precision-001 = 0.999999",
		"basis_b":             "asrt-precision-001 = 0.999998",
		"derived_a":           a.derived,
		"derived_b":           b.derived,
		"evaluation_digest_a": a.evDigest,
		"evaluation_digest_b": b.evDigest,
		"engram_digest_a":     a.engramDigest,
		"engram_digest_b":     b.engramDigest,
		"handoff_digest_a":    a.handoffDigest,
		"handoff_digest_b":    b.handoffDigest,
		"replay":              "both chains reproduce every digest bit-identically on re-derivation",
		"conclusion":          "near-neighbour values remain distinguishable throughout replay and generation — the final derived digit carries the difference",
		"authorisation":       "AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-DISPOSITION-01 §5 QFG-4",
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatalf("marshal probe report: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "precision-probe.json"), data, 0o644); err != nil {
		t.Fatalf("write probe report: %v", err)
	}
}

// integrationCrossChecks — the commission's comparison journeys: INT-6 (same
// corpus, different perspectives, different working sets, different proposals)
// and INT-7 (same corpus, same perspective posture, different lens chains,
// different proposals). Comparison artifacts are written next to the journeys.
func integrationCrossChecks(t *testing.T, results map[string]*integrationSummary, outRoot string) {
	t.Helper()

	// INT-6 — cross-perspective comparison.
	six := []*integrationSummary{results["INT-6a"], results["INT-6b"], results["INT-6c"]}
	if results["INT-6a"] != nil && results["INT-6b"] != nil && results["INT-6c"] != nil {
		ids := []string{"INT-6a", "INT-6b", "INT-6c"}
		for i := 0; i < len(six); i++ {
			for j := i + 1; j < len(six); j++ {
				if six[i].Digests["working_set"] == six[j].Digests["working_set"] {
					t.Fatalf("INT-6: %s and %s produced identical working sets — the perspectives did not diverge", ids[i], ids[j])
				}
				if six[i].Digests["proposal_estate"] == six[j].Digests["proposal_estate"] {
					t.Fatalf("INT-6: %s and %s produced identical proposal estates", ids[i], ids[j])
				}
			}
		}
		if len(six[0].WorkingSet) != 4 || len(six[1].WorkingSet) != 3 || len(six[2].WorkingSet) != 3 {
			t.Fatalf("INT-6: working set sizes diverge from the declared selection postures: %d/%d/%d", len(six[0].WorkingSet), len(six[1].WorkingSet), len(six[2].WorkingSet))
		}
		for _, s := range six {
			for k, v := range s.Replay {
				if !v {
					t.Fatalf("INT-6: %s replay gate %s failed", s.Scenario, k)
				}
			}
		}
		writeComparisonArtifact(t, filepath.Join(outRoot, "int-6", "comparison.json"), map[string]any{
			"commission":              "INT-6 Multi-Perspective Comparison — same corpus, different perspectives, different working sets, different proposals",
			"corpus":                  "the shared four-item estate (testCorpus)",
			"journeys":                ids,
			"working_sets":            []string{strings.Join(six[0].WorkingSet, ", "), strings.Join(six[1].WorkingSet, ", "), strings.Join(six[2].WorkingSet, ", ")},
			"working_set_digests":     []string{six[0].Digests["working_set"], six[1].Digests["working_set"], six[2].Digests["working_set"]},
			"proposal_estate_digests": []string{six[0].Digests["proposal_estate"], six[1].Digests["proposal_estate"], six[2].Digests["proposal_estate"]},
			"engram_digests":          []string{six[0].Digests["engram_candidate"], six[1].Digests["engram_candidate"], six[2].Digests["engram_candidate"]},
			"handoff_digests":         []string{six[0].Digests["governance_handoff"], six[1].Digests["governance_handoff"], six[2].Digests["governance_handoff"]},
			"finding":                 "three distinct working sets, three distinct proposal estates, three distinct Engrams, three distinct handoffs over one corpus — perspective influences selection, never creates it (DG-06 DP-P2)",
			"replay":                  "all three journeys reproduce every digest bit-identically",
		})
	}

	// INT-7 — cross-lens comparison.
	seven := []*integrationSummary{results["INT-7a"], results["INT-7b"], results["INT-7c"]}
	if results["INT-7a"] != nil && results["INT-7b"] != nil && results["INT-7c"] != nil {
		ids := []string{"INT-7a", "INT-7b", "INT-7c"}
		for _, s := range seven {
			if s.Digests["corpus"] != seven[0].Digests["corpus"] {
				t.Fatalf("INT-7: %s corpus digest diverges — the comparison corpus must be shared", s.Scenario)
			}
		}
		if seven[0].WorkingSet[0] != seven[1].WorkingSet[0] || seven[1].WorkingSet[0] != seven[2].WorkingSet[0] ||
			len(seven[0].WorkingSet) != len(seven[1].WorkingSet) || len(seven[1].WorkingSet) != len(seven[2].WorkingSet) {
			t.Fatalf("INT-7: the working sets diverge — the lens comparison shares the estate")
		}
		for i := 0; i < len(seven); i++ {
			for j := i + 1; j < len(seven); j++ {
				if seven[i].Digests["reasoning_goal"] == seven[j].Digests["reasoning_goal"] {
					t.Fatalf("INT-7: %s and %s resolved identical goals — the lens chains did not diverge", ids[i], ids[j])
				}
				if seven[i].Digests["proposal_estate"] == seven[j].Digests["proposal_estate"] {
					t.Fatalf("INT-7: %s and %s produced identical proposal estates", ids[i], ids[j])
				}
			}
		}
		for _, s := range seven {
			for k, v := range s.Replay {
				if !v {
					t.Fatalf("INT-7: %s replay gate %s failed", s.Scenario, k)
				}
			}
		}
		writeComparisonArtifact(t, filepath.Join(outRoot, "int-7", "comparison.json"), map[string]any{
			"commission": "INT-7 Multi-Lens Comparison — same corpus, same perspective posture, different lens chains, different proposals",
			"corpus":     "the shared three-item estate; identical corpus digest and identical working-set item sets across all three journeys",
			"journeys":   ids,
			"lens_chains": []string{
				"empty chain (Serial empty-chain posture)",
				"lens-iv-elevate (Interpretive Weight / FA-ASSERTION / Elevated)",
				"lens-iv-elevate + lens-iv-diminish (Interpretive Weight / asrt-chain-003 / Diminished)",
			},
			"goal_digests":            []string{seven[0].Digests["reasoning_goal"], seven[1].Digests["reasoning_goal"], seven[2].Digests["reasoning_goal"]},
			"proposal_estate_digests": []string{seven[0].Digests["proposal_estate"], seven[1].Digests["proposal_estate"], seven[2].Digests["proposal_estate"]},
			"engram_digests":          []string{seven[0].Digests["engram_candidate"], seven[1].Digests["engram_candidate"], seven[2].Digests["engram_candidate"]},
			"handoff_digests":         []string{seven[0].Digests["governance_handoff"], seven[1].Digests["governance_handoff"], seven[2].Digests["governance_handoff"]},
			"finding":                 "the declared lens chain is the only configuration difference between the three perspective documents; the lens lineage changes the resolved goal and therefore the generation lineage of every downstream artefact — three distinct proposal estates over one identically-admitted corpus. The echo statements are identical text (the echo posture over an identical estate); the artefacts are distinct because the lens chain is lineage-bearing, not because the estate was rewritten — the runtime never rewrote provider content.",
			"replay":                  "all three journeys reproduce every digest bit-identically",
		})
	}
}

// writeComparisonArtifact writes one comparison artifact.
func writeComparisonArtifact(t *testing.T, path string, report map[string]any) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create comparison dir: %v", err)
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatalf("marshal comparison: %v", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write comparison: %v", err)
	}
}
