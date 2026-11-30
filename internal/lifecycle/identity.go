// Package lifecycle realises the S-2 Lifecycle Machinery and S-3
// Understanding Lifecycle Integration (ECOS-F:9:5 —
// AUTHORITY-ECOS-F-9-5-COMMISSION-01) upon the certified Registry
// Architecture estate and the accepted ECOS-REEVAL engine (ECOS-F:9:4).
//
// Layering (ADR-0140 D-5 discipline; the reeval-layer precedent):
//
//	contract layer (internal/contract/gen) — the only conformance authority;
//	                                       the generated Lifecycle type
//	provider layer  (internal/store)       — storage and the ET-1/ET-2
//	                                       error taxonomy; the certified
//	                                       admission pipeline
//	                                       (Construct → Ingest → Validate →
//	                                       Arbitrate → Coerce, ADR-0154 D-2)
//	                                               is consumed unchanged
//	reeval layer     (internal/reeval)     — the accepted RE-EVALUATE engine
//	                                       (REQ-9-01..REQ-9-10, zero grant
//	                                       paths, pinned replay); consumed
//	                                       one-way, never widened
//	understanding layer (internal/understanding) — Layer-B use-time trust
//	                                       inputs (FF-10); consumed through
//	                                       the engine's trust gate only
//	path layer      (this package)         — the ECOS-LIFECYCLE machinery
//	                                       record class: identity admission
//	                                       (INV-9-L1), the admission posture
//	                                       (INV-9-L1..INV-9-L14), stimulus
//	                                       machinery (ST-9/SA-9/SIF-9/
//	                                       SCR-9), scheduling and triggers
//	                                       (SCH-9/TRG-9/TC-9/RIC-9), review
//	                                       instances and states (RVW-9/
//	                                       RST-9), projections (PRJ-9),
//	                                       state progression (SPR-9),
//	                                       Understanding integration
//	                                       (UCC-9/LIC-9/BPC-9/UIO-9) and the
//	                                       :9:5 evidence completion
//	                                       (EV-9-B-4/B-5, EV-9-X-1/X-2/X-3,
//	                                       EV-9-C-2/C-3)
//
// Authority discipline (binding throughout):
//
//	the accepted ECOS-F:9 specification estate is consumed closed and
//	governing (S-1..S-4, BX-9-1..BX-9-9, SR-1..SR-7, REQ-9-01..REQ-9-10,
//	RI-1..RI-6, A-1..A-7, RO-1..RO-5, LC-1..LC-6, NSR-1..NSR-7,
//	ST-9-1..ST-9-7, SA-9-1..SA-9-7, SIF-9-1..SIF-9-6, SCR-9-1..SCR-9-7,
//	SCH-9-1..SCH-9-5, TRG-9-1..TRG-9-5, TC-9-1..TC-9-6, RIC-9-1..RIC-9-6,
//	RVW-9-1..RVW-9-6, RST-9-1..RST-9-5, PRJ-9-1..PRJ-9-6, SPR-9-1..SPR-9-6,
//	UCC-9-1..UCC-9-7, LIC-9-1..LIC-9-6, BPC-9-1..BPC-9-6, UIO-9-1..UIO-9-4)
//	— nothing here redefines M-7, RE-EVALUATE, trust, replay or the boundary
//	doctrine;
//	SR-1 re-evaluation never grants is preserved across the entire lifecycle
//	surface (INV-9-L4): machinery records are never authority acts (RST-9-A);
//	every review transition is an appended record and no method grants,
//	determines, enacts reconsideration, elevates or approves; every routing
//	payload is descriptive data naming the certified governance path;
//	triggers fire stimuli and records only and never invoke the engine
//	directly (TRG-9-2); review machinery is the sole lifecycle surface that
//	routes evaluation through the REVAL request model (RVW-9-2;
//	lifecycle-internal orchestration, AUTHORITY-ECOS-F-9-1-REVIEW-01 AD-7);
//	trust is never evaluated, weighted, cached, persisted or propagated by
//	any machinery element (NSR-3; TRG-9-5; INV-9-L8): it enters only at use
//	time inside the engine's certified trust gate (REQ-9-07);
//	wall-clock is pinned identity provenance and is never consulted as an
//	evaluation, scheduling or progression input (TC-9-2; INV-9-L5);
//	lifecycle progression is monotonic and reconstructable from appended
//	lineage (SPR-9-4, SPR-9-5; INV-9-L12) — the M7-8 realisation target;
//	machinery records enter re-evaluation exclusively as RI-4 inputs through
//	the certified seam (LIC-9-1; INV-9-L13) and there is no
//	lifecycle-to-Understanding authoring path (LIC-9-6; BX-9-8): this
//	package constructs no Understanding artefact and never modifies the
//	accepted ECOS-F:8 estate;
//	every durable machinery record enters exclusively via the certified
//	admission pipeline (INV-9-L14); nothing persists outside it or on any
//	failure path;
//	distributedly-originating artefacts remain governed-consumable while
//	distributed execution machinery remains excluded (BX-9-1 as clarified by
//	AUTHORITY-ECOS-F-9-1-REVIEW-01 AD-4; SI-1 remains binding;
//	AUTHORITY-RC-9-0-1-DISPOSITION-01).
//
// Namespace posture: ecos/lifecycle carries a PROPOSED registration posture
// only — actual namespace registration is an Authority act, never
// self-authorised (AUTHORITY-ECOS-F-9-2-REVIEW-01 AD-9 posture; the :9:4
// ecos/reeval precedent). The registration recommendation is carried in the
// ECOS-F:9:5 submission, not enacted here.
package lifecycle

