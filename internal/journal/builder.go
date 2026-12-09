package journal

import (
	"time"

	"github.com/chorais/lattice/internal/store"
)

// Builder assembles a complete J-1..J-15 journal and is fail-closed at every
// boundary: a missing section is refused (RAT-H1-F1), a missing digest is
// refused (RAT-H1-F2), an unmapped runtime stage is refused (RAT-H1-F3),
// absent replay evidence is refused (RAT-H1-F4), and a critical unfiled
// authority citation is Raised for governance disposition — recorded, never
// silently accepted (RAT-H1-F5). No section may be omitted silently
// (S3B-COMMISSION-01 §4).
type Builder struct {
	identity          *Identity
	descriptorPosture string
	descriptor        *DescriptorProvenance
	inputs            *Inputs
	perspective       *Perspective
	lens              *Lens
	goal              *Goal
	strategy          *Strategy
	result            *Result
	proposals         *Proposals
	candidates        *Candidates
	engram            *Engram
	governance        *Governance
	replay            []ReplayEntry
	behaviour         *Behaviour
	optional          []OptionalStage
}

// NewBuilder returns an empty fail-closed journal builder.
func NewBuilder() *Builder { return &Builder{} }

// SetIdentity records J-1..J-3. The execution timestamp is mandatory
// evidence but is excluded from every digest (AC-H1-6 determinism).
func (b *Builder) SetIdentity(id Identity) error {
	const op = "journal.SetIdentity"
	if id.ExampleID == "" {
		return store.ET1(op, "", "Example Identity", "the journal must record the example identity (J-1); an anonymous journal is refused (LRV-H1 §3 J-1)")
	}
	if id.CorpusVersion == "" {
		return store.ET1(op, "", "Corpus Version", "the journal must record the corpus version (J-2); provenance-less evidence is refused (LRV-H1 §3 J-2)")
	}
	if _, err := time.Parse(time.RFC3339, id.ExecutedAt); err != nil {
		return store.ET1(op, "", "Execution Timestamp", "the journal must record a parseable RFC3339 execution timestamp (J-3): "+err.Error())
	}
	b.identity = &id
	return nil
}

// SetDescriptorPosture records the descriptor posture of the run
// (A1-REALISATION-01 §5-§6): Descriptor-Driven or the CLI-Flag Carriage (P4
// interim). The posture is mandatory — a journal that does not record how it
// was executed is refused, never defaulted (RAT-H1-F1 posture). The posture
// is disclosed evidence and is excluded from every digest: descriptor-driven
// runs are digested through the Descriptor Provenance carriage, and CLI-flag
// journals reproduce their recorded digests byte-for-byte (AC-A1-R-9).
func (b *Builder) SetDescriptorPosture(posture string) error {
	const op = "journal.SetDescriptorPosture"
	switch posture {
	case DescriptorPostureDriven, DescriptorPostureCLIFlag:
	default:
		return store.ET1(op, "", "Descriptor Posture",
			"descriptor posture "+quoteOrEmpty(posture)+" is outside the closed vocabulary — a journal records Descriptor-Driven or the CLI-Flag Carriage (P4 interim); an unknown posture is refused, never defaulted (A1-REALISATION-01 §5)")
	}
	b.descriptorPosture = posture
	return nil
}

