package tests

import "github.com/chorais/lattice/internal/operator"

// attributedRequest fills the DP-ID-E attribution set (WS-B-2 M-B2-2) plus
// explicit lineage-bearing references (WS-B-5 M-B5-5 Option B
// refuse-and-require: empty PerspectiveRef/KnowledgeRef are refused typed —
// test-perspective-811/test-assertion-811 are dangling test references by
// design; existence is not an admission concern) on a base engram craft
// request. Every engram craft that must succeed goes through this helper;
// anonymous crafts are refused by the operator layer.
func attributedRequest(base operator.CreateRequest) operator.CreateRequest {
	base.RequestedBy = "requested-by-principal"
	base.ExecutedBy = "understanding-runtime"
	base.ReviewedBy = "governance-review"
	base.ApprovedBy = "owning-system"
	base.ProviderIdentity = "provider-lattice"
	base.DeterminismProfile = "deterministic-replay"
	if base.PerspectiveRef == "" {
		base.PerspectiveRef = "test-perspective-811"
	}
	if base.KnowledgeRef == "" {
		base.KnowledgeRef = "test-assertion-811"
	}
	return base
}
