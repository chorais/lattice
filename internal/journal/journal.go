package journal

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"

	"github.com/chorais/lattice/internal/store"
)

// Schema identifies the journal document format of record (LRV-H1 §3).
const Schema = "lattice.journal/v1"

// Replay results — closed vocabulary (LRV-H1 §5). A replay is never
// confirmed by narrative: the recorded result is derived from the digests
// themselves.
const (
	ReplayResultReproduced = "Reproduced"
	ReplayResultDiverged   = "Diverged"
)

// Dispositions for explicitly disclosed optional stages (RAT-H1-D1).
const (
	OptionalPresent = "Present"
	OptionalAbsent  = "Absent"
)

// Runtime stage vocabulary — the closed Runtime → Journal mapping of record
// (LRV-H1-D2; RAT-H1-F3 refuses any stage outside this set). Each stage maps
// to exactly one journal section; the realised runtime stages RS-2..RS-15
// are all mapped.
const (
	StagePerspectiveExecution = "Perspective Execution"  // RS-3 → J-5
	StageWorkingSet           = "Working Set"            // RS-4 → J-4
	StageWeightedEvaluation   = "Weighted Evaluation"    // RS-4 → J-5
	StageLensExecution        = "Lens Chain Execution"   // RS-5 → J-6
	StageSynthesis            = "Interpretive Synthesis" // RS-6 → J-6
	StageReasoningGoal        = "Reasoning Goal"         // RS-7 → J-7
	StageStrategy             = "Understanding Strategy" // RS-8 → J-8
	StageProviderExecution    = "Provider Execution"     // RS-9 → J-9
	StageUnderstandingResult  = "Understanding Result"   // RS-10 → J-9
	StageUnderstandingEvent   = "Understanding Event"    // RS-12 → J-9 (event digest)
	StageProposalEstate       = "Proposal Estate"        // RS-11 → J-10
	StageCandidateEstate      = "Candidate Estate"       // RS-13 → J-11
	StageEngramCandidate      = "Engram Candidate"       // RS-14 → J-12
	StageGovernanceHandoff    = "Governance Handoff"     // RS-15 → J-13
	StageBehaviourPlane       = "Behaviour Plane"        // → J-15 (optional)
)

// Optional stages — legitimate absent postures that must nonetheless be
// explicitly recorded (RAT-H1-D1). An optional stage absent without a
// recorded reason is an omission and is refused.
const (
	StageUnderstandingConfidence = "Understanding Confidence"        // J-9 — the Absent posture is legitimate (ACM-3/ACM-5)
	StageEventPersistence        = "Understanding Event Persistence" // J-9 — the journal run persists nothing
)

// POSTURE-REVIEW-01 optional stages (PR-4/PR-5/PR-7): live-provider-run
// disclosures, set only on -provider llm runs. The echo path sets neither,
// so echo journals remain byte-identical to every recorded run (AC-PR-1);
// recorded journals carrying only the two optional stages above verify
// unchanged because Verify reproduces digests over recorded content.
const (
	// StageProviderRecovery carries the declared execution salt, the bounded
	// attempt lineage (capture directory and outcome per attempt) and the
	// mechanical fidelity/shape gate findings of the live leg (PR-1, PR-4,
	// PR-5; TD-PR-1/PR-4).
	StageProviderRecovery = "Provider Recovery"
	// StageQuestionCoverage carries the declared question-coverage disclosure
	// of the live run: the question of record, the descriptor's declared
	// question set, the declared contradiction posture and the perspective
	// binding's question subset (PR-7) — the surface against which
	// question-scoped omissions are mechanically detectable.
	StageQuestionCoverage = "Question Coverage"
)

// replayableStages is the closed set of runtime stages with realised Replay
// twins. Every replayable stage consumed by a journal run must carry a
// recorded replay entry — replay evidence absent is refused (RAT-H1-F4).
// Stages without Replay twins (Interpretive Synthesis, Understanding Event,
// Behaviour Plane) are observed stages: they are digested and recorded, and
// a replay entry claiming them is refused as unmapped.
var replayableStages = map[string]bool{
	StagePerspectiveExecution: true,
	StageWorkingSet:           true,
	StageWeightedEvaluation:   true,
	StageLensExecution:        true,
	StageReasoningGoal:        true,
	StageStrategy:             true,
	StageUnderstandingResult:  true,
	StageProposalEstate:       true,
	StageCandidateEstate:      true,
	StageEngramCandidate:      true,
	StageGovernanceHandoff:    true,
}

