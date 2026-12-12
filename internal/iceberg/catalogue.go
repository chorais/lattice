package iceberg

// catalogue.go — the Preservation Catalogue of record (IPD-D3 §6, IR-1): the
// authoritative preservation index tracking class, policy level, access and
// lifecycle posture, trigger resolution history, rehydration entitlements
// and replay obligations for every admitted artefact.
//
// Custody discipline (IRT-14): the catalogue's custody state reconstructs
// purely from its transition history — nothing is trusted that cannot be
// rebuilt from the recorded transitions. Export (DR-5) renders the catalogue
// at a wire-grade, language-neutral boundary (canonical JSON, deterministic
// key order, no Go-runtime assumptions).

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"sync"

	"github.com/chorais/lattice/internal/store"
)

// Entry is one catalogued preservation artefact.
type Entry struct {
	ID           string             `json:"id"`
	Kind         ArtefactKind       `json:"kind"`
	Class        Class              `json:"class"`
	Status       PreservationStatus `json:"status"`
	Level        PolicyLevel        `json:"level"`
	Access       AccessPosture      `json:"access"`
	Lifecycle    LifecyclePosture   `json:"lifecycle"`
	ReplayTier   ReplayTier         `json:"replay-tier"`
	Entitlements []RehydrationClass `json:"entitlements"`
	Digest       string             `json:"digest"`
	Transitions  []TransitionRecord `json:"transitions"`

	// Content is the preserved material for non-store-resident kinds
	// (Classes A/B/C/E/F). Store-resident Class D kinds resolve through
	// Registry truth and carry no duplicated content here.
	Content []byte `json:"-"`
}

// TriggerInput is the wire form of one trigger input as presented to
// resolution. The full input set is recorded on every transition (IRT-32 —
// the catalogue records all trigger inputs, the winning trigger, the
// resulting state and the transition history with no information loss).
type TriggerInput struct {
	Type          TriggerType `json:"type"`
	InstructionID string      `json:"instruction-id"`
	Directions    []Direction `json:"directions"`
	Precedence    int         `json:"precedence"`
}

// TransitionRecord is one recorded custody transition.
type TransitionRecord struct {
	Seq             int              `json:"seq"`
	From            PolicyLevel      `json:"from"`
	To              PolicyLevel      `json:"to"`
	AccessBefore    AccessPosture    `json:"access-before"`
	AccessAfter     AccessPosture    `json:"access-after"`
	LifecycleBefore LifecyclePosture `json:"lifecycle-before"`
	LifecycleAfter  LifecyclePosture `json:"lifecycle-after"`
	TriggerInputs   []TriggerInput   `json:"trigger-inputs"`
	Winner          TriggerType      `json:"winner"`
	Outcome         Outcome          `json:"outcome"`
	Reason          string           `json:"reason"`
}

// CustodyState is the reconstructed custody posture of one artefact.
type CustodyState struct {
	Level     PolicyLevel
	Access    AccessPosture
	Lifecycle LifecyclePosture
	Seq       int
}

// Catalogue is the Preservation Catalogue (IR-1). It is preserve-forever
// itself: entries are never deleted, transitions are never elided.
type Catalogue struct {
	mu      sync.Mutex
	entries map[string]*Entry
	seq     int
}

// NewCatalogue constructs an empty catalogue.
func NewCatalogue() *Catalogue {
	return &Catalogue{entries: map[string]*Entry{}}
}

