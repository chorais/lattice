package iceberg

// iceberg_test.go — the Iceberg Preservation Stewardship realisation
// acceptance battery, IRT-1..IRT-20 (commission addendum A1; IRT-21..32 live
// in trigger_test.go). Every test is executor evidence for the Authority, not
// a self-ratification: each IRT is asserted against the realised behaviour of
// internal/iceberg over the byte-stable fixture corpora (tests/fixtures —
// never edited).
//
// Doctrine posture: fail closed everywhere, no silent loss, no silent
// downgrade, no cryptography, no network, no federation (IRT-17/IRT-18), AG-4
// preserved — no listeners, no transport, no service processes.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registry"
	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/store"
	fs "github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/understandingevent"
)

const fixturesDir = "../../tests/fixtures"

// newIceberg composes the preservation service over a fresh filesystem store
// and registry (single runtime, single node).
func newIceberg(t *testing.T) (*Service, *registry.Registry) {
	t.Helper()
	st, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	reg, err := registry.New(st)
	if err != nil {
		t.Fatalf("construct registry: %v", err)
	}
	return NewService(st, reg), reg
}

func readFixture(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(fixturesDir, path))
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	return data
}

// seedChain builds the base → successor revision chain from the byte-stable
// fixture corpus and returns the service plus both record references.
func seedChain(t *testing.T) (*Service, *registry.Registry, store.RecordRef, store.RecordRef) {
	t.Helper()
	svc, reg := newIceberg(t)
	baseRef, err := reg.Create(readFixture(t, "repository/rep-doc-asrt-rep-base-001.yaml"))
	if err != nil {
		t.Fatalf("create base: %v", err)
	}
	succRef, err := reg.Update(readFixture(t, "repository/rep-doc-asrt-rep-succ-001.yaml"))
	if err != nil {
		t.Fatalf("update successor: %v", err)
	}
	return svc, reg, baseRef, succRef
}

// seedRetiredChain additionally retires the chain via the tombstone fixture
// (DEL-3 terminality, DEL-4 tombstone binding).
func seedRetiredChain(t *testing.T) (*Service, *registry.Registry, store.RecordRef) {
	t.Helper()
	svc, reg, baseRef, _ := seedChain(t)
	if _, err := reg.Remove(readFixture(t, "repository/rep-doc-asrt-rep-tomb-001.yaml")); err != nil {
		t.Fatalf("remove (retire): %v", err)
	}
	return svc, reg, baseRef
}

