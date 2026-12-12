package iceberg

// rehydrate.go — rehydration realisation (IR-4, IPD-PD-4): the RH-1..RH-5
// paths with the fail-closed outcome model of record (IPD-D4 §2) and the
// state discipline Reference → Replay → Reconstruct → Restore (IPD-D4 §3).
//
// Current-vs-historical truth enforcement (IR-7 / PD-IPD-6a) is structural
// here: RH-1 never serves superseded or retired content as current (a
// retired chain is DENIED, a superseded identifier resolves to its current
// tip); RH-2 discloses interior revisions as Reconstruct State, never as
// current truth; Restore of retired material is doctrine-denied (DEL-3), not
// merely access-denied.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"

	"github.com/chorais/lattice/internal/registry"
	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/store"
)

// RehydrationOutcome is the explicit outcome model of record (IPD-D4 §2):
// no silent fallback ever occurs.
type RehydrationOutcome string

const (
	Rehydrated    RehydrationOutcome = "REHYDRATED"
	Partial       RehydrationOutcome = "PARTIAL"
	Denied        RehydrationOutcome = "DENIED"
	Unrecoverable RehydrationOutcome = "UNRECOVERABLE"
	Invalid       RehydrationOutcome = "INVALID"
)

// RehydrationResult is the outcome of one rehydration request.
type RehydrationResult struct {
	Outcome   RehydrationOutcome
	State     StateKind
	Data      []byte
	Omissions []string
	Reason    string
}

// Rehydrate recovers preserved material under the requested rehydration
// class. For RH-2, at carries the point-in-time revision reference.
func (s *Service) Rehydrate(id string, rh RehydrationClass, at ...store.RecordRef) RehydrationResult {
	res := s.rehydrate(id, rh, at)
	s.audit("rehydrate", id, string(rh)+" → "+string(res.Outcome)+": "+res.Reason)
	return res
}

func (s *Service) rehydrate(id string, rh RehydrationClass, at []store.RecordRef) RehydrationResult {
	entry, ok := s.cat.Lookup(id)
	if !ok {
		return RehydrationResult{Outcome: Invalid, Reason: "artefact " + id + " is not catalogued; rehydration of uncatalogued material is a contract failure (INVALID, IPD-D4 §2)"}
	}

	// Entitlement check: rehydration never substitutes a cheaper class for
	// the requested one (IPD-D4 §2).
	entitled := false
	for _, e := range entry.Entitlements {
		if e == rh {
			entitled = true
			break
		}
	}
	if !entitled {
		return RehydrationResult{Outcome: Invalid, Reason: "rehydration class " + string(rh) +
			" is not a lawful entitlement of " + string(entry.Kind) + " (" + string(entry.Class) + ") under the IPD-D1 §5 matrix; no substitution is performed"}
	}

	// Access posture gate: held or dark-tier material passes the access hook
	// (fail closed by default — nothing is trusted pre-WS-S, ISR-4).
	if entry.Level == PolicyLevelDark || entry.Access == AccessHeld {
		if s.Access == nil {
			return RehydrationResult{Outcome: Denied, Reason: "restricted-access material (PL-3/held) with no access hook configured; access fails closed"}
		}
		allow, why := s.Access.AllowHistorical(id, rh)
		if !allow {
			return RehydrationResult{Outcome: Denied, Reason: "access hook denies: " + why}
		}
	}

	switch rh {
	case RHCurrentState:
		return s.rehydrateCurrent(entry)
	case RHHistoricalState:
		return s.rehydrateHistorical(entry, at)
	case RHReplay:
		return s.rehydrateReplay(entry)
	case RHEvidence:
		return s.rehydrateEvidence(entry)
	case RHLineage:
		return s.rehydrateLineage(entry)
	}
	return RehydrationResult{Outcome: Invalid, Reason: "unknown rehydration class " + string(rh)}
}

