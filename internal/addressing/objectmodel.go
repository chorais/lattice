// Object Addressability Model (F14-2B-D1/D2, BL-A-9; AC-21..AC-26).
//
// The object model is DERIVED MECHANICALLY from register authority: every
// declared register class is mapped to its registry family, its knowledge
// scheme, its canonical address pattern, its resolution mechanism and its
// verification mechanism. Nothing is hand-listed; the matrix tracks the
// register byte-for-byte, and a register change is a re-derivation event.
//
// Conceptual overlay: the addendum's conceptual object families
// (Knowledge, Governance, Memory) map onto the declared registry estate as
// disclosed below. Where the register declares no lattice record class for
// a conceptual object, that fact is DISCLOSED and ROUTED to Authority —
// never synthesised (record-model amendments are RM-12/CR-8 matters and
// are outside the commissioned scope).
package addressing

import (
	"fmt"
	"sort"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registry"
	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/store"
)

// UnscopedFamily is the disclosed family of REG-18 unscoped classes
// (fully operable through the unscoped Registry surface).
const UnscopedFamily = "REG-18-UNSCOPED"

// ResolutionMechanism / VerificationMechanism are the declared mechanism
// disclosures for every mapped class (mechanisms are uniform because
// authority, lookup, revalidation and visibility are uniform).
const (
	ResolutionMechanism   = "seam RG-1 scheme consultation -> registry chain lookup (active tip) -> layer-1 revalidation -> B-7 visibility gate"
	VerificationMechanism = "identity validation, canonical address parse, resolution determinism (resolve-twice equivalence), layer-1 revalidation, VG-2 visibility posture"
)

// ObjectMapping is one row of the registry mapping matrix (AC-21).
type ObjectMapping struct {
	// Class is the declared register class id.
	Class string
	// Family is the registry family governing the class, or
	// UnscopedFamily for REG-18 unscoped classes.
	Family string
	// Scheme is the knowledge scheme rendering of the class.
	Scheme string
	// AddressPattern is the canonical address pattern (AC-22).
	AddressPattern string
	// ResolutionMechanism discloses how an address resolves.
	ResolutionMechanism string
	// VerificationMechanism discloses how an address verifies.
	VerificationMechanism string
	// Note carries the conceptual-overlay disclosure where one applies.
	Note string
}

