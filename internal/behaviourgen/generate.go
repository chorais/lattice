// Package behaviourgen is the ECOS-F:5:1 mechanical behavioural-corpus
// generator (chartered work unit ECOS-F:5:1 S-6; ECOS-F:5:0 D-5 corpus
// extension strategy).
//
// The generator produces the behavioural fixture corpus at
// tests/fixtures/generated/behaviour/ plus its own single index
// (behaviour/index_gen.yaml). The corpus lives in a subdirectory of the
// layer-1 generated-fixture directory so the CP-1 regeneration gate
// (registergen.Verify) — which skips directories — remains byte-identical
// and layer-1 outputs are untouched (ECOS-F:5:0 D-5 GE-3 add-only
// discipline; IN-1 single-index-per-corpus resolution).
//
// Discipline preserved by construction:
//
//	RE-1  fixtures are register-shaped: each is a mutated copy of the
//	      class's layer-1 positive fixture, located mechanically by its
//	      declared type;
//	RE-2  provenance binding: every artefact carries its generator
//	      identity, source posture and exercised surface;
//	RE-3  expectations are fixture-declared (l1_expected / expected),
//	      never executable assertions;
//	RE-4  ghost and untyped-reference behaviour is evaluation-only
//	      (OBS-V-01-D posture): no fixture asserts a governance outcome;
//	GE-1  generation is mechanical — no hand-written fixture content;
//	GE-2  generation is deterministic: identical register state renders
//	      byte-identical artefacts, no timestamps;
//	GE-3  add-only: existing layer-1 fixtures and indexes are never
//	      modified;
//	GE-4  direct-test discipline (DI-4 / charter C-9): the generator
//	      touches neither internal/contract/gen nor internal/store, so
//	      no direct-test obligation is triggered.
package behaviourgen

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/chorais/lattice/internal/registergen"
)

// CorpusDir is the behavioural corpus directory, relative to the repository
// root.
const CorpusDir = "tests/fixtures/generated/behaviour"

// IndexFile is the behavioural corpus index, relative to CorpusDir.
const IndexFile = "index_gen.yaml"

// edit is one deterministic textual mutation applied to the source positive
// fixture. With all=true every occurrence is replaced (the count is still
// asserted: zero occurrences fails generation).
type edit struct {
	old string
	new string
	all bool
}

// fixtureSpec declaratively defines one behavioural fixture.
type fixtureSpec struct {
	file  string
	class string
	// surface is the engine rule identity the fixture exercises.
	surface string
	edits   []edit
	// l1 is the declared layer-1 posture: accepted or rejected.
	l1 string
	// expected is the declared layer-2 headline: pass, violation,
	// observation, not-evaluable or fail-closed.
	expected string
	// viewRule names the declared corpus view for deterministic evaluation:
	// none, empty, a fixture file, or a comma-separated set of fixture
	// files.
	viewRule string
	// runtime fields (ECOS-F:5:4 S-2 corpus expansion): the declared
	// behaviour-runtime action exercised against the fixture, its
	// deterministic parameters and the declared runtime headline (held,
	// held-proposal, violation, fail-closed). An empty runtimeAction means
	// the fixture is evaluation-only (no runtime surface declared).
	runtimeAction   string
	runtimeParams   map[string]string
	runtimeExpected string
	note            string
}