// StageNames returns the closed stage vocabulary of record (LRV-H1-D2).
func StageNames() []string {
	return []string{
		StagePerspectiveExecution,
		StageWorkingSet,
		StageWeightedEvaluation,
		StageLensExecution,
		StageSynthesis,
		StageReasoningGoal,
		StageStrategy,
		StageProviderExecution,
		StageUnderstandingResult,
		StageUnderstandingEvent,
		StageProposalEstate,
		StageCandidateEstate,
		StageEngramCandidate,
		StageGovernanceHandoff,
		StageBehaviourPlane,
	}
}

// OptionalStageNames returns the closed optional-stage vocabulary of record.
func OptionalStageNames() []string {
	return []string{
		StageUnderstandingConfidence,
		StageEventPersistence,
		StageProviderRecovery,
		StageQuestionCoverage,
	}
}

// Replayable reports whether the named stage carries a realised Replay twin
// and therefore requires recorded replay evidence in any journal that
// consumes it.
func Replayable(stage string) bool { return replayableStages[stage] }

// Identity is J-1 Example Identity · J-2 Corpus Version · J-3 Execution
// Timestamp. ExecutedAt is caller-supplied evidence; it is excluded from
// every journal digest so journal generation stays deterministic (AC-H1-6).
type Identity struct {
	ExampleID     string `yaml:"Example Identity"`
	CorpusVersion string `yaml:"Corpus Version"`
	ExecutedAt    string `yaml:"Execution Timestamp"` // RFC3339; never digested
}

// Descriptor posture vocabulary of record (A1-REALISATION-01 §5-§6): every
// journal records whether it was executed descriptor-driven or through the
// P4 interim CLI-flag carriage. The posture is disclosed evidence but is not
// itself digested — descriptor-driven runs are digested through the Descriptor
// Provenance carriage below, and CLI-flag journals reproduce their recorded
// digests byte-for-byte (AC-A1-R-9; backward digest compatibility).
const (
	DescriptorPostureDriven  = "Descriptor-Driven"
	DescriptorPostureCLIFlag = "CLI-Flag Carriage (P4 interim)"
)

// DescriptorProvenance is the descriptor carriage (A1-REALISATION-01 §6): the
// mandatory journal surfaces Descriptor Digest · Schema Version · Descriptor
// Identity · Descriptor Metadata, answering "What was executed?" without
// reviewing source code (IR-1). Present only on descriptor-driven runs; the
// digest of a CLI-flag journal is unchanged by this carriage.
type DescriptorProvenance struct {
	DescriptorID    string   `yaml:"Descriptor Identity"`
	SchemaVersion   int      `yaml:"Schema Version"`
	Digest          string   `yaml:"Descriptor Digest"`
	Title           string   `yaml:"Title"`
	Domain          string   `yaml:"Domain"`
	Category        string   `yaml:"Category"`
	Purpose         string   `yaml:"Purpose"`
	Questions       []string `yaml:"Questions"`
	Perspectives    []string `yaml:"Perspectives"`
	Lenses          []string `yaml:"Lenses"`
	EvidenceRecords int      `yaml:"Evidence Records"`
	EvidencePosture string   `yaml:"Evidence Posture"`
}

// InputArtefact is one recorded input (J-4): every input is recorded with
// its class, identifier and declared role (AC-H1-1).
type InputArtefact struct {
	Class      string `yaml:"Class"`
	Identifier string `yaml:"Identifier"`
	Role       string `yaml:"Role"`
	// ConfidenceFamily is the declared confidence-family classification of a
	// descriptor-declared evidence record (RISK-01 Determination A; DIS-O1):
	// the journal is the trust surface of the LRV programme, so declared
	// families are visible at the J-4 input surface rather than only within
	// supporting artefacts. The family is a classification, independent of
	// any confidence value (ADDENDUM-02 §6). Optional-means-optional: records
	// with no declared family omit the field (omitempty), so journals of runs
	// without declared families remain byte-identical to their recorded
	// digest lineage.
	ConfidenceFamily string `yaml:"Confidence Family,omitempty"`
}

// Inputs is J-4 Input Artefacts — the declared basis of the run (the runtime
// never widens it).
type Inputs struct {
	Records          []InputArtefact `yaml:"Input Artefacts"`
	WorkingSetDigest string          `yaml:"Working Set Digest"`
}

// Perspective is J-5 Perspective — the executed perspective estate (RS-3/RS-4)
// with the Perspective Digest of the §4 digest floor.
type Perspective struct {
	PerspectiveID      string `yaml:"Perspective"`
	PerspectiveVersion string `yaml:"Perspective Version"`
	ExecutionDigest    string `yaml:"Perspective Digest"`
	WorkingSetDigest   string `yaml:"Working Set Digest"`
	EvaluationDigest   string `yaml:"Weighted Evaluation Digest"`
}