// mustUnderstandingEvent assembles and completes a fully-constructed
// Understanding Event candidate (the exported-API replication of the
// understandingevent construction floor) and persists it, returning its
// record reference.
func mustUnderstandingEvent(t *testing.T, st store.Store, id string) store.RecordRef {
	t.Helper()
	e, err := understandingevent.NewEvent(id)
	if err != nil {
		t.Fatalf("new event: %v", err)
	}
	e, err = understandingevent.WithAttribution(e, understandingevent.Attribution{
		RequestedBy: "requested-by-principal",
		ExecutedBy:  "understanding-runtime",
		ReviewedBy:  "governance-review",
		ApprovedBy:  "owning-system",
	})
	if err != nil {
		t.Fatalf("attribution: %v", err)
	}
	e, err = understandingevent.WithDrivingPerspective(e, nil)
	if err != nil {
		t.Fatalf("driving perspective: %v", err)
	}
	e, err = understandingevent.WithOutputEngram(e, nil)
	if err != nil {
		t.Fatalf("output engram: %v", err)
	}
	e, err = understandingevent.WithPerspectiveContributors(e, []gen.RecordReference{
		{TargetClass: "FA-PERSPECTIVE", Identifier: "fa-perspective-000"},
	})
	if err != nil {
		t.Fatalf("perspective contributors: %v", err)
	}
	e, err = understandingevent.WithLensChain(e, []understandingevent.LensEntry{
		{Lens: "governance-lens", Version: "1.0.0", Position: 0, FlowType: "Serial"},
		{Lens: "certification-lens", Version: "2.1.0", Position: 1, CompositionMode: "compound", FlowType: "Hybrid"},
	})
	if err != nil {
		t.Fatalf("lens chain: %v", err)
	}
	e, err = understandingevent.WithReasoningGoal(e, map[string]any{"goal": "realise understanding capability", "version": "1.0.0"})
	if err != nil {
		t.Fatalf("reasoning goal: %v", err)
	}
	e, err = understandingevent.WithUnderstandingStrategy(e, map[string]any{"strategy": "specification-consumption", "version": "1.0.0"})
	if err != nil {
		t.Fatalf("understanding strategy: %v", err)
	}
	e, err = understandingevent.WithUnderstandingProvider(e, map[string]any{"provider": "test-provider", "model-version": "1.0.0"})
	if err != nil {
		t.Fatalf("understanding provider: %v", err)
	}
	e, err = understandingevent.WithInputKnowledge(e, []gen.RecordReference{
		{TargetClass: "FA-ASSERTION", Identifier: "fa-assertion-000"},
	})
	if err != nil {
		t.Fatalf("input knowledge: %v", err)
	}
	e, err = understandingevent.WithExternalContext(e, nil)
	if err != nil {
		t.Fatalf("external context: %v", err)
	}
	e, err = understandingevent.WithSignalCarriage(e, []map[string]any{{"note": "SIG carriage pass-through"}})
	if err != nil {
		t.Fatalf("signal carriage: %v", err)
	}
	e, err = understandingevent.WithInputStateReference(e, "register-baseline-14")
	if err != nil {
		t.Fatalf("input state reference: %v", err)
	}
	e, err = understandingevent.WithConflictRecord(e, nil)
	if err != nil {
		t.Fatalf("conflict record: %v", err)
	}
	e, err = understandingevent.WithCandidateOutputs(e, []gen.RecordReference{
		{TargetClass: "FA-ASSERTION", Identifier: "fa-assertion-000"},
	})
	if err != nil {
		t.Fatalf("candidate outputs: %v", err)
	}
	e, err = understandingevent.WithUnderstandingConfidence(e, "0.86")
	if err != nil {
		t.Fatalf("understanding confidence: %v", err)
	}
	e, err = understandingevent.WithDeterminismProfile(e, map[string]any{"profile": "deterministic-lens-chain"})
	if err != nil {
		t.Fatalf("determinism profile: %v", err)
	}
	e, err = understandingevent.WithProvenance(e, map[string]any{"class": "System Initiated"})
	if err != nil {
		t.Fatalf("provenance: %v", err)
	}
	e, err = understandingevent.WithReplayMetadataNonEmpty(e, map[string]any{"regime": "cand-0126"})
	if err != nil {
		t.Fatalf("replay metadata: %v", err)
	}
	e, err = understandingevent.WithMetadata(e, nil)
	if err != nil {
		t.Fatalf("metadata: %v", err)
	}
	if err := understandingevent.ValidateConstruction(e); err != nil {
		t.Fatalf("assembled event fails construction floor: %v", err)
	}
	e.Id = id
	ec, err := understandingevent.Complete(e)
	if err != nil {
		t.Fatalf("complete event: %v", err)
	}
	ref, err := understandingevent.Persist(st, ec, registryseam.RegisterRevision)
	if err != nil {
		t.Fatalf("persist event: %v", err)
	}
	return ref
}

func wantET1(t *testing.T, err error, what string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected typed failure, got success", what)
	}
	if !store.IsET1(err) {
		t.Fatalf("%s: failure is not ET-1 typed: %v", what, err)
	}
}

// --- IRT-1: Preservation classification completeness -------------------------

