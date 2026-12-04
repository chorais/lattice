package understandingevent

import (
	"reflect"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/store"
)

// WS-B-2 M-B2-5 verification estate (event half). The replay/provenance
// surfaces were realised across WS-B-4 (M-B4-4/M-B4-5) and the attribution
// estate across WS-B-2 (M-B2-2..M-B2-4); this suite pins the M-B2-5 evidence
// requirements explicitly (ADDENDUM-03 verify-trace-prove, do-not-duplicate):
// attribution, perspective, lens, provider and determinism provenance
// survive Event → Persist → Reload → Replay exactly, with no invention,
// mutation or fabrication (invariants PI-1..PI-6, PI-8).

// provenanceEvent assembles a completed event carrying full interpretive
// provenance: declared driving perspective, perspective contributors and a
// two-stage lens chain.
func provenanceEvent(t *testing.T, id string) gen.UnderstandingEvent {
	t.Helper()
	e := mustEvent(t)
	e.Id = id
	e, err := WithDrivingPerspective(e, &gen.RecordReference{TargetClass: "FA-PERSPECTIVE", Identifier: "fa-perspective-driver"})
	if err != nil {
		t.Fatalf("driving perspective: %v", err)
	}
	ec, err := Complete(e)
	if err != nil {
		t.Fatalf("complete event %s: %v", id, err)
	}
	return ec
}

