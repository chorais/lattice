// The pathfinder command — the Pathfinder discovery-stewardship service
// surface of record (AUTHORITY-ECOS-F-17-WS-G-PATHFINDER-REALISATION-01,
// realising G-1..G-9 of WSG-Service-Realisation-P2).
//
// This command is pure wiring over the internal/pathfinder package, which
// itself composes only over the accepted runtime instruments: the DM-1
// discovery chain (internal/addressing), the B-7 visibility evaluation at
// access (internal/behaviour + internal/semantic), the certified store
// contract and the generated contract layer. No discovery, traversal,
// membership or explanation semantics are defined here.
//
// Every input is declared and fail-closed: identities, scopes, seeds, depth
// bounds, collection boundaries, type filters, perspectives, questions and
// confidence bases are consumed exactly as declared — nothing is defaulted,
// widened or repaired except where an explicit, disclosed default is part of
// the surface of record (explore's depth default of two; discover's
// timestamp-derived identity and realised scope default, both disclosed).
// Failures render the typed Pathfinder error contract (PF-E100..PF-E109):
// silent failure is prohibited. A discovery, traversal or exploration that
// finds nothing is a valid completion (PF-NR1..PF-NR4), never a failure.
//
// Exit discipline: typed refusals exit 1, definitive outcomes exit 0, usage
// errors exit 2.
package main

import (
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/chorais/lattice/internal/operator"
	"github.com/chorais/lattice/internal/pathfinder"
	"github.com/chorais/lattice/internal/store"
)

// runPathfinder dispatches the pathfinder subcommands.
func runPathfinder(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return pathfinderUsage(stderr)
	}
	switch args[0] {
	case "discover":
		return runPathfinderDiscover(args[1:], stdout, stderr)
	case "traverse":
		return runPathfinderTraverse(args[1:], stdout, stderr)
	case "explore":
		return runPathfinderExplore(args[1:], stdout, stderr)
	case "collections":
		return runPathfinderCollections(args[1:], stdout, stderr)
	case "relationships":
		return runPathfinderRelationships(args[1:], stdout, stderr)
	case "explain":
		return runPathfinderExplain(args[1:], stdout, stderr)
	case "differential":
		return runPathfinderDifferential(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "LATTICE: FAIL (usage) — unknown pathfinder subcommand %q\n", args[0])
		return pathfinderUsage(stderr)
	}
}

// pathfinderVersions renders the version-identity disclosure line of record
// (VR-1..VR-4): every surface records which version generated the answer.
func pathfinderVersions() string {
	return fmt.Sprintf("versions: discovery %s · runtime %s · traversal %s · relationship interpretation %s · scope %s · explanation %s (register revision %d)",
		pathfinder.DiscoveryVersion, pathfinder.RuntimeVersion, pathfinder.TraversalVersion,
		pathfinder.RelationshipInterpretationVersion, pathfinder.ScopeVersion, pathfinder.ExplanationVersion,
		pathfinder.RegisterRevision)
}

// renderPathfinderFailure renders a Pathfinder failure fail-closed: typed
// errors through the error contract of record, everything else labelled.
func renderPathfinderFailure(stderr io.Writer, op string, err error) int {
	if pe, ok := err.(*pathfinder.Error); ok {
		fmt.Fprintf(stderr, "%s\n", pe.Error())
		return 1
	}
	fmt.Fprintf(stderr, "PATHFINDER: FAIL (%s): %v\n", op, err)
	return 1
}

// openPathfinderSession opens the estate through the operator session of
// record and constructs the shared B-7 visibility session. The close
// discipline rides the operator session of record, never the bare store.
func openPathfinderSession(providerFlag, locationFlag, configPath string) (*operator.Session, *pathfinder.VisibilitySession, error) {
	sess, err := openOperatorSession(providerFlag, locationFlag, configPath)
	if err != nil {
		return nil, nil, err
	}
	vis, err := pathfinder.NewVisibilitySession()
	if err != nil {
		sess.Close()
		return nil, nil, err
	}
	return sess, vis, nil
}

