// Command lrv is the Lattice Realisation Validation corpus harness
// (ECOS-F:15 LRV S3b / P4; AUTHORITY-ECOS-F-15-LRV-S3B-COMMISSION-01).
//
// It executes one example run through the realised understanding chain
// (RS-3 → RS-15) exactly as produced by the runtime packages — perspective
// execution, working set, weighted evaluation, lens chain execution,
// interpretive synthesis, reasoning goal, strategy, provider execution
// (deterministic echo provider), understanding event construction and
// completion, proposal estate, candidate estate, engram candidate and
// governance handoff — re-derives every replayable stage through its
// realised Replay twin, and emits the complete LRV-H1 Evidence Journal
// (J-1..J-15) as the run's primary evidence artefact.
//
// Governing rule of record (ADDENDUM-03 §2; S3B-COMMISSION-01 §2): an
// independent reviewer must be able to assess the run from the journal
// alone, without re-running Lattice. The harness therefore refuses to emit
// a journal that is incomplete, undigested or replay-uncovered — every
// refusal is the journal package's fail-closed builder, never a harness
// shortcut.
//
// The harness is additive: the preserved WS-A..WS-E estates are frozen of
// record. It writes nothing to the estate beyond the perspective and lens
// records it itself crafts into its own storage root; the executed event is
// never persisted, and the generation stages write nothing (RS-7..RS-15 are
// conditions, never records).
//
// Flags:
//
//	-root           filesystem provider root (fresh temp storage when empty)
//	-journal-out    path for the rendered journal YAML (default journal.yaml)
//	-descriptor     descriptor file of record (A1-REALISATION-01 §5) — when
//	                set the run is Descriptor-Driven: Load → Validate → Digest
//	                first, before any runtime stage; the example identity,
//	                reasoning-goal question, lens chain and declared evidence
//	                corpus all bind from the descriptor. Cannot be combined
//	                with -example or -lenses (RAT-A1-R-F4).
//	-multi-perspective
//	                perspective multiplexing (PERSPECTIVE-EXECUTION-01 §3):
//	                requires -descriptor; executes one independent runtime
//	                run per declared perspective of the descriptor of record,
//	                each with its own journal, digest and replay evidence on
//	                the shared descriptor digest, plus the PE-D5 comparative
//	                difference report. Refused without -descriptor (the
//	                declared perspectives are the multiplexing source) and
//	                with -example/-lenses overrides (RAT-A1-R-F4 posture).
//	                Write-once: refuses any derived journal or report path
//	                that already exists (A1-O2).
//	-example        example identity recorded at J-1 (default EX-K1-HARNESS;
//	                CLI-flag carriage only — refused with -descriptor)
//	-corpus-version corpus version recorded at J-2 (default lrv-corpus-v1)
//	-executed-at    RFC3339 execution timestamp recorded at J-3 (default now;
//	                excluded from every digest — journal generation stays
//	                deterministic, AC-H1-6)
//	-lenses         comma-separated lens ids declaring the perspective's
//	                Lens Chain carriage (default: empty-chain Serial posture,
//	                the validated INT-1..INT-5 reference posture; CLI-flag
//	                carriage only — refused with -descriptor)
//	-question       declared reasoning question of record for this run
//	                (PC-02 EXECUTION-01 §5 Independent Runs; requires
//	                -descriptor; must be a declared question of the
//	                descriptor of record). A question-qualified
//	                multi-perspective run derives question-qualified
//	                per-perspective journal paths (-qN suffix).
//	-confidence     understanding confidence carried on the event (default:
//	                none — the Absent confidence posture, disclosed at J-9)
//	-provider       provider selection for RS-9 (default echo — the
//	                deterministic provider of record; llm — the live
//	                capture-and-pin real-provider transport of ADDENDUM-05,
//	                requires -descriptor and activates only on explicit
//	                selection). The default preserves every recorded echo-path
//	                digest invariant.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/descriptor"
	"github.com/chorais/lattice/internal/generation"
	"github.com/chorais/lattice/internal/journal"
	"github.com/chorais/lattice/internal/lens"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/understandingevent"
	"gopkg.in/yaml.v3"
)

// testRevision is the register revision the harness estate pins (revision 18
// standing rule — no new contract classes).
const testRevision = 18

func main() {
	root := flag.String("root", "", "filesystem provider root (temp when empty)")
	journalOut := flag.String("journal-out", "journal.yaml", "journal output path")
	descriptorPath := flag.String("descriptor", "", "descriptor file of record — when set the run is Descriptor-Driven (Load → Validate → Digest → Bind before any runtime stage; A1-REALISATION-01 §5)")
	multiPerspective := flag.Bool("multi-perspective", false, "execute one independent run per declared perspective of the descriptor of record, with per-perspective journals and a comparative difference report (PERSPECTIVE-EXECUTION-01 §3; requires -descriptor)")
	example := flag.String("example", "EX-K1-HARNESS", "example identity recorded at J-1 (CLI-flag carriage only)")
	corpusVersion := flag.String("corpus-version", "lrv-corpus-v1", "corpus version recorded at J-2")
	executedAt := flag.String("executed-at", "", "RFC3339 execution timestamp (default now; never digested)")
	lenses := flag.String("lenses", "", "comma-separated lens ids declaring the perspective Lens Chain (CLI-flag carriage only)")
	// — PC-02 question selection (EXECUTION-01 §5): -question names the
	// declared question of record this run resolves. It is a binding
	// selection over descriptor content, never an override of it — the
	// declared-question validation happens inside run() (BINDING FAILURE).
	question := flag.String("question", "", "declared reasoning question of record for this run (PC-02 EXECUTION-01 §5 Independent Runs; requires -descriptor; must be a declared question of the descriptor of record)")
	confidence := flag.String("confidence", "", "understanding confidence carried on the event (default: Absent posture)")
	providerName := flag.String("provider", "echo", "RS-9 provider selection: echo (deterministic provider of record, default) or llm (live capture-and-pin transport, ADDENDUM-05; requires -descriptor)")
	// — POSTURE-REVIEW-01 PR-4: the declared execution salt of the live leg.
	// Attempt 1 binds this declared value (a fresh salt is minted when
	// empty); every recovery attempt mints a fresh salt. The salt is
	// rendered as the prompt's EXECUTION SALT metadata line, captured
	// verbatim per attempt, and is required to reproduce a live attempt
	// byte-for-byte on replay.
	llmSalt := flag.String("llm-salt", "", "declared execution salt for the live provider's first attempt (POSTURE-REVIEW-01 PR-4); minted when empty — recovery attempts always mint fresh salts")
	// — BUILD-REALISATION-01 BR-2: the live transport's operational parameters
	// are promoted from hidden environment dependencies to declared flag
	// surfaces. Precedence is flag > environment > const default; an unset
	// flag reproduces the historical posture exactly (AC-BR-7/AC-BR-8). The
	// closed model set and the PR-5 recovery bound are governance of record,
	// not configuration: the model must remain inside the authorised set and
	// the attempt ceiling may tighten but never exceed 3.
	llmEndpoint := flag.String("llm-endpoint", "", "live transport endpoint (BUILD-REALISATION-01 BR-2; default: WS_D_LLM_ENDPOINT, else the declared default)")
	llmModel := flag.String("llm-model", "", "live transport model — closed authorised set gemma4:26b, gemma4:12b, gpt-oss:latest (default: WS_D_LLM_MODEL, else gemma4:26b)")
	llmNumCtx := flag.Int("llm-num-ctx", 0, "live transport context window (default: LATTICE_TEST_LLM_NUM_CTX, else 8192)")
	llmNumPredict := flag.Int("llm-num-predict", 0, "live transport generation limit (default: LATTICE_TEST_LLM_NUM_PREDICT, else 2048)")
	llmMaxAttempts := flag.Int("llm-max-attempts", 0, "bounded recovery attempt ceiling, 1..3 (default: 3 — POSTURE-REVIEW-01 PR-5 bound; configuration may tighten, never exceed)")
	// — MPV-RL-1 (AUTHORITY-ECOS-F-16-MPV-RL-1): the multi-perspective
	// conditioning surface. -perspective-set declares the perspective set of
	// record — multiple declared perspectives of the descriptor of record that
	// simultaneously condition ONE understanding formation. It is distinct
	// from -multi-perspective, which executes N independent runs (N
	// perspectives → N formations, PERSPECTIVE-EXECUTION-01); the two
	// capabilities are never combined. A single-member set degrades to the
	// single-perspective posture (PC-02) and is disclosed as such.
	perspectiveSet := flag.String("perspective-set", "", "comma-separated declared perspective names of the descriptor of record that simultaneously condition ONE understanding formation (MPV-RL-1 §3; requires -descriptor; a single-member set degrades to the single-perspective posture, disclosed in the journal)")
	conflictStrategy := flag.String("conflict-strategy", "", "declared conflict strategy of the perspective set: priority, weighted, ordered, visibility or hybrid (MPV-RL-1 §4; requires -perspective-set; no default — no implicit conflict behaviour exists)")
	perspectiveWeights := flag.String("perspective-weights", "", "comma-separated positive weights, one per perspective-set member (MPV-RL-1 §4; requires -perspective-set; required by the weighted strategy)")
	flag.Parse()

	// BUILD-REALISATION-01 BR-2: an explicitly declared live-transport
	// parameter on an echo run is refused rather than silently ignored —
	// configuration that has no effect on the selected provider must not
	// pass unnoticed.
	if *providerName != "llm" {
		flag.Visit(func(f *flag.Flag) {
			switch f.Name {
			case "llm-endpoint", "llm-model", "llm-num-ctx", "llm-num-predict", "llm-max-attempts", "llm-salt":
				fail("-%s is a live-transport parameter but -provider is %q — the echo provider of record consumes no transport configuration; drop the flag or select -provider llm", f.Name, *providerName)
			}
		})
	}

	// Provider selection is harness infrastructure (PERSPECTIVE-EXECUTION-DISPOSITION-01
	// §7: the multiplexing bridge is permanent runtime infrastructure; provider
	// selection is an additive harness surface). Selection is closed: an unknown
	// value is refused, never defaulted. The live transport additionally requires
	// a descriptor of record — its declared quotations are bound from descriptor
	// evidence, so a descriptor-less live run has no declared input source and is
	// refused before any runtime stage (AC-A1-R-8 posture).
	switch *providerName {
	case "echo", "llm":
	default:
		fail("-provider %q is not a declared provider selection — echo or llm (ADDENDUM-05 lineage)", *providerName)
	}
	if *providerName == "llm" && *descriptorPath == "" {
		fail("-provider llm requires -descriptor — the live transport's declared quotations are bound from the descriptor of record; a descriptor-less live run has no declared input source and is refused before any runtime stage")
	}

	ts := *executedAt
	if ts == "" {
		ts = time.Now().UTC().Format(time.RFC3339)
	}
	if _, err := time.Parse(time.RFC3339, ts); err != nil {
		fail("parse -executed-at: %v", err)
	}

	// Perspective multiplexing (PERSPECTIVE-EXECUTION-01 §3) is descriptor-
	// driven only: the declared perspectives of the descriptor of record are
	// the multiplexing source. A multi request without a descriptor is
	// refused — never defaulted to a hard-coded perspective list.
	if *multiPerspective && *descriptorPath == "" {
		fail("-multi-perspective requires -descriptor — the declared perspectives of the descriptor of record are the multiplexing source; multiplexing is never executed over a hard-coded perspective list (PERSPECTIVE-EXECUTION-01 §6)")
	}

	// — MPV-RL-1 surface guards (§3/§4/§5): the perspective-set surface is
	// descriptor-driven only and mutually exclusive with the multiplexer —
	// distinct capabilities, never combined. A conflict strategy or weight
	// declaration without a perspective set is refused rather than silently
	// ignored (configuration that has no effect must not pass unnoticed).
	if *perspectiveSet != "" {
		if *descriptorPath == "" {
			fail("-perspective-set requires -descriptor — the declared perspectives of the descriptor of record are the only lawful set members; a hard-coded perspective set is refused (MPV-RL-1 §3)")
		}
		if *multiPerspective {
			fail("-perspective-set cannot be combined with -multi-perspective — the multiplexer executes N independent runs (N perspectives → N formations, PERSPECTIVE-EXECUTION-01) while the perspective set conditions ONE formation (N perspectives → ONE formation, MPV-RL-1 §3); the two capabilities are distinct and never combined")
		}
	} else {
		flag.Visit(func(f *flag.Flag) {
			switch f.Name {
			case "conflict-strategy", "perspective-weights":
				fail("-%s requires -perspective-set — the declared conflict surface has no meaning without a perspective set and is refused rather than silently ignored (MPV-RL-1 §4/§5; no implicit conflict behaviour exists)", f.Name)
			}
		})
	}
	// — MPV-RL-1 declared weights: format-validated at the surface (positive
	// floats); the one-per-member count match is a binding guard inside run().
	var setWeights []float64
	if *perspectiveSet != "" {
		w, err := parseWeights(*perspectiveWeights)
		if err != nil {
			fail("parse -perspective-weights: %v", err)
		}
		setWeights = w
	}

	// Descriptor/runtime mismatch (RAT-A1-R-F4): a descriptor-driven run
	// refuses overriding CLI carriage — the descriptor of record drives the
	// example identity and the lens chain, and a contradictory carriage is
	// refused, never silently resolved in favour of either side.
	var overriding []string
	if *descriptorPath != "" {
		flag.Visit(func(f *flag.Flag) {
			if f.Name == "example" || f.Name == "lenses" {
				overriding = append(overriding, "-"+f.Name)
			}
		})
	}

	if err := run(runConfig{
		root: *root, journalOut: *journalOut, example: *example,
		corpusVersion: *corpusVersion, executedAt: ts,
		lensIDs: splitIDs(*lenses), confidence: *confidence,
		descriptorPath: *descriptorPath, overridingFlags: overriding,
		multiPerspective: *multiPerspective, provider: *providerName,
		question: *question, llmSalt: *llmSalt,
		perspectiveSet:   splitIDs(*perspectiveSet),
		conflictStrategy: *conflictStrategy, perspectiveWeights: setWeights,
		llmTransport: llmTransportConfig{
			endpoint: *llmEndpoint, model: *llmModel,
			numCtx: *llmNumCtx, numPredict: *llmNumPredict,
			maxAttempts: *llmMaxAttempts,
		},
	}); err != nil {
		fail("lrv harness: %v", err)
	}
}

