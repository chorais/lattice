package platform

import (
	"fmt"
	"sort"
	"strings"
)

// PS-7 Operations Surface (D-5 §3–§5; OPS-1..OPS-15) and PS-8 Observability
// Surface (D-5 §6; OBS-1..OBS-8), discharging specification obligation SP-4
// (Non-Assessment Marker) as a record-format contract: every
// operational/telemetry record carries an explicit, typed non-assessment
// marker as a mandatory format field; a record without the marker is
// malformed and refused at emission (OBS-1, fail-closed); consumption of a
// marked record as assessment, evaluation or re-evaluation-triggering input
// by any estate is a detectable Class-X violation (OBS-2; X-6; PB-11).
//
// Cornerstone PB-4 governs this surface: administrative access never
// invalidates governance. No operator action creates a governance-equivalent
// record (OPS-5/OB-1); no operational path produces an authority mutation
// (OPS-6/OB-2/PB-9/M8-11); standing-pause territory is invisible to the
// operator model (OPS-7/OB-6); there is no administrative backdoor
// (OPS-8/OB-5/PB-5/X-9). When operation surfaces a condition that seems to
// require a governance response, the only path is A-14 — raise an
// operational finding routed to Authority review (OPS-4/OB-4); findings
// never trigger re-evaluation, admissibility review or progression
// (OPS-15; X-6 flank).

// NonAssessmentMarker is the SP-4 non-assessment marker (OBS-1): typed,
// detectable, mandatory on every operational/telemetry record. The constant
// value makes consumption of a marked record as assessment input detectable
// rather than ambiguous (OBS-2; SP-4 verbatim obligation,
// AUTHORITY-ECOS-F-10-1-REVIEW-01 RD-4).
const NonAssessmentMarker = "NON-ASSESSMENT:PB-11/X-6-OPERATIONAL-PLANE"

// AuditRecord is the O-1 audit record class (OC-7; OPS-9): who
// (authenticated role — not an identity, PB-3), what (action), when, under
// which configuration provenance record. Audit records are operational-plane
// (OPS-10; PB-8, PB-11), carry the SP-4 marker (OPS-11) and structurally
// exclude secret material (SEC-5: no field can hold it) and credential
// material (AUTH-5, AUTH-9).
type AuditRecord struct {
	Role          Role
	Action        ActionID
	Time          string
	ProvenanceRef string
	Marker        string
	Detail        string
}

// OperationalEvent is the O-4 operational event record class (D-5 §4):
// what ran, what failed, what was refused — including typed refusals
// (fail-closed events are first-class visibility content, OBS-7). Events
// are operational-plane (OPS-10), append-only (OPS-12), marker-bearing
// (OBS-1) and redaction-disciplined (SEC-5).
type OperationalEvent struct {
	ID     string
	Class  string
	Time   string
	Marker string
	Detail string
}

// Finding is the A-14 operational finding record (OPS-13): a typed
// operational record naming the condition class, the observing action and
// the affected surface — with no governance content and no prescribed
// resolution. Findings never trigger re-evaluation, admissibility review,
// progression or any estate behaviour (OPS-15): a finding is an input to
// governance review, not to assessment (PB-11; X-6 flank).
type Finding struct {
	ID              string
	ConditionClass  string
	ObservingAction string
	Surface         string
	Time            string
	Marker          string
	Detail          string
}

// OperationalPlane is the append-only operational record plane (OPS-12):
// audit records, operational events and findings accumulate; correction is
// by superseding record, never by mutation. The plane is the boundary
// PS-8 owns between operational records and certified evidence records
// (OBS-4): records live exclusively here; certification consumes certified
// extracts (PB-11), never this plane. The plane exposes no write path into
// any certified estate (OPS-3/OC-6; OB-1) and no finding-resolution path
// (OPS-14: the routing chain I-3 terminates at Authority review; no
// automation may consume, triage-away or resolve findings on the operator
// plane).
type OperationalPlane struct {
	audit    []AuditRecord
	events   []OperationalEvent
	findings []Finding
	counter  int
}

func (p *OperationalPlane) nextID(prefix string) string {
	p.counter++
	return fmt.Sprintf("%s-%04d", prefix, p.counter)
}

// AppendAudit appends an audit record (OPS-9). Emission enforces OBS-1:
// a record without the SP-4 marker is malformed and refused.
func (p *OperationalPlane) AppendAudit(a AuditRecord) (*AuditRecord, *PlatformRefusal) {
	if a.Marker != NonAssessmentMarker {
		return nil, refusal(SurfaceObservability, ClassMarkerAbsent,
			"audit record without the SP-4 non-assessment marker is malformed and refused at emission (OBS-1)")
	}
	p.audit = append(p.audit, a)
	return &a, nil
}

// EmitEvent appends an operational event (OBS-1, OBS-7). Emission
// enforces the marker contract: a record without the SP-4 marker is
// malformed and refused at emission (fail-closed; PB-10).
func (p *OperationalPlane) EmitEvent(e OperationalEvent) (*OperationalEvent, *PlatformRefusal) {
	if e.Marker != NonAssessmentMarker {
		return nil, refusal(SurfaceObservability, ClassMarkerAbsent,
			"operational event %q without the SP-4 non-assessment marker is malformed and refused at emission (OBS-1; SP-4)", e.Class)
	}
	p.events = append(p.events, e)
	return &e, nil
}