// fixtures is the authoritative behavioural corpus specification. Order is
// deterministic (render order = declaration order).
var fixtures = []fixtureSpec{
	{
		file:     "fb-governance-routed-positive.yaml",
		class:    "FB-GOVERNANCE-RECORDS",
		edits:    []edit{{old: "Roles: []", new: "Roles:\n    - role: Knowledge Curator"}},
		l1:       "accepted",
		expected: "pass",
		surface:  "OBS-4:3-C",
		viewRule: "none",
		note:     "routed positive: OBS-4:3-C element semantics (mapping element recording a ratified closed-set member) and TemporalInstant positive on one record",
	},
	{
		file:     "fb-governance-temporal-negative.yaml",
		class:    "FB-GOVERNANCE-RECORDS",
		edits:    []edit{{old: "Act Recorded At: 2026-01-01T00:00:00Z", new: "Act Recorded At: yesterday"}},
		l1:       "accepted",
		expected: "violation",
		surface:  "TEMPORAL-INSTANT",
		viewRule: "none",
		note:     "TemporalInstant routed obligation negative: an ambiguously anchored time value is a layer-2 violation; layer-1 carriage is unchanged",
	},
	{
		file:     "fb-governance-closed-set-negative.yaml",
		class:    "FB-GOVERNANCE-RECORDS",
		edits:    []edit{{old: "Roles: []", new: "Roles:\n    - Unknown Role: bogus"}},
		l1:       "accepted",
		expected: "violation",
		surface:  "OBS-4:3-C",
		viewRule: "none",
		note:     "OBS-4:3-C negative: a mapping element recording a non-member value violates the ratified closed set; layer-1 checks sequence shape only",
	},
	{
		file:            "fa-relationship-epistemic-negative.yaml",
		class:           "FA-RELATIONSHIP",
		edits:           []edit{{old: "Metadata: {}", new: "Metadata:\n    Fact Status: Evidenced"}},
		l1:              "accepted",
		expected:        "violation",
		surface:         "INV-2",
		viewRule:        "none",
		runtimeAction:   "CHALLENGE",
		runtimeExpected: "held-proposal",
		note:            "epistemic-key prohibition negative: the prohibited key recorded inside Metadata is a layer-2 semantic violation (ADR-0118 D-8 boundary)",
	},
	{
		file:            "fa-assertion-duplicate-identity.yaml",
		class:           "FA-ASSERTION",
		edits:           []edit{{old: "Id: asrt-positive-001", new: "Id: asrt-positive-001\n  Id: asrt-duplicate-001"}},
		l1:              "accepted",
		expected:        "violation",
		surface:         "INV-4",
		viewRule:        "none",
		runtimeAction:   "CHALLENGE",
		runtimeExpected: "held-proposal",
		note:            "IR-1 identity negative: duplicate identity keys are invisible to map decoding (last wins) but detected at node level by the layer-2 engine",
	},
	{
		file:            "fa-assertion-ghost-unresolved.yaml",
		class:           "FA-ASSERTION",
		edits:           []edit{{old: "identifier: asrt-evidence-000", new: "identifier: asrt-nowhere-999", all: true}},
		l1:              "accepted",
		expected:        "observation",
		surface:         "OBS-V-01-D",
		viewRule:        "empty",
		runtimeAction:   "CHALLENGE",
		runtimeExpected: "held-proposal",
		note:            "ghost identifier (OBS-V-01-D): evaluated against an empty corpus view, every typed reference resolves to no realised record; each is recorded as a proposal, never a refusal and never a correction",
	},
	{
		file:            "fa-assertion-ghost-resolved.yaml",
		class:           "FA-ASSERTION",
		edits:           []edit{{old: "identifier: asrt-evidence-000", new: "identifier: asrt-ghost-target-001", all: true}},
		l1:              "accepted",
		expected:        "pass",
		surface:         "OBS-V-01-D",
		viewRule:        "fa-assertion-ghost-target.yaml",
		runtimeAction:   "CHALLENGE",
		runtimeExpected: "held-proposal",
		note:            "ghost resolution control: identical reference shape resolves when the declared view realises FA-ASSERTION/asrt-ghost-target-001",
	},
	{
		file:            "fa-assertion-ghost-target.yaml",
		class:           "FA-ASSERTION",
		edits:           []edit{{old: "Id: asrt-positive-001", new: "Id: asrt-ghost-target-001"}},
		l1:              "accepted",
		expected:        "pass",
		surface:         "OBS-V-01-D",
		viewRule:        "none",
		runtimeAction:   "CHALLENGE",
		runtimeExpected: "held-proposal",
		note:            "realised ghost target: an admissible record whose identity other fixtures reference; its own references to unrealised records are observations under an empty view (proposals only)",
	},
	{
		file:     "fabric-ff-c-unique-collision-a.yaml",
		class:    "FABRIC-FF-C",
		edits:    []edit{{old: "Membership Record Id: fabric-ff-c-001", new: "Membership Record Id: fabric-ff-c-collision-001"}},
		l1:       "accepted",
		expected: "violation",
		surface:  "INV-1",
		viewRule: "fabric-ff-c-unique-collision-a.yaml,fabric-ff-c-unique-collision-b.yaml",
		note:     "corpus composite uniqueness (One record per (Fabric Id, Node Id)): two records sharing the composite key each receive the violation, order-independently",
	},
	{
		file:     "fabric-ff-c-unique-collision-b.yaml",
		class:    "FABRIC-FF-C",
		edits:    []edit{{old: "Membership Record Id: fabric-ff-c-001", new: "Membership Record Id: fabric-ff-c-collision-002"}},
		l1:       "accepted",
		expected: "violation",
		surface:  "INV-1",
		viewRule: "fabric-ff-c-unique-collision-a.yaml,fabric-ff-c-unique-collision-b.yaml",
		note:     "corpus composite uniqueness collision partner; evaluation is order-independent by construction",
	},
	{
		file:            "fa-assertion-fail-closed-unknown-key.yaml",
		class:           "FA-ASSERTION",
		edits:           []edit{{old: "Metadata: {}", new: "Metadata: {}\n  Bogus Field: bogus"}},
		l1:              "rejected",
		expected:        "fail-closed",
		surface:         "LAYER-1-CONFORMANCE",
		viewRule:        "none",
		runtimeAction:   "CHALLENGE",
		runtimeExpected: "fail-closed",
		note:            "fail-closed gate: a layer-1 non-conformant document is refused evaluation (engine-gate refusal, recorded, never silent); layer-1 admission policy is never altered",
	},
	{
		file:     "ff-maturity-evidence-minimum-surfaces.yaml",
		class:    "FF-MATURITY-EVIDENCE",
		edits:    nil,
		l1:       "accepted",
		expected: "not-evaluable",
		surface:  "INV-5",
		viewRule: "none",
		note:     "minimum-surfaces posture: Subject, Reason and Evaluation Window bind exactly; Supporting Evidence is combination prose with no declared field and is withheld (recorded, never guessed, never a false violation)",
	},

	// --- ECOS-F:5:4 behavioural corpus expansion (conformance estate) ------
	// S-2 positive conformance, S-3 negative conformance, S-4 dark-path
	// coverage over B-1..B-7 and X-12, with declared runtime surfaces
	// exercised by TestBehaviourRuntimeFixtureGate.

	{
		file:            "fa-relationship-positive.yaml",
		class:           "FA-RELATIONSHIP",
		l1:              "accepted",
		expected:        "pass",
		surface:         "INV-3",
		viewRule:        "none",
		runtimeAction:   "CHALLENGE",
		runtimeExpected: "held-proposal",
		note:            "relationship positive control: the layer-1 positive relationship evaluates held under the identity invariant; a challenge proposes review without altering relationship state (B-3; ADR-0118 D-8)",
	},
	{
		file:            "fb-trust-posture-positive.yaml",
		class:           "FB-TRUST-POSTURE-RECORD",
		l1:              "accepted",
		expected:        "pass",
		surface:         "INV-6",
		viewRule:        "none",
		runtimeAction:   "ASSESS",
		runtimeExpected: "held",
		note:            "trust positive control: a lawful None posture resolves to no trust as a completed evaluation; no capability proposal is emitted (B-6; ADR-0134 D-4)",
	},
	{
		file:  "fb-trust-posture-strong-full-proposal.yaml",
		class: "FB-TRUST-POSTURE-RECORD",
		edits: []edit{
			{old: "Trust Level: None", new: "Trust Level: Strong"},
			{old: "Lineage:\n    note: Lineage", new: "Lineage:\n    Availability: Full"},
		},
		l1:              "accepted",
		expected:        "pass",
		surface:         "INV-6",
		viewRule:        "none",
		runtimeAction:   "ASSESS",
		runtimeExpected: "held-proposal",
		note:            "trust proposal path: a Strong posture with Full lineage reaches positive resolution and emits a TRUST-USE-DECISION governance proposal; the runtime records the assessment and never extends capability (Engines Propose, Governance Decides)",
	},
	{
		file:  "fb-trust-posture-strong-lineage-unavailable-dark.yaml",
		class: "FB-TRUST-POSTURE-RECORD",
		edits: []edit{
			{old: "Trust Level: None", new: "Trust Level: Strong"},
			{old: "Lineage:\n    note: Lineage", new: "Lineage:\n    Availability: Unavailable"},
		},
		l1:              "accepted",
		expected:        "pass",
		surface:         "INV-6",
		viewRule:        "none",
		runtimeAction:   "ASSESS",
		runtimeExpected: "fail-closed",
		note:            "trust dark path: a Strong posture with Unavailable lineage cannot be evaluated and resolves None, never positive (INV-2 fail-closed; ADR-0134 D-4 failure discipline)",
	},
	{
		file:            "fb-trust-posture-suspended-dark.yaml",
		class:           "FB-TRUST-POSTURE-RECORD",
		edits:           []edit{{old: "Posture Status: Active", new: "Posture Status: Suspended"}},
		l1:              "accepted",
		expected:        "pass",
		surface:         "INV-6",
		viewRule:        "none",
		runtimeAction:   "ASSESS",
		runtimeExpected: "fail-closed",
		note:            "trust dark path: a suspended posture cannot be evaluated at use and resolves None, never positive (ADR-0134 D-8 event doctrine)",
	},
	{
		file:  "fb-trust-posture-inherit-symmetry-violation.yaml",
		class: "FB-TRUST-POSTURE-RECORD",
		edits: []edit{
			{old: "Holder: fb-trust-posture-record-001", new: "Holder: fb-holder-001"},
			{old: "Subject: fb-trust-posture-record-001", new: "Subject: fb-subject-001"},
		},
		l1:              "accepted",
		expected:        "pass",
		surface:         "INV-6",
		viewRule:        "none",
		runtimeAction:   "INHERIT",
		runtimeParams:   map[string]string{"from": "fb-subject-001", "to": "fb-holder-001"},
		runtimeExpected: "violation",
		note:            "trust inference boundary: symmetric inheritance — deriving the subject→holder posture from the recorded holder→subject posture — is a prohibited-inference violation (ADR-0134 D-4 named failure)",
	},
	{
		file:            "fe-health-estate-positive.yaml",
		class:           "FE-HEALTH-RECORDS",
		l1:              "accepted",
		expected:        "pass",
		surface:         "INV-9",
		viewRule:        "none",
		runtimeAction:   "ESTATE-POLICY",
		runtimeExpected: "held",
		note:            "estate positive control: an empty Estate Policy Basis is lawful — no policy means no health record and no obligation (X-12 consumption; ADR-0138 D-1)",
	},
	{
		file:            "fe-health-estate-policy-consumed.yaml",
		class:           "FE-HEALTH-RECORDS",
		edits:           []edit{{old: "  Estate Policy Basis: {}", new: "  Estate Policy Basis:\n    vitality: governed\n    retention: governed\n    decay: governed"}},
		l1:              "accepted",
		expected:        "pass",
		surface:         "INV-9",
		viewRule:        "none",
		runtimeAction:   "ESTATE-POLICY",
		runtimeExpected: "held",
		note:            "estate consumption: the vitality, retention and decay policy surfaces declared in the basis are consumed as evaluation inputs for the event; policy values are never evaluated into grants (X-12 disposition; ECOS-F:5:3 S-3)",
	},
	{
		file:            "fe-health-estate-ghost-unresolved.yaml",
		class:           "FE-HEALTH-RECORDS",
		l1:              "accepted",
		expected:        "observation",
		surface:         "OBS-V-01-D",
		viewRule:        "empty",
		runtimeAction:   "ESTATE-POLICY",
		runtimeExpected: "held",
		note:            "estate ghost posture (OBS-V-01-D): evaluated against an empty corpus view the Observation Inputs typed reference resolves to no realised record and is recorded as an observation, never a refusal and never a correction",
	},
	{
		file:            "fa-collection-positive.yaml",
		class:           "FA-COLLECTION",
		l1:              "accepted",
		expected:        "pass",
		surface:         "none",
		viewRule:        "none",
		runtimeAction:   "LINEAGE-CONSISTENCY",
		runtimeExpected: "held",
		note:            "collection positive control: the layer-1 positive collection carries no evaluated invariant surface and lineage consistency is recorded against the supplied-view posture — no view, no lineage evaluation (B-4; ADR-0125 D-8)",
	},
	{
		file:            "fa-collection-mesh-boundary.yaml",
		class:           "FA-COLLECTION",
		edits:           []edit{{old: "Scope: Personal", new: "Scope: Mesh"}},
		l1:              "accepted",
		expected:        "pass",
		surface:         "none",
		viewRule:        "none",
		runtimeAction:   "ACCESS",
		runtimeExpected: "held-proposal",
		note:            "collection visibility boundary: a Mesh-scoped collection is still evaluated at access time and proposed for governance determination; the mesh fail-closed gate is assertion-class discipline (B-7; ADR-0133 D-3)",
	},
	{
		file:            "fa-collection-access-narrowing-positive.yaml",
		class:           "FA-COLLECTION",
		l1:              "accepted",
		expected:        "pass",
		surface:         "none",
		viewRule:        "fa-assertion-ghost-target.yaml",
		runtimeAction:   "ACCESS",
		runtimeParams:   map[string]string{"member_class": "FA-ASSERTION", "member_id": "asrt-ghost-target-001"},
		runtimeExpected: "held-proposal",
		note:            "visibility propagation positive: a resolved member path propagates visibility as monotonic narrowing — visibility may narrow along the path, never widen (ADR-0133 D-4)",
	},
	{
		file:            "fa-collection-access-ghost-member-dark.yaml",
		class:           "FA-COLLECTION",
		l1:              "accepted",
		expected:        "pass",
		surface:         "none",
		viewRule:        "fa-assertion-ghost-target.yaml",
		runtimeAction:   "ACCESS",
		runtimeParams:   map[string]string{"member_class": "FA-ASSERTION", "member_id": "asrt-nowhere-999"},
		runtimeExpected: "held-proposal",
		note:            "visibility propagation dark path: an unresolved member follows the ghost-reference posture (G-7 A-3) and visibility never widens to rescue the path (ADR-0133 D-4)",
	},
	{
		file:            "fc-lifecycle-state-positive.yaml",
		class:           "FC-LIFECYCLE-STATE-RECORDS",
		l1:              "accepted",
		expected:        "pass",
		surface:         "TEMPORAL-INSTANT",
		viewRule:        "none",
		runtimeAction:   "RECORD",
		runtimeExpected: "held",
		note:            "lifecycle record positive control: the TemporalInstant routed obligation passes on the anchored Stage Recorded At value; the record action observes signals and subject posture and proposes nothing (B-5; ADR-0136 D-11)",
	},
	{
		file:            "fc-lifecycle-state-subject-resolved-positive.yaml",
		class:           "FC-LIFECYCLE-STATE-RECORDS",
		edits:           []edit{{old: "identifier: fa-assertion-000", new: "identifier: asrt-ghost-target-001"}},
		l1:              "accepted",
		expected:        "pass",
		surface:         "TEMPORAL-INSTANT",
		viewRule:        "fa-assertion-ghost-target.yaml",
		runtimeAction:   "RECORD",
		runtimeExpected: "held",
		note:            "lifecycle subject resolution: the identical reference shape resolves when the declared view realises FA-ASSERTION/asrt-ghost-target-001 and the subject is observed (ADR-0136 D-1 applicability set; G-7 A-3)",
	},
	{
		file:     "fb-governance-temporal-offset-boundary.yaml",
		class:    "FB-GOVERNANCE-RECORDS",
		edits:    []edit{{old: "Act Recorded At: 2026-01-01T00:00:00Z", new: "Act Recorded At: 2026-01-01T00:00:00+14:00"}},
		l1:       "accepted",
		expected: "pass",
		surface:  "TEMPORAL-INSTANT",
		viewRule: "none",
		note:     "TemporalInstant boundary: an explicitly offset instant (+14:00, the maximum UTC offset) is unambiguously anchored and evaluates positive; ambiguity, not distance, is the violation condition",
	},
	{
		file:            "fa-assertion-envelope-dark.yaml",
		class:           "FA-ASSERTION",
		edits:           []edit{{old: "revision: 14", new: "revision: 14\n  malformed: [unclosed-flow"}}, // corpus re-derivation: register revision 14
		l1:              "rejected",
		expected:        "fail-closed",
		surface:         "ENGINE-GATE-ENVELOPE",
		viewRule:        "none",
		runtimeAction:   "CHALLENGE",
		runtimeExpected: "fail-closed",
		note:            "engine-gate envelope dark path: an unparseable document is refused by both the semantic engine and the behaviour runtime, recorded and never silent (CD-2/CD-3 fail-closed discipline)",
	},
}