// runPathfinderDiscover realises pathfinder discover (G-4 goal-oriented
// discovery, G-5 membership-level collection constraint): the governed DM-1
// chain produces the candidate set of record; Pathfinder adds the disclosed
// membership narrowing and deterministic goal ranking.
func runPathfinderDiscover(args []string, stdout, stderr io.Writer) int {
	fsFlags := flag.NewFlagSet("pathfinder discover", flag.ContinueOnError)
	fsFlags.SetOutput(stderr)
	provider := fsFlags.String("provider", "", "provider designation of the declared estate")
	location := fsFlags.String("location", "", "filesystem storage root of the declared estate")
	config := fsFlags.String("config", "", "provider configuration path")
	id := fsFlags.String("id", "", "declared discovery identity (the discovery record identity, verbatim; timestamp-derived and disclosed when defaulted)")
	scope := fsFlags.String("scope", "", "comma-separated declared scope classes (realised discovery scope members only; the realised scope is declared and disclosed when undeclared)")
	goal := fsFlags.String("goal", "", "declared reasoning goal (candidates are ranked by goal relevance, never filtered)")
	collection := fsFlags.String("collection", "", "declared membership-level collection constraint (PF-SV-1, G-5) — narrows the governed candidate set to the collection's declared members; a membership constraint over the chain result, distinct from lattice discover's DM-8 class collection filter")
	if err := fsFlags.Parse(args); err != nil {
		return 2
	}
	if *provider == "" || *location == "" {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage): pathfinder discover requires -provider and -location")
		return 2
	}
	sess, vis, err := openPathfinderSession(*provider, *location, *config)
	if err != nil {
		return renderPathfinderFailure(stderr, "discover", err)
	}
	defer sess.Close()
	st, res := sess.Store, sess.Resolver

	requestID := *id
	defaulted := false
	if requestID == "" {
		requestID = fmt.Sprintf("pf-discover-%s", time.Now().UTC().Format("20060102T150405.000000000"))
		defaulted = true
	}
	scopeClasses := splitCommaList(*scope)
	scopeDefaulted := false
	if len(scopeClasses) == 0 {
		scopeClasses = append([]string(nil), pathfinder.EnumerationScope()...)
		scopeDefaulted = true
	}

	fmt.Fprintf(stdout, "PATHFINDER: DISCOVER\n%s\n", pathfinderVersions())
	if defaulted {
		fmt.Fprintf(stdout, "PATHFINDER: discovery identity defaulted (timestamp-derived, unique per execution, disclosed): %s\n", requestID)
	}
	if scopeDefaulted {
		fmt.Fprintf(stdout, "PATHFINDER: scope defaulted (disclosed, never silent) to the realised discovery scope of record: %s\n", strings.Join(scopeClasses, ", "))
	}
	if *collection != "" {
		fmt.Fprintf(stdout, "PATHFINDER: membership constraint (PF-SV-1, G-5): collection %s — the governed candidate set narrows to the collection's declared members; a membership constraint over the chain result, distinct from lattice discover's DM-8 class collection filter\n", *collection)
	}
	if *goal != "" {
		fmt.Fprintf(stdout, "PATHFINDER: goal declared: %q — candidates are ranked by goal relevance over the FA-ASSERTION statement surface, never filtered\n", *goal)
	}

	out, err := pathfinder.Discover(st, vis, res, pathfinder.DiscoverRequest{
		RequestID:    requestID,
		Scope:        scopeClasses,
		Goal:         *goal,
		CollectionID: *collection,
	})
	if err != nil {
		return renderPathfinderFailure(stderr, "discover", err)
	}

	fmt.Fprint(stdout, out.Trace.Render())
	if out.Denial {
		fmt.Fprintf(stdout, "PATHFINDER: DISCOVERY DENIED (content-free, ADR-0126 posture): %s\n", out.DenialReason)
		return 0
	}
	if len(out.DeniedRefs) > 0 {
		fmt.Fprintf(stdout, "denied at access (B-7; counted content-free): %d\n", len(out.DeniedRefs))
		for _, d := range out.DeniedRefs {
			fmt.Fprintf(stdout, "  - %s\n", d)
		}
	}
	if len(out.Excluded) > 0 {
		fmt.Fprintf(stdout, "excluded by the declared membership constraint (curation disclosure, never a denial): %d\n", len(out.Excluded))
		for _, e := range out.Excluded {
			fmt.Fprintf(stdout, "  - %s\n", e)
		}
	}
	if out.NoResults {
		fmt.Fprintf(stdout, "PF-NR1 NO RESULTS — a valid completion, never a failure: search completed, no matching results\n")
		fmt.Fprintf(stdout, "search explanation: %s\n", out.SearchExplanation)
		fmt.Fprint(stdout, "PATHFINDER: DONE (discovery executed; no-result posture is definitive)\n")
		return 0
	}
	fmt.Fprintf(stdout, "ranked candidates: %d (goal tokens of record: %s)\n", len(out.Ranked), strings.Join(out.GoalVocabulary, ", "))
	for i, c := range out.Ranked {
		fmt.Fprintf(stdout, "  rank [%d] %s score=%d\n", i, c.Ref.String(), c.Score)
		if c.Surface != "" {
			fmt.Fprintf(stdout, "    surface evidence: %s\n", c.Surface)
		}
	}
	fmt.Fprint(stdout, "PATHFINDER: DONE (governed discovery executed; ranked, narrowed, disclosed)\n")
	return 0
}

