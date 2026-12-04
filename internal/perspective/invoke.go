// Perspective Invocation — the M-C1-1 execution surface of the perspective
// runtime (RS-3). Invoke is the only execution entry point: it consumes a
// Loaded perspective and an Invocation, enforces the PC-2 boundary, and
// produces an Execution outcome — a condition, never a record.
//
// The invocation surface is structurally bounded (WS-C Commission §7):
//
//	PC-1: an execution carries the perspective's identity, purpose, ordered
//	  lens chain and provenance only — no knowledge, no confidence, no
//	  visibility and no governance surface exists to influence.
//	PC-2: reserved directive surfaces (canonical confidence, visibility,
//	  assertion creation, authority) are refused typed wherever they appear
//	  in the perspective's Configuration or Governance Rules, and no such
//	  parameter exists on the Invocation type itself (RAT-C1-F2..F5). The
//	  M-C1-3 Perspective Confidence Profile carriage (ADDENDUM-04) is the
//	  one Authority-authorised weighting surface: admitted past the floor in
//	  Configuration by exact-key exemption only — every other
//	  confidence-named key, and any carriage in Governance Rules, remains
//	  refused (RAT-C1-3-F1/F4: no confidence mutation, no confidence
//	  governance).
//	PC-3: execution is deterministic — the Execution digest is a canonical
//	  function of the invocation inputs and the persisted record.
package perspective

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	"github.com/chorais/lattice/internal/store"
)

// reservedDirectiveTokens are the PC-2 / DP-P3 and INV-1 directive surfaces
// the runtime refuses to honour at the invocation boundary, matched as
// substrings of normalised configuration / governance-rules keys. The token
// set is closed and disclosed in the M-C1-1 verification report (WS-C-D7
// Verification Traceability Matrix); the ratified perspective configuration
// vocabulary is deferred (contract deferral note; CAND-0118/CAND-0126), so
// the M-C1-1 floor is conservative: any configuration key naming a PC-2
// surface is refused rather than silently honoured. Later milestones may
// refine this floor only under Authority review (WS-C Commission §7: no
// additional influence surface is authorised without Authority review).
var reservedDirectiveTokens = []string{
	"confidence", // canonical-confidence / weighting directives — DP-P6 (PC-2: perspectives never mutate canonical confidence;
	//                 the exact M-C1-3 Perspective Confidence Profile carriage key alone is exempt in Configuration — ADDENDUM-04)
	"visibility",      // visibility determination — DP-P7 (PC-2: perspectives never widen visibility)
	"assertion",       // knowledge creation — DP-P3 (PC-2: perspectives never create assertions)
	"authority",       // governance override — DP-P10 (PC-2: perspectives never override governance; DG-08 DP-ID-C — provider identity is provenance, never authority)
	"fact-status",     // epistemic carriage — INV-1 (perspectives never carry Fact Status)
	"knowledge-state", // epistemic carriage — INV-1 (perspectives never carry knowledge-state)
}

// mc13ProfileExemption is the exact normalised key admitted past the PC-2
// reserved-token floor in Configuration by ADDENDUM-04 (the M-C1-3
// Perspective Confidence Profile carriage — the one Authority-authorised
// weighting surface). The exemption is exact: any other confidence-named key
// ("Confidence Mutation", "Confidence Promotion", "Confidence Governance",
// "Confidence Profile Weights", …) remains refused, and the exemption never
// applies to Governance Rules — a confidence profile in Governance Rules is
// a confidence-governance surface and is refused (RAT-C1-3-F4).
var mc13ProfileExemption = map[string]bool{
	normaliseKey(confidenceProfileCarriageKey): true,
}

// lensChainCarriageKey is the M-C1-1 Configuration carriage key for the
// perspective's declared ordered lens chain (ADR-0121 D-2 pos 5: Ordered
// Lens Chain with versions; composition order is part of the deterministic
// definition, F:4.4). The key name is an implementation posture, disclosed
// in the milestone verification report — the ratified configuration
// vocabulary is deferred (contract deferral note; CAND-0118/CAND-0126).
// Element keys mirror the certified LensEntry carriage
// (understandingevent.LensEntry.Record: lens / version).
const lensChainCarriageKey = "Lens Chain"

// Invocation is the typed execution request. The type structurally exposes
// no PC-2 surface: there is no field by which an invocation could mutate
// knowledge or canonical confidence, expand visibility, or override
// governance — those refusals are unconditionally enforced (RAT-C1-F2..F5).
//
// Attribution follows DG-08 DP-ID-E: Requested By / Executed By are
// mandatory on every execution surface — no anonymous execution. Provider
// is the provider designation, mandatory as replay-pin provenance and
// carried as provenance only, never as authority (DG-08 DP-ID-C). The
// knowledge-state designation is the mandatory replay pin (the R-2
// replay-required input the execution is made against). ReasoningGoal is
// the optional interpretive-aim pin (DG-06 DP-P8: perspectives establish
// intent); carried when present, never inferred.
type Invocation struct {
	RequestedBy    string
	ExecutedBy     string
	Provider       string // provenance carriage only (DG-08 DP-ID-C)
	KnowledgeState string // mandatory replay pin (R-2 replay-required input)
	ReasoningGoal  string // optional interpretive-aim pin (DG-06 DP-P8)
}

