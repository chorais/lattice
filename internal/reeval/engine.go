package reeval

import (
	"crypto/sha256"
	"encoding/hex"

	assertion "github.com/chorais/lattice/internal/assertion"
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	understanding "github.com/chorais/lattice/internal/understanding"

	"gopkg.in/yaml.v3"
)

// The RE-EVALUATE engine (S-1; ECOS-F:9:2 D-1; AUTHORITY-ECOS-F-9-4-COMMISSION-01
// D-1..D-5). The engine evaluates a request against the certified estate and
// resolves it to exactly one outcome in the closed outcome space (INV-9-11),
// admitted as exactly one durable ECOS-REEVAL record through the certified
// admission pipeline (INV-9-17).
//
// Evaluation order (each stage fails closed typed before the next runs;
// nothing persists on any failure path):
//
//	1. trust gate — Layer-B use-time trust through the certified
//	   understanding estate (REQ-9-07; INV-9-8); refusal is FF-10 and
//	   nothing is persisted;
//	2. grade-2 request admissibility — conditions under which no admissible
//	   ECOS-REEVAL record could exist: zero pinned inputs (A-5), an untyped
//	   or out-of-set reference (A-2; INV-9-2/9-15), an empty requested scope
//	   (the class contract requires a non-empty mapping), trust vocabulary in
//	   the scope keys (A-3; INV-9-13 posture) or prohibited machinery
//	   vocabulary in the scope keys (A-6; INV-9-14 posture). Each is a typed
//	   error; nothing is persisted and no record is minted;
//	3. derivation — the deterministic estate-grounded rules (E1/E2/E3) with
//	   grade-1 admissibility: a dangling reference (A-1) or pause-gated scope
//	   vocabulary (A-7) resolves to a RO-5 record (first-class outcome) plus
//	   a typed deficiency; operational failure is a typed error and persists
//	   nothing;
//	4. record construction and admission — the deterministic record is
//	   admitted through Path.Admit (INV-9-17). A re-evaluation of an
//	   identical request against the unchanged estate produces the identical
//	   record identity, so the certified ET-1 duplicate refusal is the
//	   intended fail-closed posture (CR-9 delta register).
//
// Determinism (REQ-9-03; M7-3): equivalent requests with identical pinned
// inputs against the same certified state produce byte-identical records —
// the record identity, provenance, evaluation basis, routing record, replay
// context and canonical evaluation digest are all pure functions of the
// request and the certified estate (INV-9-4: the pinned ordered input set,
// never ambient state). The record is acyclic: it references its inputs and
// trigger, never any ECOS-REEVAL record (Supersedes/DerivedFrom remain nil
// on engine construction).

// Engine is the RE-EVALUATE engine over the certified estate: the provider
// surface for existence checks, the three persistence paths for
// estate-grounded consumption, and the pinned register revision.
type Engine struct {
	store            store.Store
	reeval           *Path
	understanding    *understanding.Path
	assertion        *assertion.Path
	registerRevision int
}

// NewEngine constructs the engine over the given provider. The register
// revision must be sourced from the Canonical Contract Register (Revision
// 14), never invented.
func NewEngine(s store.Store, registerRevision int) (*Engine, error) {
	if s == nil {
		return nil, store.ET1("new", "", "", "provider must not be nil")
	}
	reevalPath, err := New(s, registerRevision)
	if err != nil {
		return nil, err
	}
	understandingPath, err := understanding.New(s, registerRevision)
	if err != nil {
		return nil, err
	}
	assertionPath, err := assertion.New(s, registerRevision)
	if err != nil {
		return nil, err
	}
	return &Engine{
		store:            s,
		reeval:           reevalPath,
		understanding:    understandingPath,
		assertion:        assertionPath,
		registerRevision: registerRevision,
	}, nil
}

// Request is an evaluation request (ECOS-F:9:2 D-2 §A request block): a
// typed trigger origin, the ordered pinned input set, and the requested
// scope. The scope is a descriptive declaration only — it never decides
// anything (REQ-9-05; INV-9-6).
type Request struct {
	Trigger Reference
	Inputs  []Reference
	Scope   map[string]any
}

