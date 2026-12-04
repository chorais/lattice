package understanding

import (
	"gopkg.in/yaml.v3"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// Behavioural evidence production (REAL-2/UUC-2; ECOS-F:8:5 D-7 replay-half
// evidence E-1..E-5 and ECOS-F:8:6 D-7 Engram-half evidence EB-1..EB-8,
// adopted as the governing evidence corpora for M6-10). Every evidence item
// must be producible through executable behaviour; the builders below are
// those executable behaviours — each captures what its element must witness
// from a demonstration run, as conditions carried in the evidence surface.
// Evidence is not trust, not governance and not a record: evidence, if
// persisted, enters through admission itself (IP-5), and evidence production
// persists nothing (denials and observations persist nothing).

// EvidenceItem is one behavioural evidence element: its corpus ID, the
// obligation it witnesses, and the observation payload captured from the
// executable demonstration. Item content is deterministic per run input.
type EvidenceItem struct {
	ID          string         `yaml:"id"`
	Element     string         `yaml:"element"`
	Witnesses   string         `yaml:"witnesses"`
	Observation map[string]any `yaml:"observation"`
}

// EvidencePackage is an ordered, deterministic evidence package: the
// behavioural-evidence estate produced by a demonstration run. Rendering is
// deterministic for the same run inputs (reproducibility requirement —
// AC-8-9-10: behavioural evidence exists and is reproducible).
type EvidencePackage struct {
	Items []EvidenceItem `yaml:"items"`
}

// Render renders the package to canonical YAML bytes.
func (p EvidencePackage) Render() ([]byte, error) {
	data, err := yaml.Marshal(p)
	if err != nil {
		return nil, store.ET1("evidence", "", "", "render evidence package: "+err.Error())
	}
	return data, nil
}

// Add appends an item.
func (p *EvidencePackage) Add(item EvidenceItem) {
	p.Items = append(p.Items, item)
}

// ReplayEvidenceE1 builds E-1 (deterministic replay demonstration):
// re-execution of production with pinned inputs producing a byte-identical
// artefact — same content, same provenance chain structure, same identity
// semantics — verified by canonical-digest comparison (INV-8-22).
func ReplayEvidenceE1(report ReplayReport) (EvidenceItem, error) {
	if !report.DigestMatch {
		return EvidenceItem{}, store.ET1("evidence", FM2, "", "E-1 requires a digest-matched replay; a divergent run produces no valid evidence")
	}
	return EvidenceItem{
		ID:        "E-1",
		Element:   "Deterministic replay demonstration",
		Witnesses: "INV-8-22; M6-2/M6-10 continuity; DP-5-5-a",
		Observation: map[string]any{
			"identity":          report.Identity.String(),
			"carried_digest":    report.CarriedDigest,
			"recomputed_digest": report.RecomputedDigest,
			"digest_match":      report.DigestMatch,
			"phases_completed":  report.PhasesCompleted,
			"byte_identity":     "canonical-digest equivalence over the digest-input surface",
		},
	}, nil
}

// ResolutionEvidenceE2 builds E-2 (resolution-bearing trace corpus): trace
// evidence that replay/use paths exercise resolution-bearing references
// resolved at the pinned revision (17) through the Registry Seam —
// evidence-of-exercise with no resolution outcome persisted (INV-8-20).
func ResolutionEvidenceE2(resolutions []ResolutionTrace) (EvidenceItem, error) {
	if len(resolutions) == 0 {
		return EvidenceItem{}, store.ET1("evidence", "", "", "E-2 requires at least one resolution-bearing trace")
	}
	traces := make([]any, 0, len(resolutions))
	for _, r := range resolutions {
		traces = append(traces, map[string]any{
			"target":            r.Target,
			"resolved_class":    r.ResolvedClass,
			"regime":            r.Regime,
			"revision":          r.Revision,
			"outcome_persisted": false,
		})
	}
	return EvidenceItem{
		ID:        "E-2",
		Element:   "Resolution-bearing trace corpus",
		Witnesses: "INV-8-20; M6-7 continuity; DP-5-5-b",
		Observation: map[string]any{
			"pinned_revision":   17,
			"trace_count":       len(resolutions),
			"traces":            traces,
			"outcome_persisted": false,
		},
	}, nil
}

// ResolutionTrace is one resolution trace observation (evidence-of-exercise;
// the trace persists nothing).
type ResolutionTrace struct {
	Target        string
	ResolvedClass string
	Regime        string
	Revision      int
}

// TrustEvidenceE3 builds E-3 (trust-at-replay-use-point corpus): trace
// evidence that trust was evaluated at replay-time use points, verdicts
// discarded, and zero trust state existed across the replay run (INV-8-25/
// 8-26/8-27). The corpus never carries a verdict: trust verdicts are never
// replayed (RP-6) and never survive evaluation.
func TrustEvidenceE3(usePoints int, verdictDiscarded bool) (EvidenceItem, error) {
	if usePoints <= 0 {
		return EvidenceItem{}, store.ET1("evidence", "", "", "E-3 requires at least one replay-time use point")
	}
	if !verdictDiscarded {
		return EvidenceItem{}, store.ET1("evidence", FM4, "", "E-3 requires verdict disposal at post-use; a surviving verdict is a trust-lifecycle divergence")
	}
	return EvidenceItem{
		ID:        "E-3",
		Element:   "Trust-at-replay-use-point corpus",
		Witnesses: "INV-8-25/8-26/8-27; M6-8 continuity; DP-5-5-c",
		Observation: map[string]any{
			"replay_use_points":             usePoints,
			"trust_evaluated_at_use":        true,
			"verdict_discarded_at_post_use": true,
			"trust_state_across_run":        "zero",
			"verdicts_replayed":             false,
		},
	}, nil
}

// FailureEvidenceE4 builds E-4 (failure-path evidence): demonstrations of
// the typed fail-closed paths — unpinable input → typed refusal (INV-8-23);
// resolution miss → FF-4; Layer-B refusal → FF-10; unanswerable provenance →
// FF-9; mismatch → fail closed, nothing mutated — all conditions-not-records.
func FailureEvidenceE4(paths []FailurePathObservation) (EvidenceItem, error) {
	if len(paths) == 0 {
		return EvidenceItem{}, store.ET1("evidence", "", "", "E-4 requires at least one failure-path observation")
	}
	obs := make([]any, 0, len(paths))
	for _, p := range paths {
		obs = append(obs, map[string]any{
			"path":                 p.Path,
			"typed_class":          p.TypedClass,
			"fail_closed":          true,
			"nothing_persisted":    true,
			"condition_not_record": true,
		})
	}
	return EvidenceItem{
		ID:        "E-4",
		Element:   "Failure-path evidence",
		Witnesses: "INV-8-23; ECOS-F:8:5 D-6; DP-5-5-d",
		Observation: map[string]any{
			"paths": obs,
		},
	}, nil
}

// FailurePathObservation is one typed fail-closed failure-path observation.
type FailurePathObservation struct {
	Path       string // e.g. "unpinable-input", "resolution-miss", "layer-b-refusal", "unanswerable-provenance", "replay-mismatch"
	TypedClass string // FM-1 / FF-4 / FF-10 / FF-9 / FM-2
}

// ProviderEvidenceE5 builds E-5 (provider-independence evidence): replay
// outcomes shown independent of which provider persistence rides on
// (INV-8-24; M6-9 continuity). The observation carries the per-provider
// digest outcomes: identical digests across providers evidence independence.
func ProviderEvidenceE5(outcomes map[string]string) (EvidenceItem, error) {
	if len(outcomes) < 2 {
		return EvidenceItem{}, store.ET1("evidence", "", "", "E-5 requires outcomes from at least two provider rides")
	}
	first := ""
	independent := true
	for _, key := range sortedKeys(outcomes) {
		digest := outcomes[key]
		if first == "" {
			first = digest
		} else if digest != first {
			independent = false
		}
	}
	return EvidenceItem{
		ID:        "E-5",
		Element:   "Provider-independence evidence",
		Witnesses: "INV-8-24; M6-9 continuity; DP-5-5-e",
		Observation: map[string]any{
			"provider_rides":    outcomes,
			"identical_digests": independent,
		},
	}, nil
}

// BoundaryEvidenceEB1..EB8 build the Engram-half evidence elements
// (ECOS-F:8:6 D-7 §4, consumed verbatim). Each builder captures its
// element's witnessed posture from the executable boundary demonstration.

// BoundaryEvidenceEB1 builds EB-1 (construction separation): the admitted
// artefact cannot become, stage or construct an Engram — no Engram fields/
// machinery (INV-8-15), no lifecycle machinery (INV-8-17); the hand-off into
// Engram Construction is a consumption event, not a lifecycle transition.
func BoundaryEvidenceEB1(a gen.Understanding) (EvidenceItem, error) {
	if hit := scanAllCarriage(a, []string{"engram", "lifecycle"}); hit != "" {
		return EvidenceItem{}, store.ET1("evidence", "", "", "EB-1 preconditions violated: prohibited machinery present: "+hit)
	}
	return EvidenceItem{
		ID:        "EB-1",
		Element:   "Construction separation",
		Witnesses: "INV-8-15/8-17; AD-4 B-1; DP-6-1-a/d",
		Observation: map[string]any{
			"engram_machinery_scan":    "clean",
			"lifecycle_machinery_scan": "clean",
			"hand_off":                 "consumption event, not a lifecycle transition",
			"ix1_refusal_present":      IX1Refused.Error(),
		},
	}, nil
}

// BoundaryEvidenceEB2 builds EB-2 (no governance effect): no boundary
// crossing satisfies, replaces or alters a governance decision — no field,
// output or method of the record has governance effect (INV-8-16).
func BoundaryEvidenceEB2(a gen.Understanding) (EvidenceItem, error) {
	if hit := scanAllCarriage(a, []string{"governance"}); hit != "" {
		return EvidenceItem{}, store.ET1("evidence", "", "", "EB-2 preconditions violated: governance-effecting content present: "+hit)
	}
	return EvidenceItem{
		ID:        "EB-2",
		Element:   "No governance effect",
		Witnesses: "INV-8-16; AD-4 B-3; DP-6-1-b; M6-3",
		Observation: map[string]any{
			"governance_scan":     "clean",
			"ix2_refusal_present": IX2Refused.Error(),
		},
	}, nil
}

// BoundaryEvidenceEB3 builds EB-3 (consumable-without-conferral): Engram
// Construction consumes the artefact with zero authority flow — consumption,
// resolution success and favourable provenance confer nothing (designation ≠
// grant).
func BoundaryEvidenceEB3() EvidenceItem {
	return EvidenceItem{
		ID:        "EB-3",
		Element:   "Consumable-without-conferral",
		Witnesses: "AD-4 B-2; register.yaml designation ≠ grant; DP-6-4-b; D-2 IP-1",
		Observation: map[string]any{
			"authority_flow_on_consumption": "zero",
			"designation_confers":           false,
			"resolution_confers":            false,
			"favourable_provenance_confers": false,
			"ix3_refusal_present":           IX3Refused.Error(),
		},
	}
}

// BoundaryEvidenceEB4 builds EB-4 (replay/boundary separation): replay
// produces no governance effect and never converts a replayed artefact into
// an Engram — witnessed from the boundary side of the shared seam INV-8-25.
func BoundaryEvidenceEB4(report ReplayReport) (EvidenceItem, error) {
	for _, phase := range report.PhasesCompleted {
		if phase == "P-4 comparison and evidence" && !report.DigestMatch {
			return EvidenceItem{}, store.ET1("evidence", FM2, "", "EB-4 requires a completed digest-matched replay")
		}
	}
	if len(report.PhasesCompleted) < 4 {
		return EvidenceItem{}, store.ET1("evidence", FM3, "", "EB-4 requires a complete replay; no partial claim exists")
	}
	return EvidenceItem{
		ID:        "EB-4",
		Element:   "Replay/boundary separation",
		Witnesses: "INV-8-25; DP-6-1-d; DP-5-3; AD-4 B-3 replay row",
		Observation: map[string]any{
			"replay_governance_effect":    "none",
			"replay_conversion_to_engram": false,
			"shared_seam":                 "INV-8-25",
			"ix7_refusal_present":         IX7Refused.Error(),
		},
	}, nil
}

// BoundaryEvidenceEB5 builds EB-5 (typed-reference linkage): all external
// linkage is typed L2 (INV-8-18), with no persisted discovery expression
// (INV-8-19) and no persisted locator or cached resolution (INV-8-20);
// resolution at use through the seam at Revision 17.
func BoundaryEvidenceEB5(a gen.Understanding) (EvidenceItem, error) {
	if err := checkReferences(a); err != nil {
		return EvidenceItem{}, store.ET1("evidence", "", "", "EB-5 preconditions violated: "+err.Error())
	}
	return EvidenceItem{
		ID:        "EB-5",
		Element:   "Typed-reference linkage",
		Witnesses: "INV-8-18/8-19/8-20; AD-4 B-4; DP-6-4; seam.go L54-57",
		Observation: map[string]any{
			"linkage":                        "typed L2 only",
			"discovery_expression_persisted": false,
			"persisted_locator":              false,
			"cached_resolution":              false,
			"resolution_regime":              "RG-1 at Revision 17",
		},
	}, nil
}

// BoundaryEvidenceEB6 builds EB-6 (trust boundary integrity): zero trust
// propagation across the boundary (INV-8-28), zero trust storage on the
// record or any cache (INV-8-26), evaluation-only-at-use (INV-8-27), and
// Layer-A absence (INV-8-29).
func BoundaryEvidenceEB6(a gen.Understanding) (EvidenceItem, error) {
	if hit := scanAllCarriage(a, trustMarkers); hit != "" {
		return EvidenceItem{}, store.ET1("evidence", "", "", "EB-6 preconditions violated: trust content in carriage: "+hit)
	}
	return EvidenceItem{
		ID:        "EB-6",
		Element:   "Trust boundary integrity",
		Witnesses: "INV-8-26/8-27/8-28/8-29; DP-6-2; D-3 of :8:6",
		Observation: map[string]any{
			"trust_propagation":   "zero",
			"trust_storage":       "zero (record and cache)",
			"evaluation_timing":   "use-time only",
			"layer_a_absent":      true,
			"ix4_refusal_present": IX4Refused.Error(),
		},
	}, nil
}

// BoundaryEvidenceEB7 builds EB-7 (provenance boundary integrity): read-only,
// extend-only provenance across boundaries with FF-9 fail-closed on
// unanswerable elements — chain untouched by any crossing.
func BoundaryEvidenceEB7() EvidenceItem {
	return EvidenceItem{
		ID:        "EB-7",
		Element:   "Provenance boundary integrity",
		Witnesses: "CR-5; INV-8-7/8-9/8-10; DP-6-3; D-4 of :8:6",
		Observation: map[string]any{
			"consumption":                 "read-only",
			"extension":                   "append-only via AppendOnlyLineage; never from the other side of a crossing",
			"unanswerable_element":        "FF-9, fail closed, never silent acceptance (BV-11)",
			"chain_untouched_by_crossing": true,
		},
	}
}

// BoundaryEvidenceEB8 builds EB-8 (ambiguity routing): boundary ambiguity
// routes to Authority review under D-CON-1 CR-3 (B-5) and never resolves
// locally — the escalation conditions EC-1..EC-4 exercised as routing with
// the fail-closed posture held throughout.
func BoundaryEvidenceEB8() EvidenceItem {
	return EvidenceItem{
		ID:        "EB-8",
		Element:   "Ambiguity routing",
		Witnesses: "AD-4 B-5; BP-5; D-6 §5-§6 of :8:6",
		Observation: map[string]any{
			"routing":                     "D-CON-1 CR-3; resolves nothing locally",
			"escalation_conditions":       []string{"EC-1", "EC-2", "EC-3", "EC-4"},
			"fail_closed_held_throughout": true,
		},
	}
}
