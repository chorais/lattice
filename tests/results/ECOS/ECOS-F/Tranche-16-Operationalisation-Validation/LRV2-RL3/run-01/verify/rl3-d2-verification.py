#!/usr/bin/env python3
"""RL3-D2 evidence verification of record.

Re-derives, from persisted evidence only (journals, surface captures,
descriptor files), every claim cited by the RL3-D2 deliverables
(RL3-D2A..RL3-D2E). Regex-based journal parsing: no PyYAML dependency.

Checks:
  R1  Replay integrity — 16 DV arms, 11 replay entries each, 0 diverged
      (journal-perspectives summary + J-14 Original==Replay per stage).
  R2  Digest divergence — every arm yields distinct Understanding /
      Proposal / Candidate / Governance digests.
  R3  Ordering pairs — digest inequality for govop!=opgov, govpres!=presgov,
      con-govop!=con-opgov.
  R4  Cross-RL comparability — gov single-arm journals carry the RL-2
      recorded governance-lens proposal digest.
  R5  Conflict CR statements — contested item notice order is count-driven
      and identical in both declared orders; tie item flips with declared
      order; both attributions coexist per item (visibility, no winner).
  R6  LV-1 ordering formation invisibility — govop vs opgov per-item
      salience sequences byte-equal (ordering digest-visible,
      formation-invisible on the disjoint corpus; disclosed).
  R7  Depth carriage — depth4 PI-2 declares the 4-segment chain in declared
      order; depth4 digests distinct from every 1- and 2-lens arm.
  R8  Syn/Reg/Lat postures — lattice universal term carriage present on
      items; synaptic/registry absence disclosures present.
  R9  Descriptor binding — each arm's journal Descriptor Identity matches
      the descriptor file of record and that file exists. (The journal
      Descriptor Digest is the harness canonical digest over descriptor
      content, not the raw file sha256; the file-level sha256 inventory is
      carried separately in the deliverables.)

Exit 0 only when every check passes.
"""
import hashlib
import re
import sys
from pathlib import Path

# run-01 = lattice/tests/results/ECOS/ECOS-F/Tranche-16-Operationalisation-Validation/LRV2-RL3/run-01
# parents[6] = the lattice repository root
ROOT = Path(__file__).resolve().parents[1]            # run-01
DES = ROOT.parents[6] / "tests" / "descriptors"

RL2_GOV_DIGEST = "efc3467099f61fe2a7c7b018b2119911defa0ee0d0295f8ee398c09e9f78a96d"

ARMS = {
    "dv3-singles/gov": "EX-LV1-GOV",
    "dv3-singles/op": "EX-LV1-OP",
    "dv3-singles/pres": "EX-LV1-PRES",
    "dv3-singles/disc": "EX-RL2-DISC",
    "dv3-structure/govop": "EX-RL3-C-GOVOP",
    "dv3-structure/opgov": "EX-RL3-O-OPGOV",
    "dv3-structure/govpres": "EX-RL3-C-GOVPRES",
    "dv3-structure/presgov": "EX-RL3-O-PRESGOV",
    "dv3-structure/depth4": "EX-RL3-D-DEPTH4",
    "dv3-structure/syn": "EX-RL3-S-SYN",
    "dv3-structure/reg": "EX-RL3-S-REG",
    "dv3-structure/lat": "EX-RL3-S-LAT",
    "dv3-conflict/con-gov": "EX-RL3-CON-GOV",
    "dv3-conflict/con-op": "EX-RL3-CON-OP",
    "dv3-conflict/con-govop": "EX-RL3-CON-GOVOP",
    "dv3-conflict/con-opgov": "EX-RL3-CON-OPGOV",
}

ORDER_PAIRS = [("dv3-structure/govop", "dv3-structure/opgov"),
               ("dv3-structure/govpres", "dv3-structure/presgov"),
               ("dv3-conflict/con-govop", "dv3-conflict/con-opgov")]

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


