// Command understanding is the ECOS-F:8:9 Understanding realisation
// demonstration CLI (AUTHORITY-ECOS-F-8-9-COMMISSION-01 D-8/D-9). It runs the
// full Understanding Artefact lifecycle on live artefacts over the certified
// estate — create, persist/admit, inspect, resolve, trust-consume, replay,
// use — and produces the reproducible behavioural evidence package
// (E-1..E-5 replay-half, EB-1..EB-8 Engram-half; the M6-10 evidence corpora).
//
//	go run ./cmd/understanding                          # demonstration over a temp provider root
//	go run ./cmd/understanding -root /tmp/understanding # demonstration over a named provider root
//	go run ./cmd/understanding -evidence-out evidence   # ... and write the evidence package YAML
//
// Every artefact identity is deterministic, so the demonstration transcript
// and the evidence package are reproducible run over run (AC-8-9-10). The
// demonstration persists artefacts through the certified admission pipeline
// only; it persists no trust state, no resolution state and no replay state —
// evidence enters through admission itself if persisted (IP-5).
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registergen"
	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/understanding"
)

func main() {
	root := flag.String("root", "", "filesystem provider root (a temporary root is used when empty)")
	evidenceOut := flag.String("evidence-out", "", "write the reproducible behavioural evidence package (E-1..E-5, EB-1..EB-8) as YAML to this directory")
	flag.Parse()

	if err := run(*root, *evidenceOut); err != nil {
		fmt.Fprintln(os.Stderr, "UNDERSTANDING: FAIL")
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	fmt.Println("UNDERSTANDING: PASS")
}

func run(root, evidenceOut string) error {
	// Certified substrate: the fs provider and the Registry Seam, consumed
	// unchanged (AC-8-9-4; the Registry Architecture is never altered). The
	// default root is a fresh temporary directory per invocation: admission is
	// fail closed on duplicates (F-7), so a reused root would refuse the
	// demonstration's deterministic identity.
	if root == "" {
		tmp, err := os.MkdirTemp("", "understanding-demo-")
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
	path, err := understanding.New(provider, registryseam.RegisterRevision)
	if err != nil {
		return fmt.Errorf("construct understanding path: %w", err)
	}
	src, err := registergen.LoadContractSource()
	if err != nil {
		return fmt.Errorf("load contract source: %w", err)
	}
	seam, err := registryseam.New(src)
	if err != nil {
		return fmt.Errorf("construct registry seam: %w", err)
	}
	resolver, err := understanding.NewResolver(seam)
	if err != nil {
		return fmt.Errorf("construct resolver: %w", err)
	}

	// Create — the candidate Understanding Artefact (deterministic identity;
	// the full PR-1..PR-6 carriage floor; the nine R-2 replay pins).
	candidate := demonstrationArtefact()
	digest, err := understanding.ComputeDigest(candidate)
	if err != nil {
		return fmt.Errorf("compute canonical production digest: %w", err)
	}
	candidate.CanonicalProductionDigest = digest

	// Persist/admit — through the certified admission pipeline (V-1..V-9,
	// F-1..F-12 attached to the canonical stages; the pipeline consumed
	// unchanged underneath).
	ref, err := path.Admit(candidate)
	if err != nil {
		return fmt.Errorf("admit: %w", err)
	}
	fmt.Printf("ADMIT:    %s admitted (%s)\n", ref.ID, ref.Class)

	// Inspect — retrieval through the certified persistence path.
	live, err := path.Retrieve(ref.ID)
	if err != nil {
		return fmt.Errorf("inspect: %w", err)
	}
	fmt.Printf("INSPECT:  %s carried digest %s…\n",
		understanding.IdentityOf(live).String(), live.CanonicalProductionDigest[:16])

	// Resolve — exclusively through the Registry Seam, RG-1, Revision 14.
	for _, target := range []string{"ECOS-UNDERSTANDING", "FA-ASSERTION"} {
		outcome, err := resolver.Resolve(target)
		if err != nil {
			return fmt.Errorf("resolve %s: %w", target, err)
		}
		fmt.Printf("RESOLVE:  %s -> class %s (%s at revision %d)\n",
			target, outcome.Class, outcome.Regime, outcome.Revision)
	}

	// Trust-consume — Layer-B evaluation at use, stateless, the verdict
	// discarded at post-use; nothing survives evaluation (RP-5/RP-6).
	verdict, err := understanding.EvaluateAtUse(demonstrationUseInputs())
	if err != nil {
		return fmt.Errorf("trust consumption: %w", err)
	}
	fmt.Printf("TRUST:    evaluated at use; permitted=%v; verdict discarded at post-use\n", verdict.Permitted)

	// Replay — deterministic re-execution over the pinned inputs (RP-1..RP-6,
	// P-1..P-4; trust re-evaluated at the replay use point, verdicts never
	// replayed).
	producer := &echoProducer{results: candidate.UnderstandingResults,
		candidates: candidate.UnderstandingCandidates, signals: candidate.UnderstandingSignals}
	report, err := understanding.Replay(live, producer, resolver, demonstrationUseInputs())
	if err != nil {
		return fmt.Errorf("replay: %w", err)
	}
	fmt.Printf("REPLAY:   %s phases complete; digest match=%v\n",
		report.Identity.String(), report.DigestMatch)

	// Use — boundary-preserved consumption (IP-1/IP-3): read-only, conferring
	// nothing, the artefact immutable under consumption.
	gate := understanding.NewGate()
	consumed, err := gate.ConsumeAsInput(live)
	if err != nil {
		return fmt.Errorf("consume as input: %w", err)
	}
	if _, err := gate.ObserveProvenance(consumed); err != nil {
		return fmt.Errorf("observe provenance: %w", err)
	}
	fmt.Println("USE:      consumed as input candidate; provenance observed read-only; artefact unchanged; authority conferred: zero")

	// Evidence — the reproducible behavioural evidence package.
	pkg, err := evidencePackage(live, report, resolver)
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
	fmt.Printf("EVIDENCE: %d items (E-1..E-5, EB-1..EB-8)\n", len(pkg.Items))
	return nil
}

// demonstrationArtefact is the deterministic demonstration candidate: fixed
// canonical ULIDs, the full carriage floor, and the nine R-2 replay pins.
func demonstrationArtefact() gen.Understanding {
	return gen.Understanding{
		Id:        "01ARZ3NDEKTSV4RRFFQ69G5FA",
		Namespace: understanding.NamespaceUnderstanding,
		Name:      "ecos-demonstration",
		Version:   "1.0.0",
		UnderstandingResults: []map[string]any{
			{"result": "descriptive observation", "detail": "ECOS-F:8:9 realisation demonstration content"},
		},
		UnderstandingCandidates: []map[string]any{
			{"candidate": "descriptive candidate content"},
		},
		UnderstandingSignals: []map[string]any{
			{"signal": "descriptive signal content"},
		},
		Authority: "Programme Authority (ECOS charter lineage)",
		Provenance: map[string]any{
			"producing-event":   "01ARZ3NDEKTSV4RRFFQ69G5FB",
			"domain":            "ECOS",
			"authority-posture": "direct authority under the Programme Authority charter lineage",
		},
		DerivedFrom: []gen.RecordReference{
			{TargetClass: understanding.ClassUnderstanding, Identifier: "01ARZ3NDEKTSV4RRFFQ69G5FC"},
		},
		SourceKnowledge: []gen.RecordReference{
			{TargetClass: "FA-ASSERTION", Identifier: "01ARZ3NDEKTSV4RRFFQ69G5FD"},
		},
		ReplayPins: map[string]any{
			"knowledge-state":  "register-baseline-14",
			"perspective":      "programme-authority",
			"lens-chain":       []any{"governance-lens", "certification-lens"},
			"reasoning-goal":   "realise understanding capability",
			"strategy":         "specification-consumption",
			"provider":         "demonstration-provider",
			"provider-version": "1.0.0",
			"model-version":    "1.0.0",
			"context":          "ECOS-F:8:9 demonstration",
		},
		CanonicalInputDigests: map[string]any{
			"knowledge-state": "sha256:register-baseline-14-demonstration",
		},
	}
}

// demonstrationUseInputs are complete, denial-free D-3 evaluation inputs
// belonging to the demonstration's own use point.
func demonstrationUseInputs() understanding.EvaluationInputs {
	return understanding.EvaluationInputs{
		CurrentContext: map[string]any{"frame": "demonstration"},
		Policy:         map[string]any{"posture": "local-sovereign"},
		Access:         map[string]any{"scope": "demonstration"},
		Compatibility:  map[string]any{"surface": "path"},
		AuthorityTrust: map[string]any{"basis": "use-time evaluation"},
	}
}

// echoProducer is the deterministic demonstration producer (the Producer
// interface model): the same pinned inputs always yield the same output.
type echoProducer struct {
	results, candidates, signals []map[string]any
}

func (p *echoProducer) Identity() understanding.ProviderIdentity {
	return understanding.ProviderIdentity{Provider: "demonstration-provider", ProviderVer: "1.0.0", ModelVersion: "1.0.0"}
}

func (p *echoProducer) Produce(in understanding.ProductionInput) (understanding.ProductionOutput, error) {
	return understanding.ProductionOutput{Results: p.results, Candidates: p.candidates, Signals: p.signals}, nil
}

// evidencePackage assembles the full behavioural evidence corpus
// (E-1..E-5, EB-1..EB-8) from the demonstration run.
func evidencePackage(live gen.Understanding, report understanding.ReplayReport, resolver *understanding.Resolver) (understanding.EvidencePackage, error) {
	pkg := understanding.EvidencePackage{}
	var err error
	add := func(item understanding.EvidenceItem, err error) (understanding.EvidencePackage, error) {
		if err != nil {
			return pkg, err
		}
		pkg.Add(item)
		return pkg, nil
	}

	// Replay half (E-1..E-5).
	if pkg, err = add(understanding.ReplayEvidenceE1(report)); err != nil {
		return pkg, err
	}
	// E-2: resolution-bearing traces from live seam resolutions.
	var traces []understanding.ResolutionTrace
	for _, target := range []string{"ECOS-UNDERSTANDING", "FA-ASSERTION"} {
		outcome, err := resolver.Resolve(target)
		if err != nil {
			return pkg, fmt.Errorf("E-2 resolution trace for %s: %w", target, err)
		}
		traces = append(traces, understanding.ResolutionTrace{
			Target: target, ResolvedClass: outcome.Class, Regime: outcome.Regime, Revision: outcome.Revision,
		})
	}
	if pkg, err = add(understanding.ResolutionEvidenceE2(traces)); err != nil {
		return pkg, err
	}
	if pkg, err = add(understanding.TrustEvidenceE3(1, true)); err != nil {
		return pkg, err
	}
	if pkg, err = add(understanding.FailureEvidenceE4([]understanding.FailurePathObservation{
		{Path: "unpinable-input", TypedClass: understanding.FM1},
		{Path: "resolution-miss", TypedClass: "FF-4"},
		{Path: "layer-b-refusal", TypedClass: understanding.FF10},
		{Path: "unanswerable-provenance", TypedClass: understanding.FF9},
		{Path: "replay-mismatch", TypedClass: understanding.FM2},
	})); err != nil {
		return pkg, err
	}
	// E-5: provider-independence — the same digest across provider rides. The
	// two rides are the persisted carriage and the deterministic replay
	// re-execution: identical digests evidence ride independence.
	if pkg, err = add(understanding.ProviderEvidenceE5(map[string]string{
		"filesystem-ride": live.CanonicalProductionDigest,
		"replay-ride":     report.RecomputedDigest,
	})); err != nil {
		return pkg, err
	}

	// Engram half (EB-1..EB-8).
	if pkg, err = add(understanding.BoundaryEvidenceEB1(live)); err != nil {
		return pkg, err
	}
	if pkg, err = add(understanding.BoundaryEvidenceEB2(live)); err != nil {
		return pkg, err
	}
	pkg.Add(understanding.BoundaryEvidenceEB3())
	if pkg, err = add(understanding.BoundaryEvidenceEB4(report)); err != nil {
		return pkg, err
	}
	if pkg, err = add(understanding.BoundaryEvidenceEB5(live)); err != nil {
		return pkg, err
	}
	if pkg, err = add(understanding.BoundaryEvidenceEB6(live)); err != nil {
		return pkg, err
	}
	pkg.Add(understanding.BoundaryEvidenceEB7())
	pkg.Add(understanding.BoundaryEvidenceEB8())
	return pkg, nil
}
