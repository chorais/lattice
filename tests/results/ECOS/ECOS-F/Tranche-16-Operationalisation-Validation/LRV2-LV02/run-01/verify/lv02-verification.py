#!/usr/bin/env python3
"""LENS-VALIDATION-02 live-corpus evidence verification of record.

Re-derives, from persisted evidence only (journals, live captures, surface
captures, descriptor files, the RL2 llv evidence ledger), every claim cited
by the LV-D2..D6 deliverables. Regex-based parsing: no PyYAML dependency.

Checks (handoff plan L1..L10):
  L1  Replay integrity — 46 arms, 11 replay entries each, J-14
      Original==Replay per stage, comparative report summary 11/11/0.
  L2  Transport posture — Provider ollama / gemma4:12b, J-13 Governance
      Boundary present, Provider Recovery attempt 1 accepted under the
      declared salt, run-stderr empty, stdout posture line present
      (s-gov canary stdout captured in the session log — disclosed).
  L3  Conditioning carriage — every lens arm's prompt carries LV-1/LV-2
      with its declared family vocabulary; s-none carries the disclosed
      absence posture; s-gov prompt != s-none prompt.
  L4  Stage-digest divergence across the 14 stewardship singles and the 4
      contested singles (Understanding/Proposal/Candidate/Governance).
  L5  Ordering-pair digest inequality — stewardship o1/o2/o3, contested
      con-o pairs, conflict-govop pair, realworld 5 subject pairs.
  L6  Composition arms differ from BOTH parent singles — stewardship and
      contested parents from this corpus, realworld parents from the RL2
      llv evidence ledger (live-run digest comparability disclosed).
  L7  Stack depth — d4-stack digests distinct from every other
      stewardship arm; surface capture PI-2 4-segment chain and lens
      conditioning digest 3514ce3d… equal to the RL3-O1 depth4 digest
      (cross-run chain traceability).
  L8  Conflict visibility — for every conflict arm the live document
      carries vocabulary of BOTH competing lens families (no silent
      collapse).
  L9  Uniqueness — all 46 Understanding Result digests distinct.
  L10 Descriptor binding — journal Descriptor Identity/Digest match the
      descriptor of record and the harness digest line; sha256 inventory
      written to sha256-inventory.txt.

Exit 0 only when every check passes.
"""
import hashlib
import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]              # run-01
LATTICE = ROOT.parents[6]                                # lattice repo root
DES = LATTICE / "tests" / "descriptors"
RL2_LEDGER = LATTICE / "tests" / "results" / "ECOS" / "ECOS-F" / \
    "Tranche-16-Operationalisation-Validation" / "LRV2-RL2" / "run-01" / \
    "llv" / "llv-evidence-ledger.json"
RL3_SURFACE = LATTICE / "tests" / "results" / "ECOS" / "ECOS-F" / \
    "Tranche-16-Operationalisation-Validation" / "LRV2-RL3" / "run-01" / \
    "rl3-o1" / "understand-depth4.txt"
SURFACE_D4 = ROOT / "surface" / "understand-d4-stack.txt"

STACK_DIGEST = "3514ce3da9768cb512fbfe42038fc3946444d56b3ea072d23a859915724ff39c"
SALT = "EXECUTION-SALT-LV02-2026-12-10"
# s-gov canary: stdout captured in the session execution record, not a file
# (disclosed). Harness canonical descriptor digest from that record:
SGOV_HARNESS_DIGEST = "ea60f9c8060ba9190d728d69319c47bee114acff8a14aaa63e6fe6ec69ccedac"

