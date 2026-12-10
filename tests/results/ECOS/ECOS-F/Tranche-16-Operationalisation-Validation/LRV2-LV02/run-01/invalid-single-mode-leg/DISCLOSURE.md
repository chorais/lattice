# INVALID LEG DISCLOSURE — LRV2-LV02 run-01 single-mode live corpus

Status: QUARANTINED — not evidence of lens influence; retained as disclosed
evidence of a harness-invocation defect (stop-condition philosophy: "those
outcomes become evidence; they are not to be hidden").

## What this leg was

46 live LLM arms (provider `ollama`, endpoint `http://192.168.68.86:11434`,
model `gemma4:12b`, salt `EXECUTION-SALT-LV02-2026-12-10`) executed
2026-12-10 under the LENS-VALIDATION-02 corpus design (21 stewardship,
8 contested, 2 conflict-govop, 15 real-world). All runs exited clean,
11 replay entries, live recovery accepted attempt 1, stderr empty —
the runs succeeded as *runs*, but are invalid as lens-influence evidence.

## Defect of record

Every lens arm's prompt capture is byte-identical to the no-lens baseline
arm's prompt (`stewardship/s-gov` vs `stewardship/s-none` prompt.txt:
byte-identical, `diff` exit 0). Neither prompt contains the perspective or
lens conditioning block at all (no `PI-1 Declared perspective`, no
`LV-1 Lens vocabulary carriage`, no `LV-2 Lens conditioning carriage`).

Root cause (verified in `cmd/lrv/main.go` ~line 874): the `Conditioning`
value is only constructed when `cfg.perspectiveName != ""`, and
`perspectiveName` is assigned at exactly one site (line 487) — inside
`runMultiPerspective`, i.e. only when `-multi-perspective` is passed. The
quarantined leg invoked `/tmp/lrv-lv02` in single-run descriptor-driven
mode (base `-journal-out …/journal-lens-observer.yaml`), which never sets
`perspectiveName`, so `conditioning == nil` and the provider rendered no
PI-1..PI-5 / LV-1 / LV-2 block. Descriptor-declared `lenses` were still
recorded (J-6 Lens Chain, `lens.ResolveVocabulary` at binding) but never
entered the rendered prompt.

Ruled out as causes: descriptor YAML shape (the blank line after
`lenses:` parses fine — `lensIDs = desc.Lenses` and the J-6 chain was
recorded); lens vocabulary table coverage (all required families present);
endpoint/model availability (`gemma4:12b` confirmed present; note the
Authority direction named `gemma:12b`, which does not exist at the
endpoint — model of record is `gemma4:12b`, matching the RL2 llv
precedent; reconciliation disclosed in the session log).

## Corrected invocation of record

Mirrors the RL2 llv precedent (`RL2-D5-live-lens-validation-evidence.md`
§3): `-multi-perspective` with a base journal path — the multiplexing
bridge sets `perspectiveName` from the descriptor's declared perspective
(`lens-observer`), which constructs the conditioning and renders the
LV-1/LV-2 carriage into the live prompt. Artefact pair per arm becomes
`journal-lens-observer.yaml` + `journal-perspectives.yaml` + captures dir,
byte-shape-identical to the accepted RL2 llv corpus.

The re-run needs NO code change — invocation fix only. Lattice HEAD stays
`c071e980`; G-11/G-12 unbroken.

## Disposition of the quarantined material

Retained verbatim under the original relative paths (e.g.
`stewardship/s-gov/…`). Nothing deleted. The re-run corpus occupies the
original (now-cleared) arm paths as fresh write-once evidence.
