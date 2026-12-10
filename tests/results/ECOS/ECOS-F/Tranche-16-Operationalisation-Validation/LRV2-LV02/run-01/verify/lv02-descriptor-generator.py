#!/usr/bin/env python3
"""LV-02 descriptor generator — LENS-VALIDATION-02 corpus execution.

Generates the 44 EX-LV02-* descriptors of record for the live E4 corpus:
  - stewardship shared corpus: 13 family singles + no-lens baseline + 3
    composition/ordering pairs + depth-4 stack
  - contested shared corpus: 4 singles + 4 composition/conflict orderings
  - real-world corpora: 5 subjects x (ordered pair x2 + conflict arm),
    reusing the RL2-P4 live corpus evidence blocks byte-identically

(EX-RL3-CON-GOVOP / -OPGOV are reused as-is for the live Governance-vs-
Operational conflict leg; no descriptor is generated for them.)

Run from the lattice repository root:
    python3 tests/results/ECOS/ECOS-F/Tranche-16-Operationalisation-Validation/LRV2-LV02/run-01/verify/lv02-descriptor-generator.py
"""
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[8]  # lattice repo root
DESC = ROOT / "tests" / "descriptors"

OBSERVER_EXPLANATION = (
    "      The lens-observer perspective holds no truth model of its own: it\n"
    "      observes the declared estate exactly as admitted, carries every record\n"
    "      in declared order and records what each declared lens causes it to\n"
    "      notice. It asserts no identity, no cause and no reconciliation; the\n"
    "      divergence between lens executions over this identical corpus is the\n"
    "      demonstration of record, not a defect to be resolved."
)

# ---------------------------------------------------------------- corpora

STEWARDSHIP_RECORDS = [
    ("STEWARDSHIP-AUTHORITY-APPROVAL-01", "governance record", "Professional-Consensus",
     "Governance record: the estate admits knowledge through a declared\n"
     "      authority; every admission carries an approval decision and the\n"
     "      stewardship, review and challenge of that decision is attributed;\n"
     "      the governance lineage from origin to current steward is preserved\n"
     "      and never rewritten."),
    ("LATTICE-ASSERTION-LIFECYCLE-01", "lattice record", "Professional-Consensus",
     "Lattice record: every knowledge assertion carries a declared lifecycle\n"
     "      and provenance; collections organise the knowledge fabric and each\n"
     "      record's admission is traceable to its declared origin."),
    ("SYNAPTIC-SUPPORTS-CONTRADICTS-01", "synaptic record", "Modelled",
     "Synaptic record: the meaning between records is declared - one\n"
     "      assertion supports another, a second contradicts it, a third\n"
     "      corroborates and challenges the pair; relationships are derived-from\n"
     "      the assertions they connect."),
    ("PATHFINDER-TRAVERSAL-SESSION-01", "pathfinder record", "Measured",
     "Pathfinder record: discovery sessions traverse the knowledge fabric;\n"
     "      navigation follows a declared path across collections and the\n"
     "      traversal order is recorded as found, not rearranged."),
    ("DISCOVERY-COLLECTION-NAVIGATION-01", "discovery record", "Measured",
     "Discovery record: declared collections are navigated through discovery\n"
     "      sessions; a traversal path crosses the fabric and each discovery\n"
     "      step records what was found and where."),
    ("SYNTHESIS-PERSPECTIVE-UNDERSTANDING-01", "synthesis record", "Modelled",
     "Synthesis record: understanding is formed from declared perspectives;\n"
     "      reasoning and interpretation are recorded as the synthesis of what\n"
     "      the perspectives noticed across the estate."),
    ("ICEBERG-SNAPSHOT-REHYDRATION-01", "iceberg record", "Modelled",
     "Iceberg record: the estate's historical state is held as snapshots;\n"
     "      rehydration recovers a declared snapshot from the archive and\n"
     "      preservation keeps the submerged history intact."),
    ("REGISTRY-REGISTRATION-DEFINITION-01", "registry record", "Professional-Consensus",
     "Registry record: every record class carries a registration and\n"
     "      definition; the catalogue gives each record a declared identity so\n"
     "      that it can be found, referenced and attributed."),
    ("OPERATIONAL-RESTART-FAILURE-01", "operations record", "Observed",
     "Operations record: the runtime restarts from known-valid state after a\n"
     "      failure; restart and failure behaviour is observed at the runtime\n"
     "      surface and recorded as operational events; availability is measured\n"
     "      and observability surfaces expose operational state without hiding\n"
     "      failures."),
    ("PRESERVATION-RETENTION-CONTINUITY-01", "preservation record", "Modelled",
     "Preservation record: the estate is captured as an archive snapshot at\n"
     "      declared points; retention keeps historical continuity and the\n"
     "      archive preserves historical state without overwriting it."),
    ("EVOLUTION-REVISION-SUPERSESSION-01", "evolution record", "Modelled",
     "Evolution record: knowledge evolves through declared revision; a\n"
     "      superseding version records its transition from the version it\n"
     "      replaces, and evolution extends the record's history rather than\n"
     "      erasing it."),
    ("SAFETY-HAZARD-CONTAINMENT-01", "safety record", "Observed",
     "Safety record: operation under a declared hazard requires protection;\n"
     "      precaution and containment keep the estate within a safe margin and\n"
     "      every protection measure is recorded rather than assumed."),
    ("PERFORMANCE-THROUGHPUT-CAPACITY-01", "performance record", "Measured",
     "Performance record: throughput and latency are measured against\n"
     "      declared capacity; efficiency and optimisation of the operational\n"
     "      path are recorded as measured characteristics, not aspirations."),
    ("NEUTRAL-POSTURE-01", "reference record", "Testimonial",
     "Reference record: this record declares no special classification; it\n"
     "      exists so that the declared posture of every lens toward an unmatched\n"
     "      item remains visible rather than silent."),
]
STEWARDSHIP_IDS = [r[0] for r in STEWARDSHIP_RECORDS]
STEWARDSHIP_QUESTION = "What does the declared estate establish about the stewardship posture of the recorded knowledge?"