// rehydrateCurrent (RH-1): the latest authoritative state. Store-resident
// kinds resolve through Registry truth; the catalogue's own material is the
// authoritative preserved content for standalone kinds.
func (s *Service) rehydrateCurrent(entry Entry) RehydrationResult {
	if isRegistryBacked(entry.Kind) {
		if s.reg == nil {
			return RehydrationResult{Outcome: Invalid, Reason: "registry-backed kind rehydrates with no registry surface configured (fail closed)"}
		}
		ref, err := parseQualifiedID(entry.ID)
		if err != nil {
			return RehydrationResult{Outcome: Invalid, Reason: err.Error()}
		}
		// Integrity precheck: stored bytes must match the admitted digest
		// before anything is served (IRT-13; corruption is a preservation
		// failure, never silently reconstructed).
		stored, err := s.st.Retrieve(ref)
		if err != nil {
			if store.IsET1(err) {
				return RehydrationResult{Outcome: Unrecoverable, Reason: "stored material fails structural revalidation; preservation integrity failure disclosed (UNRECOVERABLE, RAT-B2-F-1 posture): " + err.Error()}
			}
			return RehydrationResult{Outcome: Invalid, Reason: "stored material absent: " + err.Error()}
		}
		if sum := sha256.Sum256(stored); hex.EncodeToString(sum[:]) != entry.Digest {
			return RehydrationResult{Outcome: Unrecoverable, Reason: "stored material digest diverges from the admitted preservation digest of " + entry.ID +
				"; material exists in the catalogue but fails integrity verification — corruption is disclosed, never reconstructed (IRT-13, IPD-D4 §2)"}
		}
		res, err := s.reg.Resolve(entry.ID)
		if err != nil {
			return RehydrationResult{Outcome: Unrecoverable, Reason: "resolution of " + entry.ID + " failed during integrity-checked rehydration: " + err.Error()}
		}
		if res.Verdict == registry.ResolveNotFound || res.Verdict == registry.ResolveAmbiguous {
			return RehydrationResult{Outcome: Invalid, Reason: "rehydration requires a resolvable chain; verdict is " + string(res.Verdict)}
		}
		if res.State == repository.ChainRetired {
			return RehydrationResult{Outcome: Denied, Reason: "retirement closes: a retired chain is disclosed as RETIRED, never served as current truth (DEL-3; PD-IPD-6a)"}
		}
		// Current truth is the chain's current tip, never the interior
		// record the identifier names (SP-4; RR spine doctrine).
		return RehydrationResult{Outcome: Rehydrated, State: StateReference, Data: res.Document,
			Reason: "current truth served for " + entry.ID + " at chain tip " + res.Current.String()}
	}
	return RehydrationResult{Outcome: Rehydrated, State: StateReference, Data: entry.Content,
		Reason: "latest authoritative preserved material served for " + entry.ID + " (" + string(entry.Class) + ")"}
}

// rehydrateHistorical (RH-2): point-in-time reconstruction from revision
// chains. Requires an explicit revision reference; the interior revision is
// disclosed as Reconstruct State and is never served as current truth.
func (s *Service) rehydrateHistorical(entry Entry, at []store.RecordRef) RehydrationResult {
	if len(at) != 1 {
		return RehydrationResult{Outcome: Invalid, Reason: "historical state rehydration requires exactly one revision reference (RH-2 boundary, IPD-D4 §4)"}
	}
	if !isRegistryBacked(entry.Kind) {
		return RehydrationResult{Outcome: Invalid, Reason: "historical revision reconstruction applies to chain-resident kinds only; " + string(entry.Kind) + " carries no revision spine"}
	}
	if s.reg == nil {
		return RehydrationResult{Outcome: Invalid, Reason: "registry-backed kind rehydrates with no registry surface configured (fail closed)"}
	}
	res, err := s.reg.Resolve(entry.ID)
	if err != nil {
		return RehydrationResult{Outcome: Unrecoverable, Reason: "resolution failed during lineage disclosure: " + err.Error()}
	}
	if res.Verdict != registry.ResolveFound {
		return RehydrationResult{Outcome: Invalid, Reason: "historical rehydration requires a resolvable chain; verdict is " + string(res.Verdict)}
	}
	// The revision must belong to the disclosed chain: membership in the
	// lineage spine is the lawfulness gate for interior access.
	inChain := res.Ref == at[0] || res.Current == at[0]
	for _, l := range res.Lineage {
		if l == at[0] {
			inChain = true
			break
		}
	}
	if !inChain {
		return RehydrationResult{Outcome: Invalid, Reason: "revision reference " + at[0].String() + " is not a member of the disclosed chain of " + entry.ID + "; interior access outside the spine is refused (fail closed)"}
	}
	data, err := s.st.Retrieve(at[0])
	if err != nil {
		if store.IsET1(err) {
			return RehydrationResult{Outcome: Unrecoverable, Reason: "historical revision fails structural revalidation: " + err.Error()}
		}
		return RehydrationResult{Outcome: Invalid, Reason: "historical revision absent: " + err.Error()}
	}
	return RehydrationResult{Outcome: Rehydrated, State: StateReconstruct, Data: data,
		Reason: "point-in-time revision " + at[0].String() + " reconstructed for disclosure; historical truth is disclosed, never served as current truth (PD-IPD-6a)"}
}

