// synaptic.go — the Synaptic Service CLI surface
// (AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-IMPLEMENTATION-05).
//
// The Synaptic Service is the Relationship Stewardship service of the
// Knowledge Fabric (ratified stewardship chain, WSG-SYNP6 disposition): it
// owns Relationship Formation, Discovery, Classification, Confidence,
// Strength, Decay, Contradiction and Lifecycle — the meaning BETWEEN
// knowledge — and nothing else. Understanding remains Synthesis's;
// admissibility decisions remain the Governance Framework's; persistence
// rides Lattice's certified admission pipeline and preservation remains
// Iceberg's (C-1..C-3; DESIGN-05 disposition §3/§7).
//
// Surfaces of record: relate (candidate → assertion → governance review →
// promotion under the policy of record), contradictions (SYNP4 surfacing +
// A1 CE-6 impact assessment), relationship-explain (SYNP6 provenance model),
// relationship-trace (A1 AC-11 promotion traceability). The Design-05
// future-candidate surfaces — supports, corroborates, relationship-impact —
// are refused here, never implemented speculatively (DESIGN-05 disposition
// §11: design candidates only, no implementation authority).
//
// Outcome posture: AUTO ACCEPT, REVIEW REQUIRED, ESCALATION REQUIRED, AUTO
// REJECT and DUPLICATE RECORDED are all recorded governed outcomes of the
// policy of record (WSG-SYNP2) — exit 0. Typed pipeline and store failures
// are fail-closed — exit 1. Usage errors — exit 2.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/synaptic"
	"gopkg.in/yaml.v3"
)

func runSynaptic(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return synapticUsage(stderr)
	}
	switch args[0] {
	case "relate":
		return runSynapticRelate(args[1:], stdout, stderr)
	case "contradictions":
		return runSynapticContradictions(args[1:], stdout, stderr)
	case "relationship-explain":
		return runSynapticExplain(args[1:], stdout, stderr)
	case "relationship-trace":
		return runSynapticTrace(args[1:], stdout, stderr)
	case "supports", "corroborates", "relationship-impact":
		fmt.Fprintf(stderr, "LATTICE: FAIL (usage): 'synaptic %s' is a future surface candidate classified as a design candidate only (WSG-SYNP5; DESIGN-05 disposition §11) — no definition act authorises its implementation, so it is refused here, never implemented speculatively\n", args[0])
		return synapticUsage(stderr)
	default:
		fmt.Fprintf(stderr, "LATTICE: FAIL (usage) — unknown synaptic subcommand %q\n", args[0])
		return synapticUsage(stderr)
	}
}

func synapticUsage(stderr io.Writer) int {
	fmt.Fprintln(stderr, `LATTICE: FAIL (usage)
usage:
  lattice synaptic relate -location L -subject ID -subject-class C -predicate P -object ID -object-class C
              [-evidence IDS] [-confidence D] [-strength S] [-source CLASS] [-source-actor ID]
              [-trusted] [-from DATE] [-to DATE] [-contradicts IDS]      (relationship submission surface, IMPLEMENTATION-05)
  lattice synaptic relate -location L -batch FILE.yaml                        (mass-import submission set, A1 CE-8)
  lattice synaptic contradictions -location L [-impact]                       (contradiction surfacing + impact, WSG-SYNP4; A1 CE-6)
  lattice synaptic relationship-explain -location L -id ID                    (relationship provenance explanation, WSG-SYNP6)
  lattice synaptic relationship-trace -location L -id ID                      (promotion traceability chain, A1 AC-11)
surfaces of record:
  synaptic supports / corroborates / relationship-impact — future surface candidates, refused (DESIGN-05 disposition §11)`)
	return 2
}