type runConfig struct {
	root, journalOut, example, corpusVersion, executedAt string
	lensIDs                                              []string
	confidence                                           string
	descriptorPath                                       string
	overridingFlags                                      []string
	multiPerspective                                     bool
	perspectiveName                                      string
	provider                                             string
	// question is the PC-02 declared reasoning question of record
	// (EXECUTION-01 §5 Independent Runs); empty resolves the descriptor's
	// first declared question — the historical single-question posture.
	question string
	// llmSalt is the declared execution salt of the live leg's first attempt
	// (POSTURE-REVIEW-01 PR-4); empty mints a fresh salt. Echo runs never
	// consume it — the echo path is byte-identical to every recorded run.
	llmSalt string
	// llmTransport is the declared live-transport configuration surface
	// (BUILD-REALISATION-01 BR-2); zero-valued fields resolve under
	// flag > env > default precedence inside the transport of record.
	llmTransport llmTransportConfig
	// perspectiveSet is the MPV-RL-1 declared perspective set of record
	// (AUTHORITY-ECOS-F-16-MPV-RL-1): multiple declared perspectives of the
	// descriptor of record simultaneously conditioning ONE understanding
	// formation. Empty means the run is not a multi-perspective formation;
	// every existing single-perspective posture is unchanged. Mutually
	// exclusive with multiPerspective.
	perspectiveSet []string
	// conflictStrategy is the declared conflict strategy of the perspective
	// set (MPV-RL-1 §4); a non-empty set without a declared strategy is
	// refused at binding — no implicit conflict behaviour exists.
	conflictStrategy string
	// perspectiveWeights are the declared per-member weights; empty means no
	// declared weights (lawful under every strategy except weighted).
	perspectiveWeights []float64
}

// — Perspective multiplexing (AUTHORITY-ECOS-F-15-LRV-PERSPECTIVE-EXECUTION-01
// §3): one descriptor of record → multiple perspective executions. Each
// declared perspective of the descriptor executes independently through the
// unchanged single-run path (execution-path selection only — §4 non-goals:
// candidate logic, governance, replay semantics, discovery behaviour and
// understanding generation are untouched), producing an independent journal,
// independent digest and independent replay evidence on the shared descriptor
// digest (§7), plus the PE-D5 comparative difference report (§8).

// perspectiveReportSchema is the schema designation of the PE-D5 report.
const perspectiveReportSchema = "lattice.lrv.perspectives/v1"

// Comparative verdict vocabulary of record (PERSPECTIVE-EXECUTION-01 §8).
// Identical — every compared digest is equal. Different — at least one
// compared digest differs. Contradictory — reserved: it requires a recorded
// contradiction surface, and the journal of record exposes relationship
// counts only (no classes), so a Contradictory verdict is never derived from
// count-only data; where the estates differ without a recorded contradiction
// surface the verdict is Different and the limitation is disclosed (AC-PE-9 /
// RAT-PE-F4: no fabricated divergence).
const (
	verdictIdentical     = "Identical"
	verdictDifferent     = "Different"
	verdictContradictory = "Contradictory"
)

// perspectiveExecution is one per-perspective execution record derived from
// its written and verified journal — the comparative report is derived from
// recorded journal data only, never from execution narrative (AC-PE-9).
type perspectiveExecution struct {
	DeclaredPerspective string
	Question            string
	PerspectiveRecord   string
	JournalPath         string
	Journal             *journal.Journal
}

// perspectiveExecutionSummary is the rendered form of one execution row.
type perspectiveExecutionSummary struct {
	DeclaredPerspective       string `yaml:"Declared Perspective"`
	Question                  string `yaml:"Question"`
	PerspectiveRecord         string `yaml:"Perspective Record"`
	Journal                   string `yaml:"Journal"`
	JournalDigest             string `yaml:"Journal Digest"`
	PerspectiveDigest         string `yaml:"Perspective Digest"`
	UnderstandingResultDigest string `yaml:"Understanding Result Digest"`
	Findings                  int    `yaml:"Findings"`
	ProposedAssertions        int    `yaml:"Proposed Assertions"`
	ProposedRelationships     int    `yaml:"Proposed Relationships"`
	ProposalEstateDigest      string `yaml:"Proposal Estate Digest"`
	Proposals                 int    `yaml:"Proposals"`
	CandidateEstateDigest     string `yaml:"Candidate Estate Digest"`
	Candidates                int    `yaml:"Candidates"`
	GovernanceIntakeDigest    string `yaml:"Governance Intake Digest"`
	ReplayEntries             int    `yaml:"Replay Entries"`
	ReplayReproduced          int    `yaml:"Replay Reproduced"`
	ReplayDiverged            int    `yaml:"Replay Diverged"`
}

// estateComparison is one rendered comparative outcome (§8).
type estateComparison struct {
	ComparedEstate string `yaml:"Compared Estate"`
	Verdict        string `yaml:"Verdict"`
	Basis          string `yaml:"Basis"`
}

// perspectiveReport is the PE-D5 Perspective Difference Report of record.
type perspectiveReport struct {
	Schema                 string                        `yaml:"Schema"`
	ExecutionMode          string                        `yaml:"Execution Mode"`
	DescriptorIdentity     string                        `yaml:"Descriptor Identity"`
	DescriptorDigest       string                        `yaml:"Descriptor Digest"`
	SharedDescriptorDigest bool                          `yaml:"Shared Descriptor Digest"`
	ExampleIdentity        string                        `yaml:"Example Identity"`
	DeclaredPerspectives   []string                      `yaml:"Declared Perspectives"`
	PerspectiveExecutions  []perspectiveExecutionSummary `yaml:"Perspective Executions"`
	ComparativeOutcomes    []estateComparison            `yaml:"Comparative Outcomes"`
	Disclosures            []string                      `yaml:"Disclosures"`
}

// derivePerspectivePath derives the per-perspective journal path from the
// base -journal-out path: the declared perspective name is inserted before
// the extension. The derivation is generic over descriptor data (AC-A1-R-7).
func derivePerspectivePath(base, perspective string) string {
	ext := filepath.Ext(base)
	return strings.TrimSuffix(base, ext) + "-" + strings.ToLower(perspective) + ext
}

// quoteOrEmpty renders a value for inclusion in a refusal message without
// quoting an empty string.
func quoteOrEmpty(s string) string {
	if s == "" {
		return ""
	}
	return "\"" + s + "\""
}

// derivePerspectivesReportPath derives the PE-D5 report path from the base.
func derivePerspectivesReportPath(base string) string {
	ext := filepath.Ext(base)
	return strings.TrimSuffix(base, ext) + "-perspectives" + ext
}

// deriveCaptureDir derives the live provider's write-once transport capture
// directory from the journal base path (ADDENDUM-05 lineage): the raw prompt,
// request, response, thinking channel and captured document are evidence
// artefacts of record, captured per execution run.
func deriveCaptureDir(base string) string {
	ext := filepath.Ext(base)
	return strings.TrimSuffix(base, ext) + "-llm-captures"
}

// compareEstate derives one comparative verdict from the recorded digests of
// the compared estate across all perspective executions. The derivation is
// pure over recorded digest data — a verdict is never narrated into
// existence (AC-PE-9 / RAT-PE-F4).
func compareEstate(estate string, digests []string) estateComparison {
	verdict := verdictIdentical
	for _, d := range digests {
		if d != digests[0] {
			verdict = verdictDifferent
			break
		}
	}
	basis := fmt.Sprintf("digest equality over %d perspective executions", len(digests))
	return estateComparison{ComparedEstate: estate, Verdict: verdict, Basis: basis}
}

