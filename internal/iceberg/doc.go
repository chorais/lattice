// Package iceberg realises Iceberg Preservation Stewardship (ECOS-F:17
// WS-G, AUTHORITY-ECOS-F-17-WS-G-ICEBERG-PRESERVATION-REALISATION-01) as the
// operational preservation layer of the ECOS runtime.
//
// Iceberg is the accepted stewardship chain's preservation service:
// RegistryHub (Meaning Definition) → Pathfinder (Discovery) → Synaptic
// (Meaning Between) → Synthesis (Understanding) → Governance Framework
// (Decision) → Lattice (Persistence) → Iceberg (Preservation). Iceberg owns
// Retention, Archival, Rehydration, Historical Reconstruction, Replay
// Preservation and Preservation Classification (IPD-PD-1). Iceberg does not
// own trust, encryption, keys, authentication, authorisation or federation:
// those remain WS-S and WS-I concerns, and this package implements them
// nowhere (IRT-17/IRT-18; the only hashing is integrity digesting, never
// confidentiality).
//
// Realised capabilities and their doctrine of record:
//
//   - Preservation taxonomy (Classes A–F, nine artefact kinds, per-class
//     entitlements and replay tiers) — IPD-D1 §3/§5 (IPD-PD-2).
//   - Archival trigger engine (T1..T6, precedence T1>T2>T3>T4>T5>T6,
//     deterministic, fail-closed, replayable) — IPD-D2 (IPD-PD-3); the A1
//     conflict/failure battery IRT-21..IRT-32 is carried by trigger_test.go.
//   - Archival policy transitions (PL-0..PL-3, no silent loss, no silent
//     downgrade, retired floor forever) — IPD-D3; "retirement deletes
//     nothing. Retirement closes."
//   - Rehydration (RH-1..RH-5, outcome model REHYDRATED / PARTIAL / DENIED /
//     UNRECOVERABLE / INVALID, Reference→Replay→Reconstruct→Restore state
//     discipline) — IPD-D4 (IPD-PD-4).
//   - Replay preservation (RP-1..RP-4; Registry and Understanding replay
//     variance NONE) — IPD-D7.
//   - Current-vs-historical truth enforcement (historical truth disclosed,
//     never served as current) — IPD-D6 / PD-IPD-6a.
//   - Preservation Catalogue with full trigger-input lineage, custody
//     rebuild and wire-grade export — IPD-D3 §6 / DR-5.
//   - WS-I readiness evidence (DR-1..DR-10 satisfied locally, no mesh
//     behaviour) and WS-S fail-closed hooks (ISR-1..ISR-5 supported, nothing
//     trusted, no cryptography) — IR-9/IR-10.
//
// Single runtime, single node. No listeners, no endpoints, no transport, no
// service processes: this package is an in-process stewardship library
// (AG-4 preserved; P5-R remains gated).
package iceberg
