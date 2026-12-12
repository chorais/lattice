package iceberg

// trigger.go — the archival trigger engine of record (IPD-PD-3): the T1..T6
// trigger set with precedence T1>T2>T3>T4>T5>T6 (IPD-D2 §2/§3), deterministic
// composition (access posture independent of structural lifecycle triggers;
// T5/T6 suppressed under governance hold; T3/T4 compose rather than conflict),
// and fail-closed resolution on every ill-formed instruction set (IPD-D2 §5.4;
// SP-5 carried into preservation).
//
// ResolveTriggers is a pure function: it consults no wall clock, no
// randomness and no environment, so equivalent trigger inputs always produce
// equivalent resolution outcomes (IRT-2/IRT-31; variance NONE).

import (
	"sort"

	"github.com/chorais/lattice/internal/store"
)

const (
	opIceberg    = "iceberg"
	RuleTaxonomy = "IPD-D1"
	RuleTrigger  = "IPD-D2"
	RulePolicy   = "IPD-D3"
)

// TriggerType is an archival trigger of record (IPD-D2 §2).
type TriggerType string

const (
	// T1ManualPreservation: an Authority or Programme preservation act;
	// overrides all automatic conditions.
	T1ManualPreservation TriggerType = "T1"
	// T2GovernanceHold: review-required / preserve-for-audit / legal-hold /
	// evidence-retention instruction; governs access posture.
	T2GovernanceHold TriggerType = "T2"
	// T3Retirement: a record chain is retired (terminal, DEL-3; tombstone
	// binds chain identity, DEL-4).
	T3Retirement TriggerType = "T3"
	// T4Supersession: a successor revision or replacement instrument.
	T4Supersession TriggerType = "T4"
	// T5Closure: commission, workstream, tranche or programme closure.
	T5Closure TriggerType = "T5"
	// T6PolicyRetention: age threshold or retention window expiry.
	T6PolicyRetention TriggerType = "T6"
)

// precedence returns the accepted ATP precedence of record: T1>T2>T3>T4>T5>T6
// (lower wins). The mapping is the design doctrine, not caller-supplied
// state; supplied metadata must agree with it or resolution fails closed
// (IRT-30).
func (t TriggerType) precedence() int {
	switch t {
	case T1ManualPreservation:
		return 1
	case T2GovernanceHold:
		return 2
	case T3Retirement:
		return 3
	case T4Supersession:
		return 4
	case T5Closure:
		return 5
	case T6PolicyRetention:
		return 6
	}
	return 0
}

// ParseTriggerType resolves a trigger type token; unknown types fail closed
// with no fallback classification (IRT-29).
func ParseTriggerType(s string) (TriggerType, error) {
	t := TriggerType(s)
	if t.precedence() == 0 {
		return "", store.ET1(opIceberg, RuleTrigger, "type",
			"trigger type "+s+" is not a member of the authoritative trigger set T1..T6 (IPD-D2 §2); resolution fails closed, no fallback classification")
	}
	return t, nil
}

// Direction is a preservation direction carried by an instruction.
type Direction string

const (
	DirPreserveForever Direction = "preserve-forever"
	DirNotPreserved    Direction = "not-preserved"
	DirHold            Direction = "hold"
	DirRelease         Direction = "release"
	DirRetire          Direction = "retire"
	DirSupersede       Direction = "supersede"
	DirArchive         Direction = "archive"
	DirExpire          Direction = "expire"
	DirRestore         Direction = "restore"
)

// lawfulDirections returns the directions each trigger type may lawfully
// carry. Any other direction fails closed (IPD-D2 §2: triggers fire as
// classified; only T1 acts are multi-directive).
func lawfulDirections(t TriggerType) []Direction {
	switch t {
	case T1ManualPreservation:
		return []Direction{DirPreserveForever, DirNotPreserved, DirHold, DirRelease,
			DirRetire, DirSupersede, DirArchive, DirExpire, DirRestore}
	case T2GovernanceHold:
		return []Direction{DirHold, DirRelease}
	case T3Retirement:
		return []Direction{DirRetire}
	case T4Supersession:
		return []Direction{DirSupersede}
	case T5Closure:
		return []Direction{DirArchive}
	case T6PolicyRetention:
		return []Direction{DirExpire}
	}
	return nil
}

// Instruction is a single preservation instruction. Precedence is mandatory
// metadata: it must be present and must agree with the trigger type's
// accepted ATP precedence, or the set fails closed (IRT-30).
type Instruction struct {
	ID         string
	Directions []Direction
	DependsOn  []string
	Precedence int
}

