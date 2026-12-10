// Command lattice-exchange is the Model-1 knowledge exchange fabric CLI
// (LRV2 P2 realisation of WSF-D7-OD1): one participant exports a contract
// class through the Layer A authority-trust gate into a write-once
// filesystem exchange point; another participant imports from it with
// receiver-side gate evaluation, provenance extension and governance
// recording.
//
// Export (participant A):
//
//	go run ./cmd/lattice-exchange -mode export -provider postgres -root <db> \
//	  -class FA-ASSERTION -exchange-point <dir> -steward <name> -agreement <ref>
//
// Import (participant B):
//
//	go run ./cmd/lattice-exchange -mode import -provider filesystem -root <loc> \
//	  -exchange-point <dir> -steward <name> -agreement <ref> -report <path>
//
// Provider notes: -root is the storage root for filesystem and sqlite, the
// database name for postgres (the database must already exist; scenario
// drivers provision it) unless -pg-dsn supplies a full DSN.
//
// Exit status: 0 when the run completed, including runs whose entries were
// refused — refusals are recorded evidence, not failures of the command.
// 1 on hard failure (store unavailable, manifest unreadable, write-once
// collision).
package main

import (
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"

	"github.com/chorais/lattice/internal/exchange"
	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/store/postgres"
)

func main() {
	mode := flag.String("mode", "", "export or import (required)")
	provider := flag.String("provider", "filesystem", "filesystem, sqlite or postgres")
	root := flag.String("root", "", "storage root (filesystem/sqlite) or database name (postgres)")
	pgDSN := flag.String("pg-dsn", "", "postgres DSN (overrides -root for postgres)")
	class := flag.String("class", "", "contract class to export")
	point := flag.String("exchange-point", "", "exchange point directory (required)")
	steward := flag.String("steward", "", "participant steward name (required)")
	agreement := flag.String("agreement", "", "agreement reference (required)")
	replay := flag.String("replay-reference", "", "export replay reference (defaults to manifest locator)")
	report := flag.String("report", "", "report path (import; write-once, defaults to <point>/import-report.yaml)")
	flag.Parse()

	if err := run(runConfig{
		mode: *mode, provider: *provider, root: *root, pgDSN: *pgDSN,
		class: *class, point: *point, steward: *steward, agreement: *agreement,
		replay: *replay, report: *report,
	}); err != nil {
		fmt.Fprintln(os.Stderr, "lattice-exchange:", err)
		os.Exit(1)
	}
}

type runConfig struct {
	mode, provider, root, pgDSN string
	class, point                string
	steward, agreement          string
	replay, report              string
}

func run(cfg runConfig) error {
	if cfg.mode != "export" && cfg.mode != "import" {
		return errors.New("-mode must be export or import")
	}
	if cfg.point == "" || cfg.steward == "" || cfg.agreement == "" {
		return errors.New("-exchange-point, -steward and -agreement are required")
	}
	rt, err := openStore(cfg)
	if err != nil {
		return err
	}
	defer rt.Close()
	st := rt.Store()

	switch cfg.mode {
	case "export":
		if cfg.class == "" {
			return errors.New("export requires -class")
		}
		manifest, err := exchange.Export(exchange.ExportOptions{
			Store:           st,
			Class:           cfg.class,
			ExchangePoint:   cfg.point,
			Steward:         cfg.steward,
			Agreement:       cfg.agreement,
			ReplayReference: cfg.replay,
		})
		if err != nil {
			return err
		}
		fmt.Printf("export complete: %d exported, %d refused, manifest %s/manifest.yaml\n",
			len(manifest.Exported), len(manifest.Refused), cfg.point)
		for _, r := range manifest.Refused {
			fmt.Printf("refused %s/%s (%s %s/%s): %s\n",
				r.ArtefactClass, r.ArtefactID, r.Reason, r.FailureClass, r.ElementID, r.Detail)
		}
		return nil

	default: // import
		res, err := exchange.Import(exchange.ImportOptions{
			Store:         st,
			ExchangePoint: cfg.point,
			Steward:       cfg.steward,
			Agreement:     cfg.agreement,
			Report:        cfg.report,
		})
		if err != nil {
			return err
		}
		accepted := 0
		for _, e := range res.Entries {
			if e.Outcome == "accepted" {
				accepted++
			}
		}
		fmt.Printf("import complete: %d accepted, %d refused of %d entries (agreement matched: %t)\n",
			accepted, len(res.Entries)-accepted, len(res.Entries), res.AgreementMatched)
		for _, e := range res.Entries {
			if e.Outcome == "accepted" {
				fmt.Printf("accepted %s: artefact %s, lineage %s, governance %s\n",
					e.Record, e.PersistedRef, shortDigest(e.LineageContinuation), e.GovernanceRecord)
			} else {
				fmt.Printf("refused %s (%s %s/%s): %s\n",
					e.Record, e.Reason, e.FailureClass, e.ElementID, e.Detail)
			}
		}
		return nil
	}
}

func shortDigest(d string) string {
	if len(d) > 12 {
		return d[:12]
	}
	return d
}

// openStore opens the declared certified provider through the invocation
// substrate, which gates on the declared enumeration capability (fail
// closed). For postgres, -pg-dsn wins; otherwise -root names a database
// appended to the base DSN (the database must already exist).
func openStore(cfg runConfig) (*invocation.Runtime, error) {
	spec := invocation.ProviderSpec{Name: cfg.provider}
	switch cfg.provider {
	case "filesystem", "sqlite":
		if cfg.root == "" {
			return nil, fmt.Errorf("%s provider requires -root", cfg.provider)
		}
		spec.Location = cfg.root
	case "postgres":
		dsn := cfg.pgDSN
		if dsn == "" {
			if cfg.root == "" {
				return nil, errors.New("postgres provider requires -pg-dsn or -root (database name)")
			}
			u, err := url.Parse(postgres.BaseDSN())
			if err != nil {
				return nil, fmt.Errorf("postgres base DSN: %w", err)
			}
			u.Path = "/" + cfg.root
			dsn = u.String()
		}
		spec.Location = dsn
	default:
		return nil, fmt.Errorf("unknown provider %q", cfg.provider)
	}
	return invocation.Open(spec)
}
