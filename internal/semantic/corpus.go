package semantic

import (
	"fmt"
	"strings"

	"github.com/chorais/lattice/internal/registergen"
)

// Corpus is the Layer-2 index of the registered invariant corpus, loaded
// exclusively from the Canonical Contract Register via the registergen
// loader (Register Revision 13 remains authoritative; the engine never
// reinterprets register content). Every invariant is classified
// deterministically from register data alone — invariant rule text and
// field contracts — with no sampling and no hand-maintained list.
type Corpus struct {
	// Revision is the register revision the corpus was built from.
	Revision int
	// Classes are the corpus class entries in register load order.
	Classes []ClassEntry
}

// ClassEntry is one class of the invariant corpus.
type ClassEntry struct {
	ID        string
	Name      string
	Status    string
	OwningADR string
	// Invariants are the class invariants in register order.
	Invariants []InvariantEntry
	// Fields are the class field contracts in register order.
	Fields []registergen.Field
	// identity is the register-marked canonical identity field, resolved
	// via the OBS-4:3-A discipline (identity resolves from register
	// authority, never from structural inference alone).
	identity *registergen.Field
}

// InvariantEntry is one classified invariant of the corpus.
type InvariantEntry struct {
	ID   string
	Rule string
	// Kind is the deterministic mechanical classification.
	Kind InvKind
	// Disposition is the corpus-level evaluation disposition (the D-2
	// matrix row).
	Disposition Disposition
	// OwningADR is the authority lineage: the first ADR cited by the rule
	// text, else the class owning ADR.
	OwningADR string
	// Note carries the deterministic classification provenance shown in
	// the execution matrix.
	Note string
}

// LoadCorpus loads and classifies the full invariant corpus from the
// Canonical Contract Register.
func LoadCorpus() (*Corpus, error) {
	src, err := registergen.LoadContractSource()
	if err != nil {
		return nil, fmt.Errorf("load contract source: %w", err)
	}
	c := &Corpus{Revision: src.Register.Register.Revision}
	for _, fam := range src.Families {
		for _, class := range fam.Classes {
			entry := ClassEntry{
				ID:        class.ID,
				Name:      class.Name,
				Status:    class.Status,
				OwningADR: class.OwningADR,
				Fields:    class.Fields,
			}
			for _, inv := range class.Invariants {
				kind, meta := classifyInvariant(class, inv)
				e := InvariantEntry{
					ID:          inv.ID,
					Rule:        inv.Rule,
					Kind:        kind,
					OwningADR:   firstADR(inv.Rule, class.OwningADR),
					Disposition: kindDisposition(kind),
				}
				e.Note = meta.note
				entry.Invariants = append(entry.Invariants, e)
			}
			if class.Status == "field-level-implemented" {
				if err := entry.resolveIdentity(); err != nil {
					return nil, err
				}
			}
			c.Classes = append(c.Classes, entry)
		}
	}
	return c, nil
}

// resolveIdentity resolves the class identity field from register authority
// alone (OBS-4:3-A discipline — never from structural inference alone),
// by a tiered deterministic rule verified against the full Register
// Revision 12 population (37 + 4 + 1 = 42 implemented classes):
//
//	T1  a field whose notes open with the "IR-1 identity field" marker
//	    (37 classes);
//	T2  otherwise a field named "Id" (4 derived classes whose identity
//	    discipline is carried by their derivation ADR rather than the
//	    IR-1 marker);
//	T3  otherwise a sole exactly-one Identifier-typed field
//	    (FA-RELATIONSHIP-AGGREGATE: Aggregate Identity, ADR-0139 D-3).
//
// Every tier must be unambiguous; the corpus refuses to build otherwise.
func (ce *ClassEntry) resolveIdentity() error {
	for i := range ce.Fields {
		if strings.HasPrefix(ce.Fields[i].Notes, "IR-1 identity field") {
			if ce.identity != nil {
				return fmt.Errorf("class %s: multiple IR-1 identity field markers", ce.ID)
			}
			ce.identity = &ce.Fields[i]
		}
	}
	if ce.identity != nil {
		return nil
	}
	for i := range ce.Fields {
		if ce.Fields[i].Name == "Id" {
			if ce.identity != nil {
				return fmt.Errorf("class %s: multiple Id fields", ce.ID)
			}
			ce.identity = &ce.Fields[i]
		}
	}
	if ce.identity != nil {
		return nil
	}
	for i := range ce.Fields {
		f := &ce.Fields[i]
		if f.Type == "Identifier" && f.Cardinality == "exactly-one" {
			if ce.identity != nil {
				return fmt.Errorf("class %s: identity ambiguous — multiple exactly-one Identifier fields and no IR-1 marker or Id field", ce.ID)
			}
			ce.identity = f
		}
	}
	if ce.identity == nil {
		return fmt.Errorf("class %s: identity not resolvable from register authority (no IR-1 marker, Id field, or sole exactly-one Identifier)", ce.ID)
	}
	return nil
}

