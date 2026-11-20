// Enumeration equivalence machinery (ECOS-F:6:1 S-5): the verification
// foundation for cross-provider equivalence over the Read-Only Enumeration
// Contract — the measurement surface CP3-C6 will certify against. It is
// contract-driven like the rest of the harness: providers are consumed
// through the store.Store surface only, and the corpus comes exclusively
// from the generated artefacts (IF-4).
//
// For a given provider the runner persists every accepted fixture of the
// generated corpus into a fresh store, enumerates every populated class,
// verifies canonical ordering and self-consistency (the enumeration output
// must equal the persisted population, in the canonical enumeration order),
// probes the absent-class path (empty set, never success-shaped absence of
// capability), and digests the outcome so enumeration results can be
// compared byte-for-byte across providers (ECOS-F:6:1 T-8..T-11) and across
// time (determinism).
package harness

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/chorais/lattice/internal/store"
)

// EnumerationOutcome is the measured enumeration surface of one provider
// over the generated corpus.
type EnumerationOutcome struct {
	// Provider is the registered provider name.
	Provider string `yaml:"provider"`
	// Classes are the populated contract classes, in canonical order.
	Classes []string `yaml:"classes"`
	// Refs holds the enumerated references per class, in canonical order.
	Refs map[string][]store.RecordRef `yaml:"refs"`
	// Digest is the canonical SHA-256 digest over the ordered enumeration
	// (class by class, reference by reference).
	Digest string `yaml:"digest"`
	// AbsentProbe records that enumeration of a class with no persisted
	// records yields an empty set (deterministic; never success-shaped
	// absence of capability).
	AbsentProbePass bool     `yaml:"absent_probe_pass"`
	Pass            bool     `yaml:"pass"`
	Detail          string   `yaml:"detail,omitempty"`
	Total           int      `yaml:"total"`
	Failed          int      `yaml:"failed"`
	Failures        []string `yaml:"failures,omitempty"`
}

// absentEnumerationClass is a class name guaranteed to receive no persisted
// record from the corpus: it probes the empty-class enumeration path.
const absentEnumerationClass = "FA-ENUMERATION-ABSENT-PROBE"