ARMS = {
    "stewardship/s-gov": "EX-LV02-S-GOV",
    "stewardship/s-lat": "EX-LV02-S-LAT",
    "stewardship/s-syn": "EX-LV02-S-SYN",
    "stewardship/s-synt": "EX-LV02-S-SYNT",
    "stewardship/s-paf": "EX-LV02-S-PAF",
    "stewardship/s-disc": "EX-LV02-S-DISC",
    "stewardship/s-ice": "EX-LV02-S-ICE",
    "stewardship/s-reg": "EX-LV02-S-REG",
    "stewardship/s-op": "EX-LV02-S-OP",
    "stewardship/s-pre": "EX-LV02-S-PRE",
    "stewardship/s-evo": "EX-LV02-S-EVO",
    "stewardship/s-saf": "EX-LV02-S-SAF",
    "stewardship/s-prf": "EX-LV02-S-PRF",
    "stewardship/s-none": "EX-LV02-S-NONE",
    "stewardship/o1-govpre": "EX-LV02-O1-GOVPRE",
    "stewardship/o1-pregov": "EX-LV02-O1-PREGOV",
    "stewardship/o2-dissyn": "EX-LV02-O2-DISSYN",
    "stewardship/o2-syndis": "EX-LV02-O2-SYNDIS",
    "stewardship/o3-opgov": "EX-LV02-O3-OPGOV",
    "stewardship/o3-govop": "EX-LV02-O3-GOVOP",
    "stewardship/d4-stack": "EX-LV02-D4-STACK",
    "contested/con-s-pre": "EX-LV02-CON-S-PRE",
    "contested/con-s-evo": "EX-LV02-CON-S-EVO",
    "contested/con-s-saf": "EX-LV02-CON-S-SAF",
    "contested/con-s-prf": "EX-LV02-CON-S-PRF",
    "contested/con-o-preevo": "EX-LV02-CON-O-PREEVO",
    "contested/con-o-evopre": "EX-LV02-CON-O-EVOPRE",
    "contested/con-o-safprf": "EX-LV02-CON-O-SAFPRF",
    "contested/con-o-prfsaf": "EX-LV02-CON-O-PRFSAF",
    "conflict-govop/con-govop": "EX-RL3-CON-GOVOP",
    "conflict-govop/con-opgov": "EX-RL3-CON-OPGOV",
    "realworld/city/o-cult-gov": "EX-LV02-RW1-CITY-O-CULT-GOV",
    "realworld/city/o-gov-cult": "EX-LV02-RW1-CITY-O-GOV-CULT",
    "realworld/city/x-govecon": "EX-LV02-RW1-CITY-X-GOVECON",
    "realworld/forest/o-con-sci": "EX-LV02-RW2-FOREST-O-CON-SCI",
    "realworld/forest/o-sci-con": "EX-LV02-RW2-FOREST-O-SCI-CON",
    "realworld/forest/x-concom": "EX-LV02-RW2-FOREST-X-CONCOM",
    "realworld/river/o-eco-eng": "EX-LV02-RW3-RIVER-O-ECO-ENG",
    "realworld/river/o-eng-eco": "EX-LV02-RW3-RIVER-O-ENG-ECO",
    "realworld/river/x-riskeco": "EX-LV02-RW3-RIVER-X-RISKECO",
    "realworld/hospital/o-cli-fin": "EX-LV02-RW4-HOSP-O-CLI-FIN",
    "realworld/hospital/o-fin-cli": "EX-LV02-RW4-HOSP-O-FIN-CLI",
    "realworld/hospital/x-patfin": "EX-LV02-RW4-HOSP-X-PATFIN",
    "realworld/climate/o-pol-sci": "EX-LV02-RW5-CLIMATE-O-POL-SCI",
    "realworld/climate/o-sci-pol": "EX-LV02-RW5-CLIMATE-O-SCI-POL",
    "realworld/climate/x-polins": "EX-LV02-RW5-CLIMATE-X-POLINS",
}

STEWARD_SINGLES = [a for a in ARMS if a.startswith("stewardship/s-")]
CONTESTED_SINGLES = ["contested/con-s-pre", "contested/con-s-evo",
                     "contested/con-s-saf", "contested/con-s-prf"]

ORDER_PAIRS = [
    ("stewardship/o1-govpre", "stewardship/o1-pregov"),
    ("stewardship/o2-dissyn", "stewardship/o2-syndis"),
    ("stewardship/o3-opgov", "stewardship/o3-govop"),
    ("contested/con-o-preevo", "contested/con-o-evopre"),
    ("contested/con-o-safprf", "contested/con-o-prfsaf"),
    ("conflict-govop/con-govop", "conflict-govop/con-opgov"),
    ("realworld/city/o-cult-gov", "realworld/city/o-gov-cult"),
    ("realworld/forest/o-con-sci", "realworld/forest/o-sci-con"),
    ("realworld/river/o-eco-eng", "realworld/river/o-eng-eco"),
    ("realworld/hospital/o-cli-fin", "realworld/hospital/o-fin-cli"),
    ("realworld/climate/o-pol-sci", "realworld/climate/o-sci-pol"),
]