// RenderedFixture is one rendered corpus artefact.
type RenderedFixture struct {
	// File is the path relative to the repository root.
	File string
	Body string
}

// indexEntry is the declarative index record for one fixture.
type indexEntry struct {
	File            string            `yaml:"file"`
	Class           string            `yaml:"class"`
	Inventory       string            `yaml:"inventory"`
	OwningADR       string            `yaml:"owning_adr"`
	L1Expected      string            `yaml:"l1_expected"`
	Expected        string            `yaml:"expected"`
	Surface         string            `yaml:"surface"`
	ViewRule        string            `yaml:"view_rule"`
	RuntimeAction   string            `yaml:"runtime_action,omitempty"`
	RuntimeParams   map[string]string `yaml:"runtime_params,omitempty"`
	RuntimeExpected string            `yaml:"runtime_expected,omitempty"`
	Note            string            `yaml:"note"`
}

// indexDoc is the rendered corpus index document.
type indexDoc struct {
	Fixtures []indexEntry `yaml:"fixtures"`
}

// locatePositive finds the layer-1 positive fixture for a class by scanning
// the generated-fixture directory for a document declaring the class type.
func locatePositive(root, class string) (string, []byte, error) {
	dir := filepath.Join(root, "tests", "fixtures", "generated")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	for _, name := range names {
		if !strings.Contains(name, "positive-full") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return "", nil, err
		}
		if declaredType(data) == class {
			return name, data, nil
		}
	}
	return "", nil, fmt.Errorf("no layer-1 positive fixture declares class %s", class)
}

