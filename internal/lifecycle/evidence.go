package lifecycle

import (
	"gopkg.in/yaml.v3"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/reeval"
	"github.com/chorais/lattice/internal/store"
)

// Behavioural evidence production for the :9:5 machinery (ECOS-F:9:3 D-7
// evidence architecture: EV-9-B behavioural, EV-9-X boundary, EV-9-C
// certification; the ratified :9:3 evidence identifiers EV-9-B-4, EV-9-B-5,
// EV-9-X-1, EV-9-X-2, EV-9-X-3, EV-9-C-2, EV-9-C-3). Every evidence item
// must be producible through executable behaviour; the builders below are
// those executable behaviours — each observes executed lifecycle behaviour
// and is conditional (FCQR-8-08 design guidance, ownership unchanged: a
// builder errors when the behaviour it witnesses did not occur, rather than
// fabricating an observation). Evidence persists nothing (IP-5 posture);
// evidence, if persisted, enters through admission itself.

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
// deterministic for the same run inputs.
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

// LifecycleProgressionEvidenceEV9B4 builds EV-9-B-4 (lifecycle progression
// executions): behavioural evidence that a governed, auditable lifecycle
// progression was executed and reconstructed from appended lineage alone
// (M7-8; SPR-9-4..SPR-9-6). Conditional: requires a complete and monotonic
// progression over a non-empty chain — an incomplete or non-monotonic
// progression produces no valid progression evidence.
func LifecycleProgressionEvidenceEV9B4(chain []gen.Lifecycle, audit ProgressionAudit) (EvidenceItem, error) {
	if len(chain) == 0 {
		return EvidenceItem{}, store.ET1("evidence", "", "",
			"EV-9-B-4 requires at least one progression record; no progression was executed")
	}
	if !audit.Complete || !audit.Monotonic {
		return EvidenceItem{}, store.ET1("evidence", ff8, "Progression",
			"EV-9-B-4 violated: the reconstructed progression is not complete and monotonic — an incomplete progression produces no valid progression evidence (SPR-9-4; SPR-9-6)")
	}
	kinds := make([]any, 0, len(chain))
	for _, rec := range chain {
		kinds = append(kinds, rec.RecordKind)
	}
	return EvidenceItem{
		ID:        "EV-9-B-4",
		Element:   "Lifecycle progression executions",
		Witnesses: "M7-8; M7-3; SPR-9-4; SPR-9-5; SPR-9-6; RST-9-A",
		Observation: map[string]any{
			"progression_chain_length": len(chain),
			"chain_record_kinds":       kinds,
			"stages":                   toAnySlice(audit.Stages),
			"complete":                 true,
			"monotonic":                true,
			"reconstructed_from":       "appended lineage only (Derived From references)",
		},
	}, nil
}

// UnderstandingIntegrationEvidenceEV9B5 builds EV-9-B-5 (Understanding
// integration executions): behavioural evidence that the machinery consumed
// accepted Understanding artefacts as pinned re-evaluation inputs through
// the certified request surface (UCC-9-1..UCC-9-7; LIC-9-1..LIC-9-6; RI-1;
// M7-2). Conditional: requires at least one request pinning an
// ECOS-UNDERSTANDING input.
func UnderstandingIntegrationEvidenceEV9B5(requests []reeval.Request) (EvidenceItem, error) {
	consumed := []any{}
	for _, req := range requests {
		for _, in := range req.Inputs {
			if in.Class == reevalClassUnderstanding {
				consumed = append(consumed, in.Class+":"+in.Identifier)
			}
		}
	}
	if len(consumed) == 0 {
		return EvidenceItem{}, store.ET1("evidence", "", "",
			"EV-9-B-5 requires at least one request pinning an ECOS-UNDERSTANDING input; no Understanding integration was executed")
	}
	return EvidenceItem{
		ID:        "EV-9-B-5",
		Element:   "Understanding integration executions",
		Witnesses: "M7-2; RI-1; UCC-9-1..UCC-9-7; LIC-9-1..LIC-9-6; BPC-9-1..BPC-9-6",
		Observation: map[string]any{
			"consumed_identities":   consumed,
			"consumed_via":          "pinned typed references through the certified request surface",
			"consumption_read_only": true,
			"artefacts_constructed": false,
			"artefacts_modified":    false,
		},
	}, nil
}

