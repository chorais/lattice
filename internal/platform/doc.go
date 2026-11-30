// Package platform implements the ECOS-F:10 Platform Surfaces
// (AUTHORITY-ECOS-F-10-3-COMMISSION-01) realising the ratified :10:2
// specification estate (AUTHORITY-ECOS-F-10-2-REVIEW-01 AD-2..AD-8):
//
//	PS-2 Configuration                                  (config.go      — CFG-1..CFG-18)
//	PS-5/PS-6 Packaging & Distribution                  (package.go     — PKG-1..10, RT-1..9, DST-1..6)
//	PS-1 Deployment                                     (deploy.go      — DEP-1..16)
//	PS-3/PS-4 Authentication & Secrets                  (authsecrets.go — AUTH-1..9, SEC-1..9)
//	PS-7/PS-8 Operations & Observability                (operations.go  — OPS-1..15, OBS-1..8)
//
// Authority discipline (binding throughout; cornerstones PB-2..PB-5):
//
//	secrets never create trust (PB-2, SEC-1: "Secrets protect operation.
//	  Secrets do not create trust.");
//	authentication is not identity (PB-3, AUTH-6): role legitimacy is
//	  platform-plane and instance-scoped; no portable, attested,
//	  cross-estate identity exists anywhere in this package;
//	administrative access never invalidates governance (PB-4): every
//	  operator path terminates in an operational-plane record; the
//	  package exposes no register write, no pause lift, no progression
//	  step, no reconsideration, no determination, no certification or
//	  validation act (OB-1);
//	no certified-surface bypass (PB-5): platform surfaces consume
//	  validated capability estates by reference and probe certified
//	  surfaces read-only; no path reaches estate internals around the
//	  certified CLI/API estate (X-9);
//	zero grant propagation (PB-9/M8-11): no path in this package
//	  produces executed=true, grants=true or any equivalent authority
//	  mutation (structurally asserted by the test corpus);
//	fail-closed operations (PB-10): every refusal in this package is a
//	  typed PlatformRefusal; no silent fallback, no degraded mode, no
//	  auto-repair exists;
//	evidence-class separation (PB-11): operational-plane records never
//	  merge into lineage, progression, certification or validation
//	  estates; every operational/telemetry record carries the SP-4
//	  non-assessment marker (OBS-1/OBS-2);
//	single-node posture (PB-7/SI-1): artefacts, deployment, restart and
//	  distribution are single-node; estate-relative addressing
//	  awareness is permitted, execution awareness is prohibited (AE-3);
//	register and regeneration integrity (PB-12): packaging integrates
//	  the REGENERATION GATE (PKG-2/PKG-3) and mandatorily records the
//	  Register Revision identity (RT-4), read read-only from
//	  internal/registryseam — the revision is never modified here.
//
// Platform surfaces consume validated capabilities; they do not redefine
// them (F10-R-1). No capability behaviour is defined or altered in this
// package (PB-1). No namespace registration is made; ecos/platform
// remains a candidate deferred to :10:4/:10:5 evidence.
//
// Realisation traceability: every realised feature carries its
// specification requirement, boundary constraint and milestone condition
// anchors in doc comments and in the behavioural-traceability deliverable
// (ECOS-F-10-3-d6).
package platform
