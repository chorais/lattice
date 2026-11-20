// Enumeration restart validation (ECOS-F:6:1 S-6, T-12..T-15): the SD-1
// restart chain for the Read-Only Enumeration Contract surface. Additive to
// the certified ECOS-F:2:5 machinery in restart.go — the existing phases,
// types and reports are unmodified.
//
// The chain honours the same Terminate Process discipline as the certified
// record surface: phase one persists the corpus (PersistPhase, unchanged);
// a later, independent process reopens the same storage via
// EnumerateVerifyPhase and measures the enumeration surface against the
// manifest's recorded population — identical references, canonical
// enumeration order, absent-class probe empty.
package restart

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"

	"github.com/chorais/lattice/internal/store"
)

// EnumerationClassReport is the after-restart enumeration verdict for one
// contract class.
type EnumerationClassReport struct {
	Class           string `yaml:"class"`
	Expected        int    `yaml:"expected"`
	Enumerated      int    `yaml:"enumerated"`
	CanonicalOrder  bool   `yaml:"canonical_order"`
	MatchesManifest bool   `yaml:"matches_manifest"`
	Pass            bool   `yaml:"pass"`
	Detail          string `yaml:"detail,omitempty"`
}

// EnumerationReport is the restart enumeration outcome for one provider.
type EnumerationReport struct {
	Provider        string                   `yaml:"provider"`
	ManifestStorage string                   `yaml:"manifest_storage"`
	ProcessRestart  string                   `yaml:"process_restart"`
	VerifiedAt      string                   `yaml:"verified_at"`
	Classes         []EnumerationClassReport `yaml:"classes"`
	AbsentProbePass bool                     `yaml:"absent_probe_pass"`
	Digest          string                   `yaml:"digest"`
	Pass            bool                     `yaml:"pass"`
	Failed          int                      `yaml:"failed"`
}

// enumerationAbsentProbeClass is the class probed for the empty-enumeration
// path after restart: it receives no persisted records from the corpus.
const enumerationAbsentProbeClass = "FA-ENUMERATION-ABSENT-PROBE"

// EnumerateVerifyPhase reopens the durable storage a previous process left
// behind (Terminate Process → Reopen Provider) and measures the enumeration
// surface against the manifest recorded by the persist phase:
//
//   - every populated class enumerates exactly its manifest references, in
//     the canonical enumeration order;
//   - the absent-class probe enumerates an empty set (never success-shaped
//     absence of capability);
//   - the outcome is digested so three-way restart equivalence can be
//     compared byte-for-byte across providers.
//
// For postgres the certification database is NOT disposed here: disposal
// remains the caller's discipline (enumerate-verify is read-only and may be
// executed multiple times against the same storage).
func EnumerateVerifyPhase(m Manifest, postgresBaseDSN string) (EnumerationReport, error) {
	report := EnumerationReport{
		Provider:        m.Provider,
		ManifestStorage: m.Storage,
		ProcessRestart:  processRestartStatement,
		VerifiedAt:      nowRFC3339(),
	}

	st, err := openForVerify(m.Provider, m.Storage, postgresBaseDSN, m.PostgresDatabase)
	if err != nil {
		return report, fmt.Errorf("open enumerate-verify provider %q: %w", m.Provider, err)
	}
	defer closeStore(st)

	// Expected population per class from the manifest.
	expected := map[string][]store.RecordRef{}
	classes := []string{}
	for _, p := range m.Positives {
		if _, seen := expected[p.Class]; !seen {
			classes = append(classes, p.Class)
		}
		expected[p.Class] = append(expected[p.Class], store.RecordRef{Class: p.Class, ID: p.ID})
	}
	sort.Strings(classes)

	for _, class := range classes {
		cr := EnumerationClassReport{Class: class, Expected: len(expected[class])}
		refs, err := st.Enumerate(class)
		if err != nil {
			cr.Detail = "enumerate: " + err.Error()
			report.Classes = append(report.Classes, cr)
			report.Failed++
			continue
		}
		cr.Enumerated = len(refs)
		cr.CanonicalOrder = sort.SliceIsSorted(refs, func(i, j int) bool { return store.LessRecordRef(refs[i], refs[j]) })
		want := append([]store.RecordRef(nil), expected[class]...)
		store.SortRecordRefs(want)
		cr.MatchesManifest = sameRefSlices(refs, want)
		cr.Pass = cr.CanonicalOrder && cr.MatchesManifest
		if !cr.Pass {
			cr.Detail = fmt.Sprintf("enumerated %d refs, expected %d; canonical_order=%t matches_manifest=%t", cr.Enumerated, cr.Expected, cr.CanonicalOrder, cr.MatchesManifest)
			report.Failed++
		}
		report.Classes = append(report.Classes, cr)
	}

	// Absent-class probe after restart: empty set, no error.
	absentRefs, absentErr := st.Enumerate(enumerationAbsentProbeClass)
	report.AbsentProbePass = absentErr == nil && absentRefs != nil && len(absentRefs) == 0
	if !report.AbsentProbePass {
		report.Failed++
	}

	// Canonical digest over the measured enumeration (only classes that
	// enumerated successfully and canonically contribute).
	h := sha256.New()
	for _, cr := range report.Classes {
		if !cr.Pass {
			continue
		}
		for _, r := range expected[cr.Class] {
			fmt.Fprintf(h, "%s/%s\n", r.Class, r.ID)
		}
	}
	report.Digest = hex.EncodeToString(h.Sum(nil))

	report.Pass = report.Failed == 0
	return report, nil
}