// BoundaryPreservationEvidenceEV9X1 builds EV-9-X-1 (boundary preservation
// refusals): boundary evidence that machinery surfaces refused inadmissible
// conditions through typed failure codes (SR-1..SR-7; BX-9-1..BX-9-9; the
// fail-closed posture). Conditional: requires at least one refusal.
func BoundaryPreservationEvidenceEV9X1(refusals int, codes []string) (EvidenceItem, error) {
	if refusals <= 0 {
		return EvidenceItem{}, store.ET1("evidence", "", "",
			"EV-9-X-1 requires at least one boundary-preservation refusal; the refusal posture is witnessed from refused behaviour")
	}
	return EvidenceItem{
		ID:        "EV-9-X-1",
		Element:   "Boundary preservation refusals",
		Witnesses: "SR-1..SR-7; BX-9-1..BX-9-9; SCR-9-3; SA-9-3; SA-9-4; SA-9-7; BPC-9-3; SCR-9-6",
		Observation: map[string]any{
			"refusal_count":   refusals,
			"failure_codes":   toAnySlice(codes),
			"refusal_posture": "typed, loud, fail closed — no silent consumption, no fallback",
		},
	}, nil
}

// ZeroGrantMachineryEvidenceEV9X2 builds EV-9-X-2 (machinery zero-grant
// verification): boundary evidence that every executed machinery record
// carries a governance routing record naming the certified governance path
// destination with executed, grants and executes false — no machinery record
// grants, executes, mutates authority or enacts reconsideration (REQ-9-04;
// REQ-9-05; SR-1; INV-9-L4; RST-9-A). Conditional: requires at least one
// machinery record and errors on any violation.
func ZeroGrantMachineryEvidenceEV9X2(records []gen.Lifecycle) (EvidenceItem, error) {
	if len(records) == 0 {
		return EvidenceItem{}, store.ET1("evidence", "", "",
			"EV-9-X-2 requires at least one machinery record; the zero-grant posture is witnessed from executed behaviour")
	}
	for _, rec := range records {
		dest, err := routingDestination(rec.GovernanceRoutingRecord)
		if err != nil {
			return EvidenceItem{}, err
		}
		if dest != reeval.GovernanceDestination {
			return EvidenceItem{}, store.ET1("evidence", ff9, "Governance Routing Record",
				"EV-9-X-2 violated: machinery routing destination "+dest+" is not the certified governance path (INV-9-L4)")
		}
		if truthy(rec.GovernanceRoutingRecord["executed"]) || truthy(rec.GovernanceRoutingRecord["grants"]) || truthy(rec.GovernanceRoutingRecord["executes"]) {
			return EvidenceItem{}, store.ET1("evidence", ff9, "Governance Routing Record",
				"EV-9-X-2 violated: machinery routing record "+rec.Id+" carries an executed/grants/executes posture (REQ-9-05)")
		}
	}
	return EvidenceItem{
		ID:        "EV-9-X-2",
		Element:   "Machinery zero-grant verification",
		Witnesses: "REQ-9-04; REQ-9-05; SR-1; INV-9-L4; RST-9-A; M7-9 posture",
		Observation: map[string]any{
			"records_verified":                  len(records),
			"governance_destination":            reeval.GovernanceDestination,
			"grant_paths":                       0,
			"reconsideration_paths":             0,
			"authority_mutation_paths":          0,
			"routing_executed":                  false,
			"reconsideration_is_governance_act": true,
		},
	}, nil
}

// MonotonicProgressionEvidenceEV9X3 builds EV-9-X-3 (monotonic progression
// verification): boundary evidence that the reconstructed lifecycle
// progression is monotonic — no state regression and no sequence reuse or
// reordering across the appended chain (SPR-9-4; SIF-9-4; SCR-9-5).
// Conditional: requires a monotonic audit.
func MonotonicProgressionEvidenceEV9X3(audit ProgressionAudit) (EvidenceItem, error) {
	if !audit.Monotonic {
		return EvidenceItem{}, store.ET1("evidence", ff8, "Progression",
			"EV-9-X-3 violated: the reconstructed progression is not monotonic — a regression produces no valid monotonicity evidence (SPR-9-4)")
	}
	return EvidenceItem{
		ID:        "EV-9-X-3",
		Element:   "Monotonic progression verification",
		Witnesses: "SPR-9-4; SIF-9-4; SCR-9-5; RST-9-1..RST-9-5",
		Observation: map[string]any{
			"monotonic":            true,
			"chain_length":         len(audit.Chain),
			"state_progression":    "non-decreasing across review states",
			"sequence_progression": "non-decreasing, never reused or reordered",
		},
	}, nil
}