// SetDescriptor records the Descriptor Provenance carriage (A1-REALISATION-01
// §6): Descriptor Digest · Schema Version · Descriptor Identity · Descriptor
// Metadata — answering "What was executed?" without reviewing source code.
// The descriptor digest is mandatory (RAT-A1-R-F5: a missing descriptor
// digest is refused, never defaulted) and must be a SHA-256 digest of record.
func (b *Builder) SetDescriptor(p DescriptorProvenance) error {
	const op = "journal.SetDescriptor"
	if p.DescriptorID == "" {
		return store.ET1(op, "", "Descriptor Provenance", "the journal must record the descriptor identity — what was executed is mandatory journal evidence (A1-REALISATION-01 §6; IR-1)")
	}
	if p.SchemaVersion < 1 {
		return store.ET1(op, "", "Descriptor Provenance", "the journal must record the descriptor schema version of record (A1-REALISATION-01 §6)")
	}
	if err := requireDigest(op, "Descriptor Provenance", "Descriptor Digest (RAT-A1-R-F5)", p.Digest); err != nil {
		return err
	}
	if p.Title == "" || p.Domain == "" || p.Purpose == "" {
		return store.ET1(op, "", "Descriptor Provenance", "descriptor metadata incomplete — title, domain and purpose are all mandatory carriage (A1-REALISATION-01 §6)")
	}
	if len(p.Questions) == 0 {
		return store.ET1(op, "", "Descriptor Provenance", "descriptor metadata must carry the declared questions — what was asked is mandatory journal evidence (IR-1)")
	}
	if p.EvidencePosture == "" {
		return store.ET1(op, "", "Descriptor Provenance", "descriptor metadata must carry the declared evidence posture — the No-Evidence posture is disclosed, never silently omitted (DV-3)")
	}
	b.descriptor = &p
	return nil
}

// SetInputs records J-4 Input Artefacts. Every input is recorded (AC-H1-1).
func (b *Builder) SetInputs(in Inputs) error {
	const op = "journal.SetInputs"
	if len(in.Records) == 0 {
		return store.ET1(op, "", "Input Artefacts", "the journal must record the declared input artefacts (J-4); an input-less run is refused (LRV-H1 §3 J-4; AC-H1-1)")
	}
	for i, r := range in.Records {
		if r.Class == "" || r.Identifier == "" || r.Role == "" {
			return store.ET1(op, "", "Input Artefacts", "input artefact record "+strconvItoa(i)+" is incomplete — class, identifier and role are all mandatory (AC-H1-1)")
		}
	}
	b.inputs = &in
	return nil
}

// SetPerspective records J-5 Perspective with the Perspective Digest (§4).
func (b *Builder) SetPerspective(p Perspective) error {
	const op = "journal.SetPerspective"
	if p.PerspectiveID == "" || p.PerspectiveVersion == "" {
		return store.ET1(op, "", "Perspective", "the journal must record the executed perspective identity and version (J-5)")
	}
	if err := requireDigest(op, "Perspective", "Perspective Digest (§4)", p.ExecutionDigest); err != nil {
		return err
	}
	if err := requireDigest(op, "Perspective", "Working Set Digest", p.WorkingSetDigest); err != nil {
		return err
	}
	if err := requireDigest(op, "Perspective", "Weighted Evaluation Digest", p.EvaluationDigest); err != nil {
		return err
	}
	b.perspective = &p
	return nil
}

// SetLens records J-6 Lens Chain with the Lens Digest (§4).
func (b *Builder) SetLens(l Lens) error {
	const op = "journal.SetLens"
	if l.FlowType == "" || l.Status == "" {
		return store.ET1(op, "", "Lens Chain", "the journal must record the executed lens flow type and status (J-6)")
	}
	if err := requireDigest(op, "Lens Chain", "Lens Digest (§4)", l.ExecutionDigest); err != nil {
		return err
	}
	if err := requireDigest(op, "Lens Chain", "Interpretive Eligibility Set Digest", l.IESDigest); err != nil {
		return err
	}
	if err := requireDigest(op, "Lens Chain", "Interpretive Synthesis Digest", l.SynthesisDigest); err != nil {
		return err
	}
	b.lens = &l
	return nil
}

// SetGoal records J-7 Reasoning Goal.
func (b *Builder) SetGoal(g Goal) error {
	const op = "journal.SetGoal"
	if g.Aim == "" {
		return store.ET1(op, "", "Reasoning Goal", "the journal must record the reasoning goal aim (J-7; IR-1 evidence)")
	}
	if err := requireDigest(op, "Reasoning Goal", "Reasoning Goal Digest", g.Digest); err != nil {
		return err
	}
	b.goal = &g
	return nil
}

// SetStrategy records J-8 Strategy.
func (b *Builder) SetStrategy(s Strategy) error {
	const op = "journal.SetStrategy"
	if s.ID == "" || s.Version == "" {
		return store.ET1(op, "", "Strategy", "the journal must record the resolved strategy identity and version (J-8)")
	}
	if err := requireDigest(op, "Strategy", "Understanding Strategy Digest", s.Digest); err != nil {
		return err
	}
	b.strategy = &s
	return nil
}

