package iceberg

// trigger_test.go — the archival trigger conflict and failure-mode test
// battery, IRT-21..IRT-32 (commission addendum A1). The trigger engine must
// demonstrate not only that valid trigger combinations succeed, but that
// invalid, contradictory and ambiguous combinations fail deterministically,
// explicitly and safely.
//
// The engine is pure: no wall clock, no randomness — same input, same result,
// variance NONE (IRT-2/IRT-31).

import (
	"reflect"
	"testing"

	"github.com/chorais/lattice/internal/store"
)

// trig constructs a trigger whose precedence metadata is consistent with its
// type (IRT-30 requires the metadata be present and exact).
func trig(typ TriggerType, id string, dirs ...Direction) Trigger {
	return Trigger{Type: typ, Instruction: Instruction{ID: id, Directions: dirs, Precedence: typ.precedence()}}
}

func wantResolution(t *testing.T, res Resolution, err error, what string) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: unexpected failure: %v", what, err)
	}
	if res.Winner == "" || res.Level == "" || res.Access == "" || res.Lifecycle == "" {
		t.Fatalf("%s: incomplete resolution: %+v", what, res)
	}
}

// --- IRT-21: trigger precedence dominance -----------------------------------------

func TestIRT21TriggerPrecedenceDominance(t *testing.T) {
	set := TriggerSet{
		trig(T1ManualPreservation, "t21-t1", DirPreserveForever),
		trig(T2GovernanceHold, "t21-t2", DirHold),
		trig(T3Retirement, "t21-t3", DirRetire),
		trig(T4Supersession, "t21-t4", DirSupersede),
		trig(T5Closure, "t21-t5", DirArchive),
		trig(T6PolicyRetention, "t21-t6", DirExpire),
	}
	first, err := ResolveTriggers(ClassRuntimeRecord, PolicyLevelActive, set)
	wantResolution(t, first, err, "IRT-21")
	if first.Winner != T1ManualPreservation {
		t.Fatalf("IRT-21: winner %s, want T1 (highest precedence wins)", first.Winner)
	}
	want := []TriggerType{T2GovernanceHold, T3Retirement, T4Supersession, T5Closure, T6PolicyRetention}
	if !reflect.DeepEqual(first.Overridden, want) {
		t.Fatalf("IRT-21: overridden %v, want %v (all recorded, none silently dropped)", first.Overridden, want)
	}
	again, err := ResolveTriggers(ClassRuntimeRecord, PolicyLevelActive, set)
	if err != nil || !reflect.DeepEqual(first, again) {
		t.Fatalf("IRT-21: resolution not deterministic: %+v vs %+v (%v)", first, again, err)
	}
}

// --- IRT-22: governance hold overrides retention -----------------------------------

func TestIRT22GovernanceHoldOverridesRetention(t *testing.T) {
	res, err := ResolveTriggers(ClassDerived, PolicyLevelActive, TriggerSet{
		trig(T2GovernanceHold, "t22-hold", DirHold),
		trig(T6PolicyRetention, "t22-expire", DirExpire),
	})
	wantResolution(t, res, err, "IRT-22")
	if res.Winner != T2GovernanceHold {
		t.Fatalf("IRT-22: winner %s, want T2", res.Winner)
	}
	if res.Level != PolicyLevelActive {
		t.Fatalf("IRT-22: level %s, want unchanged PL-1 — no archival downgrade under hold", res.Level)
	}
	if res.Access != AccessHeld {
		t.Fatalf("IRT-22: access %s, want HELD", res.Access)
	}
	if len(res.Suppressed) != 1 || res.Suppressed[0] != T6PolicyRetention {
		t.Fatalf("IRT-22: suppressed %v, want [T6] — recorded, not silently dropped", res.Suppressed)
	}
}

// --- IRT-23: closure cannot override hold ------------------------------------------

