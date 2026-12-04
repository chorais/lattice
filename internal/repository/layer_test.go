// ECOS-F:11:3 repository-capability realisation tests (RCHECK-1..RCHECK-10):
// golden and dark behaviour of the additive repository layer measured across
// all three certified providers. Every refusal is asserted with its typed
// F11-* violation rule (RM-9) and, for dark scenarios, with estate
// atomicity (INV-11-5): a refused admission leaves the estate
// byte-identical. Cross-provider determinism and equivalence follow
// INV-11-7 and INV-11-9. The R-1 PostgreSQL-availability precondition
// applies to the third provider leg.
//
// Realised under AUTHORITY-ECOS-F-11-3-COMMISSION-01. Completion of these
// tests discharges realisation-grade behaviour only; M-11 remains
// UNACHIEVED pending verification, certification and independent validation
// (Implemented ≠ Validated).
package repository

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/store/postgres"
	"github.com/chorais/lattice/internal/store/sqlite"

	"context"
	"database/sql"

	"gopkg.in/yaml.v3"
)

const registerRevision = 18

// opener is one certified provider leg of the test matrix.
type opener struct {
	name string
	open func(t *testing.T) store.Store
}

// pgServerReachable reports whether the R-1 PostgreSQL-availability
// precondition holds at the maintenance DSN.
func pgServerReachable(base string) bool {
	db, err := sql.Open("pgx", base)
	if err != nil {
		return false
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return db.PingContext(ctx) == nil
}

// allProviders returns the provider matrix. The PostgreSQL leg is included
// when the R-1 precondition holds; otherwise its absence is recorded as an
// explicit skip posture in the run log.
func allProviders(t *testing.T) []opener {
	t.Helper()
	provs := []opener{
		{"filesystem", func(t *testing.T) store.Store {
			s, err := fs.Open(t.TempDir())
			if err != nil {
				t.Fatalf("filesystem provider open: %v", err)
			}
			return s
		}},
		{"sqlite", func(t *testing.T) store.Store {
			s, err := sqlite.Open(t.TempDir())
			if err != nil {
				t.Fatalf("sqlite provider open: %v", err)
			}
			return s
		}},
	}
	base := postgres.BaseDSN()
	if !pgServerReachable(base) {
		t.Logf("provider postgres omitted: local PostgreSQL not reachable at maintenance DSN %s (R-1 skip posture)", base)
		return provs
	}
	provs = append(provs, opener{"postgres", func(t *testing.T) store.Store {
		p, name, err := postgres.ProvisionEphemeral(base)
		if err != nil {
			t.Fatalf("postgres ephemeral provision: %v", err)
		}
		t.Cleanup(func() {
			p.Close()
			postgres.DropDatabase(base, name)
		})
		return p
	}})
	return provs
}

// --- document construction -------------------------------------------------

func refsToAny(refs []store.RecordRef) []any {
	out := make([]any, 0, len(refs))
	for _, ref := range refs {
		out = append(out, map[string]any{"target_class": ref.Class, "identifier": ref.ID})
	}
	return out
}

// assertDoc builds a minimal contract-valid FA-ASSERTION document (register
// revision 17). An empty supersedes list realises the unbound base posture.
func assertDoc(id, statement string, revision int, supersedes []store.RecordRef, metadata map[string]any) []byte {
	obj := map[string]any{
		"Id":                              id,
		"Statement":                       statement,
		"Fact Status":                     "Evidenced",
		"Canonical Confidence":            "0.86",
		"Perspective Confidence Profiles": map[string]any{},
		"Evidence":                        refsToAny([]store.RecordRef{{Class: "FA-ASSERTION", ID: id + "-ev"}}),
		"Provenance":                      "Declared",
		"Authority":                       map[string]any{"regime": "organisational", "authority_ref": "ECOS-F"},
		"Behaviour":                       map[string]any{"profile": "default"},
		"Perspective Interpretations":     []any{},
		"Derived From":                    []any{},
		"Supersedes":                      refsToAny(supersedes),
		"Contradictions":                  []any{},
		"Metadata":                        metadata,
		"Visibility Classification":       "Standard",
	}
	if metadata == nil {
		obj["Metadata"] = map[string]any{}
	}
	doc := map[string]any{"revision": revision, "type": "FA-ASSERTION", "object": obj}
	raw, err := yaml.Marshal(doc)
	if err != nil {
		panic("assertDoc marshal: " + err.Error())
	}
	return raw
}

// retirementMeta builds the typed retirement marker metadata (DEL-1).
func retirementMeta(targetClass, targetID string) map[string]any {
	return map[string]any{
		"repository-retirement": map[string]any{"target_class": targetClass, "target_id": targetID},
	}
}

// generatedFixture reads a generated corpus document (e.g. the FA-LENS
// positive fixture) for cross-class scenarios.
func generatedFixture(t *testing.T, name string) []byte {
	t.Helper()
	_, thisFile, _, _ := runtime.Caller(0)
	root := filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
	raw, err := os.ReadFile(filepath.Join(root, "tests", "fixtures", "generated", name))
	if err != nil {
		t.Fatalf("read generated fixture %s: %v", name, err)
	}
	return raw
}

// --- assertion helpers ------------------------------------------------------

func mustLayer(t *testing.T, st store.Store, opts ...Option) *Layer {
	t.Helper()
	l, err := New(st, registerRevision, opts...)
	if err != nil {
		t.Fatalf("layer construction: %v", err)
	}
	return l
}

func expectET1(t *testing.T, err error, rule string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected ET-1 refusal with rule %s, got success", rule)
	}
	if !store.IsET1(err) {
		t.Fatalf("expected ET-1 refusal with rule %s, got: %v", rule, err)
	}
	if got := store.ViolationRule(err); got != rule {
		t.Fatalf("expected rule %s, got %q: %v", rule, got, err)
	}
}

