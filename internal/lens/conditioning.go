// Lens Conditioning Resolution — the RL-2 runtime realisation of declared
// lens conditioning carriage (AUTHORITY-ECOS-F-16-LRV2-LENS-REALISATION-02
// §3, §6; ADDENDUM-01 §2 RL2-P2), placed in the runtime beside the RL-1
// vocabulary resolution (D-L1): lens conditioning semantics are a runtime
// concern, not a harness concern.
//
// RL-1 proved that declared lens vocabulary influences understanding. RL-2
// constructs the lens equivalent of PC-02 perspective conditioning: the
// declared surface of the FA-LENS record of record — its Purpose, Scope,
// GovernanceRules and Vocabulary — resolves into conditioning carriage that
// generation consumes as an actual understanding input, so the runtime can
// explain what the lens changed and why (RL-2 §2).
//
// The projection is canonical: every field of LensConditioning is a declared
// field of the lens record consumed exactly as declared —
//
//	ReasoningEmphasis   = declared Purpose, verbatim (trimmed)
//	DomainSalience      = declared Scope mapping keys, canonically sorted
//	ExplanationEmphasis = declared GovernanceRules mapping keys, canonically sorted
//	Concepts            = declared Vocabulary term identifiers, declared order
//
// Nothing is derived beyond that projection, nothing is defaulted, and no
// record field is minted: the carriage is a condition, never a record (the
// WS-C-2 discipline carried forward; register revision 18 standing rule).
//
// Vocabulary gating: an entry is resolved only for a lens record carrying a
// declared Vocabulary. A lens with no declared vocabulary — the structural
// posture of every recorded pre-RL-1 lens run — keeps that posture
// byte-identically (RL1 §11 architecture protection: present conditioning
// without lens vocabulary is unchanged). The declared Vocabulary is the only
// per-lens varying declared surface in the corpus that evidences intent to
// condition understanding; the Scope/GovernanceRules mapping keys of the
// harness-crafted records are disclosed corpus posture (["note"]) rather than
// per-lens conditioning intent — see RL2-D3.
//
// Fail-closed posture (RL1 §13 posture carried forward): a nil record, a
// record with an empty declared Purpose, or a declared vocabulary reference
// typed to any other target class or carrying an empty declared term is a
// CONDITIONING FAILURE — the declared carriage is consumed exactly as
// declared, never repaired, defaulted or silently dropped. Resolution is
// deterministic (UR-F3): record order, concept order and salience-key order
// are exactly the declared (or canonically sorted) order, never re-ordered or
// de-duplicated.
package lens

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	"github.com/chorais/lattice/internal/store"
)

// LensConditioning is the resolved runtime conditioning carriage of one
// declared lens record: the lens identity and version of record and its
// declared conditioning surface as a canonical projection. It is a declared
// generation input (carried on generation.Conditioning), never a derived or
// inferred posture and never a governance surface.
type LensConditioning struct {
	// LensID is the declared identity of the lens record that carries the
	// conditioning — the attribution of record for the carriage.
	LensID string
	// Version is the declared version of the lens record — conditioning
	// carriage is version-pinned provenance (DG-07 DP-L10 posture).
	Version string
	// ReasoningEmphasis is the declared Purpose of the lens record, verbatim
	// (trimmed) — what the lens declares its reasoning should emphasise.
	ReasoningEmphasis string
	// DomainSalience is the declared Scope mapping keys, canonically sorted —
	// the declared domains the lens renders salient.
	DomainSalience []string
	// ExplanationEmphasis is the declared GovernanceRules mapping keys,
	// canonically sorted — the declared explanation emphases the lens carries.
	ExplanationEmphasis []string
	// Concepts are the declared Vocabulary term identifiers in declared order.
	// The order is consumed exactly as declared: it is part of the
	// deterministic carriage and of every replayed derivation over it.
	Concepts []string
}

