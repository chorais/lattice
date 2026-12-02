// Package addressing realises the WS-14-B Addressing Core (F14-2-D2) and
// the Object Model Addressability sub-commission (F14-2B-D1..D3,
// AUTHORITY-ECOS-F-14-2B-COMMISSION-01) over the certified single-estate
// posture of ADR-0145 and ADR-0146.
//
// Doctrine discipline (binding throughout):
//
//	AM-1/AM-7 — an address is opaque and location-independent; it never
//	            encodes, confers or implies authority. Addressability
//	            is distinct from authority (AC-7/AC-17).
//	AM-4/AA-1 — an absent designation is local-only; the recognised
//	            local designations are "core" (the single authority
//	            domain's presentation handle) and the reserved registry
//	            modes. ANY other designation is an authority-boundary
//	            violation and is refused fail-closed before any
//	            authority consultation occurs.
//	AM-6    — the lattice:// locator-plane scheme is a DECLARED
//	            IMPLEMENTATION RENDERING of the addressability surface,
//	            never an adopted global grammar. Every disclosure that
//	            renders one states this.
//	VG-2    — resolution consults authority: the B-7 access gate
//	            evaluates every materialised record at access; a denied
//	            record is located but its content is withheld.
//	RG-1    — authority consultation is class-granularity through the
//	            Registry Seam; object-level lookup happens after the
//	            seam consultation, never instead of it.
//	DT-2    — node admission and retirement are authority acts; this
//	            package neither admits nor retires anything.
package addressing