func expectET2(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected ET-2 degradation, got success")
	}
	if !store.IsET2(err) {
		t.Fatalf("expected ET-2 degradation, got: %v", err)
	}
}

func mustRef(t *testing.T, ref store.RecordRef, err error) store.RecordRef {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected admission failure: %v", err)
	}
	return ref
}

// attempt adapts a two-value admission call into a single error value for
// refusal assertions.
func attempt(ref store.RecordRef, err error) error { return err }

func mustUpdate(t *testing.T, l *Layer, doc []byte) store.RecordRef {
	t.Helper()
	ref, err := l.Update(doc)
	if err != nil {
		t.Fatalf("update refused: %v", err)
	}
	return ref
}

func mustRetire(t *testing.T, l *Layer, doc []byte) store.RecordRef {
	t.Helper()
	ref, err := l.Retire(doc)
	if err != nil {
		t.Fatalf("retire refused: %v", err)
	}
	return ref
}

func estateDigest(t *testing.T, l *Layer) string {
	t.Helper()
	refs, err := l.EnumerateAll()
	if err != nil {
		t.Fatalf("estate digest enumeration: %v", err)
	}
	return DigestRecordRefs(refs)
}

// expectAtomicRefusal asserts that a refused operation left the estate
// byte-identical (INV-11-5, VO-11-6).
func expectAtomicRefusal(t *testing.T, l *Layer, before string, err error, rule string) {
	t.Helper()
	expectET1(t, err, rule)
	if after := estateDigest(t, l); after != before {
		t.Fatalf("INV-11-5 breach: refused admission (%s) mutated the estate: %s -> %s", rule, before, after)
	}
}

// seedPersist admits documents through the layer, failing the test on any
// refusal.
func seedPersist(t *testing.T, l *Layer, docs ...[]byte) {
	t.Helper()
	for i, doc := range docs {
		if _, err := l.Persist(doc); err != nil {
			t.Fatalf("seed %d refused: %v", i, err)
		}
	}
}

// --- capability declaration (RCHECK-6/RCHECK-7 posture) ---------------------

func TestLayerCapabilityDeclaration(t *testing.T) {
	for _, prov := range allProviders(t) {
		t.Run(prov.name, func(t *testing.T) {
			l := mustLayer(t, prov.open(t))
			caps := l.Capabilities()
			if !caps.SupportsGeneralEnumeration {
				t.Fatal("layer must declare general enumeration (GE-11)")
			}
			if !caps.SupportsRepositoryIndex {
				t.Fatal("layer must declare repository index (IDX-9)")
			}
			if caps.SupportsRegistryMode {
				t.Fatal("registry mode must be declared false without the option (RM-4)")
			}
			p := l.Posture()
			if p.RegisterRevision != registerRevision || p.RegistryMode {
				t.Fatalf("posture disclosure mismatch: %+v (RM-11)", p)
			}
			if l.Store() == nil {
				t.Fatal("primary store path must remain reachable (GE-10)")
			}
		})
	}
}

func TestLayerRegistryModeDeclaration(t *testing.T) {
	for _, prov := range allProviders(t) {
		t.Run(prov.name, func(t *testing.T) {
			l := mustLayer(t, prov.open(t), WithRegistryMode())
			if !l.Capabilities().SupportsRegistryMode {
				t.Fatal("registry mode must be declared with the option")
			}
			if !l.Posture().RegistryMode {
				t.Fatal("posture must disclose registry mode (RM-11)")
			}
		})
	}
}

func TestNewRefusesInventedRegisterRevision(t *testing.T) {
	for _, prov := range allProviders(t) {
		t.Run(prov.name, func(t *testing.T) {
			st := prov.open(t)
			if _, err := New(st, 0); !store.IsET1(err) || store.ViolationRule(err) != RuleRegistryRevision {
				t.Fatalf("zero register revision must be refused (RM-3): %v", err)
			}
			if _, err := New(st, -1); !store.IsET1(err) || store.ViolationRule(err) != RuleRegistryRevision {
				t.Fatalf("negative register revision must be refused (RM-3): %v", err)
			}
			if _, err := New(nil, registerRevision); !store.IsET1(err) {
				t.Fatalf("nil store must be refused: %v", err)
			}
		})
	}
}