func TestIRT23ClosureCannotOverrideHold(t *testing.T) {
	res, err := ResolveTriggers(ClassEvidence, PolicyLevelActive, TriggerSet{
		trig(T2GovernanceHold, "t23-hold", DirHold),
		trig(T5Closure, "t23-close", DirArchive),
	})
	wantResolution(t, res, err, "IRT-23")
	if res.Winner != T2GovernanceHold {
		t.Fatalf("IRT-23: winner %s, want T2", res.Winner)
	}
	if res.Level != PolicyLevelActive {
		t.Fatalf("IRT-23: level %s, want PL-1 — the held artefact remains held, closure archive action suppressed", res.Level)
	}
	if len(res.Suppressed) != 1 || res.Suppressed[0] != T5Closure {
		t.Fatalf("IRT-23: suppressed %v, want [T5]", res.Suppressed)
	}
}

// --- IRT-24: retirement and hold composition ----------------------------------------

func TestIRT24RetirementAndHoldComposition(t *testing.T) {
	res, err := ResolveTriggers(ClassRuntimeRecord, PolicyLevelActive, TriggerSet{
		trig(T2GovernanceHold, "t24-hold", DirHold),
		trig(T3Retirement, "t24-retire", DirRetire),
	})
	wantResolution(t, res, err, "IRT-24")
	if res.Lifecycle != LifecycleRetired {
		t.Fatalf("IRT-24: lifecycle %s, want RETIRED", res.Lifecycle)
	}
	if res.Access != AccessHeld {
		t.Fatalf("IRT-24: access %s, want HELD — both preserved, no state collapse", res.Access)
	}
	if res.Level != PolicyLevelArchived {
		t.Fatalf("IRT-24: level %s, want PL-2 (structural archival floor)", res.Level)
	}
}

// --- IRT-25: supersession and hold composition ---------------------------------------

func TestIRT25SupersessionAndHoldComposition(t *testing.T) {
	res, err := ResolveTriggers(ClassRuntimeRecord, PolicyLevelActive, TriggerSet{
		trig(T2GovernanceHold, "t25-hold", DirHold),
		trig(T4Supersession, "t25-succ", DirSupersede),
	})
	wantResolution(t, res, err, "IRT-25")
	if res.Lifecycle != LifecycleSuperseded || res.Access != AccessHeld || res.Level != PolicyLevelArchived {
		t.Fatalf("IRT-25: single effective posture %s/%s/%s, want SUPERSEDED/HELD/PL-2",
			res.Lifecycle, res.Access, res.Level)
	}
}

// --- IRT-26: duplicate trigger determinism --------------------------------------------

func TestIRT26DuplicateTriggerDeterminism(t *testing.T) {
	set := TriggerSet{
		trig(T4Supersession, "t26-succ-a", DirSupersede),
		trig(T4Supersession, "t26-succ-b", DirSupersede),
		trig(T4Supersession, "t26-succ-c", DirSupersede),
	}
	res, err := ResolveTriggers(ClassRuntimeRecord, PolicyLevelActive, set)
	wantResolution(t, res, err, "IRT-26")
	if res.Lifecycle != LifecycleSuperseded || res.Level != PolicyLevelArchived {
		t.Fatalf("IRT-26: outcome %s/%s, want SUPERSEDED/PL-2 — single preservation outcome", res.Lifecycle, res.Level)
	}
	// Conflicting same-type directions fail closed (hold vs release — both
	// lawful directions for T2 individually, irreconcilable as duplicates).
	_, err = ResolveTriggers(ClassRuntimeRecord, PolicyLevelActive, TriggerSet{
		trig(T2GovernanceHold, "t26-hold", DirHold),
		trig(T2GovernanceHold, "t26-release", DirRelease),
	})
	if !store.IsET1(err) {
		t.Fatalf("IRT-26: conflicting duplicates: expected ET-1, got %v", err)
	}
}

// --- IRT-27: circular preservation instruction ------------------------------------------