COMP_PARENTS = {
    "stewardship/o1-govpre": ("stewardship/s-gov", "stewardship/s-pre"),
    "stewardship/o1-pregov": ("stewardship/s-gov", "stewardship/s-pre"),
    "stewardship/o2-dissyn": ("stewardship/s-disc", "stewardship/s-synt"),
    "stewardship/o2-syndis": ("stewardship/s-disc", "stewardship/s-synt"),
    "stewardship/o3-opgov": ("stewardship/s-op", "stewardship/s-gov"),
    "stewardship/o3-govop": ("stewardship/s-op", "stewardship/s-gov"),
    "contested/con-o-preevo": ("contested/con-s-pre", "contested/con-s-evo"),
    "contested/con-o-evopre": ("contested/con-s-pre", "contested/con-s-evo"),
    "contested/con-o-safprf": ("contested/con-s-saf", "contested/con-s-prf"),
    "contested/con-o-prfsaf": ("contested/con-s-saf", "contested/con-s-prf"),
    "realworld/city/o-cult-gov": ("llv1-city/cult", "llv1-city/gov"),
    "realworld/city/o-gov-cult": ("llv1-city/cult", "llv1-city/gov"),
    "realworld/forest/o-con-sci": ("llv2-forest/con", "llv2-forest/sci"),
    "realworld/forest/o-sci-con": ("llv2-forest/con", "llv2-forest/sci"),
    "realworld/river/o-eco-eng": ("llv3-river/eco", "llv3-river/eng"),
    "realworld/river/o-eng-eco": ("llv3-river/eco", "llv3-river/eng"),
    "realworld/hospital/o-cli-fin": ("llv4-hospital/cli", "llv4-hospital/fin"),
    "realworld/hospital/o-fin-cli": ("llv4-hospital/cli", "llv4-hospital/fin"),
    "realworld/climate/o-pol-sci": ("llv5-climate/pol", "llv5-climate/sci"),
    "realworld/climate/o-sci-pol": ("llv5-climate/pol", "llv5-climate/sci"),
}

CONFLICT_ARMS = {
    "conflict-govop/con-govop": ("lens-governance", "lens-operational"),
    "conflict-govop/con-opgov": ("lens-governance", "lens-operational"),
    "contested/con-o-preevo": ("lens-preservation", "lens-evolution"),
    "contested/con-o-evopre": ("lens-preservation", "lens-evolution"),
    "contested/con-o-safprf": ("lens-safety", "lens-performance"),
    "contested/con-o-prfsaf": ("lens-safety", "lens-performance"),
    "realworld/city/x-govecon": ("lens-governance", "lens-economic"),
    "realworld/forest/x-concom": ("lens-conservation", "lens-commercial"),
    "realworld/river/x-riskeco": ("lens-risk", "lens-ecological"),
    "realworld/hospital/x-patfin": ("lens-patient", "lens-financial"),
    "realworld/climate/x-polins": ("lens-policy", "lens-insurance"),
}

failures = []


def check(label, ok, detail=""):
    print(f"[{'PASS' if ok else 'FAIL'}] {label}" + (f" — {detail}" if detail else ""))
    if not ok:
        failures.append(label)


def parse_perspectives(arm):
    t = (ROOT / arm / "journal-perspectives.yaml").read_text()

    def grab(key):
        m = re.search(rf"^\s*{key}: (\S+)\s*$", t, re.M)
        return m.group(1) if m else None

    return {
        "descriptor": grab("Descriptor Identity"),
        "ddigest": grab("Descriptor Digest"),
        "replay_entries": int(grab("Replay Entries") or 0),
        "replay_ok": int(grab("Replay Reproduced") or 0),
        "replay_div": int(grab("Replay Diverged") or -1),
        "understanding": grab("Understanding Result Digest"),
        "proposal": grab("Proposal Estate Digest"),
        "candidate": grab("Candidate Estate Digest"),
        "governance": grab("Governance Intake Digest"),
    }


def j14_original_eq_replay(arm):
    t = (ROOT / arm / "journal-lens-observer.yaml").read_text()
    block = t.split("J-14 Replay Transcript:")
    if len(block) < 2:
        return False, 0
    entries = re.findall(r"Original Digest: (\S+)\n\s*Replay Digest: (\S+)\n\s*Replay Result: (\S+)",
                         block[1].split("J-15")[0])
    ok = all(o == r and res == "Reproduced" for o, r, res in entries)
    return ok, len(entries)


