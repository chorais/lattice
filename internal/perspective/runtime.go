// Perspective Runtime Infrastructure — the WS-C M-C1-1 realisation of the
// DG-10 runtime stage RS-3 (Perspective Execution; owner WS-C-1 per the
// DG-10 Runtime Mapping), under AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 and
// its Addendum-01 (milestone acceptance gates) / Addendum-02 (verification
// test matrix).
//
// M-C1-1 scope: Perspective Runtime · Perspective Loading · Perspective
// Invocation · Perspective Resolution (WS-C Commission §6). The runtime is
// the first execution-time interpretive surface of the Understanding Layer:
// it loads and resolves FA-PERSPECTIVE records from the certified store and
// executes them as bounded interpretive capability — Perspective = Why
// (DG-06 DP-P1).
//
// Discipline (binding throughout):
//
//	Doctrine is fixed: DG-06 (PC-1..PC-3, DP-P1..DP-P10), DG-08 (Provider
//	  Identity is provenance, never authority), DG-09 (the runtime consumes
//	  visibility, never determines it), DG-10 (RS-3 ownership). No closed DG
//	  determination is reopened.
//	No new contract classes (register revision 18 standing rule): the
//	  runtime consumes existing FA-PERSPECTIVE records exclusively. It
//	  performs no store writes — the execution outcome is a condition, never
//	  a record; nothing is persisted, cached or carried beyond the call.
//	Typed failures only (WP-02 §5): every refusal is an ET-1 structural
//	  error; record absence is the provider's ET-2 explicit degradation,
//	  surfaced unchanged (RAT-C1-F1 typed-refusal posture). No untyped error
//	  crosses the runtime boundary.
//	Explicit None is a first-class posture (DG-06 DP-P9, ADR-0123 D-6): a
//	  nil reference resolves as explicit None — nothing is fabricated
//	  (RAT-C1-D1).
//	PC-2 boundary: the runtime structurally exposes no confidence-mutation,
//	  visibility, knowledge-creation or governance surface, and refuses any
//	  perspective configuration carrying such directives (RAT-C1-F2..F5).
//	Replay support (PC-3, M-C1-1 gate): every execution derives a replay pin
//	  reconstructable from the persisted FA-PERSPECTIVE record alone; the
//	  invocation surface is deterministic — identical inputs yield an
//	  identical execution digest.
package perspective