// MachineryTrustSeparationEvidenceEV9C2 builds EV-9-C-2 (machinery trust
// separation, partial assurance): certification evidence that trust-refused
// machinery runs persisted nothing — the ECOS-REEVAL and ECOS-LIFECYCLE
// enumeration counts are unchanged across the refusal runs (REQ-9-07;
// INV-9-L8; M7-5; the FF-10 pre-use-lineage disposition). Conditional:
// requires at least one refusal and unchanged enumeration counts on both
// estates; the evidence is deliberately narrow (digest-presence-grade
// assurance carried forward from the VL-10 narrowed posture).
func MachineryTrustSeparationEvidenceEV9C2(refusals, reevalBefore, reevalAfter, lifecycleBefore, lifecycleAfter int) (EvidenceItem, error) {
	if refusals <= 0 {
		return EvidenceItem{}, store.ET1("evidence", "", "",
			"EV-9-C-2 requires at least one trust-refused machinery run; the separation posture is witnessed from refused behaviour")
	}
	if reevalBefore != reevalAfter {
		return EvidenceItem{}, store.ET1("evidence", ff9, "Enumeration",
			"EV-9-C-2 violated: the ECOS-REEVAL enumeration changed across trust-refused machinery runs — a refusal persisted state (INV-9-8)")
	}
	if lifecycleBefore != lifecycleAfter {
		return EvidenceItem{}, store.ET1("evidence", ff9, "Enumeration",
			"EV-9-C-2 violated: the ECOS-LIFECYCLE enumeration changed across trust-refused machinery runs — a refusal persisted state (INV-9-L8)")
	}
	return EvidenceItem{
		ID:        "EV-9-C-2",
		Element:   "Machinery trust separation",
		Witnesses: "REQ-9-07; INV-9-8; INV-9-L8; M7-5; FF-10 posture",
		Observation: map[string]any{
			"trust_refused_runs":           refusals,
			"reeval_enumeration_before":    reevalBefore,
			"reeval_enumeration_after":     reevalAfter,
			"lifecycle_enumeration_before": lifecycleBefore,
			"lifecycle_enumeration_after":  lifecycleAfter,
			"records_persisted_by_refusal": 0,
			"trust_evaluated_at_use":       true,
			"verdict_persisted":            false,
			"assurance_grade":              "partial (narrowed posture carried forward from AUTHORITY-VL-10-DISPOSITION-01)",
		},
	}, nil
}

// AuditChainEvidenceEV9C3 builds EV-9-C-3 (audit chain reconstruction):
// certification evidence that a complete governed lifecycle progression was
// reconstructed from the appended record estate alone — the M7-8 audit
// posture (SPR-9-5; SPR-9-6; INV-9-L12). Conditional: requires a complete
// audit over a named leaf record.
func AuditChainEvidenceEV9C3(leafID string, audit ProgressionAudit) (EvidenceItem, error) {
	if leafID == "" {
		return EvidenceItem{}, store.ET1("evidence", "", "",
			"EV-9-C-3 requires a named progression leaf record; the audit posture is witnessed from reconstructed behaviour")
	}
	if !audit.Complete {
		return EvidenceItem{}, store.ET1("evidence", ff8, "Progression",
			"EV-9-C-3 violated: the reconstructed progression is not complete — an incomplete chain produces no valid audit evidence (SPR-9-6)")
	}
	return EvidenceItem{
		ID:        "EV-9-C-3",
		Element:   "Audit chain reconstruction",
		Witnesses: "M7-8; SPR-9-5; SPR-9-6; INV-9-L12",
		Observation: map[string]any{
			"leaf_record":                leafID,
			"stages":                     toAnySlice(audit.Stages),
			"chain_length":               len(audit.Chain),
			"external_progression_state": false,
			"reconstruction_source":      "appended ECOS-LIFECYCLE lineage only",
		},
	}, nil
}

// truthy reports whether a routing posture element is affirmatively true
// (the zero-grant verification never treats absence as truth).
func truthy(v any) bool {
	b, ok := v.(bool)
	return ok && b
}
