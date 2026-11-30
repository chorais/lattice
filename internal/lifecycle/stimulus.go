package lifecycle

import (
	"crypto/sha256"
	"encoding/hex"

	"gopkg.in/yaml.v3"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/reeval"
	"github.com/chorais/lattice/internal/store"
)

// Stimulus machinery (ECOS-F:9:3 D-1; AUTHORITY-ECOS-F:9:5 D-1): the closed
// stimulus-class space is consumed and consumed fail closed — any signal not
// of an admissible class, or carrying inadmissible scope vocabulary, resolves
// through a typed failure record, never through silent consumption (SCR-9-3).
// A consumed stimulus that pins inputs issues a declared re-evaluation
// request through the certified ECOS-REEVAL estate (SCR-9-2 output (a)): the
// request is a declaration carried in the admitted record and returned to the
// caller — the machinery never invokes the engine itself (TRG-9-2; review
// machinery is the sole lifecycle evaluation surface, RVW-9-2).

// Typed machinery failure codes (the :9:5 failure-code family; ID-space
// exclusions respected — no collision with any accepted identifier family).
const (
	// DefSIF92Identity: the stimulus identity tuple is incomplete (SIF-9-2).
	DefSIF92Identity = "DEF-SIF-9-2-IDENTITY"
	// DefSA91Origin: a ST-9-6 external-origin stimulus arrived without
	// origin attestation (SA-9-1).
	DefSA91Origin = "DEF-SA-9-1-ORIGIN"
	// DefSA93Trust: the stimulus scope carries trust vocabulary (SA-9-3).
	DefSA93Trust = "DEF-SA-9-3-TRUST"
	// DefSA94Content: the stimulus scope carries inline evaluation content
	// (SA-9-4).
	DefSA94Content = "DEF-SA-9-4-CONTENT"
	// DefSA97Pause: the stimulus scope carries pause-gated capability
	// vocabulary (SA-9-7; the thirteen pauses are never lifted by machinery).
	DefSA97Pause = "DEF-SA-9-7-PAUSE"
	// DefRIC93Inputs: a pinned re-evaluation input is malformed, outside the
	// typed target set, or absent from the certified estate (RIC-9-3).
	DefRIC93Inputs = "DEF-RIC-9-3-INPUTS"
	// DefSCR96Inference: the stimulus scope carries automatic inference
	// vocabulary — machinery never self-authorises (SCR-9-6).
	DefSCR96Inference = "DEF-SCR-9-6-INFERENCE"
)

// contentMarkers is the SA-9-4 scan vocabulary: keys that carry inline
// evaluation content masquerading as a stimulus scope (inputs are pinned
// typed references, never inline content).
var contentMarkers = []string{
	"evaluation content", "eval content",
	"inline input", "inline value", "inline content",
}

// inferenceMarkers is the SCR-9-6 scan vocabulary: keys that would have the
// machinery self-authorise a governance act (the Governance Escape posture).
var inferenceMarkers = []string{
	"automatic reconsideration", "automatic determination",
	"automatic elevation", "automatic approval",
	"self-authorise", "self-authorize",
	"direct execution", "direct grant",
}

// pauseMarkers is the SA-9-7 scan vocabulary (verbatim from the certified
// reeval estate's pause posture): keys that would lift a standing pause —
// the thirteen pauses are never lifted by machinery (SA-9-7).
var pauseMarkers = []string{
	"adr-rx-01", "adrrx01",
	"cluster execution", "cluster activation", "unfencing", "unfence",
	"provider-path transport", "provider path transport", "cli mode b",
	"multi-node networked", "multi node networked",
}

// Stimulus is a stimulus signal presented to the machinery for consumption
// (SIF-9-1): class, origin, target scope and issuance sequence. Attested is
// the origin attestation of SA-9-1 (required for ST-9-6 only).
type Stimulus struct {
	Class       string
	Origin      Reference
	TargetScope map[string]any
	Sequence    string
	Attested    bool
}

// Stimulus consumption outcomes (the closed SCR-9-2 output space).
const (
	OutcomeRequestAndRecord  = "request-and-record"
	OutcomeRecordOnly        = "record-only"
	OutcomeTypedFailure      = "typed-failure"
	OutcomeDuplicateHandling = "duplicate-handling"
	OutcomeRequestIssued     = "request-issued"
)