// ObjectModel derives the full registry mapping matrix over register
// authority (AC-21: every durable object family declared; AC-22: every
// mapped family has a canonical address pattern).
func ObjectModel() []ObjectMapping {
	classes := gen.ContractClassIDs()
	out := make([]ObjectMapping, 0, len(classes))
	for _, class := range classes {
		family := UnscopedFamily
		if f, mapped := registry.FamilyOf(class); mapped {
			family = string(f)
		}
		scheme := SchemeForClass(class)
		out = append(out, ObjectMapping{
			Class:                 class,
			Family:                family,
			Scheme:                scheme,
			AddressPattern:        scheme + "://<id>",
			ResolutionMechanism:   ResolutionMechanism,
			VerificationMechanism: VerificationMechanism,
			Note:                  overlayNote(class, family),
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Class < out[j].Class })
	return out
}

// overlayNote returns the conceptual-overlay disclosure for a class.
func overlayNote(class, family string) string {
	switch {
	case strings.HasPrefix(class, "FA-"):
		// Knowledge-family concepts (Assertion, Perspective, Lens,
		// Engram, Relationship, Collection, Understanding) are declared
		// FA- classes: the register's AUTHORITY family scope governs
		// them. Placement follows the register mechanically (REG-17);
		// no new family is created (family designation is register
		// authority, and manual designation would violate REG-17).
		return "declared FA- class: register AUTHORITY family scope (placement mechanical per REG-17; no new family designation created)"
	case class == "FB-GOVERNANCE-RECORDS":
		return "governance acts over the lattice estate record as FB-GOVERNANCE-RECORDS (IDENTITY family): commissions, reviews, resolutions, dispositions and directives that are lattice records"
	case strings.HasPrefix(class, "FB-"):
		return "declared FB- class: register IDENTITY family scope (placement mechanical per REG-17)"
	case strings.HasPrefix(class, "FC-"):
		return "declared FC- class: register TOPOLOGY family scope (placement mechanical per REG-17)"
	case strings.HasPrefix(class, "FD-"):
		return "declared FD- class: register ROUTING family scope (placement mechanical per REG-17)"
	case strings.HasPrefix(class, "FABRIC-"):
		return "declared FABRIC- class: register CAPABILITY family scope (placement mechanical per REG-17)"
	default:
		return "REG-18 unscoped: fully operable through the unscoped Registry surface"
	}
}

// AddressedRecord discloses one addressable record discovered by lookup.
type AddressedRecord struct {
	// Address is the canonical object address (AC-22/AC-23).
	Address string
	// Ref is the record reference.
	Ref store.RecordRef
	// State is the chain state.
	State repository.ChainState
	// Family is the registry family of the class.
	Family string
	// Scheme is the knowledge scheme.
	Scheme string
}

// LookupAddresses enumerates addressable records (AC-24: locatable through
// registry queries). With an empty class filter, every declared class is
// walked in canonical order. Only ACTIVE chain tips are disclosed as
// addressable records (retired chains are located by resolution but their
// identity no longer names an active object).
func (r *Resolver) LookupAddresses(classFilter, schemeFilter string) ([]AddressedRecord, error) {
	classes := gen.ContractClassIDs()
	if classFilter != "" {
		found := false
		for _, c := range classes {
			if c == classFilter {
				found = true
			}
		}
		if !found {
			return nil, &Failure{Kind: FailureUnresolved, Rule: "IR-1",
				Detail: fmt.Sprintf("class %q is not a declared register class", classFilter)}
		}
		classes = []string{classFilter}
	}

	out := make([]AddressedRecord, 0)
	for _, class := range classes {
		if schemeFilter != "" && SchemeForClass(class) != schemeFilter {
			continue
		}
		family := UnscopedFamily
		if f, mapped := registry.FamilyOf(class); mapped {
			family = string(f)
		}
		listing, err := r.rep.EnumerateClassState(class)
		if err != nil {
			return nil, fmt.Errorf("addressing: enumerate %s: %w", class, err)
		}
		for _, rs := range listing.Refs {
			if rs.Retired {
				continue
			}
			tip, state, err := r.rep.CurrentOf(rs.Ref)
			if err != nil {
				return nil, fmt.Errorf("addressing: chain state for %s: %w", rs.Ref.String(), err)
			}
			if state != repository.ChainActive {
				continue
			}
			out = append(out, AddressedRecord{
				Address: CanonicalObjectAddress(SchemeForClass(class), Identity{Name: tip.ID}),
				Ref:     tip,
				State:   state,
				Family:  family,
				Scheme:  SchemeForClass(class),
			})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return store.LessRecordRef(out[i].Ref, out[j].Ref) })
	return out, nil
}

// RoutedItems are the disclosure items the object model ROUTES to
// Authority rather than synthesising (conceptual objects with no declared
// lattice record class; record-model amendments are RM-12/CR-8 matters).
type RoutedItem struct {
	Object    string
	Addendum  string
	Status    string
	Direction string
}

// RoutedOverlay is the routed-item register for the object model. These
// are disclosed in the execution record and route to Authority; nothing
// here is implemented as a record.
func RoutedOverlay() []RoutedItem {
	return []RoutedItem{
		{
			Object:    "KNOWLEDGE registry family (new)",
			Addendum:  "Knowledge Family objects proposed to CAPABILITY or a new KNOWLEDGE family",
			Status:    "not implemented",
			Direction: "Placement follows the register mechanically (REG-17): FA- classes are AUTHORITY-family, FF-/FE-/ECOS- classes are REG-18 unscoped. A new family designation is a register amendment (RM-12/CR-8) and is routed to Authority, not implemented.",
		},
		{
			Object:    "Governance objects (ADR, Commission, Review, Resolution, Directive, Mandate, Charter, Workstream, Gate)",
			Addendum:  "Governance Family, registry placement to be defined",
			Status:    "partially mapped",
			Direction: "Governance acts over the lattice estate record as FB-GOVERNANCE-RECORDS (IDENTITY family). Programme governance objects (ADRs, commissions, reviews, charters) live in the programme governance estate, not the lattice record estate; only those that are declared lattice record classes are mapped.",
		},
		{
			Object:    "Memory",
			Addendum:  "Knowledge Family object",
			Status:    "unroutable",
			Direction: "No declared lattice record class named Memory exists in Register Revision 17; the object cannot be mapped without a record-model amendment (RM-12/CR-8). Routed to Authority.",
		},
		{
			Object:    "Recorded Artefact",
			Addendum:  "Knowledge Family object",
			Status:    "universal",
			Direction: "Every persisted lattice record is a recorded artefact under the Canonical Contract Register envelope; the concept is realised by the record model itself rather than by a dedicated class.",
		},
		{
			Object:    "Evidence Record",
			Addendum:  "Knowledge Family object",
			Status:    "mapped",
			Direction: "Evidence records are declared FF-EVOLUTION-EVIDENCE / FF-MATURITY-EVIDENCE / FF-DISSONANCE-EVIDENCE classes (REG-18 unscoped operability estate).",
		},
		{
			Object:    "Observation",
			Addendum:  "Knowledge Family object",
			Status:    "mapped",
			Direction: "Observations are declared FE- class records (FE-AGGREGATE-OBSERVATION-RECORDS, FE-ANALYTICS-OBSERVATION-RECORDS, FE-HEALTH-RECORDS; REG-18 unscoped).",
		},
		{
			Object:    "Finding",
			Addendum:  "Knowledge Family object",
			Status:    "mapped",
			Direction: "Findings are declared FF-DISSONANCE-CANDIDATE / FF-DISSONANCE-EVIDENCE classes (REG-18 unscoped).",
		},
		{
			Object:    "Disposition / Decision",
			Addendum:  "Knowledge Family object",
			Status:    "mapped",
			Direction: "Dispositions and decisions over the lattice estate record as FB-GOVERNANCE-RECORDS (IDENTITY family).",
		},
		{
			Object:    "Sub-Lattice",
			Addendum:  "Topology Family object",
			Status:    "locator-plane only",
			Direction: "Per TD-7R/SL-1 the lawful residual sense of sub-lattice is the locator/organisation/visibility plane (Addressable Governed Knowledge Space), rendered as lattice://core/scope/<name>. It is never an authority construct and never a topology node (AC-17 discipline).",
		},
	}
}
