// Lens Chain Execution & Initial Interpretive Synthesis — the WS-C-2
// realisation of the DG-10 runtime stages RS-5 (Lens Chain Execution) and
// RS-6 (Initial Interpretive Synthesis), under AUTHORITY-ECOS-F-15-WS-C-
// COMMISSION-01 ADDENDUM-09.
//
// WS-C-1 realised Why (Perspective = Why: RS-3 Perspective Execution, RS-4
// Initial Working Set). WS-C-2 realises How (Lens = How): a lens chain
// executes over the Initial Working Set exactly as produced by WS-C-1 and
// forms the Interpretive Eligibility Set — Lens = How (DG-06 DP-P1; DG-07).
//
// Scope boundary (ADDENDUM-09 §3): this package implements Lens Chain
// Execution, Interpretive Eligibility Set Formation, Interpretive Synthesis,
// Conflict Handling, Flow-Type Execution, Lens Replay and Lens Audit. It does
// NOT implement Provider Execution, Understanding Generation, Candidate
// Generation, Engram Generation or Governance Handoff — those remain WS-D
// concerns. The runtime consumes RS-3/RS-4 exactly as produced by WS-C-1
// (internal/perspective is never modified); it performs no store writes —
// every outcome is a condition, never a record.
//
// Discipline (binding throughout):
//
//	Doctrine is fixed: DG-06 (PC-1..PC-3, DP-P1..DP-P10), DG-07 (lens
//	  semantics, DP-L1..DP-L10), DG-09 (the runtime consumes visibility,
//	  never determines it — suppression narrows, never widens), DG-10 (RS-5/
//	  RS-6 ownership), DG-01 (confidence participates, never decides), D13
//	  (Perspective amends confidence = action-scoped derivation, never
//	  stored mutation). No closed DG determination is reopened.
//	No new contract classes (register revision 18 standing rule): the
//	  runtime consumes existing FA-LENS records exclusively.
//	Typed failures only (WP-02 §5): every refusal is an ET-1 structural
//	  error; record absence is the provider's ET-2 explicit degradation,
//	  surfaced unchanged. No untyped error crosses the runtime boundary.
//	Explicit None is a first-class posture (DG-06 DP-P9): a nil perspective
//	  execution resolves as explicit None — the eligibility set still forms
//	  from the working set honestly, nothing is fabricated.
//	PC-2 boundary (DG-06 PC-2; WS-C Commission §7): the runtime structurally
//	  exposes no confidence-mutation, visibility, knowledge-creation or
//	  governance surface. Lens records carrying reserved directive surfaces
//	  are refused typed at load; canonical confidence is never mutated;
//	  visibility posture only narrows; no Understanding Event, Engram or
//	  Assertion is ever created (AC-C2-9..11).
//	Conflict execution (ADR-0123 D5): field-level resolution within a lens's
//	  declared modes; composition-level precedence where lens-level
//	  resolutions combine across lenses; chain order determinism. Governance-
//	  class conflicts resolve only through Abort or Escalate as declared by
//	  lens governance — protection is enforced by execution, never negotiated.
//	Replay support (PC-3; AC-C2-6): every execution derives a replay pin
//	  reconstructable from the persisted records and request inputs alone;
//	  replay reproduces the execution and refuses drift typed.
//
// Silent routings (disclosed posture — recorded here and in the WS-C-2-D8
// reference guide, never silently assumed):
//
//	Partitioned flow (the Federated flow type, value-carried): distributed
//	  binding semantics are SILENT in DG-07 → WS-D; this runtime realises
//	  responsibility-grade interpretation (disjoint class partitions, one
//	  primary interpretation lineage) and discloses the routing.
//	Rehydration substrate authenticity vs the replay pin is WS-D/provider
//	  territory: this runtime validates the substrate structurally only.
//	Engram Rehydration and Hybrid segments: mid-chain substrate source is
//	  undefined in DG-07 — Rehydration segments are refused (routing to
//	  WS-D, SILENT in doctrine, disclosed).
//	Vocabulary and Relationship Preference conflict classes have no WS-C-2
//	  surface and cannot arise (DG-07; disclosed).
package lens

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// ClassLens is the FA-LENS contract class (fa-knowledge.yaml; ADR-0121
// Perspectives and Lenses).
const ClassLens = "FA-LENS"

// Lifecycle states of the FA-LENS six-state lifecycle (ADR-0121 D-7 pos 1,
// E-ENUM-MEMBERSHIP). Transitions are governance acts (D-9).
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

