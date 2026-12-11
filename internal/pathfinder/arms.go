package pathfinder

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	"github.com/chorais/lattice/internal/addressing"
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// The differential arms of record (PF-DI1/PF-DI2, PF-RI1/PF-RI2) — the
// influence-validation instrument of AUTHORITY-ECOS-F-17-WS-G-PATHFINDER-
// REALISATION-01. Four candidate-formation arms, two pairs:
//
//   - Discovery Blind (PF-DI1): scoped enumeration + visibility evaluation
//     (B-7) over FA-ASSERTION. Relationships and the governed chain are
//     never consulted.
//   - Discovery Enabled (PF-DI2): the governed DM-1 chain over the identical
//     declared scope — governance filter, visibility gate, collection,
//     discovery, designation, resolution — with its discovery record
//     persisted.
//   - Relationship Blind (PF-RI1): the identical blind arm as PF-DI1 —
//     relationships never consulted (the blind arm is shared by both pairs
//     by construction; the pairing, not the mechanics, differs).
//   - Relationship Aware (PF-RI2): the blind candidate set widened by
//     exactly one hop of expansion over admissible FA-RELATIONSHIP records
//     (B-3 acceptance ranking at or above Accepted, lifecycle not Retirement,
//     type a member of the participation vocabulary of record, destination
//     resolving and visible at access).
//
// Discipline of record: every arm renders only what it executed. A candidate
// digest is SHA-256 over the canonical Class/ID candidate lines. Whether the
// arms produce identical or different candidates is observed evidence — no
// influence claim is asserted from structure alone (AC-PFR-13: no silent
// influence claims). Influence, when demonstrated, is demonstrated through
// the understanding-quality differential the caller executes over each
// arm's candidate set, never through this package's classification.

// blindScopeClass is the declared blind scope of the differential — the
// knowledge class over which both blind arms enumerate.
const blindScopeClass = "FA-ASSERTION"

// ArmOutcome is the deterministic candidate-formation outcome of one
// differential arm.
type ArmOutcome struct {
	Name            string            // the arm designation of record (PF-DI1, ...)
	Blind           bool              // whether the arm consulted discovery/relationship behaviour
	Candidates      []store.RecordRef // resolved, visible candidates in canonical order
	Digest          string            // candidate-formation digest of record
	DiscoveryRecord string            // persisted discovery record reference, when the arm persists one
	Trace           *addressing.ChainTrace
	Disclosure      []string // deterministic structural disclosure lines
}

