// Live-provider recovery machinery of the understanding-execution robustness
// programme (AUTHORITY-ECOS-F-15-LRV-POSTURE-REVIEW-01, executed under the
// commission's §3 delegated implementation discretion).
//
// The commission's authority position of record (§2) is that naive
// resubmission is not recovery: an identical request at temperature 0
// reproduces the identical output path (evidenced by the EX-F4 exec↔replay
// byte-identity estate). The permitted recovery shape is therefore a
// declared input-side variation — the execution salt (PR-4) — combined with
// mechanical gate refusals (PR-1 quote fidelity, PR-8 explanation shape) and
// a bounded, fully disclosed retry discipline (PR-5). Every variance source
// is declared (AC-PR-5), every failed attempt remains auditable (AC-PR-6),
// and no retry is ever driven by semantic preference: the gate is a sensor,
// never a judge (AC-PR-8 — no perspective divergence is manufactured by the
// recovery mechanism; the first gate-passing attempt is accepted, defects on
// the final attempt are disclosed, never repaired or re-rolled).
package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"strings"

	"github.com/chorais/lattice/internal/descriptor"
	"github.com/chorais/lattice/internal/generation"
	"github.com/chorais/lattice/internal/store"
)

// llmMaxAttempts is the bounded retry ceiling (POSTURE-REVIEW-01 PR-5):
// three declared attempts maximum — the original and two recovery attempts.
// The bound is a tilt limit, not a search: attempt 1 uses the declared or
// minted salt, every later attempt mints a fresh salt, and the first
// gate-passing attempt is accepted.
const llmMaxAttempts = 3

// Quote-fidelity grades of record (POSTURE-REVIEW-01 PR-1). The classifier is
// mechanical: it compares the captured quote against the declared quotation
// of record word by word. Meaning-inversion remains semantic and outside the
// classifier's claims — except the one mechanically detectable inversion
// class evidenced by the S9 estate (EX-F4 D1: elision of a negator inverts
// meaning), which is escalated to the severe substituted class.
const (
	fidelityVerbatim    = "Verbatim"    // exact reproduction
	fidelityFringe      = "Fringe"      // word sequence identical; whitespace/punctuation/case variance only
	fidelityElided      = "Elided"      // declared content missing, no word altered
	fidelitySubstituted = "Substituted" // word-level lexical change — the severe class and the only retry trigger
)

// negators is the mechanically detected meaning-inversion vocabulary: an
// elision whose missing words include a negator is graded Substituted
// (POSTURE-REVIEW-01 PR-1; EX-F4 D1 lineage — "has no memory" quoted as
// "has a memory" in bookmaker-q3 and forensic-analyst-q5).
var negators = map[string]bool{
	"no": true, "not": true, "never": true, "cannot": true, "can't": true,
	"nor": true, "without": true, "none": true, "neither": true, "isn't": true,
	"aren't": true, "don't": true, "doesn't": true, "didn't": true,
}

// Explanation-shape classes of record (POSTURE-REVIEW-01 PR-8). The shape
// finding is disclosure-only: it never triggers a retry, because preferring
// an explanation shape over another is semantic preference (answer shopping,
// §6 prohibited).
const (
	shapeFocused = "Focused"
	shapeDump    = "Explanation Dump"
)

// llmAttempt is one declared attempt of the bounded recovery loop — the
// lineage record disclosed at the journal's Provider Recovery surface
// (TD-PR-4).
type llmAttempt struct {
	Index      int
	Salt       string
	CaptureDir string
	Outcome    string   // accepted | accepted-with-disclosed-defects | gate-refused | provider-refused
	Trigger    string   // mechanical trigger for a refused attempt (gate or provider class)
	Defects    []string // substituted-class quote findings (empty when none)
	ShapeClass string   // explanation-shape finding of the attempt's document
	Fidelity   string   // grade histogram over the attempt's evidence quotes
}

// llmRecovery is the disclosed recovery lineage of one live run.
type llmRecovery struct {
	Attempts []llmAttempt
	Accepted int // 1-based index of the accepted attempt (0 when none accepted)
	// Bound is the governed attempt ceiling this run executed under
	// (BUILD-REALISATION-01 BR-2: the bound is a declared configuration
	// value, 1..llmMaxAttempts). Zero means the default bound of record.
	Bound int
}