func TestIRT1PreservationClassificationCompleteness(t *testing.T) {
	svc, _ := newIceberg(t)
	kinds := []struct {
		kind     ArtefactKind
		class    Class
		status   PreservationStatus
		tier     ReplayTier
		entitled int
	}{
		{KindAuthorityAct, ClassAuthorityAct, StatusPreserveForever, RPArchivalReference, 2},
		{KindADR, ClassADR, StatusPreserveForever, RPArchivalReference, 2},
		{KindDetermination, ClassDetermination, StatusPreserveForever, RPArchivalReference, 2},
		{KindRegistryRecord, ClassRuntimeRecord, StatusPreserveConditioned, RPPerpetual, 4},
		{KindRelationship, ClassRuntimeRecord, StatusPreserveConditioned, RPPerpetual, 4},
		{KindUnderstanding, ClassRuntimeRecord, StatusPreserveConditioned, RPPerpetual, 4},
		{KindTension, ClassRuntimeRecord, StatusPreserveConditioned, RPCustodyWindow, 3},
		{KindEvidence, ClassEvidence, StatusPreserveConditioned, RPArchivalReference, 2},
		{KindDerived, ClassDerived, StatusPreserveTemporary, RPNotObligated, 1},
	}
	for i, k := range kinds {
		id := "irt1-" + string(k.kind)
		e, err := svc.Admit(id, k.kind, []byte("preserved material for IRT-1 admission"))
		if err != nil {
			t.Fatalf("admit %s: %v", k.kind, err)
		}
		if e.Class != k.class || e.Status != k.status || e.ReplayTier != k.tier || len(e.Entitlements) != k.entitled {
			t.Fatalf("kind %d %s classified %s/%s/%s/%d, want %s/%s/%s/%d",
				i, k.kind, e.Class, e.Status, e.ReplayTier, len(e.Entitlements), k.class, k.status, k.tier, k.entitled)
		}
		if e.Level != PolicyLevelActive || e.Access != AccessOpen || e.Lifecycle != LifecycleActive {
			t.Fatalf("admission posture of %s is %s/%s/%s, want PL-1/OPEN/ACTIVE", id, e.Level, e.Access, e.Lifecycle)
		}
	}
	// Unknown kinds are never classified by inference (fail closed).
	if _, err := svc.Admit("irt1-unknown", ArtefactKind("mystery-kind"), []byte("material")); !store.IsET1(err) {
		t.Fatalf("unknown kind admission: expected ET-1, got %v", err)
	}
}

// --- IRT-2: Trigger precedence ------------------------------------------------

func TestIRT2TriggerPrecedence(t *testing.T) {
	svc, _ := newIceberg(t)
	// T4 supersedes over T6 expire on Class F: T4 wins.
	eF, err := svc.Admit("irt2-derived", KindDerived, []byte("derived artefact"))
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	rec, err := svc.ApplyTriggers(eF.ID, TriggerSet{
		trig(T4Supersession, "irt2-succ", DirSupersede),
		trig(T6PolicyRetention, "irt2-expire", DirExpire),
	})
	if err != nil {
		t.Fatalf("T4+T6: %v", err)
	}
	if rec.Winner != T4Supersession || rec.Outcome != OutcomeApplied {
		t.Fatalf("T4+T6 winner %s outcome %s, want T4/APPLIED", rec.Winner, rec.Outcome)
	}
	// T5 closure overrides T6 policy retention.
	eE, err := svc.Admit("irt2-evidence", KindEvidence, []byte("evidence artefact"))
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	rec, err = svc.ApplyTriggers(eE.ID, TriggerSet{
		trig(T5Closure, "irt2-close", DirArchive),
		trig(T6PolicyRetention, "irt2-expire-2", DirExpire),
	})
	if err != nil {
		t.Fatalf("T5+T6: %v", err)
	}
	if rec.Winner != T5Closure {
		t.Fatalf("T5+T6 winner %s, want T5", rec.Winner)
	}
	if rec.To != PolicyLevelArchived {
		t.Fatalf("T5 closure level %s, want PL-2", rec.To)
	}
}

// --- IRT-3: Fail closed resolution --------------------------------------------

func TestIRT3MalformedInstructionFailsClosed(t *testing.T) {
	svc, _ := newIceberg(t)
	e, err := svc.Admit("irt3", KindEvidence, []byte("evidence"))
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	rec, err := svc.ApplyTriggers(e.ID, TriggerSet{
		{Type: TriggerType("T9"), Instruction: Instruction{ID: "irt3-bad", Directions: []Direction{DirExpire}, Precedence: 9}},
	})
	wantET1(t, err, "unknown trigger type")
	if rec.Outcome != OutcomeInvalid {
		t.Fatalf("invalid resolution outcome %s, want INVALID (recorded, not silent)", rec.Outcome)
	}
	// No archival action executed; the entry is unchanged and the refusal is
	// on the record with full inputs.
	got, ok := svc.Catalogue().Lookup(e.ID)
	if !ok {
		t.Fatal("entry vanished")
	}
	if got.Level != PolicyLevelActive || got.Access != AccessOpen || got.Lifecycle != LifecycleActive {
		t.Fatalf("malformed instruction mutated custody: %s/%s/%s", got.Level, got.Access, got.Lifecycle)
	}
	if len(got.Transitions) != 1 || got.Transitions[0].Outcome != OutcomeInvalid {
		t.Fatalf("invalid resolution not recorded with full inputs: %+v", got.Transitions)
	}
	if got.Transitions[0].Reason == "" || got.Transitions[0].Winner != "" {
		t.Fatalf("refusal must be disclosed with reason and no winner: %+v", got.Transitions[0])
	}
}

