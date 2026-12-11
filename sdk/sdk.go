// Package sdk is the Tranche-17 SDK Foundation Realisation surface
// (AUTHORITY-ECOS-F-17-WS-G-SDK-REALISATION-01): a stable, governed
// developer facade over the realised Lattice runtime.
//
// Boundary doctrine of record (SDK-SEAM-01 DISPOSITION-01):
//
//	CLI      = stewardship acts, diagnostics, operational workflows
//	SDK      = query, inspection, import, export, understanding execution,
//	           executor pattern, persist, exchange, registry read
//	Service  = registry write surfaces, exchange at scale (future, gated)
//	Internal = replay, conditioning, governance, evidence lineage, trust
//
// The SDK is a facade, never a second runtime (ADDENDUM-01 §11): every SDK
// operation routes through the same internal packages the CLI routes
// through — internal/invocation, internal/operator, internal/exchange,
// internal/registry, internal/generation, internal/lens,
// internal/perspective. No runtime behaviour is re-implemented here, and no
// internal/ or cmd/ package was modified to create this surface.
//
// Release gates honoured by construction (SDK-C1..SDK-C6):
//
//	SDK-C1  Deterministic runtime gate — executors/queries/inspection only;
//	        no journal, replay or stimulus internals are exposed.
//	SDK-C2  Governance gate            — all write paths route through
//	        operator import (Registry Mode admission); no admission bypass.
//	SDK-C3  Vocabulary gate            — the SDK declares no vocabulary of
//	        its own; registry-driven classes, families and conflict-strategy
//	        membership resolve through the runtime packages.
//	SDK-C4  Contract gate              — mirrored request/response shapes are
//	        pure-data copies of the accepted internal contract structures;
//	        nothing new is invented.
//	SDK-C5  Conditioning gate          — understanding execution replicates
//	        the accepted CLI conditioning path byte-identically (PC-02,
//	        MPV-RL-1).
//	SDK-C6  Storage provider gate      — provider capabilities are exposed at
//	        the capability level only; no driver types, driver APIs or
//	        database internals appear in the public surface.
//
// Every exported type is an SDK-declared pure-data mirror. Internal types
// never appear in exported signatures (AC-SDK-R7): external callers can use
// this package without importing any internal package.
package sdk

import (
	"fmt"

	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/operator"
	"github.com/chorais/lattice/internal/store"
)

// ProviderSpec declares the storage provider a session opens, mirroring the
// CLI --provider/--location posture (SDK-C6: provider names and locations
// only — never driver configuration).
type ProviderSpec struct {
	// Name is the provider name of record (e.g. "filesystem", "sqlite").
	Name string
	// Location is the provider storage root.
	Location string
}

// RecordRef is the SDK mirror of the internal record reference: the minimal
// addressable identity of one persisted record.
type RecordRef struct {
	Class string
	ID    string
}

// String renders the reference in the canonical class/id form.
func (r RecordRef) String() string { return r.Class + "/" + r.ID }

// Capabilities is the SDK mirror of the storage provider capability
// declaration (SDK-C6: capability level only — the SDK never exposes driver
// types, driver APIs or database internals).
type Capabilities struct {
	Transactions          bool
	Snapshots             bool
	Backup                bool
	Restore               bool
	Replication           bool
	ExternalisedStorage   bool
	Sharding              bool
	Compression           bool
	Encryption            bool
	OptimisticConcurrency bool
	Enumeration           bool
	GeneralEnumeration    bool
	RepositoryIndex       bool
	RegistryMode          bool
}

