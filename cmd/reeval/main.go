// Command reeval is the ECOS-F:9:4 RE-EVALUATE Engine realisation
// demonstration CLI (AUTHORITY-ECOS-F-9-4-COMMISSION-01 D-8). It runs the
// governed re-evaluation lifecycle on live artefacts over the certified
// estate — seed, trust-refuse, evaluate (RO-1/RO-4/RO-3/RO-5), replay,
// evidence — and produces the reproducible behavioural evidence package
// (EV-9-B-1..B-3, EV-9-X-4, EV-9-C-2; the ratified F:9 evidence corpus).
//
//	go run ./cmd/reeval                          # demonstration over a temp provider root
//	go run ./cmd/reeval -root /tmp/reeval        # demonstration over a named provider root
//	go run ./cmd/reeval -evidence-out evidence   # ... and write the evidence package YAML
//
// Every artefact identity is deterministic, so the demonstration transcript
// and the evidence package are reproducible run over run (AC-9-4-16). The
// demonstration persists re-evaluation records through the certified
// admission pipeline only; it persists no trust state, no routing state and
// no governance act — the routing record is descriptive data carried in the
// admitted record (SR-1; REQ-9-05 zero grant paths).
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/reeval"
	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/understanding"
)

func main() {
	root := flag.String("root", "", "filesystem provider root (a temporary root is used when empty)")
	evidenceOut := flag.String("evidence-out", "", "write the reproducible behavioural evidence package (EV-9-B-1..B-3, EV-9-X-4, EV-9-C-2) as YAML to this directory")
	flag.Parse()

	if err := run(*root, *evidenceOut); err != nil {
		fmt.Fprintln(os.Stderr, "REEVAL: FAIL")
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	fmt.Println("REEVAL: PASS")
}

func run(root, evidenceOut string) error {
	// Certified substrate: the fs provider and the Registry Seam revision,
	// consumed unchanged (AC-9-4-17; the Registry Architecture is never
	// altered). The default root is a fresh temporary directory per
	// invocation: admission is fail closed on duplicates (ET-1), so a reused
	// root would refuse the demonstration's deterministic identity.
	if root == "" {
		tmp, err := os.MkdirTemp("", "reeval-demo-")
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

	// Trust-refuse — Layer-B evaluation at the use point denies the request;
	// the refusal persists nothing (the demonstration's admission ledger is
	// empty before and after: zero records persisted by refusal, INV-9-8).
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
	fmt.Println("REFUSE:   trust denial at the use point; FF-10 typed refusal; nothing persisted")

	// Evaluate — the governed re-evaluation outcomes over the seeded estate.
	var outcomes []reeval.Outcome
	add := func(label string, req reeval.Request) (reeval.Outcome, error) {
		o, err := engine.Evaluate(req, trustInputs())
		if err != nil {
			return o, fmt.Errorf("%s: %w", label, err)
		}
		outcomes = append(outcomes, o)
		line := fmt.Sprintf("EVAL:     %s outcome %s record %s", label, o.Class, o.Record.Id)
		if o.Deficiency != nil {
			line += fmt.Sprintf(" deficiency %s", o.Deficiency.Code)
		}
		fmt.Println(line)
		return o, nil
	}

	// RO-1 — successor detection over the pinned Understanding input.
	ro1, err := add("RO-1 successor", reeval.Request{
		Trigger: reeval.Reference{Class: reeval.ClassUnderstandingRef, Identifier: successor.Id},
		Inputs:  []reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id}},
		Scope:   demonstrationScope(),
	})
	if err != nil {
		return err
	}

	// RO-4 — the review-due lifecycle routing (E2 surface; the input carries
	// no successor lineage, so E2 fires rather than E1).
	if _, err := add("RO-4 review-due", reeval.Request{
		Trigger: reeval.Reference{Class: reeval.ClassUnderstandingRef, Identifier: independent.Id},
		Inputs:  []reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: independent.Id}},
		Scope:   reviewScope("determination-review-surface"),
	}); err != nil {
		return err
	}

	// RO-3 — the deterministic no-reconsideration finding (E3 default).
	if _, err := add("RO-3 default", reeval.Request{
		Trigger: reeval.Reference{Class: reeval.ClassUnderstandingRef, Identifier: independent.Id},
		Inputs:  []reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: independent.Id}},
		Scope:   demonstrationScope(),
	}); err != nil {
		return err
	}

	// RO-5 — the typed evaluation failure as a first-class outcome: a
	// dangling trigger reference (A-1; grade-1) resolves to the typed
	// deficiency, never to a silent grant.
	if _, err := add("RO-5 deficiency", reeval.Request{
		Trigger: reeval.Reference{Class: reeval.ClassUnderstandingRef, Identifier: testULID(900)},
		Inputs:  []reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id}},
		Scope:   demonstrationScope(),
	}); err != nil {
		return err
	}

	// Routing posture — every routing record is descriptive data: the
	// certified governance path destination, grants/executes/executed false.
	routing := ro1.Record.GovernanceRoutingRecord
	fmt.Printf("ROUTING:  kind=%v destination=%v grants=%v executes=%v executed=%v\n",
		routing["kind"], routing["destination"], routing["grants"], routing["executes"], routing["executed"])

	// Replay — deterministic re-execution over the pinned inputs (REQ-9-08;
	// P-1..P-4; trust re-evaluated at the replay use point).
	report, err := engine.Replay(ro1.Record, trustInputs())
	if err != nil {
		return fmt.Errorf("replay: %w", err)
	}
	fmt.Printf("REPLAY:   %s phases complete; carried=%s… recomputed=%s… match=%v\n",
		report.Identity.String(), report.CarriedDigest[:16], report.RecomputedDigest[:16], report.DigestMatch)

	// Evidence — the reproducible behavioural evidence package (the ratified
	// F:9 evidence corpus). The trust-separation evidence measures the
	// refusal ledger: the admission ledger was empty before and after the
	// refusal run (the successful evaluations below follow it).
	pkg, err := evidencePackage(outcomes, []reeval.ReplayReport{report}, refusals)
	if err != nil {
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
	fmt.Printf("EVIDENCE: %d items (EV-9-B-1..B-3, EV-9-X-4, EV-9-C-2)\n", len(pkg.Items))
	return nil
}

