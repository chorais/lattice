// Event carriage — the boundary across which resolved RS-7/RS-8 conditions
// enter a Understanding Event. The generation stages mint no record fields
// of their own: carriage flows exclusively through the ratified event
// constructors understandingevent.WithReasoningGoal and
// understandingevent.WithUnderstandingStrategy (register revision 18; no new
// contract classes; registergen/behaviourgen empty-diff). The constructors
// enforce the event's own boundaries — non-empty mappings, post-completion
// immutability — so a resolved condition can only ever ride the ratified
// carriage, never a side door.
package generation

import (
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// CarryGoal carries a resolved RS-7 reasoning goal into a Understanding
// Event through the ratified constructor.
func CarryGoal(e gen.UnderstandingEvent, goal *ResolvedReasoningGoal) (gen.UnderstandingEvent, error) {
	if goal == nil {
		return gen.UnderstandingEvent{}, store.ET1("carry-goal", "", "Reasoning Goal",
			"no resolved reasoning goal is carried — RS-7 must resolve a goal before it can enter a Understanding Event (DG-10; RAT-D-D1)")
	}
	return understandingevent.WithReasoningGoal(e, goal.Carriage())
}

// CarryStrategy carries a resolved RS-8 understanding strategy into a
// Understanding Event through the ratified constructor.
func CarryStrategy(e gen.UnderstandingEvent, strategy *ResolvedStrategy) (gen.UnderstandingEvent, error) {
	if strategy == nil {
		return gen.UnderstandingEvent{}, store.ET1("carry-strategy", "", "Understanding Strategy",
			"no resolved understanding strategy is carried — RS-8 must resolve a strategy before it can enter a Understanding Event (DG-10; RAT-D-D2)")
	}
	return understandingevent.WithUnderstandingStrategy(e, strategy.Carriage())
}
