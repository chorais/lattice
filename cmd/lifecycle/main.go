// Command lifecycle is the ECOS-F:9:5 Lifecycle Machinery and Integration
// realisation demonstration CLI (AUTHORITY-ECOS-F-9-5-COMMISSION-01 D-8).
// It runs the governed lifecycle over the certified estate — trigger,
// schedule, stimulus consumption, review, projection, progression audit,
// replay — and produces the reproducible behavioural evidence package
// (EV-9-B-4, EV-9-B-5, EV-9-X-1..X-3, EV-9-C-2, EV-9-C-3; the ratified F:9
// lifecycle evidence corpus).
//
//	go run ./cmd/lifecycle                          # demonstration over a temp provider root
//	go run ./cmd/lifecycle -root /tmp/lifecycle     # demonstration over a named provider root
//	go run ./cmd/lifecycle -evidence-out evidence   # ... and write the evidence package YAML
//
// Every artefact identity is deterministic, so the demonstration transcript
// and the evidence package are reproducible run over run. The demonstration
// persists lifecycle records through the certified admission pipeline only;
// it persists no trust state, never invokes a governance act and never
// self-authorises — every routing payload routes to the certified governance
// path as descriptive data (SR-1; REQ-9-05 zero grant paths; SCR-9-6).
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/lifecycle"
	"github.com/chorais/lattice/internal/reeval"
	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/understanding"
)

// reevalClassReeval mirrors the register class of the certified RE-EVALUATE
// estate (the reeval family's class constant is family-internal).
const reevalClassReeval = "ECOS-REEVAL"