// Participation postures of an executing lens (M-C1-1 finding MC11-F2
// carried forward: the runtime restricts execution to eligible lens records
// and honestly handles the disclosed postures, never substituting).
const (
	// PostureProduction: a governance-released lens executing in production
	// (Active — governance-released per ADR-0121 D-9 — or Approved).
	PostureProduction = "Production"
	// PostureProvisional: a pre-release Draft lens executing with its
	// provisional posture recorded, never coerced into production.
	PostureProvisional = "Provisional"
	// PostureReplayOnly: a retired lens (Superseded/Archived) executing
	// under historical replay only — versions are immutable once superseded
	// and retained for replay and audit (INV-3).
	PostureReplayOnly = "Replay Only"
)

// envelopeDocument is the canonical record envelope (revision / type /
// object) shared by every contract family's certified carrier.
type envelopeDocument struct {
	Revision int      `yaml:"revision"`
	Type     string   `yaml:"type"`
	Object   gen.Lens `yaml:"object"`
}

// Loaded is a conformant FA-LENS record lifted from the certified store.
// The record is consumed read-only; Loaded derives nothing and carries no
// authority — a lens is declared interpretive capability, never governance
// (DG-07; DG-08 DP-ID-C).
type Loaded struct {
	// Record is the decoded contract object exactly as persisted.
	Record gen.Lens
	// Reference is the typed record reference back to the persisted record
	// (locator-free; INV-8-20).
	Reference gen.RecordReference
	// Revision is the envelope revision of the loaded document.
	Revision int
}

// Participation reports the lens's execution posture. Production posture:
// Lifecycle Active/Approved. Draft lenses execute Provisionally — the
// posture is recorded on every stage the lens participates in, never coerced
// into production. Review is a pre-release governance state that is refused
// (transitions are governance acts, ADR-0121 D-9). Superseded/Archived
// lenses are retired: refused in production (executing a retired lens would
// bypass D-9 governance), admitted as Replay Only under historical replay —
// versions are immutable once superseded and are retained for replay and
// audit (INV-3; the historical-replay posture RAT-C1-D5 exercises).
func (l *Loaded) Participation(replay bool) (posture string, provisional bool, err error) {
	switch l.Record.Lifecycle {
	case LifecycleActive, LifecycleApproved:
		return PostureProduction, false, nil
	case LifecycleDraft:
		return PostureProvisional, true, nil
	case LifecycleReview:
		return "", false, store.ET1("execute", "E-ENUM-MEMBERSHIP", "Lifecycle",
			"lens "+l.Record.Id+"@"+l.Record.Version+" is in lifecycle state Review; "+
				"only an Active/Approved lens executes in production (transitions are "+
				"governance acts, ADR-0121 D-9) and Review lenses execute under no posture — "+
				"non-executable states are refused, never coerced")
	case LifecycleSuperseded, LifecycleArchived:
		if replay {
			return PostureReplayOnly, true, nil
		}
		return "", false, store.ET1("execute", "E-ENUM-MEMBERSHIP", "Lifecycle",
			"lens "+l.Record.Id+"@"+l.Record.Version+" is in lifecycle state "+
				l.Record.Lifecycle+"; a retired lens refuses production execution — it is "+
				"retained immutable for replay and audit (INV-3) and executes only under "+
				"historical replay posture")
	default:
		return "", false, store.ET1("execute", "E-ENUM-MEMBERSHIP", "Lifecycle",
			"lens "+l.Record.Id+"@"+l.Record.Version+" carries unknown lifecycle state "+
				l.Record.Lifecycle)
	}
}