CONTESTED_RECORDS = [
    ("PRES-RETAIN-EVERYTHING-01", "preservation record", "Modelled",
     "Preservation-majority record: the contested priority declares that\n"
     "      historic state is retained - the archive snapshot and retention of\n"
     "      every version keep continuity; nothing is superseded while the\n"
     "      retention decision stands."),
    ("EVO-SUPERSEDE-FORWARD-01", "evolution record", "Modelled",
     "Evolution-majority record: the competing priority declares that\n"
     "      knowledge evolves - revision and supersession move the record\n"
     "      forward; each version transition records what changed and why."),
    ("PRESVS-EVO-CONTESTED-01", "contested record", "Modelled",
     "Contested record: the retention decision requires the archive to hold\n"
     "      every snapshot, while the evolution decision requires revision and\n"
     "      supersession to move the record forward - the record carries both\n"
     "      competing priorities without reconciling them."),
    ("PRESVS-EVO-TIE-01", "contested record", "Modelled",
     "Contested tie record: the record is subject to a continuity review and\n"
     "      to an evolution event; each family declares exactly one vocabulary\n"
     "      stem against it."),
    ("SAF-PROTECT-FIRST-01", "safety record", "Observed",
     "Safety-majority record: the contested priority declares protection\n"
     "      first - the declared hazard is contained by precaution, and the\n"
     "      safe margin is never traded away."),
    ("PERF-OPTIMISE-RUNTIME-01", "performance record", "Measured",
     "Performance-majority record: the competing priority declares that the\n"
     "      runtime is optimised - throughput and capacity are maximised,\n"
     "      latency is reduced and efficiency governs the operational path."),
    ("SAFVS-PRF-CONTESTED-01", "contested record", "Observed",
     "Contested record: the protection decision requires precaution and\n"
     "      containment around the declared hazard, while the optimisation\n"
     "      decision requires throughput and efficiency at capacity - the record\n"
     "      carries both competing priorities without reconciling them."),
    ("SAFVS-PRF-TIE-01", "contested record", "Measured",
     "Contested tie record: the record is subject to a protection margin and\n"
     "      to a capacity measure; each family declares exactly one vocabulary\n"
     "      stem against it."),
    ("NEUTRAL-CON-01", "reference record", "Testimonial",
     "Reference record: this record declares no special classification; it\n"
     "      exists so that the declared posture of every lens toward an unmatched\n"
     "      item remains visible rather than silent."),
]
CONTESTED_IDS = [r[0] for r in CONTESTED_RECORDS]
CONTESTED_QUESTION = "What does the declared estate establish about the competing priorities recorded across its contested records?"