// Deficiency is the typed grade-1 deficiency carried by a RO-5 outcome
// (REQ-9-10): the admissibility rule violated, the surface it was violated
// on, and the fail-closed detail. It is a condition surface, not a record.
type Deficiency struct {
	Code    string
	Surface string
	Detail  string
}

// Outcome is the engine's evaluation result: exactly one closed-space
// outcome class (INV-9-11), the admitted record, and — for RO-5 — the typed
// deficiency. The outcome carries no authority: it changes nothing by itself
// (REQ-9-05; every outcome is routed to governance as data, INV-9-5).
type Outcome struct {
	Class      string
	Record     gen.Reeval
	Deficiency *Deficiency
}

// Evaluate performs one governed re-evaluation: trust gate → grade-2
// admissibility → derivation → record admission. See the package and type
// documentation for the binding stage order.
func (e *Engine) Evaluate(req Request, useInputs understanding.EvaluationInputs) (Outcome, error) {
	// 1. Trust gate — Layer-B use-time trust through the certified
	// understanding estate (REQ-9-07). Refusal is FF-10: the use does not
	// proceed, nothing is recorded, no fallback exists (INV-9-8).
	verdict, err := understanding.EvaluateAtUse(useInputs)
	if err != nil {
		return Outcome{}, store.ET1("evaluate", understanding.FF10, "",
			"trust gate refused the evaluation at use: "+err.Error())
	}
	if !verdict.Permitted {
		return Outcome{}, store.ET1("evaluate", understanding.FF10, "",
			"trust gate refused the evaluation at use: "+verdict.RefusalReason)
	}
	// 2. Grade-2 request admissibility — typed error, nothing persisted.
	if err := checkGradeTwo(req); err != nil {
		return Outcome{}, err
	}
	// 3. Derivation — grade-1 classification and the deterministic
	// estate-grounded rules. Operational failure is a typed error.
	class, basis, def, err := e.derive(req)
	if err != nil {
		return Outcome{}, err
	}
	// 4. Record construction and admission through the certified pipeline.
	rec, err := e.construct(req, class, basis, def)
	if err != nil {
		return Outcome{}, err
	}
	if _, err := e.reeval.Admit(rec); err != nil {
		return Outcome{}, err
	}
	return Outcome{Class: class, Record: rec, Deficiency: def}, nil
}

// checkGradeTwo realises the grade-2 request admissibility surface: the
// conditions under which no admissible ECOS-REEVAL record could exist, so
// the engine refuses before any record is minted (nothing is persisted, no
// RO-5 outcome is produced). The checks are request-shape checks; the
// estate is never consulted.
func checkGradeTwo(req Request) error {
	// A-5 — a re-evaluation with zero pinned inputs is inadmissible (the
	// class contract carries the admission posture forward to the request
	// frame: no admissible record could pin zero inputs).
	if len(req.Inputs) == 0 {
		return store.ET1("evaluate", ff9, "Pinned Inputs",
			"A-5: the request pins zero inputs — a re-evaluation with zero pinned inputs is inadmissible (FF-9 on violation)")
	}
	// A-2 / INV-9-2 / INV-9-15 — every reference (trigger and inputs) must
	// be a typed reference over the closed typed target set.
	if err := checkReferenceFrame(req.Trigger); err != nil {
		return err
	}
	for _, in := range req.Inputs {
		if err := checkReferenceFrame(in); err != nil {
			return err
		}
	}
	// Requested Scope — the class contract requires a non-empty mapping; an
	// empty scope could never be carried by an admissible record.
	if len(req.Scope) == 0 {
		return store.ET1("evaluate", ff9, "Requested Scope",
			"the requested scope is empty — the class contract requires a non-empty mapping (grade-2 admissibility)")
	}
	// A-3 — no trust verdict travels in the request scope (INV-9-13
	// posture; the must-not-travel vocabulary, verbatim).
	if hit := scanKeys(req.Scope, trustMarkers); hit != "" {
		return store.ET1("evaluate", ff9, "Requested Scope",
			"A-3: requested scope element "+hit+" carries trust vocabulary — inputs carry no trust verdict (INV-9-13 posture)")
	}
	// A-6 — the request scope carries no prohibited machinery (INV-9-14
	// posture; the absence-guarantee vocabulary).
	if hit := scanKeys(req.Scope, machineryMarkers); hit != "" {
		return store.ET1("evaluate", ff8, "Requested Scope",
			"A-6: requested scope element "+hit+" carries prohibited machinery vocabulary (INV-9-14 posture)")
	}
	return nil
}

