package pathfinder

import (
	"fmt"
	"sort"
	"strings"

	"github.com/chorais/lattice/internal/addressing"
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/discovery"
	"github.com/chorais/lattice/internal/store"
)

// Goal-oriented discovery of record (G-4): the governed DM-1 chain produces
// the candidate set of record — governance filter, visibility gate,
// collection, discovery, designation, resolution — and Pathfinder adds
// exactly two deterministic, fully disclosed narrowing-and-ordering layers
// over the chain's result set:
//
//   - PATHFINDER-MEMBERSHIP (optional): when a collection constraint is
//     declared, candidates narrow to the collection's declared membership
//     references (PF-SV-1); the accelerator narrows, never widens, and the
//     excluded non-members are disclosed by reference — membership is
//     curation metadata, not a governance denial.
//   - PATHFINDER-GOAL (optional): when a goal is declared, candidates are
//     ranked — never filtered — by deterministic goal relevance: the number
//     of distinct goal tokens matched in the candidate's goal surface of
//     record (the FA-ASSERTION Statement; other classes carry no goal
//     surface and rank at zero, disclosed). Ties break by canonical
//     reference order.
//
// A discovery that returns nothing is a valid completion (PF-NR1): search
// completed, no matching results, search explanation — replayable, exit
// posture success.

// DiscoverRequest is a declared goal-oriented discovery request.
type DiscoverRequest struct {
	RequestID    string   // declared discovery identity (the discovery record identity, verbatim)
	Scope        []string // declared scope classes (realised discovery scope members only)
	Goal         string   // optional declared goal
	CollectionID string   // optional membership-level collection constraint (G-5)
}

// Validate checks the declared request fail-closed.
func (r DiscoverRequest) Validate() error {
	const op = "discover"
	if r.RequestID == "" {
		return newError(op, CodeInvalidQuery, "a declared discovery identity is required — the discovery record identity is the request identity, verbatim")
	}
	if len(r.Scope) == 0 {
		return newError(op, CodeInvalidQuery, "a declared scope is required — discovery never defaults its scope silently")
	}
	seen := map[string]bool{}
	for _, c := range r.Scope {
		if !realisedScopeMember(c) {
			return newError(op, CodeScopeViolation,
				fmt.Sprintf("declared scope class %q is outside the realised discovery scope of record (%s)", c, strings.Join(enumerationScope, ", ")))
		}
		if seen[c] {
			return newError(op, CodeInvalidQuery, fmt.Sprintf("declared scope class %q is declared twice", c))
		}
		seen[c] = true
	}
	return nil
}

// realisedScopeMember reports membership of the realised discovery scope.
func realisedScopeMember(class string) bool {
	for _, c := range enumerationScope {
		if c == class {
			return true
		}
	}
	return false
}

// RankedCandidate is one goal-ranked discovery candidate.
type RankedCandidate struct {
	Ref      store.RecordRef
	Score    int
	Surface  string // the goal surface the score was earned on ("" when none)
	Excluded bool   // excluded by the declared membership constraint
}

// DiscoverOutcome is the deterministic goal-oriented discovery result.
type DiscoverOutcome struct {
	RequestID         string
	Scope             []string
	Goal              string
	Collection        string
	Trace             addressing.ChainTrace
	Candidates        []RankedCandidate
	Ranked            []RankedCandidate // candidates after membership narrowing, in goal-relevance order
	Excluded          []string          // membership-excluded candidate references (curation disclosure)
	GoalVocabulary    []string          // the distinct goal tokens of record
	NoResults         bool
	SearchExplanation string
	Denial            bool
	DenialReason      string
	DeniedRefs        []string // content-free B-7 denials observed by the narrowing stage
}