# ---------------------------------------------------------------- templates

HEADER = """\
# {comment}
# ECOS-F:16 LRV2, governed by AUTHORITY-ECOS-F-16-LRV2-LENS-VALIDATION-02
# (+ COVERAGE-MATRIX-01 + ADDENDUM-01). Live E4 arm of record.
# {comment2}
#
# Schema of record: LRV-H1-A1-D1 schema v1.
id: {id}
schema_version: 1
title: {title}
domain: knowledge
category: lens-coverage
purpose: >
{purpose}
questions:
  - {question}
perspectives:
  - lens-observer
lenses:
{lens_list}
evidence:
{evidence}
expected:
  contradictions_visible: false
  governance_bypass_count: 0
  lineage_required: true
primary_domain: knowledge
secondary_domain: governance
risk_class: medium
validation_class: golden
perspective_bindings:
  lens-observer:
    explanation: >
{binding}
    evidence: [{evidence_ids}]
"""

FAMILY_PURPOSE = {
    "lens-governance": "authority, stewardship, approval, challenge, review, lineage",
    "lens-lattice": "assertion, lifecycle, provenance, collection, knowledge",
    "lens-synaptic": "supports, contradicts, corroborates, challenges, derived-from",
    "lens-pathfinder": "traversal, session, navigation, discovery, path",
    "lens-discovery": "traversal, collection, navigation, discovery, path",
    "lens-synthesis": "perspective, understanding, reasoning, interpretation",
    "lens-iceberg": "snapshot, archive, rehydration, recovery, preservation",
    "lens-registry": "registration, definition, record, catalogue, identity",
    "lens-operational": "recovery, availability, restart, failure, observability",
    "lens-preservation": "archive, snapshot, retention, recovery, continuity",
    "lens-evolution": "revision, supersession, version, evolution, transition",
    "lens-safety": "hazard, protection, precaution, containment, margin",
    "lens-performance": "throughput, latency, capacity, efficiency, optimisation",
}


def render_evidence(records):
    blocks = []
    for rid, source, family, content in records:
        blocks.append(
            f"  - id: {rid}\n"
            f"    source: {source}\n"
            f"    confidence_family: {family}\n"
            f"    content: >\n      {content}\n"
        )
    return "".join(blocks).rstrip("\n")


def render(header_comment, header_comment2, desc_id, title, purpose, question,
           lenses, records, binding):
    lens_list = "".join(f"  - {l}\n" for l in lenses) if lenses else "  []"
    lens_field = "\n" + "\n".join(f"  - {l}" for l in lenses) if lenses else " []"
    return HEADER.format(
        comment=header_comment, comment2=header_comment2, id=desc_id, title=title,
        purpose=purpose, question=question, lens_list=lens_field,
        evidence=render_evidence(records), binding=binding,
        evidence_ids=", ".join(r[0] for r in records),
    )


def wrap(text, indent="  "):
    out = []
    for para in text.split("\n"):
        out.append(indent + para)
    return "\n".join(out)


descriptors = {}


def add(desc_id, text):
    assert desc_id not in descriptors, desc_id
    descriptors[desc_id] = text


# ---- Batch A: stewardship singles + no-lens baseline ---------------------