// runPathfinderTraverse realises pathfinder traverse (G-2 relationship
// traversal): depth-bounded deterministic breadth-first expansion over
// admissible FA-RELATIONSHIP participants.
func runPathfinderTraverse(args []string, stdout, stderr io.Writer) int {
	fsFlags := flag.NewFlagSet("pathfinder traverse", flag.ContinueOnError)
	fsFlags.SetOutput(stderr)
	provider := fsFlags.String("provider", "", "provider designation of the declared estate")
	location := fsFlags.String("location", "", "filesystem storage root of the declared estate")
	config := fsFlags.String("config", "", "provider configuration path")
	from := fsFlags.String("from", "", "declared start node (FA-ASSERTION or FA-ENGRAM identifier)")
	depth := fsFlags.Int("depth", 0, "declared depth bound (required, 1..8; unbounded traversal is refused by design)")
	types := fsFlags.String("type", "", "comma-separated declared relationship-type filter (participation-vocabulary values)")
	collection := fsFlags.String("collection", "", "declared membership boundary (PF-SV-1): traversal narrows to the collection's declared members, never widens")
	if err := fsFlags.Parse(args); err != nil {
		return 2
	}
	if *provider == "" || *location == "" {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage): pathfinder traverse requires -provider and -location")
		return 2
	}
	sess, vis, err := openPathfinderSession(*provider, *location, *config)
	if err != nil {
		return renderPathfinderFailure(stderr, "traverse", err)
	}
	defer sess.Close()
	st := sess.Store

	fmt.Fprintf(stdout, "PATHFINDER: TRAVERSE\n%s\n", pathfinderVersions())
	out, err := pathfinder.Traverse(st, vis, pathfinder.TraversalRequest{
		StartID:      *from,
		Depth:        *depth,
		Types:        splitCommaList(*types),
		CollectionID: *collection,
	})
	if err != nil {
		return renderPathfinderFailure(stderr, "traverse", err)
	}
	fmt.Fprintf(stdout, "start: %s · depth bound: %d (bound of record %d)\n", out.Start.String(), out.Depth, pathfinder.MaxTraversalDepth)
	if len(out.Types) > 0 {
		fmt.Fprintf(stdout, "relationship-type filter: %s\n", strings.Join(out.Types, ", "))
	}
	if out.Collection != "" {
		fmt.Fprintf(stdout, "membership boundary: %s (PF-SV-1)\n", out.Collection)
	}
	if len(out.Denied) > 0 {
		fmt.Fprintf(stdout, "denied relationship records (B-7; counted content-free, never traversed): %d\n", len(out.Denied))
		for _, d := range out.Denied {
			fmt.Fprintf(stdout, "  - %s\n", d)
		}
	}
	if len(out.Uncharted) > 0 {
		fmt.Fprintf(stdout, "uncharted relationship records (no chartered ACCESS surface; consumed under their own B-3 instruments, disclosed, never silent): %d\n", len(out.Uncharted))
		for _, u := range out.Uncharted {
			fmt.Fprintf(stdout, "  - %s\n", u)
		}
	}
	if len(out.Hops) == 0 {
		fmt.Fprintf(stdout, "PF-NR2 NO TRAVERSAL PATHS — a valid completion, never a failure: no admissible hop exists from the start node\n")
	} else {
		fmt.Fprintf(stdout, "traversal hops: %d (deterministic order)\n", len(out.Hops))
		for i, h := range out.Hops {
			fmt.Fprintf(stdout, "  hop [%d] via %s: %s to %s\n    reason: %s\n", i, h.Relationship.String(), h.From.String(), h.To.String(), h.Reason)
		}
	}
	if len(out.Discarded) > 0 {
		fmt.Fprintf(stdout, "discarded hop candidates (disclosed with reasons — traversal explains continuation and termination with equal rigour): %d\n", len(out.Discarded))
		for _, d := range out.Discarded {
			if d.To.Class != "" {
				fmt.Fprintf(stdout, "  - via %s: %s to %s — %s\n", d.Relationship.String(), d.From.String(), d.To.String(), d.Reason)
			} else {
				fmt.Fprintf(stdout, "  - via %s from %s — %s\n", d.Relationship.String(), d.From.String(), d.Reason)
			}
		}
	}
	if out.DeadEnd {
		fmt.Fprintf(stdout, "end state: DEAD END — the frontier stopped growing before the declared depth was exhausted (valid completion, PF-NR3)\n")
	} else if out.DepthBound {
		fmt.Fprintf(stdout, "end state: DEPTH BOUND REACHED — the declared depth bound was exhausted\n")
	}
	fmt.Fprintf(stdout, "visited: %s\n", renderRefs(out.Visited))
	fmt.Fprint(stdout, "PATHFINDER: DONE (traversal executed; every hop and every rejection disclosed)\n")
	return 0
}

