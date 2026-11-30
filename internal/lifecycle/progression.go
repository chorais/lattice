package lifecycle

import (
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// State progression machinery (ECOS-F:9:3 D-3 §SPR; AUTHORITY-ECOS-F:9:5
// D-4): lifecycle progression is monotonic and reconstructable from appended
// lineage (SPR-9-4, SPR-9-5) — the M7-8 realisation target. The progression
// audit derives the progression chain from Derived From lineage references
// alone: no progression state is stored anywhere outside the appended record
// estate, and the reconstruction is deterministic (SPR-9-6; INV-9-L12).
// Progression paths never grant: every progression path terminates in a
// record, a re-evaluation outcome or a governance act carried as routing
// data (RST-9-A; the lineage Assessment Never Grants → Re-Evaluation Never
// Grants → Governance Determines).

// The canonical progression stage tokens (SPR-9-4): the machinery record
// stages whose first occurrences, in root→leaf encounter order, constitute a
// complete governed lifecycle progression.
const (
	StageStimulusRecord            = "STIMULUS-RECORD"
	StageReviewInstance            = "REVIEW-INSTANCE"
	StageReviewTransitionEvaluated = "REVIEW-TRANSITION:EVALUATED"
	StageRoutingResult             = "ROUTING-RESULT"
	StageReviewTransitionClosed    = "REVIEW-TRANSITION:CLOSED"
)

// canonicalStages is the canonical five-token progression order (SPR-9-4).
var canonicalStages = []string{
	StageStimulusRecord,
	StageReviewInstance,
	StageReviewTransitionEvaluated,
	StageRoutingResult,
	StageReviewTransitionClosed,
}

// ProgressionAudit is the deterministic reconstruction of a lifecycle
// progression from appended lineage: the chain in root→leaf order, the
// monotonicity disposition (SPR-9-4), the observed stage sequence and the
// completeness disposition against the canonical five-token order (SPR-9-6).
type ProgressionAudit struct {
	Chain     []gen.Lifecycle
	Complete  bool
	Monotonic bool
	Stages    []string
}

// AuditProgression reconstructs the lifecycle progression terminating at the
// named leaf record (SPR-9-5): the chain is walked backwards through Derived
// From lineage references (each record's first lineage reference), retrieved
// through the certified persistence path, and evaluated in root→leaf order.
// A cycle is an internal invariant violation and fails typed (SPR-9-5).
func (p *Path) AuditProgression(leafID string) (ProgressionAudit, error) {
	if leafID == "" {
		return ProgressionAudit{}, store.ET1("progress", ff9, "Id",
			"SPR-9-5: the progression leaf identity is empty")
	}
	var backwards []gen.Lifecycle
	visited := map[string]bool{}
	cur := leafID
	for {
		if visited[cur] {
			return ProgressionAudit{}, store.ET1("progress", ff8, "Derived From",
				"SPR-9-5: the progression lineage contains a cycle at "+cur)
		}
		visited[cur] = true
		rec, err := p.Retrieve(cur)
		if err != nil {
			return ProgressionAudit{}, err
		}
		backwards = append(backwards, rec)
		if len(rec.DerivedFrom) == 0 {
			break
		}
		cur = rec.DerivedFrom[0].Identifier
	}
	// Reverse into root→leaf order.
	chain := make([]gen.Lifecycle, len(backwards))
	for i, rec := range backwards {
		chain[len(backwards)-1-i] = rec
	}

	audit := ProgressionAudit{Chain: chain, Monotonic: true}

	// Monotonicity (SPR-9-4): review states are non-decreasing in
	// progression rank across the chain in root→leaf order (NOT-APPLICABLE
	// records participate in no state ordering), and issuance sequences are
	// non-decreasing (SCR-9-5 — sequences are consumed in strict order).
	prevOrder := -1
	prevSeq := ""
	for _, rec := range chain {
		if order := stateOrder(rec.LifecycleState); order >= 0 {
			if prevOrder >= 0 && order < prevOrder {
				audit.Monotonic = false
			}
			prevOrder = order
		}
		if rec.IssuanceSequence != "" && prevSeq != "" && rec.IssuanceSequence < prevSeq {
			audit.Monotonic = false
		}
		if rec.IssuanceSequence != "" {
			prevSeq = rec.IssuanceSequence
		}
	}

	// Stage observation (SPR-9-6): the first occurrence of each canonical
	// stage token in encounter order.
	for _, rec := range chain {
		stage := progressionStage(rec)
		if stage == "" {
			continue
		}
		seen := false
		for _, s := range audit.Stages {
			if s == stage {
				seen = true
				break
			}
		}
		if !seen {
			audit.Stages = append(audit.Stages, stage)
		}
	}
	audit.Complete = len(audit.Stages) == len(canonicalStages)
	for i, s := range canonicalStages {
		if audit.Stages[i] != s {
			audit.Complete = false
			break
		}
	}
	return audit, nil
}

// progressionStage maps a machinery record onto its canonical progression
// stage token ("" for records that participate in no canonical stage).
func progressionStage(rec gen.Lifecycle) string {
	switch rec.RecordKind {
	case KindStimulusRecord:
		return StageStimulusRecord
	case KindReviewInstance:
		return StageReviewInstance
	case KindReviewTransition:
		switch rec.LifecycleState {
		case StateEvaluated:
			return StageReviewTransitionEvaluated
		case StateClosed:
			return StageReviewTransitionClosed
		}
		return ""
	case KindRoutingResult:
		return StageRoutingResult
	default:
		return ""
	}
}