// RunEnumeration measures the enumeration surface of one provider
// provisioned through open under a fresh scratch root, mirroring RunCorpus.
// A returned error means the runner could not execute; enumeration verdicts
// — including failures — are carried in the outcome.
func RunEnumeration(c Corpus, provider string, open Opener) (EnumerationOutcome, error) {
	out := EnumerationOutcome{
		Provider: provider,
		Refs:     map[string][]store.RecordRef{},
	}

	entries, err := loadIndex(c)
	if err != nil {
		return out, err
	}

	root, err := os.MkdirTemp("", "lattice-enumeration-"+provider+"-")
	if err != nil {
		return out, fmt.Errorf("provision enumeration scratch root: %w", err)
	}
	defer os.RemoveAll(root)

	st, err := open(root)
	if err != nil {
		return out, fmt.Errorf("open enumeration provider %q: %w", provider, err)
	}

	// Persist every accepted fixture; collect the persisted population per
	// class (the enumeration ground truth).
	persisted := map[string][]store.RecordRef{}
	for _, entry := range entries {
		if entry.Expected != expectedAccepted {
			continue
		}
		doc, err := os.ReadFile(filepath.Join(c.FixturesDir, entry.File))
		if err != nil {
			return out, fmt.Errorf("read fixture %s: %w", entry.File, err)
		}
		ref, err := st.Persist(doc)
		if err != nil {
			return out, fmt.Errorf("persist positive fixture %s: %w", entry.File, err)
		}
		persisted[ref.Class] = append(persisted[ref.Class], ref)
	}

	for class := range persisted {
		out.Classes = append(out.Classes, class)
	}
	sort.Strings(out.Classes)

	// Enumerate every populated class and measure the contract surface.
	for _, class := range out.Classes {
		refs, err := st.Enumerate(class)
		if err != nil {
			out.Failures = append(out.Failures, fmt.Sprintf("%s: enumerate: %v", class, err))
			out.Failed++
			continue
		}
		// Canonical ordering: the output must already be sorted.
		if !sort.SliceIsSorted(refs, func(i, j int) bool { return store.LessRecordRef(refs[i], refs[j]) }) {
			out.Failures = append(out.Failures, fmt.Sprintf("%s: enumeration not in canonical order", class))
			out.Failed++
			continue
		}
		// Self-consistency: the enumeration equals the persisted population.
		want := append([]store.RecordRef(nil), persisted[class]...)
		store.SortRecordRefs(want)
		if !sameRefs(refs, want) {
			out.Failures = append(out.Failures, fmt.Sprintf("%s: enumeration diverges from persisted population: got %d refs, want %d", class, len(refs), len(want)))
			out.Failed++
			continue
		}
		out.Refs[class] = refs
		out.Total += len(refs)
	}

	// Absent-class probe: empty set, no error, never success-shaped absence
	// of capability.
	absentRefs, absentErr := st.Enumerate(absentEnumerationClass)
	out.AbsentProbePass = absentErr == nil && absentRefs != nil && len(absentRefs) == 0
	if !out.AbsentProbePass {
		out.Failures = append(out.Failures, fmt.Sprintf("absent-class probe failed: err=%v refs=%v", absentErr, absentRefs))
		out.Failed++
	}

	out.Digest = enumerationDigest(out.Classes, out.Refs)
	out.Pass = out.Failed == 0
	if out.Pass {
		out.Detail = fmt.Sprintf("enumerated %d classes, %d references, canonical order, absent probe empty", len(out.Classes), out.Total)
	}
	closeStoreEnum(st)
	return out, nil
}

// EnumerationsAgree reports whether two enumeration outcomes are equivalent:
// identical class populations, identical ordered references per class and
// identical digests. Any divergence is a conformance breach, not a provider
// characteristic (E2-R1 posture applied to the enumeration surface).
func EnumerationsAgree(a, b EnumerationOutcome) (bool, string) {
	if len(a.Classes) != len(b.Classes) {
		return false, fmt.Sprintf("class population differs: %s enumerated %d classes, %s enumerated %d", a.Provider, len(a.Classes), b.Provider, len(b.Classes))
	}
	for i, class := range a.Classes {
		if b.Classes[i] != class {
			return false, fmt.Sprintf("class population differs at %d: %q vs %q", i, class, b.Classes[i])
		}
	}
	if a.Digest != b.Digest {
		return false, fmt.Sprintf("enumeration digest differs: %s=%s, %s=%s", a.Provider, a.Digest, b.Provider, b.Digest)
	}
	for _, class := range a.Classes {
		if !sameRefs(a.Refs[class], b.Refs[class]) {
			return false, fmt.Sprintf("enumeration for class %s differs between %s and %s", class, a.Provider, b.Provider)
		}
	}
	return true, fmt.Sprintf("enumeration agrees: %d classes, %d references, identical canonical order", len(a.Classes), a.Total)
}

// enumerationDigest computes the canonical digest over the ordered
// enumeration: one "class/id" line per reference, classes in canonical
// order, references in canonical order.
func enumerationDigest(classes []string, refs map[string][]store.RecordRef) string {
	h := sha256.New()
	for _, class := range classes {
		for _, r := range refs[class] {
			fmt.Fprintf(h, "%s/%s\n", r.Class, r.ID)
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

// sameRefs compares reference populations element-wise (both already in
// canonical order).
func sameRefs(a, b []store.RecordRef) bool {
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

// closeStoreEnum closes a provider whose concrete type carries Close.
func closeStoreEnum(st store.Store) {
	type closer interface{ Close() error }
	if c, ok := st.(closer); ok {
		c.Close()
	}
}