// runSynapticRelate realises one declared relationship submission (or one
// declared submission set): the pipeline of record runs candidate creation →
// normalisation → deduplication → governance review → realisation under the
// policy of record. Every outcome classification is a recorded governed
// outcome — AUTO REJECT and DUPLICATE RECORDED included — and nothing beyond
// what the classification authorises is persisted (fail-closed realisation).
func runSynapticRelate(args []string, stdout, stderr io.Writer) int {
	fsFlags := flag.NewFlagSet("synaptic relate", flag.ContinueOnError)
	fsFlags.SetOutput(stderr)
	location := fsFlags.String("location", "", "filesystem storage root of the declared estate")
	batchFile := fsFlags.String("batch", "", "YAML file declaring a submission set ({submissions: [...]}) — the mass-import surface (A1 CE-8)")
	subject := fsFlags.String("subject", "", "subject participant identifier (FA-ASSERTION or FA-ENGRAM identifier)")
	subjectClass := fsFlags.String("subject-class", "", "subject participant record class")
	predicate := fsFlags.String("predicate", "", "declared relationship type (resolved against the vocabulary of record)")
	object := fsFlags.String("object", "", "object participant identifier (FA-ASSERTION or FA-ENGRAM identifier)")
	objectClass := fsFlags.String("object-class", "", "object participant record class")
	evidence := fsFlags.String("evidence", "", "comma-separated declared evidence identifiers (FA-ASSERTION)")
	confidence := fsFlags.String("confidence", "", "declared confidence decimal in [0.0, 1.0]")
	strength := fsFlags.String("strength", "", "declared relationship strength magnitude")
	source := fsFlags.String("source", "", "declared provenance class of record (closed set)")
	sourceActor := fsFlags.String("source-actor", "", "declared source identity of record")
	trusted := fsFlags.Bool("trusted", false, "declare the source actor's trust posture (an input to classification, never a verdict — ADR-0134 LD-6)")
	from := fsFlags.String("from", "", "optional declared temporal validity window start (A1 CE-4)")
	to := fsFlags.String("to", "", "optional declared temporal validity window end (A1 CE-4)")
	contradicts := fsFlags.String("contradicts", "", "comma-separated existing FA-RELATIONSHIP identifiers this submission declares contradiction with (rule R-C1)")
	if err := fsFlags.Parse(args); err != nil {
		return 2
	}

	if *location == "" {
		fmt.Fprintln(stderr, "LATTICE: FAIL (synaptic relate): -location is required — the declared estate is declared, never assumed")
		return 2
	}

	st, err := fs.Open(*location)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (synaptic relate): open estate: %v\n", err)
		return 1
	}

	// The declared CLI attribution of record — the surface declares its own
	// actor, it never fabricates a reviewer or approver.
	in := synaptic.Inputs{RequestedBy: "lattice-synaptic", ExecutedBy: "lattice-synaptic"}
	p, err := synaptic.Open(st, in)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (synaptic relate): open pipeline: %v\n", err)
		return 1
	}

	if *batchFile != "" {
		// One submission mode at a time: a batch declaration alongside
		// single-submission flags is refused rather than silently merged.
		if fsFlags.NFlag() > 3 { // -location, -batch plus anything else
			fmt.Fprintln(stderr, "LATTICE: FAIL (synaptic relate): -batch declares the whole submission set — single-submission flags alongside -batch are refused rather than silently merged (declared-input discipline)")
			return 2
		}
		data, err := os.ReadFile(*batchFile)
		if err != nil {
			fmt.Fprintf(stderr, "LATTICE: FAIL (synaptic relate): read batch file: %v\n", err)
			return 1
		}
		var doc struct {
			Submissions []synaptic.Submission `yaml:"submissions"`
		}
		if err := yaml.Unmarshal(data, &doc); err != nil {
			fmt.Fprintf(stderr, "LATTICE: FAIL (synaptic relate): decode batch file: %v\n", err)
			return 1
		}
		if len(doc.Submissions) == 0 {
			fmt.Fprintln(stderr, "LATTICE: FAIL (synaptic relate): batch file declares no submissions — an empty batch is a declared-input failure, never a silent no-op")
			return 1
		}
		report, err := p.RelateBatch(doc.Submissions)
		if err != nil {
			fmt.Fprintf(stderr, "LATTICE: FAIL (synaptic relate): %v\n", err)
			return 1
		}
		renderIdentity(stdout)
		renderBatch(stdout, report)
		return 0
	}

	sub := synaptic.Submission{
		Subject:             *subject,
		SubjectClass:        *subjectClass,
		Predicate:           *predicate,
		Object:              *object,
		ObjectClass:         *objectClass,
		Evidence:            splitCommaList(*evidence),
		Confidence:          *confidence,
		Strength:            *strength,
		Source:              *source,
		SourceActor:         *sourceActor,
		Trusted:             *trusted,
		EffectiveFrom:       *from,
		EffectiveTo:         *to,
		DeclaredContradicts: splitCommaList(*contradicts),
	}
	out, err := p.Relate(sub)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (synaptic relate): %v\n", err)
		return 1
	}
	renderIdentity(stdout)
	renderOutcome(stdout, out)
	return 0
}