// derive classifies the request against the estate: grade-1 admissibility
// (A-1 existence, A-7 pause respect) resolves to RO-5 plus a typed
// deficiency; otherwise the deterministic estate-grounded rules fire in
// order — E1 (successor detection), E2 (review-due), E3 (default). The
// derivation is read-only over the estate (A-4): enumeration and retrieval
// never write anything.
func (e *Engine) derive(req Request) (string, evaluationBasis, *Deficiency, error) {
	// Grade-1 A-1 — certified existence: every referenced trigger and input
	// must exist in the certified estate. Dangling references resolve to a
	// RO-5 record (first-class outcome; grade-1), not a silent grant.
	for _, ref := range append([]Reference{req.Trigger}, req.Inputs...) {
		present, err := e.store.Exists(store.RecordRef{Class: ref.Class, ID: ref.Identifier})
		if err != nil {
			return "", evaluationBasis{}, nil, store.ET1("evaluate", ff9, "Reference",
				"existence check failed for "+renderTriggerOrigin(ref)+": "+err.Error())
		}
		if !present {
			basis := evaluationBasis{
				trigger:    renderTriggerOrigin(req.Trigger),
				inputs:     renderInputs(req.Inputs),
				scope:      req.Scope,
				rule:       DefA1Existence,
				deficiency: DefA1Existence,
				rationale:  "referenced record " + renderTriggerOrigin(ref) + " does not exist in the certified estate (A-1)",
			}
			def := &Deficiency{Code: DefA1Existence, Surface: renderTriggerOrigin(ref),
				Detail: "A-1: the referenced record does not exist in the certified estate"}
			return RO5, basis, def, nil
		}
	}
	// Grade-1 A-7 — pause respect: scope keys that would exercise a paused
	// capability are inadmissible while the thirteen standing pauses remain
	// UNLIFTED; the condition resolves to RO-5 (BX-9-6).
	if hit := scanKeys(req.Scope, pauseMarkers); hit != "" {
		basis := evaluationBasis{
			trigger:    renderTriggerOrigin(req.Trigger),
			inputs:     renderInputs(req.Inputs),
			scope:      req.Scope,
			rule:       DefA7Pause,
			deficiency: DefA7Pause,
			rationale:  "requested scope element " + hit + " would exercise a paused capability (A-7; BX-9-6)",
		}
		def := &Deficiency{Code: DefA7Pause, Surface: "Requested Scope." + hit,
			Detail: "A-7: the requested scope carries pause-gated capability vocabulary"}
		return RO5, basis, def, nil
	}
	// E1 — successor detection (the estate-grounded reconsideration rule):
	// for each pinned input in order, enumerate the input's class estate in
	// canonical order and detect the first record other than the input whose
	// Supersedes lineage names the input. FB-GOVERNANCE-RECORDS and
	// FF-EVOLUTION-CANDIDATE carry no Supersedes surface and are skipped
	// (they fall through to the next rule).
	for _, in := range req.Inputs {
		var successors []string
		switch in.Class {
		case ClassUnderstandingRef:
			recs, err := e.understanding.Enumerate()
			if err != nil {
				return "", evaluationBasis{}, nil, store.ET1("evaluate", ff9, "",
					"estate enumeration failed for "+ClassUnderstandingRef+": "+err.Error())
			}
			for _, rec := range recs {
				if rec.Id == in.Identifier {
					continue
				}
				if supersedesRecord(rec.Supersedes, in.Class, in.Identifier) {
					successors = append(successors, rec.Id)
				}
			}
		case ClassAssertionRef:
			recs, err := e.assertion.Enumerate()
			if err != nil {
				return "", evaluationBasis{}, nil, store.ET1("evaluate", ff9, "",
					"estate enumeration failed for "+ClassAssertionRef+": "+err.Error())
			}
			for _, rec := range recs {
				if rec.Id == in.Identifier {
					continue
				}
				if supersedesRecord(rec.Supersedes, in.Class, in.Identifier) {
					successors = append(successors, rec.Id)
				}
			}
		default:
			continue
		}
		for _, id := range successors {
			successor := in.Class + ":" + id
			basis := evaluationBasis{
				trigger:   renderTriggerOrigin(req.Trigger),
				inputs:    renderInputs(req.Inputs),
				scope:     req.Scope,
				rule:      "E1-successor",
				successor: successor,
				rationale: "successor detected: " + successor + " supersedes pinned input " + renderTriggerOrigin(in),
			}
			return RO1, basis, nil, nil
		}
	}
	// E2 — review-due: the requested scope carries a non-empty `review`
	// element naming a review-due surface.
	if nonEmptyProvenanceElement(req.Scope, "review") {
		basis := evaluationBasis{
			trigger:   renderTriggerOrigin(req.Trigger),
			inputs:    renderInputs(req.Inputs),
			scope:     req.Scope,
			rule:      "E2-review-due",
			review:    req.Scope["review"],
			rationale: "the requested scope carries a review-due element (E2)",
		}
		return RO4, basis, nil, nil
	}
	// E3 — default: no estate-grounded rule fired; the deterministic
	// no-reconsideration finding (REQ-9-10).
	basis := evaluationBasis{
		trigger:   renderTriggerOrigin(req.Trigger),
		inputs:    renderInputs(req.Inputs),
		scope:     req.Scope,
		rule:      "E3-default",
		rationale: "no estate-grounded rule fired: no successor detected and no review-due element present",
	}
	return RO3, basis, nil, nil
}

