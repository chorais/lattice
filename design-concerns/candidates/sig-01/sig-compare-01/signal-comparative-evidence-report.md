# SIG-COMPARE-01 - Comparative Signal Evidence Review

Status: Completed comparative evidence review; all findings Draft.
Commission: user, 2026-11-30T15:30:19.045+00:00.
Parent: SIG. Related questions: SIG-01, SIG-03, SIG-05.

## Result and evidential boundary

Chorais provides useful **scoped comparisons**, particularly a recorded
Signal-to-Event implementation, separation of emission from route matching,
and an emit-only cognition design accepting empty listener sets. It also
uses Signal for typed input envelopes, evaluator outputs, a replay-derived
score and readiness metadata. These uses must not be collapsed into one
meaning merely because they share a word.

**Inheritance assessment: I-4 - Indeterminate.** No reviewed passage maps a
Chorais Signal type or contract to Lattice Signal semantics as an inheritance
or adaptation act. Different roles do not by themselves prove unrelated
concepts either. SIG-GQ1 and models S1/S2/S3 remain unresolved.

This report neither defines Signal nor imports a definition. All
classifications below are analytical descriptions of specific passages, not
new domain concepts, an ontology, authority acts or runtime requirements.
Evidence can strengthen an analogy without validating a generic hypothesis.

## Records, method and limits

- [Exact evidence passages and source status](./signal-comparison-evidence.json):
  SC-01 through SC-45, with line spans and hashes of reviewed file bytes.
- [Occurrence inventory](./signal-usage-inventory.json): every location
  retrieved by the recorded search, exact requested-term locations, and all
  21 standard-library persona/cluster signal declarations.
- [Commission, controls and preserved baseline](./comparison-manifest.json).
- [Original interview hypotheses](../interview-sessions/sig-response-001.md)
  remain verbatim and separate from comparative research.

The search covered local Chorais worktree text, including hidden programme
history, ADRs, specifications, design, code, assets, tests and archives.
It used case-insensitive `signal` substring matching to retain compound
identifiers, plus `listens_to`, `emits`, `EventRouter`, `EventBus` and
`publish_subscribe` equivalents. Exact requested phrases were counted
separately. The complete command and exclusions are in the inventory.
Gitignore was honoured; Git object history, external services, dependencies,
binaries, JSONL audit/conversation streams and generated web bundles were
not treated as the design corpus. Local Markdown programme history was
included. Lattice code and contract projections were checked to avoid
comparing Chorais only against the opening interview's narrower selection.
This is the commissioned comparison, not a discovery-register refresh or
programme-replanning run.

The broad search retrieved 16,000 matching lines in 4,545 files; 8,525 lines
in 4,276 files contain the literal `signal` substring. Most file matches are
fixtures/results, not independent concepts or corroborating authorities.
The inventory is exhaustive **for retrieved locations**, not a claim that
every incidental sentence or fixture has received semantic adjudication.
Unselected files explicitly retain Unadjudicated provenance. The substantive
inventory below groups reviewed usages and records limits rather than
assigning unsupported meanings to every lexical hit. Unavailable or ignored
material cannot support an absence claim about all possible corpora.

Source-domain provenance, not repository location, determines comparison:

- SC-30/31/32/42 are **Lattice-domain records stored in Chorais**.
  They are not independent Chorais corroboration.
- SC-33/34/37/38 are generated Lattice contract projections, subordinate to
  owning records; repetition is not independent authority.
- Blueprint/requirements, implementation, synthetic tests and historical
  audit descriptions are distinguished. Code inspection is not execution
  evidence; no live usage, measured benefit or production delivery is claimed.
- Confirmed means a recorded passage supports its **scoped** statement.
  Candidate means an interpretive comparison worth retaining. Unresolved
  means evidence does not settle it. Unsupported means the stated
  extrapolation has no adequate support here, not that it is proven false.
  Confidence is High for extracted wording/code structure; no generic
  semantic confidence score is assigned.

## Deliverable A - Signal Usage Inventory

The U/L identifiers are report groupings, not newly proposed concepts.
Each row gives context, purpose and participating entities. Source status
and exact passages are retained in the evidence register.