// declaredType extracts the envelope type of a document.
func declaredType(doc []byte) string {
	var root yaml.Node
	if err := yaml.Unmarshal(doc, &root); err != nil {
		return ""
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
		return ""
	}
	env := root.Content[0]
	if env.Kind != yaml.MappingNode {
		return ""
	}
	for i := 0; i+1 < len(env.Content); i += 2 {
		if env.Content[i].Value == "type" && env.Content[i+1].Kind == yaml.ScalarNode {
			return env.Content[i+1].Value
		}
	}
	return ""
}

// applyEdits mutates a source fixture; every edit must apply exactly once —
// a drifted source fixture fails generation rather than silently passing.
func applyEdits(src []byte, edits []edit) ([]byte, error) {
	s := string(src)
	for _, e := range edits {
		n := strings.Count(s, e.old)
		switch {
		case n == 0:
			return nil, fmt.Errorf("edit source %q not found in source fixture", e.old)
		case e.all:
			s = strings.ReplaceAll(s, e.old, e.new)
		case n > 1:
			return nil, fmt.Errorf("edit source %q occurs %d times in source fixture; edits must be unambiguous", e.old, n)
		default:
			s = strings.Replace(s, e.old, e.new, 1)
		}
	}
	return []byte(s), nil
}

// owningADR resolves the index owning_adr for a fixture: for routed
// obligations the exercised field's ADR lineage, else the class owning ADR.
func owningADR(src *registergen.ContractSource, class, surface string) string {
	for _, fam := range src.Families {
		for _, cls := range fam.Classes {
			if cls.ID != class {
				continue
			}
			switch surface {
			case "TEMPORAL-INSTANT":
				for _, f := range cls.Fields {
					if f.Type == "TemporalInstant" {
						return adrOr(f.OwningADR, cls.OwningADR)
					}
				}
			case "OBS-4:3-C":
				for _, f := range cls.Fields {
					if f.Type == "Sequence" && f.ElementType == "ClosedEnumValue" {
						return adrOr(f.OwningADR, cls.OwningADR)
					}
				}
			}
			return cls.OwningADR
		}
	}
	return ""
}