// CandidateDigest computes the canonical candidate-formation digest of
// record: SHA-256 over one Class/ID line per candidate in canonical order —
// the same digest discipline as the discovery ordering digest.
func CandidateDigest(refs []store.RecordRef) string {
	sorted := make([]store.RecordRef, len(refs))
	copy(sorted, refs)
	store.SortRecordRefs(sorted)
	h := sha256.New()
	for _, r := range sorted {
		h.Write([]byte(r.String() + "\n"))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// blindCandidates enumerates the blind scope, evaluates visibility at access
// (B-7) for every record and returns the held candidates in canonical order
// with the enumeration count and content-free denials disclosed.
// Relationships are never consulted.
func blindCandidates(st store.Store, vis *VisibilitySession) (candidates []store.RecordRef, enumerated int, disclosure []string, err error) {
	refs, err := st.Enumerate(blindScopeClass)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("pathfinder: differential: enumerate %s: %w", blindScopeClass, err)
	}
	enumerated = len(refs)
	for _, ref := range refs {
		doc, rerr := st.Retrieve(ref)
		if rerr != nil {
			return nil, 0, nil, fmt.Errorf("pathfinder: differential: retrieve %s: %w", ref.String(), rerr)
		}
		if oerr := vis.Observe(doc); oerr != nil {
			return nil, 0, nil, fmt.Errorf("pathfinder: differential: corpus view build for %s: %w", ref.String(), oerr)
		}
		held, verr := vis.Evaluate(ref, doc)
		if verr != nil {
			return nil, 0, nil, verr
		}
		if !held {
			disclosure = append(disclosure, fmt.Sprintf("denied at access (B-7; counted content-free): %s", ref.String()))
			continue
		}
		candidates = append(candidates, ref)
	}
	store.SortRecordRefs(candidates)
	return candidates, enumerated, disclosure, nil
}

// DiscoveryBlindArm executes PF-DI1: blind enumeration + visibility
// evaluation over FA-ASSERTION.
func DiscoveryBlindArm(st store.Store, vis *VisibilitySession) (*ArmOutcome, error) {
	candidates, enumerated, disclosure, err := blindCandidates(st, vis)
	if err != nil {
		return nil, err
	}
	return &ArmOutcome{
		Name:       "PF-DI1",
		Blind:      true,
		Candidates: candidates,
		Digest:     CandidateDigest(candidates),
		Disclosure: append([]string{
			fmt.Sprintf("arm posture: scoped enumeration + visibility evaluation (B-7) over %s; discovery behaviour never consulted", blindScopeClass),
			fmt.Sprintf("enumerated: %d", enumerated),
		}, disclosure...),
	}, nil
}

// RelationshipBlindArm executes PF-RI1: the identical blind arm as PF-DI1 —
// relationships never consulted. The arm is re-executed under the RI1
// designation so each differential pair carries its own executed evidence.
func RelationshipBlindArm(st store.Store, vis *VisibilitySession) (*ArmOutcome, error) {
	out, err := DiscoveryBlindArm(st, vis)
	if err != nil {
		return nil, err
	}
	out.Name = "PF-RI1"
	out.Disclosure[0] = "arm posture: scoped enumeration + visibility evaluation (B-7) over " + blindScopeClass + "; relationship behaviour never consulted"
	return out, nil
}

// DiscoveryEnabledArm executes PF-DI2: the governed DM-1 chain over the
// identical declared scope. The chain's discovery record is persisted; the
// arm's candidates are the record's result references, re-evaluated at
// access (B-7) exactly as Discover re-evaluates them.
func DiscoveryEnabledArm(st store.Store, vis *VisibilitySession, res *addressing.Resolver, requestID string) (*ArmOutcome, error) {
	if requestID == "" {
		return nil, newError("differential", CodeInvalidQuery,
			"a declared discovery identity is required for the discovery-enabled arm — the discovery record identity is the request identity, verbatim")
	}
	trace, err := addressing.RunChain(st, addressing.ChainRequest{
		RequestID: requestID,
		Classes:   []string{blindScopeClass},
	}, res)
	if err != nil {
		if strings.Contains(err.Error(), "record already exists") {
			return nil, newError("differential", CodeReplayFailure,
				fmt.Sprintf("discovery record identity %s already exists — the discovery record identity is the request identity, verbatim; re-execution requires a fresh declared identity or a pristine estate copy (fail closed)", requestID))
		}
		return nil, fmt.Errorf("pathfinder: differential: discovery chain: %w", err)
	}
	out := &ArmOutcome{
		Name:  "PF-DI2",
		Blind: false,
		Trace: &trace,
		Disclosure: []string{
			"arm posture: governed DM-1 chain (governance filter, visibility gate, collection, discovery, designation, resolution) over " + blindScopeClass + " — the discovery-enabled arm of record",
		},
	}
	if trace.DiscoveryRecord == "" {
		out.Disclosure = append(out.Disclosure, "the chain persisted no discovery record; no candidates were formed")
		out.Digest = CandidateDigest(nil)
		return out, nil
	}
	out.DiscoveryRecord = trace.DiscoveryRecord
	outcome, err := loadOutcome(st, vis, trace.DiscoveryRecord)
	if err != nil {
		return nil, err
	}
	if outcome.Denial {
		out.Disclosure = append(out.Disclosure,
			fmt.Sprintf("discovery denial of record: %s", outcome.DenialReason))
		out.Digest = CandidateDigest(nil)
		return out, nil
	}
	var candidates []store.RecordRef
	for _, line := range outcome.ResultRefs {
		parts := strings.SplitN(line, "/", 2)
		ref := store.RecordRef{Class: parts[0], ID: parts[1]}
		doc, rerr := st.Retrieve(ref)
		if rerr != nil {
			return nil, fmt.Errorf("pathfinder: differential: retrieve %s: %w", ref.String(), rerr)
		}
		if oerr := vis.Observe(doc); oerr != nil {
			return nil, fmt.Errorf("pathfinder: differential: corpus view build for %s: %w", ref.String(), oerr)
		}
		held, verr := vis.Evaluate(ref, doc)
		if verr != nil {
			return nil, verr
		}
		if !held {
			out.Disclosure = append(out.Disclosure, fmt.Sprintf("chain result denied at access (B-7; counted content-free): %s", ref.String()))
			continue
		}
		candidates = append(candidates, ref)
	}
	store.SortRecordRefs(candidates)
	out.Candidates = candidates
	out.Digest = CandidateDigest(candidates)
	out.Disclosure = append(out.Disclosure,
		fmt.Sprintf("discovery record of record: %s (governance visibility: the enabled arm persists its governed evidence; the blind arm persists nothing)", trace.DiscoveryRecord))
	return out, nil
}

// RelationshipAwareArm executes PF-RI2: the blind candidate set widened by
// exactly one hop of expansion over admissible FA-RELATIONSHIP records.
// Every expansion and every rejection is disclosed with its reason; the arm
// never traverses beyond one hop (the differential is relationship
// awareness, not deep traversal).
func RelationshipAwareArm(st store.Store, vis *VisibilitySession) (*ArmOutcome, error) {
	candidates, _, disclosure, err := blindCandidates(st, vis)
	if err != nil {
		return nil, err
	}
	out := &ArmOutcome{
		Name:       "PF-RI2",
		Blind:      false,
		Candidates: candidates,
		Digest:     CandidateDigest(candidates),
		Disclosure: append([]string{
			fmt.Sprintf("arm posture: blind enumeration (%s, B-7) widened by exactly one hop of expansion over admissible FA-RELATIONSHIP records", blindScopeClass),
		}, disclosure...),
	}
	relationships, err := loadRelationships(st, vis, nil)
	if err != nil {
		return nil, err
	}
	out.Disclosure = append(out.Disclosure, fmt.Sprintf("relationships loaded: %d", len(relationships)))

	startSet := map[string]bool{}
	for _, c := range candidates {
		startSet[c.String()] = true
	}
	expansion := map[string]bool{}
	rejections := map[string]int{}
	expansionCount := 0
	for _, rel := range relationships {
		for _, c := range candidates {
			if !participantEquals(rel.rel.Participants, c) {
				continue
			}
			reason, ok := hopAdmissible(rel, nil)
			if !ok {
				rejections[reason]++
				continue
			}
			for _, to := range otherParticipants(rel.rel.Participants, c) {
				if startSet[to.String()] || expansion[to.String()] {
					continue
				}
				exists, rerr := st.Exists(to)
				if rerr != nil {
					return nil, fmt.Errorf("pathfinder: differential: expansion resolution for %s: %w", to.String(), rerr)
				}
				if !exists {
					rejections["expansion destination does not resolve in the estate: "+to.String()]++
					continue
				}
				doc, herr := retrieveHeldDoc(st, vis, to)
				if herr != nil {
					if pe, perr := asPathfinderError(herr); perr && (pe.Code == CodeUnknownRecord || pe.Code == CodeGovernanceRefusal) {
						rejections["expansion destination not visible at access (B-7 denied; counted content-free): "+to.String()]++
						continue
					}
					return nil, fmt.Errorf("pathfinder: differential: expansion evaluation for %s: %w", to.String(), herr)
				}
				_ = doc
				expansion[to.String()] = true
				expansionCount++
			}
		}
	}
	// Deterministic rejection disclosure: reasons in sorted order with their
	// content-free counts; per-destination reasons carry the destination
	// reference (an address, never content).
	var reasons []string
	for r := range rejections {
		reasons = append(reasons, r)
	}
	sort.Strings(reasons)
	for _, r := range reasons {
		out.Disclosure = append(out.Disclosure, fmt.Sprintf("rejected expansion (%d): %s", rejections[r], r))
	}
	var added []store.RecordRef
	for k := range expansion {
		parts := strings.SplitN(k, "/", 2)
		added = append(added, store.RecordRef{Class: parts[0], ID: parts[1]})
	}
	store.SortRecordRefs(added)
	out.Candidates = append(append([]store.RecordRef{}, candidates...), added...)
	store.SortRecordRefs(out.Candidates)
	out.Digest = CandidateDigest(out.Candidates)
	out.Disclosure = append(out.Disclosure,
		fmt.Sprintf("blind candidates: %d; one-hop expansion additions: %d; relationship-aware candidates: %d",
			len(candidates), expansionCount, len(out.Candidates)))
	return out, nil
}

// UnderstandingCorpus renders the arm's candidates as the declared typed
// corpus the understanding-formation chain consumes (identical declared
// inputs across arms; the candidate set is the only variable).
func (a *ArmOutcome) UnderstandingCorpus() []gen.RecordReference {
	sorted := make([]store.RecordRef, len(a.Candidates))
	copy(sorted, a.Candidates)
	store.SortRecordRefs(sorted)
	corpus := make([]gen.RecordReference, 0, len(sorted))
	for _, r := range sorted {
		corpus = append(corpus, gen.RecordReference{TargetClass: r.Class, Identifier: r.ID})
	}
	return corpus
}