// disclosure renders the journal Provider Recovery reason: the attempt chain
// with salts, capture directories, outcomes and gate findings — the full
// variance-source and lineage disclosure required by AC-PR-5 and TD-PR-4.
func (r *llmRecovery) disclosure() string {
	bound := r.Bound
	if bound == 0 {
		bound = llmMaxAttempts
	}
	parts := make([]string, 0, len(r.Attempts)+1)
	parts = append(parts, fmt.Sprintf("bounded recovery posture: max %d attempts, first gate-passing attempt accepted, no semantic retry (POSTURE-REVIEW-01 PR-5; AC-PR-8)", bound))
	for _, a := range r.Attempts {
		s := fmt.Sprintf("attempt %d (salt %s, captures %s): %s", a.Index, a.Salt, a.CaptureDir, a.Outcome)
		if a.Trigger != "" {
			s += " — trigger: " + a.Trigger
		}
		if a.Fidelity != "" {
			s += " — fidelity " + a.Fidelity
		}
		if a.ShapeClass != "" {
			s += " — shape " + a.ShapeClass
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, "; ")
}

// newSalt mints a fresh execution salt — a random UUID-format value. Fresh
// salts are minted per attempt; the declared -llm-salt of the run pins
// attempt 1 so a replay leg can reproduce it byte-for-byte (PR-4).
func newSalt() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", store.ET1("lrv-recovery", "", "Execution Salt", "mint execution salt: "+err.Error())
	}
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// errorClassOf extracts the typed field of a store ET-1 refusal (the
// provider's failure class — Transport, Completion, Document, ...) for the
// attempt lineage; a non-typed error reports as "Error".
func errorClassOf(err error) string {
	var se *store.Error
	if errors.As(err, &se) && se.Field != "" {
		return se.Field
	}
	return "Error"
}

// quoteWords tokenises a text into lowercase word tokens (letters and digits
// only) — the comparison basis of the fidelity classifier. Punctuation and
// case variance is therefore Fringe by construction.
func quoteWords(s string) []string {
	fields := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !(r >= 'a' && r <= 'z') && !(r >= 'A' && r <= 'Z') && !(r >= '0' && r <= '9')
	})
	return fields
}

// isSubsequence reports whether sub appears in sup in order (not necessarily
// contiguously).
func isSubsequence(sub, sup []string) bool {
	i := 0
	for _, w := range sup {
		if i < len(sub) && sub[i] == w {
			i++
		}
	}
	return i == len(sub)
}

// classifyQuoteFidelity grades one captured quote against its declared
// quotation of record (POSTURE-REVIEW-01 PR-1; TD-PR-1). The grades and
// their boundaries:
//
//	Verbatim    — byte-exact reproduction.
//	Fringe      — identical word sequence; whitespace, punctuation or case
//	              variance only (benign; disclosed, never retried).
//	Elided      — the quote's words are an in-order subset of the declared
//	              words with no alteration (declared content missing).
//	Substituted — any word-level lexical change, including an elision that
//	              removes a negator (the mechanically detected
//	              meaning-inversion class of the S9 estate). The severe
//	              class: the only bounded-retry trigger.
func classifyQuoteFidelity(quote, declared string) (grade, detail string) {
	if quote == declared {
		return fidelityVerbatim, "exact verbatim reproduction"
	}
	qw, dw := quoteWords(quote), quoteWords(declared)
	if equalWordSeq(qw, dw) {
		return fidelityFringe, "word sequence identical; whitespace/punctuation/case variance only"
	}
	if isSubsequence(qw, dw) {
		missing := missingWords(qw, dw)
		for _, w := range missing {
			if negators[w] {
				return fidelitySubstituted,
					"elision removes the negator \"" + w + "\" — meaning-inverting elision is a substituted-class defect (EX-F4 D1 lineage)"
			}
		}
		return fidelityElided,
			fmt.Sprintf("%d declared word(s) missing: %s", len(missing), truncate(strings.Join(missing, " "), 80))
	}
	return fidelitySubstituted, "word-level lexical change against the declared quotation"
}