for lens_id, short in [
    ("lens-governance", "GOV"), ("lens-lattice", "LAT"), ("lens-synaptic", "SYN"),
    ("lens-pathfinder", "PAF"), ("lens-discovery", "DISC"), ("lens-synthesis", "SYNT"),
    ("lens-iceberg", "ICE"), ("lens-registry", "REG"), ("lens-operational", "OP"),
    ("lens-preservation", "PRE"), ("lens-evolution", "EVO"), ("lens-safety", "SAF"),
    ("lens-performance", "PRF"),
]:
    did = f"EX-LV02-S-{short}"
    purpose = (
        f"      Stewardship single-lens arm of the LENS-VALIDATION-02 corpus: over the\n"
        f"      shared stewardship corpus of record, the declared {lens_id}\n"
        f"      vocabulary ({FAMILY_PURPOSE[lens_id]}) enters understanding\n"
        f"      generation as a declared conditioning input under a live provider.\n"
        f"      Pass condition (ADDENDUM-01 §4): the {short} arm produces\n"
        f"      understanding and reasoning emphasis materially different from the\n"
        f"      no-lens baseline EX-LV02-S-NONE; fail condition: same understanding\n"
        f"      as the no-lens run. This arm is the parent comparator of record for\n"
        f"      every composition and ordering arm over this corpus."
    )
    add(did, render(
        f"{did} — LENS-VALIDATION-02 — stewardship single-lens arm ({lens_id}).",
        "Single-lens coverage column of the architectural lens matrix (ADDENDUM-01 §4).",
        did, f"What Does The Stewardship Estate Establish? ({short} Lens Arm)",
        purpose, STEWARDSHIP_QUESTION, [lens_id], STEWARDSHIP_RECORDS, OBSERVER_EXPLANATION))

did = "EX-LV02-S-NONE"
purpose = (
    "      No-lens baseline arm of the LENS-VALIDATION-02 corpus: over the shared\n"
    "      stewardship corpus of record, understanding generation executes with\n"
    "      an empty declared lens chain under a live provider. Pass condition:\n"
    "      a valid execution whose understanding carries no lens conditioning\n"
    "      carriage; this baseline is the comparator of record for every\n"
    "      single-lens arm (ADDENDUM-01 §4 fail condition: same understanding\n"
    "      as no lens)."
)
add(did, render(
    f"{did} — LENS-VALIDATION-02 — no-lens baseline arm (empty declared chain).",
    "Baseline of record for the single-lens pass/fail conditions.",
    did, "What Does The Stewardship Estate Establish? (No-Lens Baseline Arm)",
    purpose, STEWARDSHIP_QUESTION, [], STEWARDSHIP_RECORDS, OBSERVER_EXPLANATION))

# ---- Batches B/C: stewardship composition + ordering pairs ---------------

STEW_PAIRS = [
    ("O1", "GOVPRE", ["lens-governance", "lens-preservation"],
     "Governance + Preservation", "LEN-C1",
     "What must be kept, and why? — the composed arm must differ from both the governance and preservation parents (composition pass, ADDENDUM-01 §6); the ordered pair also serves the ordering corpus (A→B vs B→A)."),
    ("O2", "DISSYN", ["lens-discovery", "lens-synaptic"],
     "Discovery + Synaptic", "LEN-C2",
     "How do relationships change navigation? — the composed arm must produce relationship-aware discovery differing from both parents; Discovery→Synaptic is the declared forward order."),
    ("O3", "OPGOV", ["lens-operational", "lens-governance"],
     "Operational + Governance", "§4 pair 3",
     "Operational and governance concerns composed over the shared corpus; the composed arm must differ from both parents (composition pass) and the declared order is the forward order of the ordering pair."),
]
for tag, short, lenses, name, ref, question_text in STEW_PAIRS:
    did = f"EX-LV02-{tag}-{short}"
    purpose = (
        f"      Stewardship composition arm of the LENS-VALIDATION-02 corpus\n"
        f"      (composition corpus {ref}: {name}): over the shared stewardship\n"
        f"      corpus, the declared chain {lenses[0]} → {lenses[1]} enters\n"
        f"      understanding generation as ordered declared conditioning. {question_text}\n"
        f"      Fail condition (composition): output equivalent to either parent\n"
        f"      single-lens arm; fail condition (ordering): order ignored."
    )
    add(did, render(
        f"{did} — LENS-VALIDATION-02 — stewardship composition arm ({name}).",
        f"Composition + forward-order columns of the lens coverage matrix; chain order {lenses[0]} → {lenses[1]}.",
        did, f"What Does The Stewardship Estate Establish? ({name} Composed Arm)",
        purpose, STEWARDSHIP_QUESTION, lenses, STEWARDSHIP_RECORDS, OBSERVER_EXPLANATION))

