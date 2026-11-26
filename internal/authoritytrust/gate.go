// Package authoritytrust implements the Layer A authority-trust admission
// gate (ADR-0157 D-2; REGISTRY-ARCHITECTURE PL-4 M-L5, register revision 13).
//
// Layer A asks exactly one question: "may this authority claim be
// accepted?" It is an ADMISSION concern, layered above the canonical
// ADR-0154 admission pipeline and strictly distinct from the Layer B
// use-posture layer (L-21, internal/behaviour trust evaluation):
//
//	Layer A — admission: may this authority claim be accepted at all?
//	Layer B — use posture: how may this be used, by whom, at what level?
//
// The gate is ADDITIVE AND TIGHTENING (CR-2): it refuses, fail-closed
// (FF-3/FF-9), authority claims whose declared provenance chain cannot be
// answered from the document as received — claims that were previously
// accepted unexamined. It is not authorisation, execution permission,
// capability grant, or federation, and it never grants or denies use: Layer
// B behaviour is unchanged (ADR-0157 §16 equivalence).
//
// Provenance may travel; trust remains local (ADR-0157 D-5). The gate
// produces conditions, never records: no verdict, decision or state is
// persisted, cached or propagated. It is stateless — every admission is
// evaluated against the document as received.
package authoritytrust

import (
	"fmt"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/provenance"
	"github.com/chorais/lattice/internal/store"
)

// Failure classes refused by the gate. No new failure class is created
// (ADR-0157 D-8): FF-3 is the origin unestablishable-or-contradicting class,
// FF-9 the required-provenance-unanswerable class.
const (
	FailureOriginUnestablishable  = "FF-3"
	FailureProvenanceUnanswerable = "FF-9"
)

// Verdict is the outcome of a Layer A evaluation: admission conditions,
// never records.
type Verdict struct {
	// Accepted reports whether the authority claim may be admitted.
	Accepted bool
	// FailureClass is the typed refusal class ("FF-3" or "FF-9"); empty
	// when accepted.
	FailureClass string
	// ElementID is the canonical chain element whose question went
	// unanswered (PR-1..PR-6); empty when accepted.
	ElementID string
	// Detail carries the fail-closed explanation.
	Detail string
	// InScope reports whether the document was an authority-claim document
	// (its class carries the register-declared claim surface). Out-of-scope
	// documents are accepted unexamined: the gate gates authority claims
	// only. Classes that record acts of authority without carrying the
	// claim surface (e.g. FB-GOVERNANCE-RECORDS, whose "Authority Class"
	// field records a governance act) are outside claim scope: they record
	// authority and never exercise it.
	InScope bool
}

// Evaluate applies the Layer A gate to a document. Scope is resolved
// mechanically from the generated class registry against the register-
// declared claim surface (gen.AuthorityClaimClasses); evaluation consumes
// the canonical provenance chain (internal/provenance) and refuses on the
// first unanswered element in canonical order:
//
//	PR-1 unanswered → FF-3 (authority origin unestablishable);
//	PR-2..PR-6 unanswered → FF-9 (required provenance unanswerable).
//
// A document that cannot be resolved at all has no answerable origin and is
// refused FF-3. Evaluation is deterministic and read-only.
func Evaluate(document []byte) Verdict {
	chain, err := provenance.Resolve(document)
	if err != nil {
		return Verdict{
			FailureClass: FailureOriginUnestablishable,
			ElementID:    "PR-1",
			Detail:       fmt.Sprintf("authority origin unestablishable: provenance chain unresolvable (%v)", err),
		}
	}
	if !claimClass(chain.ClassID) {
		return Verdict{Accepted: true}
	}
	if r := chain.Unanswered(); r != nil {
		if r.ElementID == "PR-1" {
			return Verdict{
				Accepted:     false,
				FailureClass: FailureOriginUnestablishable,
				ElementID:    r.ElementID,
				Detail: fmt.Sprintf("authority origin unestablishable: %s (%s) is not answerable from the document as received",
					r.Name, r.Question),
				InScope: true,
			}
		}
		return Verdict{
			Accepted:     false,
			FailureClass: FailureProvenanceUnanswerable,
			ElementID:    r.ElementID,
			Detail: fmt.Sprintf("required provenance unanswerable: %s (%s) is not answerable from the document as received",
				r.Name, r.Question),
			InScope: true,
		}
	}
	return Verdict{Accepted: true, InScope: true}
}

// AdmitGate is the Layer A admission gate in pipeline form: it returns nil
// when the claim is accepted (or out of scope) and a typed ET-1 store
// failure carrying the refusal class and chain element otherwise. The gate
// holds no state and touches no store; it is a pure function of the
// document as received.
func AdmitGate(ref store.RecordRef, document []byte) error {
	v := Evaluate(document)
	if v.Accepted {
		return nil
	}
	return store.ET1("persist", v.FailureClass, v.ElementID, v.Detail)
}

// claimClass reports whether classID is an authority-claim class under the
// register-declared claim surface.
func claimClass(classID string) bool {
	for _, c := range gen.AuthorityClaimClasses() {
		if c == classID {
			return true
		}
	}
	return false
}