// Discover executes goal-oriented discovery of record.
func Discover(st store.Store, vis *VisibilitySession, res *addressing.Resolver, req DiscoverRequest) (*DiscoverOutcome, error) {
	const op = "discover"
	if err := req.Validate(); err != nil {
		return nil, err
	}
	var boundary *CollectionSummary
	if req.CollectionID != "" {
		b, err := LoadCollection(st, vis, req.CollectionID)
		if err != nil {
			return nil, err
		}
		boundary = b
	}
	trace, err := addressing.RunChain(st, addressing.ChainRequest{
		RequestID: req.RequestID,
		Classes:   req.Scope,
	}, res)
	if err != nil {
		if strings.Contains(err.Error(), "record already exists") {
			return nil, newError(op, CodeReplayFailure,
				fmt.Sprintf("discovery record identity %s already exists — the discovery record identity is the request identity, verbatim; re-execution requires a fresh declared identity (fail closed)", req.RequestID))
		}
		return nil, fmt.Errorf("pathfinder: discovery chain: %w", err)
	}
	out := &DiscoverOutcome{
		RequestID:  req.RequestID,
		Scope:      req.Scope,
		Goal:       req.Goal,
		Collection: req.CollectionID,
		Trace:      trace,
	}
	// A discovery denial is a terminal, disclosed posture — never an error
	// (ADR-0126 doctrine: denied request, content-free record, never
	// partial results). The chain carries the outcome when the discovery
	// record could not be persisted for a denial; the outcome is decoded
	// from the persisted record when present.
	var refs []store.RecordRef
	if trace.DiscoveryRecord != "" {
		outcome, oerr := loadOutcome(st, vis, trace.DiscoveryRecord)
		if oerr != nil {
			return nil, oerr
		}
		out.Denial = outcome.Denial
		out.DenialReason = outcome.DenialReason
		if outcome.Denial {
			out.NoResults = true
			out.SearchExplanation = outcome.DenialReason
			return out, nil
		}
		for _, line := range outcome.ResultRefs {
			parts := strings.SplitN(line, "/", 2)
			if len(parts) != 2 {
				return nil, newError(op, CodeReplayFailure,
					fmt.Sprintf("discovery record %s carries a malformed result reference %q; replay posture broken", trace.DiscoveryRecord, line))
			}
			refs = append(refs, store.RecordRef{Class: parts[0], ID: parts[1]})
		}
	} else if trace.Discovered == 0 && trace.Monotonic {
		out.NoResults = true
		out.SearchExplanation = "the governed chain discovered zero candidates over the declared scope"
		return out, nil
	}

	// — PATHFINDER-MEMBERSHIP: membership-level narrowing over the
	// governed candidate set (G-5). The accelerator narrows, never widens;
	// excluded non-members are disclosed by reference.
	for _, ref := range refs {
		rc := RankedCandidate{Ref: ref}
		if ref.Class == "FA-ASSERTION" {
			doc, derr := st.Retrieve(ref)
			if derr != nil {
				return nil, fmt.Errorf("pathfinder: retrieve %s: %w", ref.String(), derr)
			}
			if oerr := vis.Observe(doc); oerr != nil {
				return nil, fmt.Errorf("pathfinder: corpus view build for %s: %w", ref.String(), oerr)
			}
			held, verr := vis.Evaluate(ref, doc)
			if verr != nil {
				return nil, verr
			}
			if !held {
				out.DeniedRefs = append(out.DeniedRefs, ref.String())
				rc.Excluded = true
				rc.Surface = "not visible at access (B-7 denied; counted content-free)"
			} else {
				assertion, aerr := decodeRecord[gen.Assertion](doc)
				if aerr != nil {
					return nil, aerr
				}
				rc.Surface = assertion.Statement
			}
		}
		if boundary != nil && !rc.Excluded && !boundary.IsMember(ref) {
			rc.Excluded = true
			out.Excluded = append(out.Excluded, ref.String())
		}
		out.Candidates = append(out.Candidates, rc)
	}

	// — PATHFINDER-GOAL: deterministic goal ranking over the narrowed
	// candidate set. Ranking never filters: zero-score candidates remain,
	// ranked last, disclosed.
	out.GoalVocabulary = goalTokens(req.Goal)
	for _, c := range out.Candidates {
		if c.Excluded {
			continue
		}
		if req.Goal != "" && c.Surface != "" && c.Ref.Class == "FA-ASSERTION" {
			c.Score = goalScore(c.Surface, out.GoalVocabulary)
		}
		out.Ranked = append(out.Ranked, c)
	}
	sort.SliceStable(out.Ranked, func(i, j int) bool {
		if out.Ranked[i].Score != out.Ranked[j].Score {
			return out.Ranked[i].Score > out.Ranked[j].Score
		}
		return out.Ranked[i].Ref.String() < out.Ranked[j].Ref.String()
	})
	if len(out.Ranked) == 0 {
		out.NoResults = true
		if boundary != nil {
			out.SearchExplanation = fmt.Sprintf("search completed over the governed candidate set; no candidate is a member of collection %s (membership constraint, PF-SV-1)", boundary.Ref.ID)
		} else {
			out.SearchExplanation = "search completed over the governed candidate set; no matching results"
		}
	}
	return out, nil
}

// goalTokens renders the declared goal's distinct token vocabulary of
// record, in first-declaration order (deterministic).
func goalTokens(goal string) []string {
	if strings.TrimSpace(goal) == "" {
		return nil
	}
	fields := tokenSplit(goal)
	seen := map[string]bool{}
	var tokens []string
	for _, t := range fields {
		if len(t) < 2 || seen[t] {
			continue
		}
		seen[t] = true
		tokens = append(tokens, t)
	}
	return tokens
}

// tokenSplit splits on non-alphanumeric runes and lowercases.
func tokenSplit(s string) []string {
	var fields []string
	var cur []rune
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			cur = append(cur, r)
			continue
		}
		if len(cur) > 0 {
			fields = append(fields, string(cur))
			cur = nil
		}
	}
	if len(cur) > 0 {
		fields = append(fields, string(cur))
	}
	return fields
}

// goalScore counts the distinct goal tokens matched in the declared goal
// surface (deterministic substring evidence, disclosed per candidate).
func goalScore(surface string, tokens []string) int {
	if len(tokens) == 0 {
		return 0
	}
	lower := strings.ToLower(surface)
	score := 0
	for _, t := range tokens {
		if strings.Contains(lower, t) {
			score++
		}
	}
	return score
}

