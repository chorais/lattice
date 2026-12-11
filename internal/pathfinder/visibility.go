package pathfinder

import (
	"fmt"

	"github.com/chorais/lattice/internal/behaviour"
	"github.com/chorais/lattice/internal/semantic"
	"github.com/chorais/lattice/internal/store"
)

// VisibilitySession is one Pathfinder visibility posture: the B-7
// evaluation-at-access instrument (VIS-EVAL-AT-ACCESS, ADR-0133 Det.7)
// executed exactly as the DM-1 chain executes it — one shared semantic
// corpus view over every document consulted in the session, one behaviour
// runtime, one ACCESS evaluation per record at access, denials counted
// content-free (ADR-0126: counted, never content-identified).
//
// Pathfinder never constructs visibility semantics of its own: the runtime
// and corpus are the accepted runtime instruments; the session only
// sequences their use over a bounded set of records.
type VisibilitySession struct {
	runtime   *behaviour.Runtime
	view      *semantic.CorpusView
	denied    []string // denied record references, in evaluation order
	uncharted []string // uncharted record references, in evaluation order
}

// Access postures of record. The runtime's declared posture is composed,
// never substituted: held and denied are the chartered ACCESS surface's
// verdicts; uncharted is the runtime declaring that no ACCESS surface is
// chartered for the record's class at all (behaviour gate, action surface),
// so the record lies outside the visibility instrument's charter.
const (
	postureHeld      = "held"
	postureDenied    = "denied"
	postureUncharted = "uncharted"
)

// NewVisibilitySession constructs a visibility session over the accepted
// runtime instruments. Construction is fail-closed: the semantic corpus and
// behaviour runtime are constructed exactly as the resolution engine
// constructs them.
func NewVisibilitySession() (*VisibilitySession, error) {
	engine, err := semantic.New()
	if err != nil {
		return nil, fmt.Errorf("pathfinder: semantic engine construction: %w", err)
	}
	runtime, err := behaviour.New(engine)
	if err != nil {
		return nil, fmt.Errorf("pathfinder: behaviour runtime construction: %w", err)
	}
	return &VisibilitySession{
		runtime: runtime,
		view:    semantic.NewCorpusView(engine.Corpus()),
	}, nil
}

// Observe adds a document to the shared corpus view. Every document a
// session may consult is observed before evaluation — the corpus view is
// shared across the session exactly as the chain shares it across its
// stages.
func (v *VisibilitySession) Observe(doc []byte) error {
	if err := v.view.AddDocument(doc); err != nil {
		return fmt.Errorf("pathfinder: corpus view build: %w", err)
	}
	return nil
}

// EvaluatePosture performs the B-7 ACCESS evaluation of one record at access
// and classifies the runtime's declared posture:
//
//   - held: the chartered ACCESS surface held for the record;
//   - denied: a chartered ACCESS surface refused — fail closed, counted
//     content-free (ADR-0126: the reference is an address; the record content
//     is never identified or reproduced);
//   - uncharted: the behaviour runtime refuses the evaluation at the action
//     gate — no ACCESS surface is chartered for the record's class, so the
//     record is outside the visibility instrument's charter (a closed
//     behaviour set, ECOS-F:5:0 D-1). The posture is never silently promoted
//     to held nor silently demoted to denied: the caller discloses uncharted
//     consumption and the record is governed by its own instruments
//     (relationships: B-3 acceptance/lifecycle/vocabulary; discovery
//     records: chain attribution).
func (v *VisibilitySession) EvaluatePosture(ref store.RecordRef, doc []byte) (string, error) {
	eval, err := v.runtime.Evaluate(doc, v.view, behaviour.Action{Kind: "ACCESS"})
	if err != nil {
		return "", fmt.Errorf("pathfinder: visibility evaluation for %s: %w", ref.String(), err)
	}
	if eval.Held() {
		return postureHeld, nil
	}
	for _, o := range eval.Outcomes {
		if o.Rule == "BEHAVIOUR-GATE-ACTION" && o.Surface == "behaviour-gate/action" {
			v.uncharted = append(v.uncharted, ref.String())
			return postureUncharted, nil
		}
	}
	v.denied = append(v.denied, ref.String())
	return postureDenied, nil
}

// Evaluate performs the B-7 ACCESS evaluation of one record at access. The
// boolean result reports whether the record is consumed by the session: held
// and uncharted records are consumed (uncharted under their own governance
// instruments, disclosed by the caller); denied records are not.
func (v *VisibilitySession) Evaluate(ref store.RecordRef, doc []byte) (bool, error) {
	posture, err := v.EvaluatePosture(ref, doc)
	if err != nil {
		return false, err
	}
	return posture != postureDenied, nil
}

// Denied reports the content-free denial count of the session.
func (v *VisibilitySession) Denied() int { return len(v.denied) }

// DeniedRefs reports the denied record references in evaluation order —
// addresses only, never content (ADR-0126).
func (v *VisibilitySession) DeniedRefs() []string {
	out := make([]string, len(v.denied))
	copy(out, v.denied)
	return out
}

// Uncharted reports the content-free uncharted count of the session: records
// whose class carries no chartered ACCESS surface.
func (v *VisibilitySession) Uncharted() int { return len(v.uncharted) }

// UnchartedRefs reports the uncharted record references in evaluation order —
// addresses only, never content (ADR-0126).
func (v *VisibilitySession) UnchartedRefs() []string {
	out := make([]string, len(v.uncharted))
	copy(out, v.uncharted)
	return out
}
