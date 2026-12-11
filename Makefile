# Lattice — canonical build entry point (AUTHORITY-ECOS-F-15-LRV-BUILD-REALISATION-01 BR-3).
#
# A third-party developer workflow is: clone, `make build`, `make test`,
# `make verify`, `make lrv`, run. See docs/developer-build-guide.md for the
# full reproduction guide, the runtime configuration surface (BR-2) and the
# governance posture of the live transport (closed model set, execution salt,
# bounded recovery).
#
# Runtime doctrine of record: replay means "validate captured estate", never
# "regenerate understanding" (RB-PC-1 §7). Nothing in this Makefile touches
# an accepted estate; every smoke run writes to a fresh temporary directory.

GO ?= go

CMDS := absencecheck behaviourgen certify conformance fidelitycheck \
        lattice lifecycle reeval registergen restartcheck understanding

.PHONY: all build lrv tools test verify evidence-synthesis evidence-dereference evidence-synaptic clean $(CMDS)

all: build

build: ## compile every command into bin/
	@mkdir -p bin
	$(GO) build -o bin/ ./cmd/...

tools: $(CMDS) ## build every command as a root-level binary
$(CMDS):
	$(GO) build -o $@ ./cmd/$@

lrv: ## build the lrv validation harness binary at the repository root
	$(GO) build -o lrv ./cmd/lrv

test: ## run the full test suite
	$(GO) test ./...

verify: ## vet the module, then execute an echo-provider smoke run of the lrv harness
	$(GO) vet ./...
	$(GO) build -o lrv ./cmd/lrv
	@tmp=$$(mktemp -d); \
	if ./lrv -provider echo -descriptor tests/descriptors/EX-SUN.yaml \
	     -journal-out "$$tmp/journal.yaml" > "$$tmp/run.out" 2>&1; then \
	  echo "verify: echo-provider smoke run OK — journal at $$tmp/journal.yaml"; \
	else \
	  echo "verify: smoke run FAILED"; cat "$$tmp/run.out"; exit 1; \
	fi

evidence-synthesis: ## build the SYN battery binary and run the Synthesis Service executable-evidence battery (IMPLEMENTATION-03)
	$(GO) build -o /tmp/syn-lattice ./cmd/lattice
	sh scripts-syn/build-estate.sh
	sh scripts-syn/exercise.sh

evidence-dereference: ## build the D04 battery binary and run the Evidence Dereference battery, echo leg (IMPLEMENTATION-04 + ADDENDUM-01/02)
	$(GO) build -o /tmp/d04-lattice ./cmd/lattice
	sh scripts-d04/battery.sh

evidence-synaptic: ## build the Synaptic battery binary and run the Relationship Stewardship battery (IMPLEMENTATION-05 + A1)
	$(GO) build -o /tmp/synaptic-lattice ./cmd/lattice
	sh scripts-synaptic/build-estate.sh
	sh scripts-synaptic/exercise.sh

clean: ## remove built binaries and the bin/ directory
	rm -rf bin
	rm -f $(CMDS) lrv
