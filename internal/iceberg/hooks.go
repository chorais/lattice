package iceberg

// hooks.go — WS-S integration preparation (IR-10, ISR-1..ISR-5 handoff):
// fail-closed hook points for encryption, protected retention, historical
// access and auditability, present as typed interfaces with refusing default
// implementations.
//
// The default posture is the programme doctrine made executable: a trust
// seam that cannot fail closed shall not exist. Every default hook refuses,
// denies or discloses — no hook simulates success, no hook grants trust, and
// no hook implements cryptography, keys, authentication or authorisation.
// (IRT-16 "Nothing trusted"; IRT-17 "No encryption implemented".)

import (
	"sync"

	"github.com/chorais/lattice/internal/store"
)

// AccessHook is the historical-access seam (ISR-4). It is consulted for
// held (T2) and dark-tier (PL-3) material only; open PL-2 archival-reference
// access is the default doctrine posture (IPD-D3 §3).
type AccessHook interface {
	AllowHistorical(id string, rh RehydrationClass) (bool, string)
}

// DenyAllHistoricalAccess is the fail-closed reference default: restricted
// historical access is denied without exception until WS-S realises the
// trust fabric through the TS-1..TS-4 seams (SCD-PD-5; "a trust seam that
// cannot fail closed shall not exist").
type DenyAllHistoricalAccess struct{}

func (DenyAllHistoricalAccess) AllowHistorical(id string, rh RehydrationClass) (bool, string) {
	return false, "restricted historical access for " + id + " (" + string(rh) +
		") denied by the fail-closed default: no permission grants exist before WS-S realises identity and authorisation (ISR-4)"
}

// EncryptionHook is the protected-archival seam (ISR-1/ISR-2).
type EncryptionHook interface {
	Protect(id string) error
}

// NoEncryptionHook is the fail-closed reference default: it refuses with an
// explicit typed disclosure that encryption is WS-S scope. Iceberg implements
// no cryptography — no cipher, no key, no key store, no secrets (IRT-17).
type NoEncryptionHook struct{}

func (NoEncryptionHook) Protect(id string) error {
	return store.ET1(opIceberg, "ISR-1", "encryption",
		"encryption for "+id+" is refused: encryption and key management are WS-S scope (ISR-1/ISR-2); Iceberg implements no cryptography in ECOS-F:17")
}

// RetentionHook is the protected-retention seam (ISR-3). It is consulted
// when configured before a custody transition releases or downgrades held
// or protected material.
type RetentionHook interface {
	PermitDowngrade(id string, from, to PolicyLevel) error
}

// NoRetentionDowngrade is the fail-closed reference default: protected
// retention downgrades are refused until WS-S owns the protection layer.
type NoRetentionDowngrade struct{}

func (NoRetentionDowngrade) PermitDowngrade(id string, from, to PolicyLevel) error {
	return store.ET1(opIceberg, "ISR-3", "retention",
		"protected retention downgrade for "+id+" ("+string(from)+" → "+string(to)+") is refused: protected retention is WS-S scope (ISR-3); the default hook grants nothing")
}

// AuditEvent is one recorded audit observation (ISR-5 readiness: the audit
// seam reserves governance integration without implementing governance).
type AuditEvent struct {
	Op     string
	ID     string
	Detail string
}

// AuditSink is the audit seam (ISR-5).
type AuditSink interface {
	Record(AuditEvent) error
}

// MemoryAuditSink is a local, in-memory audit sink for single-runtime
// evidence. It records every event it is given; it is not a governance
// implementation and holds no trust authority.
type MemoryAuditSink struct {
	mu     sync.Mutex
	events []AuditEvent
}

func (m *MemoryAuditSink) Record(ev AuditEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, ev)
	return nil
}

// Events returns the recorded audit events in recording order.
func (m *MemoryAuditSink) Events() []AuditEvent {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]AuditEvent(nil), m.events...)
}
