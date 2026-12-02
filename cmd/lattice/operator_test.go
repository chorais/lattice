package main

// WS-14-C operator-surface verification estate (BL-X-6/7/8, CG-C gates):
// golden-path verification over real implementation state, dark (fail-closed)
// verification of every refusal, and provider-independence spot checks over
// the operator review commands.
//
// Tests dispatch through run() exactly as the operator's shell does — the
// same code path, the same exit discipline (refusals 1, honest definitive
// outcomes 0, usage 2). The discovery dark cases prove the fail-closed
// identity-collision posture of the persisted discovery record; the single
// address operators prove honest negatives are disclosed, never synthesised.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// opCommon is the fixture's provider/config flag set, appended after each
// command's own arguments (partitionFlags hoists flags ahead of positionals).
func opCommon(f lifecycleFixture) []string {
	return []string{"--config", f.config, "-location", f.location}
}

// seedAssertion creates one assertion through the lifecycle surface.
func seedAssertion(t *testing.T, f lifecycleFixture, id, statement string) {
	t.Helper()
	f.execf(t, 0, opCommon(f), "assertion", "create", id, "--statement", statement)
}

// TestOperatorDiscoverGolden exercises the DM-1 chain operator (BL-X-6):
// default discovery-effective scope, explicit scope, DM-8 collection
// accelerator, and the persisted discovery record.
func TestOperatorDiscoverGolden(t *testing.T) {
	f := newLifecycleFixture(t, "filesystem")
	seedAssertion(t, f, "disc-a", "discovery seed assertion")

	out := f.execf(t, 0, opCommon(f), "discover")
	if !strings.Contains(out, "DISCOVERY CHAIN") {
		t.Fatalf("discover output lacks chain rendering: %s", out)
	}
	if !strings.Contains(out, "FA-ASSERTION, FA-COLLECTION, FA-ENGRAM, FA-RELATIONSHIP") {
		t.Fatalf("discover default scope not the discovery-effective scope: %s", out)
	}
	if !strings.Contains(out, "monotonic true") {
		t.Fatalf("discover narrowing not monotonic: %s", out)
	}
	if !strings.Contains(out, "DISCOVERY RECORD: FD-DISCOVERY-RESULT-RECORDS/") {
		t.Fatalf("discover did not disclose its persisted discovery record: %s", out)
	}
	if !strings.Contains(out, "DISCOVER: DONE") {
		t.Fatalf("discover completion marker absent: %s", out)
	}

	// Explicit scope narrowing.
	out = f.execf(t, 0, opCommon(f), "discover", "-class", "FA-ASSERTION")
	if !strings.Contains(out, "scope: FA-ASSERTION\n") {
		t.Fatalf("explicit scope not honoured: %s", out)
	}

	// DM-8 accelerator: narrows, never widens.
	out = f.execf(t, 0, opCommon(f), "discover", "-collection", "FA-ASSERTION")
	if !strings.Contains(out, "collection filter (DM-8): FA-ASSERTION") {
		t.Fatalf("DM-8 accelerator not disclosed: %s", out)
	}
}

// TestOperatorDiscoverDark proves the fail-closed postures of the discovery
// operator: request-identity collision (the discovery record identity is the
// request identity verbatim), accelerator-outside-scope refusal, and usage.
func TestOperatorDiscoverDark(t *testing.T) {
	f := newLifecycleFixture(t, "filesystem")
	seedAssertion(t, f, "disc-b", "dark seed assertion")

	// First execution persists the discovery record under the fixed identity.
	f.execf(t, 0, opCommon(f), "discover", "-id", "cli-discover-dark-001")
	// Second execution with the same identity fails closed (identity collision).
	f.execf(t, 1, opCommon(f), "discover", "-id", "cli-discover-dark-001")

	// A collection filter outside the scope refuses (DM-8: narrows, never widens).
	f.execf(t, 1, opCommon(f), "discover", "-class", "FA-ASSERTION", "-collection", "FA-COLLECTION")

	// Positional arguments are a usage error.
	f.execf(t, 2, opCommon(f), "discover", "bogus")
}