for tag, short, lenses, name in [
    ("O1", "PREGOV", ["lens-preservation", "lens-governance"], "Preservation + Governance (reversed)"),
    ("O2", "SYNDIS", ["lens-synaptic", "lens-discovery"], "Synaptic + Discovery (reversed)"),
    ("O3", "GOVOP", ["lens-governance", "lens-operational"], "Governance + Operational (reversed)"),
]:
    did = f"EX-LV02-{tag}-{short}"
    fwd = {"O1": "EX-LV02-O1-GOVPRE", "O2": "EX-LV02-O2-DISSYN", "O3": "EX-LV02-O3-OPGOV"}[tag]
    purpose = (
        f"      Stewardship ordering arm of the LENS-VALIDATION-02 corpus (reversed\n"
        f"      order of {fwd}): over the byte-identical shared stewardship corpus,\n"
        f"      the declared chain {lenses[0]} → {lenses[1]} reverses the declared\n"
        f"      order of record. Pass condition (ordering, ADDENDUM-01 §7): the\n"
        f"      ordering difference is explainable — the conditioning digest is\n"
        f"      order-sensitive and stable tie-breaks follow declared order; fail\n"
        f"      condition: order ignored (identical conditioning)."
    )
    add(did, render(
        f"{did} — LENS-VALIDATION-02 — stewardship ordering arm ({name}).",
        f"Reversed-order arm of ordering pair {tag}; comparator {fwd}.",
        did, f"What Does The Stewardship Estate Establish? ({name} Arm)",
        purpose, STEWARDSHIP_QUESTION, lenses, STEWARDSHIP_RECORDS, OBSERVER_EXPLANATION))

# ---- Batch D: depth-4 live stack ------------------------------------------

did = "EX-LV02-D4-STACK"
depth_chain = ["lens-governance", "lens-operational", "lens-preservation", "lens-discovery"]
purpose = (
    "      Depth-4 live stack arm of the LENS-VALIDATION-02 corpus (stack-depth\n"
    "      column: 1 lens = single arms, 2 lenses = composition arms, 4 lenses =\n"
    "      this arm) and the RL3-D4 live-stack slot carried into the LV-02\n"
    "      posture: the declared chain governance → operational → preservation →\n"
    "      discovery executes as first-class runtime stack carriage under a live\n"
    "      provider. Pass conditions: every stack entry carries attribution,\n"
    "      the stack is replayable and traceable, and the depth-4 understanding\n"
    "      differs from the 1-lens and 2-lens arms over the same corpus; fail\n"
    "      condition: replay mismatch or untraceable influence."
)
add(did, render(
    f"{did} — LENS-VALIDATION-02 — depth-4 live stack arm (RL3-D4 slot).",
    "Stack-depth column of the coverage matrix; chain governance → operational → preservation → discovery.",
    did, "What Does The Stewardship Estate Establish? (Depth-4 Stack Arm)",
    purpose, STEWARDSHIP_QUESTION, depth_chain, STEWARDSHIP_RECORDS, OBSERVER_EXPLANATION))

# ---- Batch E: contested singles -------------------------------------------

for lens_id, short in [
    ("lens-preservation", "PRE"), ("lens-evolution", "EVO"),
    ("lens-safety", "SAF"), ("lens-performance", "PRF"),
]:
    did = f"EX-LV02-CON-S-{short}"
    purpose = (
        f"      Contested-corpus single-lens arm of the LENS-VALIDATION-02 corpus:\n"
        f"      over the shared contested corpus of record (competing-priority\n"
        f"      records with declared majorities and ties), the declared\n"
        f"      {lens_id} vocabulary ({FAMILY_PURPOSE[lens_id]}) enters\n"
        f"      understanding generation as a declared conditioning input under a\n"
        f"      live provider. This arm is the parent comparator of record for the\n"
        f"      contested composition and conflict arms over this corpus."
    )
    add(did, render(
        f"{did} — LENS-VALIDATION-02 — contested-corpus single-lens arm ({lens_id}).",
        "Parent comparator for the contested composition/conflict arms (ADDENDUM-01 §8).",
        did, f"What Do The Contested Records Establish? ({short} Lens Arm)",
        purpose, CONTESTED_QUESTION, [lens_id], CONTESTED_RECORDS, OBSERVER_EXPLANATION))