// runMB25ProvenanceSuite executes the M-B2-5 event-half golden-path suite
// against one certified provider.
func runMB25ProvenanceSuite(t *testing.T, h persistenceHarness) {
	t.Helper()

	const id = "fa-understanding-event-520"
	ec := provenanceEvent(t, id)
	if _, err := Persist(h.primary, ec, registerRev); err != nil {
		t.Fatalf("persist provenance event: %v", err)
	}

	reloaded := h.reload(t)
	got, err := Resolve(reloaded, id)
	if err != nil {
		t.Fatalf("resolve provenance event after reload: %v", err)
	}
	inputs, err := ReplayLoad(h.primary, id)
	if err != nil {
		t.Fatalf("replay load provenance event: %v", err)
	}

	// PI-8: identity stable across the chain; referenced by provenance,
	// never redefined by it.
	if inputs.EventID != id || got.Id != id {
		t.Fatalf("event identity not stable across replay: record %q replay %q", got.Id, inputs.EventID)
	}

	// RAT-B2-5 / ER-P1: event attribution equals replay attribution —
	// the recorded set, unchanged through Persist → Reload → ReplayLoad.
	if !reflect.DeepEqual(got.Attribution, fullAttribution.Record()) {
		t.Fatalf("persisted attribution drifted: %v", got.Attribution)
	}
	if !reflect.DeepEqual(inputs.Attribution.Record(), fullAttribution.Record()) {
		t.Fatalf("replay attribution = %v, want the recorded DP-ID-E set (RAT-B2-5)", inputs.Attribution.Record())
	}

	// RAT-B2-5A / ER-P2: perspective provenance survives Event → Replay
	// without loss — driving perspective and contributors replay exactly.
	if got.DrivingPerspective == nil || got.DrivingPerspective.Identifier != "fa-perspective-driver" {
		t.Fatalf("driving perspective lost across persistence: %v", got.DrivingPerspective)
	}
	if !reflect.DeepEqual(inputs.DrivingPerspective, got.DrivingPerspective) {
		t.Fatalf("replay driving perspective diverged (RAT-B2-5A): %v vs %v", inputs.DrivingPerspective, got.DrivingPerspective)
	}
	if !reflect.DeepEqual(inputs.PerspectiveContributors, got.PerspectiveContributors) {
		t.Fatalf("replay perspective contributors diverged (RAT-B2-5A): %v vs %v", inputs.PerspectiveContributors, got.PerspectiveContributors)
	}

	// RAT-B2-5B / ER-P3: lens provenance survives Event → Replay without
	// loss — chain, ordering, versions, flow types and composition mode.
	if len(inputs.LensChain) != len(fullLensChain) {
		t.Fatalf("replay lens chain length = %d, want %d (RAT-B2-5B)", len(inputs.LensChain), len(fullLensChain))
	}
	for i, entry := range inputs.LensChain {
		want := fullLensChain[i]
		if entry.Lens != want.Lens || entry.Version != want.Version || entry.Position != want.Position ||
			entry.FlowType != want.FlowType || entry.CompositionMode != want.CompositionMode {
			t.Fatalf("replay lens chain entry %d diverged (RAT-B2-5B): %+v vs %+v", i, entry, want)
		}
	}

	// Replay provenance retrieval: the auditor's view carries every provenance
	// element without executing the replay (DP-R3/DP-R4/DP-R5).
	prov := ReplayProvenanceOf(inputs)
	if !reflect.DeepEqual(prov.Attribution.Record(), fullAttribution.Record()) {
		t.Fatalf("replay provenance attribution diverged: %v", prov.Attribution.Record())
	}
	if !reflect.DeepEqual(prov.LensChain, inputs.LensChain) {
		t.Fatal("replay provenance lens chain diverged from the anchor")
	}
	wantFlows := []string{"Serial", "Hybrid"}
	if !reflect.DeepEqual(prov.FlowTypes, wantFlows) {
		t.Fatalf("replay provenance flow types = %v, want %v (DG-07 D5.2)", prov.FlowTypes, wantFlows)
	}
	if len(prov.Provider) == 0 || !reflect.DeepEqual(prov.Provider, inputs.UnderstandingProvider) {
		t.Fatalf("replay provenance provider surface diverged: %v", prov.Provider)
	}
	if len(prov.DeterminismProfile) == 0 || !reflect.DeepEqual(prov.DeterminismProfile, inputs.DeterminismProfile) {
		t.Fatalf("replay provenance determinism surface diverged: %v", prov.DeterminismProfile)
	}
	if prov.SignalSource != stimulus.SourceHistorical {
		t.Fatalf("replay provenance signal source = %q, want %q", prov.SignalSource, stimulus.SourceHistorical)
	}
	if !prov.ConfidencePresent || prov.UnderstandingConfidence != "0.86" {
		t.Fatalf("replay provenance confidence carriage diverged: present=%v value=%q", prov.ConfidencePresent, prov.UnderstandingConfidence)
	}
	// PI-1: the replay outcome is assigned only by replay execution (WS-D);
	// provenance retrieval never fabricates one.
	if prov.ReplayOutcome != "" {
		t.Fatalf("replay provenance fabricated an outcome %q; want empty (PI-1)", prov.ReplayOutcome)
	}

	// PI-4 / RAT-B2-5F-6: provenance is immutable once the RS-12 boundary
	// has passed — every rewrite path is a typed refusal, never a mutation.
	if _, err := WithAttribution(ec, Attribution{RequestedBy: "other", ExecutedBy: "other", ReviewedBy: "other", ApprovedBy: "other"}); err == nil || !store.IsET1(err) {
		t.Fatalf("post-completion attribution rewrite succeeded or is untyped: %v (RAT-B2-5F-6)", err)
	}
	if _, err := WithProvenance(ec, map[string]any{"class": "rewritten"}); err == nil || !store.IsET1(err) {
		t.Fatalf("post-completion provenance rewrite succeeded or is untyped: %v (RAT-B2-5F-6)", err)
	}
	if _, err := WithDrivingPerspective(ec, nil); err == nil || !store.IsET1(err) {
		t.Fatalf("post-completion perspective rewrite succeeded or is untyped: %v (RAT-B2-5F-6)", err)
	}
	if _, err := WithLensChain(ec, nil); err == nil || !store.IsET1(err) {
		t.Fatalf("post-completion lens-chain rewrite succeeded or is untyped: %v (RAT-B2-5F-6)", err)
	}

	// Reconstruct separates the deterministic surface (order-verified lens
	// chain) from the non-deterministic provider surface (DP-R4).
	ctx, err := Reconstruct(inputs)
	if err != nil {
		t.Fatalf("reconstruct replay context: %v", err)
	}
	if !reflect.DeepEqual(ctx.LensChain, inputs.LensChain) {
		t.Fatal("reconstructed lens chain diverges from the anchor")
	}
	if !reflect.DeepEqual(ctx.Provider, inputs.UnderstandingProvider) {
		t.Fatal("reconstructed provider surface diverges from the anchor")
	}
}

