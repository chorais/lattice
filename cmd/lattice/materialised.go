// IMPLEMENTATION-04 surface helpers
// (AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-IMPLEMENTATION-04,
// ADDENDUM-01 §2/§3): the declared generation provider construction (D04-A4),
// the additive dereference-carriage disclosure and the materialised provider
// request evidence set (MR-1 render, MR-2 manifest, MR-3 projection
// explanations) shared by the understand and synthesis surfaces.
//
// Pure wiring: every helper renders runtime artefacts exactly as the runtime
// packages produced them — nothing is re-derived, enriched or repaired. The
// evidence set is written where the surface declares; nothing here touches
// any estate (zero-estate-write posture).
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/chorais/lattice/internal/dereference"
	"github.com/chorais/lattice/internal/generation"

	"gopkg.in/yaml.v3"
)

// buildDeclaredProvider constructs the declared generation provider of record
// from the surface flags (D04-A4: the provider and its determinism posture
// are declared, never assumed). The deterministic echo provider of record is
// the declared default; the live Ollama provider requires the declared model
// — no default model exists. A construction failure is a typed surface
// refusal; the returned exit code is the surface's.
func buildDeclaredProvider(cmd, name, url, model string, stderr io.Writer) (generation.Provider, int) {
	switch name {
	case "echo":
		return generation.NewEchoProvider("generation-echo", "v1"), 0
	case "ollama":
		if model == "" {
			fmt.Fprintf(stderr, "LATTICE: FAIL (%s): -provider ollama requires -ollama-model — the live provider and its model are declared, never assumed (D04-A4; no default model exists)\n", cmd)
			return nil, 2
		}
		p, err := generation.NewOllamaProvider(url, model)
		if err != nil {
			fmt.Fprintf(stderr, "LATTICE: FAIL (%s): construct ollama provider: %v\n", cmd, err)
			return nil, 1
		}
		return p, 0
	default:
		fmt.Fprintf(stderr, "LATTICE: FAIL (%s): declared provider %q is not a member of the provider vocabulary of record (echo, ollama) — the provider is declared, never defaulted (D04-A4)\n", cmd, name)
		return nil, 2
	}
}

// emitDereferenceCarriage discloses the IMPLEMENTATION-04 dereference
// carriage additively on the surface stdout: what content entered formation
// (D4-I3) and the request-identity digest of the materialised request
// (TD-SYN-7A). A nil evidence is the disclosed identity-only posture — never
// a silent absence.
func emitDereferenceCarriage(stdout io.Writer, cmd string, deref *dereference.Evidence, reqDigest string) {
	if deref == nil {
		fmt.Fprintf(stdout, "dereference: identity-only posture (no declared corpus dereferenced; DP-3)\n")
	} else {
		fmt.Fprintf(stdout, "dereference: %d assertion blocks, %d relationship blocks, %d exclusions (manifest digest %s)\n",
			len(deref.Manifest.Assertions), len(deref.Manifest.Relationships), len(deref.Manifest.Exclusions), deref.Digest)
	}
	fmt.Fprintf(stdout, "materialised request digest: %s\n", reqDigest)
}

// materialisedEvidenceDoc is the MR-1/MR-2/MR-3 evidence set of one
// formation: the exact provider-facing request render, the request-identity
// digest, the declared provider of record, the lineage digests and the
// dereference manifest with a projection explanation for every included and
// excluded artefact (AC-D04-I23/I24, AC-D04-I29).
type materialisedEvidenceDoc struct {
	MaterialisedRequest   string                `yaml:"materialised-request"`
	RequestIdentityDigest string                `yaml:"request-identity-digest"`
	Provider              materialisedProvider  `yaml:"provider"`
	GoalDigest            string                `yaml:"goal-digest"`
	StrategyDigest        string                `yaml:"strategy-digest"`
	WorkingSetDigest      string                `yaml:"working-set-digest"`
	ResultDigest          string                `yaml:"result-digest"`
	DocumentDigest        string                `yaml:"document-digest"`
	EvidenceDigest        string                `yaml:"evidence-digest"`
	DereferenceManifest   *dereference.Manifest `yaml:"dereference-manifest"`
	ProjectionExpl        []string              `yaml:"projection-explanations"`
}

type materialisedProvider struct {
	Key     string `yaml:"key"`
	Version string `yaml:"version"`
	Posture string `yaml:"posture"`
}

// writeMaterialisedEvidence renders and writes the materialised provider
// request evidence set to the declared path. The dereference manifest is
// carried verbatim as the runtime produced it; the projection explanations
// are the MR-3 disclosure of why every artefact appeared in the request (or
// why it was excluded).
func writeMaterialisedEvidence(path string, x *generation.ProviderExecution, deref *dereference.Evidence, render, reqDigest string) error {
	doc := materialisedEvidenceDoc{
		MaterialisedRequest:   render,
		RequestIdentityDigest: reqDigest,
		Provider: materialisedProvider{
			Key:     x.ProviderKey,
			Version: x.ProviderVersion,
			Posture: x.Posture,
		},
		GoalDigest:       x.GoalDigest,
		StrategyDigest:   x.StrategyDigest,
		WorkingSetDigest: x.WorkingSetDigest,
		ResultDigest:     x.Result.Digest,
		DocumentDigest:   x.Digest,
		EvidenceDigest:   x.EvidenceDigest,
		// MR-2: the dereference manifest is carried verbatim as the runtime
		// produced it. A nil deref (identity-only posture) marshals as null —
		// a disclosed absence, never a silent one.
		DereferenceManifest: deref.Manifest,
	}
	expl := make([]string, 0, 8)
	if deref == nil {
		expl = append(expl, "DP-3 identity-only: no declared corpus — formation consumed declared references without dereferenced content (the legacy posture, disclosed; never a silent absence)")
	} else {
		for _, b := range deref.Manifest.Assertions {
			expl = append(expl, fmt.Sprintf(
				"DP-1 dereference-and-project: declared corpus item %s/%s projects its dereferenced content — statement, fact status %q, canonical confidence %q, provenance %q, visibility %q, revision pin %d, content digest %s — into formation (Minimum Useful Context, D04-D1 §4)",
				b.Reference.TargetClass, b.Reference.Identifier, b.FactStatus, b.CanonicalConfidence, b.Provenance, b.VisibilityClassification, b.RevisionPin, b.ContentDigest))
		}
		for _, b := range deref.Manifest.Relationships {
			expl = append(expl, fmt.Sprintf(
				"DP-2 dereference-by-effect: relationship %s/%s projects because both declared participants resolve within the declared corpus — type %q, derived direction %s (the contract carries no direction field; the derivation is disclosed), acceptance state %q, confidence %q, strength %q",
				b.Reference.TargetClass, b.Reference.Identifier, b.Type, b.Direction, b.RelationshipAcceptanceState, b.Confidence, b.Strength))
		}
		for _, ex := range deref.Manifest.Exclusions {
			expl = append(expl, fmt.Sprintf(
				"DP-2 dereference-by-effect exclusion: %s/%s — %s (no widening beyond the declared corpus; every exclusion is explainable, never silent)",
				ex.Reference.TargetClass, ex.Reference.Identifier, ex.Reason))
		}
	}
	doc.ProjectionExpl = expl
	b, err := yaml.Marshal(&doc)
	if err != nil {
		return fmt.Errorf("render materialised evidence: %w", err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return fmt.Errorf("write materialised evidence: %w", err)
	}
	return nil
}