// rehydrateReplay (RH-3): recover sufficient state for deterministic replay.
// Registry chains verify by double-resolution fingerprint; understanding
// events load and reconstruct from the replay anchor. Corruption fails
// explicitly as UNRECOVERABLE (RAT-B2-F-1).
func (s *Service) rehydrateReplay(entry Entry) RehydrationResult {
	if entry.Kind == KindUnderstanding {
		ref, err := parseQualifiedID(entry.ID)
		if err != nil {
			return RehydrationResult{Outcome: Invalid, Reason: err.Error()}
		}
		if err := VerifyUnderstandingReplay(s.st, ref.ID); err != nil {
			if store.IsET1(err) {
				return RehydrationResult{Outcome: Unrecoverable, Reason: "understanding replay load or reconstruction failed; replay material is not silently reconstructed (RAT-B2-F-1): " + err.Error()}
			}
			return RehydrationResult{Outcome: Invalid, Reason: err.Error()}
		}
		return RehydrationResult{Outcome: Rehydrated, State: StateReplay,
			Reason: "understanding replay anchor recovered and reconstructed with equivalent inputs → equivalent context (variance NONE)"}
	}
	// Registry-backed RP-1 kinds verify replay by double-resolution
	// equivalence (IPD-D7 RP-1; RR-PD-2/PD-3).
	fp, err := VerifyRegistryReplay(s.reg, entry.ID)
	if err != nil {
		if store.IsET1(err) {
			return RehydrationResult{Outcome: Unrecoverable, Reason: "replay verification failed: " + err.Error()}
		}
		return RehydrationResult{Outcome: Invalid, Reason: err.Error()}
	}
	return RehydrationResult{Outcome: Rehydrated, State: StateReplay, Data: []byte(fp),
		Reason: "registry replay identity verified by double resolution (variance NONE): " + fp}
}

// rehydrateEvidence (RH-4): recover supporting evidence without recovering
// operational state. Yields Reference State only (IPD-D4 §4).
func (s *Service) rehydrateEvidence(entry Entry) RehydrationResult {
	return RehydrationResult{Outcome: Rehydrated, State: StateReference, Data: entry.Content,
		Reason: "evidence recovered in Reference State; no knowledge, relationship or understanding is instantiated into the estate"}
}

// rehydrateLineage (RH-5): recover causality chains. Discloses the chain;
// does not re-execute it.
func (s *Service) rehydrateLineage(entry Entry) RehydrationResult {
	if !isRegistryBacked(entry.Kind) {
		return RehydrationResult{Outcome: Partial, State: StateReference,
			Omissions: []string{"no chain lineage is recorded for standalone preservation kind " + string(entry.Kind) + " (" + string(entry.Class) + "); the preservation obligation is carried by the catalogue entry itself"},
			Reason:    "lineage disclosure partial with the omission disclosed (IPD-D4 §2: never silently elided)"}
	}
	if s.reg == nil {
		return RehydrationResult{Outcome: Invalid, Reason: "registry-backed kind rehydrates with no registry surface configured (fail closed)"}
	}
	res, err := s.reg.Resolve(entry.ID)
	if err != nil {
		return RehydrationResult{Outcome: Unrecoverable, Reason: "resolution failed during lineage disclosure: " + err.Error()}
	}
	if res.Verdict != registry.ResolveFound {
		return RehydrationResult{Outcome: Invalid, Reason: "lineage disclosure requires a resolvable chain; verdict is " + string(res.Verdict)}
	}
	disc := lineageDisclosure{
		Identifier:   res.Identifier,
		Verdict:      string(res.Verdict),
		State:        string(res.State),
		Superseded:   res.Superseded,
		Ref:          res.Ref.String(),
		Current:      res.Current.String(),
		RetiredBy:    res.RetiredBy.String(),
		TombstoneFor: res.TombstoneFor.String(),
		Lineage:      refsToStrings(res.Lineage),
		DerivedFrom:  refsToStrings(res.DerivedFrom),
	}
	data, err := json.Marshal(disc)
	if err != nil {
		return RehydrationResult{Outcome: Unrecoverable, Reason: "lineage disclosure serialisation failed: " + err.Error()}
	}
	return RehydrationResult{Outcome: Rehydrated, State: StateReference, Data: data,
		Reason: "chain lineage disclosed without re-execution (RH-5 boundary, IPD-D4 §4)"}
}