// SetResult records J-9 Understanding Result with the Result Digest and the
// Event Digest of the §4 digest floor.
func (b *Builder) SetResult(r Result) error {
	const op = "journal.SetResult"
	if r.ProviderKey == "" || r.ProviderVersion == "" || r.Posture == "" {
		return store.ET1(op, "", "Understanding Result", "the journal must record the provider provenance — key, version and posture (J-9; Provider ≠ Authority)")
	}
	if err := requireDigest(op, "Understanding Result", "Result Digest (§4)", r.ResultDigest); err != nil {
		return err
	}
	if err := requireDigest(op, "Understanding Result", "Event Digest (§4)", r.EventDigest); err != nil {
		return err
	}
	if r.ValidationOutcome == "" {
		return store.ET1(op, "", "Understanding Result", "the journal must record the validation outcome of the understanding result (J-9)")
	}
	b.result = &r
	return nil
}

// SetProposals records J-10 Proposal Estate.
func (b *Builder) SetProposals(p Proposals) error {
	if err := requireDigest("journal.SetProposals", "Proposal Estate", "Proposal Digest (§4)", p.Digest); err != nil {
		return err
	}
	if p.Count < 0 {
		return store.ET1("journal.SetProposals", "", "Proposal Estate", "a negative proposal count is refused (J-10)")
	}
	b.proposals = &p
	return nil
}

// SetCandidates records J-11 Candidate Estate.
func (b *Builder) SetCandidates(c Candidates) error {
	if err := requireDigest("journal.SetCandidates", "Candidate Estate", "Candidate Digest (§4)", c.Digest); err != nil {
		return err
	}
	if c.Count < 0 {
		return store.ET1("journal.SetCandidates", "", "Candidate Estate", "a negative candidate count is refused (J-11)")
	}
	b.candidates = &c
	return nil
}

// SetEngram records J-12 Engram Candidate Estate.
func (b *Builder) SetEngram(e Engram) error {
	if err := requireDigest("journal.SetEngram", "Engram Candidate Estate", "Engram Digest (§4)", e.Digest); err != nil {
		return err
	}
	b.engram = &e
	return nil
}

// SetGovernance records J-13 Governance Intake with the Governance Digest
// (§4). Critical citations recorded here are Raised on build (RAT-H1-F5).
func (b *Builder) SetGovernance(g Governance) error {
	const op = "journal.SetGovernance"
	if err := requireDigest(op, "Governance Intake", "Governance Digest (§4)", g.Digest); err != nil {
		return err
	}
	if g.Boundary == "" {
		return store.ET1(op, "", "Governance Intake", "the journal must record the disclosed governance boundary (J-13) — the boundary posture is carried, never implied")
	}
	for i, c := range g.Citations {
		if c.Stage == "" || c.Reference == "" {
			return store.ET1(op, "", "Recorded Citations", "recorded citation "+strconvItoa(i)+" is incomplete — stage and citation reference are mandatory (RAT-H1-F5)")
		}
	}
	b.governance = &g
	return nil
}

// SetReplay appends a recorded replay entry (J-14). The stage must be in the
// closed vocabulary (RAT-H1-F3); it must be a replayable stage — observed
// stages carry no replay evidence and a claimed replay for one is refused —
// and the original digest, replay digest and derived result are all
// mandatory (RAT-H1-F4). The result is part of the closed vocabulary: a
// replay is never confirmed by narrative.
func (b *Builder) SetReplay(entry ReplayEntry) error {
	const op = "journal.SetReplay"
	if !replayableStages[entry.Stage] {
		return store.ET1(op, "", "Replay Transcript",
			"replay entry stage "+quoteOrEmpty(entry.Stage)+" is not a replayable runtime stage — the Runtime → Journal mapping is closed and an unmapped or observed stage is refused (LRV-H1-D2; RAT-H1-F3)")
	}
	if err := requireDigest(op, "Replay Transcript", "Original Digest", entry.OriginalDigest); err != nil {
		return err
	}
	if err := requireDigest(op, "Replay Transcript", "Replay Digest", entry.ReplayDigest); err != nil {
		return err
	}
	if entry.Result != ReplayResultReproduced && entry.Result != ReplayResultDiverged {
		return store.ET1(op, "", "Replay Transcript",
			"replay result "+quoteOrEmpty(entry.Result)+" is outside the closed replay vocabulary — the recorded result is derived from the digests, never narrated (LRV-H1 §5; RAT-H1-F4)")
	}
	b.replay = append(b.replay, entry)
	return nil
}