// LensStage is one executed stage of the declared lens chain (J-6).
type LensStage struct {
	Position      int    `yaml:"Position"`
	Lens          string `yaml:"Lens"`
	Version       string `yaml:"Lens Version"`
	Participation string `yaml:"Participation"`
}

// Lens is J-6 Lens Chain — the executed chain (RS-5) and its interpretive
// synthesis (RS-6) with the Lens Digest of the §4 digest floor.
type Lens struct {
	FlowType        string      `yaml:"Flow Type"`
	Status          string      `yaml:"Status"`
	ExecutionDigest string      `yaml:"Lens Digest"`
	IESDigest       string      `yaml:"Interpretive Eligibility Set Digest"`
	SynthesisDigest string      `yaml:"Interpretive Synthesis Digest"`
	Stages          []LensStage `yaml:"Lens Stages"`
}

// Goal is J-7 Reasoning Goal (RS-7).
type Goal struct {
	Aim    string `yaml:"Aim"`
	Digest string `yaml:"Reasoning Goal Digest"`
}

// Strategy is J-8 Strategy (RS-8).
type Strategy struct {
	ID      string `yaml:"Strategy"`
	Version string `yaml:"Strategy Version"`
	Digest  string `yaml:"Understanding Strategy Digest"`
}

// Result is J-9 Understanding Result (RS-9/RS-10) plus the Understanding
// Event digest (RS-12) — the Result Digest and Event Digest of the §4
// digest floor.
type Result struct {
	ProviderKey               string `yaml:"Provider"`
	ProviderVersion           string `yaml:"Provider Version"`
	Posture                   string `yaml:"Provider Posture"`
	ResultDigest              string `yaml:"Result Digest"`
	EventDigest               string `yaml:"Event Digest"`
	ValidationOutcome         string `yaml:"Validation Outcome"`
	Findings                  int    `yaml:"Findings"`
	Evidence                  int    `yaml:"Evidence"`
	ProposedAssertions        int    `yaml:"Proposed Assertions"`
	ProposedRelationships     int    `yaml:"Proposed Relationships"`
	ConfidenceRecommendations int    `yaml:"Confidence Recommendations"`
}

// Proposals is J-10 Proposal Estate (RS-11) — proposals never assert.
type Proposals struct {
	Digest string `yaml:"Proposal Digest"`
	Count  int    `yaml:"Proposals"`
}

// Candidates is J-11 Candidate Estate (RS-13) — candidates are never
// assertions and never knowledge.
type Candidates struct {
	Digest string `yaml:"Candidate Digest"`
	Count  int    `yaml:"Candidates"`
}

// Engram is J-12 Engram Candidate Estate (RS-14).
type Engram struct {
	Digest string `yaml:"Engram Digest"`
}

// Intake is one behaviour-plane governance intake carried on J-15 evidence
// and surfaced through J-13.
type Intake struct {
	IntakeID    string `yaml:"Intake"`
	CandidateID string `yaml:"Candidate"`
	Disposition string `yaml:"Disposition"`
}

// Citation is one recorded authority citation raised for governance
// disposition (RAT-H1-F5): a citation observed on a runtime surface without
// a corresponding filed source. Critical citations are Raised, never
// silently accepted.
type Citation struct {
	Stage     string `yaml:"Stage"`
	Reference string `yaml:"Citation"`
	Critical  bool   `yaml:"Critical"`
}

// Governance is J-13 Governance Intake (RS-15) with the Governance Digest of
// the §4 digest floor. Governance receives; it is not performed here.
type Governance struct {
	Digest    string     `yaml:"Governance Digest"`
	Boundary  string     `yaml:"Governance Boundary"`
	Intakes   []Intake   `yaml:"Governance Intakes"`
	Citations []Citation `yaml:"Recorded Citations"`
}

// ReplayEntry is one recorded replay (LRV-H1 §5): the original digest, the
// replay digest and the derived result — recorded, never narrated
// (S3B-COMMISSION-01 §7).
type ReplayEntry struct {
	Stage          string `yaml:"Stage"`
	OriginalDigest string `yaml:"Original Digest"`
	ReplayDigest   string `yaml:"Replay Digest"`
	Result         string `yaml:"Replay Result"`
}

// BehaviourCandidate is one behaviour-plane review candidate captured as a
// J-15 behaviour output where the behaviour plane ran.
type BehaviourCandidate struct {
	CandidateID string `yaml:"Candidate"`
	Kind        string `yaml:"Kind"`
	Status      string `yaml:"Status"`
	IntakeID    string `yaml:"Intake"`
}