// --- update capability (UPS, RCHECK-1) ---------------------------------------

func TestUpdateSupersessionChain(t *testing.T) {
	for _, prov := range allProviders(t) {
		t.Run(prov.name, func(t *testing.T) {
			l := mustLayer(t, prov.open(t))
			base := assertDoc("asrt-rep-base-001", "Repository capability realisation: base record of the supersession chain.", registerRevision, nil, nil)
			s1 := assertDoc("asrt-rep-succ-001", "Repository capability realisation: first successor.", registerRevision, []store.RecordRef{{Class: "FA-ASSERTION", ID: "asrt-rep-base-001"}}, nil)
			s2 := assertDoc("asrt-rep-succ-002", "Repository capability realisation: second successor.", registerRevision, []store.RecordRef{{Class: "FA-ASSERTION", ID: "asrt-rep-succ-001"}}, nil)

			seedPersist(t, l, base)
			mustUpdate(t, l, s1)
			mustUpdate(t, l, s2)

			// UPS-2: history retention — the whole chain enumerates.
			refs, err := l.EnumerateAll()
			if err != nil {
				t.Fatalf("enumerate: %v", err)
			}
			if len(refs) != 3 {
				t.Fatalf("expected 3 chain records (history retained, UPS-2), got %d: %v", len(refs), refs)
			}

			// UPS-7: the current record is the tip.
			current, err := l.CurrentRecords("FA-ASSERTION")
			if err != nil {
				t.Fatalf("current records: %v", err)
			}
			if len(current) != 1 || current[0] != (store.RecordRef{Class: "FA-ASSERTION", ID: "asrt-rep-succ-002"}) {
				t.Fatalf("current view mismatch (UPS-7): %v", current)
			}

			tip, state, err := l.CurrentOf(store.RecordRef{Class: "FA-ASSERTION", ID: "asrt-rep-base-001"})
			if err != nil || state != ChainActive || tip != current[0] {
				t.Fatalf("CurrentOf base mismatch: %v %s %v", tip, state, err)
			}
			tip, state, err = l.CurrentOf(store.RecordRef{Class: "FA-ASSERTION", ID: "asrt-rep-succ-001"})
			if err != nil || state != ChainActive || tip != current[0] {
				t.Fatalf("CurrentOf mid-chain mismatch: %v %s %v", tip, state, err)
			}

			// UPS-8/INV-11-2: chains advance at the tip — a mid-chain record
			// cannot gain a second successor.
			competing := assertDoc("asrt-rep-succ-003", "Competing successor of the chain root.", registerRevision, []store.RecordRef{{Class: "FA-ASSERTION", ID: "asrt-rep-base-001"}}, nil)
			before := estateDigest(t, l)
			expectAtomicRefusal(t, l, before, attempt(l.Update(competing)), RuleUpdateCompeting)
		})
	}
}

func TestUpdateRefusals(t *testing.T) {
	for _, prov := range allProviders(t) {
		t.Run(prov.name, func(t *testing.T) {
			l := mustLayer(t, prov.open(t))
			base := assertDoc("asrt-rep-base-001", "Repository capability realisation: base record.", registerRevision, nil, nil)
			seedPersist(t, l, base)

			// UPS-9: an unbound record cannot supersede (empty binding set).
			unbound := assertDoc("asrt-rep-unbound-001", "Successor without a binding.", registerRevision, nil, nil)
			before := estateDigest(t, l)
			expectAtomicRefusal(t, l, before, attempt(l.Update(unbound)), RuleUpdateBinding)

			// UPS-9 dark (corpus cross-class form): a class without the
			// declared binding field cannot bind either.
			lens := generatedFixture(t, "fa-lens-positive-full.yaml")
			env, err := store.ParseEnvelope(lens)
			if err != nil {
				t.Fatalf("lens fixture envelope: %v", err)
			}
			if env.Type != "FA-LENS" {
				t.Fatalf("unexpected lens fixture class: %s", env.Type)
			}
			expectAtomicRefusal(t, l, before, attempt(l.Update(lens)), RuleUpdateBinding)

			// UPS-3: predecessor absent is ET-2 degradation.
			orphan := assertDoc("asrt-rep-orphan-001", "Successor of an absent predecessor.", registerRevision, []store.RecordRef{{Class: "FA-ASSERTION", ID: "asrt-rep-absent-001"}}, nil)
			if _, err := l.Update(orphan); !store.IsET2(err) {
				t.Fatalf("absent predecessor must degrade ET-2 (UPS-3): %v", err)
			}
			if after := estateDigest(t, l); after != before {
				t.Fatalf("INV-11-5 breach: ET-2 refusal mutated the estate")
			}

			// DEL-7: a successor must not be a retirement record.
			carrier := assertDoc("asrt-rep-carrier-001", "Successor carrying a retirement marker.", registerRevision, []store.RecordRef{{Class: "FA-ASSERTION", ID: "asrt-rep-base-001"}}, retirementMeta("FA-ASSERTION", "asrt-rep-base-001"))
			expectAtomicRefusal(t, l, before, attempt(l.Update(carrier)), RuleRetireCarrier)
		})
	}
}