// Validate reports the first structural defect of a decoded lens against its
// contract surface (fa-knowledge.yaml FA-LENS): declared identity (DP-ID-A),
// version as part of identification in use (ADR-0121 D-2 pos 2), non-empty
// purpose, non-empty Configuration / Governance Rules / Scope mappings
// (exactly-one required fields), lifecycle closed-set membership
// (E-ENUM-MEMBERSHIP), the PC-2 reserved-directive floor (no exemptions —
// lens records never carry confidence, visibility, assertion, authority,
// fact-status or knowledge-state surfaces; the perspective Confidence
// Profile exemption is perspective-only and never extends to lenses), and
// boundary preservation of any declared Vocabulary references (INV-8-20).
// Lineage and Metadata may be empty (contract: mapping; may be empty).
func Validate(p gen.Lens) error {
	if !trimNonEmpty(p.Id) {
		return store.ET1("validate", "", "Id", "lens identity must be non-empty (DG-08 DP-ID-A)")
	}
	if !trimNonEmpty(p.Version) {
		return store.ET1("validate", "", "Version", "lens version must be non-empty; identity carries the version as part of its identification in use (ADR-0121 D-2 pos 2)")
	}
	if !trimNonEmpty(p.Purpose) {
		return store.ET1("validate", "", "Purpose", "lens purpose must be non-empty (ADR-0121 D-2 pos 5: why the lens exists)")
	}
	if len(p.Configuration) == 0 {
		return store.ET1("validate", "", "Configuration", "lens configuration must be a non-empty mapping (fa-knowledge.yaml FA-LENS Configuration)")
	}
	if len(p.GovernanceRules) == 0 {
		return store.ET1("validate", "", "Governance Rules", "lens governance rules must be a non-empty mapping (fa-knowledge.yaml FA-LENS Governance Rules)")
	}
	if len(p.Scope) == 0 {
		return store.ET1("validate", "", "Scope", "lens scope must be a non-empty mapping (fa-knowledge.yaml FA-LENS Scope)")
	}
	if !lifecycleStates[p.Lifecycle] {
		return store.ET1("validate", "E-ENUM-MEMBERSHIP", "Lifecycle", "lens lifecycle must be a member of the closed six-state set (ADR-0121 D-7 pos 1): "+p.Lifecycle)
	}
	if violation, token, ok := scanReservedDirectives(p.Configuration); ok {
		return store.ET1("validate", "PC-2", violation,
			"lens carries the prohibited directive surface "+violation+
				" (matched PC-2 reserved token "+token+") in Configuration: lenses may "+
				"never mutate knowledge or canonical confidence, override visibility or "+
				"governance, or create assertions (DG-06 PC-2 / DP-P3; DG-07); the "+
				"perspective Confidence Profile exemption is perspective-only and never "+
				"extends to lenses, and epistemic carriage is refused by INV-1")
	}
	if violation, token, ok := scanReservedDirectives(p.GovernanceRules); ok {
		return store.ET1("validate", "PC-2", violation,
			"lens carries the prohibited directive surface "+violation+
				" (matched PC-2 reserved token "+token+") in Governance Rules: lenses may "+
				"never mutate knowledge or canonical confidence, override visibility or "+
				"governance, or create assertions (DG-06 PC-2 / DP-P3; DG-07); the closed "+
				"Protected Conflict governance key is the sole governance carriage and "+
				"epistemic carriage is refused by INV-1")
	}
	for i := range p.Vocabulary {
		ref := p.Vocabulary[i]
		if !trimNonEmpty(ref.TargetClass) {
			return store.ET1("validate", "", "Vocabulary", fmt.Sprintf("lens vocabulary reference %d target class must be non-empty (DG-08 DP-ID-A)", i+1))
		}
		if !trimNonEmpty(ref.Identifier) {
			return store.ET1("validate", "", "Vocabulary", fmt.Sprintf("lens vocabulary reference %d identifier must be non-empty (DG-08 DP-ID-A)", i+1))
		}
		if ref.Locator != nil {
			return store.ET1("validate", "INV-8-20", "Vocabulary", fmt.Sprintf("lens vocabulary reference %d carries a persisted locator; locator-bearing linkage is refused (INV-8-20)", i+1))
		}
	}
	return nil
}

// Load retrieves and decodes a persisted FA-LENS record. Absence is the
// provider's ET-2 explicit degradation, surfaced unchanged; a stored document
// that no longer validates is ET-1 from the provider's retrieval
// revalidation; a document that validates but decodes against the wrong
// envelope type is ET-1 (DecodeEnvelope).
func Load(provider store.Store, id string) (*Loaded, error) {
	if provider == nil {
		return nil, store.ET1("load", "", "", "load requires a store provider")
	}
	if !trimNonEmpty(id) {
		return nil, store.ET1("load", "", "Id", "lens identity is declared by the caller and must be non-empty (DG-08 DP-ID-A)")
	}
	data, err := provider.Retrieve(store.RecordRef{Class: ClassLens, ID: id})
	if err != nil {
		return nil, err
	}
	return decode(data)
}