// Behaviour is J-15 Behaviour Outputs. The behaviour plane is optional: when
// it did not run, AbsenceReason records that fact explicitly — an absent
// behaviour plane is disclosed, never omitted silently (RAT-H1-D1/D2/D3).
type Behaviour struct {
	Present                bool                 `yaml:"Behaviour Plane Present"`
	AbsenceReason          string               `yaml:"Behaviour Plane Absence Reason"`
	Candidates             []BehaviourCandidate `yaml:"Behaviour Candidates"`
	CandidateAbsenceReason string               `yaml:"Behaviour Candidate Absence Reason"`
}

// OptionalStage is one explicitly disclosed optional-stage disposition
// (RAT-H1-D1): an absent optional stage carries a mandatory reason.
type OptionalStage struct {
	Stage       string `yaml:"Stage"`
	Disposition string `yaml:"Disposition"`
	Reason      string `yaml:"Reason"`
}

// Journal is the complete J-1..J-15 evidence journal — the primary evidence
// surface of the LRV validation programme (LRV-H1 §9). Digest carries the
// journal digest: SHA-256 over the canonical digest lines of every section,
// excluding the J-3 execution timestamp and the journal digest itself
// (AC-H1-6 determinism).
type Journal struct {
	Schema            string                `yaml:"Schema"`
	Identity          Identity              `yaml:"J-1 Example Identity"`
	DescriptorPosture string                `yaml:"Descriptor Posture"`              // disclosed, never digested (see DescriptorPosture vocabulary)
	Descriptor        *DescriptorProvenance `yaml:"Descriptor Provenance,omitempty"` // descriptor-driven runs only; digested when present
	Inputs            Inputs                `yaml:"J-4 Input Artefacts"`
	Perspective       Perspective           `yaml:"J-5 Perspective"`
	Lens              Lens                  `yaml:"J-6 Lens Chain"`
	Goal              Goal                  `yaml:"J-7 Reasoning Goal"`
	Strategy          Strategy              `yaml:"J-8 Strategy"`
	Result            Result                `yaml:"J-9 Understanding Result"`
	Proposals         Proposals             `yaml:"J-10 Proposal Estate"`
	Candidates        Candidates            `yaml:"J-11 Candidate Estate"`
	Engram            Engram                `yaml:"J-12 Engram Candidate Estate"`
	Governance        Governance            `yaml:"J-13 Governance Intake"`
	Replay            []ReplayEntry         `yaml:"J-14 Replay Transcript"`
	Behaviour         Behaviour             `yaml:"J-15 Behaviour Outputs"`
	Optional          []OptionalStage       `yaml:"Disclosed Optional Stages"`
	Digest            string                `yaml:"Journal Digest"`
}

// RaisedCitations returns the critical citations the journal raises for
// governance disposition (RAT-H1-F5).
func (j *Journal) RaisedCitations() []Citation {
	raised := make([]Citation, 0, len(j.Governance.Citations))
	for _, c := range j.Governance.Citations {
		if c.Critical {
			raised = append(raised, c)
		}
	}
	return raised
}

// ReplayResultOf returns the recorded replay result for a stage, or "" when
// the stage carries no replay entry (IR-9 evidence surface).
func (j *Journal) ReplayResultOf(stage string) string {
	for _, e := range j.Replay {
		if e.Stage == stage {
			return e.Result
		}
	}
	return ""
}