// TestUpdateTerminalRefusal verifies DEL-3/INV-11-3: a retired chain cannot
// be superseded.
func TestUpdateTerminalRefusal(t *testing.T) {
	for _, prov := range allProviders(t) {
		t.Run(prov.name, func(t *testing.T) {
			l := mustLayer(t, prov.open(t))
			base := assertDoc("asrt-rep-base-001", "Repository capability realisation: base record.", registerRevision, nil, nil)
			tomb := assertDoc("asrt-rep-tomb-001", "Retirement record for the base chain.", registerRevision, nil, retirementMeta("FA-ASSERTION", "asrt-rep-base-001"))
			seedPersist(t, l, base)
			mustRetire(t, l, tomb)

			succ := assertDoc("asrt-rep-succ-001", "Successor of a retired chain.", registerRevision, []store.RecordRef{{Class: "FA-ASSERTION", ID: "asrt-rep-base-001"}}, nil)
			before := estateDigest(t, l)
			expectAtomicRefusal(t, l, before, attempt(l.Update(succ)), RuleRetireTerminal)
		})
	}
}

// --- retirement capability (DEL, RCHECK-2) -----------------------------------

func TestRetireTombstoneModel(t *testing.T) {
	for _, prov := range allProviders(t) {
		t.Run(prov.name, func(t *testing.T) {
			l := mustLayer(t, prov.open(t))
			base := assertDoc("asrt-rep-base-001", "Repository capability realisation: base record.", registerRevision, nil, nil)
			s1 := assertDoc("asrt-rep-succ-001", "First successor.", registerRevision, []store.RecordRef{{Class: "FA-ASSERTION", ID: "asrt-rep-base-001"}}, nil)
			s2 := assertDoc("asrt-rep-succ-002", "Second successor.", registerRevision, []store.RecordRef{{Class: "FA-ASSERTION", ID: "asrt-rep-succ-001"}}, nil)
			independent := assertDoc("asrt-rep-base-002", "Independent second base record.", registerRevision, nil, nil)
			seedPersist(t, l, base, s1, s2, independent)

			// DEL-4: a tombstone naming any chain member retires the whole
			// chain identity.
			tomb := assertDoc("asrt-rep-tomb-001", "Retirement record naming a mid-chain member.", registerRevision, nil, retirementMeta("FA-ASSERTION", "asrt-rep-succ-001"))
			mustRetire(t, l, tomb)

			targets, err := l.RetiredTargets()
			if err != nil {
				t.Fatalf("retired targets: %v", err)
			}
			if len(targets) != 1 || targets[0] != (store.RecordRef{Class: "FA-ASSERTION", ID: "asrt-rep-succ-001"}) {
				t.Fatalf("retired targets mismatch (DEL-10): %v", targets)
			}

			// The whole chain is retired: no chain member is current.
			current, err := l.CurrentRecords("FA-ASSERTION")
			if err != nil {
				t.Fatalf("current records: %v", err)
			}
			if len(current) != 1 || current[0] != (store.RecordRef{Class: "FA-ASSERTION", ID: "asrt-rep-base-002"}) {
				t.Fatalf("current view after retirement mismatch: %v", current)
			}
			for _, ref := range []string{"asrt-rep-base-001", "asrt-rep-succ-001", "asrt-rep-succ-002"} {
				_, state, err := l.CurrentOf(store.RecordRef{Class: "FA-ASSERTION", ID: ref})
				if err != nil || state != ChainRetired {
					t.Fatalf("chain member %s must be retired (DEL-4): %s %v", ref, state, err)
				}
			}

			// DEL-5/DEL-10: the tombstone is an admitted, detectable record.
			listing, err := l.EnumerateAllState()
			if err != nil {
				t.Fatalf("state listing: %v", err)
			}
			sawTombstone := false
			for _, rs := range listing.Refs {
				if rs.Ref.ID == "asrt-rep-tomb-001" {
					if rs.TombstoneFor != (store.RecordRef{Class: "FA-ASSERTION", ID: "asrt-rep-succ-001"}) {
						t.Fatalf("tombstone disclosure mismatch: %+v", rs)
					}
					sawTombstone = true
				}
				if rs.Ref.ID == "asrt-rep-base-002" && rs.Retired {
					t.Fatalf("independent record must remain active: %+v", rs)
				}
			}
			if !sawTombstone {
				t.Fatal("tombstone record missing from state listing (DEL-10)")
			}

			// DEL-2/INV-11-3: retirement is terminal — a second tombstone
			// binding the same identity is idempotent-absent ET-2.
			second := assertDoc("asrt-rep-tomb-002", "Second retirement record for a retired chain.", registerRevision, nil, retirementMeta("FA-ASSERTION", "asrt-rep-base-001"))
			before := estateDigest(t, l)
			if _, err := l.Retire(second); !store.IsET2(err) {
				t.Fatalf("second retirement must degrade ET-2 (DEL-2, INV-11-3): %v", err)
			}
			if after := estateDigest(t, l); after != before {
				t.Fatalf("INV-11-5 breach: terminal retirement refusal mutated the estate")
			}
		})
	}
}