def sha256_file(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()


print("== R1 Replay integrity (16 arms) ==")
for arm in ARMS:
    p = parse_perspectives(arm)
    ok = (p["replay_entries"] == 11 and p["replay_ok"] == 11 and p["replay_div"] == 0)
    jok, n = j14_original_eq_replay(arm)
    check(f"{arm}: summary 11/11/0", ok, f"entries={p['replay_entries']} reproduced={p['replay_ok']} diverged={p['replay_div']}")
    check(f"{arm}: J-14 Original==Replay ({n} stages)", jok)

print("== R2 Digest divergence (16 arms) ==")
allp = {arm: parse_perspectives(arm) for arm in ARMS}
for key in ("understanding", "proposal", "candidate", "governance"):
    vals = {arm: allp[arm][key] for arm in ARMS}
    check(f"{key} digests all distinct across 16 arms", len(set(vals.values())) == len(vals))

print("== R3 Ordering pairs (digest inequality) ==")
for a, b in ORDER_PAIRS:
    for key in ("understanding", "proposal", "candidate", "governance"):
        check(f"{a} != {b} ({key})", allp[a][key] != allp[b][key])

print("== R4 Cross-RL comparability (gov single arm) ==")
gov_obs = (ROOT / "dv3-singles/gov/journal-lens-observer.yaml").read_text()
gov_per = (ROOT / "dv3-singles/gov/journal-perspectives.yaml").read_text()
check("gov arm carries RL-2 recorded proposal digest", RL2_GOV_DIGEST in gov_obs and RL2_GOV_DIGEST in gov_per)

print("== R5 Conflict CR statements (surface captures) ==")
CAP = ROOT / "rl3-o1"
pat = re.compile(r"under lens conditioning salience (.+?) over admitted item (FA-ASSERTION/[^\s(]+)")
def saliences(name):
    t = (CAP / f"understand-{name}.txt").read_text()
    return [(m.group(2), m.group(1)) for m in pat.finditer(t)]

def first_sal(name, asrt):
    for a, s in saliences(name):
        if a == asrt:
            return s
    return None

contested = "FA-ASSERTION/asrt-lrv-approval-restart-failure-01"
tie = "FA-ASSERTION/asrt-lrv-review-recovery-01"
s_govop_c = first_sal("con-govop", contested)
s_opgov_c = first_sal("con-opgov", contested)
s_govop_t = first_sal("con-govop", tie)
s_opgov_t = first_sal("con-opgov", tie)
check("contested item: identical salience order in both declared orders (count-driven, CR-2)",
      s_govop_c == s_opgov_c == "lens-operational:restart|failure; lens-governance:approval",
      f"govop={s_govop_c!r} opgov={s_opgov_c!r}")
check("tie item: flips with declared order (CR-3 tie-break)",
      s_govop_t == "lens-governance:review; lens-operational:recovery"
      and s_opgov_t == "lens-operational:recovery; lens-governance:review",
      f"govop={s_govop_t!r} opgov={s_opgov_t!r}")
check("contested item: both attributions visible (CR-4, no winner)",
      s_govop_c and "lens-governance:" in s_govop_c and "lens-operational:" in s_govop_c)
check("tie item: both attributions visible (CR-4, no winner)",
      s_govop_t and "lens-governance:" in s_govop_t and "lens-operational:" in s_govop_t)

print("== R6 LV-1 ordering formation invisibility (govop vs opgov) ==")
def item_seqs(name):
    t = (CAP / f"understand-{name}.txt").read_text()
    return [(a, s) for a, s in [(m.group(2), m.group(1)) for m in pat.finditer(t)]]
g, o = item_seqs("govop"), item_seqs("opgov")
check("govop vs opgov per-item salience sequences byte-equal (8 items, no dual-lens match on disjoint corpus)",
      g == o and len(g) == 8, f"items={len(g)}")

print("== R7 Depth carriage ==")
d4 = (CAP / "understand-depth4.txt").read_text()
check("depth4 PI-2 declares 4-segment chain in declared order",
      "PI-2 lens chain: chain lens-governance → lens-operational → lens-preservation → lens-discovery" in d4)
for arm in ARMS:
    if arm == "dv3-structure/depth4":
        continue
    check("depth4 distinct from " + arm + " (proposal)",
          allp["dv3-structure/depth4"]["proposal"] != allp[arm]["proposal"])

print("== R8 Syn/Reg/Lat postures ==")
lat = (CAP / "understand-lattice.txt").read_text()
syn = (CAP / "understand-synaptic.txt").read_text()
reg = (CAP / "understand-registry.txt").read_text()
check("lattice: lens-lattice:assertion universal carriage present", lat.count("lens-lattice:assertion") >= 14,
      f"count={lat.count('lens-lattice:assertion')}")
check("synaptic: absence disclosures present", "absence" in syn.lower() or "no match" in syn.lower()
      or "did not match" in syn.lower())
check("registry: absence disclosures present", "absence" in reg.lower() or "no match" in reg.lower()
      or "did not match" in reg.lower())

print("== R9 Descriptor binding ==")
for arm, des_id in ARMS.items():
    dfile = DES / f"{des_id}.yaml"
    check(f"{arm}: journal Descriptor Identity == {des_id} and descriptor file exists",
          allp[arm]["descriptor"] == des_id and dfile.exists())

print()
if failures:
    print(f"VERIFICATION FAILED: {len(failures)} failing checks")
    for f in failures:
        print("  -", f)
    sys.exit(1)
print("VERIFICATION PASSED: all RL3-D2 evidence checks of record re-derived from persisted evidence")