// Resolve resolves a carried lens reference against the certified store. A
// nil reference is the explicit-None posture (DG-06 DP-P9): it resolves to
// nil, nil — absence is handled honestly, nothing is fabricated. A non-nil
// reference must be boundary-preserving before it may resolve: typed (target
// class FA-LENS), non-empty identifier (DG-08 DP-ID-A) and locator-free
// (INV-8-20). Resolution confers no authority (ADR-0152 posture; DG-06
// DP-P10).
func Resolve(provider store.Store, ref *gen.RecordReference) (*Loaded, error) {
	if ref == nil {
		return nil, nil
	}
	if ref.TargetClass != ClassLens {
		return nil, store.ET1("resolve", "", "TargetClass", "lens reference target class must be "+ClassLens+": "+ref.TargetClass)
	}
	if !trimNonEmpty(ref.Identifier) {
		return nil, store.ET1("resolve", "", "Identifier", "lens reference identifier must be non-empty (DG-08 DP-ID-A)")
	}
	if ref.Locator != nil {
		return nil, store.ET1("resolve", "INV-8-20", "Locator", "lens reference carries a persisted locator; locator-bearing linkage never resolves")
	}
	return Load(provider, ref.Identifier)
}

// decode decodes and validates a persisted lens envelope.
func decode(data []byte) (*Loaded, error) {
	var env envelopeDocument
	if err := yaml.Unmarshal(data, &env); err != nil {
		return nil, store.ET1("decode", "", "", "stored record is not decodable: "+err.Error())
	}
	if env.Type != ClassLens {
		return nil, store.ET1("decode", "", "type", "stored record is not a Lens: "+env.Type)
	}
	if err := Validate(env.Object); err != nil {
		return nil, err
	}
	return &Loaded{
		Record: env.Object,
		Reference: gen.RecordReference{
			TargetClass: ClassLens,
			Identifier:  env.Object.Id,
		},
		Revision: env.Revision,
	}, nil
}

// reservedDirectiveTokens are the PC-2 / DP-P3 and INV-1 directive surfaces
// the lens runtime refuses to honour, matched as substrings of normalised
// configuration / governance-rules keys. The token set is closed and carries
// NO exemption: lens records never carry a confidence, visibility, assertion,
// authority, fact-status or knowledge-state surface (the perspective
// Confidence Profile exemption is perspective-only by ADDENDUM-04 and never
// extends to lenses — RAT-C2-F2). Confidence thresholds are governance scope
// and ride the execution Request, never lens carriage.
var reservedDirectiveTokens = []string{
	"confidence",      // canonical-confidence directives — DP-P6 (PC-2: lenses never mutate canonical confidence)
	"visibility",      // visibility determination — DP-P7 (PC-2: lenses never widen visibility; DG-09)
	"assertion",       // knowledge creation — DP-P3 (PC-2: lenses never create assertions)
	"authority",       // governance override — DP-P10 (PC-2: lenses never override governance; DG-08 DP-ID-C)
	"fact-status",     // epistemic carriage — INV-1 (lenses never carry Fact Status)
	"knowledge-state", // epistemic carriage — INV-1 (lenses never carry knowledge-state)
}

// scanReservedDirectives walks the given mappings and reports the first key
// whose normalised form contains a reserved directive token.
func scanReservedDirectives(maps ...map[string]any) (key, token string, found bool) {
	for _, m := range maps {
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			norm := normaliseKey(k)
			for _, tok := range reservedDirectiveTokens {
				if strings.Contains(norm, tok) {
					return k, tok, true
				}
			}
		}
	}
	return "", "", false
}

// normaliseKey folds a carriage key to its directive-comparison form:
// lower-cased, spaces and underscores folded to hyphens.
func normaliseKey(k string) string {
	k = strings.ToLower(k)
	k = strings.ReplaceAll(k, " ", "-")
	k = strings.ReplaceAll(k, "_", "-")
	return k
}

// trimNonEmpty reports whether s carries a non-blank value.
func trimNonEmpty(s string) bool {
	return strings.TrimSpace(s) != ""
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

// itoa is the local small-int renderer.
func itoa(i int) string {
	return fmt.Sprintf("%d", i)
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

// configurationDigest is the canonical digest over a configuration mapping
// (sorted keys, recursive canonical rendering) — stable across processes
// and store providers.
func configurationDigest(cfg map[string]any) string {
	sum := sha256.Sum256([]byte(canonicalValue(cfg)))
	return hex.EncodeToString(sum[:])
}
