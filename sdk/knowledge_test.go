// Knowledge plane acceptance tests (AT-1 CLI↔SDK parity for object query,
// enumeration, lookup and verify; AT-2 resolution determinism; AT-3/AT-5
// governance and traceability: ET-2 honest degradation, retirement as a
// definitive honest negative with nil error, trace preserved).
package sdk

import (
	"strings"
	"testing"
)

// parseQueryLine parses the CLI object-query FOUND disclosure line into its
// fields: "QUERY: FOUND <address> state=<state> ref=<ref> class=<class>".
func parseQueryLine(t *testing.T, stdout string) (address, state, ref, class string) {
	t.Helper()
	for _, line := range strings.Split(stdout, "\n") {
		if strings.HasPrefix(line, "QUERY: FOUND ") {
			fields := strings.Fields(strings.TrimPrefix(line, "QUERY: FOUND "))
			if len(fields) != 4 {
				t.Fatalf("unexpected QUERY FOUND line shape: %q", line)
			}
			return fields[0],
				strings.TrimPrefix(fields[1], "state="),
				strings.TrimPrefix(fields[2], "ref="),
				strings.TrimPrefix(fields[3], "class=")
		}
	}
	t.Fatalf("CLI object query produced no FOUND disclosure: %q", stdout)
	return "", "", "", ""
}

// TestSDKObjectQueryCLIParity — AT-1: the SDK object query over an estate
// produces the same address, state, reference and class the CLI object-query
// surface discloses, plus the same trace and a delivered document.
func TestSDKObjectQueryCLIParity(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)

	// The CLI -trace flag requests trace disclosure (default false); the SDK
	// declares the same posture through wantTrace.
	cliOut := mustCLI(t, "query", "assertion://A1", "--trace",
		"--provider", "filesystem", "--location", root)
	cliAddr, cliState, cliRef, cliClass := parseQueryLine(t, cliOut)
	if cliState != "ACTIVE" {
		t.Fatalf("estate fixture must start ACTIVE: %s", cliOut)
	}

	st, err := s.ObjectQuery("assertion://A1", true)
	if err != nil {
		t.Fatalf("sdk object query: %v", err)
	}
	if st.Address != cliAddr || st.State != cliState || st.Ref.String() != cliRef || st.Class != cliClass {
		t.Fatalf("AT-1 object query divergence: SDK %+v vs CLI addr=%s state=%s ref=%s class=%s",
			st, cliAddr, cliState, cliRef, cliClass)
	}
	if st.Found != true || len(st.Document) == 0 {
		t.Fatalf("found object query must deliver a document")
	}
	if len(st.Trace) == 0 {
		t.Fatalf("trace-requesting object query must carry the resolution trace")
	}

	// The CLI trace lines must equal the SDK trace steps in order.
	var cliTrace []string
	for _, line := range strings.Split(cliOut, "\n") {
		if strings.HasPrefix(line, "  ") {
			cliTrace = append(cliTrace, strings.TrimSpace(line))
		}
	}
	if len(cliTrace) == 0 || len(cliTrace) != len(st.Trace) {
		t.Fatalf("AT-1 trace length divergence: CLI %d vs SDK %d", len(cliTrace), len(st.Trace))
	}
	for i := range cliTrace {
		if cliTrace[i] != st.Trace[i] {
			t.Fatalf("AT-1 trace divergence at step %d: CLI %q vs SDK %q", i, cliTrace[i], st.Trace[i])
		}
	}

	// Without wantTrace the SDK suppresses the trace (disclosure follows the
	// declaration, never the estate).
	st2, err := s.ObjectQuery("assertion://A1", false)
	if err != nil {
		t.Fatalf("sdk object query (no trace): %v", err)
	}
	if len(st2.Trace) != 0 {
		t.Fatalf("trace suppression must be honoured: %v", st2.Trace)
	}
}

// TestSDKObjectQueryAbsence — AT-3: absent identities are ET-2 honest
// degradations through the SDK error surface, exactly as the CLI exits 1
// with its NOT FOUND disclosure; the Status surface reports the same
// absence as Found=false with a nil error (never a synthesised presence).
func TestSDKObjectQueryAbsence(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)

	_, stderr, code := runCLI(t, "query", "assertion://ABSENT",
		"--provider", "filesystem", "--location", root)
	if code == 0 || !strings.Contains(stderr, "QUERY: NOT FOUND") {
		t.Fatalf("CLI absent query must degrade honestly: exit %d stderr %s", code, stderr)
	}

	_, err := s.ObjectQuery("assertion://ABSENT", false)
	if err == nil || !IsET2(err) {
		t.Fatalf("sdk absent object query must classify as ET-2: %v", err)
	}
	if !strings.Contains(err.Error(), "never synthesises presence") {
		t.Fatalf("absence error must carry the honest-degradation wording: %v", err)
	}

	st, err := s.Status("FA-ASSERTION", "ABSENT")
	if err != nil {
		t.Fatalf("status absence must be a nil-error outcome: %v", err)
	}
	if st.Found {
		t.Fatalf("status absence must be Found=false, never synthesised: %+v", st)
	}
}