// supersedesRecord reports whether a Supersedes lineage names the given
// record (the successor-detection match predicate).
func supersedesRecord(refs []gen.RecordReference, class, id string) bool {
	for _, sup := range refs {
		if sup.TargetClass == class && sup.Identifier == id {
			return true
		}
	}
	return false
}

// renderInputs renders the ordered pinned input set as the ordered
// `class:identifier` string list (REQ-9-03 determinism basis).
func renderInputs(inputs []Reference) []string {
	out := make([]string, 0, len(inputs))
	for _, in := range inputs {
		out = append(out, renderTriggerOrigin(in))
	}
	return out
}

// requestFingerprint is the canonical request fingerprint surface: the
// trigger, the ordered pinned inputs, the requested scope and the resolved
// rule key. The digest of its canonical rendering is the record identity
// source — equivalent requests against the same certified state yield the
// identical identity (REQ-9-03; INV-9-4).
type requestFingerprint struct {
	Trigger string         `yaml:"trigger"`
	Inputs  []string       `yaml:"inputs"`
	Scope   map[string]any `yaml:"scope"`
	Rule    string         `yaml:"rule"`
}

// construct builds the deterministic ECOS-REEVAL record for the classified
// outcome: identity and producing-event from the request fingerprint, the
// full carriage floor, the governance routing payload (REQ-9-04), the fully
// pinned replay context (REQ-9-08; INV-9-16), and the canonical evaluation
// digest over the digest-input surface (INV-9-9). The record is acyclic: it
// carries no Supersedes or DerivedFrom lineage to any ECOS-REEVAL record.
func (e *Engine) construct(req Request, class string, basis evaluationBasis, def *Deficiency) (gen.Reeval, error) {
	rule := basis.rule
	if class == RO5 && def != nil {
		rule = def.Code
	}
	fp, err := yaml.Marshal(requestFingerprint{
		Trigger: renderTriggerOrigin(req.Trigger),
		Inputs:  renderInputs(req.Inputs),
		Scope:   req.Scope,
		Rule:    rule,
	})
	if err != nil {
		return gen.Reeval{}, store.ET1("construct", ff9, "", "request fingerprint rendering failed: "+err.Error())
	}
	sum := sha256.Sum256(fp)
	hx := hex.EncodeToString(sum[:])
	rec := gen.Reeval{
		Id:                      "reeval-" + hx[:28],
		Namespace:               NamespaceReeval,
		Name:                    "re-evaluation-record",
		Version:                 "1.0.0",
		TriggerOrigin:           renderTriggerOrigin(req.Trigger),
		PinnedInputs:            pinnedRefs(req.Inputs),
		RequestedScope:          req.Scope,
		OutcomeClass:            class,
		EvaluationBasis:         basisMap(basis),
		GovernanceRoutingRecord: governanceRouting(class, basis),
		ReplayContext:           e.replayContext(req, class),
		Authority:               "Programme Authority (ECOS charter lineage)",
		Provenance: map[string]any{
			"producing-event":   "reeval-event-" + hx[28:56],
			"domain":            "ECOS",
			"authority-posture": "direct authority under the Programme Authority charter lineage",
			"lineage":           "initial realisation generation; no predecessor ECOS-REEVAL record",
			"inputs-bound":      boundInputs(req.Inputs),
		},
		Metadata: map[string]any{},
	}
	digest, err := ComputeDigest(rec)
	if err != nil {
		return gen.Reeval{}, err
	}
	rec.CanonicalEvaluationDigest = digest
	return rec, nil
}