// Class returns the corpus entry for a register class id.
func (c *Corpus) Class(id string) (*ClassEntry, error) {
	for i := range c.Classes {
		if c.Classes[i].ID == id {
			return &c.Classes[i], nil
		}
	}
	return nil, fmt.Errorf("class %s is not a register class", id)
}

// IdentityField returns the register-marked canonical identity field of a
// class (IR-1; OBS-4:3-A register-authority discipline).
func (ce *ClassEntry) IdentityField() *registergen.Field { return ce.identity }

// CorpusStats are the corpus integrity totals (deterministic; asserted by
// tests and reported in the execution matrix).
type CorpusStats struct {
	Classes           int `yaml:"classes"`
	Implemented       int `yaml:"implemented_classes"`
	Determined        int `yaml:"determined_classes"`
	Invariants        int `yaml:"invariants"`
	Identity          int `yaml:"kind_identity"`
	RefNoEmbed        int `yaml:"kind_references_never_embed"`
	EpistemicKey      int `yaml:"kind_epistemic_key_prohibition"`
	MinimumRefs       int `yaml:"kind_minimum_reference_surfaces"`
	CorpusUnique      int `yaml:"kind_corpus_composite_uniqueness"`
	DoctrineBound     int `yaml:"kind_doctrine_bound"`
	DirectEvaluated   int `yaml:"direct_evaluated_kinds"`
	RoutedObligations int `yaml:"routed_field_obligations"`
}

// Stats computes the corpus totals.
func (c *Corpus) Stats() CorpusStats {
	s := CorpusStats{}
	for _, ce := range c.Classes {
		s.Classes++
		switch ce.Status {
		case "field-level-implemented":
			s.Implemented++
		case "determined-no-derivation":
			s.Determined++
		}
		for _, inv := range ce.Invariants {
			s.Invariants++
			switch inv.Kind {
			case KindIdentity:
				s.Identity++
			case KindRefNoEmbed:
				s.RefNoEmbed++
			case KindEpistemicKey:
				s.EpistemicKey++
			case KindMinimumRefs:
				s.MinimumRefs++
			case KindCorpusUnique:
				s.CorpusUnique++
			case KindDoctrineBound:
				s.DoctrineBound++
			}
		}
	}
	s.DirectEvaluated = s.Identity + s.RefNoEmbed + s.EpistemicKey + s.MinimumRefs + s.CorpusUnique
	// Routed field obligations implemented at 5:1 (ECOS-F:5:0 D-3):
	// OBS-4:3-C merged with OBS-4:4-C (one obligation) and TemporalInstant
	// semantics (one obligation).
	s.RoutedObligations = 2
	return s
}

// Classification renders the deterministic per-invariant classification —
// the machine-generated core of the D-2 invariant execution matrix. The
// output is a pure function of the register: reruns are byte-identical.
func (c *Corpus) Classification() string {
	var b strings.Builder
	s := c.Stats()
	fmt.Fprintf(&b, "# Invariant corpus classification (semantic engine, ECOS-F:5:1)\n")
	fmt.Fprintf(&b, "# Register revision: %d · classes: %d · invariants: %d\n", c.Revision, s.Classes, s.Invariants)
	fmt.Fprintf(&b, "# kinds: identity=%d references-never-embed=%d epistemic-key=%d minimum-refs=%d corpus-unique=%d doctrine-bound=%d\n",
		s.Identity, s.RefNoEmbed, s.EpistemicKey, s.MinimumRefs, s.CorpusUnique, s.DoctrineBound)
	fmt.Fprintf(&b, "#\n")
	fmt.Fprintf(&b, "# class | invariant | kind | disposition | owning ADR | rule | note\n")
	for _, ce := range c.Classes {
		for _, inv := range ce.Invariants {
			rule := inv.Rule
			if i := strings.Index(rule, " — "); i > 0 {
				rule = rule[:i]
			}
			fmt.Fprintf(&b, "%s | %s | %s | %s | %s | %s | %s\n",
				ce.ID, inv.ID, inv.Kind, inv.Disposition, inv.OwningADR, rule, inv.Note)
		}
	}
	return b.String()
}

// firstADR extracts the first ADR-xxxx citation from rule text, falling back
// to the class owning ADR.
func firstADR(rule, fallback string) string {
	if i := strings.Index(rule, "ADR-"); i >= 0 {
		j := i + 4
		for j < len(rule) && rule[j] >= '0' && rule[j] <= '9' {
			j++
		}
		if j > i+4 {
			return rule[i:j]
		}
	}
	return fallback
}