func TestRetireRefusals(t *testing.T) {
	for _, prov := range allProviders(t) {
		t.Run(prov.name, func(t *testing.T) {
			l := mustLayer(t, prov.open(t))
			base := assertDoc("asrt-rep-base-001", "Repository capability realisation: base record.", registerRevision, nil, nil)
			seedPersist(t, l, base)
			before := estateDigest(t, l)

			// DEL-1: no marker.
			unmarked := assertDoc("asrt-rep-tomb-001", "Retirement record without a marker.", registerRevision, nil, nil)
			expectAtomicRefusal(t, l, before, attempt(l.Retire(unmarked)), RuleRetireBinding)

			// DEL-1: malformed marker (missing target identifier).
			malformed := assertDoc("asrt-rep-tomb-002", "Retirement record with a malformed marker.", registerRevision, nil,
				map[string]any{"repository-retirement": map[string]any{"target_class": "FA-ASSERTION"}})
			expectAtomicRefusal(t, l, before, attempt(l.Retire(malformed)), RuleRetireBinding)

			// DEL-2: target absent is ET-2.
			dangling := assertDoc("asrt-rep-tomb-003", "Retirement record naming an absent target.", registerRevision, nil, retirementMeta("FA-ASSERTION", "asrt-rep-absent-001"))
			if _, err := l.Retire(dangling); !store.IsET2(err) {
				t.Fatalf("absent retirement target must degrade ET-2 (DEL-2): %v", err)
			}
			if after := estateDigest(t, l); after != before {
				t.Fatalf("INV-11-5 breach: ET-2 refusal mutated the estate")
			}

			// Retirement must not supersede: a tombstone carrying the
			// binding field is refused.
			superseding := assertDoc("asrt-rep-tomb-004", "Retirement record attempting supersession.", registerRevision, []store.RecordRef{{Class: "FA-ASSERTION", ID: "asrt-rep-base-001"}}, retirementMeta("FA-ASSERTION", "asrt-rep-base-001"))
			expectAtomicRefusal(t, l, before, attempt(l.Retire(superseding)), RuleRetireBinding)

			// OC-0/AUP-8: markers are refused at raw admission.
			expectAtomicRefusal(t, l, before, attempt(l.Persist(superseding)), RuleRetireCarrier)
		})
	}
}

// --- read-path conflict detection (INV-11-2/INV-11-3 fail closed) -----------

// TestReadPathConflictDetection admits corrupting shapes through the raw
// certified store surface (outside the layer) and proves the layer refuses
// the corrupted read instead of resolving arbitrarily.
func TestReadPathConflictDetection(t *testing.T) {
	for _, prov := range allProviders(t) {
		t.Run(prov.name, func(t *testing.T) {
			st := prov.open(t)
			l := mustLayer(t, st)
			base := assertDoc("asrt-rep-base-001", "Base record.", registerRevision, nil, nil)
			s1 := assertDoc("asrt-rep-succ-001", "First competing successor.", registerRevision, []store.RecordRef{{Class: "FA-ASSERTION", ID: "asrt-rep-base-001"}}, nil)
			s2 := assertDoc("asrt-rep-succ-002", "Second competing successor.", registerRevision, []store.RecordRef{{Class: "FA-ASSERTION", ID: "asrt-rep-base-001"}}, nil)
			for _, doc := range [][]byte{base, s1, s2} {
				if _, err := st.Persist(doc); err != nil {
					t.Fatalf("raw seed: %v", err)
				}
			}
			_, err := l.CurrentRecords("FA-ASSERTION")
			expectET1(t, err, RuleUpdateConflict)
			_, _, err = l.CurrentOf(store.RecordRef{Class: "FA-ASSERTION", ID: "asrt-rep-base-001"})
			expectET1(t, err, RuleUpdateConflict)

			// INV-11-3: two retirement records binding one identity.
			st2 := prov.open(t)
			l2 := mustLayer(t, st2)
			b := assertDoc("asrt-rep-base-001", "Base record.", registerRevision, nil, nil)
			t1 := assertDoc("asrt-rep-tomb-001", "First retirement record.", registerRevision, nil, retirementMeta("FA-ASSERTION", "asrt-rep-base-001"))
			t2 := assertDoc("asrt-rep-tomb-002", "Second retirement record.", registerRevision, nil, retirementMeta("FA-ASSERTION", "asrt-rep-base-001"))
			for _, doc := range [][]byte{b, t1, t2} {
				if _, err := st2.Persist(doc); err != nil {
					t.Fatalf("raw seed: %v", err)
				}
			}
			_, err = l2.CurrentRecords("FA-ASSERTION")
			expectET1(t, err, RuleRetireConflict)
		})
	}
}