// Trigger pairs a trigger type with its instruction.
type Trigger struct {
	Type        TriggerType
	Instruction Instruction
}

// TriggerSet is the set of active triggers evaluated for one artefact in one
// resolution.
type TriggerSet []Trigger

// AccessPosture is the resolved access posture: OPEN or HELD (IPD-D2 §5.3 —
// T1/T2 govern access independently of structural lifecycle triggers T3/T4).
type AccessPosture string

const (
	AccessOpen AccessPosture = "OPEN"
	AccessHeld AccessPosture = "HELD"
)

// LifecyclePosture is the resolved lifecycle posture of the artefact.
type LifecyclePosture string

const (
	LifecycleActive     LifecyclePosture = "ACTIVE"
	LifecycleSuperseded LifecyclePosture = "SUPERSEDED"
	LifecycleRetired    LifecyclePosture = "RETIRED"
	LifecycleArchived   LifecyclePosture = "ARCHIVED"
	LifecycleExpired    LifecyclePosture = "EXPIRED"
)

// Resolution is the deterministic outcome of trigger resolution: exactly one
// effective preservation posture (IPD-D2 §5.4), with the suppressed and
// overridden triggers disclosed as recorded history rather than silently
// dropped.
type Resolution struct {
	Winner     TriggerType
	Level      PolicyLevel
	Access     AccessPosture
	Lifecycle  LifecyclePosture
	Status     PreservationStatus // non-empty only when a T1 act changes it
	Suppressed []TriggerType      // recorded but not governing (T5/T6 under hold)
	Overridden []TriggerType      // recorded but not governing (everything under T1)
}

