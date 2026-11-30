package lifecycle

import (
	"crypto/sha256"
	"encoding/hex"

	"gopkg.in/yaml.v3"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// Machinery record construction (AUTHORITY-ECOS-F:9:5 D-1..D-5): every
// machinery record is constructed from a deterministic fingerprint — the
// {kind, subject, scope, sequence, handling, key} tuple — so record identity
// is reproducible run over run (T-PROG-2; INV-9-L5). The fingerprint excludes
// the lifecycle payload entirely: a payload that references the record's own
// identity (the declared re-evaluation request of a consumed stimulus,
// SCR-9-2) cannot participate in its own derivation. The canonical machinery
// digest (ComputeDigest, admission.go) is computed for determinism
// comparison only; the ECOS-LIFECYCLE contract carries no digest field and
// no verified-digest claim is ever persisted (inherited narrowed evidence
// posture, VL-10 via UCC-9-6).

// RecordedAtPinned is the pinned provenance instant carried by every
// machinery record (TC-9-2): provenance identity, never consulted as an
// evaluation, scheduling or progression input (INV-9-L5).
const RecordedAtPinned = "2026-11-27T00:00:00Z"

// AuthorityLifecycle is the fixed Authority declaration of machinery
// records: the declaration answers the producing lifecycle execution's
// authority (PR-1); the record never asserts knowledge or exercises
// authority itself (INV-9-L9 posture).
const AuthorityLifecycle = "Programme Authority (ECOS charter lineage)"

// VersionLifecycle is the fixed declared identity version of machinery
// records (INV-9-L1).
const VersionLifecycle = "1.0.0"

// recordSeed is the deterministic construction seed of a machinery record.
type recordSeed struct {
	kind     string
	state    string
	subject  string
	scope    map[string]any
	payload  map[string]any
	handling string
	key      string
	sequence string
	routing  map[string]any
	derived  []gen.RecordReference
	// provenanceExtra carries additional provenance elements merged into the
	// assembled provenance block (e.g. the A-5 inputs-bound element).
	provenanceExtra map[string]any
}

// lifecycleFingerprint is the identity fingerprint surface (INV-9-L5). The
// rendering is deterministic: struct field order is fixed and YAML map keys
// render sorted.
type lifecycleFingerprint struct {
	Kind     string         `yaml:"kind"`
	Subject  string         `yaml:"subject"`
	Scope    map[string]any `yaml:"scope"`
	Sequence string         `yaml:"sequence"`
	Handling string         `yaml:"handling"`
	Key      string         `yaml:"key"`
}

// machineryIdentity derives the deterministic record identity and
// producing-event provenance element from the fingerprint.
func machineryIdentity(seed recordSeed) (string, string, error) {
	data, err := yaml.Marshal(lifecycleFingerprint{
		Kind:     seed.kind,
		Subject:  seed.subject,
		Scope:    seed.scope,
		Sequence: seed.sequence,
		Handling: seed.handling,
		Key:      seed.key,
	})
	if err != nil {
		return "", "", store.ET1("construct", ff9, "Lifecycle Payload",
			"machinery fingerprint rendering failed: "+err.Error())
	}
	sum := sha256.Sum256(data)
	full := hex.EncodeToString(sum[:])
	return "lifecycle-" + full[:28], "lifecycle-event-" + full[28:56], nil
}

// nameForKind returns the declared identity name for a machinery kind.
func nameForKind(kind string) string {
	switch kind {
	case KindStimulusRecord:
		return "stimulus-record"
	case KindReviewInstance:
		return "review-instance"
	case KindReviewTransition:
		return "review-transition"
	case KindRoutingResult:
		return "routing-result"
	case KindScheduleHistory:
		return "schedule-history"
	case KindProjectionMaintenance:
		return "projection-maintenance"
	default:
		return kind
	}
}

// newRecord assembles a machinery record candidate from the seed: the
// deterministic identity, the pinned provenance carriage and the declared
// authority posture. The candidate is not admitted here; every construction
// site admits through the certified pipeline (INV-9-L14).
func newRecord(seed recordSeed) (gen.Lifecycle, error) {
	id, event, err := machineryIdentity(seed)
	if err != nil {
		return gen.Lifecycle{}, err
	}
	provenance := map[string]any{
		"producing-event":   event,
		"domain":            "ECOS",
		"authority-posture": "direct authority under the Programme Authority charter lineage",
	}
	// PR-3 lineage: the provenance block always carries a lineage element —
	// the rendered Derived From lineage when present, otherwise the record's
	// own subject reference (the causing surface of the machinery issuance).
	if len(seed.derived) > 0 {
		lineage := make([]any, 0, len(seed.derived))
		for _, d := range seed.derived {
			lineage = append(lineage, d.TargetClass+":"+d.Identifier)
		}
		provenance["lineage"] = lineage
	} else {
		provenance["lineage"] = seed.subject
	}
	for k, v := range seed.provenanceExtra {
		provenance[k] = v
	}
	if seed.payload == nil {
		seed.payload = map[string]any{}
	}
	if seed.routing == nil {
		return gen.Lifecycle{}, store.ET1("construct", ff9, "Governance Routing Record",
			"INV-9-L4 violated — no machinery record is emitted without routing data (REQ-9-04)")
	}
	return gen.Lifecycle{
		Id:                      id,
		Namespace:               NamespaceLifecycle,
		Name:                    nameForKind(seed.kind),
		Version:                 VersionLifecycle,
		RecordKind:              seed.kind,
		LifecycleState:          seed.state,
		SubjectReference:        seed.subject,
		RequestedScope:          seed.scope,
		LifecyclePayload:        seed.payload,
		IssuanceSequence:        seed.sequence,
		RecordedAt:              RecordedAtPinned,
		GovernanceRoutingRecord: seed.routing,
		Authority:               AuthorityLifecycle,
		Provenance:              provenance,
		DerivedFrom:             seed.derived,
	}, nil
}

// toAnySlice renders a string slice as a deterministic ordered any-slice for
// structured carriage.
func toAnySlice(strs []string) []any {
	out := make([]any, 0, len(strs))
	for _, s := range strs {
		out = append(out, s)
	}
	return out
}

// renderRefs renders typed references into their ordered string carriage
// forms (the pinned ordered input declaration, LIC-9-3).
func renderRefs(refs []Reference) []string {
	out := make([]string, 0, len(refs))
	for _, r := range refs {
		out = append(out, renderSubjectReference(r))
	}
	return out
}