// --- registry mode (RM, RCHECK-6) --------------------------------------------

func TestRegistryModeGates(t *testing.T) {
	for _, prov := range allProviders(t) {
		t.Run(prov.name, func(t *testing.T) {
			st := prov.open(t)

			// RM-4: raw admission performs no register gating — a stale-
			// revision document is admitted outside Registry Mode.
			raw := mustLayer(t, st)
			stale := assertDoc("asrt-rep-stale-001", "Stale-revision document.", 13, nil, nil)
			{
				r, e := raw.Persist(stale)
				mustRef(t, r, e)
			}

			// RM-1: in Registry Mode the stale revision is refused before
			// any admission effect (INV-11-5).
			gated := mustLayer(t, prov.open(t), WithRegistryMode())
			before := estateDigest(t, gated)
			expectAtomicRefusal(t, gated, before, attempt(gated.Persist(stale)), RuleRegistryRevision)

			// RM-2: an undeclared class is refused with its own typed rule,
			// independent of the E-* contract namespace (RM-9).
			unknownClass := []byte("revision: 17\ntype: FA-NOT-DECLARED\nobject:\n  Id: asrt-rep-unknown-001\n")
			expectAtomicRefusal(t, gated, before, attempt(gated.Persist(unknownClass)), RuleRegistryClass)

			// RM-1/RM-2 conformance admits.
			current := assertDoc("asrt-rep-current-001", "Conforming document.", registerRevision, nil, nil)
			{
				r, e := gated.Persist(current)
				mustRef(t, r, e)
			}
		})
	}
}

// --- general enumeration (GE, RCHECK-3) ---------------------------------------

func TestGeneralEnumeration(t *testing.T) {
	for _, prov := range allProviders(t) {
		t.Run(prov.name, func(t *testing.T) {
			l := mustLayer(t, prov.open(t))

			// GE-7: an empty repository is a legitimate empty listing.
			refs, err := l.EnumerateAll()
			if err != nil || len(refs) != 0 {
				t.Fatalf("empty repository must enumerate empty (GE-7): %v %v", refs, err)
			}

			// GE-1/GE-2: class-agnostic canonical-order composition.
			a1 := assertDoc("asrt-rep-base-002", "Second class population member.", registerRevision, nil, nil)
			a0 := assertDoc("asrt-rep-base-001", "First class population member.", registerRevision, nil, nil)
			seedPersist(t, l, a1, a0)
			lens := generatedFixture(t, "fa-lens-positive-full.yaml")
			{
				r, e := l.Persist(lens)
				mustRef(t, r, e)
			}

			refs, err = l.EnumerateAll()
			if err != nil {
				t.Fatalf("enumerate all: %v", err)
			}
			if len(refs) != 3 {
				t.Fatalf("expected 3 refs across classes, got %d: %v", len(refs), refs)
			}
			for i := 1; i < len(refs); i++ {
				if !store.LessRecordRef(refs[i-1], refs[i]) {
					t.Fatalf("canonical order breach (GE-2): %v", refs)
				}
			}

			// GE-10: the per-class primary path remains available.
			classRefs, err := l.EnumerateClass("FA-ASSERTION")
			if err != nil || len(classRefs) != 2 {
				t.Fatalf("per-class passthrough mismatch: %v %v", classRefs, err)
			}
			if _, err := l.EnumerateClass(""); !store.IsET1(err) {
				t.Fatalf("empty class argument must be refused: %v", err)
			}

			// RM-11: listings disclose register posture.
			listing, err := l.EnumerateAllState()
			if err != nil {
				t.Fatalf("state listing: %v", err)
			}
			if listing.Posture.RegisterRevision != registerRevision || listing.Posture.RegistryMode {
				t.Fatalf("listing posture mismatch (RM-11): %+v", listing.Posture)
			}
			if len(listing.Refs) != 3 {
				t.Fatalf("state listing population mismatch: %d", len(listing.Refs))
			}
		})
	}
}

// --- repository index (IDX, RCHECK-4) -----------------------------------------