// ResolveTriggers resolves a trigger set for one artefact of the given class
// currently at the given policy level. Deterministic, pure, fail-closed.
func ResolveTriggers(class Class, current PolicyLevel, set TriggerSet) (Resolution, error) {
	if len(set) == 0 {
		return Resolution{}, store.ET1(opIceberg, RuleTrigger, "set",
			"empty trigger set: every preservation transition requires an explicit instruction (no silent action, IPD-D2 §5.4)")
	}

	// IRT-29/IRT-30/IRT-27/IRT-28 — fail-closed validation before any
	// composition. Validation order is itself deterministic.
	byType := map[TriggerType][]Trigger{}
	var order []TriggerType
	for _, tr := range set {
		if tr.Type.precedence() == 0 {
			return Resolution{}, store.ET1(opIceberg, RuleTrigger, "type",
				"trigger type "+string(tr.Type)+" is not a member of the authoritative trigger set T1..T6 (IPD-D2 §2); no fallback classification (IRT-29)")
		}
		if tr.Instruction.Precedence != tr.Type.precedence() {
			return Resolution{}, store.ET1(opIceberg, RuleTrigger, "precedence",
				"instruction "+tr.Instruction.ID+" carries precedence metadata "+itoa(tr.Instruction.Precedence)+
					" inconsistent with the accepted precedence of "+string(tr.Type)+" ("+itoa(tr.Type.precedence())+
					"); missing or inconsistent precedence metadata fails closed (IRT-30)")
		}
		if len(tr.Instruction.Directions) == 0 {
			return Resolution{}, store.ET1(opIceberg, RuleTrigger, "directions",
				"instruction "+tr.Instruction.ID+" carries no preservation direction; an instruction without direction fails closed (IRT-30)")
		}
		if err := checkDirections(tr); err != nil {
			return Resolution{}, err
		}
		if err := checkContradictions(tr); err != nil {
			return Resolution{}, err
		}
		if _, seen := byType[tr.Type]; !seen {
			order = append(order, tr.Type)
		}
		byType[tr.Type] = append(byType[tr.Type], tr)
	}
	if err := checkDependsOnCycles(set); err != nil {
		return Resolution{}, err
	}
	// Duplicate same-type triggers: identical directions deduplicate (IRT-26
	// — a single preservation outcome, no duplicate archival action);
	// conflicting directions fail closed.
	for _, typ := range order {
		trs := byType[typ]
		if len(trs) < 2 {
			continue
		}
		first := trs[0].Instruction.Directions
		for _, tr := range trs[1:] {
			if !sameDirections(first, tr.Instruction.Directions) {
				return Resolution{}, store.ET1(opIceberg, RuleTrigger, "conflict",
					"duplicate "+string(typ)+" instructions carry conflicting directions; conflicting same-type instructions fail closed (IPD-D2 §5.4)")
			}
		}
	}

	sort.Slice(order, func(i, j int) bool {
		return order[i].precedence() < order[j].precedence()
	})
	winner := order[0]

	res := Resolution{
		Winner:    winner,
		Level:     current,
		Access:    AccessOpen,
		Lifecycle: LifecycleActive,
	}

	// Access posture: T1/T2 govern access independently of the structural
	// lifecycle triggers (IPD-D2 §5.3).
	t2 := byType[T2GovernanceHold]
	if len(t2) > 0 && hasDirection(t2[0].Instruction.Directions, DirHold) {
		res.Access = AccessHeld
	}
	if winner == T1ManualPreservation {
		t1 := byType[T1ManualPreservation][0].Instruction.Directions
		if hasDirection(t1, DirHold) {
			res.Access = AccessHeld
		}
	}

	// Structural lifecycle triggers compose rather than conflict (IPD-D2
	// §4): a held retired chain is lifecycle-archived AND access-restricted.
	if _, ok := byType[T3Retirement]; ok {
		res.Lifecycle = LifecycleRetired
	} else if _, ok := byType[T4Supersession]; ok {
		res.Lifecycle = LifecycleSuperseded
	}

	// Suppression: under a governance hold, closure and policy retention do
	// not act (IPD-D2 §4 — T5 cannot act on a held artefact; a hold suspends
	// T6). The suppressed triggers remain recorded, never silently dropped.
	if res.Access == AccessHeld && winner != T1ManualPreservation {
		for _, suppressed := range []TriggerType{T5Closure, T6PolicyRetention} {
			if _, ok := byType[suppressed]; ok {
				res.Suppressed = append(res.Suppressed, suppressed)
			}
		}
	}
	// Override: T1 overrides everything (IPD-D2 §4). All other active
	// triggers are recorded as overridden history.
	if winner == T1ManualPreservation {
		for _, typ := range order[1:] {
			res.Overridden = append(res.Overridden, typ)
		}
	}

	// Structural archival floor: retirement or supersession archives the
	// artefact (PL-2) regardless of which instruction governs — "retirement
	// deletes nothing. Retirement closes."
	if res.Lifecycle == LifecycleRetired || res.Lifecycle == LifecycleSuperseded {
		res.Level = PolicyLevelArchived
		return res, nil
	}

	// Level from the winning instruction.
	switch winner {
	case T1ManualPreservation:
		dirs := byType[T1ManualPreservation][0].Instruction.Directions
		lvl, status, err := t1Level(class, current, dirs)
		if err != nil {
			return Resolution{}, err
		}
		res.Level = lvl
		res.Status = status
	case T2GovernanceHold:
		// Hold and release govern access, not level: no downgrade occurs
		// under a governance hold (IRT-22).
	case T5Closure:
		res.Level = PolicyLevelArchived
	case T6PolicyRetention:
		lvl, err := t6Level(class)
		if err != nil {
			return Resolution{}, err
		}
		res.Level = lvl
		res.Lifecycle = LifecycleExpired
	}
	return res, nil
}

// t1Level maps T1 directions to a policy level with the taxonomy floor:
// only Class F may be directed out of preservation (IPD-D3 §3; IPD-D1 §4).
// Access-only directives (hold/release) leave the level unchanged — a hold
// never moves the policy level, it restricts access (IPD-D2 §5.3).
func t1Level(class Class, current PolicyLevel, dirs []Direction) (PolicyLevel, PreservationStatus, error) {
	switch {
	case hasDirection(dirs, DirPreserveForever):
		return PolicyLevelArchived, StatusPreserveForever, nil
	case hasDirection(dirs, DirNotPreserved), hasDirection(dirs, DirExpire):
		if !canReachNotPreserved(class) {
			return "", "", store.ET1(opIceberg, RuleTaxonomy, "class",
				"preservation de-escalation to PL-0 is lawful only for Class F derived artefacts whose Class E inputs remain preserved (IPD-D3 §3); Class "+string(class)+" can never reach PL-0")
		}
		return PolicyLevelNotPreserved, "", nil
	case hasDirection(dirs, DirArchive), hasDirection(dirs, DirRetire), hasDirection(dirs, DirSupersede):
		return PolicyLevelArchived, "", nil
	case hasDirection(dirs, DirRestore):
		if current.rank() > PolicyLevelActive.rank() {
			return PolicyLevelActive, "", nil
		}
		return current, "", nil
	default: // hold, release: access-only directives
		return current, "", nil
	}
}