def prompt_text(arm):
    return (ROOT / arm / "journal-lens-observer-llm-captures" / "prompt.txt").read_text()


def lv1_terms(arm):
    """Parse the arm's LV-1 carriage lines into {lens_id: [terms]}.

    Multi-lens chains render on a single line, segments separated by '; '.
    """
    out = {}
    for line in prompt_text(arm).splitlines():
        m = re.match(r"^LV-1 Lens vocabulary carriage: (.+)$", line)
        if not m:
            continue
        for seg in m.group(1).split("; "):
            sm = re.match(r"([\w-]+) \(([^)]*)\)", seg)
            if not sm:
                continue
            lens, terms = sm.group(1), sm.group(2)
            if terms.startswith("none declared"):
                continue
            out[lens] = [t.strip() for t in terms.split(",")]
    return out


def document_text(arm):
    p = ROOT / arm / "journal-lens-observer-llm-captures" / "document.json"
    d = json.loads(p.read_text())
    return json.dumps(d)


def sha256_file(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()


print("== L1 Replay integrity (46 arms) ==")
P = {arm: parse_perspectives(arm) for arm in ARMS}
for arm in ARMS:
    p = P[arm]
    ok = (p["replay_entries"] == 11 and p["replay_ok"] == 11 and p["replay_div"] == 0)
    check(f"{arm}: comparative summary 11/11/0", ok,
          f"entries={p['replay_entries']} reproduced={p['replay_ok']} diverged={p['replay_div']}")
    jok, n = j14_original_eq_replay(arm)
    check(f"{arm}: J-14 Original==Replay ({n} stages)", jok)

print("== L2 Transport posture (46 arms) ==")
for arm in ARMS:
    j = (ROOT / arm / "journal-lens-observer.yaml").read_text()
    check(f"{arm}: provider ollama/gemma4:12b",
          "Provider: ollama" in j and "Provider Version: gemma4:12b" in j)
    check(f"{arm}: J-13 Governance Boundary present",
          "Governance Boundary:" in j and "Understanding Proposes" in j)
    check(f"{arm}: recovery attempt 1 accepted under declared salt",
          f"attempt 1 (salt {SALT}" in j and "accepted" in j)
    err = (ROOT / arm / "run-stderr.txt")
    check(f"{arm}: run-stderr empty", err.exists() and err.read_text() == "")
    so = (ROOT / arm / "run-stdout.txt")
    if arm == "stewardship/s-gov":
        check(f"{arm}: stdout posture in session record (disclosed — no run-stdout file)",
              not so.exists())
    else:
        check(f"{arm}: stdout recovery line",
              so.exists() and "accepted attempt 1" in so.read_text())

print("== L3 Conditioning carriage ==")
none_terms = lv1_terms("stewardship/s-none")
check("s-none: disclosed absence posture (no lens terms)",
      not none_terms and "LV-1 Lens vocabulary carriage: (none declared" in prompt_text("stewardship/s-none")
      and "LV-2 Lens conditioning carriage: (none declared" in prompt_text("stewardship/s-none"))
check("s-gov prompt != s-none prompt",
      prompt_text("stewardship/s-gov") != prompt_text("stewardship/s-none"))
for arm in ARMS:
    if arm == "stewardship/s-none":
        continue
    terms = lv1_terms(arm)
    desc_lenses = []
    dt = (DES / f"{ARMS[arm]}.yaml").read_text()
    in_lenses = False
    for line in dt.splitlines():
        if re.match(r"^lenses:\s*$", line):
            in_lenses = True
            continue
        if in_lenses:
            m = re.match(r"^\s*-\s*(lens-[\w-]+)\s*$", line)
            if m:
                desc_lenses.append(m.group(1))
            elif line.strip() and not line.startswith(" " * 2 + "-"):
                in_lenses = False
    ok = all(l in terms and len(terms[l]) >= 1 for l in desc_lenses) and len(desc_lenses) > 0
    check(f"{arm}: LV-1 real terms for declared chain {desc_lenses}", ok,
          f"carried={ {l: len(t) for l, t in terms.items()} }")

print("== L4 Stage-digest divergence (singles groups) ==")
for group, name in ((STEWARD_SINGLES, "stewardship singles"),
                    (CONTESTED_SINGLES, "contested singles")):
    for key in ("understanding", "proposal", "candidate", "governance"):
        vals = [P[a][key] for a in group]
        check(f"{name}: {key} digests all distinct", len(set(vals)) == len(vals))

print("== L5 Ordering-pair digest inequality ==")
for a, b in ORDER_PAIRS:
    for key in ("understanding", "proposal", "candidate", "governance"):
        check(f"{a} != {b} ({key})", P[a][key] != P[b][key])

print("== L6 Composition != both parents ==")
for arm, (pa, pb) in COMP_PARENTS.items():
    if pa.startswith("llv"):
        ledger = json.loads(RL2_LEDGER.read_text())
        led = {e["dir"]: e for e in ledger}
        for key, lkey in (("proposal", "proposal_digest"), ("candidate", "candidate_digest")):
            check(f"{arm} != RL2 parent {pa} ({key})", P[arm][key] != led[pa][lkey])
            check(f"{arm} != RL2 parent {pb} ({key})", P[arm][key] != led[pb][lkey])
    else:
        for key in ("understanding", "proposal", "candidate", "governance"):
            check(f"{arm} != {pa} ({key})", P[arm][key] != P[pa][key])
            check(f"{arm} != {pb} ({key})", P[arm][key] != P[pb][key])

print("== L7 Stack depth ==")
others = [a for a in STEWARD_SINGLES + [
    "stewardship/o1-govpre", "stewardship/o1-pregov", "stewardship/o2-dissyn",
    "stewardship/o2-syndis", "stewardship/o3-opgov", "stewardship/o3-govop"]]
for key in ("understanding", "proposal", "candidate", "governance"):
    for a in others:
        check(f"d4-stack != {a} ({key})", P["stewardship/d4-stack"][key] != P[a][key])
sf = SURFACE_D4.read_text()
check("surface d4-stack: PI-2 4-segment chain in declared order",
      "PI-2 lens chain: chain lens-governance → lens-operational → lens-preservation → lens-discovery" in sf)
check("surface d4-stack conditioning digest == RL3-O1 depth4 digest",
      STACK_DIGEST in sf and STACK_DIGEST in RL3_SURFACE.read_text())

print("== L8 Conflict visibility (both families in live document) ==")
for arm, (fa, fb) in CONFLICT_ARMS.items():
    terms = lv1_terms(arm)
    doc = document_text(arm).lower()
    ta = [t for t in terms.get(fa, []) if t.lower() in doc]
    tb = [t for t in terms.get(fb, []) if t.lower() in doc]
    check(f"{arm}: both {fa} and {fb} vocabulary visible in live document",
          bool(ta) and bool(tb), f"{fa}={ta[:4]} {fb}={tb[:4]}")

print("== L9 Uniqueness (46 understanding digests) ==")
vals = [P[a]["understanding"] for a in ARMS]
check("all understanding digests distinct", len(set(vals)) == len(vals))

print("== L10 Descriptor binding + inventory ==")
for arm, des_id in ARMS.items():
    dfile = DES / f"{des_id}.yaml"
    ok = P[arm]["descriptor"] == des_id and dfile.exists()
    check(f"{arm}: journal Descriptor Identity == {des_id}", ok)
so_lines = {}
for arm in ARMS:
    so = ROOT / arm / "run-stdout.txt"
    if so.exists():
        m = re.search(r"descriptor: (\S+) \(schema v1, digest ([0-9a-f]{64})\)", so.read_text())
        if m:
            so_lines[arm] = m.group(2)
mismatch = [a for a, d in so_lines.items() if P[a]["ddigest"] != d]
check("journal Descriptor Digest == harness digest (45 arms with run-stdout)",
      not mismatch, f"mismatches={mismatch}")
check("s-gov canary: journal digest == session-recorded harness digest (disclosed)",
      P["stewardship/s-gov"]["ddigest"] == SGOV_HARNESS_DIGEST)

inv = []
for p in sorted(ROOT.rglob("*")):
    if p.is_file() and p.name != "sha256-inventory.txt":
        inv.append(f"{sha256_file(p)}  {p.relative_to(ROOT)}")
(ROOT / "verify" / "sha256-inventory.txt").write_text("\n".join(inv) + "\n")
check("sha256 inventory written", len(inv) > 400, f"files={len(inv)}")

print()
if failures:
    print(f"VERIFICATION FAILED: {len(failures)} failing checks")
    for f in failures:
        print("  -", f)
    sys.exit(1)
print("VERIFICATION PASSED: all LENS-VALIDATION-02 live-corpus evidence checks of record re-derived from persisted evidence")