// TestOperatorLookupGolden exercises the lookup operator (BL-X-6): pattern
// matching over canonical addresses, class filtering, and the honest empty
// enumeration outcome.
func TestOperatorLookupGolden(t *testing.T) {
	f := newLifecycleFixture(t, "filesystem")
	seedAssertion(t, f, "find-me-a", "lookup golden seed")

	out := f.execf(t, 0, opCommon(f), "lookup", "find-me")
	if !strings.Contains(out, "assertion://find-me-a") {
		t.Fatalf("lookup did not surface the canonical address: %s", out)
	}
	if !strings.Contains(out, "LOOKUP: MATCHED 1 of") {
		t.Fatalf("lookup match count wrong: %s", out)
	}
	out = f.execf(t, 0, opCommon(f), "lookup", "zzz-nothing-matches")
	if !strings.Contains(out, "LOOKUP: MATCHED 0 of") {
		t.Fatalf("empty lookup is not an honest disclosed outcome: %s", out)
	}
	out = f.execf(t, 0, opCommon(f), "lookup")
	if !strings.Contains(out, "LOOKUP: MATCHED") {
		t.Fatalf("unfiltered lookup failed: %s", out)
	}
	out = f.execf(t, 0, opCommon(f), "lookup", "-class", "FA-ASSERTION")
	if !strings.Contains(out, "assertion://find-me-a") {
		t.Fatalf("class-filtered lookup failed: %s", out)
	}
}

// TestOperatorLookupDark proves lookup usage discipline.
func TestOperatorLookupDark(t *testing.T) {
	f := newLifecycleFixture(t, "filesystem")
	f.execf(t, 2, opCommon(f), "lookup", "one", "two")
}

// TestOperatorAddressOperatorsGolden exercises the single-address operators
// (trace, verify, inspect, explain — BL-X-6/7/8) over a real object,
// including the disclosed short colon form.
func TestOperatorAddressOperatorsGolden(t *testing.T) {
	f := newLifecycleFixture(t, "filesystem")
	seedAssertion(t, f, "addr-a", "address operator seed")

	// trace with the short colon form: normalisation is disclosed.
	out := f.execf(t, 0, opCommon(f), "trace", "assertion:addr-a")
	if !strings.Contains(out, "normalised to assertion://addr-a") {
		t.Fatalf("short-form normalisation not disclosed: %s", out)
	}
	if !strings.Contains(out, "ADDRESS: TRACE DONE") {
		t.Fatalf("trace did not complete: %s", out)
	}

	// verify: well-formedness plus resolve-twice determinism.
	out = f.execf(t, 0, opCommon(f), "verify", "assertion://addr-a")
	if !strings.Contains(out, "ADDRESS: VERIFY PASS") {
		t.Fatalf("verify did not pass: %s", out)
	}

	// inspect: classification plus live resolution summary.
	out = f.execf(t, 0, opCommon(f), "inspect", "assertion://addr-a")
	if !strings.Contains(out, "state: ACTIVE") {
		t.Fatalf("inspect lacks chain state: %s", out)
	}
	if !strings.Contains(out, "INSPECT: DONE (OBJECT)") {
		t.Fatalf("inspect completion marker absent: %s", out)
	}

	// explain: procedure trace plus the outcome legend.
	out = f.execf(t, 0, opCommon(f), "explain", "assertion://addr-a")
	if !strings.Contains(out, "LEGEND — resolution outcomes:") {
		t.Fatalf("explain lacks the outcome legend: %s", out)
	}
	if !strings.Contains(out, "EXPLAIN: DONE") {
		t.Fatalf("explain did not complete: %s", out)
	}
}

// TestOperatorAddressOperatorsDark proves the honest-negative and fail-closed
// discipline of the single-address operators.
func TestOperatorAddressOperatorsDark(t *testing.T) {
	f := newLifecycleFixture(t, "filesystem")
	seedAssertion(t, f, "addr-b", "address operator dark seed")

	// verify of an unresolved address refuses (exit 1).
	f.execf(t, 1, opCommon(f), "verify", "assertion://never-created")
	// inspect of an unresolved address refuses (exit 1).
	f.execf(t, 1, opCommon(f), "inspect", "assertion://never-created")
	// A malformed address refuses at parse.
	f.execf(t, 1, opCommon(f), "inspect", "not-an-address")

	// explain of an unresolved address is an honest explanation, not a
	// failure: the refusal is explained, never hidden, never synthesised.
	out := f.execf(t, 0, opCommon(f), "explain", "assertion://never-created")
	if !strings.Contains(out, "terminal outcome: UNRESOLVED") {
		t.Fatalf("explain did not disclose the unresolved outcome: %s", out)
	}

	// Usage: a missing address is a usage error.
	f.execf(t, 2, opCommon(f), "inspect")
}