import (
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// ClassPerspective is the FA-PERSPECTIVE contract class (fa-knowledge.yaml;
// ADR-0121 Perspectives and Lenses).
const ClassPerspective = "FA-PERSPECTIVE"

// Lifecycle states of the FA-PERSPECTIVE six-state lifecycle (ADR-0121 D-7
// pos 1, E-ENUM-MEMBERSHIP). Transitions are governance acts (D-9).
const (
	LifecycleDraft      = "Draft"
	LifecycleReview     = "Review"
	LifecycleApproved   = "Approved"
	LifecycleActive     = "Active"
	LifecycleSuperseded = "Superseded"
	LifecycleArchived   = "Archived"
)

// lifecycleStates is the closed lifecycle set (ADR-0121 D-7 pos 1).
var lifecycleStates = map[string]bool{
	LifecycleDraft:      true,
	LifecycleReview:     true,
	LifecycleApproved:   true,
	LifecycleActive:     true,
	LifecycleSuperseded: true,
	LifecycleArchived:   true,
}

// envelopeDocument is the canonical record envelope (revision / type /
// object) shared by every contract family's certified carrier.
type envelopeDocument struct {
	Revision int             `yaml:"revision"`
	Type     string          `yaml:"type"`
	Object   gen.Perspective `yaml:"object"`
}

// Loaded is a conformant FA-PERSPECTIVE record lifted from the certified
// store. The record is consumed read-only; Loaded derives nothing and
// carries no authority — a perspective is provenance and posture, never
// governance (DG-06 DP-P10; DG-08 DP-ID-C).
type Loaded struct {
	// Record is the decoded contract object exactly as persisted.
	Record gen.Perspective
	// Reference is the typed record reference back to the persisted record
	// (locator-free; INV-8-20).
	Reference gen.RecordReference
	// Revision is the envelope revision of the loaded document.
	Revision int
}

// Executable reports whether the loaded perspective is in an executable
// lifecycle state. Only Lifecycle Active executes: Draft/Review/Approved are
// pre-governance states (transitions are governance acts, ADR-0121 D-9) and
// Superseded/Archived are retired — versions are immutable once superseded
// and are retained for replay and audit (INV-3), which is exactly the
// historical-replay posture RAT-C1-D5 exercises. Executing a perspective
// outside its governance-released state would bypass D-9 governance and is
// refused typed.
func (l *Loaded) Executable() error {
	if l.Record.Lifecycle != LifecycleActive {
		return store.ET1("invoke", "E-ENUM-MEMBERSHIP", "Lifecycle",
			"perspective "+l.Record.Id+"@"+l.Record.Version+" is in lifecycle state "+
				l.Record.Lifecycle+"; only an Active (governance-released, ADR-0121 D-9) "+
				"perspective is executable — non-Active states are refused, never coerced")
	}
	return nil
}

// Validate reports the first structural defect of a decoded perspective
// against its contract surface (fa-knowledge.yaml FA-PERSPECTIVE): declared
// identity (DP-ID-A), version as part of identification in use (ADR-0121
// D-2 pos 2), non-empty purpose, non-empty Configuration / Governance Rules
// / Scope mappings (exactly-one required fields), lifecycle closed-set
// membership (E-ENUM-MEMBERSHIP), and the INV-1 epistemic-property floor
// (perspectives never carry Fact Status or knowledge-state). Lineage and
// Metadata may be empty (contract: mapping; may be empty).
func Validate(p gen.Perspective) error {
	if !trimNonEmpty(p.Id) {
		return store.ET1("validate", "", "Id", "perspective identity must be non-empty (DG-08 DP-ID-A)")
	}
	if !trimNonEmpty(p.Version) {
		return store.ET1("validate", "", "Version", "perspective version must be non-empty; identity carries the version as part of its identification in use (ADR-0121 D-2 pos 2)")
	}
	if !trimNonEmpty(p.Purpose) {
		return store.ET1("validate", "", "Purpose", "perspective purpose must be non-empty (ADR-0121 D-2 pos 5: why the perspective exists)")
	}
	if len(p.Configuration) == 0 {
		return store.ET1("validate", "", "Configuration", "perspective configuration must be a non-empty mapping (fa-knowledge.yaml FA-PERSPECTIVE Configuration)")
	}
	if len(p.GovernanceRules) == 0 {
		return store.ET1("validate", "", "Governance Rules", "perspective governance rules must be a non-empty mapping (fa-knowledge.yaml FA-PERSPECTIVE Governance Rules)")
	}
	if len(p.Scope) == 0 {
		return store.ET1("validate", "", "Scope", "perspective scope must be a non-empty mapping (fa-knowledge.yaml FA-PERSPECTIVE Scope)")
	}
	if !lifecycleStates[p.Lifecycle] {
		return store.ET1("validate", "E-ENUM-MEMBERSHIP", "Lifecycle", "perspective lifecycle must be a member of the closed six-state set (ADR-0121 D-7 pos 1): "+p.Lifecycle)
	}
	if violation, token, ok := scanReservedDirectivesExempt(p.Configuration, mc13ProfileExemption); ok {
		return store.ET1("validate", "PC-2", violation,
			"perspective carries the prohibited directive surface "+violation+
				" (matched PC-2 reserved token "+token+"): perspectives may never mutate "+
				"knowledge or canonical confidence, override visibility or governance, or "+
				"create assertions (DG-06 PC-2 / DP-P3); the M-C1-3 Perspective Confidence "+
				"Profile carriage is the sole Authority-authorised weighting surface, and "+
				"epistemic carriage is refused by INV-1")
	}
	if violation, token, ok := scanReservedDirectives(p.GovernanceRules); ok {
		return store.ET1("validate", "PC-2", violation,
			"perspective carries the prohibited directive surface "+violation+
				" (matched PC-2 reserved token "+token+") in Governance Rules: perspectives "+
				"may never mutate knowledge or canonical confidence, override visibility or "+
				"governance, or create assertions (DG-06 PC-2 / DP-P3), and a confidence "+
				"surface in Governance Rules is confidence governance (ADDENDUM-04 §2); "+
				"epistemic carriage is refused by INV-1")
	}
	return nil
}

// Load retrieves and decodes a persisted FA-PERSPECTIVE record. Absence is
// the provider's ET-2 explicit degradation, surfaced unchanged (RAT-C1-F1:
// a missing perspective is a typed refusal, never a default or a
// substitution); a stored document that no longer validates is ET-1 from
// the provider's retrieval revalidation; a document that validates but
// decodes against the wrong envelope type is ET-1 (DecodeEnvelope).
func Load(provider store.Store, id string) (*Loaded, error) {
	if provider == nil {
		return nil, store.ET1("load", "", "", "load requires a store provider")
	}
	if !trimNonEmpty(id) {
		return nil, store.ET1("load", "", "Id", "perspective identity is declared by the caller and must be non-empty (DG-08 DP-ID-A)")
	}
	data, err := provider.Retrieve(store.RecordRef{Class: ClassPerspective, ID: id})
	if err != nil {
		return nil, err
	}
	return decode(data)
}

// Resolve resolves a carried perspective reference against the certified
// store. A nil reference is the explicit-None posture (DG-06 DP-P9; ADR-0123
// D-6): it resolves to nil, nil — absence is handled honestly, nothing is
// fabricated (RAT-C1-D1). A non-nil reference must be boundary-preserving
// before it may resolve: typed (target class FA-PERSPECTIVE), non-empty
// identifier (DG-08 DP-ID-A) and locator-free (INV-8-20 — locator-bearing
// linkage never resolves). Resolution confers no authority: a designation is
// a name that references the record, never grants it standing (ADR-0152
// posture; DG-06 DP-P10).
func Resolve(provider store.Store, ref *gen.RecordReference) (*Loaded, error) {
	if ref == nil {
		return nil, nil
	}
	if ref.TargetClass != ClassPerspective {
		return nil, store.ET1("resolve", "", "TargetClass", "perspective reference target class must be "+ClassPerspective+": "+ref.TargetClass)
	}
	if !trimNonEmpty(ref.Identifier) {
		return nil, store.ET1("resolve", "", "Identifier", "perspective reference identifier must be non-empty (DG-08 DP-ID-A)")
	}
	if ref.Locator != nil {
		return nil, store.ET1("resolve", "INV-8-20", "Locator", "perspective reference carries a persisted locator; locator-bearing linkage never resolves")
	}
	return Load(provider, ref.Identifier)
}

// decode decodes and validates a persisted perspective envelope.
func decode(data []byte) (*Loaded, error) {
	var env envelopeDocument
	if err := yaml.Unmarshal(data, &env); err != nil {
		return nil, store.ET1("decode", "", "", "stored record is not decodable: "+err.Error())
	}
	if env.Type != ClassPerspective {
		return nil, store.ET1("decode", "", "type", "stored record is not a Perspective: "+env.Type)
	}
	if err := Validate(env.Object); err != nil {
		return nil, err
	}
	return &Loaded{
		Record: env.Object,
		Reference: gen.RecordReference{
			TargetClass: ClassPerspective,
			Identifier:  env.Object.Id,
		},
		Revision: env.Revision,
	}, nil
}

// trimNonEmpty reports whether s carries a non-blank value.
func trimNonEmpty(s string) bool {
	return strings.TrimSpace(s) != ""
}