// runPathfinderExplore realises pathfinder explore: the open-ended posture
// over the traversal engine of record. The depth default of two is
// disclosed, never silent.
func runPathfinderExplore(args []string, stdout, stderr io.Writer) int {
	fsFlags := flag.NewFlagSet("pathfinder explore", flag.ContinueOnError)
	fsFlags.SetOutput(stderr)
	provider := fsFlags.String("provider", "", "provider designation of the declared estate")
	location := fsFlags.String("location", "", "filesystem storage root of the declared estate")
	config := fsFlags.String("config", "", "provider configuration path")
	seed := fsFlags.String("seed", "", "declared seed concept (FA-ASSERTION or FA-ENGRAM identifier)")
	depth := fsFlags.Int("depth", 0, "declared depth bound (0 declares the disclosed default of 2)")
	types := fsFlags.String("type", "", "comma-separated declared relationship-type filter (participation-vocabulary values)")
	collection := fsFlags.String("collection", "", "declared membership boundary (PF-SV-1)")
	if err := fsFlags.Parse(args); err != nil {
		return 2
	}
	if *provider == "" || *location == "" {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage): pathfinder explore requires -provider and -location")
		return 2
	}
	sess, vis, err := openPathfinderSession(*provider, *location, *config)
	if err != nil {
		return renderPathfinderFailure(stderr, "explore", err)
	}
	defer sess.Close()
	st := sess.Store

	fmt.Fprintf(stdout, "PATHFINDER: EXPLORE\n%s\n", pathfinderVersions())
	out, err := pathfinder.Explore(st, vis, pathfinder.ExploreRequest{
		SeedID:       *seed,
		Depth:        *depth,
		Types:        splitCommaList(*types),
		CollectionID: *collection,
	})
	if err != nil {
		return renderPathfinderFailure(stderr, "explore", err)
	}
	fmt.Fprintf(stdout, "seed: %s · depth bound: %d", out.Seed.String(), out.Depth)
	if out.DepthDefaulted {
		fmt.Fprintf(stdout, " (depth defaulted to %d — disclosed, never silent)", pathfinder.DefaultExploreDepth)
	}
	fmt.Fprint(stdout, "\n")
	if out.Collection != "" {
		fmt.Fprintf(stdout, "membership boundary: %s (PF-SV-1)\n", out.Collection)
	}
	t := out.Traversal
	if len(t.Denied) > 0 {
		fmt.Fprintf(stdout, "denied relationship records (B-7; counted content-free, never traversed): %d\n", len(t.Denied))
		for _, d := range t.Denied {
			fmt.Fprintf(stdout, "  - %s\n", d)
		}
	}
	if len(t.Uncharted) > 0 {
		fmt.Fprintf(stdout, "uncharted relationship records (no chartered ACCESS surface; consumed under their own B-3 instruments, disclosed, never silent): %d\n", len(t.Uncharted))
		for _, u := range t.Uncharted {
			fmt.Fprintf(stdout, "  - %s\n", u)
		}
	}
	var discovered []string
	firstHop := map[string]pathfinder.Hop{}
	for _, h := range t.Hops {
		key := h.To.String()
		if _, ok := firstHop[key]; !ok {
			firstHop[key] = h
		}
	}
	for _, v := range t.Visited {
		if v.String() == out.Seed.String() {
			continue
		}
		discovered = append(discovered, v.String())
	}
	if len(discovered) == 0 {
		fmt.Fprintf(stdout, "PF-NR3 NOTHING DISCOVERED — a valid completion, never a failure: no admissible expansion exists from the seed\n")
	} else {
		fmt.Fprintf(stdout, "discovered nodes: %d (excluding the seed; deterministic order)\n", len(discovered))
		for i, d := range discovered {
			h, ok := firstHop[d]
			if ok {
				fmt.Fprintf(stdout, "  node [%d] %s — discovered via %s\n    reasoning: %s\n", i, d, h.Relationship.String(), h.Reason)
			} else {
				fmt.Fprintf(stdout, "  node [%d] %s\n", i, d)
			}
		}
	}
	if len(t.Discarded) > 0 {
		fmt.Fprintf(stdout, "exploration reasoning — expansions not taken (disclosed): %d\n", len(t.Discarded))
		for _, d := range t.Discarded {
			if d.To.Class != "" {
				fmt.Fprintf(stdout, "  - via %s: %s to %s — %s\n", d.Relationship.String(), d.From.String(), d.To.String(), d.Reason)
			} else {
				fmt.Fprintf(stdout, "  - via %s from %s — %s\n", d.Relationship.String(), d.From.String(), d.Reason)
			}
		}
	}
	if t.DeadEnd {
		fmt.Fprintf(stdout, "exploration end state: DEAD END — the frontier stopped growing before the declared depth was exhausted (valid completion, PF-NR3)\n")
	} else if t.DepthBound {
		fmt.Fprintf(stdout, "exploration end state: DEPTH BOUND REACHED\n")
	}
	fmt.Fprint(stdout, "PATHFINDER: DONE (exploration executed; every discovery and every non-discovery explained)\n")
	return 0
}

// runPathfinderCollections realises pathfinder collections (G-5
// membership-level collection constraints): the estate's determined
// collections and their validated membership references.
func runPathfinderCollections(args []string, stdout, stderr io.Writer) int {
	fsFlags := flag.NewFlagSet("pathfinder collections", flag.ContinueOnError)
	fsFlags.SetOutput(stderr)
	provider := fsFlags.String("provider", "", "provider designation of the declared estate")
	location := fsFlags.String("location", "", "filesystem storage root of the declared estate")
	config := fsFlags.String("config", "", "provider configuration path")
	if err := fsFlags.Parse(args); err != nil {
		return 2
	}
	if *provider == "" || *location == "" {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage): pathfinder collections requires -provider and -location")
		return 2
	}
	sess, vis, err := openPathfinderSession(*provider, *location, *config)
	if err != nil {
		return renderPathfinderFailure(stderr, "collections", err)
	}
	defer sess.Close()
	st := sess.Store

	fmt.Fprintf(stdout, "PATHFINDER: COLLECTIONS\n%s\n", pathfinderVersions())
	out, err := pathfinder.ListCollections(st, vis)
	if err != nil {
		return renderPathfinderFailure(stderr, "collections", err)
	}
	if vis.Denied() > 0 {
		fmt.Fprintf(stdout, "denied collections (B-7; counted content-free, excluded from the listing): %d\n", vis.Denied())
	}
	fmt.Fprintf(stdout, "collections determined: %d\n", len(out))
	for _, c := range out {
		fmt.Fprintf(stdout, "collection %s\n", c.Ref.String())
		fmt.Fprintf(stdout, "  members: %d (PF-SV-1 membership determination; member classes FA-ASSERTION, FA-RELATIONSHIP, FA-ENGRAM)\n", len(c.Members))
		for _, m := range c.Members {
			fmt.Fprintf(stdout, "    member %s (%s)\n", m.Ref().String(), m.MembershipType)
		}
	}
	if len(out) == 0 && vis.Denied() == 0 {
		fmt.Fprintf(stdout, "PF-NR4 NO COLLECTIONS DETERMINED — a valid completion, never a failure: the estate declares no visible collection\n")
	}
	fmt.Fprint(stdout, "PATHFINDER: DONE (collections enumerated and their membership determined, fail-closed)\n")
	return 0
}