// renderIdentity emits the service identity of record (SYN-X1 posture,
// inherited from the Synthesis surface pattern).
func renderIdentity(stdout io.Writer) {
	fmt.Fprintln(stdout, "SYNAPTIC: OK")
	fmt.Fprintf(stdout, "stewardship service: %s\n", synaptic.StewardshipService)
	fmt.Fprintf(stdout, "service realisation: %s\n", synaptic.ServiceRealisation)
	fmt.Fprintf(stdout, "realised chain: %s\n", synaptic.RealisedChain)
	fmt.Fprintf(stdout, "policy of record: %s\n", synaptic.PolicyOfRecord)
	fmt.Fprintf(stdout, "vocabulary of record: %s\n", synaptic.VocabularyOfRecord)
}

func renderOutcome(stdout io.Writer, out synaptic.Outcome) {
	fmt.Fprintf(stdout, "\nclassification: %s\n", out.Classification)
	if out.CanonicalPredicate != "" {
		fmt.Fprintf(stdout, "canonical predicate: %s\n", out.CanonicalPredicate)
	}
	if out.AliasResolved {
		fmt.Fprintf(stdout, "alias resolved: true\n")
	}
	if out.VocabularyReview {
		fmt.Fprintf(stdout, "vocabulary review: required\n")
	}
	for _, r := range out.Reasons {
		fmt.Fprintf(stdout, "reason: %s\n", r)
	}
	if out.DuplicateOf != "" {
		fmt.Fprintf(stdout, "duplicate of: %s\n", out.DuplicateOf)
	}
	if out.CandidateID != "" {
		fmt.Fprintf(stdout, "candidate: FA-RELATIONSHIP/%s\n", out.CandidateID)
	}
	if out.AssertionID != "" {
		fmt.Fprintf(stdout, "assertion: FA-RELATIONSHIP/%s\n", out.AssertionID)
	}
	if out.DecisionID != "" {
		fmt.Fprintf(stdout, "decision: FB-GOVERNANCE-RECORDS/%s\n", out.DecisionID)
	}
	if out.RelationshipID != "" {
		fmt.Fprintf(stdout, "relationship: FA-RELATIONSHIP/%s\n", out.RelationshipID)
	}
	for _, c := range out.Contradictions {
		fmt.Fprintf(stdout, "contradiction entity: FA-RELATIONSHIP/%s (type %s, severity %s; left %s; right %s)\n",
			c.ID, c.ConflictType, c.Severity, c.LeftRef.Identifier, c.RightRef.Identifier)
	}
	if out.Routing != nil {
		keys := make([]string, 0, len(out.Routing))
		for k := range out.Routing {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(stdout, "governance routing: %s=%v\n", k, out.Routing[k])
		}
	}
	for _, ref := range out.Persisted {
		fmt.Fprintf(stdout, "persisted: %s/%s\n", ref.Class, ref.ID)
	}
}