// SetBehaviourPresent records J-15 with the behaviour plane exercised. Zero
// candidates require an explicit absence reason — the absence of candidates
// is disclosed, never omitted silently (RAT-H1-D2).
func (b *Builder) SetBehaviourPresent(cands []BehaviourCandidate, candidateAbsenceReason string) error {
	const op = "journal.SetBehaviour"
	if len(cands) == 0 && candidateAbsenceReason == "" {
		return store.ET1(op, "", "Behaviour Outputs",
			"the behaviour plane ran but produced no candidates and no absence reason was recorded — the absence of candidates is disclosed, never omitted silently (RAT-H1-D2)")
	}
	for i, c := range cands {
		if c.CandidateID == "" || c.Kind == "" || c.Status == "" || c.IntakeID == "" {
			return store.ET1(op, "", "Behaviour Outputs", "behaviour candidate "+strconvItoa(i)+" is incomplete — candidate, kind, status and intake identity are all mandatory (AC-H1-2)")
		}
	}
	b.behaviour = &Behaviour{
		Present:                true,
		Candidates:             cands,
		CandidateAbsenceReason: candidateAbsenceReason,
	}
	return nil
}

// SetBehaviourAbsent records J-15 with the behaviour plane not exercised. A
// reason is mandatory — an absent section is disclosed, never omitted
// silently (RAT-H1-D3).
func (b *Builder) SetBehaviourAbsent(reason string) error {
	const op = "journal.SetBehaviour"
	if reason == "" {
		return store.ET1(op, "", "Behaviour Outputs",
			"the behaviour plane did not run and no absence reason was recorded — an absent journal section is explicitly disclosed, never omitted silently (LRV-H1 §3 J-15; RAT-H1-D3)")
	}
	b.behaviour = &Behaviour{Present: false, AbsenceReason: reason}
	return nil
}

// SetOptional records an explicit optional-stage disposition (RAT-H1-D1).
// An absent optional stage requires a reason; an undisclosed absence is an
// omission and is refused.
func (b *Builder) SetOptional(stage, disposition, reason string) error {
	const op = "journal.SetOptional"
	switch stage {
	case StageUnderstandingConfidence, StageEventPersistence, StageProviderRecovery, StageQuestionCoverage:
	default:
		return store.ET1(op, "", "Disclosed Optional Stages",
			"optional stage "+quoteOrEmpty(stage)+" is outside the closed optional-stage vocabulary — an unmapped stage is refused (RAT-H1-F3)")
	}
	switch disposition {
	case OptionalPresent:
	case OptionalAbsent:
		if reason == "" {
			return store.ET1(op, "", "Disclosed Optional Stages",
				"optional stage "+stage+" is recorded Absent without a reason — an absent optional stage is explicitly recorded, never omitted silently (RAT-H1-D1)")
		}
	default:
		return store.ET1(op, "", "Disclosed Optional Stages",
			"optional-stage disposition "+quoteOrEmpty(disposition)+" is outside the closed vocabulary — dispositions are Present or Absent (RAT-H1-D1)")
	}
	b.optional = append(b.optional, OptionalStage{Stage: stage, Disposition: disposition, Reason: reason})
	return nil
}