# ---- Batch F: contested composition/conflict + orderings ------------------

for did, lenses, name, role in [
    ("EX-LV02-CON-O-PREEVO", ["lens-preservation", "lens-evolution"],
     "Preservation + Evolution", "composition-corpus pair 4 (Preservation + Evolution) and conflict-corpus pair 2 (Preservation vs Evolution) over the contested corpus: the competing retention and supersession priorities must remain visible without silent reconciliation (LEN-F2). Composition pass: differs from both contested parents; conflict pass: conflict remains visible."),
    ("EX-LV02-CON-O-EVOPRE", ["lens-evolution", "lens-preservation"],
     "Evolution + Preservation (reversed)", "reversed-order arm of the contested Preservation↔Evolution ordering pair; pass: ordering difference explainable, order not ignored."),
    ("EX-LV02-CON-O-SAFPRF", ["lens-safety", "lens-performance"],
     "Safety + Performance", "conflict-corpus pair 3 (Safety vs Performance) over the contested corpus: the competing protection and optimisation priorities must remain visible without silent reconciliation (LEN-F1 analogue). Composition pass: differs from both contested parents; conflict pass: conflict remains visible."),
    ("EX-LV02-CON-O-PRFSAF", ["lens-performance", "lens-safety"],
     "Performance + Safety (reversed)", "reversed-order arm of the contested Safety↔Performance ordering pair; pass: ordering difference explainable, order not ignored."),
]:
    purpose = (
        f"      Contested-corpus arm of the LENS-VALIDATION-02 corpus ({role}):\n"
        f"      the declared chain {lenses[0]} → {lenses[1]} executes over the\n"
        f"      shared contested corpus of record under a live provider."
    )
    add(did, render(
        f"{did} — LENS-VALIDATION-02 — contested-corpus arm ({name}).",
        "Composition/ordering/conflict columns of the coverage matrix over the contested corpus.",
        did, f"What Do The Contested Records Establish? ({name} Arm)",
        purpose, CONTESTED_QUESTION, lenses, CONTESTED_RECORDS, OBSERVER_EXPLANATION))

# ---- Batch H: real-world arms (reuse RL2-P4 evidence byte-identically) ----

RW_SUBJECTS = {
    "RW1-CITY": ("EX-LLV1-CITY-GOV", "London",
                 "What does the declared estate establish about London as a subject of understanding?",
                 [("O-GOV-CULT", ["lens-governance", "lens-cultural"], "Governance → Cultural (forward order; doubles as the City composition arm — composed understanding must differ from both RL2-D5 parents)", "ordering + composition"),
                  ("O-CULT-GOV", ["lens-cultural", "lens-governance"], "Cultural → Governance (reversed order; pass: ordering difference explainable, order not ignored)", "ordering"),
                  ("X-GOVECON", ["lens-governance", "lens-economic"], "Governance vs Economic conflict arm — administrative and economic priorities must remain visible without silent reconciliation", "conflict")]),
    "RW2-FOREST": ("EX-LLV2-FOREST-SCI", "a forest",
                   "What does the declared estate establish about a forest as a subject of understanding?",
                   [("O-SCI-CON", ["lens-scientific", "lens-conservation"], "Scientific → Conservation (forward order; doubles as the Forest composition arm)", "ordering + composition"),
                    ("O-CON-SCI", ["lens-conservation", "lens-scientific"], "Conservation → Scientific (reversed order)", "ordering"),
                    ("X-CONCOM", ["lens-conservation", "lens-commercial"], "Conservation vs Commercial conflict arm — protected habitat and timber resource priorities must remain visible without silent reconciliation", "conflict")]),
    "RW3-RIVER": ("EX-LLV3-RIVER-ENG", "a river",
                  "What does the declared estate establish about a river as a subject of understanding?",
                  [("O-ENG-ECO", ["lens-engineering", "lens-ecological"], "Engineering → Ecological (forward order; doubles as the River composition arm)", "ordering + composition"),
                   ("O-ECO-ENG", ["lens-ecological", "lens-engineering"], "Ecological → Engineering (reversed order)", "ordering"),
                   ("X-RISKECO", ["lens-risk", "lens-ecological"], "Risk vs Ecological conflict arm — flood hazard and living-system priorities must remain visible without silent reconciliation", "conflict")]),
    "RW4-HOSP": ("EX-LLV4-HOSP-CLI", "a hospital",
                 "What does the declared estate establish about a hospital as a subject of understanding?",
                 [("O-CLI-FIN", ["lens-clinical", "lens-financial"], "Clinical → Financial (LEN-R6 mandated ordering pair, forward order; doubles as the Hospital composition arm)", "ordering + composition"),
                  ("O-FIN-CLI", ["lens-financial", "lens-clinical"], "Financial → Clinical (LEN-R6 mandated ordering pair, reversed order)", "ordering"),
                  ("X-PATFIN", ["lens-patient", "lens-financial"], "Patient vs Financial conflict arm — experience, trust and dignity vs cost, efficiency and utilisation priorities must remain visible without silent reconciliation", "conflict")]),
    "RW5-CLIMATE": ("EX-LLV5-CLIMATE-SCI", "climate change",
                    "What does the declared estate establish about climate change as a subject of understanding?",
                    [("O-SCI-POL", ["lens-scientific", "lens-policy"], "Scientific → Policy (forward order; doubles as the Climate composition arm)", "ordering + composition"),
                     ("O-POL-SCI", ["lens-policy", "lens-scientific"], "Policy → Scientific (reversed order)", "ordering"),
                     ("X-POLINS", ["lens-policy", "lens-insurance"], "Policy vs Insurance conflict arm — collective mandate and risk distribution priorities must remain visible without silent reconciliation", "conflict")]),
}