// runMultiPerspective executes one independent run per declared perspective
// of the descriptor of record and emits the PE-D5 comparative difference
// report. Every refusal below is fail-closed before any runtime execution it
// guards (write-once and identity guards fire before the first run).
func runMultiPerspective(cfg runConfig) error {
	const op = "lrv.multiperspective"
	if cfg.descriptorPath == "" {
		return store.ET1(op, "", "Descriptor", "perspective multiplexing requires -descriptor — the declared perspectives of the descriptor of record are the multiplexing source; multiplexing is never executed over a hard-coded perspective list (PERSPECTIVE-EXECUTION-01 §6)")
	}
	if len(cfg.overridingFlags) > 0 {
		return store.ET1(op, "", "Carriage", fmt.Sprintf("descriptor/runtime mismatch: -multi-perspective cannot be combined with %s — the descriptor of record drives the example identity and the lens chain (RAT-A1-R-F4)", strings.Join(cfg.overridingFlags, ", ")))
	}
	desc, descDigest, err := descriptor.LoadValidated(cfg.descriptorPath)
	if err != nil {
		return fmt.Errorf("descriptor refused before runtime execution: %w", err)
	}
	if len(desc.Perspectives) == 0 {
		return store.ET1(op, "", "Perspectives", "the descriptor of record declares no perspectives — multiplexing has nothing to execute over (PERSPECTIVE-EXECUTION-01 §6)")
	}

	// — Perspective identity guard (RAT-PE-F1): every declared perspective
	// derives a distinct perspective-record identity carrying the declared
	// name; a declaration that would collapse identities is refused.
	seen := make(map[string]bool, len(desc.Perspectives))
	for _, p := range desc.Perspectives {
		key := strings.ToLower(strings.TrimSpace(p))
		if key == "" {
			return store.ET1(op, "", "Perspectives", "a declared perspective is empty — perspective identity cannot be derived (RAT-PE-F1)")
		}
		if seen[key] {
			return store.ET1(op, "", "Perspectives", "declared perspective "+quoteOrEmpty(p)+" collides with a previously declared perspective — perspective identities would collapse (RAT-PE-F1; AC-PE-6)")
		}
		seen[key] = true
	}

	// — PC-02 question execution model (EXECUTION-01 §5): Independent Runs.
	// The generic default executes every declared question of the descriptor
	// as an independent run under every declared perspective; a
	// per-perspective binding may declare a question subset. The
	// question-qualified path suffix (-qN, 1-based within the perspective's
	// execution order) applies only when the run is question-qualified — a
	// single-question descriptor without binding subsets keeps the historical
	// per-perspective path shape byte-for-byte.
	type executionPlan struct {
		perspective string
		question    string
		path        string
	}
	questionQualified := len(desc.Questions) > 1
	for _, p := range desc.Perspectives {
		if b, ok := desc.PerspectiveBindings[p]; ok && len(b.Questions) > 0 {
			questionQualified = true
		}
	}
	plan := make([]executionPlan, 0, len(desc.Perspectives)*len(desc.Questions))
	// — Journal-path guards (RAT-PE-F2): every derived journal path must be
	// distinct, must not equal the base or report path, and must not already
	// exist (write-once evidence discipline, A1-O2). The base path itself is
	// never written by a multiplexed run.
	seenPaths := make(map[string]string)
	for _, p := range desc.Perspectives {
		questions := desc.Questions
		if b, ok := desc.PerspectiveBindings[p]; ok && len(b.Questions) > 0 {
			questions = b.Questions
		}
		if len(questions) == 0 {
			return store.ET1(op, "", "Questions", "the descriptor of record declares no questions — the Independent Runs question model has nothing to execute over (EXECUTION-01 §5; DV-2)")
		}
		for qi, q := range questions {
			suffix := p
			if questionQualified {
				suffix = p + "-q" + strconv.Itoa(qi+1)
			}
			path := derivePerspectivePath(cfg.journalOut, suffix)
			if path == cfg.journalOut {
				return store.ET1(op, "", "Journal Path", "derived journal path for perspective "+quoteOrEmpty(p)+" equals the base journal path — journals would collapse (RAT-PE-F2)")
			}
			if prior, ok := seenPaths[path]; ok {
				return store.ET1(op, "", "Journal Path", "derived journal path for perspective "+quoteOrEmpty(p)+" question "+quoteOrEmpty(q)+" collides with the path of perspective "+quoteOrEmpty(prior)+" — journals would collapse (RAT-PE-F2)")
			}
			if _, err := os.Stat(path); err == nil {
				return store.ET1(op, "", "Journal Path", "derived journal path "+path+" already exists — evidence journals are write-once after entering the evidence estate (A1-O2); a re-run writes new paths, never overwrites recorded evidence")
			}
			seenPaths[path] = p
			plan = append(plan, executionPlan{perspective: p, question: q, path: path})
		}
	}
	reportPath := derivePerspectivesReportPath(cfg.journalOut)
	if _, err := os.Stat(reportPath); err == nil {
		return store.ET1(op, "", "Report Path", "comparative report path "+reportPath+" already exists — evidence artefacts are write-once (A1-O2)")
	}
	for _, pl := range plan {
		if pl.path == reportPath {
			return store.ET1(op, "", "Report Path", "comparative report path collides with a per-perspective journal path — artefacts would collapse (RAT-PE-F2)")
		}
	}
	// — Live-transport capture guards (ADDENDUM-05 lineage; A1-O2): each
	// planned run derives its own write-once capture directory; a directory
	// that already exists, or that collides across the plan, is refused
	// before any run executes.
	if cfg.provider == "llm" {
		seenCaptures := make(map[string]string)
		for _, pl := range plan {
			capture := deriveCaptureDir(pl.path)
			if prior, ok := seenCaptures[capture]; ok {
				return store.ET1(op, "", "Capture Path", "derived capture directory for perspective "+quoteOrEmpty(pl.perspective)+" question "+quoteOrEmpty(pl.question)+" collides with the capture directory of perspective "+quoteOrEmpty(prior)+" — transport captures would collapse (A1-O2)")
			}
			if _, err := os.Stat(capture); err == nil {
				return store.ET1(op, "", "Capture Path", "derived capture directory "+capture+" already exists — live transport captures are write-once evidence artefacts (A1-O2); a re-run writes new paths, never overwrites recorded captures")
			}
			seenCaptures[capture] = pl.perspective
		}
	}

	// — Per-perspective execution: the declared perspective and its declared
	// question of record are bound into the run configuration and the
	// unchanged single-run path executes them independently (§3 per-perspective
	// runtime execution; §4 non-goals — the execution body is untouched; the
	// PC-02 conditioning bundle is constructed generically inside run()).
	executions := make([]perspectiveExecution, 0, len(plan))
	for _, pl := range plan {
		perCfg := cfg
		perCfg.multiPerspective = false
		perCfg.perspectiveName = pl.perspective
		perCfg.question = pl.question
		perCfg.journalOut = pl.path
		if err := run(perCfg); err != nil {
			return fmt.Errorf("perspective execution %s question %s: %w", pl.perspective, quoteOrEmpty(pl.question), err)
		}
		data, err := os.ReadFile(pl.path)
		if err != nil {
			return store.ET1(op, "", "Journal", fmt.Sprintf("perspective execution %s question %s produced no readable journal: %v", pl.perspective, quoteOrEmpty(pl.question), err))
		}
		j, err := journal.Verify(data)
		if err != nil {
			return store.ET1(op, "", "Journal", fmt.Sprintf("perspective execution %s question %s journal does not verify: %v", pl.perspective, quoteOrEmpty(pl.question), err))
		}
		executions = append(executions, perspectiveExecution{
			DeclaredPerspective: pl.perspective,
			Question:            pl.question,
			PerspectiveRecord:   j.Perspective.PerspectiveID,
			JournalPath:         pl.path,
			Journal:             j,
		})
	}

	// — PE-D5 comparative difference report (§8), derived from the recorded
	// journal data only.
	report, err := buildPerspectivesReport(desc, descDigest, cfg.example, executions)
	if err != nil {
		return err
	}
	data, err := yaml.Marshal(report)
	if err != nil {
		return store.ET1(op, "", "Report", "comparative report does not marshal: "+err.Error())
	}
	if err := os.WriteFile(reportPath, data, 0o644); err != nil {
		return store.ET1(op, "", "Report", "write comparative report: "+err.Error())
	}
	fmt.Printf("perspective executions: %d\n", len(executions))
	fmt.Printf("comparative report: %s\n", reportPath)
	for _, c := range report.ComparativeOutcomes {
		fmt.Printf("compare %s: %s\n", c.ComparedEstate, c.Verdict)
	}
	return nil
}