| ID / usage | Context, purpose and participants | Supporting passage and source | Status / limits |
|---|---|---|---|
| U-01 - Execution lifecycle/custom emission | Declared node/assembly signals; backend result supplies custom signal specifications; SignalManager records events for routing | SC-01: "Each emitted signal is integrated with the event system by recording an" `Event`; [SignalManager](../../../../../chorais/chorais/execution/signal_manager.py#L1), [historical Task 6.10](../../../../../chorais/.fugue/history/BRANCH-0_core-runtime/X0-initial-tasks/X.1-x2-ebnf-ir/2026-03-27-task-6-execution-engine.md#L802) (SC-29) | Confirmed implementation and historical statement. Built-ins: on_start/on_complete/on_error. Not a generic domain definition. |
| U-02 - Execution signal state | ExecutionContext stores signal values; ExecutionResult carries final signal state, alongside a distinct event list | SC-04: "signals: Signal state (signal_name -> signal_value)." [Execution types](../../../../../chorais/chorais/execution/types.py#L72) | Confirmed implementation. Stored value/state is not identical to one occurrence in event history. |
| U-03 - Authored signal declaration / SignalIR | Node/assembly IR carries named signal declarations and descriptions | SC-05: `class SignalIR:` with `name: str` and `description: str`; [IR model](../../../../../chorais/chord/ir/types.py#L303) | Confirmed declaration shape, not an emitted event or a subscription guarantee. |
| U-04 - Persona/cluster cognition signals | Assets declare emissions; blueprint routes cognition lifecycle signals to observability sinks; optional listeners | SC-07: "Route cognition lifecycle signals and publish to observability sinks." [Blueprint](../../../../../chorais/docs/design/chorais/persona-cognition-engine.md#L294); SC-08: "Accept empty listens_to sets without failure." [Requirements](../../../../../chorais/docs/personas/cognition-requirements-specification.md#L76) | Confirmed design/requirements. All 21 inspected asset listener lists are empty; no actual consumption follows from that fact. |
| U-05 - Cognition Signal wrapper / dispatcher / bus | Signal object carries signal_type and payload; dispatcher validates and retains last value; separate SignalBus bodies are unimplemented | SC-10: "A signal emitted during cognition execution." [Signal/dispatcher](../../../../../chorais/cognition/signals/__init__.py#L14); [SignalBus](../../../../../chorais/cognition/engine/__init__.py#L411) (SC-11) | Confirmed implementation distinction. Dispatcher docstring says no logic, but method body validates/stores: retain discrepancy, do not report either a functioning fan-out bus or a purely empty method. |
| U-06 - IngressSignal | Raw input to backend candidate-route evaluation; pipeline separately applies policy and selects a route | SC-14: "Raw input sent to ingress routing for route evaluation." [Model](../../../../../chorais/chorais/ingress/models.py#L77); [backend boundary](../../../../../chorais/chorais/ingress/backend/interface.py#L1) (SC-15); [pipeline](../../../../../chorais/chorais/execution/ingress/routing_runtime.py#L68) (SC-16) | Confirmed typed contract and direct call. No occurrence/change precondition is recorded in this model. |
| U-07 - ProviderSignal | Raw input carried by ProviderRequest to provider execution; includes text, metadata, source and timestamp | SC-17: "Raw input signal sent to a provider backend." [Models](../../../../../chorais/chorais/providers/models.py#L85); [request construction](../../../../../chorais/chorais/execution/provider/execution_runtime.py#L62) (SC-45) | Confirmed input-envelope usage, not proof of notification delivery or asynchronous broadcast. |
| U-08 - SafetySignal | Raw input for safety backend evaluation, including provider output | SC-18: "Raw input sent to a safety backend for evaluation." [Model](../../../../../chorais/chorais/safety/models.py#L113); [backend call](../../../../../chorais/chorais/execution/safety/pipeline_runtime.py#L166) (SC-43) | Confirmed model and direct evaluation call, not synonymous with a safety violation. |
| U-09 - OrchestratorSignal | Raw input to scena orchestration; entry point accepts typed signal plus graph/context | SC-19: "Raw orchestrator input signal." [Model](../../../../../chorais/chorais/orchestrator/models.py#L128); [runtime entry](../../../../../chorais/chorais/execution/orchestrator/runtime.py#L144) (SC-44) | Confirmed model/entry contract, not evidence that all Signals are orchestration requests. |
| U-10 - EvaluatorSignal | Normalized evaluator output consumed by precedence arbitration | SC-20: "Normalized evaluator output signal consumed by arbitration." [Implementation](../../../../../chorais/chorais/execution/precedence_engine.py#L35); [accepted ADR](../../../../../chorais/docs/adr/ADR-0154-resolution-overlay-reconciliation.md#L522) (SC-21) says arbitration handles signals, not identities | Confirmed implementation/accepted scoped architectural distinction. Not a general ownership or ontology statement. |
| U-11 - Canon Confidence | Replay-evidence-derived governance score | SC-22: "Define Canon Confidence as a first-class governance signal derived from replay evidence." [Durable specification](../../../../../chorais/docs/spec/runtime/canon-confidence.md#L9) | Confirmed specification wording; source labels itself Implemented, not re-certified here. Not identity with Lattice Confidence. |
| U-12 - Provider health signal | Readiness metadata for governed provider selection; healthy/degraded/unavailable states | SC-23: "Provider Health Metadata defines a normalized health signal contract for governed provider selection in Provider Registry v2." [Design](../../../../../chorais/docs/design/capabilities/providers/provider-health-metadata.md#L1) | Confirmed Design Only contract; explicitly no runtime health-probing behaviour definition. |
| U-13 - Protection policy signal | protection_contract, rather than namespace, communicates declared protection policy | SC-24: "protection_contract becomes the authoritative protection policy signal." [Protected-core design](../../../../../chorais/docs/design/capabilities/core/protected-core-model.md#L30) | Confirmed scoped design wording. Source's word authoritative is not a new authority act by this review. |
| U-14 - Diagnostic / availability signalling | HTTP structured non-implementation response; mismatch/drift and policy-audit notification wording | SC-25: "Explicit unimplemented signal" and HTTP 501 [endpoint](../../../../../chorais/sutarti/web/api.py#L624); SC-26: "auditable replay mismatch signaling" [Proposed ADR](../../../../../chorais/docs/adr/0013-provenance-governance-semantics.md#L24); SC-27: "explicit mismatch and drift signaling" [debugger ADR](../../../../../chorais/docs/adr/0080-debugger-cli-integration.md#L42) | Confirmed code/document terminology. These passages do not declare a shared Signal object or bus protocol. |
| U-15 - Operating-system signal terminology | Historical process-cleanup manifest uses SIGTERM, then SIGKILL fallback | SC-28: "Signal: SIGTERM"; [manifest](../../../../../chorais/.fugue/history/CIET-2.10/ciet-2.10.clean-manifest.md#L476) | Confirmed historical terminology collision. Not evidence of Lattice semantic inheritance or a present process observation. |
| U-16 - Incidental indicator / assurance language | Corpus also uses signals/signalling for readiness, compatibility, errors and repository/audit evidence | [Occurrence inventory](./signal-usage-inventory.json), including proposed/accepted ADR and historical references | Lexical occurrences are confirmed by the index; unselected meanings/provenance remain Unresolved. No generic concept inferred from ordinary wording. |
| L-01 - Understanding Signals | Lattice Understanding outputs describe utilisation/observations; external concerns interpret | SC-30: "Signals describe observations about understanding execution." [IA-05](../../../../../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/implementation-architecture/IA-05-understanding-and-evaluation-contract.md#L602); [controlling event/output annotation](../../../../../chorais/docs/adr/ADR-0123-understanding-model.md#L1610) (SC-31); [generated carriage](../../../../docs/contracts/generated/ECOS-UNDERSTANDING.md#L30) (SC-33); [production model](../../../../internal/understanding/provider.go#L52) (SC-40) | Confirmed scoped sources. Lattice provenance despite some files living in Chorais. |
| L-02 - Lifecycle observation inputs | Usage/confidence/relationship/governance observations drive review candidacy, not direct status/authority changes | [ADR-0136](../../../../../chorais/docs/adr/ADR-0136-knowledge-lifecycle-and-storage-tiering.md#L366) (SC-32); SC-34: "Signals are read-only observations" [generated contract](../../../../docs/contracts/generated/FC-LIFECYCLE-STATE-RECORDS.md#L33) | Ratified scoped source; generated projection subordinate. Not a universal event-trigger contract. |
| L-03 - Enumeration signals | Assessment/evolution outcomes carry per-class enumerated/matched record counts | SC-35: "Tallies are counts, never content." [Assessment](../../../../internal/assessment/outcome.go#L112); SC-36: "Counts, never content." [Evolution](../../../../internal/evolution/outcome.go#L71) | Confirmed Lattice implementation terminology, not imported Chorais semantics. |
| L-04 - Stability/conflict-signal evidence classes | Evidence Type names maturity stability-signal or dissonance conflict-signal class | [Maturity projection](../../../../docs/contracts/generated/FF-MATURITY-EVIDENCE.md#L26) (SC-37); [dissonance projection](../../../../docs/contracts/generated/FF-DISSONANCE-EVIDENCE.md#L26) (SC-38) | Confirmed generated wording; both vocabularies explicitly open, not a new closed Signal taxonomy or a reopened TEN interview. |
| L-05 - Signal Amplification / signal processing | Weak pattern name in semantic-docs material; scheduling analysis mentions lifecycle signal processing | [Pattern-name list](../../../../design-concerns/semantic-docs-generation.md#L423) (SC-39); [Lattice feasibility analysis](../../../../../chorais/.fugue/work/adr-extraction/ECOS-F-07-second-implementation-feasibility-assessment-2026-11.md#L249) (SC-42) | Name/context evidence only. Neither supplies a generic Signal mechanism; SC-42 is not independent Chorais-domain evidence. |

### Requested nomenclature and attributable examples

- Signal/Signals: inventoried as literal words and compound identifiers.
  Both British and American signalling spellings are indexed.
- **Signal Amplification:** no exact phrase retrieved in the bounded
  Chorais search; present in Lattice semantic-documentation material only
  in this comparison. That does not prove a pattern never exists elsewhere.
- **Signal Processing:** one exact-phrase matching line, SC-42, is
  Lattice-domain scheduling analysis stored in Chorais.
- **Signal Routing:** eight matching lines in five files, chiefly a missing
  subsystem requirement and D-6 exclusions/derived test-analysis material.
  Phrase presence does not establish a deployed routing service.
- **Signal Consumption:** no exact phrase retrieved; consumption is
  nevertheless explicit in EvaluatorSignal's arbitration contract.
  Absence of the label is not absence of a supported relationship.
- All 21 asset declarations, their participants, source lines, emitted names
  and empty listens_to lists are in the inventory. Examples include
  analyst/inconsistency_detected, researcher/evidence_low and
  contradiction_detected, and arbiter/adjudication_started,
  candidate_evaluated and decision_finalised. These are authored examples,
  not observed human or organisational events.
- SC-06 is an **authored synthetic test**: a mocked backend emits ready,
  a route names n1 as source and n2 as target, and assertions expect a
  routing log. This review did not execute it or convert it into an observed
  production example.

## Deliverable B - Meaning Comparison Matrix

These are non-exclusive apparent roles, not definitions. A dash means not
established by the cited passage, not exclusion from every possible role.

| Usage | Apparent classifications supported by the passage | Comparison with Lattice | Evidence / confidence / finding |
|---|---|---|---|
| U-01 | Event-like; communication-oriented; lifecycle-oriented; implementation-oriented | L-01 has an Understanding Event and separately named Signals; no Event representation equivalence is stated | SC-01/03/31. High scoped evidence; Candidate analogy, generic equivalence Unresolved. |
| U-02 | State-like; implementation-oriented | L-02 carries observations; L-03 carries counts. Recording a value is evidenced without a shared transport contract | SC-04/34/35/36. High scoped evidence; identity Unresolved. |
| U-03 | Object-like declaration; implementation-oriented | L-01's produced mappings are output content, not shown to be Chord SignalIR declarations | SC-05/33/40. Confirmed structural distinction; inheritance Unresolved. |
| U-04 | Event-like; communication-oriented; lifecycle-oriented, at design level | L-01 similarly has emission and external evaluation, but not this subscriber/telemetry API | SC-07/08/30. Candidate process analogy, no contract transfer. |
| U-05 | Object-like; implementation-oriented | A Signal dataclass/last-value slot does not identify a Lattice artefact class | SC-10/11/33. Confirmed local shapes; generic domain-object status Unresolved. |
| U-06/07/08/09 | Object-like; communication-oriented; implementation-oriented input envelopes | L-01 is output of Understanding; these typed objects are inputs to routing/provider/safety/orchestration | SC-14/17/18/19/30/43/44/45. High scoped contrast; not proof that concepts are unrelated. |
| U-10 | Object-like; governance-oriented; implementation-oriented evaluator output | Compare L-02 read-only review inputs, but arbitration outcomes and lifecycle review candidacy are different recorded processes | SC-20/21/32. Candidate role analogy only. |
| U-11 | State/measurement-like; governance-oriented | Lattice Confidence and confidence-decline observations must not be equated to Chorais replay Canon Confidence | SC-22/32. Confirmed wording, shared semantics Unresolved. |
| U-12 | State-like; governance/routing-oriented; design-level | No mapping to Lattice lifecycle or Understanding Signal classes is supplied | SC-23. Confirmed design only; inheritance Unresolved. |
| U-13 | Policy-metadata/indicator-like; governance-oriented; design-level | Lattice negates direct Signal-to-authority effects in the cited scopes; a protection policy field is a different context | SC-24/30/32. No imported authority or universal incompatibility claim. |
| U-14 | Communication-oriented; diagnostic/availability-oriented; some implementation-oriented | Broad awareness analogy is possible, but HTTP 501 and Lattice observations do not share an evidenced generic type | SC-25/26/27/30. Candidate analogy, not a definition. |
| U-15/16 | Process-control notification / ordinary indicator language, according to local context | Terminology alone has no comparative semantic force | SC-28 and occurrence index. Lexical evidence only outside reviewed contexts. |
| L-01 | Observation/utilisation-oriented; descriptive output; implementation carriage | Source distinguishes producing Understanding Event, resulting content and possible later interpretation | SC-30/31/33/40. Confirmed scoped description. |
| L-02 | Observation/state-like; lifecycle/governance-oriented input | Not direct mutation, status, acceptance or authority change | SC-32/34. Confirmed scoped exclusions. |
| L-03/04/05 | Enumeration measurements / evidence-class vocabulary / pattern-name context | Additional Lattice terminology reinforces scope checking, not one selected semantic identity model | SC-35/36/37/38/39/42. Generic model remains Unresolved. |

In particular, object representation does not refute event-like semantics;
event-like emission does not imply asynchronous delivery; and calling a
score a signal does not identify it with every protected Confidence usage.

## Deliverable C - Relationship Comparison Matrix

Direction is recorded only where the passage or inspected call supports it.
Endpoints name the local entities, not newly created universal relations.

| ID | Endpoint A -> endpoint B | Recorded meaning / supporting passage | Lattice comparison and classification |
|---|---|---|---|
| R-01 | Declared node/assembly signal -> Event record | SC-01: recording an Event "whose `type` is the signal name"; implementation records state and event | Confirmed scoped implementation. SC-31 instead distinguishes an Understanding Event from produced Signals; no common Event identity. |
| R-02 | SignalManager -> ExecutionContext signal state / event history | SC-01/04: set_signal plus record_event; named payload and qualified key | Confirmed storage/emission. L-01 has descriptive carriage (SC-33/40), not this state/event store contract. |
| R-03 | EventRouter + matching route -> target node candidate | SC-02: routes match event type/source and return target nodes; SC-03 schedules returned nodes | Confirmed inspected chain. Source/target coupling is in route configuration; no Lattice runtime relationship imported. |
| R-04 | Backend result signals field -> custom emission | SC-01: optional signals result field, constrained to declarations | Confirmed local extraction. Not evidence that Lattice Evidence, Confidence, Tension or Consensus emit Signals. |
| R-05 | Cognition declarations -> SignalBus -> observability sinks | SC-07 design purpose, optional listeners, emit-only MVP; SC-08 accepts empty listeners | Confirmed **designed**, not established implemented fan-out. Comparable to Lattice emission/external interpretation only at role level. |
| R-06 | SignalDispatcher -> Signal object | SC-10 validates type/type-name/payload and stores _last_signal | Confirmed local handling; no broadcast/consumer triggering demonstrated. SC-11 bus methods remain stubs. |
| R-07 | Ingress routing pipeline -> backend, carrying IngressSignal | SC-15/16: backend.route(signal) yields candidate routes; backend must not mutate signal/apply final policy | Confirmed direct call and scoped separation. It is not optional anonymous pub/sub delivery. |
| R-08 | ProviderRequest -> ProviderSignal | SC-17/45: typed signal field, constructed from input text/metadata | Confirmed carriage. Do not equate this request input with Lattice Understanding output mappings. |
| R-09 | Safety runtime -> backend, carrying SafetySignal | SC-18/43: constructed raw input is passed to backend.evaluate(signal) | Confirmed direct evaluation. Not Signal = violation and not a Lattice safety relationship. |
| R-10 | Orchestration entry -> OrchestratorSignal | SC-19/44: entry accepts/validates typed raw input | Confirmed accepted-input relationship, not an evidenced producer or broadcast contract. |
| R-11 | EvaluatorSignal -> precedence arbitration | SC-20's explicit "consumed by arbitration"; SC-21 excludes identity resolution | Confirmed consumption. Compare review inputs (SC-32), without importing arbitral consequences. |
| R-12 | Replay evidence -> Canon Confidence score | SC-22 explicitly says derived from replay evidence and lists input/output contracts | Confirmed **specification** derivation, implementation status not re-certified. Does not support generic Lattice Evidence -> Signal emission. |
| R-13 | Provider health metadata -> governed selection constraints | SC-23 readiness states support policy-governed routing; probing is out of scope | Confirmed design connection, not observed runtime influence. |
| R-14 | Registry-local endpoint -> structured HTTP 501 response | SC-25 calls the non-implementation response a signal | Confirmed inspected response path, not a bus consumer or domain-object relationship. |
| R-15 | Understanding -> Understanding Signals | SC-30: "Understanding emits Signals." SC-31 output annotation | Confirmed Lattice-domain relationship, already in SIG baseline, not independent Chorais confirmation. |
| R-16 | External policy systems -> Understanding Signals | SC-30: "Signals may subsequently be evaluated by external policy systems." Interpretation belongs to Stimulus/policy/governance concerns | Confirmed **optional evaluation** and responsibility boundary. Subsequent does not establish asynchronous transport, optional delivery or appointed human authorities. |
| R-17 | Lifecycle signals -> review candidacy | SC-32: "signals drive review candidacy"; negates direct changes to status/visibility/trust/acceptance/authority | Confirmed scoped Lattice connection; not general trigger/execution semantics. |
| R-18 | Lattice Understanding production output -> descriptive Signal mappings | SC-33/40 record zero-or-more mappings and produced output | Confirmed carriage. Empty output cardinality is not proof of zero consumers. |
| R-19 | Lattice assessment/evolution execution -> enumeration tallies | SC-35/36 record enumerated/matched counts in outcome data | Confirmed implementation reporting. No propagation, subscriptions or consumer count is supplied. |

Not established: a common Signal superclass; universal required participants;
generic influence on all knowledge artefacts; generic Evidence/Confidence/
Tension/Consensus emission; mandatory consumers; Signal-to-Engram construction
causality; Lattice asynchronous delivery; or shared Chorais/Lattice identity.
These remain Unresolved/Unsupported extrapolations, not added relationships.

## Deliverable D - Hypothesis Assessment

### Event hypothesis

**Supporting evidence:** SC-01 explicitly records each emitted execution
signal as an Event; SC-03 connects emission to routing; SC-06 authors a
synthetic ready-signal routing case; SC-07 calls cognition signals emitted
lifecycle events; SC-29 records the historical implementation intent.
This is strong scoped evidence for the analogy in those contexts.

**Contradicting or limiting a universal reading:** SC-04 separately stores
signal state and events; SC-14/17/18/19 define raw input objects without an
occurrence/change requirement; SC-22 calls a computed score a signal;
SC-23 describes readiness states. These do not all enact the SC-01 Event
representation. They qualify extrapolation, not prove events cannot carry
such content. SC-31's Understanding Event is the producer of separate
outputs, not an explicit statement that each output Signal is an Event.

**Assessment:** Confirmed scoped execution representation; Candidate
analogy for Lattice Understanding outputs; universal Signal = Event is
Unsupported by this review. No binary semantic conclusion and no rejection
of S1/S2/S3 is justified.

### Matter-of-interest hypothesis

**Supporting evidence:** SC-07's observability sinks and optional listeners,
SC-30's external policy evaluation/interpretation, and SC-25's explicit
non-implementation response show information made available for another
concern. These contribute an implicit communication/relevance analogy.

**Qualifying evidence:** SC-14/17/18/19 are also direct requests/inputs;
SC-04 can retain local state; SC-35/36 report counts. None of these alone
demonstrates that communication or another participant's potential interest
is a necessary identity criterion. Actual recipients, perceived relevance
and human demand are not supplied by the declaration lists.

No reviewed source establishes SIG-R001's sentence as a cross-corpus
definition or universal criterion. The apparent fit is an interpretation,
not independent proof of semantic unity.

**Assessment:** Candidate comparative interpretation; necessary/sufficient
generic criterion Unresolved. The respondent's formulation is not adopted
as a definition.

### Decoupling hypothesis

| Evidence sought | Supporting passages | Contradicting/qualifying passages | Finding |
|---|---|---|---|
| Producer/consumer separation | SC-01 emission records state/Event without naming route targets; SC-02 performs route matching separately; SC-07 separates declared emitters, listeners and sinks; SC-30 assigns interpretation outside Understanding | SC-03's engine coordinates both sides; SC-06's route explicitly names source and target; SC-15/16 use a known backend interface | Confirmed scoped separation. Candidate architectural-decoupling interpretation, not absence of all coupling. |
| Optional consumption | SC-07 explicitly permits optional listeners/emit-only MVP; SC-08 requires accepting empty listens_to; all 21 asset listener lists are empty | SC-10 only stores a last value; SC-11 cannot implement subscription fan-out; SC-30's optional evaluation is not the same as optional transport/consumption | Empty-list tolerance is Confirmed design evidence. End-to-end zero-or-more delivery guarantee remains Unresolved. |
| Indirect awareness | SC-01/02 Event recording and route matching mediate source-to-target reaction; SC-07 proposes sink publication | SC-16/43 are direct backend calls; declaration lists do not establish that any participant actually became aware | Candidate in the event path; no universal awareness mechanism or observed outcome. |
| Asynchronous propagation | No reviewed passage establishes this as a Signal requirement or general delivered mechanism | SC-03 invokes routing in SyncExecutionEngine after emission; SC-02 uses an in-memory queue/cursor; SC-13 excludes cognition event delivery | Unresolved. A queue, publication wording or the word subsequently does not prove asynchronous transport. |
| Event-style distribution | SC-01/02/03 explicitly connect emitted signals, recorded events and route matching | SC-10/11 have no functioning cognition fan-out; SC-13 says D-6 exercised none of that substrate | Confirmed for the inspected execution chain, not generic cognition or Lattice distribution. |
| Reduction of coupling density as intended Signal property | Separation/optional listeners are compatible design evidence | No reviewed passage identifies a measured density reduction or mandates it as Lattice Signal semantics; typed direct-call and local-state usages are also present | Unresolved as intent/benefit; Candidate explanation only. No metric, implementation requirement or semantic property invented. |

**Supporting and contradicting evidence must retain scope.** The cognition
design explicitly defers active subscriptions/feedback control (SC-07);
SC-12 describes observability-first, "never a control-flow mechanism".
That secondary interpretation cannot erase the blueprint's future-control
wording or the separate runtime's current downstream-triggering path
(SC-03/06). Similarly, SC-13's no-delivery finding is about the bounded
cognition/D-6 scope, not a refutation of execution-layer EventRouter.
The architecture analysis independently records parallel substrates
(SC-41). This is an important qualification, not permission to repair or
unify their implementations here.

**Assessment:** Partial, scoped architectural support for separation and
optional listeners; generic decoupling semantics, intended coupling-density
reduction and Lattice delivery behaviour remain Unresolved. An implementation
consequence cannot silently become an intended semantic property.

## Deliverable E - Inheritance Assessment

| Alternative | Supporting evidence available | Missing/qualifying evidence | Assessment |
|---|---|---|---|
| I-1 - Semantic Inheritance | Shared terminology and some producer/output/external-processing role similarities | No reviewed source identifies the same semantic entity, shared owning contract, derivation mapping or inheritance decision across Chorais and Lattice | Unresolved; not demonstrated. |
| I-2 - Semantic Adaptation | Different implementation roles could be compatible with adaptation | No attributable source records an originating Signal construct and specific adaptation into the other domain | Unresolved; resemblance is not provenance. |
| I-3 - Terminology Reuse | Materially different local roles exist, including Event representation, input envelopes, scores and counts | Differences do not prove unrelated concepts; "family" and "unified" models are not eliminated | Plausible alternative, not established cross-domain lineage outcome. |
| I-4 - Indeterminate | Recorded similarities plus unresolved identity/lineage and source-domain overlap | Bounded corpus/lexical review cannot prove absence of all historical lineage | Selected **evidence disposition**, not a semantic conclusion. |

Searches included explicit Signal-type/Chorais/Chord references in ECOS-F
Markdown; none supplied a cross-domain Signal mapping. This is a bounded
negative finding, not proof that no unpublished or historical mapping exists.
SC-29 and SC-12 document **within-Chorais** implementation lineage, not
Chorais-to-Lattice inheritance. Shared repository storage, shared development
nomenclature, common authorship assumptions and matching HEAD dates are not
inheritance evidence.

No authority is transferred. A Chorais document calling its own contract
authoritative constrains that source's scope; it cannot appoint a Lattice
semantic authority. AUTH remains held.

## Deliverable F - SIG Impact Assessment

| Question | Revise | Strengthen | Leave unchanged |
|---|---|---|---|
| SIG-01 Meaning | Add source-qualified comparison classes and newly checked Lattice enumeration/evidence-class uses to the research context; replace "comparison proposed/not executed" current-state notes | Event analogy has explicit execution-layer precedent; evidence for multiple local roles is now traceable | Partially Answered; S1/S2/S3 and SIG-GQ1 Unresolved. No common definition, necessary criterion or selected semantic model. |
| SIG-03 Compatibility | Distinguish event occurrence, stored signal state, declaration, input envelope, evaluator output and score by source; do not make these universal mutually exclusive categories | Scoped examples show why term identity, object representation and neighbouring-concept identity differ | Partially Answered. No universal Signal/Observation/Evidence/Confidence boundary or protected-concept revision; TEN not reopened. |
| SIG-05 Relationships | Add the **comparative** relationship matrix separately from confirmed Lattice relationships; preserve domain/direction/design-versus-code labels | Emission-to-Event-to-routing, optional listener design and direct backend carriage are evidenced in their own scopes | Partially Answered. Generic taxonomy, cross-concept emission, Signal-to-Engram causality and universal transport model unestablished. |

G-15's **lack of comparative research** is addressed by this completed review;
its semantic-inheritance question remains Unresolved under I-4. G-16 now has
scoped supporting/qualifying passages, but Lattice intent versus implementation
consequence remains Unresolved. G-01/G-02/G-04/G-06 retain their generic-scope
limitations. Evidence records are not a second respondent answer: response
count stays one and SIG-R001 is not rewritten or upgraded.

No new interviews, programme planning, semantic approval, authority
appointment, diagram approval, runtime work or closure was performed.
TOP remains interview-complete; TEN remains closed with Draft semantics,
Level 2 retained and Level 3 deferred; AUTH remains Open - Active Hold.
SIG remains Open, Draft. This comparison does not establish closure readiness
or require another clarification round merely to eliminate uncertainty.