// Admit admits an artefact into the catalogue at PL-1 with its classification
// profile of record (IPD-D3 §3: Class D enters at admission as PL-1;
// instruments and evidence enter with their governing material). The digest
// is the integrity anchor for all later rehydration verification (IRT-13).
func (c *Catalogue) Admit(id string, kind ArtefactKind, content []byte) (Entry, error) {
	if id == "" {
		return Entry{}, store.ET1(opIceberg, RuleTaxonomy, "id",
			"preservation admission requires a declared artefact identity (fail closed)")
	}
	if len(content) == 0 {
		return Entry{}, store.ET1(opIceberg, RuleTaxonomy, "content",
			"preservation admission requires preserved material; Iceberg admits artefacts, not placeholders")
	}
	profile, err := ProfileOf(kind)
	if err != nil {
		return Entry{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.entries[id]; exists {
		return Entry{}, store.ET1(opIceberg, RuleTaxonomy, "id",
			"artefact "+id+" is already catalogued; duplicate custody is refused (DR-1: a chain identity has exactly one custodian)")
	}
	sum := sha256.Sum256(content)
	e := Entry{
		ID:           id,
		Kind:         profile.Kind,
		Class:        profile.Class,
		Status:       profile.Status,
		Level:        PolicyLevelActive,
		Access:       AccessOpen,
		Lifecycle:    LifecycleActive,
		ReplayTier:   profile.ReplayTier,
		Entitlements: append([]RehydrationClass(nil), profile.Entitlements...),
		Digest:       hex.EncodeToString(sum[:]),
		Content:      append([]byte(nil), content...),
	}
	c.entries[id] = &e
	return e.clone(), nil
}

// Lookup returns a copy of the entry, if catalogued.
func (c *Catalogue) Lookup(id string) (Entry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[id]
	if !ok {
		return Entry{}, false
	}
	return e.clone(), true
}

// Entries returns all entries in canonical (sorted by identity) order.
func (c *Catalogue) Entries() []Entry {
	c.mu.Lock()
	defer c.mu.Unlock()
	ids := make([]string, 0, len(c.entries))
	for id := range c.entries {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]Entry, 0, len(ids))
	for _, id := range ids {
		out = append(out, c.entries[id].clone())
	}
	return out
}

// Record appends one transition record to an entry's history and applies the
// decision's custody outcome. DENIED and INVALID transitions are recorded
// with full inputs and reason — the record is the disclosure, never a silent
// elision (IRT-32; no information loss). Nothing is ever deleted.
func (c *Catalogue) Record(id string, inputs []TriggerInput, d Decision) (TransitionRecord, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[id]
	if !ok {
		return TransitionRecord{}, store.ET1(opIceberg, RuleTaxonomy, "id",
			"transition recorded against unknown artefact "+id+" (fail closed)")
	}
	c.seq++
	rec := TransitionRecord{
		Seq:             c.seq,
		From:            d.From,
		To:              d.To,
		AccessBefore:    d.AccessBefore,
		AccessAfter:     d.AccessAfter,
		LifecycleBefore: d.LifecycleBefore,
		LifecycleAfter:  d.LifecycleAfter,
		TriggerInputs:   inputs,
		Winner:          d.Winner,
		Outcome:         d.Outcome,
		Reason:          d.Reason,
	}
	e.Transitions = append(e.Transitions, rec)
	switch d.Outcome {
	case OutcomeApplied:
		e.Level = d.To
		e.Access = d.AccessAfter
		e.Lifecycle = d.LifecycleAfter
		if d.Winner == T1ManualPreservation {
			// A T1 preserve-forever act escalates status; status never
			// de-escalates except via an explicit T1 supersession recorded
			// here — the record IS the disclosure.
			e.Status = preserveForeverIfDirective(inputs)
		}
	case OutcomeDenied, OutcomeInvalid:
		// No custody change. The refusal is recorded, not applied.
	}
	return rec, nil
}

// preserveForeverIfDirective reports StatusPreserveForever when the recorded
// inputs contain a T1 preserve-forever direction.
func preserveForeverIfDirective(inputs []TriggerInput) PreservationStatus {
	for _, in := range inputs {
		if in.Type == T1ManualPreservation {
			for _, d := range in.Directions {
				if d == DirPreserveForever {
					return StatusPreserveForever
				}
			}
		}
	}
	return ""
}

// RebuildCustody reconstructs the custody posture of every entry purely from
// its recorded transition history (IRT-14), verifying the recorded posture
// against the reconstruction. Any divergence is an integrity failure
// (fail closed) — the catalogue either rebuilds exactly or refuses.
func (c *Catalogue) RebuildCustody() (map[string]CustodyState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := map[string]CustodyState{}
	ids := make([]string, 0, len(c.entries))
	for id := range c.entries {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		e := c.entries[id]
		st := CustodyState{Level: PolicyLevelActive, Access: AccessOpen, Lifecycle: LifecycleActive}
		for _, rec := range e.Transitions {
			if rec.Outcome != OutcomeApplied {
				continue
			}
			st.Level = rec.To
			st.Access = rec.AccessAfter
			st.Lifecycle = rec.LifecycleAfter
			st.Seq = rec.Seq
			// Recorded consistency: every applied transition must be
			// non-silent — the recorded To must equal the recorded
			// lifecycle-driven floor.
			if (rec.LifecycleAfter == LifecycleRetired || rec.LifecycleAfter == LifecycleSuperseded) &&
				rec.To != PolicyLevelArchived {
				return nil, store.ET1(opIceberg, RuleTaxonomy, "custody",
					"custody reconstruction of "+id+" diverges: retired/superseded chain recorded below PL-2")
			}
		}
		if st.Level != e.Level || st.Access != e.Access || st.Lifecycle != e.Lifecycle {
			return nil, store.ET1(opIceberg, RuleTaxonomy, "custody",
				"custody reconstruction of "+id+" diverges from the recorded posture (rebuild "+string(st.Level)+"/"+string(st.Access)+"/"+string(st.Lifecycle)+
					", recorded "+string(e.Level)+"/"+string(e.Access)+"/"+string(e.Lifecycle)+"); catalogue integrity failure, fail closed (IRT-14)")
		}
		out[id] = st
	}
	return out, nil
}

// ExportWireGrade renders the catalogue at the wire-grade, language-neutral
// boundary of record (DR-5). The output is canonical: entries in sorted
// identity order, transitions in sequence order, struct-field key order
// fixed by the type declaration — byte-identical for identical custody
// state, with no Go-runtime assumptions on the consumer side.
func (c *Catalogue) ExportWireGrade() ([]byte, error) {
	entries := c.Entries()
	data, err := json.Marshal(entries)
	if err != nil {
		return nil, store.ET1(opIceberg, RuleTaxonomy, "export",
			"wire-grade catalogue export failed: "+err.Error())
	}
	return data, nil
}

func (e *Entry) clone() Entry {
	cp := *e
	cp.Entitlements = append([]RehydrationClass(nil), e.Entitlements...)
	cp.Transitions = append([]TransitionRecord(nil), e.Transitions...)
	cp.Content = append([]byte(nil), e.Content...)
	return cp
}