func equalWordSeq(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// missingWords returns the declared words absent from the quote, in declared
// order (the caller has established sub is a subsequence of sup).
func missingWords(sub, sup []string) []string {
	var missing []string
	i := 0
	for _, w := range sup {
		if i < len(sub) && sub[i] == w {
			i++
			continue
		}
		missing = append(missing, w)
	}
	return missing
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}

// countSectionHeaders counts explanation-dump structural markers: markdown
// heading lines and line-leading numbered section headers.
func countSectionHeaders(explanation string) int {
	count := 0
	for _, line := range strings.Split(explanation, "\n") {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		if strings.HasPrefix(t, "#") {
			count++
			continue
		}
		// "1." / "1)" style numbered section headers (a header, not a
		// sentence, when the line opens with a number and a separator).
		if len(t) > 2 && t[0] >= '0' && t[0] <= '9' && (t[1] == '.' || t[1] == ')') && t[2] == ' ' {
			count++
		}
	}
	return count
}

// classifyExplanationShape grades the explanation section of an attempt's
// document against the dump posture evidenced by the S9 estate (O2: full
// multi-section essays in EXPLANATION). Disclosure-only (PR-8) — a dump is
// never retried away, it is surfaced for governance review (AC-PR-6).
func classifyExplanationShape(explanation, summary string) (class, detail string) {
	expLen := len(strings.TrimSpace(explanation))
	sumLen := len(strings.TrimSpace(summary))
	headers := countSectionHeaders(explanation)
	if headers > 0 || (sumLen > 0 && expLen > 10*sumLen && expLen > 2000) {
		return shapeDump, fmt.Sprintf("explanation %d chars vs summary %d chars; %d section-header line(s)", expLen, sumLen, headers)
	}
	return shapeFocused, fmt.Sprintf("explanation %d chars vs summary %d chars; %d section-header line(s)", expLen, sumLen, headers)
}

// fidelityHistogram grades every evidence quote of an attempt and returns the
// grade histogram string for the attempt lineage. Substituted findings are
// additionally returned verbatim as the gate's defect list.
func fidelityHistogram(out generation.ProviderOutput, quotations map[string]string) (histogram string, defects []string) {
	counts := map[string]int{}
	order := []string{fidelityVerbatim, fidelityFringe, fidelityElided, fidelitySubstituted}
	for _, e := range out.Evidence {
		key := e.Reference.TargetClass + "/" + e.Reference.Identifier
		declared, ok := quotations[key]
		if !ok {
			// No declared quotation of record for this reference — the
			// classifier makes no claim; the runtime's admitted-reference
			// anchoring remains the authority for unknown references.
			counts["Unclassified"]++
			continue
		}
		grade, detail := classifyQuoteFidelity(e.Quote, declared)
		counts[grade]++
		if grade == fidelitySubstituted {
			defects = append(defects, fmt.Sprintf("quote-fidelity %s on %s: %s", grade, key, detail))
		}
	}
	parts := make([]string, 0, len(order)+1)
	for _, g := range order {
		if counts[g] > 0 {
			parts = append(parts, fmt.Sprintf("%s=%d", g, counts[g]))
		}
	}
	if counts["Unclassified"] > 0 {
		parts = append(parts, fmt.Sprintf("Unclassified=%d", counts["Unclassified"]))
	}
	return strings.Join(parts, ","), defects
}

// executeLLMWithRecovery runs the bounded, salted, gate-refused live
// execution loop (POSTURE-REVIEW-01 PR-1/PR-4/PR-5/PR-8). Attempt 1 binds
// the run's declared salt (-llm-salt, or a minted one); every subsequent
// attempt mints a fresh salt and captures into a suffixed write-once
// capture directory (-llm-captures-a2, -a3, ...). The loop accepts the
// first gate-passing attempt; defects on the final attempt are accepted
// with disclosure, never repaired. Provider ET-1 refusals (transport,
// completion, document) are mechanical triggers and are retried within the
// same bound; a run whose every attempt was refused returns the last typed
// refusal with every capture preserved.
func executeLLMWithRecovery(cfg runConfig, quotations map[string]string, req generation.ProviderRequest) (*generation.ProviderExecution, *llmRecovery, error) {
	// BUILD-REALISATION-01 BR-2: the transport configuration (endpoint,
	// model, budget, attempt ceiling) is resolved once, before any attempt,
	// under flag > env > default precedence — an invalid declaration refuses
	// the run before any capture directory is created.
	tc, err := resolveLLMTransport(cfg.llmTransport)
	if err != nil {
		return nil, nil, err
	}
	rec := &llmRecovery{Bound: tc.maxAttempts}
	var lastX *generation.ProviderExecution
	var lastErr error
	for attempt := 1; attempt <= tc.maxAttempts; attempt++ {
		captureDir := deriveCaptureDir(cfg.journalOut)
		if attempt > 1 {
			captureDir = fmt.Sprintf("%s-a%d", captureDir, attempt)
		}
		// PR-4: attempt 1 binds the run's declared salt (minted when the run
		// declares none); every recovery attempt mints a fresh salt — a
		// declared, recorded, replayable input-side variation. The sampler
		// stays at temperature 0 throughout.
		salt := cfg.llmSalt
		if salt == "" || attempt > 1 {
			minted, err := newSalt()
			if err != nil {
				return nil, rec, err
			}
			salt = minted
		}
		lp, err := newLLMProvider(captureDir, quotations, salt, cfg.llmTransport)
		if err != nil {
			// Construction refusals (write-once capture collision, unset
			// salt) are harness failures, not provider failures — fail
			// closed, no retry.
			return nil, rec, err
		}
		att := llmAttempt{Index: attempt, Salt: salt, CaptureDir: captureDir}
		x, err := generation.ExecuteProvider(lp, req)
		if err != nil {
			att.Outcome = "provider-refused"
			att.Trigger = errorClassOf(err)
			rec.Attempts = append(rec.Attempts, att)
			lastX, lastErr = x, err
			continue
		}
		// — Mechanical gate (PR-1/PR-8), computed harness-side immediately
		// after the provider returns and before any digest-bearing contract
		// is touched. The gate is a sensor, never a judge: only the
		// substituted class triggers a retry; shape findings are
		// disclosure-only.
		hist, defects := fidelityHistogram(x.Result.Output, quotations)
		shape, _ := classifyExplanationShape(x.Result.Output.Explanation, x.Result.Output.Summary)
		att.Fidelity = hist
		att.ShapeClass = shape
		att.Defects = defects
		if len(defects) > 0 && attempt < tc.maxAttempts {
			att.Outcome = "gate-refused"
			att.Trigger = "quote-fidelity substituted-class defects"
			rec.Attempts = append(rec.Attempts, att)
			lastX = x
			continue
		}
		att.Outcome = "accepted"
		if len(defects) > 0 {
			att.Outcome = "accepted-with-disclosed-defects"
		}
		rec.Attempts = append(rec.Attempts, att)
		rec.Accepted = attempt
		return x, rec, nil
	}
	// Every attempt was a provider refusal — the last typed refusal is
	// returned fail-closed with every attempt's capture preserved on disk.
	if lastErr != nil {
		return lastX, rec, lastErr
	}
	return nil, rec, store.ET1("lrv-recovery", "", "Provider",
		"the bounded recovery loop terminated without an accepted attempt — fail-closed")
}

// coverageDisclosure renders the PR-7 question-coverage disclosure: the
// declared question of record, the descriptor's declared question set, the
// declared contradiction posture and the perspective binding's declared
// question subset — the surface against which question-scoped omissions
// (O3 lineage) are mechanically detectable without implementation knowledge.
func coverageDisclosure(desc *descriptor.Descriptor, cfg runConfig, aim string) string {
	parts := []string{"question of record: " + aim}
	if desc == nil {
		return strings.Join(parts, "; ")
	}
	parts = append(parts, fmt.Sprintf("descriptor declares %d question(s)", len(desc.Questions)))
	if desc.Expected.ContradictionsVisible != nil {
		parts = append(parts, fmt.Sprintf("declared contradiction posture: contradictions_visible=%t", *desc.Expected.ContradictionsVisible))
	}
	if cfg.perspectiveName != "" {
		if b, ok := desc.PerspectiveBindings[cfg.perspectiveName]; ok && len(b.Questions) > 0 {
			parts = append(parts, fmt.Sprintf("binding declares %d question(s) for perspective %s", len(b.Questions), cfg.perspectiveName))
		}
	}
	return strings.Join(parts, "; ")
}