// TestMB25ProvenanceEquivalence runs the M-B2-5 event-half golden suite
// against each certified provider.
func TestMB25ProvenanceEquivalence(t *testing.T) {
	for _, name := range []string{"filesystem", "sqlite", "postgres"} {
		name := name
		t.Run(name, func(t *testing.T) {
			runMB25ProvenanceSuite(t, openPersistenceHarness(t, name))
		})
	}
}

// TestMB25ProvenanceDarkPaths pins the M-B2-5 dark-path and failure
// postures at the event runtime (RAT-B2-5D-1..4, RAT-B2-5F-1..6): missing
// provenance refused, corrupt provenance aborted, fabricated attribution
// refused — and the explicit-None perspective posture survives replay
// without fabrication.
func TestMB25ProvenanceDarkPaths(t *testing.T) {
	h := openPersistenceHarness(t, "filesystem")

	// RAT-B2-5D-1 (no provenance fabrication): a driving perspective that is
	// explicitly absent replays as explicitly absent — the runtime never
	// fabricates a perspective reference to fill the gap.
	noneEvent := func(t *testing.T, id string) gen.UnderstandingEvent {
		t.Helper()
		e := mustEvent(t)
		e.Id = id
		ec, err := Complete(e)
		if err != nil {
			t.Fatalf("complete explicit-none event: %v", err)
		}
		return ec
	}(t, "fa-understanding-event-521")
	if _, err := Persist(h.primary, noneEvent, registerRev); err != nil {
		t.Fatalf("persist explicit-none event: %v", err)
	}
	noneInputs, err := ReplayLoad(h.primary, "fa-understanding-event-521")
	if err != nil {
		t.Fatalf("replay load explicit-none event: %v", err)
	}
	if noneInputs.DrivingPerspective != nil {
		t.Fatalf("explicit-None perspective fabricated into %v during replay (PI-1)", noneInputs.DrivingPerspective)
	}

	// RAT-B2-5D-2 (missing lens provenance → replay fails honestly): a lens
	// chain entry missing its lens identity or version is refused typed at
	// replay preparation — no fabricated substitution.
	corruptChain := provenanceEvent(t, "fa-understanding-event-522")
	corruptChain.LensChain[0]["lens"] = ""
	if _, err := ReplayPrepare(corruptChain); err == nil || !store.IsET1(err) {
		t.Fatalf("replay with lens identity missing succeeded or is untyped: %v (RAT-B2-5D-2)", err)
	}
	corruptVersion := provenanceEvent(t, "fa-understanding-event-523")
	corruptVersion.LensChain[0]["version"] = ""
	if _, err := ReplayPrepare(corruptVersion); err == nil || !store.IsET1(err) {
		t.Fatalf("replay with lens version missing succeeded or is untyped: %v (RAT-B2-5D-2; DP-L10 provenance)", err)
	}
	// Corrupt stage ordering: preparation accepts the entry but
	// reconstruction aborts honestly — positions must be contiguous 0..n-1.
	corruptOrder := provenanceEvent(t, "fa-understanding-event-524")
	corruptOrder.LensChain[0]["position"] = 5
	orderInputs, err := ReplayPrepare(corruptOrder)
	if err != nil {
		t.Fatalf("replay prepare with reordered stage: %v", err)
	}
	if _, err := Reconstruct(orderInputs); err == nil || !store.IsET1(err) {
		t.Fatalf("reconstruction with non-contiguous stage ordering succeeded or is untyped: %v (RAT-B2-5F-2; DP-R4)", err)
	}

	// RAT-B2-5D-3 (missing provider identity → attribution validation
	// fails): the construction floor refuses an event without provider
	// carriage, so an unprovenanced record can never reach replay.
	noProvider := mustEvent(t)
	noProvider.UnderstandingProvider = nil
	if err := ValidateConstruction(noProvider); err == nil || !store.IsET1(err) {
		t.Fatalf("construction without provider identity succeeded or is untyped: %v (RAT-B2-5D-3)", err)
	}

	// RAT-B2-5D-4 (missing determinism profile → replay preparation
	// refused): the construction floor refuses an event without determinism
	// carriage, refusing replay preparation upstream.
	noProfile := mustEvent(t)
	noProfile.DeterminismProfile = nil
	if err := ValidateConstruction(noProfile); err == nil || !store.IsET1(err) {
		t.Fatalf("construction without determinism profile succeeded or is untyped: %v (RAT-B2-5D-4)", err)
	}

	// RAT-B2-5F-1 (conflicting attribution): a competing attribution set is
	// refused typed — the conflict is disclosed, never silently reconciled.
	ec := provenanceEvent(t, "fa-understanding-event-525")
	if _, err := WithAttribution(ec, fullAttribution); err == nil || !store.IsET1(err) {
		t.Fatalf("competing attribution accepted or untyped: %v (RAT-B2-5F-1)", err)
	}

	// RAT-B2-5F-4 (identity mismatch → typed refusal, replay halted):
	// replay of an unknown identity refuses; the retired placeholder
	// identity refuses typed.
	if _, err := ReplayLoad(h.primary, "fa-understanding-event-777-missing"); err == nil {
		t.Fatal("replay of unknown identity succeeded (RAT-B2-5F-4)")
	}
	_, err = ReplayLoad(h.primary, PlaceholderIdentity)
	if err == nil || !store.IsET1(err) {
		t.Fatalf("replay of the retired placeholder succeeded or is untyped: %v (RAT-B2-5F-4)", err)
	}

	// RAT-B2-5F-5 (provenance fabrication refusal): replay preparation with
	// an incomplete (fabricated) attribution set is refused — the recorded
	// DP-ID-E set is the only acceptable carriage.
	fabricated := provenanceEvent(t, "fa-understanding-event-526")
	fabricated.Attribution = map[string]any{"Requested By": "requested-by-principal"}
	if _, err := ReplayPrepare(fabricated); err == nil || !store.IsET1(err) {
		t.Fatalf("replay with fabricated attribution succeeded or is untyped: %v (RAT-B2-5F-5)", err)
	}
}