// --- IRT-4: Current truth protection (RH-1 serves the tip, never the interior;
// RH-2 reconstructs interior revisions) ---------------------------------------

func TestIRT4CurrentTruthProtection(t *testing.T) {
	svc, _, baseRef, succRef := seedChain(t)
	if _, err := svc.AdmitStore(baseRef, KindRegistryRecord); err != nil {
		t.Fatalf("admit base: %v", err)
	}
	// RH-1 serves the chain tip (the successor), never the interior revision.
	res := svc.Rehydrate(baseRef.String(), RHCurrentState)
	if res.Outcome != Rehydrated || res.State != StateReference {
		t.Fatalf("RH-1 on superseded base: %s/%s, want REHYDRATED/REFERENCE", res.Outcome, res.State)
	}
	tip, err := retrieveHelper(t, svc, succRef)
	if err != nil {
		t.Fatalf("retrieve succ: %v", err)
	}
	if !reflect.DeepEqual(res.Data, tip) {
		t.Fatal("RH-1 served interior truth instead of the chain tip")
	}
	// RH-2 reconstructs the interior revision as Reconstruct State.
	res = svc.Rehydrate(baseRef.String(), RHHistoricalState, baseRef)
	if res.Outcome != Rehydrated || res.State != StateReconstruct {
		t.Fatalf("RH-2 interior: %s/%s, want REHYDRATED/RECONSTRUCT", res.Outcome, res.State)
	}
	base, err := retrieveHelper(t, svc, baseRef)
	if err != nil {
		t.Fatalf("retrieve base: %v", err)
	}
	if !reflect.DeepEqual(res.Data, base) {
		t.Fatal("RH-2 did not reconstruct the interior revision bytes")
	}
	// RH-2 without an explicit revision reference fails closed.
	if res := svc.Rehydrate(baseRef.String(), RHHistoricalState); res.Outcome != Invalid {
		t.Fatalf("RH-2 without revision ref: %s, want INVALID", res.Outcome)
	}
}

// --- IRT-5: Retired chain preservation ----------------------------------------

func TestIRT5RetiredChainPreservation(t *testing.T) {
	svc, _, baseRef := seedRetiredChain(t)
	e, err := svc.AdmitStore(baseRef, KindRegistryRecord)
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	rec, err := svc.ApplyTriggers(e.ID, TriggerSet{trig(T3Retirement, "irt5-retire", DirRetire)})
	if err != nil {
		t.Fatalf("apply T3: %v", err)
	}
	if rec.Outcome != OutcomeApplied || rec.To != PolicyLevelArchived || rec.LifecycleAfter != LifecycleRetired {
		t.Fatalf("retirement transition %s/%s/%s, want APPLIED/PL-2/RETIRED", rec.Outcome, rec.To, rec.LifecycleAfter)
	}
	// Retirement deletes nothing: the record persists in the store.
	st := svcStore(t, svc)
	exists, err := st.Exists(baseRef)
	if err != nil || !exists {
		t.Fatalf("retired record missing from store: exists=%v err=%v", exists, err)
	}
	// Current truth is never served from a retired chain.
	if res := svc.Rehydrate(e.ID, RHCurrentState); res.Outcome != Denied {
		t.Fatalf("RH-1 on retired chain: %s, want DENIED", res.Outcome)
	}
	// Lineage remains fully disclosable — retirement closes, it does not
	// destroy.
	res := svc.Rehydrate(e.ID, RHLineage)
	if res.Outcome != Rehydrated {
		t.Fatalf("RH-5 on retired chain: %s (%s), want REHYDRATED", res.Outcome, res.Reason)
	}
	var disc lineageDisclosure
	if err := json.Unmarshal(res.Data, &disc); err != nil {
		t.Fatalf("lineage disclosure: %v", err)
	}
	if disc.State != "RETIRED" || disc.RetiredBy == "" || len(disc.Lineage) < 2 {
		t.Fatalf("retired lineage disclosure incomplete: %+v", disc)
	}
}

