package iceberg

// service.go — the Iceberg preservation service composition (IR-1..IR-10):
// catalogue, trigger engine, policy transitions, rehydration, replay
// verification and WS-S hooks composed over the certified store and registry
// surfaces. Single runtime, single node; no listeners, no transport, no
// service processes (AG-4 preserved).

import (
	"github.com/chorais/lattice/internal/registry"
	"github.com/chorais/lattice/internal/store"
)

// Service is the Iceberg Preservation Stewardship service.
type Service struct {
	cat *Catalogue
	st  store.Store
	reg *registry.Registry

	// Access is the historical-access seam (default: DenyAllHistoricalAccess).
	Access AccessHook
	// Encryption is the protected-archival seam (default: NoEncryptionHook).
	Encryption EncryptionHook
	// Retention is the protected-retention seam (default: NoRetentionDowngrade).
	Retention RetentionHook
	// Audit is the audit seam (default: MemoryAuditSink).
	Audit AuditSink
}

// NewService composes the preservation service over a certified store and an
// optional registry. Every hook defaults to its fail-closed posture: nothing
// is trusted before WS-S (IRT-16).
func NewService(st store.Store, reg *registry.Registry) *Service {
	return &Service{
		cat:        NewCatalogue(),
		st:         st,
		reg:        reg,
		Access:     DenyAllHistoricalAccess{},
		Encryption: NoEncryptionHook{},
		Retention:  NoRetentionDowngrade{},
		Audit:      &MemoryAuditSink{},
	}
}

// Catalogue returns the Preservation Catalogue.
func (s *Service) Catalogue() *Catalogue { return s.cat }

// Admit admits an artefact with its preserved material (catalogue-resident
// kinds). Store-resident kinds should be admitted through AdmitStore so the
// integrity digest anchors the stored bytes.
func (s *Service) Admit(id string, kind ArtefactKind, content []byte) (Entry, error) {
	e, err := s.cat.Admit(id, kind, content)
	s.audit("admit", id, "kind "+string(kind)+", class "+string(e.Class))
	return e, err
}

// AdmitStore admits a store-resident artefact (Class D): the preserved
// material is the stored bytes; the integrity digest anchors them for all
// later rehydration verification (IRT-13).
func (s *Service) AdmitStore(ref store.RecordRef, kind ArtefactKind) (Entry, error) {
	data, err := s.st.Retrieve(ref)
	if err != nil {
		return Entry{}, err
	}
	e, err := s.cat.Admit(ref.String(), kind, data)
	if err != nil {
		return Entry{}, err
	}
	s.audit("admit-store", ref.String(), "kind "+string(kind)+", class "+string(e.Class))
	return e, nil
}

// ApplyTriggers resolves and applies one preservation instruction set for a
// catalogued artefact. Every resolution — applied, denied or invalid — is
// recorded in the catalogue with the full trigger input set and the winning
// trigger (IRT-32). An invalid resolution executes no archival action and is
// disclosed as a typed failure (IRT-3).
func (s *Service) ApplyTriggers(id string, set TriggerSet) (TransitionRecord, error) {
	entry, ok := s.cat.Lookup(id)
	if !ok {
		return TransitionRecord{}, store.ET1(opIceberg, RuleTaxonomy, "id",
			"preservation instructions target uncatalogued artefact "+id+" (fail closed)")
	}
	res, err := ResolveTriggers(entry.Class, entry.Level, set)
	decision := Apply(entry.Class, entry.Level, entry.Access, entry.Lifecycle, res, err)
	rec, recErr := s.cat.Record(id, triggerInputs(set), decision)
	if recErr != nil {
		return rec, recErr
	}
	s.audit("triggers", id, "outcome "+string(decision.Outcome)+", winner "+string(decision.Winner))
	if decision.Outcome == OutcomeInvalid {
		return rec, err
	}
	return rec, nil
}

// triggerInputs renders the wire form of the full trigger input set.
func triggerInputs(set TriggerSet) []TriggerInput {
	out := make([]TriggerInput, 0, len(set))
	for _, tr := range set {
		out = append(out, TriggerInput{
			Type:          tr.Type,
			InstructionID: tr.Instruction.ID,
			Directions:    append([]Direction(nil), tr.Instruction.Directions...),
			Precedence:    tr.Instruction.Precedence,
		})
	}
	return out
}

// RebuildCustody reconstructs custody state purely from the recorded
// transition history (IRT-14; DR-1 evidence).
func (s *Service) RebuildCustody() (map[string]CustodyState, error) { return s.cat.RebuildCustody() }

// ExportWireGrade renders the catalogue at the wire-grade boundary (DR-5).
func (s *Service) ExportWireGrade() ([]byte, error) { return s.cat.ExportWireGrade() }

func (s *Service) audit(op, id, detail string) {
	if s.Audit == nil {
		return
	}
	_ = s.Audit.Record(AuditEvent{Op: op, ID: id, Detail: detail})
}