// EnumerationPairAgreement is the three-way equivalence verdict for one
// provider pair over the enumeration restart surface.
type EnumerationPairAgreement struct {
	A      string `yaml:"a"`
	B      string `yaml:"b"`
	Agree  bool   `yaml:"agree"`
	Detail string `yaml:"detail"`
}

// EnumerationCrossReport is the machine-measured cross-provider enumeration
// restart equivalence outcome.
type EnumerationCrossReport struct {
	Providers   []string                   `yaml:"providers"`
	Comparisons []EnumerationPairAgreement `yaml:"comparisons"`
	Pass        bool                       `yaml:"pass"`
}

// CompareEnumerationReports measures three-way restart equivalence over the
// per-provider enumeration reports: identical class populations and
// identical digests. Any divergence is a conformance breach, not a provider
// characteristic.
func CompareEnumerationReports(reports []EnumerationReport) (EnumerationCrossReport, error) {
	cross := EnumerationCrossReport{}
	if len(reports) < 2 {
		return cross, fmt.Errorf("enumerate-compare requires at least two reports, got %d", len(reports))
	}
	for _, r := range reports {
		cross.Providers = append(cross.Providers, r.Provider)
	}
	pass := true
	for i := 0; i < len(reports); i++ {
		for j := i + 1; j < len(reports); j++ {
			a, b := reports[i], reports[j]
			agreement := EnumerationPairAgreement{A: a.Provider, B: b.Provider}
			if len(a.Classes) != len(b.Classes) {
				agreement.Detail = fmt.Sprintf("class populations differ: %d vs %d", len(a.Classes), len(b.Classes))
				pass = false
			} else {
				sameClasses := true
				for k := range a.Classes {
					if a.Classes[k].Class != b.Classes[k].Class {
						sameClasses = false
						break
					}
				}
				if !sameClasses {
					agreement.Detail = "class populations differ in identity"
					pass = false
				} else if a.Digest != b.Digest {
					agreement.Detail = fmt.Sprintf("enumeration digests differ: %s vs %s", a.Digest, b.Digest)
					pass = false
				} else {
					agreement.Agree = true
					agreement.Detail = fmt.Sprintf("enumeration agrees after restart: %d classes, identical canonical order", len(a.Classes))
				}
			}
			if !agreement.Agree {
				pass = false
			}
			cross.Comparisons = append(cross.Comparisons, agreement)
		}
	}
	cross.Pass = pass
	return cross, nil
}

// sameRefSlices compares two reference slices element-wise.
func sameRefSlices(a, b []store.RecordRef) bool {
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