// runPathfinderRelationships realises pathfinder relationships (G-3
// participation vocabulary): the declared node's relationship survey, grouped
// by canonical participation-vocabulary type, outside-vocabulary types
// reported and never traversed.
func runPathfinderRelationships(args []string, stdout, stderr io.Writer) int {
	fsFlags := flag.NewFlagSet("pathfinder relationships", flag.ContinueOnError)
	fsFlags.SetOutput(stderr)
	provider := fsFlags.String("provider", "", "provider designation of the declared estate")
	location := fsFlags.String("location", "", "filesystem storage root of the declared estate")
	config := fsFlags.String("config", "", "provider configuration path")
	target := fsFlags.String("target", "", "declared target node (FA-ASSERTION or FA-ENGRAM identifier)")
	types := fsFlags.String("type", "", "comma-separated declared relationship-type filter (participation-vocabulary values)")
	if err := fsFlags.Parse(args); err != nil {
		return 2
	}
	if *provider == "" || *location == "" {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage): pathfinder relationships requires -provider and -location")
		return 2
	}
	sess, vis, err := openPathfinderSession(*provider, *location, *config)
	if err != nil {
		return renderPathfinderFailure(stderr, "relationships", err)
	}
	defer sess.Close()
	st := sess.Store

	fmt.Fprintf(stdout, "PATHFINDER: RELATIONSHIPS\n%s\n", pathfinderVersions())
	out, err := pathfinder.SurveyRelationships(st, vis, *target, splitCommaList(*types))
	if err != nil {
		return renderPathfinderFailure(stderr, "relationships", err)
	}
	fmt.Fprintf(stdout, "target: %s\n", out.Target.String())
	fmt.Fprintf(stdout, "participation vocabulary of record (%s): %s\n", pathfinder.RelationshipInterpretationVersion, strings.Join(pathfinder.ParticipationVocabulary, ", "))
	fmt.Fprintf(stdout, "relationships involving the target: %d · shown after the declared filter: %d\n", out.TotalCount, out.ShownCount)
	if len(out.Denied) > 0 {
		fmt.Fprintf(stdout, "denied relationship records (B-7; counted content-free): %d\n", len(out.Denied))
		for _, d := range out.Denied {
			fmt.Fprintf(stdout, "  - %s\n", d)
		}
	}
	if len(out.Uncharted) > 0 {
		fmt.Fprintf(stdout, "uncharted relationship records (no chartered ACCESS surface; consumed under their own B-3 instruments, disclosed, never silent): %d\n", len(out.Uncharted))
		for _, u := range out.Uncharted {
			fmt.Fprintf(stdout, "  - %s\n", u)
		}
	}
	if out.ShownCount == 0 {
		fmt.Fprintf(stdout, "PF-NR4 NO RELATIONSHIP MATCHES — a valid completion, never a failure: no visible relationship involves the target under the declared filter\n")
	}
	for _, g := range out.Groups {
		if g.Outside {
			fmt.Fprintf(stdout, "type %s (OUTSIDE the participation vocabulary of record — reported, never traversed, PF-RIV-1):\n", g.Type)
		} else {
			fmt.Fprintf(stdout, "type %s:\n", g.Type)
		}
		for _, r := range g.Relationships {
			fmt.Fprintf(stdout, "  - %s role: %s\n    explanation: %s\n", r.Ref.String(), r.Role, r.Explanation)
		}
	}
	fmt.Fprint(stdout, "PATHFINDER: DONE (relationship survey executed; every relationship explained)\n")
	return 0
}

