package iceberg

// policy.go — the archival policy transition model of record (IPD-D3, the
// PL-0..PL-3 model accepted by IPD-PD-2). Enforces, with no silent loss, no
// silent downgrade and no trigger ambiguity:
//
//   - the retired floor: once retired, an artefact never descends below
//     PL-2 — "retirement deletes nothing. Retirement closes." (DEL-3);
//   - de-escalation is lawful only via expiry of the governing T2
//     instruction or a new T1 act (IPD-D2 §6);
//   - restore of retired material is doctrine-denied (IPD-D4 §3, DEL-3
//     terminality) — not merely access-denied;
//   - PL-1→PL-0 exists only for Class F via T6 (taxonomy floor).
//
// Every decision — applied, denied or invalid — is returned as data so the
// Preservation Catalogue can record the full transition history (IRT-32;
// no information loss).

// Outcome classifies a policy decision.
type Outcome string

const (
	OutcomeApplied Outcome = "APPLIED"
	OutcomeDenied  Outcome = "DENIED"
	OutcomeInvalid Outcome = "INVALID"
)

// Decision is the evaluated policy outcome of one resolution against one
// artefact's current custody posture.
type Decision struct {
	Outcome         Outcome
	From            PolicyLevel
	To              PolicyLevel
	AccessBefore    AccessPosture
	AccessAfter     AccessPosture
	LifecycleBefore LifecyclePosture
	LifecycleAfter  LifecyclePosture
	Winner          TriggerType
	Reason          string
}

// Apply evaluates a resolved trigger set against an artefact's current
// custody posture under the archival policy of record. It is pure: no wall
// clock, no environment, no state mutation (the caller records the outcome).
func Apply(class Class, current PolicyLevel, access AccessPosture, lifecycle LifecyclePosture, res Resolution, resolutionErr error) Decision {
	d := Decision{
		From:            current,
		To:              current,
		AccessBefore:    access,
		AccessAfter:     access,
		LifecycleBefore: lifecycle,
		LifecycleAfter:  lifecycle,
		Winner:          res.Winner,
	}
	if resolutionErr != nil {
		d.Outcome = OutcomeInvalid
		d.Winner = ""
		d.Reason = resolutionErr.Error()
		return d
	}

	// De-escalation lawfulness: reducing preservation is lawful only via
	// expiry of the governing T2 instruction or a new T1 act (IPD-D2 §6).
	// The single doctrine-carved exception is the Class F taxonomy floor:
	// a PL-1 temporary derived artefact descends to PL-0 on retention-window
	// expiry via T6 (IPD-D3 §3) — "no longer held as an artefact" with its
	// Class E inputs retained. A Class F artefact raised to PL-2 by T1/T2
	// override may not descend by mere window expiry.
	taxonomyFloor := res.Winner == T6PolicyRetention &&
		class == ClassDerived &&
		current == PolicyLevelActive &&
		res.Level == PolicyLevelNotPreserved
	if res.Level.rank() < current.rank() && !taxonomyFloor &&
		res.Winner != T1ManualPreservation && res.Winner != T2GovernanceHold {
		d.Outcome = OutcomeDenied
		d.Reason = "policy de-escalation from " + string(current) + " to " + string(res.Level) +
			" is lawful only via expiry of the governing T2 instruction or a new T1 act (IPD-D2 §6); no silent downgrade"
		return d
	}

	// Retired floor: retirement is terminal in lifecycle but caps nothing in
	// preservation except descent — a retired chain can never fall below
	// PL-2 (IPD-D2 §6; "retirement deletes nothing").
	if lifecycle == LifecycleRetired && res.Level.rank() < PolicyLevelArchived.rank() {
		d.Outcome = OutcomeDenied
		d.Reason = "retired floor: a retired chain never descends below PL-2 (IPD-D2 §6; retirement deletes nothing, retirement closes)"
		return d
	}

	d.Outcome = OutcomeApplied
	d.To = res.Level
	d.AccessAfter = res.Access
	d.LifecycleAfter = res.Lifecycle
	d.Reason = "preservation instruction applied under " + string(res.Winner)
	return d
}