func renderBatch(stdout io.Writer, report synaptic.BatchReport) {
	fmt.Fprintf(stdout, "\nbatch report (A1 CE-8):\n")
	fmt.Fprintf(stdout, "submissions: %d\n", len(report.Outcomes))
	fmt.Fprintf(stdout, "auto-accepted: %d\n", report.AutoAccepted)
	fmt.Fprintf(stdout, "review required: %d (temporally distinct: %d)\n", report.ReviewRequired, report.TemporalDistinct)
	fmt.Fprintf(stdout, "escalation required: %d\n", report.EscalationRequired)
	fmt.Fprintf(stdout, "auto-rejected: %d\n", report.AutoRejected)
	fmt.Fprintf(stdout, "duplicates recorded: %d\n", report.Duplicates)
	fmt.Fprintf(stdout, "conflicts surfaced: %d\n", report.ConflictsSurfaced)
	fmt.Fprintf(stdout, "records persisted: %d\n", report.Persisted)
}

// runSynapticContradictions enumerates the contradiction entities of record in
// the declared estate (WSG-SYNP4-T2), with optional downstream impact
// assessment (A1 CE-6). Read-only.
func runSynapticContradictions(args []string, stdout, stderr io.Writer) int {
	fsFlags := flag.NewFlagSet("synaptic contradictions", flag.ContinueOnError)
	fsFlags.SetOutput(stderr)
	location := fsFlags.String("location", "", "filesystem storage root of the declared estate")
	impact := fsFlags.Bool("impact", false, "assess and report the downstream impact of every contradiction entity (A1 CE-6)")
	if err := fsFlags.Parse(args); err != nil {
		return 2
	}
	if *location == "" {
		fmt.Fprintln(stderr, "LATTICE: FAIL (synaptic contradictions): -location is required — the declared estate is declared, never assumed")
		return 2
	}
	st, err := fs.Open(*location)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (synaptic contradictions): open estate: %v\n", err)
		return 1
	}
	entities, impacts, err := synaptic.ListContradictions(st, *impact)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (synaptic contradictions): %v\n", err)
		return 1
	}
	renderIdentity(stdout)
	if len(entities) == 0 {
		fmt.Fprintf(stdout, "\ncontradiction entities: none — the declared estate surfaces no conflicts of record\n")
		return 0
	}
	for _, e := range entities {
		fmt.Fprintf(stdout, "\ncontradiction entity: FA-RELATIONSHIP/%s\n", e.Id)
		if ct, ok := e.Metadata["conflict_type"].(string); ok {
			fmt.Fprintf(stdout, "  conflict type: %s\n", ct)
		}
		if sv, ok := e.Metadata["severity"].(string); ok {
			fmt.Fprintf(stdout, "  severity: %s\n", sv)
		}
		for _, p := range e.Participants {
			fmt.Fprintf(stdout, "  participant: %s/%s\n", p.TargetClass, p.Identifier)
		}
		fmt.Fprintf(stdout, "  confidence: %s\n", e.Confidence)
		for _, c := range e.Contradictions {
			fmt.Fprintf(stdout, "  contradicts: %s/%s\n", c.TargetClass, c.Identifier)
		}
		if *impact {
			entries, ok := impacts[e.Id]
			if !ok || len(entries) == 0 {
				fmt.Fprintf(stdout, "  impact: none disclosed — no dependent record references the claims in tension\n")
				continue
			}
			for _, entry := range entries {
				fmt.Fprintf(stdout, "  impact: %s\n", entry)
			}
		}
	}
	return 0
}