// --- IRT-6/IRT-7/IRT-9/IRT-10: rehydration classes ----------------------------

func TestIRT6CurrentStateRehydration(t *testing.T) {
	svc, _, baseRef, _ := seedChain(t)
	if _, err := svc.AdmitStore(baseRef, KindRegistryRecord); err != nil {
		t.Fatalf("admit: %v", err)
	}
	res := svc.Rehydrate(baseRef.String(), RHCurrentState)
	if res.Outcome != Rehydrated || len(res.Data) == 0 {
		t.Fatalf("RH-1: %s (%s)", res.Outcome, res.Reason)
	}
}

func TestIRT7HistoricalStateRehydration(t *testing.T) {
	svc, _, baseRef, succRef := seedChain(t)
	e, err := svc.AdmitStore(succRef, KindRegistryRecord)
	if err != nil {
		t.Fatalf("admit succ: %v", err)
	}
	// The tip's own history reconstructs its interior revision.
	res := svc.Rehydrate(e.ID, RHHistoricalState, baseRef)
	if res.Outcome != Rehydrated || res.State != StateReconstruct {
		t.Fatalf("RH-2: %s/%s (%s)", res.Outcome, res.State, res.Reason)
	}
	// A reference outside the lineage fails closed — never guessed.
	foreign := store.RecordRef{Class: "FA-ASSERTION", ID: "not-in-lineage"}
	if res := svc.Rehydrate(e.ID, RHHistoricalState, foreign); res.Outcome != Invalid {
		t.Fatalf("RH-2 foreign ref: %s, want INVALID", res.Outcome)
	}
}

func TestIRT9EvidenceRehydration(t *testing.T) {
	svc, _ := newIceberg(t)
	material := []byte("evidence corpus bytes for IRT-9")
	if _, err := svc.Admit("irt9-evidence", KindEvidence, material); err != nil {
		t.Fatalf("admit: %v", err)
	}
	res := svc.Rehydrate("irt9-evidence", RHEvidence)
	if res.Outcome != Rehydrated || res.State != StateReference || !reflect.DeepEqual(res.Data, material) {
		t.Fatalf("RH-4: %s/%s", res.Outcome, res.State)
	}
}

func TestIRT10LineageRehydration(t *testing.T) {
	svc, _, baseRef, _ := seedChain(t)
	if _, err := svc.AdmitStore(baseRef, KindRegistryRecord); err != nil {
		t.Fatalf("admit: %v", err)
	}
	res := svc.Rehydrate(baseRef.String(), RHLineage)
	if res.Outcome != Rehydrated {
		t.Fatalf("RH-5 chain: %s (%s)", res.Outcome, res.Reason)
	}
	var disc lineageDisclosure
	if err := json.Unmarshal(res.Data, &disc); err != nil {
		t.Fatalf("lineage JSON: %v", err)
	}
	if len(disc.Lineage) < 2 || disc.Current == "" {
		t.Fatalf("chain lineage disclosure incomplete: %+v", disc)
	}
	// Standalone kinds disclose the lineage omission — never a silent elision.
	if _, err := svc.Admit("irt10-standalone", KindADR, []byte("adr material")); err != nil {
		t.Fatalf("admit: %v", err)
	}
	res = svc.Rehydrate("irt10-standalone", RHLineage)
	if res.Outcome != Partial || len(res.Omissions) == 0 {
		t.Fatalf("RH-5 standalone: %s with %d omissions, want PARTIAL with disclosure", res.Outcome, len(res.Omissions))
	}
}

// --- IRT-8: replay rehydration (registry) --------------------------------------

func TestIRT8ReplayRehydrationRegistry(t *testing.T) {
	svc, _, baseRef, _ := seedChain(t)
	if _, err := svc.AdmitStore(baseRef, KindRegistryRecord); err != nil {
		t.Fatalf("admit: %v", err)
	}
	first := svc.Rehydrate(baseRef.String(), RHReplay)
	second := svc.Rehydrate(baseRef.String(), RHReplay)
	if first.Outcome != Rehydrated || second.Outcome != Rehydrated {
		t.Fatalf("RH-3: %s / %s (%s / %s)", first.Outcome, second.Outcome, first.Reason, second.Reason)
	}
	if !reflect.DeepEqual(first.Data, second.Data) {
		t.Fatal("replay rehydration is not deterministic: variance detected (IRT-8/IRT-19)")
	}
}

