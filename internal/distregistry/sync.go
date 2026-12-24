package distregistry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/chorais/lattice/internal/store"
)

// IngestOutcome is the deterministic disposition of one synchronised record
// update (commission §10-C).
type IngestOutcome string

const (
	// IngestAdmitted: the update was accepted and persisted.
	IngestAdmitted IngestOutcome = "ADMITTED"
	// IngestDuplicate: an identical update at the same revision was
	// already accepted; the ingest is idempotent and effects nothing
	// (SYNC-04, TM4-11).
	IngestDuplicate IngestOutcome = "DUPLICATE"
	// IngestStale: the update carries a lower revision than the accepted
	// one and is rejected; anti-rollback holds (SYNC-05, TM4-03).
	IngestStale IngestOutcome = "STALE"
	// IngestConflict: competing revisions cannot be reconciled under the
	// deterministic rule; the record is quarantined and excluded from
	// active resolution (SYNC-06, SYNC-07).
	IngestConflict IngestOutcome = "CONFLICT"
	// IngestTerminalRevoked: a local terminal revocation stands; the
	// update cannot resurrect the record (SYNC-09, TM4-04).
	IngestTerminalRevoked IngestOutcome = "TERMINAL-REVOKED"
	// IngestRefused: the update failed integrity, trust or schema
	// verification and was never admitted.
	IngestRefused IngestOutcome = "REFUSED"
)

// IngestOptions carries one synchronised record update presented by an
// authenticated peer.
type IngestOptions struct {
	// Record is the presented record. Its declared digest must verify
	// against its canonical content; a mismatch is refused and the record
	// is never admitted (SYNC-03, TM4-02).
	Record Record
	// AuthenticatedPeer is the peer principal verified upstream through
	// the identity boundary. Empty values are refused: ingest never runs
	// unauthenticated (SYNC-02, TM4-05).
	AuthenticatedPeer string
	// Now is the declared evaluation instant.
	Now time.Time
}

