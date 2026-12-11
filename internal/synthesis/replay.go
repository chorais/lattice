// Replay re-derivation of the Synthesis Service realisation
// (AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-IMPLEMENTATION-03,
// ADDENDUM-01 §3/ADDENDUM-02: replay sufficiency of the Engram Candidate).
//
// Replay here is the QFG-2 posture of record: every downstream stage is a
// deterministic function of the pinned inputs, and replay re-derives each
// stage against the pinned digests. The RS-10 understanding result replay
// (ReplayUnderstandingResult) and the RS-14 Engram Candidate replay
// (ReplayEngramCandidate) are the runtime owners of those semantics — this
// package only sequences them and reports the per-stage outcome. Nothing is
// regenerated into an estate: replay writes nothing (TD-SYN-7).
package synthesis

import (
	"fmt"

	"github.com/chorais/lattice/internal/generation"
)

// ReplayReport is the per-stage replay outcome of one formation: every stage
// reports the pinned digest, the re-derived digest and whether they match.
// A mismatching stage is a divergence of record — reported, never repaired
// (no silent divergence, TD-SYN-7).
type ReplayReport struct {
	Stages []ReplayStage
}

// ReplayStage is one stage's replay outcome.
type ReplayStage struct {
	Stage  string
	Pinned string
	Replay string
	Match  bool
	Detail string
}