// runSynapticExplain renders the full provenance and lineage explanation of
// one relationship record (WSG-SYNP6-T1/T2/T3). Read-only.
func runSynapticExplain(args []string, stdout, stderr io.Writer) int {
	fsFlags := flag.NewFlagSet("synaptic relationship-explain", flag.ContinueOnError)
	fsFlags.SetOutput(stderr)
	location := fsFlags.String("location", "", "filesystem storage root of the declared estate")
	id := fsFlags.String("id", "", "FA-RELATIONSHIP identifier to explain")
	if err := fsFlags.Parse(args); err != nil {
		return 2
	}
	if *location == "" || *id == "" {
		fmt.Fprintln(stderr, "LATTICE: FAIL (synaptic relationship-explain): -location and -id are required")
		return 2
	}
	st, err := fs.Open(*location)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (synaptic relationship-explain): open estate: %v\n", err)
		return 1
	}
	rel, err := synaptic.Explain(st, *id)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (synaptic relationship-explain): %v\n", err)
		return 1
	}
	renderIdentity(stdout)
	fmt.Fprintf(stdout, "\nrelationship: FA-RELATIONSHIP/%s\n", rel.Id)
	fmt.Fprintf(stdout, "type: %s\n", rel.Type)
	fmt.Fprintf(stdout, "acceptance state: %s\n", rel.RelationshipAcceptanceState)
	fmt.Fprintf(stdout, "lifecycle: %s\n", rel.Lifecycle)
	fmt.Fprintf(stdout, "classification: %s\n", rel.Classification)
	fmt.Fprintf(stdout, "confidence: %s\n", rel.Confidence)
	fmt.Fprintf(stdout, "strength: %s\n", rel.Strength)
	for _, p := range rel.Participants {
		fmt.Fprintf(stdout, "participant: %s/%s\n", p.TargetClass, p.Identifier)
	}
	for _, ev := range rel.Evidence {
		fmt.Fprintf(stdout, "evidence: %s/%s\n", ev.TargetClass, ev.Identifier)
	}
	if len(rel.Provenance) > 0 {
		keys := make([]string, 0, len(rel.Provenance))
		for k := range rel.Provenance {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(stdout, "provenance: %s=%v\n", k, rel.Provenance[k])
		}
	}
	if len(rel.Authority) > 0 {
		keys := make([]string, 0, len(rel.Authority))
		for k := range rel.Authority {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(stdout, "authority: %s=%v\n", k, rel.Authority[k])
		}
	}
	for _, df := range rel.DerivedFrom {
		fmt.Fprintf(stdout, "derived from: %s/%s\n", df.TargetClass, df.Identifier)
	}
	for _, c := range rel.Contradictions {
		fmt.Fprintf(stdout, "contradiction: %s/%s\n", c.TargetClass, c.Identifier)
	}
	if len(rel.Metadata) > 0 {
		keys := make([]string, 0, len(rel.Metadata))
		for k := range rel.Metadata {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(stdout, "metadata: %s=%v\n", k, rel.Metadata[k])
		}
	}
	return 0
}

// runSynapticTrace reconstructs the full promotion-traceability chain of one
// accepted relationship (A1 AC-11): Relationship → Decision → Assertion →
// Candidate → Evidence → Source, disclosing every link it cannot reconstruct.
// Read-only.
func runSynapticTrace(args []string, stdout, stderr io.Writer) int {
	fsFlags := flag.NewFlagSet("synaptic relationship-trace", flag.ContinueOnError)
	fsFlags.SetOutput(stderr)
	location := fsFlags.String("location", "", "filesystem storage root of the declared estate")
	id := fsFlags.String("id", "", "FA-RELATIONSHIP identifier to trace")
	if err := fsFlags.Parse(args); err != nil {
		return 2
	}
	if *location == "" || *id == "" {
		fmt.Fprintln(stderr, "LATTICE: FAIL (synaptic relationship-trace): -location and -id are required")
		return 2
	}
	st, err := fs.Open(*location)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (synaptic relationship-trace): open estate: %v\n", err)
		return 1
	}
	res, err := synaptic.Trace(st, *id)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (synaptic relationship-trace): %v\n", err)
		return 1
	}
	renderIdentity(stdout)
	fmt.Fprintf(stdout, "\ntrace subject: %s\n", res.Subject)
	for _, s := range res.Steps {
		fmt.Fprintf(stdout, "trace step [%s] %s: %s\n", s.Kind, s.Ref, s.Detail)
	}
	if len(res.Missing) == 0 {
		fmt.Fprintf(stdout, "missing links: none — the chain reconstructed in full (A1 AC-11)\n")
	} else {
		for _, m := range res.Missing {
			fmt.Fprintf(stdout, "missing link: %s (disclosed, never fabricated)\n", m)
		}
	}
	return 0
}