// mirrorCapabilities converts the internal capability declaration into the
// SDK mirror. Field correspondence is positional and complete.
func mirrorCapabilities(c store.Capabilities) Capabilities {
	return Capabilities{
		Transactions:          c.SupportsTransactions,
		Snapshots:             c.SupportsSnapshots,
		Backup:                c.SupportsBackup,
		Restore:               c.SupportsRestore,
		Replication:           c.SupportsReplication,
		ExternalisedStorage:   c.SupportsExternalisedStorage,
		Sharding:              c.SupportsSharding,
		Compression:           c.SupportsCompression,
		Encryption:            c.SupportsEncryption,
		OptimisticConcurrency: c.SupportsOptimisticConcurrency,
		Enumeration:           c.SupportsEnumeration,
		GeneralEnumeration:    c.SupportsGeneralEnumeration,
		RepositoryIndex:       c.SupportsRepositoryIndex,
		RegistryMode:          c.SupportsRegistryMode,
	}
}

// Outcome reports what a governed lifecycle operation did (import posture
// of record: CREATED / SUPERSEDED / RETIRED / PRESENT-IDENTICAL).
type Outcome string

const (
	// OutcomeCreated: the identity was absent and the document was admitted.
	OutcomeCreated Outcome = "CREATED"
	// OutcomeSuperseded: the operation advanced a chain to a new tip.
	OutcomeSuperseded Outcome = "SUPERSEDED"
	// OutcomeRetired: the operation retired a chain (terminal).
	OutcomeRetired Outcome = "RETIRED"
	// OutcomePresentIdentical: the identity was present with byte-identical
	// content; the import is a disclosed no-op.
	OutcomePresentIdentical Outcome = "PRESENT-IDENTICAL"
)

// ErrNotRealised is the public alias of the runtime's not-realised
// degradation: a dispatched executor kind with no hosted executor. External
// callers can classify it with errors.Is without importing internal
// packages. The substrate never synthesises an outcome (fail-closed).
var ErrNotRealised = invocation.ErrNotRealised

// IsET1 reports whether an error carries an internal ET-1 refusal (governed
// failure: the operation was refused before any estate effect).
func IsET1(err error) bool { return store.IsET1(err) }

// IsET2 reports whether an error carries an internal ET-2 honest
// degradation (the estate truthfully reports absence or non-deliverability).
func IsET2(err error) bool { return store.IsET2(err) }

// Session is one opened SDK facade over the realised runtime. A session
// opens BOTH accepted runtime surfaces with CLI parity: the operator
// session (lifecycle stewardship, status, verify, import, export,
// discovery, resolution) and the invocation runtime (behaviour executors,
// persist, enumerate, query dispatch). Both surfaces ride the same declared
// provider estate; the SDK adds no third store, no second runtime.
type Session struct {
	sess *operator.Session
	rt   *invocation.Runtime
}

// Open opens an SDK session over the declared provider, mirroring the CLI
// lifecycle open posture (operator.Open) plus the behaviour posture
// (invocation runtime with the accepted executor set registered — the same
// registration set the CLI behaviour command hosts).
func Open(spec ProviderSpec) (*Session, error) {
	ispec := invocation.ProviderSpec{Name: spec.Name, Location: spec.Location}
	sess, err := operator.Open(ispec)
	if err != nil {
		return nil, fmt.Errorf("sdk: open operator session: %w", err)
	}
	rt, err := invocation.Open(ispec)
	if err != nil {
		sess.Close()
		return nil, fmt.Errorf("sdk: open invocation runtime: %w", err)
	}
	if err := registerBehaviourExecutors(rt); err != nil {
		rt.Close()
		sess.Close()
		return nil, err
	}
	return &Session{sess: sess, rt: rt}, nil
}

// Close releases both opened runtime surfaces.
func (s *Session) Close() {
	if s.rt != nil {
		s.rt.Close()
	}
	if s.sess != nil {
		s.sess.Close()
	}
}

// Revision reports the current estate revision (stewardship disclosure).
func (s *Session) Revision() int { return s.sess.Revision() }

// Capabilities reports the declared provider capabilities (SDK-C6 gate:
// capability level only).
func (s *Session) Capabilities() Capabilities {
	return mirrorCapabilities(s.rt.Store().Capabilities())
}
