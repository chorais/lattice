// Discovery Chain (F14-2-D3 Discovery Realisation, BL-T-5).
//
// The chain realises the ADR-0146 DM-1 discovery chain as executable
// behaviour over the REAL discovery executor — never a doctrinal model:
//
//	Governance → Visibility → Discovery → Addressing / Resolution
//
// decomposed into six traced, non-reorderable stages (ADR-0133 Det.7):
//
//  1. GOVERNANCE-FILTER    — authority consultation per scope class
//     (seam, RG-1) plus the explicit
//     pre-discovery B-7 evaluation over the
//     enumerated candidates.
//  2. COLLECTION-FILTER    — the optional DM-8 accelerator: a declared
//     class subset narrowing the governed set.
//  3. DISCOVERY            — delegation to the real B-8 discovery
//     executor (unique request identity;
//     identity collisions fail closed).
//  4. RANKED-CANDIDATES    — the discovery outcome's canonical result
//     set (Result References + ordering digest).
//  5. DESIGNATION-HANDOFF  — candidate provenance rendered into
//     designated canonical addresses (D-J).
//  6. REFERENCE-RESOLUTION — each designated address resolved through
//     the resolution engine (authority consulted
//     again, chain lookup, revalidation, B-7).
//
// Monotonic narrowing is a checked property: stage counts never increase
// (enumerated ≥ governed ≥ collected ≥ discovered ≥ designated ≥
// resolved). A violation is an estate inconsistency and fails the chain
// closed.
package addressing