// ConsumeResult is the stimulus consumption outcome: the admitted machinery
// record, the duplicate disposition (SCR-9-4), the declared re-evaluation
// request (when the consumption pins inputs) and the closed outcome class.
type ConsumeResult struct {
	Record    gen.Lifecycle
	Duplicate bool
	Request   *reeval.Request
	Outcome   string
}

// stimulusIdentity is the SCR-9-4 idempotency fingerprint surface: a
// re-presented stimulus (same class, origin, scope and sequence) is consumed
// once; re-presentation resolves through duplicate handling, never through
// re-execution.
type stimulusIdentity struct {
	Class    string         `yaml:"class"`
	Origin   string         `yaml:"origin"`
	Scope    map[string]any `yaml:"scope"`
	Sequence string         `yaml:"sequence"`
}

// stimulusIdempotencyKey computes the SCR-9-4 idempotency key of a stimulus.
func stimulusIdempotencyKey(s Stimulus) (string, error) {
	data, err := yaml.Marshal(stimulusIdentity{
		Class:    s.Class,
		Origin:   renderSubjectReference(s.Origin),
		Scope:    s.TargetScope,
		Sequence: s.Sequence,
	})
	if err != nil {
		return "", store.ET1("consume", ff9, "Target Scope",
			"stimulus idempotency fingerprint rendering failed: "+err.Error())
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// Consume consumes a stimulus signal (SIF-9-1..SIF-9-6; SA-9-1..SA-9-7;
// SCR-9-1..SCR-9-7; RIC-9-3):
//
//  1. identity completeness (SIF-9-2) — a typed refusal with nothing
//     persisted when the stimulus tuple is incomplete or a ST-9-6 stimulus
//     arrives unattested (SA-9-1);
//  2. admissibility scans over the target scope keys (SA-9-3 trust, SA-9-4
//     content, SCR-9-6 inference, SA-9-7 pause) — each refusal materialises a
//     typed-failure STIMULUS-RECORD carrying the failure code; the offending
//     scope itself is never persisted;
//  3. idempotency (SCR-9-4) — a re-presented stimulus resolves through a
//     duplicate-handling record; a further re-presentation fails closed ET-1;
//  4. input admissibility (RIC-9-3) — every pinned re-evaluation input is a
//     well-formed typed reference that exists in the certified estate;
//     refusal materialises a typed-failure record;
//  5. success — a consumed STIMULUS-RECORD is admitted; when inputs are
//     pinned, the record declares the re-evaluation request (A-5 inputs
//     binding) and the request is returned for evaluation.
func (p *Path) Consume(s Stimulus, inputs []reeval.Reference) (ConsumeResult, error) {
	// 1. Identity completeness (SIF-9-2) — typed refusal, nothing persisted.
	if !isStimulusClass(s.Class) {
		return ConsumeResult{}, store.ET1("consume", DefSIF92Identity, "Class",
			"SIF-9-2: stimulus class "+s.Class+" is outside the closed stimulus-class space")
	}
	if s.Origin.Class == "" || s.Origin.Identifier == "" {
		return ConsumeResult{}, store.ET1("consume", DefSIF92Identity, "Origin",
			"SIF-9-2: stimulus origin is not a complete typed reference (SIF-9-2)")
	}
	if !isSubjectTarget(s.Origin.Class) {
		return ConsumeResult{}, store.ET1("consume", DefSIF92Identity, "Origin",
			"SIF-9-2: stimulus origin class "+s.Origin.Class+" is outside the closed typed target set")
	}
	if isDiscoveryExpression(s.Origin.Identifier) {
		return ConsumeResult{}, store.ET1("consume", DefSIF92Identity, "Origin",
			"SIF-9-2: stimulus origin identifier is a discovery expression form, not an L1 identity: "+s.Origin.Identifier)
	}
	if len(s.TargetScope) == 0 {
		return ConsumeResult{}, store.ET1("consume", DefSIF92Identity, "Target Scope",
			"SIF-9-2: the stimulus target scope is empty (SIF-9-2)")
	}
	if s.Sequence == "" {
		return ConsumeResult{}, store.ET1("consume", DefSIF92Identity, "Sequence",
			"SIF-9-2: the stimulus issuance sequence is empty (SIF-9-4; SCR-9-5)")
	}
	// SA-9-1 — origin attestation for the external-origin class (ST-9-6).
	if s.Class == ST6 && !s.Attested {
		return ConsumeResult{}, store.ET1("consume", DefSA91Origin, "Origin",
			"SA-9-1: ST-9-6 external-origin stimulus arrived without origin attestation")
	}

	// 2. Admissibility scans (SA-9-3, SA-9-4, SCR-9-6, SA-9-7). The first
	// refusal materialises a typed-failure record; the offending scope is
	// never persisted.
	if hit := scanKeys(s.TargetScope, trustMarkers); hit != "" {
		return p.stimulusTypedFailure(s, DefSA93Trust,
			"SA-9-3: stimulus target scope element "+hit+" carries trust vocabulary — trust is never evaluated, carried or persisted by machinery")
	}
	if hit := scanKeys(s.TargetScope, contentMarkers); hit != "" {
		return p.stimulusTypedFailure(s, DefSA94Content,
			"SA-9-4: stimulus target scope element "+hit+" carries inline evaluation content — inputs are pinned typed references, never inline content")
	}
	if hit := scanKeys(s.TargetScope, inferenceMarkers); hit != "" {
		return p.stimulusTypedFailure(s, DefSCR96Inference,
			"SCR-9-6: stimulus target scope element "+hit+" carries automatic inference vocabulary — machinery never self-authorises a governance act")
	}
	if hit := scanKeys(s.TargetScope, pauseMarkers); hit != "" {
		return p.stimulusTypedFailure(s, DefSA97Pause,
			"SA-9-7: stimulus target scope element "+hit+" carries pause-gated capability vocabulary — the standing pauses are never lifted by machinery")
	}

	// 3. Idempotency (SCR-9-4).
	key, err := stimulusIdempotencyKey(s)
	if err != nil {
		return ConsumeResult{}, err
	}
	existing, err := p.Enumerate()
	if err != nil {
		return ConsumeResult{}, err
	}
	duplicateOf := ""
	for _, r := range existing {
		if r.RecordKind != KindStimulusRecord {
			continue
		}
		if k, ok := r.LifecyclePayload["idempotency-key"].(string); ok && k == key {
			duplicateOf = r.Id
			break
		}
	}
	if duplicateOf != "" {
		rec, err := p.admitStimulusRecord(s, map[string]any{
			"handling":        "duplicate",
			"stimulus-class":  s.Class,
			"idempotency-key": key,
			"duplicate-of":    duplicateOf,
			"origin":          renderSubjectReference(s.Origin),
		}, "duplicate", key, nil)
		if err != nil {
			return ConsumeResult{}, err
		}
		return ConsumeResult{Record: rec, Duplicate: true, Outcome: OutcomeDuplicateHandling}, nil
	}

	// 4. Input admissibility (RIC-9-3): every pinned re-evaluation input is a
	// well-formed typed reference that exists in the certified estate.
	for _, in := range inputs {
		if in.Class == "" || in.Identifier == "" {
			return p.stimulusTypedFailure(s, DefRIC93Inputs,
				"RIC-9-3: a pinned re-evaluation input is not a complete typed reference")
		}
		if !isSubjectTarget(in.Class) {
			return p.stimulusTypedFailure(s, DefRIC93Inputs,
				"RIC-9-3: pinned re-evaluation input class "+in.Class+" is outside the closed typed target set")
		}
		if isDiscoveryExpression(in.Identifier) {
			return p.stimulusTypedFailure(s, DefRIC93Inputs,
				"RIC-9-3: pinned re-evaluation input identifier is a discovery expression form: "+in.Identifier)
		}
		exists, err := p.store.Exists(storeRecordRef(in))
		if err != nil {
			return ConsumeResult{}, err
		}
		if !exists {
			return p.stimulusTypedFailure(s, DefRIC93Inputs,
				"RIC-9-3: pinned re-evaluation input "+renderSubjectReference(fromReevalRef(in))+" does not exist in the certified estate (A-1 posture)")
		}
	}

	// 5. Success — the consumed STIMULUS-RECORD; the declared request is
	// returned for evaluation when inputs are pinned (SCR-9-2 output (a)).
	payload := map[string]any{
		"handling":        "consumed",
		"stimulus-class":  s.Class,
		"idempotency-key": key,
		"origin":          renderSubjectReference(s.Origin),
	}
	var extraProv map[string]any
	var request *reeval.Request
	if len(inputs) > 0 {
		rendered := make([]string, 0, len(inputs))
		for _, in := range inputs {
			rendered = append(rendered, in.Class+":"+in.Identifier)
		}
		id, _, err := machineryIdentity(recordSeed{
			kind:     KindStimulusRecord,
			subject:  renderSubjectReference(s.Origin),
			scope:    s.TargetScope,
			sequence: s.Sequence,
			handling: "consumed",
			key:      key,
		})
		if err != nil {
			return ConsumeResult{}, err
		}
		payload["reeval-request"] = map[string]any{
			"trigger":  ClassLifecycle + ":" + id,
			"inputs":   toAnySlice(rendered),
			"declared": true,
		}
		extraProv = map[string]any{"inputs-bound": toAnySlice(rendered)}
		request = &reeval.Request{
			Trigger: reeval.Reference{Class: ClassLifecycle, Identifier: id},
			Inputs:  inputs,
			Scope: map[string]any{
				"surface":        "determinations",
				"frame":          "lifecycle-issued re-evaluation",
				"stimulus-class": s.Class,
			},
		}
	}
	rec, err := p.admitStimulusRecord(s, payload, "consumed", key, extraProv)
	if err != nil {
		return ConsumeResult{}, err
	}
	outcome := OutcomeRecordOnly
	if request != nil {
		outcome = OutcomeRequestAndRecord
	}
	return ConsumeResult{Record: rec, Request: request, Outcome: outcome}, nil
}

// stimulusTypedFailure materialises the typed-failure STIMULUS-RECORD
// (SCR-9-3): the failure is recorded fail closed — the offending scope is
// never persisted; the record carries the failure code and the stimulus
// identity only.
func (p *Path) stimulusTypedFailure(s Stimulus, code, detail string) (ConsumeResult, error) {
	rec, err := p.admitStimulusRecord(s, map[string]any{
		"handling":       "typed-failure",
		"failure-code":   code,
		"failure-detail": detail,
		"class-tag":      s.Class,
		"origin":         renderSubjectReference(s.Origin),
	}, "typed-failure", code, nil)
	if err != nil {
		return ConsumeResult{}, err
	}
	return ConsumeResult{Record: rec, Outcome: OutcomeTypedFailure}, nil
}

// admitStimulusRecord assembles and admits a STIMULUS-RECORD for the
// stimulus under the named handling posture. The scope carried by the record
// is the sanitized machinery scope (handling + stimulus class); the caller's
// target scope is carried only on the consumed-success path, where it has
// already passed the admissibility scans.
func (p *Path) admitStimulusRecord(s Stimulus, payload map[string]any, handling, key string, extraProv map[string]any) (gen.Lifecycle, error) {
	scope := map[string]any{"handling": handling, "stimulus-class": s.Class}
	if handling == "consumed" {
		scope = s.TargetScope
	}
	routing := machineryRouting(machineryStimulusHandling, handling, map[string]any{
		"stimulus-class": s.Class,
		"failure-code":   payload["failure-code"],
		"duplicate-of":   payload["duplicate-of"],
	})
	rec, err := newRecord(recordSeed{
		kind:            KindStimulusRecord,
		state:           StateNotApplicable,
		subject:         renderSubjectReference(s.Origin),
		scope:           scope,
		payload:         payload,
		handling:        handling,
		key:             key,
		sequence:        s.Sequence,
		routing:         routing,
		provenanceExtra: extraProv,
	})
	if err != nil {
		return gen.Lifecycle{}, err
	}
	if _, err := p.Admit(rec); err != nil {
		return gen.Lifecycle{}, err
	}
	return rec, nil
}

// storeRecordRef converts a reeval reference into a provider record
// reference for existence resolution (RIC-9-3; A-1 posture — machinery-gate
// existence, never an admission check).
func storeRecordRef(r reeval.Reference) store.RecordRef {
	return store.RecordRef{Class: r.Class, ID: r.Identifier}
}

// fromReevalRef converts a reeval reference into the machinery-local
// reference form for rendering.
func fromReevalRef(r reeval.Reference) Reference {
	return Reference{Class: r.Class, Identifier: r.Identifier}
}
