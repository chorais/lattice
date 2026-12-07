package behaviour

import (
	"fmt"

	"github.com/chorais/lattice/internal/stimulus/family"
	"github.com/chorais/lattice/internal/store"
)

// RetentionPolicy is the deployment-declared retention behaviour of a
// WS-E-2 runtime (WS-E-2-D5; RETENTION-DISPOSITION-01 §8). The provider
// split is binding:
//
//	Doctrine (family package) owns replay guarantees and their floors.
//	Deployment (this policy) owns retention behaviour.
//	Providers (DispatchLedger) own storage mechanisms.
//
// ByFamily declares, per family ID, the retention class through which the
// deployment intends the family's replay guarantee to be honoured. A family
// left undeclared uses its own doctrine declaration. Deployment may exceed a
// family's replay guarantee and may never undershoot it (RL-2 Replay
// Guarantee Floor Constraint, RETENTION-DISPOSITION-01 §6): an undershoot is
// refused as a Conformance Failure — never a deployment choice (AC-E2-5,
// AC-E2-9).
//
// Retention is independent of outcome class and of outcome classification
// ("Retention determines retention", RETENTION-DISPOSITION-01 §4): the
// policy declares retention behaviour only and never reclassifies outcomes.
type RetentionPolicy struct {
	ByFamily map[string]family.RetentionClass
}

// DefaultRetentionPolicy returns the deployment policy that defers every
// family to its own doctrine declaration — the default posture of a WS-E-2
// runtime (each family's declaration satisfies its replay floor by
// construction, RAT-E1-G3/G4).
func DefaultRetentionPolicy() RetentionPolicy {
	return RetentionPolicy{}
}

// Effective resolves the replay-bearing retention class of a family under
// this policy: the deployment declaration when present, otherwise the
// family's doctrine declaration.
func (p RetentionPolicy) Effective(fam family.Family) family.RetentionClass {
	if class, ok := p.ByFamily[fam.ID]; ok {
		return class
	}
	return fam.EffectiveReplayRetention()
}

// Validate enforces the RL-2 floor for every registered family: the
// effective retention class (policy or doctrine) must be capable of the
// family's replay guarantee under the family's satisfaction mechanism. Any
// undershoot is a typed ET-1 refusal naming RL-2.
func (p RetentionPolicy) Validate(reg *family.Registry) error {
	for _, fam := range reg.Families() {
		retention := p.Effective(fam)
		if err := family.CheckFloor(fam.Replay, retention, fam.Satisfaction); err != nil {
			return store.ET1("behaviour-policy", "RL-2", "RetentionPolicy",
				fmt.Sprintf("family %s: %s", fam.ID, err.Error()))
		}
	}
	return nil
}
