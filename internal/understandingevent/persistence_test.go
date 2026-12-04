// Tests for the FA-UNDERSTANDING-EVENT persistence surface (ECOS-F:15 WS-B-4,
// milestone M-B4-2 "Persistence Complete", deliverable WS-B4-IMP-D2;
// AUTHORITY-ECOS-F-15-WS-B-4-COMMISSION-ADDENDUM-02).
//
// Posture (mirroring the contract tests): stdlib testing only; the generated
// layer-1 validator and the provider admission pipeline remain the only
// conformance authorities (ADR-0140 D-5); failures are asserted as typed
// ET-1/ET-2 outcomes, never as untyped errors.
//
// Provider equivalence (RAT-B4-2-6) is evidenced structurally: the identical
// RAT-B4-2-1..10 suite runs against each certified provider (filesystem,
// SQLite, PostgreSQL) and every assertion must pass unchanged. PostgreSQL
// provisioning follows the established skip posture (ECOS-F:2:3 AC29): when no
// maintenance server is reachable the case is skipped, never failed.
//
// Reload semantics: filesystem and SQLite reload through a freshly opened
// provider over the same storage (a true persistence proof). PostgreSQL
// reloads through the same provisioned provider (re-Resolve over the same
// database); a fresh-provider reopen would require pgx DSN rewriting outside
// the provider's public surface and is not part of this milestone. The
// posture is disclosed in the M-B4-2 milestone receipt.
package understandingevent

import (
	"context"
	"database/sql"
	"reflect"
	"testing"
	"time"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/store/postgres"
	"github.com/chorais/lattice/internal/store/sqlite"
)

const testEventIDAbsentConfidence = "fa-understanding-event-101"
const testEventIDZeroConfidence = "fa-understanding-event-102"

