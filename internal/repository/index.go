package repository

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/chorais/lattice/internal/store"
)

// Repository Index (IDX): a derived, non-authoritative, rebuildable
// artefact owned by the layer (IDX-1..IDX-3). The index never becomes a
// source of record truth: store truth precedes the index (IDX-6), and every
// indexed consumption re-verifies the index digest against primary
// repository truth before use (IDX-7), degrading fail closed on divergence
// (IDX-2: F11-IDX-DIVERGENCE). Rebuild is the recovery posture (IDX-7).
//
// Honest scope note: the index's value is the derived structure it carries
// (supersession edges and retirement bindings), not listing speed — the
// canonical listing is recomputed from primary truth on every consumption.
// No index structure is created or consulted inside the certified store
// surface (F:6 doctrine preserved).

// Index is a derived, verifiable snapshot of the repository structure.
type Index struct {
	// Refs is the indexed population in canonical order.
	Refs []store.RecordRef
	// Digest is the canonical population digest (SHA-256 over the
	// "class/id\n" lines of the sorted references).
	Digest string
	// successorOf maps each record to the successor that supersedes it.
	successorOf map[store.RecordRef]store.RecordRef
	// tombstones maps each retirement record to the target it retires.
	tombstones map[store.RecordRef]store.RecordRef
}

// BuildIndex builds the derived index from primary repository truth.
func (l *Layer) BuildIndex() (*Index, error) {
	return l.buildIndex()
}

// RebuildIndex rebuilds the derived index from primary repository truth —
// the recovery posture after divergence (IDX-7).
func (l *Layer) RebuildIndex() (*Index, error) {
	return l.buildIndex()
}

func (l *Layer) buildIndex() (*Index, error) {
	g, err := l.graph()
	if err != nil {
		return nil, err
	}
	idx := &Index{
		Refs:        append([]store.RecordRef{}, g.refs...),
		Digest:      DigestRecordRefs(g.refs),
		successorOf: make(map[store.RecordRef]store.RecordRef, len(g.predecessorOf)),
		tombstones:  make(map[store.RecordRef]store.RecordRef, len(g.tombstoneFor)),
	}
	for ref, prior := range g.predecessorOf {
		idx.successorOf[prior] = ref
	}
	for tombstone, target := range g.tombstoneFor {
		idx.tombstones[tombstone] = target
	}
	return idx, nil
}

// SuccessorOf resolves the indexed successor of ref, if any.
func (idx *Index) SuccessorOf(ref store.RecordRef) (store.RecordRef, bool) {
	successor, ok := idx.successorOf[ref]
	return successor, ok
}

// TombstoneOf resolves the target retired by a retirement record, if the
// record is a tombstone.
func (idx *Index) TombstoneOf(ref store.RecordRef) (store.RecordRef, bool) {
	target, ok := idx.tombstones[ref]
	return target, ok
}

// Tombstones returns the indexed retirement bindings (tombstone -> target).
func (idx *Index) Tombstones() map[store.RecordRef]store.RecordRef {
	out := make(map[store.RecordRef]store.RecordRef, len(idx.tombstones))
	for tombstone, target := range idx.tombstones {
		out[tombstone] = target
	}
	return out
}

// EnumerateAllIndexed consumes the canonical listing through a built index
// (IDX-4): the index digest is verified against primary repository truth
// before the listing is returned. Divergence is ET-1 fail closed
// (F11-IDX-DIVERGENCE); the caller recovers through RebuildIndex or falls
// back to EnumerateAll (IDX-2).
func (l *Layer) EnumerateAllIndexed(idx *Index) ([]store.RecordRef, error) {
	if idx == nil {
		return nil, store.ET1(opIndex, RuleIndexDivergence, "index",
			"indexed enumeration requires a built index; build one with BuildIndex")
	}
	refs, err := l.EnumerateAll()
	if err != nil {
		return nil, err
	}
	if DigestRecordRefs(refs) != idx.Digest {
		return nil, store.ET1(opIndex, RuleIndexDivergence, "",
			"index digest diverges from primary repository truth; rebuild the index or fall back to EnumerateAll (IDX-2)")
	}
	return refs, nil
}

// DigestRecordRefs computes the canonical population digest: SHA-256 over
// the "class/id\n" lines of the references in the order given. Callers
// pass canonically sorted references; the digest is the shared equivalence
// currency of index verification and cross-provider comparability.
func DigestRecordRefs(refs []store.RecordRef) string {
	var b strings.Builder
	for _, ref := range refs {
		b.WriteString(ref.Class)
		b.WriteString("/")
		b.WriteString(ref.ID)
		b.WriteString("\n")
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}
