# WS-B-4-D8 — IA-06 Stimulus Conformance Matrix

**Programme:** ECOS-F:15 Understanding Realisation
**Workstream:** WS-B-4 Understanding Event Materialisation
**Deliverable:** WS-B-4-D8 (AUTHORITY-ECOS-F-15-WS-B-4-COMMISSION-ADDENDUM-06 §2)
**Source contract:** `IA-06-stimulus-surface-contract.md`
**Date:** 2026-12-04

Statuses: `IMPLEMENTED` / `PARTIAL` / `UNIMPLEMENTED` / `INTENTIONALLY DEFERRED` / `CONFLICT`.
Every implemented capability maps to at least one IA-06 clause (AC-STIM-1);
no unsupported capability is silently implemented (AC-STIM-2).

## 1. IA-06 Findings Mapping (IA-06.1 – IA-06.14)

| IA-06 Clause | Capability | Implementation Evidence | Status |
|---|---|---|---|
| IA-06.1 | Stimulus Event Immutability | `stimulus.SignalEnvelope.Clone()`; dispatcher delivers per-handler clones; emitter envelope provably unchanged | IMPLEMENTED — RAT-B4-3-17 |
| IA-06.2 | Multi-Subject Support | `SignalSubject[]`, one-or-more subjects, mixed artefact classes | IMPLEMENTED — RAT-B4-3-21 |
| IA-06.3 | Magnitude | `Magnitude string`, optional, carried uninterpreted (IA-06 §4.4); never alters immutability | IMPLEMENTED — RAT-B4-3-2 fixture |
| IA-06.4 | Categories | `CategoryUsage/Interpretation/Lifecycle/Review/Runtime` (ADDENDUM-05 §8 alignment); grouping only, no event-semantics effect, no registry class | IMPLEMENTED |
| IA-06.5 | Understanding Runtime Integration | `understandingevent.SignalEnvelopes` — first-class emitter projecting persisted Event carriage; Runtime signal types (UnderstandingStarted/Completed/Failed, ReplayRequested/ReplayCompleted) | IMPLEMENTED (emission capability); interpretation-family emissions deferred to WS-D/WS-E — see §2 AC7 |
| IA-06.6 | Advisory Delivery | Unrouted and failed deliveries are explicit outcomes; nothing depends on guaranteed delivery | IMPLEMENTED — RAT-B4-3-19, RAT-B4-3-18 |
| IA-06.7 | Evolution Separation | No aggregation, correlation or pattern-analysis API exists in `internal/stimulus`; Evolution category deliberately absent (IA-07-owned) | IMPLEMENTED (by absence) |
| IA-06.8 | Knowledge Independence | Duplicate + delayed + cancelled delivery leave persisted carriage, confidence and storage untouched | IMPLEMENTED — RAT-B4-3-18, RAT-B4-3-12 |
| IA-06.9 | Observation Boundary | Dispatcher exposes no mutation path; handler cannot change confidence/trust/maturity/decay/relationship strength | IMPLEMENTED — RAT-B4-3-20 |
| IA-06.10 | Interpretation Boundary | Interpretation is Understanding's role; signal handlers observe/consume/react only (ADDENDUM-05 §6) | IMPLEMENTED — RAT-B4-3-20 (by construction: no interpretation surface) |
| IA-06.11 | Durability Independence | Dispatcher is stateless; zero-persistence operation correct (in-memory suite passes with no store at all) | IMPLEMENTED |
| IA-06.12 | Consumer Autonomy | Handlers own persistence, retry policy (`RetryHandler`), aggregation or ignoring; replaceable without runtime modification | IMPLEMENTED — RAT-B4-3-16, HM-2 |
| IA-06.13 | Transient Observation | Surface makes no durability guarantee; envelopes are transient unless an emitter's own contract persists them | IMPLEMENTED |
| IA-06.14 | Persistence Owned Elsewhere | Signal carriage persistence is the **Understanding Event contract's** (FA-UNDERSTANDING-EVENT `SignalCarriage`), not the Stimulus Surface's | IMPLEMENTED — see D9 claim C-2 |

## 2. IA-06 Acceptance Criteria Mapping (IA-06-AC1 – IA-06-AC23)