// --- IRT-11/IRT-19: registry replay equivalence, variance NONE -----------------

func TestIRT11RegistryReplayVarianceNone(t *testing.T) {
	svc, reg, baseRef, _ := seedChain(t)
	if _, err := svc.AdmitStore(baseRef, KindRegistryRecord); err != nil {
		t.Fatalf("admit: %v", err)
	}
	fp1, err := VerifyRegistryReplay(reg, baseRef.String())
	if err != nil {
		t.Fatalf("first verification: %v", err)
	}
	fp2, err := VerifyRegistryReplay(reg, baseRef.String())
	if err != nil {
		t.Fatalf("second verification: %v", err)
	}
	if fp1 != fp2 {
		t.Fatalf("registry replay variance detected: %s vs %s", fp1, fp2)
	}
	// A nonexistent identifier is NOT_FOUND in both projections — still
	// equivalent, still variance NONE.
	fp3, err := VerifyRegistryReplay(reg, "FA-ASSERTION/never-existed")
	if err != nil {
		t.Fatalf("dark verification: %v", err)
	}
	fp4, err := VerifyRegistryReplay(reg, "FA-ASSERTION/never-existed")
	if err != nil {
		t.Fatalf("dark verification 2: %v", err)
	}
	if fp3 != fp4 {
		t.Fatal("dark replay variance detected")
	}
}

// --- IRT-12: understanding replay equivalence ----------------------------------

func TestIRT12UnderstandingReplayVarianceNone(t *testing.T) {
	svc, _ := newIceberg(t)
	ref := mustUnderstandingEvent(t, svcStore(t, svc), "fa-understanding-event-901")
	e, err := svc.AdmitStore(ref, KindUnderstanding)
	if err != nil {
		t.Fatalf("admit understanding: %v", err)
	}
	res := svc.Rehydrate(e.ID, RHReplay)
	if res.Outcome != Rehydrated {
		t.Fatalf("RH-3 understanding: %s (%s)", res.Outcome, res.Reason)
	}
	// Verify directly at the doctrine surface: two reconstructions, DeepEqual.
	if err := VerifyUnderstandingReplay(svcStore(t, svc), "fa-understanding-event-901"); err != nil {
		t.Fatalf("understanding replay verification: %v", err)
	}
	if err := VerifyUnderstandingReplay(svcStore(t, svc), "fa-understanding-event-901"); err != nil {
		t.Fatalf("understanding replay verification (repeat): %v", err)
	}
	// Variance NONE: both rehydrations carry identical fingerprints.
	again := svc.Rehydrate(e.ID, RHReplay)
	if !reflect.DeepEqual(res.Data, again.Data) {
		t.Fatal("understanding replay variance detected (IRT-12/IRT-19)")
	}
}

// --- IRT-13: corruption detection ------------------------------------------------

func TestIRT13CorruptionDisclosedNotReconstructed(t *testing.T) {
	svc, _, baseRef, _ := seedChain(t)
	e, err := svc.AdmitStore(baseRef, KindRegistryRecord)
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	// Tamper with the stored bytes in place (fs provider record path).
	st := svcStore(t, svc)
	root := storeRoot(t, st)
	path := filepath.Join(root, "records", baseRef.Class, baseRef.ID+".yaml")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read record file: %v", err)
	}
	if err := os.WriteFile(path, append(raw, []byte("\n TAMPERED\n")...), 0o600); err != nil {
		t.Fatalf("tamper: %v", err)
	}
	res := svc.Rehydrate(e.ID, RHCurrentState)
	if res.Outcome != Unrecoverable {
		t.Fatalf("corrupted material rehydrated as %s, want UNRECOVERABLE (%s)", res.Outcome, res.Reason)
	}
	if len(res.Data) != 0 {
		t.Fatal("corrupted material was served despite integrity failure")
	}
}

// --- IRT-14: preservation catalogue integrity ------------------------------------