// TestSDKVerifyRecordParity — AT-1: the SDK verify surface matches the CLI
// lifecycle verify posture (present record verifies with state disclosed;
// absence is an ET-2 error, not a silent pass).
func TestSDKVerifyRecordParity(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)

	cliOut := mustCLI(t, "query", "assertion://A2",
		"--provider", "filesystem", "--location", root)
	_, cliState, cliRef, _ := parseQueryLine(t, cliOut)

	st, err := s.VerifyRecord("FA-ASSERTION", "A2")
	if err != nil {
		t.Fatalf("sdk verify: %v", err)
	}
	if st.State != cliState || st.Ref.String() != cliRef {
		t.Fatalf("AT-1 verify divergence: SDK state=%s ref=%s vs CLI state=%s ref=%s",
			st.State, st.Ref, cliState, cliRef)
	}

	if _, err := s.VerifyRecord("FA-ASSERTION", "ABSENT"); err == nil || !IsET2(err) {
		t.Fatalf("verify of an absent identity must be an ET-2 honest degradation: %v", err)
	}
}

// TestSDKEnumerateListParity — AT-1: the SDK enumeration of a fresh estate
// equals the CLI lifecycle list disclosure (same addressable record set,
// same families).
func TestSDKEnumerateListParity(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)

	refs, err := s.Enumerate("FA-ASSERTION")
	if err != nil {
		t.Fatalf("sdk enumerate: %v", err)
	}
	sdkIDs := map[string]string{} // id -> family
	for _, r := range refs {
		if r.Class != "FA-ASSERTION" {
			t.Fatalf("enumerate returned a foreign class: %s", r)
		}
		sdkIDs[r.ID] = r.Class
	}

	cliOut := mustCLI(t, "assertion", "list",
		"--provider", "filesystem", "--location", root)
	cliIDs := map[string]string{}
	for _, line := range strings.Split(cliOut, "\n") {
		if !strings.HasPrefix(line, "ASSERTION: LISTED") && line != "" && !strings.HasPrefix(line, "ASSERTION:") {
			cols := strings.Split(line, "\t")
			if len(cols) < 3 {
				t.Fatalf("unexpected list line shape: %q", line)
			}
			refCols := strings.Split(cols[1], "/")
			if len(refCols) != 2 {
				t.Fatalf("unexpected ref rendering: %q", cols[1])
			}
			cliIDs[refCols[1]] = refCols[0]
		}
	}
	if len(cliIDs) != 3 {
		t.Fatalf("estate fixture must list three assertions: %q", cliOut)
	}
	if len(sdkIDs) != len(cliIDs) {
		t.Fatalf("AT-1 enumeration divergence: SDK %v vs CLI %v", sdkIDs, cliIDs)
	}
	for id := range cliIDs {
		if _, ok := sdkIDs[id]; !ok {
			t.Fatalf("AT-1 enumeration divergence: CLI lists %s but SDK does not", id)
		}
	}
}

// TestSDKLookupParity — AT-1: the SDK lookup surface returns the same
// address/ref/family/state rows the CLI lookup discloses.
func TestSDKLookupParity(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)

	cliOut := mustCLI(t, "lookup", "--class", "FA-ASSERTION",
		"--provider", "filesystem", "--location", root)
	type row struct {
		address, ref, family, state string
	}
	var cliRows []row
	for _, line := range strings.Split(cliOut, "\n") {
		if line == "" || strings.HasPrefix(line, "LOOKUP: MATCHED") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 4 {
			t.Fatalf("unexpected lookup line shape: %q", line)
		}
		cliRows = append(cliRows, row{cols[0], cols[1], cols[2], cols[3]})
	}
	if len(cliRows) != 3 {
		t.Fatalf("estate fixture must expose three assertion rows: %q", cliOut)
	}

	hits, err := s.Lookup("FA-ASSERTION", "", "")
	if err != nil {
		t.Fatalf("sdk lookup: %v", err)
	}
	if len(hits) != len(cliRows) {
		t.Fatalf("AT-1 lookup divergence: SDK %d rows vs CLI %d rows", len(hits), len(cliRows))
	}
	for i, r := range cliRows {
		if hits[i].Address != r.address || hits[i].Ref.String() != r.ref ||
			hits[i].Family != r.family || hits[i].State != r.state {
			t.Fatalf("AT-1 lookup divergence at row %d: SDK %+v vs CLI %q|%q|%q|%q",
				i, hits[i], r.address, r.ref, r.family, r.state)
		}
	}

	// Pattern filtering is client-side disclosure parity with the CLI.
	filtered, err := s.Lookup("", "", "A2")
	if err != nil {
		t.Fatalf("sdk lookup (pattern): %v", err)
	}
	if len(filtered) != 1 || filtered[0].Ref.ID != "A2" {
		t.Fatalf("pattern lookup must narrow to A2: %+v", filtered)
	}
}