// serverReachable reports whether the maintenance PostgreSQL server answers
// (ECOS-F:2:3 AC29 reproducibility posture).
func serverReachable(t *testing.T, base string) bool {
	t.Helper()
	db, err := sql.Open("pgx", base)
	if err != nil {
		return false
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return db.PingContext(ctx) == nil
}

// persistenceHarness pairs the primary provider with a reload accessor: a
// provider opened independently over the same storage, or the same provider
// where a fresh reopen is not expressible (PostgreSQL — see package doc).
type persistenceHarness struct {
	name    string
	primary store.Store
	reload  func(t *testing.T) store.Store
}

// openPersistenceHarness opens one certified provider for a RAT-B4-2 suite
// case. Every provider subtest receives independent storage.
func openPersistenceHarness(t *testing.T, name string) persistenceHarness {
	t.Helper()
	switch name {
	case "filesystem":
		root := t.TempDir()
		primary, err := fs.Open(root)
		if err != nil {
			t.Fatalf("open filesystem provider: %v", err)
		}
		return persistenceHarness{
			name:    name,
			primary: primary,
			reload: func(t *testing.T) store.Store {
				t.Helper()
				reloaded, err := fs.Open(root)
				if err != nil {
					t.Fatalf("reopen filesystem provider: %v", err)
				}
				return reloaded
			},
		}
	case "sqlite":
		root := t.TempDir()
		primary, err := sqlite.Open(root)
		if err != nil {
			t.Fatalf("open sqlite provider: %v", err)
		}
		t.Cleanup(func() { _ = primary.Close() })
		return persistenceHarness{
			name:    name,
			primary: primary,
			reload: func(t *testing.T) store.Store {
				t.Helper()
				reloaded, err := sqlite.Open(root)
				if err != nil {
					t.Fatalf("reopen sqlite provider: %v", err)
				}
				t.Cleanup(func() { _ = reloaded.Close() })
				return reloaded
			},
		}
	case "postgres":
		base := postgres.BaseDSN()
		if !serverReachable(t, base) {
			t.Skip("no maintenance PostgreSQL server reachable (start one, then rerun; ECOS-F:2:3 AC29)")
		}
		primary, dbName, err := postgres.ProvisionEphemeral(base)
		if err != nil {
			t.Fatalf("provision ephemeral postgres certification database: %v", err)
		}
		t.Cleanup(func() {
			_ = primary.Close()
			_ = postgres.DropDatabase(base, dbName)
		})
		return persistenceHarness{
			name:    name,
			primary: primary,
			// Same-provider re-Resolve posture (package doc): the database
			// itself is the persistence proof for this provider.
			reload: func(t *testing.T) store.Store {
				t.Helper()
				return primary
			},
		}
	default:
		t.Fatalf("unknown provider %q", name)
		return persistenceHarness{}
	}
}

// absentConfidenceEvent is a fully-constructed event whose Understanding
// Confidence is Absent (ACM-1: absence is expressed by not carrying a value)
// and whose signal carriage is empty, exercising nil-safe absence comparisons.
func absentConfidenceEvent(t *testing.T, id string) gen.UnderstandingEvent {
	t.Helper()
	e := mustEvent(t)
	e.Id = id
	e.UnderstandingConfidence = nil
	e, err := WithSignalCarriage(e, nil)
	if err != nil {
		t.Fatalf("signal carriage: %v", err)
	}
	if err := ValidateConstruction(e); err != nil {
		t.Fatalf("absent-confidence event fails construction floor: %v", err)
	}
	return e
}

// runRATB42Suite executes the RAT-B4-2-1..10 persistence suite against one
// provider. Fixtures: a Present-confidence event ("0.86"), an Absent-confidence
// event, and a zero-confidence event ("0.0" — Present and extremely low,
// ACM-4 — never Absent).
func runRATB42Suite(t *testing.T, h persistenceHarness) {
	t.Helper()

	e1 := mustEvent(t)
	e2 := absentConfidenceEvent(t, testEventIDAbsentConfidence)
	e3 := mustEvent(t)
	e3.Id = testEventIDZeroConfidence
	e3, err := WithUnderstandingConfidence(e3, "0.0")
	if err != nil {
		t.Fatalf("zero confidence carriage: %v", err)
	}

	ref1, err := Persist(h.primary, e1, registerRev)
	if err != nil {
		t.Fatalf("persist present-confidence event: %v", err)
	}
	ref2, err := Persist(h.primary, e2, registerRev)
	if err != nil {
		t.Fatalf("persist absent-confidence event: %v", err)
	}
	ref3, err := Persist(h.primary, e3, registerRev)
	if err != nil {
		t.Fatalf("persist zero-confidence event: %v", err)
	}

	fixtureIDs := map[string]bool{
		testEventID:                 true,
		testEventIDAbsentConfidence: true,
		testEventIDZeroConfidence:   true,
	}

	// resolve re-reads a fixture through the reload accessor, proving the
	// record survives its provider/storage lifecycle.
	resolve := func(t *testing.T, id string) gen.UnderstandingEvent {
		t.Helper()
		reloaded := h.reload(t)
		got, err := Resolve(reloaded, id)
		if err != nil {
			t.Fatalf("resolve %s from reloaded provider: %v", id, err)
		}
		return got
	}

	t.Run("RAT-B4-2-1 Persist Event", func(t *testing.T) {
		for _, ref := range []store.RecordRef{ref1, ref2, ref3} {
			if ref.Class != ClassUnderstandingEvent {
				t.Fatalf("persisted class = %q, want %q", ref.Class, ClassUnderstandingEvent)
			}
		}
		if ref1.ID != testEventID || ref2.ID != testEventIDAbsentConfidence || ref3.ID != testEventIDZeroConfidence {
			t.Fatalf("persisted identities = %s/%s/%s, want declared identities (IR-1)",
				ref1.ID, ref2.ID, ref3.ID)
		}
		got, err := Resolve(h.primary, testEventID)
		if err != nil {
			t.Fatalf("resolve persisted event: %v", err)
		}
		if got.Id != testEventID {
			t.Fatalf("resolved identity = %q, want %q", got.Id, testEventID)
		}
	})

	t.Run("RAT-B4-2-2 Reload Event", func(t *testing.T) {
		got := resolve(t, testEventID)
		if got.Id != e1.Id || got.Lifecycle != e1.Lifecycle {
			t.Fatalf("identity/lifecycle = %s/%s, want %s/%s", got.Id, got.Lifecycle, e1.Id, e1.Lifecycle)
		}
		if got.Attribution != nil && len(got.Attribution) == len(e1.Attribution) {
			if gotAttribution := attributionRoles(got.Attribution); gotAttribution != fullAttribution {
				t.Fatalf("attribution not preserved: %+v", gotAttribution)
			}
		} else {
			t.Fatalf("attribution mapping not preserved: %+v", got.Attribution)
		}
		if !reflect.DeepEqual(got.DrivingPerspective, e1.DrivingPerspective) {
			t.Fatalf("driving perspective not preserved: %+v vs %+v", got.DrivingPerspective, e1.DrivingPerspective)
		}
		if !reflect.DeepEqual(normRefs(got.PerspectiveContributors), normRefs(e1.PerspectiveContributors)) {
			t.Fatalf("perspective contributors not preserved: %+v vs %+v", got.PerspectiveContributors, e1.PerspectiveContributors)
		}
		if !reflect.DeepEqual(normChain(chainOf(got.LensChain)), normChain(chainOf(e1.LensChain))) {
			t.Fatalf("lens chain not preserved: %+v vs %+v", got.LensChain, e1.LensChain)
		}
		for _, field := range []struct {
			name      string
			got, want map[string]any
		}{
			{"Reasoning Goal", got.ReasoningGoal, e1.ReasoningGoal},
			{"Understanding Strategy", got.UnderstandingStrategy, e1.UnderstandingStrategy},
			{"Understanding Provider", got.UnderstandingProvider, e1.UnderstandingProvider},
			{"Determinism Profile", got.DeterminismProfile, e1.DeterminismProfile},
			{"Provenance", got.Provenance, e1.Provenance},
			{"Replay Metadata", got.ReplayMetadata, e1.ReplayMetadata},
		} {
			if !reflect.DeepEqual(normMap(field.got), normMap(field.want)) {
				t.Fatalf("%s not preserved: %+v vs %+v", field.name, field.got, field.want)
			}
		}
		if !reflect.DeepEqual(normRefs(got.InputKnowledge), normRefs(e1.InputKnowledge)) {
			t.Fatalf("input knowledge not preserved: %+v vs %+v", got.InputKnowledge, e1.InputKnowledge)
		}
		if !reflect.DeepEqual(normRefs(got.CandidateOutputs), normRefs(e1.CandidateOutputs)) {
			t.Fatalf("candidate outputs not preserved: %+v vs %+v", got.CandidateOutputs, e1.CandidateOutputs)
		}
		if got.InputStateReference != e1.InputStateReference {
			t.Fatalf("input state reference = %q, want %q", got.InputStateReference, e1.InputStateReference)
		}
	})

	t.Run("RAT-B4-2-3 Signal Persistence", func(t *testing.T) {
		got := resolve(t, testEventID)
		if len(e1.SignalCarriage) != 1 {
			t.Fatalf("fixture signal carriage = %d entries, want 1", len(e1.SignalCarriage))
		}
		if !signalCarriageEqual(e1.SignalCarriage, got.SignalCarriage) {
			t.Fatalf("signal lineage changed across persistence: %+v vs %+v", e1.SignalCarriage, got.SignalCarriage)
		}
		// Absent carriage is preserved as absent (nil-safe comparison).
		gotAbsent := resolve(t, testEventIDAbsentConfidence)
		if !signalCarriageEqual(e2.SignalCarriage, gotAbsent.SignalCarriage) || len(gotAbsent.SignalCarriage) != 0 {
			t.Fatalf("absent signal carriage not preserved as absent: %+v", gotAbsent.SignalCarriage)
		}
	})

	t.Run("RAT-B4-2-4 Confidence Persistence", func(t *testing.T) {
		got := resolve(t, testEventID)
		if got.UnderstandingConfidence == nil {
			t.Fatalf("carried confidence lost across persistence (ACM-2)")
		}
		if *got.UnderstandingConfidence != "0.86" {
			t.Fatalf("confidence = %q, want %q", *got.UnderstandingConfidence, "0.86")
		}
		// DP-UE-D=C consumptive copy: by value, distinct storage, event copy
		// remains authoritative.
		copyPtr := CandidateConfidenceCopy(got)
		if copyPtr == nil || *copyPtr != "0.86" {
			t.Fatalf("candidate confidence copy = %v, want carried value", copyPtr)
		}
		if copyPtr == got.UnderstandingConfidence {
			t.Fatalf("candidate copy aliases the event copy; the event copy must remain authoritative (DP-UE-D=C)")
		}
		*copyPtr = "mutated"
		if *got.UnderstandingConfidence != "0.86" {
			t.Fatalf("candidate copy mutation reached the event copy; event copy no longer authoritative (DP-UE-D=C)")
		}
	})

	t.Run("RAT-B4-2-5 Confidence Absence Persistence", func(t *testing.T) {
		got := resolve(t, testEventIDAbsentConfidence)
		if got.UnderstandingConfidence != nil {
			t.Fatalf("absent confidence fabricated across persistence: %q (ACM-3)", *got.UnderstandingConfidence)
		}
		if CandidateConfidenceCopy(got) != nil {
			t.Fatalf("absent confidence derived as carried; derivation fabricated confidence (ACM-3/ACM-5)")
		}
		// ACM-4: "0.0" is a carried, extremely low judgement — a distinct
		// state from Absent, and persistence must never collapse them.
		gotZero := resolve(t, testEventIDZeroConfidence)
		if gotZero.UnderstandingConfidence == nil || *gotZero.UnderstandingConfidence != "0.0" {
			t.Fatalf("zero-confidence carriage not preserved as Present: %+v (ACM-4)", gotZero.UnderstandingConfidence)
		}
	})

	t.Run("RAT-B4-2-6 Provider Equivalence", func(t *testing.T) {
		// Equivalence posture: the identical suite (RAT-B4-2-1..10) runs
		// unchanged against every certified provider via the umbrella
		// subtests; this subtest pins the provider-independent behaviour
		// contract that must hold on each of them.
		present, err := Query(h.primary, testEventID)
		if err != nil || !present {
			t.Fatalf("query persisted event = %v/%v, want true/nil", present, err)
		}
		present, err = Query(h.primary, "fa-understanding-event-absent-999")
		if err != nil || present {
			t.Fatalf("query unknown event = %v/%v, want false/nil", present, err)
		}
		_, err = Resolve(h.primary, "fa-understanding-event-absent-999")
		if err == nil || !store.IsET2(err) {
			t.Fatalf("resolve unknown event = %v, want ET-2 explicit degradation", err)
		}
		refs, err := Enumerate(h.primary)
		if err != nil {
			t.Fatalf("enumerate: %v", err)
		}
		seen := map[string]bool{}
		for _, ref := range refs {
			if ref.Class != ClassUnderstandingEvent {
				t.Fatalf("enumerated class = %q, want %q", ref.Class, ClassUnderstandingEvent)
			}
			seen[ref.ID] = true
		}
		if !reflect.DeepEqual(seen, fixtureIDs) {
			t.Fatalf("enumerated set = %v, want exactly the persisted fixtures", seen)
		}
	})

	t.Run("RAT-B4-2-7 Replay Input Completeness", func(t *testing.T) {
		got := resolve(t, testEventID)
		inputs, err := ReplayPrepare(got)
		if err != nil {
			t.Fatalf("replay prepare: %v", err)
		}
		if inputs.EventID != testEventID {
			t.Fatalf("replay event id = %q, want %q", inputs.EventID, testEventID)
		}
		if inputs.Attribution != fullAttribution {
			t.Fatalf("replay attribution incomplete: %+v", inputs.Attribution)
		}
		if inputs.DrivingPerspective != nil {
			t.Fatalf("replay driving perspective = %+v, want explicit None", inputs.DrivingPerspective)
		}
		if len(inputs.PerspectiveContributors) != 1 {
			t.Fatalf("replay perspective contributors = %d, want 1", len(inputs.PerspectiveContributors))
		}
		if len(inputs.LensChain) != 2 {
			t.Fatalf("replay lens chain = %d stages, want 2", len(inputs.LensChain))
		}
		for i, entry := range inputs.LensChain {
			if entry.Position != i || entry.Lens == "" || entry.Version == "" {
				t.Fatalf("replay lens chain stage %d not fully carried: %+v", i, entry)
			}
		}
		if inputs.LensChain[1].CompositionMode != "compound" || inputs.LensChain[1].FlowType != "Hybrid" {
			t.Fatalf("replay lens chain declared carriage not preserved: %+v", inputs.LensChain[1])
		}
		if inputs.InputStateReference == "" {
			t.Fatalf("replay input state reference empty")
		}
		for _, field := range []struct {
			name  string
			value map[string]any
		}{
			{"Reasoning Goal", inputs.ReasoningGoal},
			{"Understanding Strategy", inputs.UnderstandingStrategy},
			{"Understanding Provider", inputs.UnderstandingProvider},
			{"Determinism Profile", inputs.DeterminismProfile},
			{"Provenance", inputs.Provenance},
			{"Replay Metadata", inputs.ReplayMetadata},
		} {
			if len(field.value) == 0 {
				t.Fatalf("replay %s not carried", field.name)
			}
		}
		if len(inputs.SignalCarriage) != 1 {
			t.Fatalf("replay signal carriage = %d entries, want 1", len(inputs.SignalCarriage))
		}
		if !inputs.ConfidencePresent || inputs.UnderstandingConfidence != "0.86" {
			t.Fatalf("replay confidence carriage = present=%v value=%q, want present/0.86", inputs.ConfidencePresent, inputs.UnderstandingConfidence)
		}
		// ACM-6: absent confidence is a legitimate, replayable posture.
		gotAbsent := resolve(t, testEventIDAbsentConfidence)
		inputsAbsent, err := ReplayPrepare(gotAbsent)
		if err != nil {
			t.Fatalf("replay prepare absent-confidence event: %v", err)
		}
		if inputsAbsent.ConfidencePresent {
			t.Fatalf("absent confidence replayed as present (ACM-5)")
		}
		if inputsAbsent.UnderstandingConfidence != "" {
			t.Fatalf("absent confidence replayed with value %q (ACM-5)", inputsAbsent.UnderstandingConfidence)
		}
	})

	t.Run("RAT-B4-2-8 Placeholder Refusal", func(t *testing.T) {
		before, err := Enumerate(h.primary)
		if err != nil {
			t.Fatalf("enumerate before refusal: %v", err)
		}
		// Construction floor: no placeholder event can exist to persist.
		if _, err := NewEvent(PlaceholderIdentity); err == nil || !store.IsET1(err) {
			t.Fatalf("NewEvent placeholder = %v, want ET-1 typed refusal", err)
		}
		// Persist path: the construction floor refuses the placeholder before
		// any provider operation.
		ph := mustEvent(t)
		ph.Id = PlaceholderIdentity
		if _, err := Persist(h.primary, ph, registerRev); err == nil || !store.IsET1(err) {
			t.Fatalf("Persist placeholder = %v, want ET-1 typed refusal", err)
		}
		// Read paths: the identity-to-reference guard refuses addressing.
		if _, err := Resolve(h.primary, PlaceholderIdentity); err == nil || !store.IsET1(err) {
			t.Fatalf("Resolve placeholder = %v, want ET-1 typed refusal", err)
		}
		if _, err := Query(h.primary, PlaceholderIdentity); err == nil || !store.IsET1(err) {
			t.Fatalf("Query placeholder = %v, want ET-1 typed refusal", err)
		}
		after, err := Enumerate(h.primary)
		if err != nil {
			t.Fatalf("enumerate after refusal: %v", err)
		}
		if len(before) != len(after) {
			t.Fatalf("placeholder refusal persisted state: %d refs before, %d after", len(before), len(after))
		}
		for _, ref := range after {
			if ref.ID == PlaceholderIdentity {
				t.Fatalf("placeholder identity present in storage (DP-UE-E/DP-UE-F)")
			}
		}
	})

	t.Run("RAT-B4-2-9 Attribution Completeness", func(t *testing.T) {
		got := resolve(t, testEventID)
		roles := attributionRoles(got.Attribution)
		if roles != fullAttribution {
			t.Fatalf("attribution = %+v, want complete DP-ID-E set", roles)
		}
		if err := roles.Validate(); err != nil {
			t.Fatalf("resolved attribution fails DP-ID-E validation: %v", err)
		}
	})

	t.Run("RAT-B4-2-10 Round-Trip Fidelity", func(t *testing.T) {
		before, err := ReplayPrepare(e1)
		if err != nil {
			t.Fatalf("replay prepare construction-time event: %v", err)
		}
		after, err := ReplayPrepare(resolve(t, testEventID))
		if err != nil {
			t.Fatalf("replay prepare reloaded event: %v", err)
		}
		if !replayInputsEqual(before, after) {
			t.Fatalf("round-trip lost contract information: %+v vs %+v", before, after)
		}
	})
}

// TestRATB422ProviderEquivalence runs the full RAT-B4-2 persistence suite
// against each certified provider (RAT-B4-2-6). Identical assertions must
// pass unchanged across filesystem, SQLite and PostgreSQL.
func TestRATB422ProviderEquivalence(t *testing.T) {
	for _, name := range []string{"filesystem", "sqlite", "postgres"} {
		name := name
		t.Run(name, func(t *testing.T) {
			runRATB42Suite(t, openPersistenceHarness(t, name))
		})
	}
}

// normRefs normalises reference lists for round-trip comparison: nil and
// empty carriage are the same decoded value.
func normRefs(rs []gen.RecordReference) []gen.RecordReference {
	if len(rs) == 0 {
		return nil
	}
	return rs
}

// normSignals normalises signal carriage for round-trip comparison.
func normSignals(s []map[string]any) []map[string]any {
	if len(s) == 0 {
		return nil
	}
	return s
}

// normChain normalises lens chains for round-trip comparison.
func normChain(c []LensEntry) []LensEntry {
	if len(c) == 0 {
		return nil
	}
	return c
}

// chainOf decodes the carried Lens Chain records into lens entries.
func chainOf(records []map[string]any) []LensEntry {
	out := make([]LensEntry, 0, len(records))
	for _, record := range records {
		out = append(out, lensEntryOf(record))
	}
	return out
}

// normMap normalises mappings for round-trip comparison.
func normMap(m map[string]any) map[string]any {
	if len(m) == 0 {
		return nil
	}
	return m
}

// replayInputsEqual compares two replay-anchor projections field by field,
// treating nil and empty carriage as equal decoded values. Every ReplayInputs
// field participates: round-trip fidelity (RAT-B4-2-10) means no contract
// information is lost anywhere in the projection.
func replayInputsEqual(a, b ReplayInputs) bool {
	if a.EventID != b.EventID || a.Lifecycle != b.Lifecycle {
		return false
	}
	if a.Attribution != b.Attribution {
		return false
	}
	if !reflect.DeepEqual(a.DrivingPerspective, b.DrivingPerspective) {
		return false
	}
	if !reflect.DeepEqual(normRefs(a.PerspectiveContributors), normRefs(b.PerspectiveContributors)) {
		return false
	}
	if !reflect.DeepEqual(normChain(a.LensChain), normChain(b.LensChain)) {
		return false
	}
	if !reflect.DeepEqual(normRefs(a.InputKnowledge), normRefs(b.InputKnowledge)) {
		return false
	}
	if !reflect.DeepEqual(normRefs(a.ExternalContext), normRefs(b.ExternalContext)) {
		return false
	}
	if a.InputStateReference != b.InputStateReference {
		return false
	}
	for _, pair := range [][2]map[string]any{
		{normMap(a.ReasoningGoal), normMap(b.ReasoningGoal)},
		{normMap(a.UnderstandingStrategy), normMap(b.UnderstandingStrategy)},
		{normMap(a.UnderstandingProvider), normMap(b.UnderstandingProvider)},
		{normMap(a.DeterminismProfile), normMap(b.DeterminismProfile)},
		{normMap(a.ConflictRecord), normMap(b.ConflictRecord)},
		{normMap(a.Provenance), normMap(b.Provenance)},
		{normMap(a.ReplayMetadata), normMap(b.ReplayMetadata)},
		{normMap(a.Metadata), normMap(b.Metadata)},
	} {
		if !reflect.DeepEqual(pair[0], pair[1]) {
			return false
		}
	}
	if !reflect.DeepEqual(normSignals(a.SignalCarriage), normSignals(b.SignalCarriage)) {
		return false
	}
	if a.ConfidencePresent != b.ConfidencePresent {
		return false
	}
	if a.UnderstandingConfidence != b.UnderstandingConfidence {
		return false
	}
	if !reflect.DeepEqual(normRefs(a.CandidateOutputs), normRefs(b.CandidateOutputs)) {
		return false
	}
	if !reflect.DeepEqual(a.OutputEngram, b.OutputEngram) {
		return false
	}
	return true
}