// runPathfinderExplain realises pathfinder explain (G-8 discovery
// explanation surface, PF-EV-1): the discovery session's explanation
// reconstructed deterministically from the persisted record of record alone,
// with the VR-4 version attribution.
func runPathfinderExplain(args []string, stdout, stderr io.Writer) int {
	fsFlags := flag.NewFlagSet("pathfinder explain", flag.ContinueOnError)
	fsFlags.SetOutput(stderr)
	provider := fsFlags.String("provider", "", "provider designation of the declared estate")
	location := fsFlags.String("location", "", "filesystem storage root of the declared estate")
	config := fsFlags.String("config", "", "provider configuration path")
	session := fsFlags.String("session", "", "declared discovery session identity (the FD-DISCOVERY-RESULT-RECORDS identity, verbatim)")
	if err := fsFlags.Parse(args); err != nil {
		return 2
	}
	if *provider == "" || *location == "" {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage): pathfinder explain requires -provider and -location")
		return 2
	}
	sess, vis, err := openPathfinderSession(*provider, *location, *config)
	if err != nil {
		return renderPathfinderFailure(stderr, "explain", err)
	}
	defer sess.Close()
	st := sess.Store

	fmt.Fprintf(stdout, "PATHFINDER: EXPLAIN (%s — the explanation version that generated this answer, VR-4)\n%s\n", pathfinder.ExplanationVersion, pathfinderVersions())
	out, err := pathfinder.Explain(st, vis, *session)
	if err != nil {
		return renderPathfinderFailure(stderr, "explain", err)
	}
	fmt.Fprintf(stdout, "session: %s\n", out.SessionID)
	fmt.Fprintf(stdout, "record of record: %s (explanation reconstructed from the record alone; the record is never rewritten)\n", out.Ref.String())
	if out.Denied {
		fmt.Fprintf(stdout, "denial posture: DENIED (content-free, ADR-0126)\n  denial reason: %s\n", out.DenialReason)
	}
	fmt.Fprintf(stdout, "discipline: %s · authority: %s\n", out.Discipline, out.Authority)
	if len(out.ScopeClasses) > 0 {
		fmt.Fprintf(stdout, "scope classes of record: %s\n", strings.Join(out.ScopeClasses, ", "))
	}
	fmt.Fprintf(stdout, "enumerated: %d · admissions: %d · denials: %d (content-free)\n", out.Enumerated, out.Admissions, out.Denials)
	fmt.Fprintf(stdout, "materialisation policy: %s\n", out.Materialises)
	if rl := out.Record.RequestLinkage; rl != nil {
		fmt.Fprintf(stdout, "request linkage: %s/%s\n", rl.TargetClass, rl.Identifier)
	}
	if rs := out.Record.RankingStrategy; rs != nil {
		fmt.Fprintf(stdout, "ranking strategy: %s/%s\n", rs.TargetClass, rs.Identifier)
	}
	fmt.Fprintf(stdout, "results: %d\n", out.Results)
	for i, r := range out.Record.ResultReferences {
		fmt.Fprintf(stdout, "  result [%d] %s/%s\n", i, r.TargetClass, r.Identifier)
	}
	fmt.Fprint(stdout, "PATHFINDER: DONE (explanation of record reconstructed; the session is replayable from this record)\n")
	return 0
}