func TestRepositoryIndex(t *testing.T) {
	for _, prov := range allProviders(t) {
		t.Run(prov.name, func(t *testing.T) {
			l := mustLayer(t, prov.open(t))
			base := assertDoc("asrt-rep-base-001", "Base record.", registerRevision, nil, nil)
			s1 := assertDoc("asrt-rep-succ-001", "First successor.", registerRevision, []store.RecordRef{{Class: "FA-ASSERTION", ID: "asrt-rep-base-001"}}, nil)
			seedPersist(t, l, base, s1)
			tomb := assertDoc("asrt-rep-tomb-001", "Retirement record.", registerRevision, nil, retirementMeta("FA-ASSERTION", "asrt-rep-base-001"))
			mustRetire(t, l, tomb)

			idx, err := l.BuildIndex()
			if err != nil {
				t.Fatalf("build index: %v", err)
			}
			if len(idx.Refs) != 3 {
				t.Fatalf("index population mismatch: %d", len(idx.Refs))
			}
			if successor, ok := idx.SuccessorOf(store.RecordRef{Class: "FA-ASSERTION", ID: "asrt-rep-base-001"}); !ok || successor.ID != "asrt-rep-succ-001" {
				t.Fatalf("index successor edge mismatch: %v %v", successor, ok)
			}
			if target, ok := idx.TombstoneOf(store.RecordRef{Class: "FA-ASSERTION", ID: "asrt-rep-tomb-001"}); !ok || target.ID != "asrt-rep-base-001" {
				t.Fatalf("index tombstone edge mismatch: %v %v", target, ok)
			}

			// IDX-4: indexed consumption verifies against primary truth.
			refs, err := l.EnumerateAllIndexed(idx)
			if err != nil {
				t.Fatalf("indexed enumeration: %v", err)
			}
			primary, err := l.EnumerateAll()
			if err != nil {
				t.Fatalf("primary enumeration: %v", err)
			}
			if fmt.Sprint(refs) != fmt.Sprint(primary) {
				t.Fatalf("indexed consumption diverges from primary: %v vs %v", refs, primary)
			}

			// IDX-2 fail-closed divergence: a stale index is refused.
			newDoc := assertDoc("asrt-rep-base-002", "Post-index record.", registerRevision, nil, nil)
			{
				r, e := l.Persist(newDoc)
				mustRef(t, r, e)
			}
			before := estateDigest(t, l)
			_, err = l.EnumerateAllIndexed(idx)
			expectET1(t, err, RuleIndexDivergence)
			if after := estateDigest(t, l); after != before {
				t.Fatal("divergence refusal mutated the estate")
			}

			// IDX-7: rebuild is the recovery posture.
			rebuilt, err := l.RebuildIndex()
			if err != nil {
				t.Fatalf("rebuild index: %v", err)
			}
			if _, err := l.EnumerateAllIndexed(rebuilt); err != nil {
				t.Fatalf("rebuilt index consumption: %v", err)
			}

			// IDX-5: build and rebuild agree byte-for-byte.
			first, err := l.BuildIndex()
			if err != nil {
				t.Fatalf("rebuild-index build: %v", err)
			}
			if first.Digest != rebuilt.Digest || fmt.Sprint(first.Refs) != fmt.Sprint(rebuilt.Refs) {
				t.Fatal("IDX-5 breach: build and rebuild disagree")
			}

			if _, err := l.EnumerateAllIndexed(nil); !store.IsET1(err) || store.ViolationRule(err) != RuleIndexDivergence {
				t.Fatalf("nil index must be refused: %v", err)
			}
		})
	}
}

// --- pagination (PAG, RCHECK-5) ------------------------------------------------