// t6Level applies the T6 permanent floor: policy retention never acts on
// Class A/B/C (IPD-D2 §4) and has no lawful Class D action; Class E
// post-obligation lands at archival-reference (PL-2), never below.
func t6Level(class Class) (PolicyLevel, error) {
	switch class {
	case ClassDerived:
		return PolicyLevelNotPreserved, nil
	case ClassEvidence:
		return PolicyLevelArchived, nil
	default:
		return "", store.ET1(opIceberg, RulePolicy, "class",
			"policy retention (T6) never acts on Class "+string(class)+": the taxonomy floor of IPD-D2 §4 is permanent for A/B/C, and Class D is conditioned on lifecycle, not on window expiry")
	}
}

// checkDirections enforces the per-type lawful direction vocabulary.
func checkDirections(tr Trigger) error {
	lawful := lawfulDirections(tr.Type)
	for _, d := range tr.Instruction.Directions {
		found := false
		for _, l := range lawful {
			if d == l {
				found = true
				break
			}
		}
		if !found {
			return store.ET1(opIceberg, RuleTrigger, "directions",
				"instruction "+tr.Instruction.ID+" carries direction "+string(d)+" which "+string(tr.Type)+" may not lawfully carry; direction vocabulary fails closed (IPD-D2 §2)")
		}
	}
	return nil
}

// checkContradictions refuses an ill-formed single instruction: a T1 act
// requesting preserve-forever and not-preserved simultaneously (IRT-28), or
// any instruction requesting hold and release simultaneously.
func checkContradictions(tr Trigger) error {
	dirs := tr.Instruction.Directions
	if hasDirection(dirs, DirPreserveForever) && hasDirection(dirs, DirNotPreserved) {
		return store.ET1(opIceberg, RuleTrigger, "directions",
			"instruction "+tr.Instruction.ID+" requests preserve-forever and not-preserved simultaneously; a contradictory instruction fails closed with no archival transition (IRT-28, IPD-D2 §5.4)")
	}
	if hasDirection(dirs, DirHold) && hasDirection(dirs, DirRelease) {
		return store.ET1(opIceberg, RuleTrigger, "directions",
			"instruction "+tr.Instruction.ID+" requests hold and release simultaneously; a contradictory instruction fails closed (IPD-D2 §5.4)")
	}
	return nil
}

// checkDependsOnCycles refuses circular or self-referencing custody
// dependencies (IRT-27).
func checkDependsOnCycles(set TriggerSet) error {
	ids := map[string]bool{}
	for _, tr := range set {
		if tr.Instruction.ID == "" {
			return store.ET1(opIceberg, RuleTrigger, "instruction",
				"preservation instruction carries no identity; identity-less instructions fail closed")
		}
		ids[tr.Instruction.ID] = true
	}
	// Self-reference is a cycle of length one.
	for _, tr := range set {
		for _, dep := range tr.Instruction.DependsOn {
			if dep == tr.Instruction.ID {
				return store.ET1(opIceberg, RuleTrigger, "depends-on",
					"preservation instruction "+tr.Instruction.ID+" depends on itself; circular preservation instruction refused, no archival action (IRT-27)")
			}
		}
	}
	// General cycle detection over the dependency graph.
	const (
		white = 0
		grey  = 1
		black = 2
	)
	adj := map[string][]string{}
	for _, tr := range set {
		adj[tr.Instruction.ID] = append(adj[tr.Instruction.ID], tr.Instruction.DependsOn...)
	}
	color := map[string]int{}
	var visit func(string) error
	visit = func(id string) error {
		color[id] = grey
		for _, dep := range adj[id] {
			if !ids[dep] {
				continue // dependency on an instruction outside this set is inert
			}
			switch color[dep] {
			case grey:
				return store.ET1(opIceberg, RuleTrigger, "depends-on",
					"preservation instructions form a circular custody dependency at "+id+" → "+dep+
						"; circular instruction refused, no archival action (IRT-27)")
			case white:
				if err := visit(dep); err != nil {
					return err
				}
			}
		}
		color[id] = black
		return nil
	}
	for _, tr := range set {
		if color[tr.Instruction.ID] == white {
			if err := visit(tr.Instruction.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

func hasDirection(dirs []Direction, d Direction) bool {
	for _, x := range dirs {
		if x == d {
			return true
		}
	}
	return false
}

func sameDirections(a, b []Direction) bool {
	if len(a) != len(b) {
		return false
	}
	set := map[Direction]int{}
	for _, d := range a {
		set[d]++
	}
	for _, d := range b {
		set[d]--
		if set[d] < 0 {
			return false
		}
	}
	return true
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
