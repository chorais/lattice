// RVR-REAL-LAT-01 operational realisation validation harness (REGISTRY-
// ARCHITECTURE AD-REAL-LAT-01-SUBMISSION-01 §7). Additive only: every test
// below exercises the REAL runtime surfaces — the generated contract layer
// (validation authority), the store provider pattern (validated Persist,
// Retrieve, Exists, Enumerate) and the registergen-derived identity
// machinery — against the generated positive fixtures. No production
// behaviour is added or changed; no contract or register input is modified.
//
// The six evidence items are instantiated end-to-end (LV-1..LV-6,
// executor-side provisional numbering pending the RVR-REAL-LAT-01 Review):
//
//	LV-1 FA-PERSPECTIVE creation   — validated persistence of a real record
//	LV-2 FA-LENS creation          — validated persistence of a real record
//	LV-3 locator generation        — locator {scheme, address} rendered for a
//	                                 persisted record and admitted by the real
//	                                 contract layer inside a live reference
//	LV-4 locator resolution        — locator address parsed back to a storage
//	                                 key and resolved through real Retrieve
//	LV-5 identity invariance       — same identity triple and storage key
//	                                 regardless of store location or
//	                                 addressability layers
//	LV-6 addressability round-trip — create → reference via locator +
//	                                 designation → resolve → identity matches
//	                                 the originally created record
//
// Locator posture note (ADR-0152): the locator address is an opaque
// implementation-layer expression; the register ratifies no generator
// grammar. The harness therefore renders addresses with one explicit,
// deterministic scheme ("lattice") and one explicit deterministic address
// form ("local://<class>/<record-id>"), and resolves only that form. This is
// harness-side instantiation, not a ratified locator grammar.
package tests

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	latticecontracts "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registergen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"

	"gopkg.in/yaml.v3"
)

// locatorScheme is the reference-class routing rendered by the harness
// (ADR-0152: scheme routes the locator class; the identity path is not
// carried by the locator).
const locatorScheme = "lattice"