// TestOperatorAuditValidateDiagnosticsGolden exercises the verification
// operators (BL-X-7) over real estate: the fidelity walk, the topology
// validation and the combined diagnostics report.
func TestOperatorAuditValidateDiagnosticsGolden(t *testing.T) {
	f := newLifecycleFixture(t, "filesystem")
	seedAssertion(t, f, "ver-a", "verification operator seed")

	out := f.execf(t, 0, opCommon(f), "audit")
	if !strings.Contains(out, "AUDIT: PASS (") {
		t.Fatalf("audit did not pass: %s", out)
	}
	if !strings.Contains(out, "AUDIT: counters — classes walked") {
		t.Fatalf("audit counters not disclosed: %s", out)
	}

	out = f.execf(t, 0, opCommon(f), "validate")
	if !strings.Contains(out, "TOPOLOGY: VALIDATE CONFORMANT") {
		t.Fatalf("validate not conformant: %s", out)
	}

	out = f.execf(t, 0, opCommon(f), "diagnostics")
	if !strings.Contains(out, "DIAGNOSTICS: PASS") {
		t.Fatalf("diagnostics did not pass: %s", out)
	}
	if !strings.Contains(out, "DIAGNOSTICS: fidelity (FID)") || !strings.Contains(out, "DIAGNOSTICS: topology (DT-6)") {
		t.Fatalf("diagnostics sections incomplete: %s", out)
	}
}

// TestOperatorAuditValidateDark proves usage discipline of the verification
// operators.
func TestOperatorAuditValidateDark(t *testing.T) {
	f := newLifecycleFixture(t, "filesystem")
	f.execf(t, 2, opCommon(f), "audit", "bogus")
	f.execf(t, 2, opCommon(f), "validate", "bogus")
	f.execf(t, 2, opCommon(f), "diagnostics", "bogus")
}

// TestOperatorStatusDoctorGolden exercises the operator-review commands
// (BL-X-8): the estate census, the provider posture and the health check —
// including a provider switch through configuration only (AC-B3-7/AC-B3-8).
func TestOperatorStatusDoctorGolden(t *testing.T) {
	f := newLifecycleFixture(t, "filesystem")
	seedAssertion(t, f, "stat-a", "status operator seed")

	out := f.execf(t, 0, opCommon(f), "status")
	if !strings.Contains(out, "STATUS: provider filesystem") {
		t.Fatalf("status provider posture missing: %s", out)
	}
	if !strings.Contains(out, "STATUS: register revision 14 (RM-3)") {
		t.Fatalf("status register revision missing: %s", out)
	}
	if !strings.Contains(out, "estate total 1 active addressable records") {
		t.Fatalf("status census missing: %s", out)
	}

	out = f.execf(t, 0, opCommon(f), "doctor")
	if !strings.Contains(out, "DOCTOR: PASS — provider, seam, resolver, topology and fidelity estate healthy") {
		t.Fatalf("doctor did not pass: %s", out)
	}
	if !strings.Contains(out, "DOCTOR: PASS — registry seam constructed (register revision 14 in force, RM-3)") {
		t.Fatalf("doctor seam step missing: %s", out)
	}

	// Provider switch is configuration only; the operator surface follows.
	f.use(t, "sqlite")
	out = f.execf(t, 0, opCommon(f), "status")
	if !strings.Contains(out, "STATUS: provider sqlite") {
		t.Fatalf("status did not follow the provider switch: %s", out)
	}
	out = f.execf(t, 0, opCommon(f), "doctor")
	if !strings.Contains(out, "DOCTOR: PASS") {
		t.Fatalf("doctor failed on sqlite: %s", out)
	}
}

// TestOperatorDoctorDark proves doctor fails closed on a malformed
// configuration file rather than synthesising a default estate.
func TestOperatorDoctorDark(t *testing.T) {
	f := newLifecycleFixture(t, "filesystem")
	bad := filepath.Join(f.dir, "bad-config.yaml")
	if err := os.WriteFile(bad, []byte("provider: [unclosed\n"), 0o644); err != nil {
		t.Fatalf("write bad config: %v", err)
	}
	f.exec(t, 1, "doctor", "--config", bad, "-location", f.location)
}