func main() {
	root := flag.String("root", "", "filesystem provider root (a temporary root is used when empty)")
	evidenceOut := flag.String("evidence-out", "", "write the reproducible behavioural evidence package (EV-9-B-4, EV-9-B-5, EV-9-X-1..X-3, EV-9-C-2, EV-9-C-3) as YAML to this directory")
	flag.Parse()

	if err := run(*root, *evidenceOut); err != nil {
		fmt.Fprintln(os.Stderr, "LIFECYCLE: FAIL")
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	fmt.Println("LIFECYCLE: PASS")
}

func run(root, evidenceOut string) error {
	// Certified substrate: the fs provider and the Registry Seam revision,
	// consumed unchanged (AC-9-5-18; the Registry Architecture is never
	// altered). The default root is a fresh temporary directory per
	// invocation: admission is fail closed on duplicates (ET-1), so a reused
	// root would refuse the demonstration's deterministic identity.
	if root == "" {
		tmp, err := os.MkdirTemp("", "lifecycle-demo-")
		if err != nil {
			return fmt.Errorf("provision demonstration root: %w", err)
		}
		defer os.RemoveAll(tmp)
		root = tmp
	}
	provider, err := fs.Open(root)
	if err != nil {
		return fmt.Errorf("open provider: %w", err)
	}
	engine, err := reeval.NewEngine(provider, registryseam.RegisterRevision)
	if err != nil {
		return fmt.Errorf("construct engine: %w", err)
	}
	upath, err := understanding.New(provider, registryseam.RegisterRevision)
	if err != nil {
		return fmt.Errorf("construct understanding path: %w", err)
	}
	lpath, err := lifecycle.New(provider, registryseam.RegisterRevision)
	if err != nil {
		return fmt.Errorf("construct lifecycle path: %w", err)
	}
	review := lifecycle.NewReview(lpath, engine)

	// Seed — accepted Understanding Artefacts through the certified admission
	// pipeline: a prior artefact, its successor (the E1 successor-detection
	// surface) and an independent artefact with no successor lineage.
	prior := seedUnderstanding(testULID(10), nil)
	successor := seedUnderstanding(testULID(20),
		[]gen.RecordReference{{TargetClass: reeval.ClassUnderstandingRef, Identifier: prior.Id}})
	independent := seedUnderstanding(testULID(30), nil)
	for _, a := range []gen.Understanding{prior, successor, independent} {
		if _, err := upath.Admit(a); err != nil {
			return fmt.Errorf("seed understanding %s: %w", a.Id, err)
		}
	}
	fmt.Printf("SEED:     %s admitted (prior)\n", prior.Id)
	fmt.Printf("SEED:     %s admitted (successor of %s)\n", successor.Id, prior.Id)
	fmt.Printf("SEED:     %s admitted (independent)\n", independent.Id)

	// Trust-refuse — Layer-B evaluation at the use point denies the engine
	// request directly (a bare engine evaluation, not a review: the refusal
	// must persist nothing at all — INV-9-L8 at engine grade).
	reevalBefore := count(provider, reevalClassReeval)
	lifecycleBefore := count(provider, lifecycle.ClassLifecycle)
	refusals := 0
	_, err = engine.Evaluate(reeval.Request{
		Trigger: reeval.Reference{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id},
		Inputs:  []reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id}},
		Scope:   demonstrationScope(),
	}, refusedInputs())
	if err == nil || store.ViolationRule(err) != understanding.FF10 {
		return fmt.Errorf("trust-refused evaluation = %v, want the FF-10 typed refusal", err)
	}
	refusals++
	reevalAfter := count(provider, reevalClassReeval)
	lifecycleAfter := count(provider, lifecycle.ClassLifecycle)
	if reevalAfter != reevalBefore || lifecycleAfter != lifecycleBefore {
		return fmt.Errorf("trust refusal persisted records (reeval %d->%d, lifecycle %d->%d)",
			reevalBefore, reevalAfter, lifecycleBefore, lifecycleAfter)
	}
	fmt.Println("REFUSE:   trust denial at the use point; FF-10 typed refusal; nothing persisted")

	// Trigger — a declarative trigger binding is registered (TRG-9-1): the
	// registry is certified state; the binding fires stimuli and records only
	// (TRG-9-2 — the machinery never invokes the engine).
	condition := lifecycle.ScheduleCondition{
		Name:    "prior-artefact-superseded",
		Kind:    lifecycle.ScheduleKindSuperseded,
		Subject: lifecycle.Reference{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id},
	}
	trigger, err := lpath.RegisterTrigger(lifecycle.TriggerBinding{
		Condition:     condition,
		StimulusClass: lifecycle.ST1,
		TargetScope:   scheduleScope(),
	}, "0001")
	if err != nil {
		return fmt.Errorf("register trigger: %w", err)
	}
	fmt.Printf("TRIGGER:  %s registered (%s)\n", trigger.Id, trigger.RecordKind)

	// Schedule — the condition is evaluated against the certified estate
	// (SCH-9-1): the prior artefact is superseded by its successor, so the
	// condition fires and emits a Schedule-Due stimulus (ST-9-1).
	//
	// Absent evaluation (SCH-9-2 deadline posture) is demonstrated in the
	// certified test corpus (T-DARK-2); this demonstration exercises the
	// fired path.
	cond := condition
	cond.Subject.Identifier = prior.Id
	ev, err := lpath.EvaluateSchedule(cond, scheduleScope(), "0002")
	if err != nil {
		return fmt.Errorf("evaluate schedule: %w", err)
	}
	if !ev.Fired || ev.Stimulus == nil {
		return fmt.Errorf("schedule evaluation fired=%v stimulus=%v, want a fired ST-9-1 stimulus",
			ev.Fired, ev.Stimulus)
	}
	fmt.Printf("SCHEDULE: fired; history %s; stimulus %s emitted\n", ev.History.Id, ev.Stimulus.Class)

	// Consume — the stimulus is consumed through the closed SCR-9-2 output
	// space. With pinned inputs, consumption is request-and-record: the
	// machinery declares the re-evaluation request and returns it — it never
	// invokes the engine itself (TRG-9-2; RVW-9-2).
	consumed, err := lpath.Consume(*ev.Stimulus,
		[]reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id}})
	if err != nil {
		return fmt.Errorf("consume stimulus: %w", err)
	}
	if consumed.Outcome != lifecycle.OutcomeRequestAndRecord || consumed.Request == nil {
		return fmt.Errorf("consume outcome %q request=%v, want request-and-record with a declared request",
			consumed.Outcome, consumed.Request)
	}
	fmt.Printf("CONSUME:  %s record %s; outcome %s; request declares %d pinned input(s)\n",
		consumed.Record.RecordKind, consumed.Record.Id, consumed.Outcome, len(consumed.Request.Inputs))

	// Re-present the same stimulus — duplicate handling (SCR-9-4): the
	// re-presentation resolves through a duplicate-handling record, never
	// through re-execution.
	dup, err := lpath.Consume(*ev.Stimulus,
		[]reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id}})
	if err != nil {
		return fmt.Errorf("re-present stimulus: %w", err)
	}
	if !dup.Duplicate || dup.Outcome != lifecycle.OutcomeDuplicateHandling {
		return fmt.Errorf("re-presented stimulus outcome %q duplicate=%v, want duplicate-handling",
			dup.Outcome, dup.Duplicate)
	}
	fmt.Printf("CONSUME:  re-presentation resolved through duplicate handling (record %s)\n", dup.Record.Id)

	// Typed failure — a stimulus whose scope carries trust vocabulary (SA-9-3)
	// resolves through a typed-failure record carrying the failure code; the
	// offending scope itself is never persisted (SCR-9-3).
	typed, err := lpath.Consume(lifecycle.Stimulus{
		Class:  lifecycle.ST5,
		Origin: lifecycle.Reference{Class: reeval.ClassGovernanceRecordsRef, Identifier: testULID(300)},
		TargetScope: map[string]any{
			"trust verdict": "grant",
		},
		Sequence: "0004",
	}, nil)
	if err != nil {
		return fmt.Errorf("consume trust-vocabulary stimulus: %w", err)
	}
	if typed.Outcome != lifecycle.OutcomeTypedFailure {
		return fmt.Errorf("trust-vocabulary stimulus outcome %q, want typed-failure", typed.Outcome)
	}
	refusals++
	failureCodes := []string{lifecycle.DefSA93Trust}
	fmt.Printf("TYPED:    stimulus refused; %s typed-failure record %s; offending scope never persisted\n",
		lifecycle.DefSA93Trust, typed.Record.Id)

	// Review — the governed examination surface (RVW-9-1): instance →
	// inputs-assembled → evaluated → routing-result → routed → closed. The
	// review routes the engine outcome to the certified governance path as
	// data and never grants, determines or enacts reconsideration (SR-1).
	rr, err := review.Open(
		lifecycle.Reference{Class: reeval.ClassUnderstandingRef, Identifier: independent.Id},
		reviewScope("determination-review-surface"),
		[]reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: independent.Id}},
		lifecycle.Reference{Class: lifecycle.ClassLifecycle, Identifier: consumed.Record.Id},
		"0005",
		trustInputs(),
	)
	if err != nil {
		return fmt.Errorf("open review: %w", err)
	}
	if rr.Outcome == nil {
		return fmt.Errorf("review returned no engine outcome")
	}
	if !rr.Closed {
		return fmt.Errorf("review closed=%v, want a closed review chain", rr.Closed)
	}
	closed := rr.Transitions[len(rr.Transitions)-1]
	fmt.Printf("REVIEW:   instance %s; outcome %s; routing record %s; closed transition %s (closure %s)\n",
		rr.Instance.Id, rr.Outcome.Class, rr.Routing.Id, closed.Id,
		closed.LifecyclePayload["closure"])

	// Project — a projection definition is constructed over the certified
	// estate (PRJ-9-1..PRJ-9-6): the view is maintenance-only data, a
	// maintenance record is appended, and the observation threshold emits a
	// Projection-Observation stimulus (ST-9-2) — never a determination.
	proj, err := lpath.Project(lifecycle.ProjectionDefinition{
		Name:                 "understanding-observation",
		SourceClass:          reeval.ClassUnderstandingRef,
		ObservationThreshold: 1,
	}, scheduleScope(), "0006")
	if err != nil {
		return fmt.Errorf("project: %w", err)
	}
	if proj.Maintenance.Id == "" || proj.Observation == nil {
		return fmt.Errorf("projection maintenance=%v observation=%v, want a maintenance record and an ST-9-2 observation",
			proj.Maintenance.Id, proj.Observation)
	}
	fmt.Printf("PROJECT:  view %d source record(s); maintenance %s; observation stimulus %s\n",
		proj.View["count"], proj.Maintenance.Id, proj.Observation.Class)

	// Progression audit — the appended chain is audited backwards from the
	// closed transition (SPR-9-5): every canonical lifecycle stage is present
	// exactly once, states and sequences are monotonic non-decreasing
	// (M7-8: governed and auditable lifecycle progression).
	audit, err := lpath.AuditProgression(closed.Id)
	if err != nil {
		return fmt.Errorf("audit progression: %w", err)
	}
	if !audit.Complete || !audit.Monotonic {
		return fmt.Errorf("progression audit complete=%v monotonic=%v, want a complete, monotonic chain",
			audit.Complete, audit.Monotonic)
	}
	fmt.Printf("AUDIT:    chain %d record(s); stages %v; complete=%v monotonic=%v\n",
		len(audit.Chain), audit.Stages, audit.Complete, audit.Monotonic)

	// Replay — deterministic re-execution over the pinned inputs (REQ-9-08;
	// P-1..P-4; trust re-evaluated at the replay use point).
	report, err := engine.Replay(rr.Outcome.Record, trustInputs())
	if err != nil {
		return fmt.Errorf("replay: %w", err)
	}
	fmt.Printf("REPLAY:   %s phases complete; carried=%s… recomputed=%s… match=%v\n",
		report.Identity.String(), report.CarriedDigest[:16], report.RecomputedDigest[:16], report.DigestMatch)

	// Evidence — the reproducible behavioural evidence corpus (EV-9-B-4,
	// EV-9-B-5, EV-9-X-1..X-3, EV-9-C-2, EV-9-C-3). The trust-separation
	// evidence measures the refusal ledger: the admission ledger was empty
	// before and after the engine trust refusal (the successful machinery
	// activity follows it).
	records, err := lpath.Enumerate()
	if err != nil {
		return fmt.Errorf("enumerate lifecycle estate: %w", err)
	}
	pkg := lifecycle.EvidencePackage{}
	add := func(item lifecycle.EvidenceItem, err error) error {
		if err != nil {
			return err
		}
		pkg.Add(item)
		return nil
	}
	if err := add(lifecycle.LifecycleProgressionEvidenceEV9B4(audit.Chain, audit)); err != nil {
		return fmt.Errorf("assemble evidence: %w", err)
	}
	if err := add(lifecycle.UnderstandingIntegrationEvidenceEV9B5(
		[]reeval.Request{*consumed.Request, rr.Request})); err != nil {
		return fmt.Errorf("assemble evidence: %w", err)
	}
	if err := add(lifecycle.BoundaryPreservationEvidenceEV9X1(refusals, failureCodes)); err != nil {
		return fmt.Errorf("assemble evidence: %w", err)
	}
	if err := add(lifecycle.ZeroGrantMachineryEvidenceEV9X2(records)); err != nil {
		return fmt.Errorf("assemble evidence: %w", err)
	}
	if err := add(lifecycle.MonotonicProgressionEvidenceEV9X3(audit)); err != nil {
		return fmt.Errorf("assemble evidence: %w", err)
	}
	if err := add(lifecycle.MachineryTrustSeparationEvidenceEV9C2(
		refusals, reevalBefore, reevalAfter, lifecycleBefore, lifecycleAfter)); err != nil {
		return fmt.Errorf("assemble evidence: %w", err)
	}
	if err := add(lifecycle.AuditChainEvidenceEV9C3(closed.Id, audit)); err != nil {
		return fmt.Errorf("assemble evidence: %w", err)
	}
	data, err := pkg.Render()
	if err != nil {
		return fmt.Errorf("render evidence: %w", err)
	}
	if evidenceOut != "" {
		target := filepath.Join(evidenceOut, "evidence-package.yaml")
		if err := os.MkdirAll(evidenceOut, 0o755); err != nil {
			return fmt.Errorf("evidence directory: %w", err)
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return fmt.Errorf("write evidence: %w", err)
		}
		fmt.Printf("EVIDENCE: written to %s\n", target)
	}
	fmt.Printf("EVIDENCE: %d items (EV-9-B-4, EV-9-B-5, EV-9-X-1..X-3, EV-9-C-2, EV-9-C-3)\n", len(pkg.Items))
	return nil
}