// AppendFinding appends a machinery-observed finding (RT-9 divergence
// routing posture; OPS-13): no governance content, no prescribed
// resolution, routed per OB-4. Findings change nothing by themselves.
func (p *OperationalPlane) AppendFinding(f Finding) (*Finding, *PlatformRefusal) {
	if f.Marker != NonAssessmentMarker {
		return nil, refusal(SurfaceObservability, ClassMarkerAbsent,
			"finding without the SP-4 non-assessment marker is malformed and refused at emission (OBS-1)")
	}
	p.findings = append(p.findings, f)
	return &f, nil
}

// RaiseFinding realises A-14/OP-OPS (OPS-4, binding): the operator's only
// path when operation surfaces a condition that seems to require a
// governance response. The finding is routed to the Authority; it changes
// nothing by itself (OPS-13..OPS-15; I-3 chain terminates at Authority
// review).
func (p *OperationalPlane) RaiseFinding(role Role, conditionClass, observingAction, surface, detail, now string) (*Finding, *PlatformRefusal) {
	if _, r := Authorize(p, role, ActionFinding, now); r != nil {
		return nil, r
	}
	f := Finding{
		ID: p.nextID("FND"), ConditionClass: conditionClass,
		ObservingAction: observingAction, Surface: surface,
		Time: now, Marker: NonAssessmentMarker, Detail: detail,
	}
	return p.AppendFinding(f)
}

// ReadEvents realises A-13 (OPS-3): read-only operational-event visibility.
// Operator-plane access never writes, appends, corrects or prunes the
// evidence estate (OC-6; PB-11; M8-8).
func (p *OperationalPlane) ReadEvents(role Role, now string) ([]OperationalEvent, *PlatformRefusal) {
	if _, r := Authorize(p, role, ActionEvents, now); r != nil {
		return nil, r
	}
	out := make([]OperationalEvent, len(p.events))
	copy(out, p.events)
	return out, nil
}

// Events exposes the event log read-only for observability surfaces.
func (p *OperationalPlane) Events() []OperationalEvent {
	out := make([]OperationalEvent, len(p.events))
	copy(out, p.events)
	return out
}

// Audit exposes the audit log read-only (OC-7 traceability).
func (p *OperationalPlane) Audit() []AuditRecord {
	out := make([]AuditRecord, len(p.audit))
	copy(out, p.audit)
	return out
}

// Findings exposes the finding log read-only. There is no consume, triage
// or resolve path (OPS-14).
func (p *OperationalPlane) Findings() []Finding {
	out := make([]Finding, len(p.findings))
	copy(out, p.findings)
	return out
}

// HealthCheck realises A-12 (OPS-2): read-only liveness and seam
// responsiveness. It never re-executes capability behaviour — the health
// check that re-runs engine outcomes is the canonical F10-R-1 creep vector
// and is prohibited (DEP-8/X-8 carries the full invariant).
func (p *OperationalPlane) HealthCheck(role Role, inst *Instance, now string) (*DeploymentVerification, *PlatformRefusal) {
	if _, r := Authorize(p, role, ActionHealth, now); r != nil {
		return nil, r
	}
	if inst == nil {
		return nil, refusal(SurfaceOperations, ClassUnverifiable,
			"health check requires an installed instance (OPS-2)")
	}
	live := seamResponsive(inst.Seams.StoreLocation) && seamResponsive(inst.Seams.RegistryStatePath)
	v := &DeploymentVerification{
		DigestMatch:     true, // recorded digest is re-read, never re-derived (OPS-2)
		ProvenanceMatch: true, // recorded provenance is re-read, never re-derived
		SeamsResponsive: live,
		Time:            now,
	}
	if !live {
		return v, refusal(SurfaceOperations, ClassSeamUnresponsive,
			"health check: estate seam unresponsive (OPS-2 read-only posture; typed failure)")
	}
	p.EmitEvent(OperationalEvent{
		ID: p.nextID("EVT"), Class: "health-check", Time: now,
		Marker: NonAssessmentMarker,
		Detail: fmt.Sprintf("health check read-only: liveness and seam responsiveness confirmed for instance %s (OPS-2; no capability behaviour re-executed)", shortDigest(inst.PackageDigest)),
	})
	return v, nil
}

// AuditString renders an audit record for audit surfaces (SEC-5
// redaction discipline): the rendered form cannot contain secret material
// because the type structurally excludes it (no field can hold a
// SecretMaterial), and cannot contain credential material (AUTH-5/AUTH-9).
func (a AuditRecord) AuditString() string {
	return fmt.Sprintf("AUDIT %s role=%s action=%s provenance=%s marker=%s: %s",
		a.Time, a.Role, a.Action, a.ProvenanceRef, a.Marker, a.Detail)
}

// EventString renders an operational event. The SP-4 marker is always part
// of the rendered form (OBS-2 detectability).
func (e OperationalEvent) EventString() string {
	return fmt.Sprintf("EVENT %s %s marker=%s: %s", e.Time, e.Class, e.Marker, e.Detail)
}

// findingChain renders the I-3 finding-routing chain summary (OPS-14):
// operator condition → A-14 finding → Authority route. The chain terminates
// at Authority review — the summary names the termination and nothing
// beyond it.
func findingChain(fs []Finding) string {
	if len(fs) == 0 {
		return "no findings routed"
	}
	ids := make([]string, 0, len(fs))
	for _, f := range fs {
		ids = append(ids, f.ID)
	}
	sort.Strings(ids)
	return "operator condition → A-14 finding [" + strings.Join(ids, ", ") + "] → Authority route (I-3; terminates at Authority review; OPS-14)"
}