func TestIRT27CircularPreservationInstruction(t *testing.T) {
	// Self-reference is refused.
	_, err := ResolveTriggers(ClassEvidence, PolicyLevelActive, TriggerSet{
		{Type: T5Closure, Instruction: Instruction{ID: "t27-self", Directions: []Direction{DirArchive}, DependsOn: []string{"t27-self"}, Precedence: 5}},
	})
	if !store.IsET1(err) {
		t.Fatalf("IRT-27 self-reference: expected ET-1, got %v", err)
	}
	// A recursive custody dependency is refused.
	_, err = ResolveTriggers(ClassEvidence, PolicyLevelActive, TriggerSet{
		{Type: T5Closure, Instruction: Instruction{ID: "t27-a", Directions: []Direction{DirArchive}, DependsOn: []string{"t27-b"}, Precedence: 5}},
		{Type: T5Closure, Instruction: Instruction{ID: "t27-b", Directions: []Direction{DirArchive}, DependsOn: []string{"t27-a"}, Precedence: 5}},
	})
	if !store.IsET1(err) {
		t.Fatalf("IRT-27 cycle: expected ET-1, got %v", err)
	}
}

// --- IRT-28: contradictory authority instruction -----------------------------------------

func TestIRT28ContradictoryAuthorityInstruction(t *testing.T) {
	_, err := ResolveTriggers(ClassAuthorityAct, PolicyLevelArchived, TriggerSet{
		trig(T1ManualPreservation, "t28-contradiction", DirPreserveForever, DirNotPreserved),
	})
	if !store.IsET1(err) {
		t.Fatalf("IRT-28 preserve-forever+not-preserved: expected ET-1, got %v", err)
	}
	_, err = ResolveTriggers(ClassEvidence, PolicyLevelActive, TriggerSet{
		trig(T2GovernanceHold, "t28-contradiction-2", DirHold, DirRelease),
	})
	if !store.IsET1(err) {
		t.Fatalf("IRT-28 hold+release: expected ET-1, got %v", err)
	}
}

// --- IRT-29: unknown trigger type ----------------------------------------------------------

func TestIRT29UnknownTriggerType(t *testing.T) {
	_, err := ResolveTriggers(ClassEvidence, PolicyLevelActive, TriggerSet{
		{Type: TriggerType("T7"), Instruction: Instruction{ID: "t29", Directions: []Direction{DirExpire}, Precedence: 7}},
	})
	if !store.IsET1(err) {
		t.Fatalf("IRT-29 unknown type: expected ET-1, got %v", err)
	}
	if _, perr := ParseTriggerType("T9"); !store.IsET1(perr) {
		t.Fatalf("IRT-29 parse: expected ET-1, got %v", perr)
	}
	// No fallback classification: the refusal names the authoritative set.
	if _, perr := ParseTriggerType(""); !store.IsET1(perr) {
		t.Fatalf("IRT-29 empty type: expected ET-1, got %v", perr)
	}
}

// --- IRT-30: missing precedence information --------------------------------------------------

func TestIRT30MissingPrecedenceInformation(t *testing.T) {
	// Zero precedence metadata is missing metadata.
	_, err := ResolveTriggers(ClassEvidence, PolicyLevelActive, TriggerSet{
		{Type: T6PolicyRetention, Instruction: Instruction{ID: "t30-zero", Directions: []Direction{DirExpire}}},
	})
	if !store.IsET1(err) {
		t.Fatalf("IRT-30 zero precedence: expected ET-1, got %v", err)
	}
	// Inconsistent precedence metadata fails closed.
	_, err = ResolveTriggers(ClassEvidence, PolicyLevelActive, TriggerSet{
		{Type: T6PolicyRetention, Instruction: Instruction{ID: "t30-wrong", Directions: []Direction{DirExpire}, Precedence: 1}},
	})
	if !store.IsET1(err) {
		t.Fatalf("IRT-30 wrong precedence: expected ET-1, got %v", err)
	}
	// Empty direction set fails closed.
	_, err = ResolveTriggers(ClassEvidence, PolicyLevelActive, TriggerSet{
		{Type: T6PolicyRetention, Instruction: Instruction{ID: "t30-nodirs", Precedence: 6}},
	})
	if !store.IsET1(err) {
		t.Fatalf("IRT-30 empty directions: expected ET-1, got %v", err)
	}
}

// --- IRT-31: trigger replay consistency -------------------------------------------------------