// count enumerates the certified estate of a register class.
func count(provider store.Store, class string) int {
	refs, err := provider.Enumerate(class)
	if err != nil {
		return 0
	}
	return len(refs)
}

// ulidBase/ulidAlphabet/testULID mirror the certified test posture:
// deterministic canonical ULIDs for demonstration identities.
const ulidBase = "01ARZ3NDEKTSV4RRFFQ69G5F"

const ulidAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

func testULID(n int) string {
	return ulidBase + string(ulidAlphabet[(n/32)%32]) + string(ulidAlphabet[n%32])
}

// seedUnderstanding builds a valid Understanding Artefact candidate (V-1..V-9
// satisfied once the digest is computed), optionally carrying Supersedes
// lineage (the E1 successor-detection surface).
func seedUnderstanding(id string, supersedes []gen.RecordReference) gen.Understanding {
	a := gen.Understanding{
		Id:        id,
		Namespace: understanding.NamespaceUnderstanding,
		Name:      "ecos-demonstration",
		Version:   "1.0.0",
		UnderstandingResults: []map[string]any{
			{"result": "descriptive observation", "detail": "ECOS-F:9:5 lifecycle demonstration content"},
		},
		UnderstandingCandidates: []map[string]any{
			{"candidate": "descriptive candidate content"},
		},
		UnderstandingSignals: []map[string]any{
			{"signal": "descriptive signal content"},
		},
		Authority: "Programme Authority (ECOS charter lineage)",
		Provenance: map[string]any{
			"producing-event":   "lifecycle-seed-" + strings.ToLower(id[len(id)-4:]),
			"domain":            "ECOS",
			"authority-posture": "direct authority under the Programme Authority charter lineage",
		},
		DerivedFrom: []gen.RecordReference{
			{TargetClass: understanding.ClassUnderstanding, Identifier: id + "-derived"},
		},
		SourceKnowledge: []gen.RecordReference{
			{TargetClass: reeval.ClassAssertionRef, Identifier: id + "-source"},
		},
		ReplayPins: map[string]any{
			"knowledge-state":  "register-baseline-14",
			"perspective":      "programme-authority",
			"lens-chain":       []any{"governance-lens", "certification-lens"},
			"reasoning-goal":   "realise lifecycle machinery and integration",
			"strategy":         "specification-consumption",
			"provider":         "demonstration-provider",
			"provider-version": "1.0.0",
			"model-version":    "1.0.0",
			"context":          "ECOS-F:9:5 lifecycle demonstration",
		},
		CanonicalInputDigests: map[string]any{
			"knowledge-state": "sha256:register-baseline-14-demonstration",
		},
	}
	if supersedes != nil {
		a.Supersedes = supersedes
	}
	digest, err := understanding.ComputeDigest(a)
	if err != nil {
		panic(err) // the candidate is well-formed by construction
	}
	a.CanonicalProductionDigest = digest
	return a
}