// pinnedRefs renders the ordered pinned input set as typed RecordReferences
// (INV-9-15: {target_class, identifier} only — no locator, no copy).
func pinnedRefs(inputs []Reference) []gen.RecordReference {
	out := make([]gen.RecordReference, 0, len(inputs))
	for _, in := range inputs {
		out = append(out, gen.RecordReference{TargetClass: in.Class, Identifier: in.Identifier})
	}
	return out
}

// boundInputs renders the inputs-bound provenance element (A-5): the sorted
// ordered input set as `class:identifier` strings.
func boundInputs(inputs []Reference) []any {
	strs := renderInputs(inputs)
	// Sort deterministically (the element is the binding declaration; the
	// ordered set itself is carried by Pinned Inputs).
	for i := 1; i < len(strs); i++ {
		for j := i; j > 0 && strs[j] < strs[j-1]; j-- {
			strs[j], strs[j-1] = strs[j-1], strs[j]
		}
	}
	out := make([]any, len(strs))
	for i, s := range strs {
		out[i] = s
	}
	return out
}

// basisMap renders the evaluation basis into its carriage form. The keys are
// marker-clean (the carriage scans are key-based); only the applicable
// rule-specific elements are carried.
func basisMap(b evaluationBasis) map[string]any {
	m := map[string]any{
		"trigger": b.trigger,
		"inputs":  toAnySlice(b.inputs),
		"scope":   b.scope,
		"rule":    b.rule,
	}
	if b.successor != "" {
		m["successor"] = b.successor
	}
	if b.review != nil {
		m["review"] = b.review
	}
	if b.deficiency != "" {
		m["deficiency"] = b.deficiency
	}
	if b.rationale != "" {
		m["rationale"] = b.rationale
	}
	return m
}

func toAnySlice(strs []string) []any {
	out := make([]any, len(strs))
	for i, s := range strs {
		out[i] = s
	}
	return out
}

// replayContext builds the fully pinned replay context (REQ-9-08; INV-9-16):
// the nil-resolver posture (VL-9 disposition — nil is a pinned, replayable
// value), the trigger state at the pinned register revision, the per-input
// digest pins, the scope content and the governing rule set. No unpinned
// ambient input exists; nothing is approximated.
func (e *Engine) replayContext(req Request, class string) map[string]any {
	digests := map[string]any{}
	for _, in := range req.Inputs {
		key := renderTriggerOrigin(in)
		if in.Class == ClassUnderstandingRef {
			present, err := e.store.Exists(store.RecordRef{Class: in.Class, ID: in.Identifier})
			if err == nil && present {
				rec, err := e.understanding.Retrieve(in.Identifier)
				if err == nil {
					if digest, err := understanding.ComputeDigest(rec); err == nil {
						digests[key] = digest
						continue
					}
				}
			}
		}
		// No digest surface exists for this input (non-understanding class,
		// or a dangling reference in the RO-5 posture): the pin is the honest
		// identity carriage, never an invented digest (CR-9 delta register).
		digests[key] = "identity-carriage:" + key
	}
	return map[string]any{
		"resolver-state": "nil",
		"trigger-state":  renderTriggerOrigin(req.Trigger) + "@revision-" + itoa(e.registerRevision),
		"input-digests":  digests,
		"scope-content":  req.Scope,
		"rule-set":       ruleKeySet,
	}
}

// itoa renders a small non-negative revision number without strconv
// ceremony (the revision is a pinned register constant).
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