// lineageDisclosure is the wire form of an RH-5 disclosure.
type lineageDisclosure struct {
	Identifier   string   `json:"identifier"`
	Verdict      string   `json:"verdict"`
	State        string   `json:"state"`
	Superseded   bool     `json:"superseded"`
	Ref          string   `json:"ref"`
	Current      string   `json:"current"`
	RetiredBy    string   `json:"retired-by"`
	TombstoneFor string   `json:"tombstone-for"`
	Lineage      []string `json:"lineage"`
	DerivedFrom  []string `json:"derived-from"`
}

// Restore makes a preserved artefact operationally live again — the rarest
// and most governed state (IPD-D4 §3). It requires a governing act (the most
// recent applied transition won by T1/T2) and is doctrine-denied for retired
// chains: retirement is terminal (DEL-3), so restore of retired material is
// DENIED by doctrine, not merely by access.
func (s *Service) Restore(id string) RehydrationResult {
	res := s.restore(id)
	s.audit("restore", id, string(res.Outcome)+": "+res.Reason)
	return res
}

func (s *Service) restore(id string) RehydrationResult {
	entry, ok := s.cat.Lookup(id)
	if !ok {
		return RehydrationResult{Outcome: Invalid, Reason: "artefact " + id + " is not catalogued (fail closed)"}
	}
	if entry.Lifecycle == LifecycleRetired {
		return RehydrationResult{Outcome: Denied, Reason: "a retired chain can never be restored (DEL-3 terminality, IPD-D4 §3); retirement closes"}
	}
	// Terminality is also a chain posture: a registry-backed artefact whose
	// chain resolves RETIRED is terminal even before any T3 custody act (DEL-4
	// tombstone binding). Restore is doctrine-denied either way.
	if s.reg != nil && isRegistryBacked(entry.Kind) {
		if res, err := s.reg.Resolve(id); err == nil &&
			res.Verdict == registry.ResolveFound && res.State == repository.ChainRetired {
			return RehydrationResult{Outcome: Denied, Reason: "a retired chain can never be restored (DEL-3 terminality, IPD-D4 §3); retirement closes"}
		}
	}
	governed := false
	for _, rec := range entry.Transitions {
		if rec.Outcome == OutcomeApplied && (rec.Winner == T1ManualPreservation || rec.Winner == T2GovernanceHold) {
			governed = true
		}
	}
	if !governed {
		return RehydrationResult{Outcome: Denied, Reason: "restore requires a governing act (T1/T2) recorded in the preservation catalogue (IPD-D4 §3); none is recorded"}
	}
	return RehydrationResult{Outcome: Rehydrated, State: StateRestore, Data: entry.Content,
		Reason: "restore served under the recorded governing act; restoration mutates the active estate only through the owning lifecycle surface, never through preservation"}
}

// parseQualifiedID splits "CLASS/ID" into its reference (fail closed on
// malformed identity).
func parseQualifiedID(id string) (store.RecordRef, error) {
	parts := strings.Split(id, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return store.RecordRef{}, store.ET1(opIceberg, RuleTaxonomy, "id",
			"catalogued chain identity must be qualified CLASS/ID; got "+id)
	}
	return store.RecordRef{Class: parts[0], ID: parts[1]}, nil
}

func refsToStrings(refs []store.RecordRef) []string {
	out := make([]string, 0, len(refs))
	for _, r := range refs {
		out = append(out, r.String())
	}
	return out
}