// Build assembles the journal, fail-closed. The completed journal carries
// its digest; critical citations recorded under J-13 are Raised in
// Journal.RaisedCitations (RAT-H1-F5) — recorded evidence, not refusals: a
// raised citation does not invalidate the run's journal, it is surfaced for
// governance disposition (AC-H1-11 is assessed in LRV-H1-D6, not here).
func (b *Builder) Build() (*Journal, error) {
	const op = "journal.Build"
	// RAT-H1-F1 — a missing section is refused; no section may be omitted
	// silently.
	missing := func(section string) error {
		return store.ET1(op, "", section, "journal section "+section+" was never set — every journal section J-1..J-15 is mandatory and an unset section is refused, never omitted silently (LRV-H1 §3; RAT-H1-F1)")
	}
	switch {
	case b.identity == nil:
		return nil, missing("J-1 Example Identity")
	case b.descriptorPosture == "":
		return nil, store.ET1(op, "", "Descriptor Posture",
			"the descriptor posture was never set — every journal records whether it was executed Descriptor-Driven or through the CLI-Flag Carriage (P4 interim); an unset posture is refused, never omitted silently (A1-REALISATION-01 §5-§6; RAT-H1-F1 posture)")
	case b.descriptorPosture == DescriptorPostureDriven && b.descriptor == nil:
		return nil, store.ET1(op, "", "Descriptor Provenance",
			"the journal records the Descriptor-Driven posture but carries no Descriptor Provenance — a descriptor-driven run without its descriptor carriage is refused (A1-REALISATION-01 §6; RAT-A1-R-F5)")
	case b.descriptorPosture == DescriptorPostureCLIFlag && b.descriptor != nil:
		return nil, store.ET1(op, "", "Descriptor Provenance",
			"the journal records the CLI-Flag Carriage posture but carries Descriptor Provenance — the carriage and the posture contradict each other and the journal is refused (RAT-A1-R-F4 posture)")
	case b.inputs == nil:
		return nil, missing("J-4 Input Artefacts")
	case b.perspective == nil:
		return nil, missing("J-5 Perspective")
	case b.lens == nil:
		return nil, missing("J-6 Lens Chain")
	case b.goal == nil:
		return nil, missing("J-7 Reasoning Goal")
	case b.strategy == nil:
		return nil, missing("J-8 Strategy")
	case b.result == nil:
		return nil, missing("J-9 Understanding Result")
	case b.proposals == nil:
		return nil, missing("J-10 Proposal Estate")
	case b.candidates == nil:
		return nil, missing("J-11 Candidate Estate")
	case b.engram == nil:
		return nil, missing("J-12 Engram Candidate Estate")
	case b.governance == nil:
		return nil, missing("J-13 Governance Intake")
	case b.replay == nil:
		return nil, missing("J-14 Replay Transcript")
	case b.behaviour == nil:
		return nil, missing("J-15 Behaviour Outputs")
	}

	// RAT-H1-F4 — replay evidence must cover every replayable runtime stage
	// the run consumed. The run's consumed replayable set is evidenced by
	// the sections themselves; the recorded transcript must carry an entry
	// for each.
	seen := map[string]bool{}
	for _, e := range b.replay {
		seen[e.Stage] = true
	}
	for _, stage := range []string{
		StagePerspectiveExecution, StageWorkingSet, StageWeightedEvaluation,
		StageLensExecution, StageReasoningGoal, StageStrategy,
		StageUnderstandingResult, StageProposalEstate, StageCandidateEstate,
		StageEngramCandidate, StageGovernanceHandoff,
	} {
		if !seen[stage] {
			return nil, store.ET1(op, "", "Replay Transcript",
				"replayable runtime stage "+stage+" has no recorded replay entry — replay evidence absent is refused, never narrated (LRV-H1 §5; RAT-H1-F4)")
		}
	}

	j := &Journal{
		Schema:            Schema,
		Identity:          *b.identity,
		DescriptorPosture: b.descriptorPosture,
		Descriptor:        b.descriptor,
		Inputs:            *b.inputs,
		Perspective:       *b.perspective,
		Lens:              *b.lens,
		Goal:              *b.goal,
		Strategy:          *b.strategy,
		Result:            *b.result,
		Proposals:         *b.proposals,
		Candidates:        *b.candidates,
		Engram:            *b.engram,
		Governance:        *b.governance,
		Replay:            append([]ReplayEntry{}, b.replay...),
		Behaviour:         *b.behaviour,
		Optional:          append([]OptionalStage{}, b.optional...),
	}
	j.Digest = j.computeDigest()
	return j, nil
}