// demonstrationScope returns a marker-clean requested scope.
func demonstrationScope() map[string]any {
	return map[string]any{
		"surface": "determinations",
		"frame":   "re-evaluation demonstration",
	}
}

// reviewScope returns a marker-clean requested scope carrying a review-due
// element (the E2 surface).
func reviewScope(review string) map[string]any {
	s := demonstrationScope()
	s["review"] = review
	return s
}

// scheduleScope returns a marker-clean lifecycle scheduling target scope
// (LC-4 machinery; the reeval engine scope scans must remain clean).
func scheduleScope() map[string]any {
	return map[string]any{
		"surface": "determinations",
		"frame":   "lifecycle scheduling demonstration",
	}
}

// trustInputs returns complete, denial-free D-3 evaluation inputs belonging
// to the demonstration's own use point.
func trustInputs() understanding.EvaluationInputs {
	return understanding.EvaluationInputs{
		CurrentContext: map[string]any{"frame": "use"},
		Policy:         map[string]any{"posture": "local-sovereign"},
		Access:         map[string]any{"scope": "demonstration"},
		Compatibility:  map[string]any{"surface": "path"},
		AuthorityTrust: map[string]any{"basis": "use-time evaluation"},
	}
}

// refusedInputs returns D-3 evaluation inputs carrying a denial condition
// (the realised denial vocabulary of the certified trust estate).
func refusedInputs() understanding.EvaluationInputs {
	in := trustInputs()
	in.Policy = map[string]any{"decision": "refused"}
	return in
}