// Ingest applies one synchronised record update under the deterministic
// version rule. Ingest never widens authority: the update is data, its
// admission depends on integrity, publisher trust and the revision rule,
// and admission confers no execution permission (commission §8, §10-C).
func (s *Store) Ingest(opts IngestOptions) (IngestOutcome, error) {
	const op = "registry-ingest"
	if opts.Now.IsZero() {
		return IngestRefused, store.ET1(op, "F18-4-REGISTRY-NOW", "Now", "ingest requires a declared evaluation instant")
	}
	if opts.AuthenticatedPeer == "" {
		s.audit(opts.Now, op, auditOutcomeRefused, opts.Record.ID, opts.Record.PublisherNode, opts.Record.Revision, "ingest refused: unauthenticated peer")
		return IngestRefused, store.ET1(op, "F18-4-REGISTRY-AUTH", "AuthenticatedPeer",
			"ingest requires an authenticated peer verified through the identity boundary; unauthenticated synchronisation is refused (SYNC-02)")
	}
	r := opts.Record
	if err := r.validate(op); err != nil {
		s.audit(opts.Now, op, auditOutcomeRefused, r.ID, r.PublisherNode, r.Revision, "ingest refused: record schema")
		return IngestRefused, err
	}
	if !r.VerifyDigest() {
		s.audit(opts.Now, op, auditOutcomeRefused, r.ID, r.PublisherNode, r.Revision, "ingest refused: integrity verification failed")
		return IngestRefused, store.ET1(op, "F18-4-REGISTRY-INTEGRITY", "Digest",
			"synchronised record failed integrity verification and is refused (SYNC-03, TM4-02)")
	}
	if s.PublisherTrusted == nil || !s.PublisherTrusted(r.PublisherNode, opts.Now) {
		s.audit(opts.Now, op, auditOutcomeRefused, r.ID, r.PublisherNode, r.Revision, "ingest refused: unknown or untrusted publisher")
		return IngestRefused, store.ET1(op, "F18-4-REGISTRY-TRUST", "PublisherNode",
			"ingest refused: the publishing node is not known and trusted by this node (REG4-06, TM4-06)")
	}
	if r.State != StateActive && r.State != StateRevoked && r.State != StateWithdrawn {
		return IngestRefused, store.ET1(op, "F18-4-REGISTRY-STATE", "State", "synchronised record carries an undeclared state")
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	existing, err := s.read(r.ID)
	if err != nil {
		// No accepted revision exists: admit if not locally conflicted.
		if _, conflicted := s.readConflict(r.ID); conflicted {
			s.appendAuditLocked(AuditEvent{At: opts.Now.UTC(), Op: op, Outcome: auditOutcomeQuarant, RecordID: r.ID, PublisherNode: r.PublisherNode, Revision: r.Revision, Detail: "ingest quarantined: record is in conflict quarantine"})
			return IngestConflict, nil
		}
		if err := s.write(r); err != nil {
			return IngestRefused, err
		}
		s.appendAuditLocked(AuditEvent{At: opts.Now.UTC(), Op: op, Outcome: auditOutcomeAdmitted, RecordID: r.ID, PublisherNode: r.PublisherNode, Revision: r.Revision, Detail: "synchronised record admitted"})
		return IngestAdmitted, nil
	}

	// Terminal revocation: a locally revoked record never returns to
	// active resolution. A stale active revision is classified by the
	// anti-rollback rule; a resurrection attempt at or above the local
	// revision is quarantined against the terminal state rather than
	// reconciled by recency (no last-write-wins as authority).
	if existing.State == StateRevoked && r.State == StateActive {
		if r.Revision < existing.Revision {
			s.appendAuditLocked(AuditEvent{At: opts.Now.UTC(), Op: op, Outcome: auditOutcomeRefused, RecordID: r.ID, PublisherNode: r.PublisherNode, Revision: r.Revision, Detail: "ingest refused: stale active revision against terminal revocation (anti-rollback)"})
			return IngestStale, nil
		}
		s.appendAuditLocked(AuditEvent{At: opts.Now.UTC(), Op: op, Outcome: auditOutcomeQuarant, RecordID: r.ID, PublisherNode: r.PublisherNode, Revision: r.Revision, Detail: "ingest quarantined: local terminal revocation stands"})
		return IngestTerminalRevoked, nil
	}

	// Version rule (deterministic; anti-rollback).
	switch {
	case r.Revision > existing.Revision:
		if err := s.write(r); err != nil {
			return IngestRefused, err
		}
		s.appendAuditLocked(AuditEvent{At: opts.Now.UTC(), Op: op, Outcome: auditOutcomeAdmitted, RecordID: r.ID, PublisherNode: r.PublisherNode, Revision: r.Revision, Detail: "synchronised record admitted at a higher revision"})
		return IngestAdmitted, nil
	case r.Revision < existing.Revision:
		s.appendAuditLocked(AuditEvent{At: opts.Now.UTC(), Op: op, Outcome: auditOutcomeRefused, RecordID: r.ID, PublisherNode: r.PublisherNode, Revision: r.Revision, Detail: "ingest refused: stale revision (anti-rollback)"})
		return IngestStale, nil
	default: // equal revision
		if r.Digest == existing.Digest {
			s.appendAuditLocked(AuditEvent{At: opts.Now.UTC(), Op: op, Outcome: auditOutcomeAdmitted, RecordID: r.ID, PublisherNode: r.PublisherNode, Revision: r.Revision, Detail: "ingest duplicate suppressed idempotently"})
			return IngestDuplicate, nil
		}
		// Same revision, different body: irreconcilable under the
		// deterministic rule. Quarantine, never last-write-wins.
		if err := s.writeConflict(r); err != nil {
			return IngestRefused, err
		}
		s.appendAuditLocked(AuditEvent{At: opts.Now.UTC(), Op: op, Outcome: auditOutcomeQuarant, RecordID: r.ID, PublisherNode: r.PublisherNode, Revision: r.Revision, Detail: "ingest quarantined: conflicting revision at equal version"})
		return IngestConflict, nil
	}
}

// admitLocked applies the deterministic version rule to an incoming record
// against an accepted revision. It is shared by publication duplicate
// handling and synchronisation ingest so that both paths disposition
// identically (REG4-07, SYNC-04..07).
func (s *Store) admitLocked(incoming, existing Record, op string, now time.Time) (Record, error) {
	switch {
	case incoming.Revision > existing.Revision:
		// Publication cannot restore a terminally revoked record to active
		// resolution, whatever the revision (SYNC-09 lineage, TM4-04).
		if existing.State == StateRevoked && incoming.State == StateActive {
			s.appendAuditLocked(AuditEvent{At: now.UTC(), Op: op, Outcome: auditOutcomeRefused, RecordID: incoming.ID, PublisherNode: incoming.PublisherNode, Revision: incoming.Revision, Detail: "refused: the record is terminally revoked and cannot be restored to active resolution"})
			return Record{}, store.ET1(op, "F18-4-REGISTRY-STATE", "State",
				"record refused: a terminally revoked record cannot be restored to active resolution (SYNC-09, TM4-04)")
		}
		if err := s.write(incoming); err != nil {
			return Record{}, err
		}
		s.appendAuditLocked(AuditEvent{At: now.UTC(), Op: op, Outcome: auditOutcomeAdmitted, RecordID: incoming.ID, PublisherNode: incoming.PublisherNode, Revision: incoming.Revision, Detail: "record admitted at a higher revision"})
		return incoming, nil
	case incoming.Revision < existing.Revision:
		s.appendAuditLocked(AuditEvent{At: now.UTC(), Op: op, Outcome: auditOutcomeRefused, RecordID: incoming.ID, PublisherNode: incoming.PublisherNode, Revision: incoming.Revision, Detail: "refused: stale revision (anti-rollback)"})
		return Record{}, store.ET1(op, "F18-4-REGISTRY-REVISION", "Revision",
			"record refused: a stale revision never replaces a newer accepted revision (anti-rollback, SYNC-05, TM4-03)")
	default:
		if incoming.Digest == existing.Digest {
			s.appendAuditLocked(AuditEvent{At: now.UTC(), Op: op, Outcome: auditOutcomeAdmitted, RecordID: incoming.ID, PublisherNode: incoming.PublisherNode, Revision: incoming.Revision, Detail: "duplicate suppressed idempotently"})
			return existing, nil
		}
		if err := s.writeConflict(incoming); err != nil {
			return Record{}, err
		}
		s.appendAuditLocked(AuditEvent{At: now.UTC(), Op: op, Outcome: auditOutcomeQuarant, RecordID: incoming.ID, PublisherNode: incoming.PublisherNode, Revision: incoming.Revision, Detail: "quarantined: conflicting revision at equal version"})
		return Record{}, store.ET1(op, "F18-4-REGISTRY-CONFLICT", "Revision",
			"record quarantined: competing revisions cannot be reconciled under the deterministic rule and are excluded from active resolution (SYNC-06, SYNC-07)")
	}
}

func (s *Store) writeConflict(r Record) error {
	b, err := json.Marshal(r)
	if err != nil {
		return store.ET1("registry-conflict", "F18-4-REGISTRY-SCHEMA", "Record", "conflicting record is not serialisable: "+err.Error())
	}
	if err := os.WriteFile(filepath.Join(s.conflictsPath(), r.ID+".json"), b, filePerm); err != nil {
		return store.ET1("registry-conflict", "F18-4-REGISTRY-ROOT", "Root", "conflicting record is not persistable: "+err.Error())
	}
	return nil
}