// buildPerspectivesReport derives the PE-D5 report from verified journals.
// Every guard here is a fail-closed refusal against recording an incomplete
// or collapsed comparative estate (RAT-PE-F2/F3/F4/F5 posture).
func buildPerspectivesReport(desc *descriptor.Descriptor, descDigest, exampleID string, executions []perspectiveExecution) (*perspectiveReport, error) {
	const op = "lrv.multiperspective.report"
	if desc == nil || descDigest == "" {
		return nil, store.ET1(op, "", "Descriptor", "the comparative report requires the descriptor of record and its digest — the shared descriptor digest is mandatory carriage (PERSPECTIVE-EXECUTION-01 §7)")
	}
	if len(executions) == 0 {
		return nil, store.ET1(op, "", "Executions", "the comparative report requires at least one perspective execution")
	}
	summaries := make([]perspectiveExecutionSummary, 0, len(executions))
	resultDigests := make([]string, 0, len(executions))
	proposalDigests := make([]string, 0, len(executions))
	candidateDigests := make([]string, 0, len(executions))
	governanceDigests := make([]string, 0, len(executions))
	perspectiveDigests := make([]string, 0, len(executions))
	for _, e := range executions {
		j := e.Journal
		// RAT-PE-F4 — every compared digest must be recorded; a summary with
		// an unrecorded digest is refused, never narrated into existence.
		if j.Digest == "" || j.Perspective.ExecutionDigest == "" || j.Result.ResultDigest == "" ||
			j.Proposals.Digest == "" || j.Candidates.Digest == "" || j.Governance.Digest == "" {
			return nil, store.ET1(op, "", "Digest", fmt.Sprintf("perspective execution %s carries an unrecorded compared digest — the comparative report is derived from recorded digests only; a missing digest is refused (RAT-PE-F4)", e.DeclaredPerspective))
		}
		// RAT-PE-F3 — each perspective execution carries its own replay
		// evidence; a journal without a replay transcript is refused (the
		// per-perspective replay evidence is never merged or dropped).
		if len(j.Replay) == 0 {
			return nil, store.ET1(op, "", "Replay", fmt.Sprintf("perspective execution %s carries no replay transcript — per-perspective replay evidence is mandatory and independent (RAT-PE-F3; §7)", e.DeclaredPerspective))
		}
		// RAT-PE-F5 — every perspective execution retains the governance
		// handoff; a journal without the J-13 boundary is refused.
		if j.Governance.Boundary == "" {
			return nil, store.ET1(op, "", "Governance", fmt.Sprintf("perspective execution %s carries no governance boundary — the RS-15 handoff is mandatory per perspective execution; no governance bypass exists (RAT-PE-F5; AC-PE-7)", e.DeclaredPerspective))
		}
		// RAT-PE-F1 — perspective identity preserved: the executed record id
		// must carry the declared perspective name.
		if !strings.Contains(strings.ToLower(j.Perspective.PerspectiveID), strings.ToLower(e.DeclaredPerspective)) {
			return nil, store.ET1(op, "", "Perspective Identity", fmt.Sprintf("perspective execution %s executed record %s — the executed perspective-record identity does not carry the declared perspective name; perspective identity is lost and the run is refused (RAT-PE-F1; AC-PE-6)", e.DeclaredPerspective, j.Perspective.PerspectiveID))
		}
		reproduced, diverged := 0, 0
		for _, r := range j.Replay {
			switch r.Result {
			case journal.ReplayResultReproduced:
				reproduced++
			case journal.ReplayResultDiverged:
				diverged++
			}
		}
		summaries = append(summaries, perspectiveExecutionSummary{
			DeclaredPerspective:       e.DeclaredPerspective,
			Question:                  e.Question,
			PerspectiveRecord:         j.Perspective.PerspectiveID,
			Journal:                   e.JournalPath,
			JournalDigest:             j.Digest,
			PerspectiveDigest:         j.Perspective.ExecutionDigest,
			UnderstandingResultDigest: j.Result.ResultDigest,
			Findings:                  j.Result.Findings,
			ProposedAssertions:        j.Result.ProposedAssertions,
			ProposedRelationships:     j.Result.ProposedRelationships,
			ProposalEstateDigest:      j.Proposals.Digest,
			Proposals:                 j.Proposals.Count,
			CandidateEstateDigest:     j.Candidates.Digest,
			Candidates:                j.Candidates.Count,
			GovernanceIntakeDigest:    j.Governance.Digest,
			ReplayEntries:             len(j.Replay),
			ReplayReproduced:          reproduced,
			ReplayDiverged:            diverged,
		})
		resultDigests = append(resultDigests, j.Result.ResultDigest)
		proposalDigests = append(proposalDigests, j.Proposals.Digest)
		candidateDigests = append(candidateDigests, j.Candidates.Digest)
		governanceDigests = append(governanceDigests, j.Governance.Digest)
		perspectiveDigests = append(perspectiveDigests, j.Perspective.ExecutionDigest)
	}
	outcomes := []estateComparison{
		compareEstate("Perspective Execution", perspectiveDigests),
		compareEstate("Understanding Result", resultDigests),
		compareEstate("Proposal Estate", proposalDigests),
		compareEstate("Candidate Estate", candidateDigests),
		compareEstate("Governance Intake", governanceDigests),
	}
	disclosures := []string{
		"Comparative verdicts are derived from recorded journal digests only (AC-PE-9 / RAT-PE-F4): no divergence is narrated into existence.",
		"The Contradictory verdict is reserved: it requires a recorded contradiction surface, and the journal of record exposes relationship counts only (no classes); a Different verdict therefore stands unless a contradiction surface is recorded — the limitation is disclosed, never fabricated.",
		"Per-perspective journals share the descriptor digest of record (PERSPECTIVE-EXECUTION-01 §7); each carries its own independent replay transcript (§7).",
		"Execution-path selection only (PERSPECTIVE-EXECUTION-01 §4): candidate logic, governance, replay semantics, discovery behaviour and understanding generation are unchanged.",
		"Question execution model: Independent Runs (PC-02 EXECUTION-01 §5) — every executed question ran as an independent run under its declared perspective, and the PC-02 conditioning bundle (PI-1..PI-5) entered generation input on every execution.",
	}
	if len(executions) == 1 {
		disclosures = append(disclosures, "The descriptor of record declares a single perspective — a plurality execution was not declared, so the comparative outcomes reflect one execution and no cross-perspective comparison exists.")
	}
	declared := make([]string, len(desc.Perspectives))
	copy(declared, desc.Perspectives)
	return &perspectiveReport{
		Schema:                 perspectiveReportSchema,
		ExecutionMode:          "Multi-Perspective",
		DescriptorIdentity:     desc.ID,
		DescriptorDigest:       descDigest,
		SharedDescriptorDigest: true,
		ExampleIdentity:        exampleID,
		DeclaredPerspectives:   declared,
		PerspectiveExecutions:  summaries,
		ComparativeOutcomes:    outcomes,
		Disclosures:            disclosures,
	}, nil
}