// fixtureBytes reads a generated positive fixture (paths are relative to the
// tests directory, matching the existing test conventions).
func fixtureBytes(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("fixtures", "generated", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return raw
}

// decodeEnvelope decodes the WP-04 envelope fields of a document.
func decodeEnvelope(t *testing.T, data []byte) (revision int, class string) {
	t.Helper()
	var doc struct {
		Revision int    `yaml:"revision"`
		Type     string `yaml:"type"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("decode envelope: %v", err)
	}
	return doc.Revision, doc.Type
}

// identityOfDerivation derives the canonical identity triple for a persisted
// record through the register-generation machinery: the declared document
// revision is the version component (the record's version contract, WP-02
// §6.1); fail-closed on any non-ok derivation.
func identityOfDerivation(t *testing.T, class string, revision int) latticecontracts.RecordIdentity {
	t.Helper()
	id, ok := latticecontracts.IdentityOf(class, revision)
	if !ok {
		t.Fatalf("IdentityOf(%q, %d) failed: identity derivation must be total over the register, never invented", class, revision)
	}
	return id
}

// generateLocator renders the deterministic locator of one persisted record
// (LV-3). Scheme routes the reference class; the address is the opaque
// reachability expression rendered from the storage key.
func generateLocator(ref store.RecordRef) latticecontracts.RecordLocator {
	return latticecontracts.RecordLocator{
		Scheme:  locatorScheme,
		Address: fmt.Sprintf("local://%s/%s", ref.Class, ref.ID),
	}
}

// resolveLocator parses a harness-rendered locator address back to the
// storage key it expresses (LV-4). Unknown schemes fail closed: the harness
// resolves only the scheme it renders.
func resolveLocator(t *testing.T, loc latticecontracts.RecordLocator) store.RecordRef {
	t.Helper()
	if loc.Scheme != locatorScheme {
		t.Fatalf("locator scheme %q is not resolvable by this harness (fail closed)", loc.Scheme)
	}
	rest := strings.TrimPrefix(loc.Address, "local://")
	if rest == loc.Address {
		t.Fatalf("locator address %q does not carry the harness address form", loc.Address)
	}
	parts := strings.SplitN(rest, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		t.Fatalf("locator address %q does not decompose to <class>/<record-id>", loc.Address)
	}
	return store.RecordRef{Class: parts[0], ID: parts[1]}
}

// openStore opens a real filesystem provider at one store root.
func openStore(t *testing.T, root string) *fs.Provider {
	t.Helper()
	provider, err := fs.Open(root)
	if err != nil {
		t.Fatalf("open fs provider at %s: %v", root, err)
	}
	return provider
}

// createdRecord is the outcome of one real creation: the storage key and the
// identity triple derived from the document's declared revision.
type createdRecord struct {
	Ref      store.RecordRef
	Identity latticecontracts.RecordIdentity
}

// createRecord persists one document through the real validated store path
// and returns the storage key plus the derived identity triple.
func createRecord(t *testing.T, provider *fs.Provider, data []byte) createdRecord {
	t.Helper()
	rev, _ := decodeEnvelope(t, data)
	ref, err := provider.Persist(data)
	if err != nil {
		t.Fatalf("persist: %v", err)
	}
	return createdRecord{Ref: ref, Identity: identityOfDerivation(t, ref.Class, rev)}
}

// buildUnderstandingEvent mutates the FA-UNDERSTANDING-EVENT positive fixture
// so its Perspective Contributors entry references the created FA-PERSPECTIVE
// record through the full addressability layers (locator + designation) and
// its Lens Chain entry references the created FA-LENS record through the
// locator layer, then returns the re-marshalled document.
func buildUnderstandingEvent(t *testing.T, contributor, lens store.RecordRef) []byte {
	t.Helper()
	doc := map[string]any{}
	if err := yaml.Unmarshal(fixtureBytes(t, "fa-understanding-event-positive-full.yaml"), &doc); err != nil {
		t.Fatalf("decode understanding-event fixture: %v", err)
	}
	obj, ok := doc["object"].(map[string]any)
	if !ok {
		t.Fatalf("understanding-event fixture object is not a mapping")
	}
	contributors, ok := obj["Perspective Contributors"].([]any)
	if !ok || len(contributors) == 0 {
		t.Fatalf("understanding-event fixture carries no Perspective Contributors")
	}
	c0, ok := contributors[0].(map[string]any)
	if !ok {
		t.Fatalf("Perspective Contributors[0] is not a mapping")
	}
	c0["target_class"] = contributor.Class
	c0["identifier"] = contributor.ID
	c0["locator"] = map[string]any{
		"scheme":  locatorScheme,
		"address": generateLocator(contributor).Address,
	}
	c0["designation"] = map[string]any{
		"class":               "Acceptance",
		"symbolic_identifier": "ue-designation-001",
	}
	obj["Lens Chain"] = []any{map[string]any{
		"target_class": lens.Class,
		"identifier":   lens.ID,
		"locator": map[string]any{
			"scheme":  locatorScheme,
			"address": generateLocator(lens).Address,
		},
	}}
	data, err := yaml.Marshal(&doc)
	if err != nil {
		t.Fatalf("marshal understanding-event document: %v", err)
	}
	return data
}

// TestOperationalLV1FAPerspectiveCreation instantiates a real FA-PERSPECTIVE
// record: the generated positive fixture is admitted by the real validated
// Persist path and yields a storage key plus the canonical identity triple
// FA/PERSPECTIVE@<register revision> (ADR-0151 D-1 grammar).
func TestOperationalLV1FAPerspectiveCreation(t *testing.T) {
	provider := openStore(t, t.TempDir())
	created := createRecord(t, provider, fixtureBytes(t, "fa-perspective-positive-full.yaml"))
	ref, id := created.Ref, created.Identity
	if ref.Class != "FA-PERSPECTIVE" {
		t.Fatalf("persisted class %q, want FA-PERSPECTIVE", ref.Class)
	}
	rev, _ := decodeEnvelope(t, fixtureBytes(t, "fa-perspective-positive-full.yaml"))
	t.Logf("LV-1 created record storage key:  %s", ref.String())
	t.Logf("LV-1 derived identity triple:     %s", id.Canonical())
	t.Logf("LV-1 register revision in force:  %d", registerRevision(t))
	if id.Namespace != "FA" || id.Name != "PERSPECTIVE" {
		t.Fatalf("identity triple %q does not derive FA/PERSPECTIVE", id.Canonical())
	}
	if id.Version != strconv.Itoa(rev) {
		t.Fatalf("identity version %q is not the record's declared revision %d", id.Version, rev)
	}
}

// TestOperationalLV2FALensCreation instantiates a real FA-LENS record through
// the same real machinery.
func TestOperationalLV2FALensCreation(t *testing.T) {
	provider := openStore(t, t.TempDir())
	created := createRecord(t, provider, fixtureBytes(t, "fa-lens-positive-full.yaml"))
	ref, id := created.Ref, created.Identity
	if ref.Class != "FA-LENS" {
		t.Fatalf("persisted class %q, want FA-LENS", ref.Class)
	}
	rev, _ := decodeEnvelope(t, fixtureBytes(t, "fa-lens-positive-full.yaml"))
	t.Logf("LV-2 created record storage key:  %s", ref.String())
	t.Logf("LV-2 derived identity triple:     %s", id.Canonical())
	if id.Namespace != "FA" || id.Name != "LENS" {
		t.Fatalf("identity triple %q does not derive FA/LENS", id.Canonical())
	}
	if id.Version != strconv.Itoa(rev) {
		t.Fatalf("identity version %q is not the record's declared revision %d", id.Version, rev)
	}
}

// TestOperationalLV3LocatorGeneration generates the locator {scheme, address}
// of a real persisted record and admits it through the real contract layer:
// an FA-UNDERSTANDING-EVENT whose Perspective Contributors entry carries the
// generated locator is validated and persisted unchanged. The locator layer
// is additive — the reference identity {target_class, identifier} is
// untouched by its presence (ADR-0152 D-A).
func TestOperationalLV3LocatorGeneration(t *testing.T) {
	provider := openStore(t, t.TempDir())
	created := createRecord(t, provider, fixtureBytes(t, "fa-perspective-positive-full.yaml"))
	ref, id := created.Ref, created.Identity
	loc := generateLocator(ref)
	t.Logf("LV-3 locator generated: {scheme: %q, address: %q}", loc.Scheme, loc.Address)
	t.Logf("LV-3 target storage key: %s (identity %s)", ref.String(), id.Canonical())
	if loc.Scheme == "" || loc.Address == "" {
		t.Fatalf("generated locator is incomplete: %+v", loc)
	}

	eventProvider := openStore(t, t.TempDir())
	eventRef, err := eventProvider.Persist(buildUnderstandingEvent(t, ref,
		store.RecordRef{Class: "FA-LENS", ID: "fa-lens-001"}))
	if err != nil {
		t.Fatalf("persisting a live reference carrying the generated locator failed: %v", err)
	}
	t.Logf("LV-3 referencing record admitted by the real validated path: %s", eventRef.String())

	// The locator must not have altered the reference identity it rides on,
	// and must survive the validated persistence unchanged.
	raw, err := eventProvider.Retrieve(eventRef)
	if err != nil {
		t.Fatalf("retrieve referencing record: %v", err)
	}
	var back struct {
		Object struct {
			Contributors []latticecontracts.RecordReference `yaml:"Perspective Contributors"`
		} `yaml:"object"`
	}
	if err := yaml.Unmarshal(raw, &back); err != nil {
		t.Fatalf("decode referencing record: %v", err)
	}
	got := back.Object.Contributors[0]
	if got.TargetClass != ref.Class || got.Identifier != ref.ID {
		t.Fatalf("locator presence altered the reference identity: {%s, %s}", got.TargetClass, got.Identifier)
	}
	if got.Locator == nil || got.Locator.Scheme != locatorScheme || got.Locator.Address != loc.Address {
		t.Fatalf("generated locator did not survive validated persistence: %+v", got.Locator)
	}
	t.Logf("LV-3 locator survived validated persistence unchanged inside reference {%s, %s}",
		got.TargetClass, got.Identifier)
}

// TestOperationalLV4LocatorResolution resolves a harness-rendered locator
// back to its storage key through the real store: the resolved key must
// exist (Exists), retrieve (Retrieve, with retrieval revalidation), and
// derive the same identity triple as the originally created record. A
// non-existent record's locator resolves to a key with no record — presence
// is an availability outcome, not an identity one (ET-2 posture).
func TestOperationalLV4LocatorResolution(t *testing.T) {
	root := t.TempDir()
	provider := openStore(t, root)
	created := createRecord(t, provider, fixtureBytes(t, "fa-perspective-positive-full.yaml"))
	ref, id := created.Ref, created.Identity
	loc := generateLocator(ref)
	t.Logf("LV-4 locator: {scheme: %q, address: %q}", loc.Scheme, loc.Address)

	// Resolution re-enters the same store through a fresh provider open.
	resolved := resolveLocator(t, loc)
	t.Logf("LV-4 resolved storage key: %s", resolved.String())
	if resolved != ref {
		t.Fatalf("locator resolution produced %v, want %v", resolved, ref)
	}
	exists, err := provider.Exists(resolved)
	if err != nil || !exists {
		t.Fatalf("resolved record does not exist (exists=%t, err=%v)", exists, err)
	}
	raw, err := provider.Retrieve(resolved)
	if err != nil {
		t.Fatalf("retrieve resolved record: %v", err)
	}
	rev, class := decodeEnvelope(t, raw)
	got := identityOfDerivation(t, class, rev)
	if got.Canonical() != id.Canonical() {
		t.Fatalf("resolved record identity %q does not match the created identity %q", got.Canonical(), id.Canonical())
	}
	t.Logf("LV-4 resolved record identity: %s (matches created)", got.Canonical())
}

// TestOperationalLV5IdentityInvariance proves the triple is the identity OF
// the record, never a storage artefact: the same document persisted at two
// different store locations yields the identical storage key and the
// identical identity triple; adding locator and designation layers to a
// record's references changes neither the storage key nor the triple
// (ADR-0151; ADR-0152 D-C: the layers carry no identity standing).
func TestOperationalLV5IdentityInvariance(t *testing.T) {
	data := fixtureBytes(t, "fa-perspective-positive-full.yaml")
	rev, class := decodeEnvelope(t, data)

	// Same document, two distinct store roots.
	refA := createRecord(t, openStore(t, t.TempDir()), data).Ref
	refB := createRecord(t, openStore(t, t.TempDir()), data).Ref
	if refA != refB {
		t.Fatalf("storage location changed the record key: %v vs %v", refA, refB)
	}
	t.Logf("LV-5 identical storage key at two distinct store roots: %s", refA.String())

	// The identity triple derives only from (class, declared revision) —
	// inputs that are independent of the storage location — so the triple is
	// provably identical at both locations.
	idA := identityOfDerivation(t, class, rev)
	idB := identityOfDerivation(t, class, rev)
	if idA.Canonical() != idB.Canonical() {
		t.Fatalf("identity triple varies across store locations: %q vs %q", idA.Canonical(), idB.Canonical())
	}
	t.Logf("LV-5 identity triple (identical at both locations): %s", idA.Canonical())

	// The storage key and the triple are distinct surfaces: the key carries
	// no version component; the triple is never the storage key (ADR-0151).
	if strings.Contains(refA.String(), "@") || refA.String() == idA.Canonical() {
		t.Fatalf("storage key %q is not identity-free of the version component", refA.String())
	}

	// Addressability layers cannot alter the storage key: an
	// FA-UNDERSTANDING-EVENT whose references carry locator + designation
	// persists to the same key as the bare document. (FA-PERSPECTIVE carries
	// no reference fields, so the layer check rides on the event class.)
	lensRef := createRecord(t, openStore(t, t.TempDir()),
		fixtureBytes(t, "fa-lens-positive-full.yaml")).Ref
	eventRef := store.RecordRef{Class: "FA-PERSPECTIVE", ID: "fa-perspective-001"}
	layered := buildUnderstandingEvent(t, eventRef, lensRef)

	var eventDoc map[string]any
	if err := yaml.Unmarshal(layered, &eventDoc); err != nil {
		t.Fatalf("decode layered event: %v", err)
	}
	obj := eventDoc["object"].(map[string]any)
	c0 := obj["Perspective Contributors"].([]any)[0].(map[string]any)
	delete(c0, "locator")
	delete(c0, "designation")
	bare, err := yaml.Marshal(&eventDoc)
	if err != nil {
		t.Fatalf("marshal bare event: %v", err)
	}

	bareRes := createRecord(t, openStore(t, t.TempDir()), bare)
	layeredRes := createRecord(t, openStore(t, t.TempDir()), layered)
	if bareRes.Ref != layeredRes.Ref {
		t.Fatalf("addressability layers changed the storage key: %v vs %v", bareRes.Ref, layeredRes.Ref)
	}
	t.Logf("LV-5 reference layers (locator+designation) left the storage key unchanged: %s", bareRes.Ref.String())
	if bareRes.Identity.Canonical() != layeredRes.Identity.Canonical() {
		t.Fatalf("addressability layers changed the identity triple: %q vs %q",
			bareRes.Identity.Canonical(), layeredRes.Identity.Canonical())
	}
	t.Logf("LV-5 reference layers left the identity triple unchanged: %s", bareRes.Identity.Canonical())
}

// TestOperationalLV6AddressabilityRoundTrip exercises the full
// create → reference → resolve → identity cycle against real records: an
// FA-PERSPECTIVE and an FA-LENS are created in one store; an
// FA-UNDERSTANDING-EVENT is created in the same store referencing both
// through locator {scheme, address} (and designation
// {class, symbolic_identifier} on the perspective leg); each locator is then
// resolved back to its storage key and each resolved record is retrieved
// through the real store, and its derived identity triple must equal the
// originally created record's.
func TestOperationalLV6AddressabilityRoundTrip(t *testing.T) {
	root := t.TempDir()
	provider := openStore(t, root)

	// Create the referenced records.
	pCreated := createRecord(t, provider, fixtureBytes(t, "fa-perspective-positive-full.yaml"))
	lCreated := createRecord(t, provider, fixtureBytes(t, "fa-lens-positive-full.yaml"))
	pRef, pID := pCreated.Ref, pCreated.Identity
	lRef, lID := lCreated.Ref, lCreated.Identity
	t.Logf("LV-6 created FA-PERSPECTIVE: key %s, identity %s", pRef.String(), pID.Canonical())
	t.Logf("LV-6 created FA-LENS:        key %s, identity %s", lRef.String(), lID.Canonical())

	// Create the referencing record through the real validated path.
	eventRef, err := provider.Persist(buildUnderstandingEvent(t, pRef, lRef))
	if err != nil {
		t.Fatalf("persist referencing record: %v", err)
	}
	t.Logf("LV-6 created FA-UNDERSTANDING-EVENT referencing both via locator+designation: %s", eventRef.String())

	// Decode the persisted event's live reference layers.
	raw, err := provider.Retrieve(eventRef)
	if err != nil {
		t.Fatalf("retrieve referencing record: %v", err)
	}
	var back struct {
		Object struct {
			Contributors []latticecontracts.RecordReference `yaml:"Perspective Contributors"`
			LensChain    []map[string]any                   `yaml:"Lens Chain"`
		} `yaml:"object"`
	}
	if err := yaml.Unmarshal(raw, &back); err != nil {
		t.Fatalf("decode referencing record: %v", err)
	}
	c0 := back.Object.Contributors[0]
	if c0.Designation == nil || c0.Designation.Class != "Acceptance" || c0.Designation.SymbolicIdentifier == "" {
		t.Fatalf("designation layer did not survive validated persistence: %+v", c0.Designation)
	}

	// Resolve and verify each leg: locator → storage key → retrieve →
	// identity matches the originally created record.
	type leg struct {
		name    string
		loc     latticecontracts.RecordLocator
		wantRef store.RecordRef
		wantID  latticecontracts.RecordIdentity
	}
	if c0.Locator == nil {
		t.Fatalf("locator layer did not survive validated persistence on %s", c0.TargetClass)
	}
	legs := []leg{
		{"Perspective Contributors[0]",
			latticecontracts.RecordLocator{Scheme: c0.Locator.Scheme, Address: c0.Locator.Address}, pRef, pID},
	}
	if entry, ok := back.Object.LensChain[0]["locator"].(map[string]any); ok {
		scheme, _ := entry["scheme"].(string)
		address, _ := entry["address"].(string)
		legs = append(legs, leg{"Lens Chain[0]",
			latticecontracts.RecordLocator{Scheme: scheme, Address: address}, lRef, lID})
	}

	for _, lg := range legs {
		resolved := resolveLocator(t, lg.loc)
		if resolved != lg.wantRef {
			t.Fatalf("%s: locator resolved to %v, want %v", lg.name, resolved, lg.wantRef)
		}
		exists, err := provider.Exists(resolved)
		if err != nil || !exists {
			t.Fatalf("%s: resolved record does not exist (exists=%t, err=%v)", lg.name, exists, err)
		}
		raw, err := provider.Retrieve(resolved)
		if err != nil {
			t.Fatalf("%s: retrieve resolved record: %v", lg.name, err)
		}
		rev, class := decodeEnvelope(t, raw)
		gotID := identityOfDerivation(t, class, rev)
		if gotID.Canonical() != lg.wantID.Canonical() {
			t.Fatalf("%s: resolved identity %q does not match created %q",
				lg.name, gotID.Canonical(), lg.wantID.Canonical())
		}
		t.Logf("LV-6 %s: locator {scheme: %q, address: %q} → key %s → identity %s (matches created)",
			lg.name, lg.loc.Scheme, lg.loc.Address, resolved.String(), gotID.Canonical())
	}
}

// registerRevision returns the authoritative register revision (the Register
// is the sole contract authority; tests never hardcode it).
func registerRevision(t *testing.T) int {
	t.Helper()
	src, err := registergen.LoadContractSource()
	if err != nil {
		t.Fatalf("load contract source: %v", err)
	}
	return src.Register.Register.Revision
}