// loadOutcome retrieves, evaluates and decodes a persisted discovery record
// into the discovery outcome posture of record.
func loadOutcome(st store.Store, vis *VisibilitySession, recordRef string) (*discovery.Outcome, error) {
	parts := strings.SplitN(recordRef, "/", 2)
	if len(parts) != 2 || parts[0] != "FD-DISCOVERY-RESULT-RECORDS" {
		return nil, newError("discover", CodeReplayFailure,
			fmt.Sprintf("chain discovery record reference %q is not a discovery result record; replay posture broken", recordRef))
	}
	ref := store.RecordRef{Class: parts[0], ID: parts[1]}
	record, err := retrieveVisible[gen.DiscoveryResultRecords](st, vis, ref)
	if err != nil {
		return nil, err
	}
	outcome := &discovery.Outcome{
		Request:          record.Id,
		RecordRef:        ref.String(),
		ScopeClasses:     scopeBasisClasses(record.Provenance),
		Results:          len(record.ResultReferences),
		ResultRefs:       resultRefLines(record.ResultReferences),
		VisibilityDenied: provenanceInt(record.VisibilityContext, "", "denials"),
	}
	// A content-free denial record carries its denial statement in the
	// Visibility Context (`denial:`); the denial posture of record is
	// reconstructed from the record alone.
	if reason, ok := record.VisibilityContext["denial"].(string); ok {
		outcome.Denial = true
		outcome.DenialReason = reason
	}
	return outcome, nil
}

// scopeBasisClasses reads the scope classes of record from the provenance
// mapping.
func scopeBasisClasses(provenance map[string]any) []string {
	sb, ok := provenance["Scope Basis"].(map[string]any)
	if !ok {
		return nil
	}
	raw, ok := sb["classes"].([]any)
	if !ok {
		return nil
	}
	var out []string
	for _, c := range raw {
		if s, ok := c.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// provenanceInt reads an integer value from a provenance mapping, optionally
// nested one level.
func provenanceInt(m map[string]any, outer, key string) int {
	if m == nil {
		return 0
	}
	src := m
	if outer != "" {
		nested, ok := m[outer].(map[string]any)
		if !ok {
			return 0
		}
		src = nested
	}
	switch v := src[key].(type) {
	case int:
		return v
	case float64:
		return int(v)
	default:
		return 0
	}
}

// resultRefLines renders the record's result references as canonical
// Class/ID lines.
func resultRefLines(refs []gen.RecordReference) []string {
	var out []string
	for _, r := range refs {
		out = append(out, store.RecordRef{Class: r.TargetClass, ID: r.Identifier}.String())
	}
	return out
}

// ExplainSession is the discovery explanation surface of record (G-8,
// PF-EV-1): the persisted discovery record is retrieved, revalidated and its
// explanation reconstructed deterministically from the record's own content
// — scope, governance admissions and content-free denials, results, ordering
// digest, materialisation posture — with the VR-4 version attribution of
// record. The explanation never rewrites the record: it reconstructs why the
// results exist, from the record alone.
type ExplainSession struct {
	SessionID string
	Record    gen.DiscoveryResultRecords
	Ref       store.RecordRef

	// Render data reconstructed from the record's own content — no
	// outcome-only field is promised, only what the record carries.
	ScopeClasses []string
	Enumerated   int
	Results      int
	Admissions   int
	Denials      int
	Denied       bool
	DenialReason string
	Discipline   string
	Authority    string
	Materialises string
}

// Explain retrieves and reconstructs the explanation of one discovery
// session record.
func Explain(st store.Store, vis *VisibilitySession, sessionID string) (*ExplainSession, error) {
	const op = "explain"
	if sessionID == "" {
		return nil, newError(op, CodeInvalidQuery, "a declared session identity is required — explanation never defaults its session")
	}
	ref := store.RecordRef{Class: "FD-DISCOVERY-RESULT-RECORDS", ID: sessionID}
	record, err := retrieveVisible[gen.DiscoveryResultRecords](st, vis, ref)
	if err != nil {
		return nil, err
	}
	s := &ExplainSession{
		SessionID:    sessionID,
		Record:       record,
		Ref:          ref,
		ScopeClasses: scopeBasisClasses(record.Provenance),
		Enumerated:   provenanceInt(record.Provenance, "Scope Basis", "enumerated"),
		Results:      len(record.ResultReferences),
		Admissions:   provenanceInt(record.VisibilityContext, "", "admissions"),
		Denials:      provenanceInt(record.VisibilityContext, "", "denials"),
		Materialises: record.MaterialisationPolicy,
	}
	if record.VisibilityContext != nil {
		s.Discipline, _ = record.VisibilityContext["discipline"].(string)
		s.Authority, _ = record.VisibilityContext["authority"].(string)
		if reason, ok := record.VisibilityContext["denial"].(string); ok {
			s.Denied = true
			s.DenialReason = reason
		}
	}
	return s, nil
}