func splitIDs(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// parseWeights parses the declared -perspective-weights surface (MPV-RL-1
// §4): comma-separated positive floats, one per perspective-set member,
// consumed exactly as declared. A non-positive or unparsable weight is a
// surface refusal — weights are never repaired, defaulted or clamped. Empty
// input declares no weights (lawful under every strategy except weighted).
func parseWeights(s string) ([]float64, error) {
	parts := splitIDs(s)
	if len(parts) == 0 {
		return nil, nil
	}
	weights := make([]float64, 0, len(parts))
	for _, p := range parts {
		w, err := strconv.ParseFloat(p, 64)
		if err != nil {
			return nil, fmt.Errorf("weight %q is not a positive number — weights are declared inputs, never repaired (MPV-RL-1 §4): %w", p, err)
		}
		if w <= 0 {
			return nil, fmt.Errorf("weight %q is not positive — weights must be positive floats, one per perspective-set member (MPV-RL-1 §4)", p)
		}
		weights = append(weights, w)
	}
	return weights, nil
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

// run executes one complete journal run and writes the rendered journal.
// run executes the LRV corpus harness. When the run requests perspective
// multiplexing, it dispatches to runMultiPerspective (execution-path
// selection only — the single-run body below is unchanged).
func run(cfg runConfig) error {
	const op = "lrv.run"
	if cfg.multiPerspective {
		return runMultiPerspective(cfg)
	}
	// — Descriptor bridge (A1-REALISATION-01 §5): Load → Validate → Digest
	// before any runtime stage executes. Every refusal here is fail-closed: a
	// refused descriptor produces no runtime inputs, no estate writes and no
	// journal (AC-A1-R-8). Without a descriptor the run executes the P4
	// interim CLI-flag carriage (disclosed at the journal's Descriptor
	// Posture surface; recorded-journal digests reproduce byte-for-byte).
	var desc *descriptor.Descriptor
	var descDigest string
	posture := journal.DescriptorPostureCLIFlag
	if cfg.descriptorPath != "" {
		if len(cfg.overridingFlags) > 0 {
			return fmt.Errorf("descriptor/runtime mismatch: -descriptor cannot be combined with %s — the descriptor of record drives the example identity and the lens chain; a contradictory carriage is refused, never silently resolved (RAT-A1-R-F4)", strings.Join(cfg.overridingFlags, ", "))
		}
		d, digest, err := descriptor.LoadValidated(cfg.descriptorPath)
		if err != nil {
			return fmt.Errorf("descriptor refused before runtime execution: %w", err)
		}
		if d.Evidence.Posture == descriptor.EvidencePostureNone {
			return fmt.Errorf("descriptor %s declares the No-Evidence posture — the realised working-set model requires a declared basis; execution of the No-Evidence posture is deferred and disclosed, never silently defaulted (DV-3)", d.ID)
		}
		desc, descDigest = d, digest
		posture = journal.DescriptorPostureDriven
	}

	// — PC-02 binding guards (EXECUTION-01 §4/§5): a named-perspective run
	// requires the descriptor of record; a question-qualified run resolves a
	// declared question of record. Both refusals are fail-closed binding
	// failures before any runtime stage executes.
	if cfg.perspectiveName != "" && desc == nil {
		return store.ET1(op, "", "Perspective", "a named perspective execution requires a descriptor of record — the declared perspectives are the only lawful execution identities; a hard-coded perspective list is refused (AC-A1-R-7; PC-02 EXECUTION-01 §4)")
	}
	if cfg.question != "" {
		if desc == nil {
			return store.ET1(op, "", "Question", "a question-qualified run requires a descriptor of record — the declared questions are the only lawful reasoning goals; a question without a declared source is refused (PC-02 EXECUTION-01 §5)")
		}
		declaredQuestion := false
		for _, q := range desc.Questions {
			if q == cfg.question {
				declaredQuestion = true
				break
			}
		}
		if !declaredQuestion {
			return store.ET1(op, "", "Question", fmt.Sprintf("reasoning question %s is not a declared question of the descriptor of record — questions are consumed exactly as declared, never repaired or defaulted; an undeclared question is a binding failure and is refused (BINDING FAILURE; PC-02 EXECUTION-01 §5)", quoteOrEmpty(cfg.question)))
		}
	}

	// — MPV-RL-1 binding guards (§3/§4/§5): a perspective-set formation
	// requires the descriptor of record; every declared member must be a
	// declared perspective of the descriptor of record (a binding selection
	// over descriptor content, never a hard-coded list); case-insensitive
	// duplicate members are refused (identities would collapse); the declared
	// conflict strategy must be a member of the vocabulary of record — an
	// undeclared or absent strategy is refused (no implicit conflict
	// behaviour exists); declared weights must match the members one-for-one.
	// A single-member set is not a multi-perspective formation: it degrades to
	// the single-perspective posture (PC-02) before conditioning construction
	// so it flows through the unchanged single path (disclosed in the journal).
	if len(cfg.perspectiveSet) > 0 {
		if desc == nil {
			return store.ET1(op, "", "Perspective Set", "a perspective-set formation requires a descriptor of record — the declared perspectives are the only lawful set members; a hard-coded perspective set is refused (MPV-RL-1 §3)")
		}
		members := make([]string, 0, len(cfg.perspectiveSet))
		seenMembers := make(map[string]bool, len(cfg.perspectiveSet))
		for _, name := range cfg.perspectiveSet {
			key := strings.ToLower(name)
			if key == "" {
				return store.ET1(op, "", "Perspective Set", "a declared perspective-set member is empty — perspective identity cannot be attributed; the declared set is consumed exactly as declared (MPV-RL-1A)")
			}
			declaredName := ""
			for _, p := range desc.Perspectives {
				if strings.ToLower(p) == key {
					declaredName = p
					break
				}
			}
			if declaredName == "" {
				return store.ET1(op, "", "Perspective Set", fmt.Sprintf("perspective-set member %s is not a declared perspective of the descriptor of record — set members are consumed exactly as declared, never repaired or defaulted; an undeclared member is a binding failure and is refused (MPV-RL-1 §3; BINDING FAILURE)", quoteOrEmpty(name)))
			}
			if seenMembers[key] {
				return store.ET1(op, "", "Perspective Set", fmt.Sprintf("perspective-set member %s collides with a previously declared member — perspective identities would collapse (MPV-RL-1A)", quoteOrEmpty(name)))
			}
			seenMembers[key] = true
			members = append(members, declaredName)
		}
		if !generation.ConflictStrategyMember(cfg.conflictStrategy) {
			return store.ET1(op, "", "Conflict Strategy", fmt.Sprintf("conflict strategy %s is not a member of the conflict-strategy vocabulary of record — a perspective set declares its strategy explicitly, never defaulted (no implicit conflict behaviour exists, MPV-RL-1 §5; vocabulary: %s)", quoteOrEmpty(cfg.conflictStrategy), strings.Join(generation.ConflictStrategyVocabulary, ", ")))
		}
		if len(cfg.perspectiveWeights) > 0 && len(cfg.perspectiveWeights) != len(members) {
			return store.ET1(op, "", "Perspective Weights", fmt.Sprintf("-perspective-weights declares %d weights but the perspective set declares %d members — one positive weight per member (MPV-RL-1 §4)", len(cfg.perspectiveWeights), len(members)))
		}
		if cfg.conflictStrategy == "weighted" && len(cfg.perspectiveWeights) != len(members) {
			return store.ET1(op, "", "Perspective Weights", fmt.Sprintf("the declared conflict strategy %q requires one positive weight per declared member; %d weights declared over %d members (MPV-RL-1 §4)", cfg.conflictStrategy, len(cfg.perspectiveWeights), len(members)))
		}
		if len(members) == 1 {
			// — Single-member degrade: not a multi-perspective formation. The
			// declared member becomes the single declared perspective and the
			// unchanged PC-02 single path executes it (disclosed in the journal).
			cfg.perspectiveName = members[0]
			cfg.perspectiveSet = nil
			cfg.conflictStrategy = ""
			cfg.perspectiveWeights = nil
		}
	}

	// — Runtime-input binding (A1-D4): the descriptor of record drives the
	// example identity, the reasoning-goal question, the lens chain and the
	// declared evidence corpus. There is no example-specific branch here —
	// every binding is the same generic derivation over descriptor data
	// (AC-A1-R-7).
	exampleID := cfg.example
	lensIDs := cfg.lensIDs
	aim := "Determine what the admitted estate establishes about the example question."
	if desc != nil {
		exampleID = desc.ID
		lensIDs = desc.Lenses
		aim = desc.Questions[0]
		if cfg.question != "" {
			aim = cfg.question
		}
	}

	// — Storage substrate. The harness crafts its own estate into its own
	// root; nothing outside is touched.
	root := cfg.root
	if root == "" {
		dir, err := os.MkdirTemp("", "lrv-harness-*")
		if err != nil {
			return fmt.Errorf("create temp root: %w", err)
		}
		defer os.RemoveAll(dir)
		root = dir
	}
	provider, err := fs.Open(root)
	if err != nil {
		return fmt.Errorf("open filesystem provider: %w", err)
	}

	perspectiveID := "fa-perspective-lrv-" + strings.ToLower(exampleID)
	// Perspective multiplexing (PERSPECTIVE-EXECUTION-01 §3): a multiplexed
	// execution binds the declared perspective into the perspective-record
	// identity — the declared perspective name is carried in the record id,
	// so perspective identity is preserved end to end (AC-PE-6) and each
	// perspective executes over its own perspective record. The single-path
	// derivation (no perspective name) is unchanged.
	if cfg.perspectiveName != "" {
		perspectiveID += "-" + strings.ToLower(cfg.perspectiveName)
	}
	// — RS-9 provider construction (ADDENDUM-05 lineage): the deterministic
	// echo provider of record is the default; the live capture-and-pin
	// transport activates only on explicit selection, binds its declared
	// quotations from the descriptor of record's declared evidence content,
	// and captures its raw transport into a derived write-once capture
	// directory. Provider selection is harness infrastructure, not a bridge
	// change; the echo path is byte-identical to every recorded run.
	var prov generation.Provider = generation.NewEchoProvider("generation-echo", "v1")
	providerKey := "generation-echo"
	// llmLive marks the live capture-and-pin transport; its provider is
	// constructed per attempt inside the bounded recovery loop (POSTURE-REVIEW-01
	// PR-5), because each attempt owns a fresh write-once capture directory and
	// a declared execution salt. The quotations of record are bound here,
	// before any runtime stage, exactly as before.
	var quotations map[string]string
	llmLive := false
	switch cfg.provider {
	case "", "echo":
		// the deterministic provider of record — every recorded digest invariant
		// executes here
	case "llm":
		if desc == nil {
			return store.ET1(op, "", "Provider", "the live transport requires a descriptor of record — its declared quotations are bound from descriptor evidence; a descriptor-less live run is refused before any runtime stage")
		}
		quotations = make(map[string]string, len(desc.Evidence.Records))
		for _, ev := range desc.Evidence.Records {
			quotations["FA-ASSERTION/asrt-lrv-"+strings.ToLower(ev.ID)] = ev.Content
		}
		llmLive = true
		providerKey = "ollama"
	default:
		return store.ET1(op, "", "Provider", fmt.Sprintf("provider selection %q is not a declared provider — echo or llm; an unknown selection is refused, never silently defaulted (ADDENDUM-05 lineage)", cfg.provider))
	}

	inv := perspective.Invocation{
		RequestedBy:    "lrv-harness",
		ExecutedBy:     "lrv-harness",
		Provider:       providerKey,
		KnowledgeState: "register-baseline-18",
		ReasoningGoal:  aim,
	}

	// — Craft the declared perspective and lens records through the
	// validated admission path.
	if err := craftPerspective(provider, perspectiveID, lensIDs); err != nil {
		return err
	}
	for _, id := range lensIDs {
		if err := craftLens(provider, id); err != nil {
			return err
		}
	}

	// — RS-3: perspective execution.
	loaded, err := perspective.Load(provider, perspectiveID)
	if err != nil {
		return fmt.Errorf("load perspective: %w", err)
	}
	exec, err := perspective.Invoke(loaded, inv)
	if err != nil {
		return fmt.Errorf("invoke perspective: %w", err)
	}

	// — RS-4: initial working set over the declared corpus (the declared
	// basis is a run input — descriptor-declared evidence on descriptor-driven
	// runs, the harness reference corpus on the CLI-flag carriage; the runtime
	// never widens it) and the M-C1-3 weighted evaluation over the declared
	// canonical confidence basis.
	var corpus []gen.RecordReference
	if desc != nil {
		corpus = make([]gen.RecordReference, 0, len(desc.Evidence.Records))
		for _, ev := range desc.Evidence.Records {
			corpus = append(corpus, gen.RecordReference{
				TargetClass: "FA-ASSERTION",
				Identifier:  "asrt-lrv-" + strings.ToLower(ev.ID),
			})
		}
	} else {
		corpus = []gen.RecordReference{
			{TargetClass: "FA-ASSERTION", Identifier: "asrt-lrv-001"},
			{TargetClass: "FA-ASSERTION", Identifier: "asrt-lrv-002"},
			{TargetClass: "FA-ASSERTION", Identifier: "asrt-lrv-003"},
		}
	}

	// — PC-02 conditioning construction (EXECUTION-01 §4): a named-perspective
	// execution binds PI-1..PI-5 as actual generation inputs, derived
	// generically from descriptor data — no example-specific branch exists
	// (AC-A1-R-7 / AC-PCX-4 posture). PI-4 is the declared prioritisation
	// order over the admitted corpus: the binding's evidence order when
	// declared (an Evidence Subset is lawful under PI-4), the declared record
	// order otherwise. Declared confidence families are validated against the
	// vocabulary of record at binding time (CONFIDENCE FAILURE, RAT-PCX-F3);
	// families ride the compound reference key and remain independent of any
	// confidence value (ADDENDUM-02 §6).
	// Declared confidence families of the descriptor of record (PC-02
	// EXECUTION-01 §7; RISK-01 Determination A): validated against the
	// vocabulary of record at binding time for every descriptor-driven run —
	// conditioned or not — and made visible at the J-4 input surface. Declared
	// families are consumed exactly as declared, never invented or coerced; an
	// unknown family is a confidence failure and is refused (CONFIDENCE
	// FAILURE; RAT-PCX-F3). Families ride the compound reference key and
	// remain independent of any confidence value (ADDENDUM-02 §6).
	families := map[string]string{}
	if desc != nil {
		for _, ev := range desc.Evidence.Records {
			if ev.ConfidenceFamily == "" {
				continue
			}
			if !generation.ConfidenceFamilyVocabularyMember(ev.ConfidenceFamily) {
				return store.ET1(op, "", "Confidence Family", fmt.Sprintf("descriptor evidence record %s declares confidence family %s which is not a member of the confidence-family vocabulary of record — declared families are consumed exactly as declared, never invented or coerced; an unknown family is a confidence failure and is refused (CONFIDENCE FAILURE; RAT-PCX-F3; PC-02 EXECUTION-01 §7)", ev.ID, quoteOrEmpty(ev.ConfidenceFamily)))
			}
			families["FA-ASSERTION/asrt-lrv-"+strings.ToLower(ev.ID)] = ev.ConfidenceFamily
		}
	}
	var conditioning *generation.Conditioning
	if cfg.perspectiveName != "" {
		binding := desc.PerspectiveBindings[cfg.perspectiveName]
		prioritisation := make([]gen.RecordReference, 0, len(corpus))
		if len(binding.Evidence) > 0 {
			for _, id := range binding.Evidence {
				prioritisation = append(prioritisation, gen.RecordReference{
					TargetClass: "FA-ASSERTION",
					Identifier:  "asrt-lrv-" + strings.ToLower(id),
				})
			}
		} else {
			prioritisation = append(prioritisation, corpus...)
		}
		conditioning = &generation.Conditioning{
			DeclaredPerspective:    cfg.perspectiveName,
			LensChain:              lensIDs,
			ReasoningQuestion:      aim,
			PerspectiveExplanation: binding.Explanation,
			EvidencePrioritisation: prioritisation,
			ConfidenceFamilies:     families,
		}
	} else if len(cfg.perspectiveSet) > 0 {
		// — MPV-RL-1 multi-perspective conditioning construction (MPV-RL-1A/1B):
		// every declared member enters generation exactly as declared, in
		// declared order, with its declared explanation and weight; the declared
		// conflict strategy rides the set (no default — MPV-RL-1 §5). PI-4 is
		// the merged declared prioritisation: each member's declared evidence
		// order first (in member order), then the remaining corpus records in
		// declared corpus order — deduplicated on the compound reference, never
		// repaired. The conditioning bundle is derived generically from
		// descriptor data — no example-specific branch exists (AC-A1-R-7).
		members := make([]generation.PerspectiveCarriage, 0, len(cfg.perspectiveSet))
		prioritisation := make([]gen.RecordReference, 0, len(corpus))
		seenRefs := make(map[string]bool, len(corpus))
		addRef := func(ref gen.RecordReference) {
			key := ref.TargetClass + "\x00" + ref.Identifier
			if seenRefs[key] {
				return
			}
			seenRefs[key] = true
			prioritisation = append(prioritisation, ref)
		}
		for i, name := range cfg.perspectiveSet {
			binding := desc.PerspectiveBindings[name]
			var weight float64
			if i < len(cfg.perspectiveWeights) {
				weight = cfg.perspectiveWeights[i]
			}
			members = append(members, generation.PerspectiveCarriage{
				Name:        name,
				Explanation: binding.Explanation,
				Weight:      weight,
			})
			for _, id := range binding.Evidence {
				addRef(gen.RecordReference{
					TargetClass: "FA-ASSERTION",
					Identifier:  "asrt-lrv-" + strings.ToLower(id),
				})
			}
		}
		for _, ref := range corpus {
			addRef(ref)
		}
		conditioning = &generation.Conditioning{
			PerspectiveSet:         members,
			ConflictStrategy:       cfg.conflictStrategy,
			LensChain:              lensIDs,
			ReasoningQuestion:      aim,
			EvidencePrioritisation: prioritisation,
			ConfidenceFamilies:     families,
		}
	}
	// — LV-1 lens vocabulary carriage (RL-1) and LV-2 lens conditioning
	// carriage (RL-2): the declared vocabulary and declared conditioning
	// surface of each lens in the declared chain resolve at binding time
	// through the runtime (lens.ResolveVocabulary / lens.ResolveConditioning —
	// runtime placement D-L1) and enter generation as actual conditioning
	// inputs, mirroring the PC-02 PI-1..PI-5 posture. A chain of lenses
	// without declared vocabulary resolves an empty carriage on both surfaces:
	// the conditioned derivation stays byte-identical to every recorded
	// conditioned run (RL1 §11). Unconditioned runs carry no carriage.
	//
	// The loaded lens records are resolved whenever a lens chain is declared
	// (read-only) so the chain of record can be carried into the Understanding
	// Event below — closing the LC-5 gap of record (WithLensChain ratified but
	// never invoked). This wiring fires for ANY run with a declared non-empty
	// lens chain, so conditioned-lens arms' event digests change (expected);
	// NoLens arms carry no chain and stay byte-identical.
	loadedLenses := make([]*lens.Loaded, 0, len(lensIDs))
	for _, id := range lensIDs {
		l, err := lens.Load(provider, id)
		if err != nil {
			return fmt.Errorf("load lens %s: %w", id, err)
		}
		loadedLenses = append(loadedLenses, l)
	}
	if conditioning != nil && len(loadedLenses) > 0 {
		vocab, err := lens.ResolveVocabulary(loadedLenses)
		if err != nil {
			return fmt.Errorf("resolve lens vocabulary: %w", err)
		}
		conditioning.LensVocabularies = vocab
		lcond, err := lens.ResolveConditioning(loadedLenses)
		if err != nil {
			return fmt.Errorf("resolve lens conditioning: %w", err)
		}
		conditioning.LensConditionings = lcond
	}
	ws, err := perspective.FormInitialWorkingSet(exec, inv, corpus)
	if err != nil {
		return fmt.Errorf("form initial working set: %w", err)
	}
	canonical := make([]perspective.CanonicalConfidence, 0, len(ws.Items))
	for i, item := range ws.Items {
		conf := []string{"0.86", "0.75", "0.91"}[i%3]
		canonical = append(canonical, perspective.CanonicalConfidence{Reference: item.Reference, Confidence: conf})
	}
	ev, err := perspective.EvaluateWorkingSet(ws, exec, canonical)
	if err != nil {
		return fmt.Errorf("evaluate working set: %w", err)
	}

	// — RS-5/RS-6: lens chain execution and interpretive synthesis.
	req := lens.Request{Invocation: inv, FlowType: "Serial"}
	le, err := lens.Execute(provider, req, ws, exec, ev)
	if err != nil {
		return fmt.Errorf("lens chain execution: %w", err)
	}
	syn, err := lens.Synthesise(le, ev)
	if err != nil {
		return fmt.Errorf("interpretive synthesis: %w", err)
	}

	// — RS-7/RS-8: reasoning goal and strategy resolution.
	g, err := generation.ResolveReasoningGoal(syn)
	if err != nil {
		return fmt.Errorf("resolve reasoning goal: %w", err)
	}
	decl := generation.StrategyDeclaration{
		ID:            "lrv-harness-strategy",
		Version:       "v1",
		SchemaVersion: generation.URSchemaVersion,
		Vocabularies: generation.StrategyVocabularies{
			FindingClasses:              []string{"Structural", "Procedural", "Anomaly"},
			ProposalClasses:             []string{"Primary", "Supporting"},
			StatusRecommendationClasses: []string{"Adopt", "Hold", "Discard"},
			RelationshipTypes:           []string{"Supports", "Contradicts"},
		},
	}
	strategy, err := generation.ResolveStrategy(g, decl)
	if err != nil {
		return fmt.Errorf("resolve strategy: %w", err)
	}

	// — RS-9/RS-10: provider execution and the validated understanding
	// result. The provider owns its content; the runtime validates it (RS-10)
	// and never rewrites it. The live transport executes through the bounded
	// salted recovery loop (POSTURE-REVIEW-01 PR-5): mechanical gate refusals
	// and provider refusals trigger declared, recorded, bounded retries; the
	// echo path of record is untouched and byte-identical to every recorded
	// run.
	var x *generation.ProviderExecution
	var recovery *llmRecovery
	providerReq := generation.ProviderRequest{Goal: g, Strategy: strategy, WorkingSet: ws, Conditioning: conditioning}
	if llmLive {
		xp, rec, exErr := executeLLMWithRecovery(cfg, quotations, providerReq)
		if exErr != nil {
			return fmt.Errorf("execute provider: %w", exErr)
		}
		x, recovery = xp, rec
	} else {
		xp, err := generation.ExecuteProvider(prov, providerReq)
		if err != nil {
			return fmt.Errorf("execute provider: %w", err)
		}
		x = xp
	}

	// — RS-12: the understanding event carries the chain through the
	// ratified constructors and completes as history.
	evt, err := understandingevent.NewEvent("fa-understanding-event-" + strings.ToLower(exampleID))
	if err != nil {
		return fmt.Errorf("new understanding event: %w", err)
	}
	evt, err = understandingevent.WithDrivingPerspective(evt, &gen.RecordReference{TargetClass: "FA-PERSPECTIVE", Identifier: perspectiveID})
	if err != nil {
		return fmt.Errorf("carry driving perspective: %w", err)
	}
	// — LC-5 closure (RL-2): a declared non-empty lens chain is carried into
	// the Understanding Event through the ratified WithLensChain constructor
	// before completion — the applied-lens chain of record is carried as
	// provenance, never implied. Serial is the declared flow type of every
	// harness execution of record.
	if len(loadedLenses) > 0 {
		lensEntries := make([]understandingevent.LensEntry, 0, len(loadedLenses))
		for i, id := range lensIDs {
			lensEntries = append(lensEntries, understandingevent.LensEntry{
				Lens:     id,
				Version:  loadedLenses[i].Record.Version,
				Position: i,
				FlowType: "Serial",
			})
		}
		evt, err = understandingevent.WithLensChain(evt, lensEntries)
		if err != nil {
			return fmt.Errorf("carry lens chain: %w", err)
		}
	}
	evt, err = generation.CarryGoal(evt, g)
	if err != nil {
		return fmt.Errorf("carry goal: %w", err)
	}
	evt, err = generation.CarryStrategy(evt, strategy)
	if err != nil {
		return fmt.Errorf("carry strategy: %w", err)
	}
	evt, err = generation.CarryProviderExecution(evt, x)
	if err != nil {
		return fmt.Errorf("carry provider execution: %w", err)
	}
	if cfg.confidence != "" {
		evt, err = understandingevent.WithUnderstandingConfidence(evt, cfg.confidence)
		if err != nil {
			return fmt.Errorf("carry understanding confidence: %w", err)
		}
	}
	evt, err = understandingevent.Complete(evt)
	if err != nil {
		return fmt.Errorf("complete understanding event: %w", err)
	}
	eventEnvelope, err := understandingevent.RenderEnvelope(evt, testRevision)
	if err != nil {
		return fmt.Errorf("render event envelope: %w", err)
	}
	eventDigest := sha256Hex(eventEnvelope)

	// — RS-11/RS-13/RS-14/RS-15: proposals, candidates, engram candidate,
	// governance handoff — conditions, never records (nothing is written
	// to the estate).
	proposals, err := generation.GenerateProposals(strategy, x)
	if err != nil {
		return fmt.Errorf("generate proposals: %w", err)
	}
	candidates, err := generation.GenerateCandidates(strategy, x, proposals, evt)
	if err != nil {
		return fmt.Errorf("generate candidates: %w", err)
	}
	engram, err := generation.GenerateEngramCandidate(evt, candidates)
	if err != nil {
		return fmt.Errorf("generate engram candidate: %w", err)
	}
	handoff, err := generation.GenerateGovernanceHandoff(evt, engram)
	if err != nil {
		return fmt.Errorf("generate governance handoff: %w", err)
	}

	// — J-14: every replayable stage re-derives through its realised Replay
	// twin. A replay refusal aborts the run fail-closed: no journal is
	// emitted over unverifiable replay (RAT-H1-F4 posture). A replayed
	// digest that does not reproduce its original is recorded as Diverged —
	// divergence is evidence, never narrative — and the journal carries it;
	// the harness does not silently rewrite a divergence as a reproduction.
	var replayEntries []journal.ReplayEntry
	replay := func(stage, original, replayed string) {
		result := journal.ReplayResultReproduced
		if original != replayed {
			result = journal.ReplayResultDiverged
		}
		replayEntries = append(replayEntries, journal.ReplayEntry{
			Stage: stage, OriginalDigest: original, ReplayDigest: replayed, Result: result,
		})
	}
	exec2, err := perspective.Invoke(loaded, inv)
	if err != nil {
		return fmt.Errorf("replay perspective execution: %w", err)
	}
	replay(journal.StagePerspectiveExecution, exec.Digest, exec2.Digest)
	ws2, err := perspective.FormInitialWorkingSet(exec, inv, corpus)
	if err != nil {
		return fmt.Errorf("replay working set: %w", err)
	}
	replay(journal.StageWorkingSet, ws.Digest, ws2.Digest)
	ev2, err := perspective.EvaluateWorkingSet(ws, exec, canonical)
	if err != nil {
		return fmt.Errorf("replay weighted evaluation: %w", err)
	}
	replay(journal.StageWeightedEvaluation, ev.Digest, ev2.Digest)
	le2, err := lens.Replay(provider, req, ws, exec, ev, le.ReplayPin())
	if err != nil {
		return fmt.Errorf("replay lens execution: %w", err)
	}
	replay(journal.StageLensExecution, le.Digest, le2.Digest)
	g2, err := generation.ReplayReasoningGoal(syn, g.Digest)
	if err != nil {
		return fmt.Errorf("replay reasoning goal: %w", err)
	}
	replay(journal.StageReasoningGoal, g.Digest, g2.Digest)
	strategy2, err := generation.ReplayStrategy(g, decl, strategy.Digest)
	if err != nil {
		return fmt.Errorf("replay strategy: %w", err)
	}
	replay(journal.StageStrategy, strategy.Digest, strategy2.Digest)
	rp, err := generation.ReplayUnderstandingResult(x.Result.Output, strategy, g, ws, x.Result.Digest)
	if err != nil {
		return fmt.Errorf("replay understanding result: %w", err)
	}
	replay(journal.StageUnderstandingResult, x.Result.Digest, rp.Digest)
	proposals2, err := generation.ReplayProposals(strategy, x, proposals.Digest)
	if err != nil {
		return fmt.Errorf("replay proposals: %w", err)
	}
	replay(journal.StageProposalEstate, proposals.Digest, proposals2.Digest)
	candidates2, err := generation.ReplayCandidates(strategy, x, proposals, evt, candidates.Digest)
	if err != nil {
		return fmt.Errorf("replay candidates: %w", err)
	}
	replay(journal.StageCandidateEstate, candidates.Digest, candidates2.Digest)
	engram2, err := generation.ReplayEngramCandidate(evt, candidates, engram.Digest)
	if err != nil {
		return fmt.Errorf("replay engram candidate: %w", err)
	}
	replay(journal.StageEngramCandidate, engram.Digest, engram2.Digest)
	handoff2, err := generation.ReplayGovernanceHandoff(evt, engram, handoff.Digest)
	if err != nil {
		return fmt.Errorf("replay governance handoff: %w", err)
	}
	replay(journal.StageGovernanceHandoff, handoff.Digest, handoff2.Digest)

	// — Assemble the J-1..J-15 journal through the fail-closed builder.
	b := journal.NewBuilder()
	if err := b.SetIdentity(journal.Identity{
		ExampleID: exampleID, CorpusVersion: cfg.corpusVersion, ExecutedAt: cfg.executedAt,
	}); err != nil {
		return err
	}
	// — Descriptor carriage (A1-REALISATION-01 §6): the posture is mandatory
	// disclosed evidence; descriptor-driven runs additionally carry the
	// Descriptor Provenance — Digest · Schema Version · Identity · Metadata —
	// answering "What was executed?" without reviewing source code.
	if err := b.SetDescriptorPosture(posture); err != nil {
		return err
	}
	if desc != nil {
		if err := b.SetDescriptor(journal.DescriptorProvenance{
			DescriptorID:    desc.ID,
			SchemaVersion:   desc.SchemaVersion,
			Digest:          descDigest,
			Title:           desc.Title,
			Domain:          desc.Domain,
			Category:        desc.Category,
			Purpose:         desc.Purpose,
			Questions:       desc.Questions,
			Perspectives:    desc.Perspectives,
			Lenses:          desc.Lenses,
			EvidenceRecords: len(desc.Evidence.Records),
			EvidencePosture: desc.Evidence.Posture,
		}); err != nil {
			return err
		}
	}
	records := []journal.InputArtefact{
		{Class: "FA-PERSPECTIVE", Identifier: perspectiveID, Role: "Driving Perspective"},
	}
	for _, id := range lensIDs {
		records = append(records, journal.InputArtefact{Class: "FA-LENS", Identifier: id, Role: "Lens Chain Entry"})
	}
	if conditioning != nil {
		if cfg.perspectiveName != "" {
			// — PC-02 conditioning carriage (AC-PCX-1..3): PI-1, PI-3 and PI-5 are
			// disclosed at the journal input surface as conditioning records;
			// PI-2 rides the lens-chain entries above. Unconditioned runs append
			// none of these — their journals remain byte-identical to every
			// recorded run.
			records = append(records,
				journal.InputArtefact{Class: "Declared Perspective", Identifier: cfg.perspectiveName, Role: "Perspective Conditioning (PI-1)"},
				journal.InputArtefact{Class: "Reasoning Question", Identifier: aim, Role: "Perspective Conditioning (PI-3)"},
			)
			if conditioning.PerspectiveExplanation != "" {
				records = append(records, journal.InputArtefact{Class: "Perspective Explanation", Identifier: cfg.perspectiveName, Role: "Perspective Conditioning (PI-5): " + conditioning.PerspectiveExplanation})
			}
		} else if len(conditioning.PerspectiveSet) > 0 {
			// — MPV-RL-1 multi-perspective carriage (MPV-1/MPV-2): the declared
			// perspective set — every member, its declared weight and explanation
			// — and the declared conflict strategy are disclosed at the journal
			// input surface, so attribution of record is explainable from the
			// journal alone (AC-MPV-RL-10; AC-RL-5 posture carried forward).
			records = append(records, journal.InputArtefact{Class: "Reasoning Question", Identifier: aim, Role: "Perspective Conditioning (PI-3)"})
			for i, m := range conditioning.PerspectiveSet {
				role := fmt.Sprintf("Multi-Perspective Conditioning (MPV-1, member %d of %d)", i+1, len(conditioning.PerspectiveSet))
				if m.Weight > 0 {
					role += " weight " + strconv.FormatFloat(m.Weight, 'f', -1, 64)
				}
				if m.Explanation != "" {
					role += ": " + m.Explanation
				}
				records = append(records, journal.InputArtefact{Class: "Declared Perspective Set Member", Identifier: m.Name, Role: role})
			}
			records = append(records, journal.InputArtefact{Class: "Conflict Strategy", Identifier: conditioning.ConflictStrategy, Role: "Multi-Perspective Conditioning (MPV-2): " + generation.ConflictStrategyPosture(conditioning.ConflictStrategy)})
		}
		// — LV-1 carriage disclosure (RL-1): each vocabulary-carrying lens in
		// the declared chain is disclosed with its declared terms. Conditioned
		// runs without declared vocabulary append none of these — their
		// journals remain byte-identical to every recorded run.
		for _, v := range conditioning.LensVocabularies {
			records = append(records, journal.InputArtefact{Class: "Lens Vocabulary", Identifier: v.LensID, Role: "Lens Vocabulary Conditioning (LV-1): " + strings.Join(v.Terms, ", ")})
		}
	}
	corpusRole := "Corpus Assertion"
	if desc != nil {
		corpusRole = "Descriptor-Declared Evidence"
	}
	for _, ref := range corpus {
		role := corpusRole
		if conditioning != nil {
			// PI-4 carriage: the declared prioritisation rank is disclosed per
			// corpus record; a record outside the declared prioritisation is an
			// unprioritised admission, disclosed as such (never silently
			// dropped from the input surface).
			role = corpusRole + " (PI-4, unprioritised)"
			for i, p := range conditioning.EvidencePrioritisation {
				if p == ref {
					role = fmt.Sprintf("%s (PI-4, priority %d)", corpusRole, i+1)
					break
				}
			}
		}
		artefact := journal.InputArtefact{Class: ref.TargetClass, Identifier: ref.Identifier, Role: role}
		// RISK-01 Determination A (DIS-O1): the declared family of a
		// descriptor-declared record is visible at the J-4 input surface —
		// the journal is the trust surface. Records with no declared family
		// omit the field (optional-means-optional).
		if fam, ok := families[ref.TargetClass+"/"+ref.Identifier]; ok {
			artefact.ConfidenceFamily = fam
		}
		records = append(records, artefact)
	}
	records = append(records, journal.InputArtefact{Class: "Strategy Declaration", Identifier: decl.ID, Role: "Strategy Declaration"})
	if err := b.SetInputs(journal.Inputs{Records: records, WorkingSetDigest: ws.Digest}); err != nil {
		return err
	}
	if err := b.SetPerspective(journal.Perspective{
		PerspectiveID:      exec.PerspectiveID,
		PerspectiveVersion: exec.PerspectiveVersion,
		ExecutionDigest:    exec.Digest,
		WorkingSetDigest:   ws.Digest,
		EvaluationDigest:   ev.Digest,
	}); err != nil {
		return err
	}
	stages := make([]journal.LensStage, 0, len(le.Stages))
	for _, s := range le.Stages {
		stages = append(stages, journal.LensStage{
			Position: s.Position, Lens: s.Lens, Version: s.Version, Participation: s.Participation,
		})
	}
	if err := b.SetLens(journal.Lens{
		FlowType: le.FlowType, Status: le.Status,
		ExecutionDigest: le.Digest, IESDigest: le.IESDigest,
		SynthesisDigest: syn.Digest, Stages: stages,
	}); err != nil {
		return err
	}
	if err := b.SetGoal(journal.Goal{Aim: g.Aim, Digest: g.Digest}); err != nil {
		return err
	}
	if err := b.SetStrategy(journal.Strategy{ID: strategy.ID, Version: strategy.Version, Digest: strategy.Digest}); err != nil {
		return err
	}
	out := x.Result.Output
	if err := b.SetResult(journal.Result{
		ProviderKey: x.ProviderKey, ProviderVersion: x.ProviderVersion, Posture: x.Posture,
		ResultDigest: x.Result.Digest, EventDigest: eventDigest,
		ValidationOutcome: x.Result.ValidationOutcome,
		Findings:          len(out.Findings), Evidence: len(out.Evidence),
		ProposedAssertions:        len(out.ProposedAssertions),
		ProposedRelationships:     len(out.ProposedRelationships),
		ConfidenceRecommendations: len(out.ConfidenceRecommendations),
	}); err != nil {
		return err
	}
	if err := b.SetProposals(journal.Proposals{Digest: proposals.Digest, Count: len(proposals.Proposals)}); err != nil {
		return err
	}
	if err := b.SetCandidates(journal.Candidates{Digest: candidates.Digest, Count: len(candidates.Candidates)}); err != nil {
		return err
	}
	if err := b.SetEngram(journal.Engram{Digest: engram.Digest}); err != nil {
		return err
	}
	if err := b.SetGovernance(journal.Governance{Digest: handoff.Digest, Boundary: handoff.GovernanceBoundary}); err != nil {
		return err
	}
	// Replay transcript recorded above; behaviour plane disclosed absent —
	// the harness run exercises no stimulus dispatch.
	if err := b.SetBehaviourAbsent("the behaviour plane was not exercised by this harness run — no stimulus dispatch occurred; governance intake is the RS-15 handoff only"); err != nil {
		return err
	}
	if cfg.confidence != "" {
		if err := b.SetOptional(journal.StageUnderstandingConfidence, journal.OptionalPresent, "understanding confidence "+cfg.confidence+" carried on the event"); err != nil {
			return err
		}
	} else if err := b.SetOptional(journal.StageUnderstandingConfidence, journal.OptionalAbsent,
		"the run executed the Absent confidence posture — no understanding confidence was declared (ACM-3/ACM-5)"); err != nil {
		return err
	}
	if err := b.SetOptional(journal.StageEventPersistence, journal.OptionalAbsent,
		"the journal run persists no estate records — the completed event remains an unpersisted condition (RS-7..RS-15 are conditions, never records)"); err != nil {
		return err
	}
	// — POSTURE-REVIEW-01 PR-4/PR-5/PR-7: the live leg's declared variance
	// sources, recovery lineage and coverage posture are disclosed at the
	// journal — the trust surface. The echo path sets neither stage: its
	// journals remain byte-identical to every recorded run (AC-PR-1).
	if llmLive {
		if err := b.SetOptional(journal.StageQuestionCoverage, journal.OptionalPresent,
			coverageDisclosure(desc, cfg, aim)); err != nil {
			return err
		}
		if err := b.SetOptional(journal.StageProviderRecovery, journal.OptionalPresent,
			recovery.disclosure()); err != nil {
			return err
		}
	}
	for _, r := range replayEntries {
		if err := b.SetReplay(r); err != nil {
			return err
		}
	}
	j, err := b.Build()
	if err != nil {
		return fmt.Errorf("build journal: %w", err)
	}
	data, err := journal.Render(j)
	if err != nil {
		return err
	}
	if _, err := journal.Verify(data); err != nil {
		return fmt.Errorf("independent verify of the emitted journal: %w", err)
	}
	if err := os.WriteFile(cfg.journalOut, data, 0o644); err != nil {
		return fmt.Errorf("write journal: %w", err)
	}

	raised := j.RaisedCitations()
	fmt.Printf("journal: %s\n", cfg.journalOut)
	fmt.Printf("journal digest: %s\n", j.Digest)
	fmt.Printf("descriptor posture: %s\n", j.DescriptorPosture)
	if j.Descriptor != nil {
		fmt.Printf("descriptor: %s (schema v%d, digest %s)\n", j.Descriptor.DescriptorID, j.Descriptor.SchemaVersion, j.Descriptor.Digest)
	}
	fmt.Printf("stages: %d replay entries · %d proposals · %d candidates · %d raised citations\n",
		len(j.Replay), j.Proposals.Count, j.Candidates.Count, len(raised))
	if recovery != nil {
		fmt.Printf("live recovery: %d attempt(s), accepted attempt %d\n", len(recovery.Attempts), recovery.Accepted)
	}
	for _, c := range raised {
		fmt.Printf("RAISED: %s cites %s (critical)\n", c.Stage, c.Reference)
	}
	return nil
}

// replayEntries accumulation removed — the transcript is recorded inline in
// run() so the journal carries exactly what the run observed.

func sha256Hex(data []byte) string {
	// SHA-256 over the rendered event envelope — the Event Digest of the
	// §4 digest floor.
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// perspectiveEnvelope is the canonical record envelope for FA-PERSPECTIVE.
type perspectiveEnvelope struct {
	Revision int             `yaml:"revision"`
	Type     string          `yaml:"type"`
	Object   gen.Perspective `yaml:"object"`
}

// lensEnvelope is the canonical record envelope for FA-LENS.
type lensEnvelope struct {
	Revision int      `yaml:"revision"`
	Type     string   `yaml:"type"`
	Object   gen.Lens `yaml:"object"`
}

// craftPerspective persists the harness perspective through the validated
// admission path. With declared lenses, the perspective carries the Lens
// Chain carriage (ADR-0121 D-2 pos 5); without, it executes the empty-chain
// Serial posture — absence is never inferred or defaulted.
func craftPerspective(provider store.Store, id string, lensIDs []string) error {
	cfg := map[string]any{"note": "Configuration"}
	if len(lensIDs) > 0 {
		chain := make([]any, 0, len(lensIDs))
		for _, id := range lensIDs {
			chain = append(chain, map[string]any{"lens": id, "version": "v1"})
		}
		cfg["Lens Chain"] = chain
	}
	p := gen.Perspective{
		Id:              id,
		Version:         "v1",
		Purpose:         "LRV corpus harness perspective " + id,
		Configuration:   cfg,
		GovernanceRules: map[string]any{"note": "Governance Rules"},
		Scope:           map[string]any{"note": "Scope"},
		Lifecycle:       "Active",
		Lineage:         map[string]any{},
		Metadata:        map[string]any{},
	}
	data, err := yaml.Marshal(perspectiveEnvelope{Revision: testRevision, Type: "FA-PERSPECTIVE", Object: p})
	if err != nil {
		return fmt.Errorf("render perspective envelope: %w", err)
	}
	if _, err := provider.Persist(data); err != nil {
		return fmt.Errorf("persist perspective %s: %w", id, err)
	}
	return nil
}

// lensVocabularyTerms is the declared harness vocabulary table (RL1-D3;
// D-L3 posture: the harness declares the records, the runtime owns the
// semantics — lens.ResolveVocabulary in internal/lens). Each canonical lens
// id declared here carries its declared vocabulary term set on the persisted
// FA-LENS record as Vocabulary references typed to
// lens.VocabularyTermTargetClass. Any lens id not declared here keeps the
// ratified INT-7 configuration with no declared vocabulary — the structural
// posture of every recorded lens run is preserved byte-identically (RL1 §11
// architecture protection).
var lensVocabularyTerms = map[string][]string{
	"lens-governance":   {"authority", "stewardship", "approval", "challenge", "review", "lineage"},
	"lens-operational":  {"recovery", "availability", "restart", "failure", "observability"},
	"lens-recovery":     {"recovery", "restoration", "replay", "continuity", "detection"},
	"lens-forensic":     {"evidence", "provenance", "lineage", "attribution", "replay"},
	"lens-preservation": {"archive", "snapshot", "retention", "recovery", "continuity"},
	"lens-discovery":    {"traversal", "collection", "navigation", "discovery", "path"},
	"lens-lattice":      {"assertion", "lifecycle", "provenance", "collection", "knowledge"},
	"lens-synaptic":     {"supports", "contradicts", "corroborates", "challenges", "derived-from"},
	"lens-relationship": {"supports", "contradicts", "corroborates", "challenges", "derived-from"},
	"lens-pathfinder":   {"traversal", "session", "navigation", "discovery", "path"},
	"lens-synthesis":    {"perspective", "understanding", "reasoning", "interpretation"},
	"lens-iceberg":      {"snapshot", "archive", "rehydration", "recovery", "preservation"},
	"lens-registry":     {"registration", "definition", "record", "catalogue", "identity"},

	// RL2-P4 canonical real-world lens corpus (LLV-1..LLV-5; ADDENDUM-01 §5):
	// declared harness vocabulary extensions only — the same record-declaration
	// posture as the lens families above; runtime semantics remain in
	// internal/lens and are untouched. Term sets are grounded in the canonical
	// example documents of record (LEN-R1..LEN-R5 focus lists).
	"lens-economic":       {"trade", "employment", "productivity", "market", "growth"},
	"lens-historical":     {"empire", "timeline", "evolution", "continuity", "heritage"},
	"lens-cultural":       {"identity", "art", "language", "community", "meaning"},
	"lens-scientific":     {"measurement", "evidence", "system", "hypothesis", "observation"},
	"lens-commercial":     {"timber", "resource", "yield", "harvest", "value"},
	"lens-conservation":   {"habitat", "protection", "biodiversity", "reserve", "species"},
	"lens-indigenous":     {"ancestral", "territory", "custom", "land", "inheritance"},
	"lens-recreational":   {"access", "leisure", "public", "amenity", "trail"},
	"lens-engineering":    {"infrastructure", "control", "flow", "structure", "management"},
	"lens-ecological":     {"ecosystem", "species", "living", "environment", "biodiversity"},
	"lens-risk":           {"hazard", "flood", "exposure", "mitigation", "safety"},
	"lens-clinical":       {"treatment", "outcome", "care", "diagnosis", "safety"},
	"lens-financial":      {"cost", "efficiency", "utilisation", "budget", "funding"},
	"lens-patient":        {"experience", "trust", "dignity", "access", "safety"},
	"lens-policy":         {"regulation", "decision", "mandate", "compliance", "target"},
	"lens-infrastructure": {"adaptation", "asset", "resilience", "capacity", "planning"},
	"lens-insurance":      {"premium", "liability", "coverage", "underwriting", "claim"},

	// LENS-VALIDATION-02 conflict/composition corpus lenses (ADDENDUM-01 §8:
	// Preservation vs Evolution, Safety vs Performance; composition corpus
	// Preservation + Evolution). Declared harness vocabulary extensions only —
	// the same record-declaration posture as the lens families above; runtime
	// semantics remain in internal/lens and are untouched. Term sets are
	// grounded in the mandated conflict/composition pairs of record
	// (LEN-F1/F2 tension postures) and completed, verified (go test ./...)
	// and recorded BEFORE any LV-02 live evidence was captured (G-11).
	"lens-evolution":   {"revision", "supersession", "version", "evolution", "transition"},
	"lens-safety":      {"hazard", "protection", "precaution", "containment", "margin"},
	"lens-performance": {"throughput", "latency", "capacity", "efficiency", "optimisation"},
}

// craftLens persists one declared lens record (elevate posture — the
// validated INT-7 reference configuration) through the admission path.
// RL-1 (LV-1): a lens id declared in lensVocabularyTerms additionally
// carries its declared vocabulary term set; ids outside the table keep the
// recorded no-vocabulary posture byte-identically (RL1 §11).
func craftLens(provider store.Store, id string) error {
	vocabRefs := make([]gen.RecordReference, 0)
	for _, term := range lensVocabularyTerms[id] {
		vocabRefs = append(vocabRefs, gen.RecordReference{TargetClass: lens.VocabularyTermTargetClass, Identifier: term})
	}
	l := gen.Lens{
		Id:      id,
		Version: "v1",
		Purpose: "LRV corpus harness lens " + id,
		Configuration: map[string]any{
			"note":             "Configuration",
			"Composition Mode": lens.CompositionAdditive,
			"Unpacking":        lens.UnpackingFull,
			"Adjustments": []any{
				map[string]any{"Dimension": lens.DimInterpretiveWeight, "Class": "FA-ASSERTION", "Posture": lens.PostureElevated},
			},
		},
		GovernanceRules: map[string]any{"note": "Governance Rules"},
		Scope:           map[string]any{"note": "Scope"},
		Vocabulary:      vocabRefs,
		Lifecycle:       "Active",
		Lineage:         map[string]any{},
		Metadata:        map[string]any{},
	}
	data, err := yaml.Marshal(lensEnvelope{Revision: testRevision, Type: "FA-LENS", Object: l})
	if err != nil {
		return fmt.Errorf("render lens envelope: %w", err)
	}
	if _, err := provider.Persist(data); err != nil {
		return fmt.Errorf("persist lens %s: %w", id, err)
	}
	return nil
}
