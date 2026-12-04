package operator

import (
	"strings"

	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// Attribution capture (WS-B-2 M-B2-2, DG-08 DP-ID-E): the engram is an
// identity-bearing understanding artefact — an interpretation-capable
// surface — so its craft path carries the complete DP-ID-E set:
//
//   - Requested By · Executed By · Reviewed By · Approved By (roles);
//   - Provider Identity · Determinism Profile (provenance).
//
// No anonymous creation: an engram craft that carries no attribution is
// refused with a typed ET-1 error. Provider identity is provenance only
// (DP-ID-C): it is rendered into Provenance, never into Authority, and is
// never elevated to an authority surface. Tombstone documents (retirement
// records, DEL-1) are exempt: they are not interpretation-capable surfaces;
// their provenance is the retired record's own Understanding Event
// reference (WS-B-4 M-B4-6 posture).

// attributionOf builds and validates the DP-ID-E role set from a craft
// request. Refusals are the understandingevent Attribution typed ET-1
// errors (role name disclosed, fail closed).
func attributionOf(r CreateRequest) (understandingevent.Attribution, error) {
	a := understandingevent.Attribution{
		RequestedBy: r.RequestedBy,
		ExecutedBy:  r.ExecutedBy,
		ReviewedBy:  r.ReviewedBy,
		ApprovedBy:  r.ApprovedBy,
	}
	if err := a.Validate(); err != nil {
		return understandingevent.Attribution{}, err
	}
	return a, nil
}

// carriesAttribution reports whether the request declares any part of the
// DP-ID-E set. A partially-filled set is refused by attributionOf /
// craftProvenanceOf — carriage is all-or-nothing, never silently degraded.
func carriesAttribution(r CreateRequest) bool {
	return r.RequestedBy != "" || r.ExecutedBy != "" || r.ReviewedBy != "" ||
		r.ApprovedBy != "" || r.ProviderIdentity != "" || r.DeterminismProfile != ""
}

// requireEngramAttribution enforces the no-anonymous-creation floor on the
// engram craft path (WS-B-2 M-B2-2; RAT-B2-2-9 posture at the craft layer).
func requireEngramAttribution(r CreateRequest) error {
	if !carriesAttribution(r) {
		return store.ET1("engram-attribution", "", "Attribution",
			"engram craft refuses anonymous creation: the DP-ID-E attribution set "+
				"(Requested By, Executed By, Reviewed By, Approved By, Provider Identity, "+
				"Determinism Profile) is mandatory on an understanding artefact "+
				"(DG-08 DP-ID-E; WS-B-2 M-B2-2)")
	}
	return nil
}

// craftProvenanceOf renders the provider-identity and determinism-profile
// provenance entries. Both are mandatory parts of the DP-ID-E set on an
// attribution-bearing craft: a profile-less provider posture would leave the
// execution undeterminable at replay (R-B2-M2-3), and a provider without
// identity provenance would be an anonymous execution. The refusal is typed
// ET-1 (ER-A4: missing attribution refused).
func craftProvenanceOf(r CreateRequest) (map[string]any, error) {
	if strings.TrimSpace(r.ProviderIdentity) == "" || strings.TrimSpace(r.DeterminismProfile) == "" {
		return nil, store.ET1("engram-attribution", "", "Provider Identity",
			"provider identity and determinism profile are mandatory DP-ID-E provenance "+
				"on an attribution-bearing engram craft (DP-ID-E; DP-ID-C provenance-only; WS-B-2 M-B2-2)")
	}
	return map[string]any{
		"Provider Identity":   r.ProviderIdentity,
		"Determinism Profile": r.DeterminismProfile,
	}, nil
}

// requireEngramLineageRefs enforces the explicit-provenance floor on the
// engram craft path (WS-B-5 M-B5-5, F-MB25-A determination Option B
// refuse-and-require): the certified corpus placeholders fa-perspective-000
// / fa-assertion-000 are retired as craft defaults and the runtime never
// substitutes a lineage-bearing reference (CA-25-1..3; PI-1: provenance is
// never invented — explicit provenance or typed refusal, no third path).
// It runs after the DP-ID-E attribution mandate so the established refusal
// precedence (identity → event → attribution → lineage references) is
// preserved.
func requireEngramLineageRefs(r CreateRequest) error {
	if strings.TrimSpace(r.PerspectiveRef) == "" {
		return store.ET1("engram-attribution", "", "Perspective Contributors",
			"engram craft requires an explicit PerspectiveRef: the certified default "+
				"fa-perspective-000 is retired (F-MB25-A determination, WS-B-5 M-B5-5, "+
				"Option B refuse-and-require; CA-25-2; PI-1 — provenance is never invented)")
	}
	if strings.TrimSpace(r.KnowledgeRef) == "" {
		return store.ET1("engram-attribution", "", "Source Knowledge",
			"engram craft requires an explicit KnowledgeRef: the certified default "+
				"fa-assertion-000 is retired (F-MB25-A determination, WS-B-5 M-B5-5, "+
				"Option B refuse-and-require; CA-25-3; PI-1 — provenance is never invented)")
	}
	return nil
}