// runPathfinderDifferential realises the influence-validation differential
// of record (PF-DI1/PF-DI2, PF-RI1/PF-RI2): two candidate-formation arms
// executed over identical declared inputs — the candidate set is the only
// variable — with understanding formed per arm through the identical
// understanding-formation chain, and every evidence class classified from
// the executed digests only. No silent influence claim exists (AC-PFR-13).
func runPathfinderDifferential(args []string, stdout, stderr io.Writer) int {
	fsFlags := flag.NewFlagSet("pathfinder differential", flag.ContinueOnError)
	fsFlags.SetOutput(stderr)
	provider := fsFlags.String("provider", "", "provider designation of the declared estate")
	location := fsFlags.String("location", "", "filesystem storage root of the declared estate")
	config := fsFlags.String("config", "", "provider configuration path")
	id := fsFlags.String("id", "", "declared differential identity (REQUIRED, never defaulted — the discovery-enabled arm's discovery record identity, verbatim; replay byte-identity depends on it)")
	kind := fsFlags.String("kind", "", "declared differential kind: discovery or relationship (required)")
	perspective := fsFlags.String("perspective", "", "declared perspective of record (FA-PERSPECTIVE identifier; identical across arms)")
	lenses := fsFlags.String("lenses", "", "comma-separated declared lens chain (identical across arms; empty declares the empty-chain Serial posture)")
	question := fsFlags.String("question", "", "declared reasoning question (identical across arms)")
	confidence := fsFlags.String("confidence", "", "comma-separated declared canonical confidence basis (identical across arms)")
	if err := fsFlags.Parse(args); err != nil {
		return 2
	}
	if *provider == "" || *location == "" || *id == "" || *kind == "" || *perspective == "" || *question == "" || *confidence == "" {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage): pathfinder differential requires -provider, -location, -id (never defaulted — replay byte-identity), -kind (discovery|relationship), -perspective, -question and -confidence — every execution input is declared, never defaulted")
		return 2
	}
	if *kind != "discovery" && *kind != "relationship" {
		fmt.Fprintf(stderr, "LATTICE: FAIL (usage): pathfinder differential -kind must be discovery or relationship; %q declared\n", *kind)
		return 2
	}
	confidenceBasis := splitCommaList(*confidence)
	for _, c := range confidenceBasis {
		if !trimConfidence(c) {
			fmt.Fprintf(stderr, "LATTICE: FAIL (pathfinder differential): declared confidence basis entry %q is not a declared canonical confidence value\n", c)
			return 1
		}
	}
	sess, vis, err := openPathfinderSession(*provider, *location, *config)
	if err != nil {
		return renderPathfinderFailure(stderr, "differential", err)
	}
	defer sess.Close()
	st, res := sess.Store, sess.Resolver

	lensIDs := splitCommaList(*lenses)

	fmt.Fprintf(stdout, "PATHFINDER: DIFFERENTIAL (kind: %s)\n%s\n", *kind, pathfinderVersions())
	fmt.Fprintf(stdout, "declared differential identity: %s (never defaulted — replay byte-identity)\n", *id)
	fmt.Fprintf(stdout, "declared inputs (identical across arms; the candidate set is the only variable): perspective %s · lenses %s · question %q · confidence basis %s\n",
		*perspective, strings.Join(lensIDs, ", "), *question, strings.Join(confidenceBasis, ", "))
	fmt.Fprintf(stdout, "candidate digest discipline: SHA-256 over canonical Class/ID candidate lines\n")

	var armA, armB *pathfinder.ArmOutcome
	switch *kind {
	case "discovery":
		fmt.Fprintf(stdout, "\n— ARM PF-DI1 (discovery blind)\n")
		armA, err = pathfinder.DiscoveryBlindArm(st, vis)
		if err != nil {
			return renderPathfinderFailure(stderr, "differential", err)
		}
		fmt.Fprintf(stdout, "\n— ARM PF-DI2 (discovery enabled)\n")
		armB, err = pathfinder.DiscoveryEnabledArm(st, vis, res, *id)
		if err != nil {
			return renderPathfinderFailure(stderr, "differential", err)
		}
	case "relationship":
		fmt.Fprintf(stdout, "\n— ARM PF-RI1 (relationship blind)\n")
		armA, err = pathfinder.RelationshipBlindArm(st, vis)
		if err != nil {
			return renderPathfinderFailure(stderr, "differential", err)
		}
		fmt.Fprintf(stdout, "\n— ARM PF-RI2 (relationship aware)\n")
		armB, err = pathfinder.RelationshipAwareArm(st, vis)
		if err != nil {
			return renderPathfinderFailure(stderr, "differential", err)
		}
	}
	for _, arm := range []*pathfinder.ArmOutcome{armA, armB} {
		renderArm(stdout, arm)
	}

	// — Understanding formation per arm: the identical understanding-
	// formation chain over each arm's candidate corpus (the only variable).
	resA := renderArmUnderstanding(stdout, st, *perspective, lensIDs, *question, confidenceBasis, armA)
	resB := renderArmUnderstanding(stdout, st, *perspective, lensIDs, *question, confidenceBasis, armB)

	// — Evidence classes, classified from the executed digests only.
	fmt.Fprintf(stdout, "\n— EVIDENCE CLASS: CANDIDATE FORMATION\n")
	fmt.Fprintf(stdout, "%s candidate digest: %s\n", armA.Name, armA.Digest)
	fmt.Fprintf(stdout, "%s candidate digest: %s\n", armB.Name, armB.Digest)
	if armA.Digest == armB.Digest {
		fmt.Fprintf(stdout, "classification: NO DIFFERENTIAL OBSERVED — the arms formed identical candidate sets (evidence-backed: computed from the executed arms only)\n")
	} else {
		fmt.Fprintf(stdout, "classification: DIFFERENTIAL OBSERVED — the arms formed different candidate sets (evidence-backed: computed from the executed arms only)\n")
	}
	fmt.Fprintf(stdout, "\n— EVIDENCE CLASS: UNDERSTANDING QUALITY\n")
	if resA == "" || resB == "" {
		fmt.Fprintf(stdout, "classification: NOT ESTABLISHED — understanding was not formed on at least one arm (an arm with no candidates forms no understanding); no influence claim is rendered\n")
	} else {
		fmt.Fprintf(stdout, "%s result digest: %s\n", armA.Name, resA)
		fmt.Fprintf(stdout, "%s result digest: %s\n", armB.Name, resB)
		if resA == resB {
			fmt.Fprintf(stdout, "classification: NO DIFFERENTIAL OBSERVED — identical understanding results over identical declared inputs (evidence-backed)\n")
		} else {
			fmt.Fprintf(stdout, "classification: DIFFERENTIAL OBSERVED — different understanding results over identical declared inputs (evidence-backed)\n")
		}
	}
	fmt.Fprintf(stdout, "\n— EVIDENCE CLASS: GOVERNANCE VISIBILITY\n")
	if *kind == "discovery" {
		if armB.DiscoveryRecord != "" {
			fmt.Fprintf(stdout, "structural posture of record: the discovery-enabled arm persists its governed discovery record (%s); the blind arm persists nothing — a structural consequence of the arm designs, never itself an influence finding\n", armB.DiscoveryRecord)
		} else {
			fmt.Fprintf(stdout, "structural posture of record: neither arm persisted governed evidence this execution\n")
		}
	} else {
		fmt.Fprintf(stdout, "structural posture of record: neither arm persists governed evidence; relationship awareness is exercised read-only over the estate\n")
	}
	fmt.Fprintf(stdout, "\n— INFLUENCE CLASSIFICATION OF RECORD\n")
	if resA == "" || resB == "" {
		fmt.Fprintf(stdout, "%s influence: NOT ESTABLISHED — no understanding-quality evidence exists this execution; no influence claim is rendered (AC-PFR-13)\n", strings.ToUpper(*kind))
	} else if resA != resB {
		fmt.Fprintf(stdout, "%s influence: DEMONSTRATED VIA UNDERSTANDING QUALITY — the understanding results differ over identical declared inputs, with the candidate set as the only variable (criteria of record: influence is demonstrated only through the understanding-quality differential, AC-PFR-13)\n", strings.ToUpper(*kind))
	} else if armA.Digest != armB.Digest {
		fmt.Fprintf(stdout, "%s influence: NOT ESTABLISHED — the candidate sets differ but the understanding results do not; no understanding-quality differential exists to demonstrate influence (no silent influence claim, AC-PFR-13)\n", strings.ToUpper(*kind))
	} else {
		fmt.Fprintf(stdout, "%s influence: NOT ESTABLISHED — no differential observed in either evidence class; influence is neither asserted nor assumed (AC-PFR-13)\n", strings.ToUpper(*kind))
	}
	fmt.Fprint(stdout, "PATHFINDER: DIFFERENTIAL DONE (executed, evidence-backed, replayable over a pristine estate copy)\n")
	return 0
}