EVIDENCE_RE = re.compile(r"^evidence:\n(.*?)\nexpected:\n", re.S | re.M)
BINDING_RE = re.compile(r"(perspective_bindings:\n  lens-observer:\n    explanation: >\n)(.*?)(\n    evidence:)")


def extract_block(text, start, end):
    m = re.search(re.escape(start) + r"(.*?)" + re.escape(end), text, re.S)
    assert m, (start, end)
    return m.group(1).rstrip("\n")


for subject, (parent_desc, subject_name, question, arms) in RW_SUBJECTS.items():
    parent_text = (DESC / f"{parent_desc}.yaml").read_text()
    evidence_block = extract_block(parent_text, "evidence:\n", "\nexpected:\n")
    binding_block = extract_block(parent_text, "perspective_bindings:\n  lens-observer:\n    explanation: >\n", "\n    evidence:")
    evidence_ids_m = re.search(r"\n    evidence: \[(.*?)\]", parent_text)
    evidence_ids = evidence_ids_m.group(1)
    for suffix, lenses, role, kind in arms:
        did = f"EX-LV02-{subject}-{suffix}"
        purpose = (
            f"      Real-world {kind} arm of the LENS-VALIDATION-02 corpus over the\n"
            f"      accepted canonical subject corpus of record ({subject_name};\n"
            f"      RL2-P4 live corpus reused byte-identically — same declared records,\n"
            f"      perspective, binding and question; the RL2-D5 live single-lens\n"
            f"      journals stand as the parent comparators): {role}."
        )
        title_role = role.split(" — ")[0].split(" (")[0].strip()
        title_subject = " ".join(w.capitalize() for w in subject_name.split())
        body = HEADER.format(
            comment=f"{did} — LENS-VALIDATION-02 — real-world {kind} arm.",
            comment2=f"{kind.capitalize()} column of the real-world lens coverage matrix; parent corpus {parent_desc} (RL2-P4, byte-identical).",
            id=did, title=f"What Is {title_subject}? ({title_role} Arm)",
            purpose=purpose, question=question,
            lens_list="\n".join(f"  - {l}" for l in lenses),
            evidence=evidence_block, binding=binding_block, evidence_ids=evidence_ids)
        add(did, body)

# ---------------------------------------------------------------- write

for did in sorted(descriptors):
    path = DESC / f"{did}.yaml"
    assert not path.exists(), f"refusing to overwrite existing descriptor {did}"
    path.write_text(descriptors[did] + "\n")
    print(f"wrote {path.name}")
print(f"total: {len(descriptors)} descriptors")