| AC | Title | Implementation Evidence | Status |
|---|---|---|---|
| AC1 | Stimulus Surface Availability | `internal/stimulus` package accepts and exposes envelopes from any Lattice subsystem | IMPLEMENTED |
| AC2 | Immutable Event Contract | Additional information = new/derived envelopes; in-place mutation impossible through the dispatcher | IMPLEMENTED — RAT-B4-3-17 |
| AC3 | Canonical Event Structure | Envelope exposes SignalID (Event Id), SignalType (Event Type), SignalCategory (Event Category), Source, Subjects[], Timestamp + optional Magnitude/Context/Metadata/Provenance | IMPLEMENTED — RAT-B4-3-2 |
| AC4 | Multiple Subject Support | Single artefact, multiple Assertions, multiple Relationships, mixed references in one event | IMPLEMENTED — RAT-B4-3-21 |
| AC5 | Event Family Hierarchy | Families are label-based (type + category constants), not a Go type hierarchy; composition from the envelope base is structural | PARTIAL — see rationale below |
| AC6 | Source Decoupling | Emitters need no knowledge of storage, aggregation, evolution policies or consumers; `SignalEnvelopes` only produces envelopes | IMPLEMENTED |
| AC7 | Understanding Runtime Integration | Runtime emits via Event carriage projection; Runtime-family types demonstrated | PARTIAL — emission capability demonstrated; `AssertionSelected`/`InterpretationSupport`/`RelationshipUsed`/`CoOccurrenceObserved` equivalents are WS-D/WS-E deliverables (interpretive emissions do not exist before interpretation executes) |
| AC8 | Advisory Delivery Model | Missed/delayed/replayed/duplicated events tolerated; unrouted explicit | IMPLEMENTED — RAT-B4-3-18, RAT-B4-3-19 |
| AC9 | Knowledge Independence | Loss of stimulus never corrupts Knowledge/Assertions/Relationships/Engrams | IMPLEMENTED — RAT-B4-3-18 |
| AC10 | Evolution Separation | Aggregation/correlation/pattern analysis occur outside the surface (nowhere in `internal/stimulus`) | IMPLEMENTED (by absence) |
| AC11 | Consumer Autonomy | Consumers persist, aggregate or ignore freely; handlers are isolated extensions | IMPLEMENTED — RAT-B4-3-4/5/16/19 |
| AC12 | Durability Independence | Surface operates with zero persistence; durable consumers bring their own mechanisms | IMPLEMENTED |
| AC13 | Magnitude Support | May be provided, may be omitted, never alters immutability | IMPLEMENTED — RAT-B4-3-2/17 |
| AC14 | Observation Boundary | No direct change to confidence/trust/maturity/decay/relationship strength through any signal pathway | IMPLEMENTED — RAT-B4-3-20 |
| AC15 | IA-07 Separation | Surface emits observations only; no Knowledge Evolution behaviour implemented | IMPLEMENTED (by absence) |
| AC16 | Subject Correlation | Multi-artefact events supported; correlation-type emissions (`CoOccurrenceObserved`, `RelationshipUsed`) require WS-D/WS-E interpretation | PARTIAL — same rationale as AC7 |
| AC17 | Extensibility | New families = new type labels + handler registrations; no base contract modification | IMPLEMENTED |
| AC18 | Stimulus Surface Scope | No dependency on Chorais Runtime Events, Scena Execution Events or cross-system convergence | IMPLEMENTED |
| AC19 | Observation Traceability | SignalID, Source, Subjects[], Timestamp, SignalType + attribution carried on every Understanding emission | IMPLEMENTED — RAT-B4-3-2 |
| AC20 | Observation-Only Principle | Stimulus = Observation; no event conveys meaning, policy or mutation intent | IMPLEMENTED — RAT-B4-3-20 |
| AC21 | No Evolution State | Surface creates/persists/manages no Evolution State | IMPLEMENTED (by absence) |
| AC22 | No Evolution Evidence | Surface creates/persists/manages no Evolution Evidence | IMPLEMENTED (by absence) |
| AC23 | No Evolution Candidates | Surface creates/persists/manages no Evolution Candidates | IMPLEMENTED (by absence) |

## 3. Status Rationale for PARTIAL Items

**AC5 (Event Family Hierarchy).** IA-06 asks for "inheritance or equivalent
composition from the base StimulusEvent contract". The WS-B-4 realisation is
composition-based: one envelope struct with label-qualified families
(type + category). This satisfies the *equivalent composition* reading and
was chosen deliberately over a Go type hierarchy to keep families
independently extensible by label (AC17) without base-contract modification.
Disclosed for Authority review; no conflict with IA-06 semantics.

**AC7 / AC16 (Understanding Runtime Integration / Subject Correlation).**
The emission *capability* is implemented and demonstrated (Runtime-family
types, multi-subject carriage). The IA-06-named observation types
(`AssertionSelected`, `InterpretationSupport`, `RelationshipUsed`,
`CoOccurrenceObserved`) describe *interpretive* observations, which cannot
exist until interpretation executes (WS-D) and behaviour realises (WS-E).
INTENTIONALLY DEFERRED to WS-D/WS-E; the surface already carries them as
labels when those workstreams emit.

## 4. Deviations and Rationale Summary (AC-STIM-6)

| Deviation | Rationale |
|---|---|
| Envelope carries extra fields beyond IA-06 §4 minimums (SignalID identity, attribution, PerspectiveID/EngramID provenance) | Required by DG-08 DP-ID-E (no anonymous emission) and DG-10 stage ownership; additive, does not alter IA-06 semantics — see D9 claim C-5 |
| Replay of stimulus is implemented | Not provided by IA-06; an F:15 extension required by DG-10 RO-1..5 replay doctrine — see D9 claim C-1 and D10 entry R-2 |
| Signal carriage is persisted by the Understanding Event contract | IA-06 §9.5 states the Surface gives no durability guarantee; persistence lives in the emitter's own contract, preserving IA-06.11/12/14 — see D9 claim C-2 |
