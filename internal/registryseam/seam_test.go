package registryseam

import (
	"errors"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/registergen"
)

// newTestSeam constructs the seam over the real register source. Every test
// in this package consults register authority, never hardcoded estate data:
// if construction fails the test fails closed.
func newTestSeam(t *testing.T) *Seam {
	t.Helper()
	src, err := registergen.LoadContractSource()
	if err != nil {
		t.Fatalf("load contract source: %v", err)
	}
	seam, err := New(src)
	if err != nil {
		t.Fatalf("construct seam: %v", err)
	}
	return seam
}

// requireClass asserts the register actually declares the class a test
// designates, so the positive paths below can never pass vacuously.
func requireClass(t *testing.T, seam *Seam, classID string) {
	t.Helper()
	src, err := registergen.LoadContractSource()
	if err != nil {
		t.Fatalf("load contract source: %v", err)
	}
	found := false
	for i := range src.Families {
		for j := range src.Families[i].Classes {
			if src.Families[i].Classes[j].ID == classID {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("register does not declare class %s; test designation is vacuous", classID)
	}
}

func TestSeamConstructionOverRealRegister(t *testing.T) {
	seam := newTestSeam(t)
	if seam.Revision() != RegisterRevision {
		t.Fatalf("seam revision %d is not the pinned revision %d", seam.Revision(), RegisterRevision)
	}
	decl := seam.Declared()
	if decl.Regime != RegimeRG1 {
		t.Fatalf("declared regime %q is not %s", decl.Regime, RegimeRG1)
	}
	if len(decl.FailureClasses) != 1 || decl.FailureClasses[0] != FF4 {
		t.Fatalf("declared failure classes %v are not exactly [%s]", decl.FailureClasses, FF4)
	}
	modes := seam.Modes()
	if len(modes) == 0 {
		t.Fatal("no registry modes declared; the seam would be vacuous")
	}
	for _, m := range modes {
		if _, ok := seam.ModeAuthority(m); !ok {
			t.Fatalf("declared mode %q has no authority", m)
		}
	}
}

func TestSeamConstructionFailsClosed(t *testing.T) {
	src, err := registergen.LoadContractSource()
	if err != nil {
		t.Fatalf("load contract source: %v", err)
	}

	if _, err := New(nil); err == nil {
		t.Fatal("construction over a nil contract source did not fail closed")
	}

	drifted := *src
	drifted.Register.Register.Revision = RegisterRevision - 1
	if _, err := New(&drifted); err == nil {
		t.Fatal("construction over a drifted register revision did not fail closed")
	} else if !strings.Contains(err.Error(), "pinned revision") {
		t.Fatalf("revision refusal is not a pinning refusal: %v", err)
	}
}

func TestSeamResolvesClassDesignation(t *testing.T) {
	seam := newTestSeam(t)
	requireClass(t, seam, "FA-ASSERTION")

	outcome, err := seam.Resolve("FA-ASSERTION")
	if err != nil {
		t.Fatalf("exact class designation did not resolve: %v", err)
	}
	if outcome.Mode != ModeClass || outcome.Class != "FA-ASSERTION" {
		t.Fatalf("unexpected outcome %+v", outcome)
	}
	if outcome.Scheme != "" || outcome.Designation != "FA-ASSERTION" {
		t.Fatalf("unexpected outcome surfaces %+v", outcome)
	}
	if outcome.Regime != RegimeRG1 || outcome.Revision != seam.Revision() {
		t.Fatalf("outcome regime/revision %+v does not reflect the pinned consultation", outcome)
	}
}

func TestSeamResolvesKnowledgeScheme(t *testing.T) {
	seam := newTestSeam(t)
	requireClass(t, seam, "FA-ASSERTION")

	for _, path := range []string{"**", "*"} {
		designation := "assertion://" + path
		outcome, err := seam.Resolve(designation)
		if err != nil {
			t.Fatalf("knowledge scheme %s did not resolve: %v", designation, err)
		}
		if outcome.Mode != ModeScheme || outcome.Class != "FA-ASSERTION" || outcome.Scheme != "assertion" {
			t.Fatalf("unexpected outcome for %s: %+v", designation, outcome)
		}
		if outcome.Regime != RegimeRG1 || outcome.Revision != seam.Revision() {
			t.Fatalf("outcome regime/revision %+v does not reflect the pinned consultation", outcome)
		}
	}
}

func TestSeamResolvesRegistryExactDesignation(t *testing.T) {
	seam := newTestSeam(t)
	requireClass(t, seam, "FA-ASSERTION")
	authority, ok := seam.ModeAuthority("chorais")
	if !ok || authority != LocalRegistryAuthority {
		t.Fatalf("chorais mode does not designate the local registry authority (got %q, %v)", authority, ok)
	}

	outcome, err := seam.Resolve("chorais://FA-ASSERTION")
	if err != nil {
		t.Fatalf("registry-mode exact designation did not resolve: %v", err)
	}
	if outcome.Mode != ModeRegistry || outcome.Class != "FA-ASSERTION" || outcome.Scheme != "chorais" {
		t.Fatalf("unexpected outcome %+v", outcome)
	}
	if outcome.Regime != RegimeRG1 || outcome.Revision != seam.Revision() {
		t.Fatalf("outcome regime/revision %+v does not reflect the pinned consultation", outcome)
	}
}

func TestSeamTypedFailures(t *testing.T) {
	seam := newTestSeam(t)

	cases := []struct {
		name       string
		target     string
		wantKind   FailureKind
		wantFF     string
		wantRule   string
		wantDetail string
	}{
		{
			name:       "no-authority mode",
			target:     "plugins://FA-ASSERTION",
			wantKind:   FailureNoAuthority,
			wantFF:     FF4,
			wantRule:   FF4,
			wantDetail: "registry mode plugins designates registry authority none-realised-locally, which is not realised locally; authority consultation cannot complete",
		},
		{
			name:     "registry miss",
			target:   "chorais://NO-SUCH-CLASS",
			wantKind: FailureUnresolved,
			wantFF:   FF4,
			wantRule: FF4,
		},
		{
			name:     "registry case fold never resolves",
			target:   "chorais://fa-assertion",
			wantKind: FailureUnresolved,
			wantFF:   FF4,
			wantRule: FF4,
		},
		{
			name:     "registry wildcard never resolves",
			target:   "chorais://**",
			wantKind: FailureUnresolved,
			wantFF:   FF4,
			wantRule: FF4,
		},
		{
			name:     "registry nested path never resolves",
			target:   "chorais://FA-ASSERTION/extra",
			wantKind: FailureUnresolved,
			wantFF:   FF4,
			wantRule: FF4,
		},
		{
			name:       "unknown knowledge scheme (legacy text)",
			target:     "nosuch://**",
			wantKind:   FailureInvalidTarget,
			wantRule:   "E-UNKNOWN-FIELD",
			wantDetail: "knowledge FROM scheme nosuch resolves to no register class",
		},
		{
			name:       "non-flat knowledge path (legacy text)",
			target:     "assertion://deeper/path",
			wantKind:   FailureInvalidTarget,
			wantRule:   "E-MALFORMED-VALUE",
			wantDetail: "knowledge FROM path must be ** or * (the provider estate is flat); got deeper/path",
		},
		{
			name:       "unknown class designation (legacy text)",
			target:     "NO-SUCH-CLASS",
			wantKind:   FailureInvalidTarget,
			wantRule:   "E-UNKNOWN-FIELD",
			wantDetail: "FROM target NO-SUCH-CLASS is not a register class",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			outcome, err := seam.Resolve(tc.target)
			if err == nil {
				t.Fatalf("designation %s resolved (%+v); expected typed failure", tc.target, outcome)
			}
			var f *Failure
			if !errors.As(err, &f) {
				t.Fatalf("failure for %s is not a typed *Failure: %v", tc.target, err)
			}
			if f.Kind != tc.wantKind {
				t.Fatalf("failure kind %q, want %q", f.Kind, tc.wantKind)
			}
			if f.FFClass != tc.wantFF {
				t.Fatalf("failure FF class %q, want %q", f.FFClass, tc.wantFF)
			}
			if f.Rule != tc.wantRule {
				t.Fatalf("failure rule %q, want %q", f.Rule, tc.wantRule)
			}
			if f.Target != tc.target {
				t.Fatalf("failure target %q, want the designation verbatim %q", f.Target, tc.target)
			}
			if tc.wantDetail != "" && f.Detail != tc.wantDetail {
				t.Fatalf("failure detail %q, want %q (legacy text must be byte-identical)", f.Detail, tc.wantDetail)
			}
		})
	}
}

func TestSeamArbitration(t *testing.T) {
	seam := newTestSeam(t)

	cases := []struct {
		target string
		want   Mode
	}{
		{"FA-ASSERTION", ModeClass},
		{"NO-SUCH-CLASS", ModeClass},
		{"assertion://**", ModeScheme},
		{"nosuch://**", ModeScheme},
		{"chorais://FA-ASSERTION", ModeRegistry},
		{"CHORAIS://FA-ASSERTION", ModeRegistry},
		{"plugins://anything", ModeRegistry},
		{"chorais://NO-SUCH-CLASS", ModeRegistry},
	}

	for _, tc := range cases {
		if got := seam.Arbitrate(tc.target); got != tc.want {
			t.Fatalf("arbitration for %s: got %q, want %q", tc.target, got, tc.want)
		}
	}

	// Arbitration is outcome-independent: a registry designation that will
	// fail typed is still owned by the registry path (the path is
	// identified, never the outcome).
	if _, err := seam.Resolve("plugins://FA-ASSERTION"); err == nil {
		t.Fatal("plugins:// designation resolved; expected typed failure")
	}
}

func TestSeamArbitrationPartitionIsTotal(t *testing.T) {
	// Every designation grammar the seam admits falls in exactly one path:
	// the partition must have no gaps (an unschemed target is never
	// registry/scheme; a schemed target is always registry or scheme).
	seam := newTestSeam(t)
	for _, target := range []string{"FA-ASSERTION", "assertion://**", "chorais://**", "unknown://*", "a://b://c"} {
		mode := seam.Arbitrate(target)
		switch mode {
		case ModeClass, ModeScheme, ModeRegistry:
		default:
			t.Fatalf("arbitration for %s returned %q, outside the closed path set", target, mode)
		}
		if strings.Contains(target, "://") && mode == ModeClass {
			t.Fatalf("schemed designation %s arbitrated to the class path", target)
		}
		if !strings.Contains(target, "://") && mode != ModeClass {
			t.Fatalf("unschemed designation %s arbitrated to %q", target, mode)
		}
	}
}

func TestSeamResolutionIsDeterministic(t *testing.T) {
	seam := newTestSeam(t)
	targets := []string{"FA-ASSERTION", "assertion://**", "chorais://FA-ASSERTION", "plugins://FA-ASSERTION", "chorais://NO-SUCH-CLASS"}
	for _, target := range targets {
		first, firstErr := seam.Resolve(target)
		second, secondErr := seam.Resolve(target)
		if (firstErr == nil) != (secondErr == nil) {
			t.Fatalf("resolution of %s is not deterministic in success: %v then %v", target, firstErr, secondErr)
		}
		if firstErr != nil {
			if firstErr.Error() != secondErr.Error() {
				t.Fatalf("resolution of %s is not deterministic in failure text: %q then %q", target, firstErr, secondErr)
			}
			continue
		}
		if first != second {
			t.Fatalf("resolution of %s is not deterministic: %+v then %+v", target, first, second)
		}
	}
}

func TestSeamDeclaresLocalAuthorityOnly(t *testing.T) {
	seam := newTestSeam(t)
	for _, mode := range seam.Modes() {
		authority, _ := seam.ModeAuthority(mode)
		if authority == LocalRegistryAuthority {
			continue
		}
		// A mode whose authority is not realised locally must fail typed
		// under FF-4, never resolve and never fall back.
		_, err := seam.Resolve(mode + "://FA-ASSERTION")
		var f *Failure
		if !errors.As(err, &f) || f.Kind != FailureNoAuthority || f.FFClass != FF4 {
			t.Fatalf("mode %q (authority %q) did not fail typed FF-4 no-authority: %v", mode, authority, err)
		}
	}
}