func TestIRT14CatalogueRebuildsFromTransitions(t *testing.T) {
	svc, _ := newIceberg(t)
	if _, err := svc.Admit("irt14-derived", KindDerived, []byte("derived material")); err != nil {
		t.Fatalf("admit: %v", err)
	}
	// A recorded history of applied, refused and invalid transitions.
	if _, err := svc.ApplyTriggers("irt14-derived", TriggerSet{trig(T6PolicyRetention, "irt14-expire", DirExpire)}); err != nil {
		t.Fatalf("expire: %v", err)
	}
	if _, err := svc.ApplyTriggers("irt14-derived", TriggerSet{trig(T2GovernanceHold, "irt14-hold", DirHold)}); err != nil {
		t.Fatalf("hold: %v", err)
	}
	if _, err := svc.ApplyTriggers("irt14-derived", TriggerSet{
		{Type: TriggerType("T0"), Instruction: Instruction{ID: "irt14-bad", Directions: []Direction{DirExpire}, Precedence: 1}},
	}); !store.IsET1(err) {
		t.Fatalf("invalid transition: %v", err)
	}
	states, err := svc.RebuildCustody()
	if err != nil {
		t.Fatalf("custody reconstruction: %v", err)
	}
	got := states["irt14-derived"]
	if got.Level != PolicyLevelNotPreserved || got.Access != AccessHeld {
		t.Fatalf("reconstructed custody %s/%s, want PL-0/HELD", got.Level, got.Access)
	}
}

// --- IRT-15: WS-I readiness evidence ---------------------------------------------

func TestIRT15ReadinessReport(t *testing.T) {
	svc, _, baseRef := seedRetiredChain(t)
	if _, err := svc.AdmitStore(baseRef, KindRegistryRecord); err != nil {
		t.Fatalf("admit: %v", err)
	}
	rows := svc.ReadinessReport()
	seen := map[string]bool{}
	for _, row := range rows {
		if row.Requirement == "" || row.Title == "" || row.Evidence == "" {
			t.Fatalf("incomplete readiness row: %+v", row)
		}
		seen[row.Requirement] = true
		if row.Posture == "BLOCKED" {
			t.Fatalf("DR row %s blocked: %s", row.Requirement, row.Evidence)
		}
	}
	for i := 1; i <= 10; i++ {
		if !seen[fmtDR(i)] {
			t.Fatalf("DR-%d missing from readiness report", i)
		}
	}
	// The retired chain must surface as live DR-6/DR-7 evidence.
	for _, row := range rows {
		if row.Requirement == "DR-6" && !strings.Contains(row.Evidence, "DENIED") {
			t.Fatalf("DR-6 lacks live retired-chain denial evidence: %s", row.Evidence)
		}
		if row.Requirement == "DR-7" && !strings.Contains(row.Evidence, "DENIED") {
			t.Fatalf("DR-7 lacks live terminality evidence: %s", row.Evidence)
		}
	}
}

// fmtDR renders DR-1..DR-10 requirement identifiers.
func fmtDR(i int) string { return "DR-" + itoa(i) }

// --- IRT-16: trust seams present and fail closed ---------------------------------

func TestIRT16HooksFailClosed(t *testing.T) {
	svc, _ := newIceberg(t)
	if _, err := svc.Admit("irt16-held", KindEvidence, []byte("held evidence")); err != nil {
		t.Fatalf("admit: %v", err)
	}
	if _, err := svc.ApplyTriggers("irt16-held", TriggerSet{trig(T2GovernanceHold, "irt16-hold", DirHold)}); err != nil {
		t.Fatalf("hold: %v", err)
	}
	// The default historical-access seam denies held material.
	res := svc.Rehydrate("irt16-held", RHEvidence)
	if res.Outcome != Denied {
		t.Fatalf("held rehydration: %s, want DENIED by the fail-closed access hook", res.Outcome)
	}
	if !strings.Contains(res.Reason, "ISR-4") {
		t.Fatalf("denial does not disclose the seam of record: %s", res.Reason)
	}
	// The encryption seam refuses — no cryptography in ECOS-F:17.
	wantET1(t, svc.Encryption.Protect("irt16-held"), "encryption hook")
	// The retention seam refuses protected downgrades.
	wantET1(t, svc.Retention.PermitDowngrade("irt16-held", PolicyLevelDark, PolicyLevelArchived), "retention hook")
}

// --- IRT-17: no encryption implemented --------------------------------------------

