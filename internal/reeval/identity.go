// Package reeval realises the S-1 RE-EVALUATE Engine (the Re-Evaluation
// Record class ECOS-REEVAL) upon the certified Registry Architecture estate —
// AUTHORITY-ECOS-F-9-4-COMMISSION-01 (AC-9-4-1..AC-9-4-18).
//
// Layering (ADR-0140 D-5 discipline; the understanding-layer precedent):
//
//	contract layer (internal/contract/gen) — the only conformance authority;
//	                                       the generated Reeval type
//	provider layer  (internal/store)       — storage and the ET-1/ET-2
//	                                       error taxonomy; the certified
//	                                       admission pipeline
//	                                       (Construct → Ingest → Validate →
//	                                       Arbitrate → Coerce, ADR-0154 D-2)
//	                                               is consumed unchanged
//	understanding layer (internal/understanding) — Layer-B use-time trust
//	                                       (FF-10), the certified replay
//	                                       posture and CR-5 append-only
//	                                       lineage; consumed, never widened
//	assertion layer  (internal/assertion)  — the FA-ASSERTION persistence
//	                                       path, consumed for estate-grounded
//	                                       successor detection
//	path layer      (this package)         — the Re-Evaluation Record
//	                                       lifecycle: identity admission
//	                                       (INV-9-1), admission posture
//	                                       (REQ-9-01..REQ-9-10, A-1..A-7,
//	                                       RI-1..RI-6, RO-1..RO-5,
//	                                       PO-1..PO-10, NSR-1..NSR-7), the
//	                                       deterministic engine rules
//	                                       (E1/E2/E3), governance routing
//	                                       generation without execution
//	                                       (REQ-9-04, REQ-9-05), pinned
//	                                       replay (REQ-9-08, INV-9-9,
//	                                       FM-1..FM-5 lineage) and
//	                                       behavioural evidence production
//	                                       (EV-9-B-1..B-3, EV-9-X-4,
//	                                       EV-9-C-2)
//
// Authority discipline (binding throughout):
//
//	the accepted ECOS-F:9 specification estate is consumed closed and
//	governing (REQ-9-01..REQ-9-10, RI-1..RI-6, A-1..A-7, RO-1..RO-5,
//	PO-1..PO-10, LC-1..LC-6, NSR-1..NSR-7, M7-1..M7-10) — nothing here
//	redefines RE-EVALUATE, lifecycle machinery (S-2 belongs to ECOS-F:9:5),
//	Understanding integration (S-3), trust, replay or the boundary doctrine;
//	SR-1 re-evaluation never grants is realised structurally (REQ-9-05 zero
//	grant paths): no exported method mutates determination, assessment,
//	lifecycle, governance or authority state; every outcome is routed to
//	the certified governance path as data (REQ-9-04) and nothing is ever
//	executed (INV-9-5, INV-9-6);
//	trust is evaluated only at use through the certified understanding
//	estate (REQ-9-07; INV-9-8): never cached, never persisted, never
//	propagated, never survives evaluation;
//	every evaluation resolves to exactly one outcome in the closed outcome
//	space (INV-9-11); uncovered conditions resolve through typed failure
//	(RO-5), never silence, never implicit grant behaviour;
//	re-evaluation consumes distributedly-originating artefacts through the
//	certified seam as governed inputs and creates no distributed execution,
//	federation or mesh machinery of any kind (REQ-9-09; INV-9-10; BX-9-1 as
//	clarified by AUTHORITY-ECOS-F-9-1-REVIEW-01 AD-4; SI-1 remains binding);
//	every durable record enters exclusively via the certified admission
//	pipeline (INV-9-17); nothing persists outside it or on any failure path.
package reeval

import (
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// ClassReeval is the ECOS-REEVAL contract class identifier.
const ClassReeval = "ECOS-REEVAL"

// NamespaceReeval is the fixed re-evaluation namespace (REQ-9-01; INV-9-2).
// The namespace remains PROPOSED at ECOS-F:9:4: actual namespace
// registration is an Authority act, never self-authorised
// (AUTHORITY-ECOS-F-9-2-REVIEW-01 AD-9; AUTHORITY-ECOS-F-9-4-COMMISSION-01
// §5). The namespace is not free text and never varies (INV-9-1).
const NamespaceReeval = "ecos/reeval"

// Identity is the declared re-evaluation identity tuple (the declared-tuple
// form, consumed by the class specification ECOS-F:9:2 D-1): {namespace,
// name, version}. The tuple is the entire re-evaluation identity — no
// category, no locator, no trust, no governance element ever participates
// (INV-9-1).
type Identity struct {
	Namespace string
	Name      string
	Version   string
}

// IdentityOf extracts the declared identity tuple from a candidate record.
func IdentityOf(a gen.Reeval) Identity {
	return Identity{Namespace: a.Namespace, Name: a.Name, Version: a.Version}
}

// String renders the identity in the canonical identity form (INV-9-1):
// `ecos/reeval/<name>@<version>`. The rendering is purely derived from the
// tuple; machinery and authority never appear.
func (id Identity) String() string {
	return NamespaceReeval + "/" + id.Name + "@" + id.Version
}

// checkIdentity realises the identity admission obligation (INV-9-1): tuple
// exactness, namespace exactness, non-empty name and version, and no
// category in the identity. Violation is a malformed construct, typed FF-8
// and fail closed.
//
// The check is a class-admission policy enforced at the Construct posture;
// it is evaluated on the candidate as received and never coerces input into
// validity.
func checkIdentity(a gen.Reeval) error {
	if a.Namespace != NamespaceReeval {
		return store.ET1("admit", "FF-8", "Namespace",
			"INV-9-1: namespace is not the fixed re-evaluation namespace "+NamespaceReeval+" (REQ-9-01): "+a.Namespace)
	}
	if strings.TrimSpace(a.Name) == "" {
		return store.ET1("admit", "FF-8", "Name",
			"INV-9-1: identity name is empty")
	}
	if strings.TrimSpace(a.Version) == "" {
		return store.ET1("admit", "FF-8", "Version",
			"INV-9-1: identity version is empty")
	}
	// INV-9-1: category never appears in the identity tuple. The class
	// carries no category field, so the only reachable violation is a
	// non-canonical tuple composition: the canonical rendering must be
	// exactly reproducible from the tuple with no additional component.
	if id := IdentityOf(a); id.String() != NamespaceReeval+"/"+a.Name+"@"+a.Version {
		return store.ET1("admit", "FF-8", "Identity",
			"INV-9-1: identity rendering is not the canonical ecos/reeval/<name>@<version> form")
	}
	// The record identity (Id, IR-1) must be present and non-empty: every
	// admitted record carries a register-marked identity.
	if strings.TrimSpace(a.Id) == "" {
		return store.ET1("admit", "FF-8", "Id",
			"INV-9-1: record identity is empty (IR-1)")
	}
	return nil
}