// TestSDKRetirementHonestNegative — AT-3: a retired identity is located but
// withheld: Resolve returns Found=true, Visible=false, State=RETIRED with a
// nil error and no document (content withheld per registry query discipline
// — a definitive honest negative, never a synthesised success, never an
// error), Inspect discloses HonestNegative and the CLI inspect exits 0 with
// the RETIRED state disclosed and no content delivered.
func TestSDKRetirementHonestNegative(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)
	mustCLI(t, "assertion", "retire", "A3",
		"--provider", "filesystem", "--location", root)

	res, err := s.Resolve("assertion://A3")
	if err != nil {
		t.Fatalf("retirement must be a nil-error outcome: %v", err)
	}
	if !res.Found || res.Visible || res.State != "RETIRED" || res.Failure != nil {
		t.Fatalf("retired resolution must be located-but-withheld: %+v", res)
	}
	if len(res.Document) != 0 {
		t.Fatalf("withheld content must never be delivered: %d bytes", len(res.Document))
	}

	ins, err := s.Inspect("assertion://A3")
	if err != nil {
		t.Fatalf("inspect of a retired address must succeed honestly: %v", err)
	}
	if !ins.HonestNegative || ins.Resolution == nil || ins.Classification != "OBJECT" {
		t.Fatalf("inspect must disclose the honest negative: %+v", ins)
	}

	stdout, _, code := runCLI(t, "inspect", "assertion://A3",
		"--provider", "filesystem", "--location", root)
	if code != 0 || !strings.Contains(stdout, "state: RETIRED") || strings.Contains(stdout, "document:") {
		t.Fatalf("CLI inspect must disclose the RETIRED state with exit 0 and no content: code %d stdout %s", code, stdout)
	}
}

// TestSDKVerifyAddressDeterminism — AT-2: resolution is deterministic: the
// same address renders identically across repeated resolutions.
func TestSDKVerifyAddressDeterminism(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)

	v, err := s.VerifyAddress("assertion://A1")
	if err != nil {
		t.Fatalf("sdk verify address: %v", err)
	}
	if !v.ParseValid || !v.Deterministic || v.FirstRendering == "" {
		t.Fatalf("AT-2 resolution determinism must hold: %+v", v)
	}
	if v.FirstRendering != v.SecondRendering {
		t.Fatalf("AT-2 renderings diverged: %q vs %q", v.FirstRendering, v.SecondRendering)
	}
}

// TestSDKTracePreserved — AT-5: the trace surface always returns the
// certified resolution procedure, failure or not; the trace is non-empty
// and the found trace carries the estate identity chain.
func TestSDKTracePreserved(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)

	res, err := s.Trace("assertion://A1")
	if err != nil {
		t.Fatalf("sdk trace: %v", err)
	}
	if len(res.Trace) == 0 || !res.Found || res.Ref.Class != "FA-ASSERTION" {
		t.Fatalf("AT-5 found trace must be preserved: %+v", res)
	}

	// Failure traces are preserved too (AT-5: lineage of refusals).
	res2, err := s.Trace("assertion://ABSENT")
	if err != nil {
		t.Fatalf("sdk trace (absent): %v", err)
	}
	if len(res2.Trace) == 0 || res2.Found {
		t.Fatalf("absent trace must carry the procedure without synthesising presence: %+v", res2)
	}
}

// TestSDKExplainAlwaysSucceeds — the explanation surface explains refusals
// rather than hiding them: every declared address (including a malformed
// one) produces an explanation, never an SDK error.
func TestSDKExplainAlwaysSucceeds(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)

	ex, err := s.Explain("assertion://A1")
	if err != nil {
		t.Fatalf("sdk explain: %v", err)
	}
	if len(ex.Steps) == 0 || ex.Terminal == "" || len(ex.Legend) == 0 {
		t.Fatalf("explanation must carry steps, a terminal outcome and the legend: %+v", ex)
	}
	if !strings.Contains(ex.Terminal, "RESOLVED") {
		t.Fatalf("found explanation must resolve: %q", ex.Terminal)
	}

	// A malformed address is explained, not refused.
	ex2, err := s.Explain("not-an-address")
	if err != nil {
		t.Fatalf("malformed address must be explained, never an SDK error: %v", err)
	}
	if !strings.Contains(ex2.Terminal, "REFUSED") {
		t.Fatalf("malformed address explanation must refuse honestly: %q", ex2.Terminal)
	}
}