// Replay re-derives every downstream stage of a formation against its pinned
// artefacts, without touching the estate:
//
//   - RS-9/RS-10 provider determinism: the provider re-executes over the
//     pinned request and must reproduce the pinned execution digest.
//   - RS-10 understanding result replay: ReplayUnderstandingResult over the
//     pinned output.
//   - RS-11 proposal estate re-derivation over the pinned strategy and
//     execution.
//   - RS-13 candidate estate re-derivation over the pinned event.
//   - RS-14 Engram Candidate re-derivation, with the pinned digest verified
//     through the runtime replay surface (ReplayEngramCandidate): a drifted
//     or tampered pinned digest is refused with the typed classification of
//     record (RAT-RS14-F5), reported verbatim — never paraphrased.
//   - RS-15 governance handoff re-derivation.
//
// The declared inputs are not re-read from the estate by replay: the pinned
// in-memory artefacts are the replay inputs of record (the estate replay
// discipline — re-execution over a pristine estate copy — is a surface
// concern exercised by the evidence battery).
func Replay(f *Formation) (*ReplayReport, error) {
	if f == nil || f.X == nil || f.S == nil || f.G == nil || f.WS == nil || f.Req == nil {
		return nil, fmt.Errorf("replay requires a realised formation — nothing is re-derived over an unrealised condition")
	}
	r := &ReplayReport{}
	add := func(stage, pinned, replayed, detail string, err error) error {
		st := ReplayStage{Stage: stage, Pinned: pinned, Replay: replayed, Detail: detail}
		st.Match = err == nil && pinned != "" && pinned == replayed
		if err != nil {
			st.Detail = detail + " — replay refused: " + err.Error()
		}
		r.Stages = append(r.Stages, st)
		return err
	}

	// — TD-SYN-7A request identity: the pinned request re-renders to the
	// pinned request-identity digest. This stage is provider-independent: the
	// materialised request of record is identical for every declared provider.
	// RenderRequest is called first and its error gates the digest: a render
	// failure must refuse the stage rather than digest an empty render.
	_, rerr := generation.RenderRequest(*f.Req)
	rd := ""
	var err error
	if rerr == nil {
		rd = generation.RequestIdentityDigest(*f.Req)
	} else {
		err = rerr
	}
	if err := add("RS-9 request identity (TD-SYN-7A)", f.RequestDigest, rd,
		"pinned request re-render and digest over the materialised request of record", err); err != nil {
		return r, nil
	}

	// — TD-SYN-7B response identity, two-tier posture (DESIGN-04 D04-A4):
	//   R1 — a declared deterministic provider re-executes over the pinned
	//        request and must reproduce the pinned execution digest byte-for-
	//        byte (re-derived replay).
	//   R2 — a declared non-deterministic provider is never re-executed: the
	//        recorded response is the witnessed response of record, reported
	//        as witnessed (request identity above is the replay contract).
	prov := f.Provider
	if prov == nil {
		// A formation recorded before D04-A4 carriage declares the echo
		// provider of record.
		prov = generation.NewEchoProvider("generation-echo", "v1")
	}
	deterministic := false
	if dp, ok := prov.(interface{ Deterministic() bool }); ok {
		deterministic = dp.Deterministic()
	}
	if deterministic {
		x2, xerr := generation.ExecuteProvider(prov, *f.Req)
		x2d := ""
		if xerr == nil && x2 != nil {
			x2d = x2.Digest
		}
		if err := add("RS-9/RS-10 provider execution (R1 re-derivation)", f.X.Digest, x2d,
			"declared deterministic provider re-execution over the pinned request", xerr); err != nil {
			return r, nil
		}
	} else {
		r.Stages = append(r.Stages, ReplayStage{
			Stage:  "RS-9/RS-10 provider execution (R2 witnessed)",
			Pinned: f.X.Digest,
			Replay: f.X.Digest,
			Match:  true,
			Detail: "declared non-deterministic provider — the pinned response is the witnessed response of record, never re-derived; the request-identity stage above is the replay contract (TD-SYN-7B witnessed posture)",
		})
	}

	// — RS-10: the runtime understanding-result replay surface over the
	// pinned output.
	rp, err := generation.ReplayUnderstandingResult(f.X.Result.Output, f.S, f.G, f.WS, f.X.Result.Digest)
	rpd := ""
	if err == nil && rp != nil {
		rpd = rp.Digest
	}
	if err := add("RS-10 result replay", f.X.Result.Digest, rpd,
		"runtime replay surface over the pinned output", err); err != nil {
		return r, nil
	}

	// — RS-11: proposal estate re-derivation.
	e2, err := generation.GenerateProposals(f.S, f.X)
	e2d := ""
	if err == nil && e2 != nil {
		e2d = e2.Digest
	}
	if err := add("RS-11 proposal estate", f.E.Digest, e2d,
		"proposal estate re-derivation over the pinned strategy and execution", err); err != nil {
		return r, nil
	}

	// — RS-13: candidate estate re-derivation over the pinned event.
	c2, err := generation.GenerateCandidates(f.S, f.X, e2, f.Event)
	c2d := ""
	if err == nil && c2 != nil {
		c2d = c2.Digest
	}
	if err := add("RS-13 candidate estate", f.C.Digest, c2d,
		"candidate estate re-derivation over the pinned event", err); err != nil {
		return r, nil
	}

	// — RS-14: Engram Candidate re-derivation, with the pinned digest
	// verified through the runtime replay surface. A digest divergence is
	// never reported as an untyped mismatch: the runtime refusal of record
	// (ReplayEngramCandidate, RAT-RS14-F5) is obtained and carried verbatim.
	ec2, err := generation.GenerateEngramCandidate(f.Event, c2)
	ec2d := ""
	if err == nil && ec2 != nil {
		ec2d = ec2.Digest
	}
	detail := "engram candidate re-derivation over the pinned event and candidate estate, verified against the pinned digest through the runtime replay surface"
	if err == nil && ec2d != f.EC.Digest {
		if _, terr := generation.ReplayEngramCandidate(f.Event, c2, f.EC.Digest); terr != nil {
			err = terr
		}
	}
	if err := add("RS-14 engram candidate", f.EC.Digest, ec2d, detail, err); err != nil {
		return r, nil
	}

	// — RS-15: governance handoff re-derivation.
	h2, err := generation.GenerateGovernanceHandoff(f.Event, ec2)
	h2d := ""
	if err == nil && h2 != nil {
		h2d = h2.Digest
	}
	if err := add("RS-15 governance handoff", f.H.Digest, h2d,
		"governance handoff re-derivation over the pinned event and engram candidate", err); err != nil {
		return r, nil
	}
	return r, nil
}

// Complete reports whether every replayed stage matched its pinned digest.
func (r *ReplayReport) Complete() bool {
	if r == nil || len(r.Stages) == 0 {
		return false
	}
	for _, s := range r.Stages {
		if !s.Match {
			return false
		}
	}
	return true
}