// TestMB25ProvenanceIntegrity pins the negative-verification posture
// (ADDENDUM-04 checklist): provider and determinism values remain
// provenance-only within the replay provenance surface — they can never
// leak into authority carriage (PI-5/PI-6).
func TestMB25ProvenanceIntegrity(t *testing.T) {
	h := openPersistenceHarness(t, "filesystem")
	const id = "fa-understanding-event-527"
	ec := provenanceEvent(t, id)
	if _, err := Persist(h.primary, ec, registerRev); err != nil {
		t.Fatalf("persist provenance event: %v", err)
	}
	inputs, err := ReplayLoad(h.primary, id)
	if err != nil {
		t.Fatalf("replay load provenance event: %v", err)
	}
	prov := ReplayProvenanceOf(inputs)

	// PI-5/PI-6: the replay provenance surface has no authority field at
	// all — provider and determinism values appear only in their own
	// provenance surfaces, never as governance carriage.
	if len(prov.Provider) == 0 || len(prov.DeterminismProfile) == 0 {
		t.Fatal("replay provenance lost provider or determinism carriage")
	}
	// The provenance struct carries no authority surface by construction:
	// its exported fields are identity, lifecycle, attribution, lens chain,
	// flow types, provider, determinism profile, signal lineage, confidence
	// and the unassigned replay outcome. Assert the attribution roles are
	// the only governance-adjacent carriage and they are the recorded set.
	if got := prov.Attribution.Record()["Approved By"]; got != "owning-system" {
		t.Fatalf("replay provenance attribution governance role drifted: %v", prov.Attribution.Record())
	}
}