func adrOr(fieldADR, classADR string) string {
	if fieldADR != "" {
		return fieldADR
	}
	return classADR
}

// Render renders the full behavioural corpus: fixture files plus the index.
// The result is a pure function of the register and the layer-1 positive
// fixtures: identical inputs render byte-identically (GE-2).
func Render() ([]RenderedFixture, error) {
	src, err := registergen.LoadContractSource()
	if err != nil {
		return nil, fmt.Errorf("load contract source: %w", err)
	}
	var out []RenderedFixture
	var entries []indexEntry
	for _, spec := range fixtures {
		sourceName, source, err := locatePositive(rootDir(), spec.class)
		if err != nil {
			return nil, fmt.Errorf("fixture %s: %w", spec.file, err)
		}
		body, err := applyEdits(source, spec.edits)
		if err != nil {
			return nil, fmt.Errorf("fixture %s: %w", spec.file, err)
		}
		var b bytes.Buffer
		fmt.Fprintf(&b, "# Generated behavioural fixture (behaviourgen). DO NOT EDIT.\n")
		fmt.Fprintf(&b, "# ECOS-F:5:1 behavioural corpus (INV-B-1; ECOS-F:5:0 D-5 strategy).\n")
		fmt.Fprintf(&b, "# class: %s · surface: %s · l1_expected: %s · expected: %s\n",
			spec.class, spec.surface, spec.l1, spec.expected)
		fmt.Fprintf(&b, "# source posture: layer-1 positive fixture %s (mechanical mutation)\n", sourceName)
		fmt.Fprintf(&b, "# view rule: %s\n", spec.viewRule)
		if spec.runtimeAction != "" {
			fmt.Fprintf(&b, "# runtime action: %s · runtime expected: %s\n",
				spec.runtimeAction, spec.runtimeExpected)
		}
		fmt.Fprintf(&b, "# note: %s\n", spec.note)
		b.Write(body)
		out = append(out, RenderedFixture{
			File: filepath.Join(CorpusDir, spec.file),
			Body: b.String(),
		})
		entries = append(entries, indexEntry{
			File:            spec.file,
			Class:           spec.class,
			Inventory:       "INV-B-1",
			OwningADR:       owningADR(src, spec.class, spec.surface),
			L1Expected:      spec.l1,
			Expected:        spec.expected,
			Surface:         spec.surface,
			ViewRule:        spec.viewRule,
			RuntimeAction:   spec.runtimeAction,
			RuntimeParams:   spec.runtimeParams,
			RuntimeExpected: spec.runtimeExpected,
			Note:            spec.note,
		})
	}
	idx, err := renderIndex(entries)
	if err != nil {
		return nil, err
	}
	out = append(out, RenderedFixture{
		File: filepath.Join(CorpusDir, IndexFile),
		Body: idx,
	})
	return out, nil
}