func TestIRT31TriggerReplayConsistency(t *testing.T) {
	set := TriggerSet{
		trig(T2GovernanceHold, "t31-hold", DirHold),
		trig(T4Supersession, "t31-succ", DirSupersede),
		trig(T6PolicyRetention, "t31-expire", DirExpire),
	}
	first, err := ResolveTriggers(ClassRuntimeRecord, PolicyLevelActive, set)
	if err != nil {
		t.Fatalf("IRT-31 first: %v", err)
	}
	for i := 0; i < 5; i++ {
		again, err := ResolveTriggers(ClassRuntimeRecord, PolicyLevelActive, set)
		if err != nil {
			t.Fatalf("IRT-31 repeat %d: %v", i, err)
		}
		if !reflect.DeepEqual(first, again) {
			t.Fatalf("IRT-31: archival decision replay diverged at iteration %d: %+v vs %+v", i, first, again)
		}
	}
}

// --- IRT-32: preservation catalogue consistency -------------------------------------------------

func TestIRT32CatalogueCapturesTriggerResolutionLineage(t *testing.T) {
	svc, _ := newIceberg(t)
	e, err := svc.Admit("t32-derived", KindDerived, []byte("derived artefact material"))
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	set := TriggerSet{
		trig(T2GovernanceHold, "t32-hold", DirHold),
		trig(T6PolicyRetention, "t32-expire", DirExpire),
	}
	rec, err := svc.ApplyTriggers(e.ID, set)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	// All trigger inputs recorded, winner recorded, resulting state recorded,
	// transition history preserved — no information loss.
	if len(rec.TriggerInputs) != 2 {
		t.Fatalf("IRT-32: recorded inputs %+v, want both T2 and T6", rec.TriggerInputs)
	}
	if rec.TriggerInputs[0].Type != T2GovernanceHold || rec.TriggerInputs[1].Type != T6PolicyRetention {
		t.Fatalf("IRT-32: input types %s/%s", rec.TriggerInputs[0].Type, rec.TriggerInputs[1].Type)
	}
	for _, in := range rec.TriggerInputs {
		if len(in.Directions) == 0 || in.Precedence == 0 || in.InstructionID == "" {
			t.Fatalf("IRT-32: incomplete input record: %+v", in)
		}
	}
	if rec.Winner != T2GovernanceHold || rec.Outcome != OutcomeApplied {
		t.Fatalf("IRT-32: winner/outcome %s/%s, want T2/APPLIED", rec.Winner, rec.Outcome)
	}
	if rec.From != PolicyLevelActive || rec.To != PolicyLevelActive {
		t.Fatalf("IRT-32: level history %s → %s, want PL-1 → PL-1 (hold does not downgrade)", rec.From, rec.To)
	}
	if rec.AccessAfter != AccessHeld {
		t.Fatalf("IRT-32: access after %s, want HELD", rec.AccessAfter)
	}
	// The stored entry reproduces the record exactly.
	got, ok := svc.Catalogue().Lookup(e.ID)
	if !ok || len(got.Transitions) != 1 {
		t.Fatalf("IRT-32: transition history not preserved in the catalogue")
	}
	if !reflect.DeepEqual(got.Transitions[0], rec) {
		t.Fatal("IRT-32: recorded transition diverges from the applied record")
	}
	// A second, refused transition extends the history without loss
	// (conflicting duplicate T2 instructions: hold vs release).
	_, err = svc.ApplyTriggers(e.ID, TriggerSet{
		trig(T2GovernanceHold, "t32-hold-2", DirHold),
		trig(T2GovernanceHold, "t32-release-2", DirRelease),
	})
	if !store.IsET1(err) {
		t.Fatalf("IRT-32 conflicting closure: expected ET-1, got %v", err)
	}
	got, _ = svc.Catalogue().Lookup(e.ID)
	if len(got.Transitions) != 2 || got.Transitions[1].Outcome != OutcomeInvalid {
		t.Fatalf("IRT-32: refusal not recorded with lineage: %+v", got.Transitions)
	}
	if _, err := svc.RebuildCustody(); err != nil {
		t.Fatalf("IRT-32: catalogue integrity after refusal: %v", err)
	}
}