// invocationFloors is the shared attribution/provenance floor of every
// execution surface (RS-3 Invoke and RS-4 working-set formation alike):
// DP-ID-E mandatory requester/executor attribution — no anonymous execution;
// mandatory provider designation (DG-08 DP-ID-C, provenance never authority);
// mandatory knowledge-state replay pin (R-2 replay-required input).
func invocationFloors(inv Invocation) error {
	if !trimNonEmpty(inv.RequestedBy) || !trimNonEmpty(inv.ExecutedBy) {
		return store.ET1("invoke", "", "Attribution", "DP-ID-E attribution roles Requested By / Executed By are mandatory; no anonymous execution")
	}
	if !trimNonEmpty(inv.Provider) {
		return store.ET1("invoke", "", "Provider", "provider designation is mandatory invocation provenance (DG-08 DP-ID-C); carried as provenance, never authority")
	}
	if !trimNonEmpty(inv.KnowledgeState) {
		return store.ET1("invoke", "", "Knowledge State", "knowledge-state designation is the mandatory replay pin (R-2 replay-required input)")
	}
	return nil
}

// LensStep is one declared lens of the perspective's ordered lens chain,
// in declared composition order (position = declared order index).
type LensStep struct {
	Lens     string
	Version  string
	Position int
}

// Execution is the outcome of a successful perspective invocation: a
// condition, never a record. It carries the resolved identity, the
// perspective's declared interpretive carriage and the full invocation
// provenance, and is derivable again from the persisted record alone
// (ReplayPin — replay support, M-C1-1 gate).
//
//	WeightingPresent records whether the executed perspective declared the
//	M-C1-3 Perspective Confidence Profile carriage (ADDENDUM-04): false for
//	the unweighted posture — the M-C1-1/M-C1-2 estates carry no profile and
//	keep the execution digest byte-identical — and true exactly when a
//	profile carriage is declared (the profile itself is part of the
//	canonically digested Configuration). The field keeps the posture explicit
//	and testable (RAT-C1-D4: canonical behaviour retained), never implied.
type Execution struct {
	PerspectiveID      string
	PerspectiveVersion string
	Purpose            string
	Lifecycle          string
	LensChain          []LensStep
	RequestedBy        string
	ExecutedBy         string
	Provider           string
	KnowledgeState     string
	ReasoningGoal      string
	WeightingPresent   bool
	// Configuration is the executed perspective's persisted Configuration
	// mapping, carried read-only so downstream runtime stages (RS-4 Initial
	// Working Set Formation) can consume the declared selection carriage from
	// the execution outcome itself. It is deliberately NOT part of the
	// execution digest (the ConfigurationDigest line already pins the
	// configuration canonically), so the digest contract of M-C1-1 is
	// unchanged.
	Configuration map[string]any
	// ConfigurationDigest is the canonical digest over the executed
	// perspective's persisted Configuration mapping, computed at invocation
	// time — recoverable from the persisted record alone (replay support).
	ConfigurationDigest string
	// Digest is the canonical execution digest: identical invocation inputs
	// over the same persisted record always yield the identical digest
	// (PC-3 determinism; replay support).
	Digest string
}