// renderIndex renders the corpus index deterministically.
func renderIndex(entries []indexEntry) (string, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	doc := indexDoc{Fixtures: entries}
	if err := enc.Encode(&doc); err != nil {
		return "", err
	}
	enc.Close()
	var b bytes.Buffer
	b.WriteString("# Generated behavioural fixture index (behaviourgen). DO NOT EDIT.\n")
	b.WriteString("# Single index of the behavioural corpus (ECOS-F:5:0 D-5 IN-1).\n")
	b.WriteString("# Expectations are fixture-declared, never executable (RE-3).\n")
	b.WriteString(buf.String())
	return b.String(), nil
}

// Write renders and writes the corpus to the repository root.
func Write() error {
	arts, err := Render()
	if err != nil {
		return err
	}
	for _, a := range arts {
		path := filepath.Join(rootDir(), a.File)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(a.Body), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Verify is the behavioural-corpus gate: regeneration produces an empty
// diff, the index and the directory agree exactly (0 orphans in both
// directions), and no artefact has drifted (GE-1..GE-3, OR-1..OR-2).
func Verify() error {
	arts, err := Render()
	if err != nil {
		return err
	}
	expected := map[string]string{}
	var diffs []string
	for _, a := range arts {
		expected[a.File] = a.Body
		path := filepath.Join(rootDir(), a.File)
		existing, err := os.ReadFile(path)
		if err != nil {
			diffs = append(diffs, "missing: "+a.File)
			continue
		}
		if !bytes.Equal(existing, []byte(a.Body)) {
			diffs = append(diffs, "differs: "+a.File)
		}
	}
	dir := filepath.Join(rootDir(), CorpusDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			diffs = append(diffs, "unexpected directory in corpus: "+e.Name())
			continue
		}
		rel := filepath.Join(CorpusDir, e.Name())
		if _, ok := expected[rel]; !ok {
			diffs = append(diffs, "orphan artefact (not in index): "+rel)
		}
	}
	if len(diffs) > 0 {
		sort.Strings(diffs)
		return fmt.Errorf("behavioural corpus gate failed — non-empty diff (%d):\n%s",
			len(diffs), strings.Join(diffs, "\n"))
	}
	return nil
}

// rootDir returns the Lattice repository root, resolved from this file's
// location so the generator behaves identically regardless of working
// directory (registergen discipline).
func rootDir() string {
	_, thisFile, _, _ := runtime.Caller(0)
	// thisFile: <root>/internal/behaviourgen/generate.go
	return filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
}
