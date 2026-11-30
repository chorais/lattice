package lifecycle

import (
	"cmp"
	"slices"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// Projection machinery (ECOS-F:9:3 D-3 §PRJ; AUTHORITY-ECOS-F:9:5 D-3): a
// projection is a declarative, deterministic read-only view over a certified
// source estate (PRJ-9-1..PRJ-9-6). The projection never writes back to the
// source estate, never interprets content and never decides anything
// (PRJ-9-2): its outputs are a recorded maintenance record (PRJ-9-4) and —
// where the observation threshold is met — an emitted Projection-Observation
// stimulus (ST-9-2; PRJ-9-5) for consumption through the stimulus machinery.

// DefPRJ91Definition is the typed projection failure code: the projection
// definition is malformed or outside the closed vocabularies (PRJ-9-1).
const DefPRJ91Definition = "DEF-PRJ-9-1-DEFINITION"

// ProjectionDefinition is a declarative projection definition (PRJ-9-1): a
// named read-only view over one source class of the closed typed target set,
// with an observation threshold that emits a Projection-Observation stimulus
// when the view's record count meets or exceeds it (PRJ-9-5; zero disables
// observation emission).
type ProjectionDefinition struct {
	Name                 string
	SourceClass          string
	ObservationThreshold int
}

// ProjectionResult is the outcome of a projection evaluation: the view
// payload, the appended maintenance record (PRJ-9-4) and the emitted
// Projection-Observation stimulus when the threshold is met.
type ProjectionResult struct {
	View        map[string]any
	Maintenance gen.Lifecycle
	Observation *Stimulus
}

// Project evaluates a projection definition against the certified estate
// (PRJ-9-2..PRJ-9-5):
//
//  1. definition validation (PRJ-9-1) — typed refusal, nothing persisted;
//  2. the read-only enumeration of the source estate — an empty source estate
//     is unanswerable and fails typed (the view would assert an absence it
//     cannot ground; PRJ-9-2);
//  3. the view assembly — deterministic {source-class, count, ordered ids};
//  4. the maintenance record (PRJ-9-4) through the certified pipeline;
//  5. the threshold observation (PRJ-9-5) — an emitted ST-9-2 stimulus
//     originating at the maintenance record.
//
// The projection never writes back to the source estate (PRJ-9-6).
func (p *Path) Project(def ProjectionDefinition, targetScope map[string]any, sequence string) (ProjectionResult, error) {
	// 1. Definition validation (PRJ-9-1).
	if def.Name == "" {
		return ProjectionResult{}, store.ET1("project", DefPRJ91Definition, "Name",
			"PRJ-9-1: the projection definition name is empty")
	}
	if !isSubjectTarget(def.SourceClass) {
		return ProjectionResult{}, store.ET1("project", DefPRJ91Definition, "Source Class",
			"PRJ-9-1: projection source class "+def.SourceClass+" is outside the closed typed target set")
	}
	if len(targetScope) == 0 {
		return ProjectionResult{}, store.ET1("project", DefPRJ91Definition, "Target Scope",
			"PRJ-9-1: the projection target scope is empty")
	}
	if sequence == "" {
		return ProjectionResult{}, store.ET1("project", DefPRJ91Definition, "Sequence",
			"PRJ-9-1: the projection issuance sequence is empty (SIF-9-4; SCR-9-5)")
	}

	// 2. Read-only enumeration of the source estate (PRJ-9-2). An empty
	// source estate is unanswerable — the view would assert an absence it
	// cannot ground — and fails typed with nothing persisted.
	refs, err := p.store.Enumerate(def.SourceClass)
	if err != nil {
		return ProjectionResult{}, err
	}
	if len(refs) == 0 {
		return ProjectionResult{}, store.ET1("project", ff9, "Source Class",
			"PRJ-9-2: projection over an empty source estate is unanswerable — "+def.SourceClass+" carries no certified records")
	}

	// 3. View assembly — deterministic and ordered (PRJ-9-3).
	slices.SortFunc(refs, func(a, b store.RecordRef) int { return cmp.Compare(a.ID, b.ID) })
	ids := make([]any, 0, len(refs))
	for _, r := range refs {
		ids = append(ids, r.ID)
	}
	view := map[string]any{
		"source-class": def.SourceClass,
		"count":        len(refs),
		"ids":          ids,
	}

	// 4. The maintenance record (PRJ-9-4) through the certified pipeline.
	maintenance, err := newRecord(recordSeed{
		kind:    KindProjectionMaintenance,
		state:   StateNotApplicable,
		subject: def.SourceClass + ":" + refs[0].ID,
		scope:   targetScope,
		payload: map[string]any{
			"projection": def.Name,
			"action":     "refresh",
			"view":       view,
		},
		handling: "projection-maintenance",
		key:      def.Name + "/refresh",
		sequence: sequence,
		routing: machineryRouting(machineryProjectionMaintain, "projection-refresh", map[string]any{
			"projection": def.Name,
			"count":      len(refs),
		}),
	})
	if err != nil {
		return ProjectionResult{}, err
	}
	if _, err := p.Admit(maintenance); err != nil {
		return ProjectionResult{}, err
	}

	// 5. Threshold observation (PRJ-9-5).
	result := ProjectionResult{View: view, Maintenance: maintenance}
	if def.ObservationThreshold > 0 && len(refs) >= def.ObservationThreshold {
		next, err := seqNext(sequence)
		if err != nil {
			return ProjectionResult{}, err
		}
		result.Observation = &Stimulus{
			Class:       ST2,
			Origin:      Reference{Class: ClassLifecycle, Identifier: maintenance.Id},
			TargetScope: targetScope,
			Sequence:    next,
		}
	}
	return result, nil
}