// Invoke executes a loaded perspective. Failures are typed ET-1 and fail
// closed: nil perspective or invocation, incomplete attribution (DP-ID-E),
// missing provider designation or knowledge-state pin, a non-executable
// lifecycle state (governance floor, ADR-0121 D-9), a PC-2 directive
// surface in the record (RAT-C1-F2..F5) or a malformed lens-chain carriage.
// Invoke performs no store writes — the execution estate is untouched by
// construction.
func Invoke(l *Loaded, inv Invocation) (*Execution, error) {
	if l == nil {
		return nil, store.ET1("invoke", "", "", "invoke requires a loaded perspective; explicit None is resolved, never invoked")
	}
	if err := invocationFloors(inv); err != nil {
		return nil, err
	}
	if err := l.Executable(); err != nil {
		return nil, err
	}
	if violation, token, ok := scanReservedDirectivesExempt(l.Record.Configuration, mc13ProfileExemption); ok {
		return nil, store.ET1("invoke", "PC-2", violation,
			"invocation refused: perspective "+l.Record.Id+"@"+l.Record.Version+
				" carries the prohibited directive surface "+violation+
				" (matched PC-2 reserved token "+token+") — perspectives may never mutate "+
				"knowledge or canonical confidence, override visibility or governance, or "+
				"create assertions (DG-06 PC-2 / DP-P3; the M-C1-3 Perspective Confidence "+
				"Profile carriage is the sole Authority-authorised weighting surface)")
	}
	if violation, token, ok := scanReservedDirectives(l.Record.GovernanceRules); ok {
		return nil, store.ET1("invoke", "PC-2", violation,
			"invocation refused: perspective "+l.Record.Id+"@"+l.Record.Version+
				" carries the prohibited directive surface "+violation+
				" (matched PC-2 reserved token "+token+") in Governance Rules — "+
				"perspectives may never mutate knowledge or canonical confidence, "+
				"override visibility or governance, or create assertions, and a "+
				"confidence surface in Governance Rules is confidence governance "+
				"(DG-06 PC-2 / DP-P3; ADDENDUM-04 §2)")
	}
	chain, err := lensChainCarriage(l.Record.Configuration)
	if err != nil {
		return nil, err
	}
	// The M-C1-3 Perspective Confidence Profile is parsed and validated here
	// so a malformed weighting carriage fails at the earliest boundary,
	// exactly like the lens-chain carriage (fail closed, typed).
	profile, err := confidenceProfileCarriage(l.Record.Configuration)
	if err != nil {
		return nil, err
	}

	exec := &Execution{
		PerspectiveID:       l.Record.Id,
		PerspectiveVersion:  l.Record.Version,
		Purpose:             l.Record.Purpose,
		Lifecycle:           l.Record.Lifecycle,
		LensChain:           chain,
		RequestedBy:         inv.RequestedBy,
		ExecutedBy:          inv.ExecutedBy,
		Provider:            inv.Provider,
		KnowledgeState:      inv.KnowledgeState,
		ReasoningGoal:       inv.ReasoningGoal,
		WeightingPresent:    profile != nil,
		Configuration:       l.Record.Configuration,
		ConfigurationDigest: configurationDigest(l.Record.Configuration),
	}
	exec.Digest = executionDigest(exec)
	return exec, nil
}

// lensChainCarriage extracts the declared ordered lens chain from the
// perspective's Configuration under lensChainCarriageKey. Absence of the
// carriage key is a legitimate posture: the perspective executes with an
// empty chain — absence is never inferred or defaulted. A present carriage
// must be a sequence of mappings each carrying non-empty lens and version
// designations; position is the declared order index (ADR-0121 D-2 pos 5;
// F:4.4).
func lensChainCarriage(cfg map[string]any) ([]LensStep, error) {
	raw, ok := cfg[lensChainCarriageKey]
	if !ok {
		return []LensStep{}, nil
	}
	items, ok := raw.([]any)
	if !ok {
		return nil, store.ET1("invoke", "", "Configuration", "perspective lens-chain carriage must be a sequence (ADR-0121 D-2 pos 5 ordered lens chain)")
	}
	chain := make([]LensStep, 0, len(items))
	for i, item := range items {
		entry, ok := item.(map[string]any)
		if !ok {
			return nil, store.ET1("invoke", "", "Configuration", "lens-chain entry "+itoa(i)+" must be a mapping (lens / version)")
		}
		lens := scalarString(entry["lens"])
		version := scalarString(entry["version"])
		if !trimNonEmpty(lens) {
			return nil, store.ET1("invoke", "", "Configuration", "lens-chain entry "+itoa(i)+" lens designation must be non-empty (DG-07 DP-L3 posture)")
		}
		if !trimNonEmpty(version) {
			return nil, store.ET1("invoke", "", "Configuration", "lens-chain entry "+itoa(i)+" version designation must be non-empty (DG-07 DP-L10 provenance posture)")
		}
		chain = append(chain, LensStep{Lens: lens, Version: version, Position: i})
	}
	return chain, nil
}

// scanReservedDirectives walks the given mappings and reports the first key
// whose normalised form contains a reserved directive token.
func scanReservedDirectives(maps ...map[string]any) (key, token string, found bool) {
	for _, m := range maps {
		if k, t, ok := scanReservedDirectivesExempt(m, nil); ok {
			return k, t, true
		}
	}
	return "", "", false
}

// scanReservedDirectivesExempt walks one mapping and reports the first key
// whose normalised form contains a reserved directive token, skipping the
// exact normalised keys in the exemption set (the M-C1-3 profile carriage —
// exact-key only; near-miss keys such as "Confidence Profile Weights" are
// still refused).
func scanReservedDirectivesExempt(m map[string]any, exempt map[string]bool) (key, token string, found bool) {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		norm := normaliseKey(k)
		if exempt[norm] {
			continue
		}
		for _, tok := range reservedDirectiveTokens {
			if strings.Contains(norm, tok) {
				return k, tok, true
			}
		}
	}
	return "", "", false
}