func TestIRT17NoCryptography(t *testing.T) {
	banned := []string{
		"crypto/aes", "crypto/cipher", "crypto/rsa", "crypto/ecdsa",
		"crypto/ed25519", "crypto/dsa", "crypto/des", "crypto/rc4",
		"crypto/tls", "crypto/x509", "crypto/rand", "crypto/md5", "crypto/hmac",
	}
	for _, imp := range bannedImports(t, "IRT-17") {
		for _, b := range banned {
			if strings.Contains(imp, "\""+b+"\"") {
				t.Fatalf("IRT-17: cipher/key material import %s found in internal/iceberg", b)
			}
		}
	}
}

// --- IRT-18: no federation, no network --------------------------------------------

func TestIRT18NoNetworkNoFederation(t *testing.T) {
	for _, imp := range bannedImports(t, "IRT-18") {
		for _, b := range []string{`"net"`, `"net/http"`, `"net/rpc"`, `"net/url"`, `"crypto/tls"`} {
			if strings.Contains(imp, b) {
				t.Fatalf("IRT-18: network import %s found in internal/iceberg — no listeners, no transport, no federation (AG-4)", strings.Trim(b, `"`))
			}
		}
	}
}

// bannedImports returns the import lines of every .go source file in the
// package directory.
func bannedImports(t *testing.T, irt string) []string {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("%s: read package dir: %v", irt, err)
	}
	var found []string
	for _, ent := range entries {
		if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".go") {
			continue
		}
		raw, err := os.ReadFile(ent.Name())
		if err != nil {
			t.Fatalf("%s: read %s: %v", irt, ent.Name(), err)
		}
		for _, line := range strings.Split(string(raw), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "\"github") || strings.Contains(trimmed, `"github`) {
				continue
			}
			if strings.HasPrefix(trimmed, "\"") && strings.HasSuffix(trimmed, "\"") {
				found = append(found, trimmed)
			}
		}
	}
	return found
}

// --- IRT-20: preservation follows consequence --------------------------------------

func TestIRT20PreservationFollowsConsequence(t *testing.T) {
	// T6 policy retention never acts on Classes A/B/C/D.
	for _, class := range []Class{ClassAuthorityAct, ClassADR, ClassDetermination, ClassRuntimeRecord} {
		_, err := ResolveTriggers(class, PolicyLevelActive, TriggerSet{trig(T6PolicyRetention, "irt20-expire", DirExpire)})
		wantET1(t, err, "T6 on "+string(class))
	}
	// No instruction may direct Class A material out of preservation.
	_, err := ResolveTriggers(ClassAuthorityAct, PolicyLevelArchived, TriggerSet{trig(T1ManualPreservation, "irt20-not-preserved", DirNotPreserved)})
	wantET1(t, err, "T1 not-preserved on Class A")
	// Class F may expire to PL-0 — its inputs remain preserved as Class E.
	res, err := ResolveTriggers(ClassDerived, PolicyLevelActive, TriggerSet{trig(T6PolicyRetention, "irt20-expire-f", DirExpire)})
	if err != nil {
		t.Fatalf("Class F expire: %v", err)
	}
	if res.Level != PolicyLevelNotPreserved {
		t.Fatalf("Class F expire level %s, want PL-0", res.Level)
	}
	// Evidence (Class E) expires to archival reference, never to PL-0.
	res, err = ResolveTriggers(ClassEvidence, PolicyLevelActive, TriggerSet{trig(T6PolicyRetention, "irt20-expire-e", DirExpire)})
	if err != nil {
		t.Fatalf("Class E expire: %v", err)
	}
	if res.Level != PolicyLevelArchived {
		t.Fatalf("Class E expire level %s, want PL-2", res.Level)
	}
}

// --- helpers ------------------------------------------------------------------------

func svcStore(t *testing.T, svc *Service) store.Store {
	t.Helper()
	return svc.st
}

func storeRoot(t *testing.T, st store.Store) string {
	t.Helper()
	type rooter interface{ Root() string }
	if r, ok := st.(rooter); ok {
		return r.Root()
	}
	// Fall back to the fs provider's documented layout accessor.
	type location interface{ Location() string }
	if l, ok := st.(location); ok {
		return l.Location()
	}
	t.Fatal("store exposes no root accessor for the IRT-13 tamper path")
	return ""
}

func retrieveHelper(t *testing.T, svc *Service, ref store.RecordRef) ([]byte, error) {
	t.Helper()
	return svc.st.Retrieve(ref)
}