import (
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// ClassLifecycle is the ECOS-LIFECYCLE contract class identifier (the 46th
// register class, second class of family F-ECOS-R, additive in-Revision-14;
// CR-9 delta register, ECOS-F:9:5).
const ClassLifecycle = "ECOS-LIFECYCLE"

// NamespaceLifecycle is the fixed lifecycle machinery namespace (INV-9-L1).
// The namespace remains PROPOSED at ECOS-F:9:5: actual namespace registration
// is an Authority act, never self-authorised (AUTHORITY-ECOS-F-9-2-REVIEW-01
// AD-9 posture). The namespace is not free text and never varies (INV-9-L1).
const NamespaceLifecycle = "ecos/lifecycle"

// Identity is the declared lifecycle machinery identity tuple (the
// declared-tuple form, consumed by the class specification ECOS-F:9:3
// D-1..D-4): {namespace, name, version}. The tuple is the entire machinery
// identity — no category, no locator, no trust, no governance element ever
// participates (INV-9-L1).
type Identity struct {
	Namespace string
	Name      string
	Version   string
}

// IdentityOf extracts the declared identity tuple from a candidate record.
func IdentityOf(a gen.Lifecycle) Identity {
	return Identity{Namespace: a.Namespace, Name: a.Name, Version: a.Version}
}

// String renders the identity in the canonical identity form (INV-9-L1):
// `ecos/lifecycle/<name>@<version>`. The rendering is purely derived from the
// tuple; machinery and authority never appear.
func (id Identity) String() string {
	return NamespaceLifecycle + "/" + id.Name + "@" + id.Version
}

// checkIdentity realises the identity admission obligation (INV-9-L1): tuple
// exactness, namespace exactness, non-empty name and version, and no
// category in the identity. Violation is a malformed construct, typed FF-8
// and fail closed.
//
// The check is a class-admission policy enforced at the Construct posture;
// it is evaluated on the candidate as received and never coerces input into
// validity.
func checkIdentity(a gen.Lifecycle) error {
	if a.Namespace != NamespaceLifecycle {
		return store.ET1("admit", "FF-8", "Namespace",
			"INV-9-L1: namespace is not the fixed lifecycle machinery namespace "+NamespaceLifecycle+": "+a.Namespace)
	}
	if strings.TrimSpace(a.Name) == "" {
		return store.ET1("admit", "FF-8", "Name",
			"INV-9-L1: identity name is empty")
	}
	if strings.TrimSpace(a.Version) == "" {
		return store.ET1("admit", "FF-8", "Version",
			"INV-9-L1: identity version is empty")
	}
	// INV-9-L1: category never appears in the identity tuple. The canonical
	// rendering must be exactly reproducible from the tuple with no
	// additional component.
	if id := IdentityOf(a); id.String() != NamespaceLifecycle+"/"+a.Name+"@"+a.Version {
		return store.ET1("admit", "FF-8", "Identity",
			"INV-9-L1: identity rendering is not the canonical ecos/lifecycle/<name>@<version> form")
	}
	// The record identity (Id, IR-1) must be present and non-empty: every
	// admitted record carries a register-marked identity.
	if strings.TrimSpace(a.Id) == "" {
		return store.ET1("admit", "FF-8", "Id",
			"INV-9-L1: record identity is empty (IR-1)")
	}
	return nil
}