func TestPagination(t *testing.T) {
	for _, prov := range allProviders(t) {
		t.Run(prov.name, func(t *testing.T) {
			l := mustLayer(t, prov.open(t))
			var seeds [][]byte
			for i := 1; i <= 5; i++ {
				seeds = append(seeds, assertDoc(fmt.Sprintf("asrt-rep-page-%03d", i), fmt.Sprintf("Pagination population member %d.", i), registerRevision, nil, nil))
			}
			seedPersist(t, l, seeds...)

			scope := ScopeAll()

			// Deterministic walk (PAG-1/PAG-2/PAG-4).
			var walked []store.RecordRef
			cursor := ""
			pages := 0
			for {
				page, err := l.Page(scope, cursor, 2)
				if err != nil {
					t.Fatalf("page %d: %v", pages, err)
				}
				pages++
				walked = append(walked, page.Refs...)
				if page.Exhausted {
					if page.NextCursor != "" {
						t.Fatalf("exhausted page must carry no cursor (PAG-5): %s", page.NextCursor)
					}
					break
				}
				if page.NextCursor == "" {
					t.Fatal("non-exhausted page must carry a cursor")
				}
				cursor = page.NextCursor
				if pages > 10 {
					t.Fatal("pagination walk did not terminate")
				}
			}
			if pages != 3 {
				t.Fatalf("expected 3 pages over 5 records at size 2, got %d", pages)
			}
			primary, err := l.EnumerateAll()
			if err != nil {
				t.Fatalf("primary enumeration: %v", err)
			}
			if fmt.Sprint(walked) != fmt.Sprint(primary) {
				t.Fatalf("pagination walk mismatch (PAG-1): %v vs %v", walked, primary)
			}

			// Determinism: identical arguments yield identical pages
			// (INV-11-9).
			p1, err := l.Page(scope, "", 2)
			if err != nil {
				t.Fatalf("repeat page: %v", err)
			}
			p2, err := l.Page(scope, "", 2)
			if err != nil {
				t.Fatalf("repeat page: %v", err)
			}
			if fmt.Sprint(p1) != fmt.Sprint(p2) {
				t.Fatal("pagination determinism breach (INV-11-9)")
			}

			// PAG-8: class scoping.
			classScope, err := ScopeClass("FA-ASSERTION")
			if err != nil {
				t.Fatalf("class scope: %v", err)
			}
			classPage, err := l.Page(classScope, "", 256)
			if err != nil {
				t.Fatalf("class page: %v", err)
			}
			if len(classPage.Refs) != 5 {
				t.Fatalf("class scope population mismatch: %d", len(classPage.Refs))
			}

			// PAG-7: page-size discipline.
			_, err = l.Page(scope, "", 0)
			expectET1(t, err, RulePageSize)
			_, err = l.Page(scope, "", DefaultMaxPageSize+1)
			expectET1(t, err, RulePageSize)

			// PAG-5: malformed and unsafe cursors.
			_, err = l.Page(scope, "not-a-token", 2)
			expectET1(t, err, RulePageCursor)

			// PAG-5: cross-scope cursor is refused, never reinterpreted.
			crossScope, err := ScopeClass("FA-LENS")
			if err != nil {
				t.Fatalf("cross scope: %v", err)
			}
			_, err = l.Page(crossScope, p1.NextCursor, 2)
			expectET1(t, err, RulePageCursor)

			// WithMaxPageSize overrides the bound.
			tight := mustLayer(t, prov.open(t), WithMaxPageSize(3))
			seedPersist(t, tight, seeds...)
			if _, err := tight.Page(scope, "", 4); !store.IsET1(err) || store.ViolationRule(err) != RulePageSize {
				t.Fatalf("overridden bound must be enforced (PAG-7): %v", err)
			}
			if page, err := tight.Page(scope, "", 3); err != nil || len(page.Refs) != 3 {
				t.Fatalf("page at overridden bound: %v %v", page, err)
			}
		})
	}
}

// TestPaginationScopeRefusals covers refused scope shapes (PAG-8).
func TestPaginationScopeRefusals(t *testing.T) {
	_ = mustLayer(t, allProviders(t)[0].open(t))
	if _, err := ScopeClass(""); !store.IsET1(err) || store.ViolationRule(err) != RulePageScope {
		t.Fatalf("empty scope class must be refused (PAG-8): %v", err)
	}
	if _, err := ScopeClass("../escape"); !store.IsET1(err) || store.ViolationRule(err) != RulePageScope {
		t.Fatalf("unsafe scope class must be refused (PAG-8): %v", err)
	}
}

// --- cross-provider equivalence (INV-11-7, RCHECK-8) ---------------------------

// TestCrossProviderEstateEquivalence runs one full scenario battery per
// provider and proves byte-for-byte estate equivalence of the final
// populations (INV-11-7): the digest is the shared equivalence currency.
func TestCrossProviderEstateEquivalence(t *testing.T) {
	digests := make(map[string]string)
	for _, prov := range allProviders(t) {
		t.Run(prov.name, func(t *testing.T) {
			l := mustLayer(t, prov.open(t), WithRegistryMode())
			base := assertDoc("asrt-rep-base-001", "Equivalence base.", registerRevision, nil, nil)
			s1 := assertDoc("asrt-rep-succ-001", "Equivalence successor.", registerRevision, []store.RecordRef{{Class: "FA-ASSERTION", ID: "asrt-rep-base-001"}}, nil)
			independent := assertDoc("asrt-rep-base-002", "Equivalence independent record.", registerRevision, nil, nil)
			tomb := assertDoc("asrt-rep-tomb-001", "Equivalence retirement record.", registerRevision, nil, retirementMeta("FA-ASSERTION", "asrt-rep-base-002"))
			seedPersist(t, l, base, independent)
			mustUpdate(t, l, s1)
			mustRetire(t, l, tomb)

			idx, err := l.BuildIndex()
			if err != nil {
				t.Fatalf("index: %v", err)
			}
			if _, err := l.EnumerateAllIndexed(idx); err != nil {
				t.Fatalf("indexed consumption: %v", err)
			}
			listing, err := l.EnumerateAllState()
			if err != nil {
				t.Fatalf("state listing: %v", err)
			}
			if listing.Posture.RegisterRevision != registerRevision || !listing.Posture.RegistryMode {
				t.Fatalf("registry posture mismatch: %+v", listing.Posture)
			}
			digests[prov.name] = estateDigest(t, l)
		})
	}
	if len(digests) < 2 {
		t.Skip("fewer than two provider legs executed; equivalence not demonstrated in this run")
	}
	var first string
	var firstName string
	for name, digest := range digests {
		if first == "" {
			first, firstName = digest, name
			continue
		}
		if digest != first {
			t.Fatalf("INV-11-7 breach: provider %s estate digest diverges from %s", name, firstName)
		}
	}
}