// renderArm renders one arm's deterministic candidate-formation evidence.
func renderArm(stdout io.Writer, arm *pathfinder.ArmOutcome) {
	fmt.Fprintf(stdout, "arm posture: %s\n", arm.Disclosure[0])
	for _, d := range arm.Disclosure[1:] {
		fmt.Fprintf(stdout, "  %s\n", d)
	}
	if arm.Trace != nil {
		fmt.Fprint(stdout, arm.Trace.Render())
	}
	fmt.Fprintf(stdout, "candidates: %d\n", len(arm.Candidates))
	fmt.Fprintf(stdout, "candidate digest: %s\n", arm.Digest)
	if arm.Blind {
		fmt.Fprintf(stdout, "governance visibility: the blind arm persists no governed evidence (enumeration and evaluation only)\n")
	}
}

// renderArmUnderstanding forms understanding for one arm through the
// identical understanding-formation chain and renders the quality evidence;
// it returns the result digest ("" when the arm formed no understanding).
func renderArmUnderstanding(stdout io.Writer, provider store.Store, perspectiveID string, lensIDs []string, question string, confidenceBasis []string, arm *pathfinder.ArmOutcome) string {
	fmt.Fprintf(stdout, "\n— UNDERSTANDING (arm %s)\n", arm.Name)
	if len(arm.Candidates) == 0 {
		fmt.Fprintf(stdout, "understanding not formed: the arm formed no candidates — an empty corpus forms no understanding (honest posture, never fabricated)\n")
		return ""
	}
	out, err := runUnderstandingCore(provider, perspectiveID, lensIDs, question, arm.UnderstandingCorpus(), confidenceBasis, nil, nil, nil, "", "", nil)
	if err != nil {
		fmt.Fprintf(stdout, "understanding not formed: %v\n", err)
		return ""
	}
	x := out.X
	fmt.Fprintf(stdout, "working set digest: %s\n", x.WorkingSetDigest)
	fmt.Fprintf(stdout, "result digest: %s\n", x.Result.Digest)
	fmt.Fprintf(stdout, "document digest: %s\n", x.Digest)
	// — IMPLEMENTATION-04 additive dereference carriage: what content entered
	// formation on this arm (nil provider declares the echo provider of
	// record; the differential arms dereference identically — RG-1 parity).
	fmt.Fprintf(stdout, "materialised request digest: %s\n", out.ReqDigest)
	fmt.Fprintf(stdout, "summary: %s\n", x.Result.Output.Summary)
	return x.Result.Digest
}

// renderRefs renders references as a deterministic comma-joined line.
func renderRefs(refs []store.RecordRef) string {
	parts := make([]string, 0, len(refs))
	for _, r := range refs {
		parts = append(parts, r.String())
	}
	return strings.Join(parts, ", ")
}

// pathfinderUsage renders the pathfinder subcommand usage and exits 2.
func pathfinderUsage(stderr io.Writer) int {
	fmt.Fprintln(stderr, `LATTICE: FAIL (usage)
usage:
  lattice pathfinder discover     -provider P -location L [-id ID] [-scope C]... [-goal G] [-collection C]   (goal-oriented discovery of record, G-4/G-5)
  lattice pathfinder traverse     -provider P -location L -from NODE -depth D [-type T]... [-collection C]    (relationship traversal, G-2)
  lattice pathfinder explore      -provider P -location L -seed NODE [-depth D] [-type T]... [-collection C]  (open-ended exploration; depth defaults to 2, disclosed)
  lattice pathfinder collections  -provider P -location L                                                     (collection determination, PF-SV-1)
  lattice pathfinder relationships -provider P -location L -target NODE [-type T]...                          (relationship survey, PF-RIV-1)
  lattice pathfinder explain      -provider P -location L -session ID                                         (discovery explanation surface, PF-EV-1)
  lattice pathfinder differential -provider P -location L -id ID -kind K -perspective P -question Q -confidence V [-lenses IDS]   (influence differential, PF-DI1/DI2, PF-RI1/RI2)`)
	return 2
}
