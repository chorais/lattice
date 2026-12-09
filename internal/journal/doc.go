// Package journal realises the LRV-H1 Evidence Journal (ADDENDUM-03;
// AUTHORITY-ECOS-F-15-LRV-ADDENDUM-03) as a first-class runtime artefact for
// the Lattice Realisation Validation programme (ECOS-F:15).
//
// Governing principle of record: "Trust is placed in evidence, not in
// execution" — and the journal is the trust surface (S3B-COMMISSION-01 §16):
// the examples are not the trust surface; the journal is. Every section
// J-1..J-15 is either present or explicitly disclosed absent; no section may
// be omitted silently (S3B-COMMISSION-01 §4).
//
// The package is additive and dependency-light: it defines the typed journal
// model, the closed Runtime → Journal stage mapping (LRV-H1-D2), the digest
// floor over the runtime's shared SHA-256 key\x00value\x00 line convention
// (LRV-H1-D3), replay recording (original digest + replay digest + replay
// result — never implicit equality, never narrative confirmation), and a
// fail-closed builder whose refusals realise the failure tests RAT-H1-F1..F5
// (missing section · missing digest · unmapped stage · absent replay
// evidence → Refused; critical unfiled authority citation → Raised).
//
// Determinism (AC-H1-6): the journal digest is derived without the J-3
// execution timestamp and without the journal digest itself — two builds
// over the same pinned inputs produce the same journal digest regardless of
// wall-clock time. The runtime chain carries no timestamps of its own
// (deterministic by design); J-3 is caller-supplied evidence, never digested
// state.
//
// Independent review (IR-1..IR-10, RAT-H1-G5): Verify decodes a rendered
// journal document, recomputes its digest and re-checks completeness — an
// independent reviewer can assess a run from the journal alone, without
// re-running Lattice and without reading its source.
package journal