import (
	"fmt"
	"sort"
	"strings"

	"github.com/chorais/lattice/internal/behaviour"
	"github.com/chorais/lattice/internal/discovery"
	"github.com/chorais/lattice/internal/semantic"
	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// ChainRequest is one chain execution request.
type ChainRequest struct {
	// RequestID is the discovery request identity. It MUST be unique per
	// execution: the discovery record identity is the request identity
	// verbatim, and a collision fails closed at persistence.
	RequestID string
	// Classes are the requested scope classes (register class ids).
	Classes []string
	// CollectionFilter is the optional DM-8 accelerator: a subset of
	// Classes narrowing stage 2. Empty means no accelerator.
	CollectionFilter []string
}

// ChainStage discloses one traced stage.
type ChainStage struct {
	Name        string
	Description string
	In          int
	Out         int
	Lines       []string
}

// ChainTrace is the full deterministic trace of one chain execution.
type ChainTrace struct {
	Request ChainRequest
	Stages  []ChainStage

	Enumerated         int
	GovernanceAdmitted int
	Collected          int
	Discovered         int
	Designated         int
	Resolved           int

	VisibilityDenied int
	OrderingDigest   string
	DiscoveryRecord  string

	Resolutions []Resolution
	Monotonic   bool
}

// Render renders the trace as deterministic text.
func (t ChainTrace) Render() string {
	var out strings.Builder
	fmt.Fprintf(&out, "DISCOVERY CHAIN — request %s\n", t.Request.RequestID)
	fmt.Fprintf(&out, "  scope: %s\n", strings.Join(t.Request.Classes, ", "))
	if len(t.Request.CollectionFilter) > 0 {
		fmt.Fprintf(&out, "  collection filter (DM-8): %s\n", strings.Join(t.Request.CollectionFilter, ", "))
	}
	for _, s := range t.Stages {
		fmt.Fprintf(&out, "  STAGE %s — in %d, out %d — %s\n", s.Name, s.In, s.Out, s.Description)
		for _, line := range s.Lines {
			fmt.Fprintf(&out, "    %s\n", line)
		}
	}
	fmt.Fprintf(&out, "  NARROWING: enumerated %d > governed %d > collected %d > discovered %d > designated %d > resolved %d (monotonic %t)\n",
		t.Enumerated, t.GovernanceAdmitted, t.Collected, t.Discovered, t.Designated, t.Resolved, t.Monotonic)
	if t.DiscoveryRecord != "" {
		fmt.Fprintf(&out, "  DISCOVERY RECORD: %s\n", t.DiscoveryRecord)
	}
	if t.OrderingDigest != "" {
		fmt.Fprintf(&out, "  ORDERING DIGEST: %s\n", t.OrderingDigest)
	}
	if t.VisibilityDenied > 0 {
		fmt.Fprintf(&out, "  VISIBILITY DENIALS (content-free): %d\n", t.VisibilityDenied)
	}
	return out.String()
}

// chainRequestDocument renders a discovery request document.
func chainRequestDocument(req ChainRequest) ([]byte, error) {
	doc := struct {
		Request string `yaml:"request"`
		Scope   struct {
			Classes []string `yaml:"classes"`
		} `yaml:"scope"`
	}{Request: req.RequestID}
	doc.Scope.Classes = req.Classes
	return yaml.Marshal(&doc)
}

// RunChain executes the DM-1 chain over the certified store. It fails
// closed on: an empty request identity, an empty scope, a collection
// filter outside the scope, an authority consultation refusal, a
// discovery execution refusal, or a monotonic-narrowing violation.
func RunChain(st store.Store, req ChainRequest, res *Resolver) (ChainTrace, error) {
	trace := ChainTrace{Request: req}

	if req.RequestID == "" {
		return trace, fmt.Errorf("chain: request identity is required; discovery record identity is the request identity verbatim")
	}
	if len(req.Classes) == 0 {
		return trace, fmt.Errorf("chain: scope classes are required")
	}
	filter := map[string]bool{}
	for _, c := range req.CollectionFilter {
		ok := false
		for _, class := range req.Classes {
			if c == class {
				ok = true
			}
		}
		if !ok {
			return trace, fmt.Errorf("chain: collection filter class %s is outside the requested scope; the accelerator narrows, never widens (DM-8)", c)
		}
		filter[c] = true
	}

	// Stage 1 — GOVERNANCE-FILTER: authority consultation per class
	// (seam, RG-1) plus the explicit pre-discovery B-7 evaluation over
	// the enumerated candidates. The gate is consumed through the
	// behaviour runtime exactly as discovery consumes it: one shared
	// corpus view over all retrieved candidates, evaluation per record
	// at access (VG-2, non-reorderable, ADR-0133 Det.7).
	stage1 := ChainStage{
		Name:        "GOVERNANCE-FILTER",
		Description: "authority consultation per scope class plus pre-discovery B-7 visibility evaluation",
	}
	for _, class := range req.Classes {
		outcome, err := res.seam.Resolve(class)
		if err != nil {
			return trace, fmt.Errorf("chain: authority consultation for %s: %w", class, err)
		}
		stage1.Lines = append(stage1.Lines,
			fmt.Sprintf("authority consulted: class %s (mode %s, revision %d, regime %s)", class, outcome.Mode, outcome.Revision, outcome.Regime))
	}

	type candidate struct {
		ref  store.RecordRef
		doc  []byte
		held bool
	}
	var cands []candidate
	view := semantic.NewCorpusView(res.engine.Corpus())
	for _, class := range req.Classes {
		refs, err := st.Enumerate(class)
		if err != nil {
			return trace, fmt.Errorf("chain: enumerate %s: %w", class, err)
		}
		for _, ref := range refs {
			doc, err := st.Retrieve(ref)
			if err != nil {
				return trace, fmt.Errorf("chain: retrieve %s: %w", ref.String(), err)
			}
			if err := view.AddDocument(doc); err != nil {
				return trace, fmt.Errorf("chain: view build for %s: %w", ref.String(), err)
			}
			cands = append(cands, candidate{ref: ref, doc: doc})
			trace.Enumerated++
		}
	}
	for i, c := range cands {
		eval, err := res.runtime.Evaluate(c.doc, view, behaviour.Action{Kind: "ACCESS"})
		if err != nil {
			return trace, fmt.Errorf("chain: visibility evaluation for %s: %w", c.ref.String(), err)
		}
		cands[i].held = eval.Held()
		if !cands[i].held {
			trace.VisibilityDenied++
			stage1.Lines = append(stage1.Lines,
				fmt.Sprintf("B-7 DENIED %s (content-free; counted, never content-identified)", c.ref.String()))
		} else {
			trace.GovernanceAdmitted++
		}
	}
	stage1.In, stage1.Out = trace.Enumerated, trace.GovernanceAdmitted
	stage1.Lines = append(stage1.Lines,
		fmt.Sprintf("governance filter admitted %d of %d enumerated candidates; %d visibility denials counted content-free",
			trace.GovernanceAdmitted, trace.Enumerated, trace.VisibilityDenied))
	trace.Stages = append(trace.Stages, stage1)

	// Stage 2 — COLLECTION-FILTER (DM-8 accelerator, optional).
	stage2 := ChainStage{
		Name:        "COLLECTION-FILTER",
		Description: "declared class subset narrowing the governed candidate set (DM-8 accelerator)",
	}
	var collected []candidate
	for _, c := range cands {
		if !c.held {
			continue
		}
		if len(filter) > 0 && !filter[c.ref.Class] {
			continue
		}
		collected = append(collected, c)
		trace.Collected++
	}
	stage2.In, stage2.Out = trace.GovernanceAdmitted, trace.Collected
	stage2.Lines = append(stage2.Lines,
		fmt.Sprintf("collection filter retained %d candidates", trace.Collected))
	trace.Stages = append(trace.Stages, stage2)

	// Stage 3 — DISCOVERY: delegate to the real B-8 executor over the
	// effective scope: the collection filter narrows the consulted estate
	// (DM-8: the accelerator narrows, never widens), so with a filter the
	// discovery scope is the filtered subset; without one it is the
	// requested scope verbatim.
	effective := req.Classes
	if len(filter) > 0 {
		effective = append([]string{}, req.CollectionFilter...)
		sort.Strings(effective)
	}
	stage3 := ChainStage{
		Name:        "DISCOVERY",
		Description: "delegation to the real B-8 discovery executor over the effective scope",
	}
	scopeDoc := req
	scopeDoc.Classes = effective
	reqDoc, err := chainRequestDocument(scopeDoc)
	if err != nil {
		return trace, fmt.Errorf("chain: render discovery request: %w", err)
	}
	exec, err := discovery.NewExecutor()
	if err != nil {
		return trace, fmt.Errorf("chain: discovery executor construction: %w", err)
	}
	payload, err := exec.Execute(st, reqDoc)
	if err != nil {
		return trace, fmt.Errorf("chain: discovery execution: %w", err)
	}
	var outcome discovery.Outcome
	if err := yaml.Unmarshal(payload, &outcome); err != nil {
		return trace, fmt.Errorf("chain: decode discovery outcome: %w", err)
	}
	stage3.In, stage3.Out = trace.Collected, outcome.Results
	stage3.Lines = append(stage3.Lines,
		fmt.Sprintf("discovery executed over effective scope %s (post-accelerator)", strings.Join(effective, ", ")))
	stage3.Lines = append(stage3.Lines,
		fmt.Sprintf("discovery record %s (enumerated %d, evaluated %d, results %d, visibility denials %d)",
			outcome.RecordRef, outcome.Enumerated, outcome.Evaluated, outcome.Results, outcome.VisibilityDenied))
	if outcome.Denial {
		stage3.Lines = append(stage3.Lines,
			"DISCOVERY DENIAL (content-free): "+outcome.DenialReason)
		stage3.Lines = append(stage3.Lines,
			"the denied request never touches content; denial is doctrine (ADR-0126), not an error — routed, disclosed, terminal")
		trace.Stages = append(trace.Stages, stage2, stage3)
		trace.Discovered = 0
		trace.Monotonic = trace.monotonicOK()
		return trace, nil
	}
	trace.Discovered = outcome.Results
	trace.OrderingDigest = outcome.OrderingDigest
	trace.DiscoveryRecord = outcome.RecordRef
	trace.Stages = append(trace.Stages, stage3)

	// Stage 4 — RANKED-CANDIDATES: the canonical result set.
	stage4 := ChainStage{
		Name:        "RANKED-CANDIDATES",
		Description: "canonical result set from the discovery record (Result References + ordering digest)",
	}
	var resultRefs []store.RecordRef
	for _, line := range outcome.ResultRefs {
		ref, err := parseRefLine(line)
		if err != nil {
			return trace, fmt.Errorf("chain: discovery result reference %q: %w", line, err)
		}
		resultRefs = append(resultRefs, ref)
		stage4.Lines = append(stage4.Lines, "candidate "+line)
	}
	stage4.In, stage4.Out = trace.Discovered, len(resultRefs)
	trace.Stages = append(trace.Stages, stage4)

	// Stage 5 — DESIGNATION-HANDOFF: provenance rendered into designated
	// canonical addresses (D-J).
	stage5 := ChainStage{
		Name:        "DESIGNATION-HANDOFF",
		Description: "candidate provenance rendered into designated canonical object addresses",
	}
	var designated []string
	for _, ref := range resultRefs {
		addr := CanonicalObjectAddress(SchemeForClass(ref.Class), Identity{Name: ref.ID})
		designated = append(designated, addr)
		stage5.Lines = append(stage5.Lines, fmt.Sprintf("%s -> %s", ref.String(), addr))
	}
	trace.Designated = len(designated)
	stage5.In, stage5.Out = len(resultRefs), trace.Designated
	trace.Stages = append(trace.Stages, stage5)

	// Stage 6 — REFERENCE-RESOLUTION: authority consulted again per
	// designated address.
	stage6 := ChainStage{
		Name:        "REFERENCE-RESOLUTION",
		Description: "designated addresses resolved through the resolution engine (authority, lookup, revalidation, B-7)",
	}
	for _, addr := range designated {
		resolution := res.Resolve(addr)
		trace.Resolutions = append(trace.Resolutions, resolution)
		if resolution.Deliverable() {
			trace.Resolved++
			stage6.Lines = append(stage6.Lines,
				fmt.Sprintf("%s -> %s ACTIVE, visible, content delivered", addr, resolution.Ref.String()))
		} else {
			detail := "resolution did not deliver content"
			if resolution.Failure != nil {
				detail = resolution.Failure.Detail
			}
			return trace, fmt.Errorf("chain: designated candidate %s failed resolution: %s (estate inconsistency; fail closed)", addr, detail)
		}
	}
	stage6.In, stage6.Out = trace.Designated, trace.Resolved
	trace.Stages = append(trace.Stages, stage6)

	trace.Monotonic = trace.monotonicOK()
	if !trace.Monotonic {
		return trace, fmt.Errorf("chain: monotonic narrowing violated (enumerated %d, governed %d, collected %d, discovered %d, designated %d, resolved %d); estate inconsistency, fail closed",
			trace.Enumerated, trace.GovernanceAdmitted, trace.Collected, trace.Discovered, trace.Designated, trace.Resolved)
	}
	return trace, nil
}

// monotonicOK verifies the narrowing property.
func (t ChainTrace) monotonicOK() bool {
	return t.Enumerated >= t.GovernanceAdmitted &&
		t.GovernanceAdmitted >= t.Collected &&
		t.Collected >= t.Discovered &&
		t.Discovered >= t.Designated &&
		t.Designated >= t.Resolved
}

// parseRefLine parses a canonical "CLASS/ID" reference line.
func parseRefLine(line string) (store.RecordRef, error) {
	class, id, ok := strings.Cut(line, "/")
	if !ok || class == "" || id == "" {
		return store.RecordRef{}, fmt.Errorf("not a canonical Class/ID reference")
	}
	return store.RecordRef{Class: class, ID: id}, nil
}
