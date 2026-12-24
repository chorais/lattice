# Lattice — Developer Build & Run Guide

This guide is the developer-reproduction deliverable of
**AUTHORITY-ECOS-F-15-LRV-BUILD-REALISATION-01** (BR-D4). It exists so a
competent third-party developer can clone, build, test, run and verify the
Lattice runtime — including the `lrv` validation harness — without any
programme-historic knowledge (BR-4; AC-BR-6).

## 1. Prerequisites

- Go (the module declares `go 1.26.0`)
- `git`
- For live-provider execution only: an Ollama-compatible HTTP endpoint
  reachable from this machine. The deterministic default requires nothing
  beyond Go.

## 2. Clone & Build

```sh
git clone https://github.com/chorais/lattice
cd lattice
make build        # compiles every command into bin/
make lrv          # builds the lrv validation harness at the repository root
```

`make build` produces one binary per command under `bin/`. `make lrv`
produces `./lrv`, the Lattice Realisation Validation harness — a first-class
build output of this repository, not a test-only artefact (BR-1).

## 3. Test & Verify

```sh
make test         # go test ./... — the full suite
make verify       # go vet ./... + an echo-provider smoke run of the harness
make clean        # removes bin/ and root-level binaries
```

`make verify` executes the deterministic echo provider over the `EX-SUN`
descriptor and writes the resulting journal to a fresh temporary directory.
It never touches an accepted estate.

## 4. Run

### Deterministic execution (default posture)

```sh
./lrv -descriptor tests/descriptors/EX-SUN.yaml -journal-out journal.yaml
```

The default provider is `echo` — the deterministic provider of record, at
effective temperature 0. Every accepted estate in this repository's
verification history was produced by this path or by the governed live path
below, and every journal is a self-verifying replay artefact.

### Multi-perspective execution

```sh
./lrv -descriptor tests/descriptors/EX-SUN.yaml -multi-perspective \
      -journal-out journal.yaml
```

### Live-provider execution (governed)

```sh
./lrv -provider llm -descriptor tests/descriptors/EX-SUN.yaml \
      -journal-out journal.yaml -llm-salt <declared-salt>
```

The live transport requires a descriptor of record (its declared quotations
are bound from descriptor evidence) and a declared execution salt. Recovery
is bounded: at most three declared attempts (the first and two recovery
attempts), first gate-passing attempt accepted, every capture preserved.

**Replay doctrine of record (RB-PC-1 §7):** replay means *validate the
captured estate*, never *regenerate understanding*. Re-running `lrv`
produces a new estate; it does not reproduce a prior one. Accepted estates
are write-once evidence.

## 5. Runtime Configuration Surface (BR-2)

Every operational parameter of the live transport is a declared
configuration value. Resolution precedence is **flag > environment > built-in
default**; an invocation that sets nothing reproduces the historical posture
exactly. The parameters exist to remove hidden operational dependencies
(BR-2), not to change defaults.

| Parameter | Flag | Environment | Default of record |
|---|---|---|---|
| Endpoint | `-llm-endpoint` | `WS_D_LLM_ENDPOINT` | none — required; undeclared endpoint configuration fails closed (ECOS-F:18 F18-1 R-1 corrective disposition: the historical hard-coded LAN-IP default egress is retired) |
| Model | `-llm-model` | `WS_D_LLM_MODEL` | `gemma4:26b` |
| Context window | `-llm-num-ctx` | `LATTICE_TEST_LLM_NUM_CTX` | `8192` |
| Generation limit | `-llm-num-predict` | `LATTICE_TEST_LLM_NUM_PREDICT` | `2048` |
| Recovery attempts | `-llm-max-attempts` | — | `3` |
| Execution salt | `-llm-salt` | — | minted per attempt |

### Disclosed defaults and constraints

- The **endpoint default** is the historical WS-D operator LAN address. It is
  disclosed here deliberately: it is a default of record, not a secret, and
  live execution against a different endpoint must declare it (BR-2 requires
  no *hidden* operational dependency).
- The **model set is closed** (ADDENDUM-05 authorisation discipline):
  `gemma4:26b`, `gemma4:12b`, `gpt-oss:latest`. A model outside this set is
  refused by typed ET-1 error from either the flag or the environment. This
  is governance of record, not configuration.
- The **recovery attempt bound is governed** (POSTURE-REVIEW-01 PR-5): at
  most 3. `-llm-max-attempts` may tighten the bound (1..3) for faster
  iteration; exceeding 3 is refused.
- **Temperature is always 0.** The live transport performs deterministic,
  declared-input perturbation only: the execution salt varies the prompt's
  `EXECUTION SALT` line, never the sampler. Salt is recovery input, not
  semantic selection.
- Invalid values from any source are typed refusals — nothing is ever
  silently defaulted.

### Echo runs consume no transport configuration

The five `-llm-*` transport flags and `-llm-salt` apply only to
`-provider llm`. Declaring one on an echo run is refused rather than
silently ignored: configuration that has no effect must not pass unnoticed.

## 6. Third-Party Validation

A developer with no programme knowledge can, using only this repository:

1. `make build && make test && make verify` — build, test and smoke-verify
   (AC-BR-1).
2. Run the deterministic harness over any descriptor in `tests/descriptors/`
   and read the resulting journal.
3. Configure a reachable live endpoint entirely through flags, with every
   default disclosed above (AC-BR-2..5).
4. Re-run the same echo invocation with a fixed `-executed-at` and observe
   byte-identical journals — the digest posture is deterministic
   (`-executed-at` is never digested).

Accepted estates under `tests/results/` are historical evidence of record:
replay them by verification (journal digest validation), never by
regeneration.