// ResolveConditioning resolves the declared conditioning surface of the given
// loaded lens records into runtime conditioning carriage, in declared record
// order. A record with no declared Vocabulary contributes no carriage entry
// (the structural-only posture of the recorded corpus is preserved); a record
// with declared vocabulary contributes exactly one entry carrying its
// canonical conditioning projection.
//
// Refusals are fail-closed (RL1 §13 posture): a nil record, an empty declared
// Purpose, a vocabulary reference typed to any other target class, or an
// empty declared term is a CONDITIONING FAILURE — the declared carriage is
// consumed exactly as declared, never repaired or coerced. Vocabulary
// references are re-validated here (not assumed from prior validation) so the
// resolution is self-contained over the declared records alone.
func ResolveConditioning(records []*Loaded) ([]LensConditioning, error) {
	const op = "resolve-lens-conditioning"
	conditionings := make([]LensConditioning, 0, len(records))
	for _, record := range records {
		if record == nil {
			return nil, store.ET1(op, "", "Lens",
				"lens conditioning resolution requires a loaded lens record — a nil record is a binding failure and is refused (CONDITIONING FAILURE)")
		}
		declared := record.Record.Vocabulary
		if len(declared) == 0 {
			continue
		}
		purpose := strings.TrimSpace(record.Record.Purpose)
		if !trimNonEmpty(purpose) {
			return nil, store.ET1(op, "", "Purpose", fmt.Sprintf("lens %s declares no Purpose but carries declared vocabulary — a conditioning-carrying lens must declare its reasoning emphasis (CONDITIONING FAILURE; RL-2 §6)", record.Record.Id))
		}
		concepts := make([]string, 0, len(declared))
		for i, ref := range declared {
			if ref.TargetClass != VocabularyTermTargetClass {
				return nil, store.ET1(op, "", "Vocabulary", fmt.Sprintf("lens %s vocabulary reference %d declares target class %q; a declared conditioning concept must be typed to %s — the declared carriage is consumed exactly as declared, never repaired or coerced (CONDITIONING FAILURE; DG-08 DP-ID-A)",
					record.Record.Id, i+1, ref.TargetClass, VocabularyTermTargetClass))
			}
			if !trimNonEmpty(ref.Identifier) {
				return nil, store.ET1(op, "", "Vocabulary", fmt.Sprintf("lens %s vocabulary reference %d declares an empty term identifier — a declared conditioning concept must be non-empty (CONDITIONING FAILURE; DG-08 DP-ID-A)",
					record.Record.Id, i+1))
			}
			concepts = append(concepts, ref.Identifier)
		}
		salience := mappingKeys(record.Record.Scope)
		explanation := mappingKeys(record.Record.GovernanceRules)
		conditionings = append(conditionings, LensConditioning{
			LensID:              record.Record.Id,
			Version:             record.Record.Version,
			ReasoningEmphasis:   purpose,
			DomainSalience:      salience,
			ExplanationEmphasis: explanation,
			Concepts:            concepts,
		})
	}
	return conditionings, nil
}

// mappingKeys renders a declared mapping's keys in canonical sorted order —
// the deterministic rendering of a declared mapping surface (nil and empty
// mappings resolve to an empty carriage, never to a fabricated key).
func mappingKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// ConditioningDigest derives the canonical conditioning-carriage digest: a
// SHA-256 over every declared conditioning entry in declared order — lens
// identity and version, reasoning emphasis, domain salience, explanation
// emphasis and concepts. Deterministic, wall-clock-free (UR-F3), pure and
// error-free: the digest is a function of the resolved carriage alone.
func ConditioningDigest(entries []LensConditioning) string {
	h := sha256.New()
	for _, c := range entries {
		writeDigestLine(h, "lens-conditioning-entry", c.LensID+"\x00"+c.Version)
		writeDigestLine(h, "reasoning-emphasis", c.ReasoningEmphasis)
		writeDigestLine(h, "domain-salience", strings.Join(c.DomainSalience, "\x00"))
		writeDigestLine(h, "explanation-emphasis", strings.Join(c.ExplanationEmphasis, "\x00"))
		writeDigestLine(h, "concepts", strings.Join(c.Concepts, "\x00"))
	}
	return hex.EncodeToString(h.Sum(nil))
}