// normaliseKey folds a configuration key to its directive-comparison form:
// lower-cased, spaces and underscores folded to hyphens.
func normaliseKey(k string) string {
	k = strings.ToLower(k)
	k = strings.ReplaceAll(k, " ", "-")
	k = strings.ReplaceAll(k, "_", "-")
	return k
}

// executionDigest derives the canonical execution digest: a SHA-256 over
// the resolved identity, declared carriage and invocation provenance plus a
// canonical rendering of the configuration (sorted keys, recursive). The
// derivation is deterministic — no timestamps, no ambient state, no
// map-order dependence (PC-3).
func executionDigest(e *Execution) string {
	h := sha256.New()
	writeDigestLine(h, "perspective-id", e.PerspectiveID)
	writeDigestLine(h, "perspective-version", e.PerspectiveVersion)
	writeDigestLine(h, "purpose", e.Purpose)
	writeDigestLine(h, "lifecycle", e.Lifecycle)
	for _, step := range e.LensChain {
		writeDigestLine(h, fmt.Sprintf("lens-%d", step.Position), step.Lens+"@"+step.Version)
	}
	writeDigestLine(h, "requested-by", e.RequestedBy)
	writeDigestLine(h, "executed-by", e.ExecutedBy)
	writeDigestLine(h, "provider", e.Provider)
	writeDigestLine(h, "knowledge-state", e.KnowledgeState)
	writeDigestLine(h, "reasoning-goal", e.ReasoningGoal)
	writeDigestLine(h, "weighting-present", fmt.Sprintf("%t", e.WeightingPresent))
	writeDigestLine(h, "configuration-digest", e.ConfigurationDigest)
	sum := h.Sum(nil)
	return hex.EncodeToString(sum)
}

// ReplayPin is the replay anchor of an execution (M-C1-1 replay support):
// every element is recoverable from the persisted FA-PERSPECTIVE record and
// the invocation inputs alone — no external state, no ambient context
// (R-C5 pinned replay-input carriage posture; INV-8-21). The configuration
// digest is a canonical function of the persisted Configuration mapping, so
// a replay over the same record reproduces it exactly (RAT-C1-D5 historical
// replay: context retained).
type ReplayPin struct {
	PerspectiveID       string
	PerspectiveVersion  string
	ConfigurationDigest string
	KnowledgeState      string
	Provider            string
	RequestedBy         string
	ExecutedBy          string
	ReasoningGoal       string
}

// ReplayPin derives the execution's replay anchor. The configuration
// digest was computed at invocation time from the executed perspective's
// persisted Configuration mapping, so the pin is reproducible from the
// persisted record and the invocation inputs alone.
func (e *Execution) ReplayPin() ReplayPin {
	return ReplayPin{
		PerspectiveID:       e.PerspectiveID,
		PerspectiveVersion:  e.PerspectiveVersion,
		ConfigurationDigest: e.ConfigurationDigest,
		KnowledgeState:      e.KnowledgeState,
		Provider:            e.Provider,
		RequestedBy:         e.RequestedBy,
		ExecutedBy:          e.ExecutedBy,
		ReasoningGoal:       e.ReasoningGoal,
	}
}

// configurationDigest is the canonical digest over a configuration mapping
// (sorted keys, recursive canonical rendering) — stable across processes
// and store providers (RAT-B3-5 cross-provider replay posture).
func configurationDigest(cfg map[string]any) string {
	sum := sha256.Sum256([]byte(canonicalValue(cfg)))
	return hex.EncodeToString(sum[:])
}

// writeDigestLine writes one canonical digest line.
func writeDigestLine(h interface{ Write([]byte) (int, error) }, key, value string) {
	_, _ = h.Write([]byte(key))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(value))
	_, _ = h.Write([]byte{0})
}

// canonicalValue renders a value in canonical digest form: mappings are
// sorted by key and recursively rendered; sequences render in declared
// order; scalars render as fmt %v.
func canonicalValue(v any) string {
	switch t := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var sb strings.Builder
		for _, k := range keys {
			sb.WriteString(normaliseKey(k))
			sb.WriteString("=")
			sb.WriteString(canonicalValue(t[k]))
			sb.WriteString(";")
		}
		return sb.String()
	case []any:
		var sb strings.Builder
		for _, item := range t {
			sb.WriteString(canonicalValue(item))
			sb.WriteString("|")
		}
		return sb.String()
	default:
		return fmt.Sprintf("%v", v)
	}
}

// scalarString reads a scalar mapping value as a string (nil-safe).
func scalarString(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}

// itoa is the local small-int renderer (no strconv import drift).
func itoa(i int) string {
	return fmt.Sprintf("%d", i)
}