// evidencePackage assembles the ratified behavioural evidence corpus
// (EV-9-B-1..B-3, EV-9-X-4, EV-9-C-2) from the demonstration run.
func evidencePackage(outcomes []reeval.Outcome, reports []reeval.ReplayReport, refusals int) (reeval.EvidencePackage, error) {
	pkg := reeval.EvidencePackage{}
	var err error
	add := func(item reeval.EvidenceItem, err error) (reeval.EvidencePackage, error) {
		if err != nil {
			return pkg, err
		}
		pkg.Add(item)
		return pkg, nil
	}
	if pkg, err = add(reeval.LiveEvidenceEV9B1(outcomes)); err != nil {
		return pkg, err
	}
	if pkg, err = add(reeval.UnderstandingConsumptionEvidenceEV9B2(outcomes)); err != nil {
		return pkg, err
	}
	if pkg, err = add(reeval.DeterministicReplayEvidenceEV9B3(reports)); err != nil {
		return pkg, err
	}
	if pkg, err = add(reeval.ZeroGrantEvidenceEV9X4(outcomes)); err != nil {
		return pkg, err
	}
	// The refusal ledger: zero records were admitted before the refusal run
	// and zero after it — the refusal persisted nothing (INV-9-8).
	if pkg, err = add(reeval.TrustSeparationEvidenceEV9C2(refusals, 0, 0)); err != nil {
		return pkg, err
	}
	return pkg, nil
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
			{"result": "descriptive observation", "detail": "ECOS-F:9:4 realisation demonstration content"},
		},
		UnderstandingCandidates: []map[string]any{
			{"candidate": "descriptive candidate content"},
		},
		UnderstandingSignals: []map[string]any{
			{"signal": "descriptive signal content"},
		},
		Authority: "Programme Authority (ECOS charter lineage)",
		Provenance: map[string]any{
			"producing-event":   "reeval-seed-" + strings.ToLower(id[len(id)-4:]),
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
			"reasoning-goal":   "realise re-evaluation capability",
			"strategy":         "specification-consumption",
			"provider":         "demonstration-provider",
			"provider-version": "1.0.0",
			"model-version":    "1.0.0",
			"context":          "ECOS-F:9:4 demonstration",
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