// digestLines renders the journal's canonical digest lines in fixed order.
// The J-3 timestamp is deliberately absent (AC-H1-6).
func (j *Journal) digestLines(h interface{ Write([]byte) (int, error) }) {
	line := func(key, value string) {
		fmt.Fprintf(h, "%s\x00%s\x00", key, value)
	}
	line("journal schema", Schema)
	line("j-1 example identity", j.Identity.ExampleID)
	line("j-2 corpus version", j.Identity.CorpusVersion)
	// Descriptor carriage (A1-REALISATION-01 §6) — digested only when the run
	// was descriptor-driven. A CLI-flag journal carries no descriptor lines, so
	// its digest reproduces the recorded digests exactly (AC-A1-R-9).
	if j.Descriptor != nil {
		d := j.Descriptor
		line("descriptor identity", d.DescriptorID)
		line("descriptor schema version", strconv.Itoa(d.SchemaVersion))
		line("descriptor digest", d.Digest)
		line("descriptor metadata", d.Title+"|"+d.Domain+"|"+d.Category)
		line("descriptor purpose", d.Purpose)
		for _, q := range d.Questions {
			line("descriptor question", q)
		}
		for _, p := range d.Perspectives {
			line("descriptor perspective", p)
		}
		for _, l := range d.Lenses {
			line("descriptor lens", l)
		}
		line("descriptor evidence", strconv.Itoa(d.EvidenceRecords)+"|"+d.EvidencePosture)
	}
	line("j-4 working set digest", j.Inputs.WorkingSetDigest)
	for _, r := range j.Inputs.Records {
		line("j-4 input artefact", r.Class+"|"+r.Identifier+"|"+r.Role)
	}
	line("j-5 perspective", j.Perspective.PerspectiveID+"|"+j.Perspective.PerspectiveVersion)
	line("j-5 perspective digest", j.Perspective.ExecutionDigest)
	line("j-5 working set digest", j.Perspective.WorkingSetDigest)
	line("j-5 evaluation digest", j.Perspective.EvaluationDigest)
	line("j-6 lens flow", j.Lens.FlowType+"|"+j.Lens.Status)
	line("j-6 lens digest", j.Lens.ExecutionDigest)
	line("j-6 ies digest", j.Lens.IESDigest)
	line("j-6 synthesis digest", j.Lens.SynthesisDigest)
	for _, s := range j.Lens.Stages {
		line("j-6 lens stage", strconv.Itoa(s.Position)+"|"+s.Lens+"|"+s.Version+"|"+s.Participation)
	}
	line("j-7 goal aim", j.Goal.Aim)
	line("j-7 goal digest", j.Goal.Digest)
	line("j-8 strategy", j.Strategy.ID+"|"+j.Strategy.Version)
	line("j-8 strategy digest", j.Strategy.Digest)
	line("j-9 provider", j.Result.ProviderKey+"|"+j.Result.ProviderVersion+"|"+j.Result.Posture)
	line("j-9 result digest", j.Result.ResultDigest)
	line("j-9 event digest", j.Result.EventDigest)
	line("j-9 validation outcome", j.Result.ValidationOutcome)
	line("j-9 counts", strconv.Itoa(j.Result.Findings)+"|"+strconv.Itoa(j.Result.Evidence)+"|"+
		strconv.Itoa(j.Result.ProposedAssertions)+"|"+strconv.Itoa(j.Result.ProposedRelationships)+"|"+
		strconv.Itoa(j.Result.ConfidenceRecommendations))
	line("j-10 proposal digest", j.Proposals.Digest)
	line("j-10 proposal count", strconv.Itoa(j.Proposals.Count))
	line("j-11 candidate digest", j.Candidates.Digest)
	line("j-11 candidate count", strconv.Itoa(j.Candidates.Count))
	line("j-12 engram digest", j.Engram.Digest)
	line("j-13 governance digest", j.Governance.Digest)
	line("j-13 governance boundary", j.Governance.Boundary)
	for _, i := range j.Governance.Intakes {
		line("j-13 governance intake", i.IntakeID+"|"+i.CandidateID+"|"+i.Disposition)
	}
	for _, c := range j.Governance.Citations {
		line("j-13 recorded citation", c.Stage+"|"+c.Reference+"|"+strconv.FormatBool(c.Critical))
	}
	for _, e := range j.Replay {
		line("j-14 replay entry", e.Stage+"|"+e.OriginalDigest+"|"+e.ReplayDigest+"|"+e.Result)
	}
	line("j-15 behaviour present", strconv.FormatBool(j.Behaviour.Present))
	line("j-15 behaviour absence reason", j.Behaviour.AbsenceReason)
	line("j-15 behaviour candidate absence reason", j.Behaviour.CandidateAbsenceReason)
	for _, c := range j.Behaviour.Candidates {
		line("j-15 behaviour candidate", c.CandidateID+"|"+c.Kind+"|"+c.Status+"|"+c.IntakeID)
	}
	for _, o := range j.Optional {
		line("disclosed optional stage", o.Stage+"|"+o.Disposition+"|"+o.Reason)
	}
}

// computeDigest derives the journal digest from the canonical digest lines.
func (j *Journal) computeDigest() string {
	h := sha256.New()
	j.digestLines(h)
	return hex.EncodeToString(h.Sum(nil))
}

// requireDigest refuses an empty or malformed digest field (RAT-H1-F2: a
// missing digest is refused, never defaulted and never narrated).
func requireDigest(op, section, field, value string) error {
	if !digestOK(value) {
		return store.ET1(op, "", section,
			field+" is not a recorded SHA-256 digest — the journal digest floor is fail-closed: a missing or malformed digest is refused, never defaulted (LRV-H1 §4; RAT-H1-F2)")
	}
	return nil
}
