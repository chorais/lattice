// Command restartcheck is the ECOS-F:2:5 CA-1 restart / re-read validation
// CLI. Each invocation is a separate OS process, so driving the two phases
// through this command honours the Terminate Process step of the defined
// validation chain as a fact of the evidence (ECOS-F:2:5 AC25):
//
//	# phase 1 — one process: persist positives, close provider, write manifest
//	go run ./cmd/restartcheck -provider filesystem -phase persist -storage /tmp/lattice-restart-filesystem -manifest /tmp/lattice-restart-filesystem/manifest.yaml
//
//	# phase 2 — a new process: reopen storage, re-read, revalidate, report
//	go run ./cmd/restartcheck -provider filesystem -phase verify -manifest /tmp/lattice-restart-filesystem/manifest.yaml -report report.yaml
//
//	# cross-provider equivalence (D-5) over the per-provider reports
//	go run ./cmd/restartcheck -phase compare -reports filesystem.yaml,sqlite.yaml,postgres.yaml -report cross.yaml
//
// ECOS-F:6:1 adds the enumeration restart surface additively (same
// Terminate Process discipline, separate processes):
//
//	go run ./cmd/restartcheck -provider filesystem -phase persist -storage /tmp/lattice-restart-filesystem -manifest /tmp/lattice-restart-filesystem/manifest.yaml
//	go run ./cmd/restartcheck -provider filesystem -phase enumerate-verify -manifest /tmp/lattice-restart-filesystem/manifest.yaml -report enum-filesystem.yaml
//	go run ./cmd/restartcheck -phase enumerate-compare -reports enum-filesystem.yaml,enum-sqlite.yaml,enum-postgres.yaml -report enum-cross.yaml
//
// enumerate-verify is read-only: for postgres it does NOT dispose the
// certification database — disposal remains the verify phase's discipline,
// so run verify after enumerate-verify in the postgres chain.
//
// ECOS-F:6:2 adds the discovery restart surface additively (same Terminate
// Process discipline, separate processes):
//
//	go run ./cmd/restartcheck -provider P -phase persist -storage ROOT -manifest ROOT/manifest.yaml
//	go run ./cmd/restartcheck -provider P -phase discovery-persist -manifest ROOT/manifest.yaml -dmanifest ROOT/dmanifest.yaml
//	go run ./cmd/restartcheck -provider P -phase discovery-verify -manifest ROOT/manifest.yaml -dmanifest ROOT/dmanifest.yaml -report disc-P.yaml
//	go run ./cmd/restartcheck -phase discovery-compare -reports disc-fs.yaml,disc-sqlite.yaml,disc-postgres.yaml -report disc-cross.yaml
//	go run ./cmd/restartcheck -provider P -phase verify -manifest ROOT/manifest.yaml -report report.yaml   (disposes postgres)
//
// discovery-verify persists reproduction discovery records, so it is
// population-mutating: enumerate-verify must not follow it in the chain
// (the enumeration manifest expectation is exact). The chain order above is
// authoritative: persist → (enumerate-verify) → discovery-persist →
// discovery-verify → verify.
//
// ECOS-F:6:3 adds the query restart surface additively (same Terminate
// Process discipline, separate processes):
//
//	go run ./cmd/restartcheck -provider P -phase persist -storage ROOT -manifest ROOT/manifest.yaml
//	go run ./cmd/restartcheck -provider P -phase query-persist -manifest ROOT/manifest.yaml -qmanifest ROOT/qmanifest.yaml
//	go run ./cmd/restartcheck -provider P -phase query-verify -manifest ROOT/manifest.yaml -qmanifest ROOT/qmanifest.yaml -report qry-P.yaml
//	go run ./cmd/restartcheck -phase query-compare -reports qry-fs.yaml,qry-sqlite.yaml,qry-postgres.yaml -report qry-cross.yaml
//	go run ./cmd/restartcheck -provider P -phase verify -manifest ROOT/manifest.yaml -report report.yaml   (disposes postgres)
//
// query-persist and query-verify are read-only over the corpus (query
// persists no record) and never dispose postgres: run verify after
// query-verify in the postgres chain. Because they are non-mutating, they
// may follow discovery-verify in the chain without disturbing its
// population expectations. The full chain order: persist →
// (enumerate-verify) → discovery-persist → discovery-verify →
// query-persist → query-verify → verify.
//
// ECOS-F:7:2 adds the determination restart surface additively (same
// Terminate Process discipline, separate processes):
//
//	go run ./cmd/restartcheck -provider P -phase persist -storage ROOT -manifest ROOT/manifest.yaml
//	go run ./cmd/restartcheck -provider P -phase determination-persist -manifest ROOT/manifest.yaml -detmanifest ROOT/detmanifest.yaml
//	go run ./cmd/restartcheck -provider P -phase determination-verify -manifest ROOT/manifest.yaml -detmanifest ROOT/detmanifest.yaml -report det-P.yaml
//	go run ./cmd/restartcheck -phase determination-compare -reports det-fs.yaml,det-sqlite.yaml,det-postgres.yaml -report det-cross.yaml
//	go run ./cmd/restartcheck -provider P -phase verify -manifest ROOT/manifest.yaml -report report.yaml   (disposes postgres)
//
// determination-persist seeds the determination population and executes the
// canonical propose and determine requests; determination-verify persists
// reproduction candidate and governance records, so it is population-
// mutating, and never disposes postgres. Because it mutates the record
// population it must precede the query phases (which record their manifest
// expectations over the final population) and always precede verify. The
// full chain order: persist → (enumerate-verify) → discovery-persist →
// discovery-verify → determination-persist → determination-verify →
// query-persist → query-verify → verify.
//
// ECOS-F:7:3 adds the foundation restart surface additively (same Terminate
// Process discipline, separate processes):
//
//	go run ./cmd/restartcheck -provider P -phase persist -storage ROOT -manifest ROOT/manifest.yaml
//	go run ./cmd/restartcheck -provider P -phase determination-persist -manifest ROOT/manifest.yaml -detmanifest ROOT/detmanifest.yaml
//	go run ./cmd/restartcheck -provider P -phase determination-verify -manifest ROOT/manifest.yaml -detmanifest ROOT/detmanifest.yaml -report det-P.yaml
//	go run ./cmd/restartcheck -provider P -phase foundation-persist -manifest ROOT/manifest.yaml -fmanifest ROOT/fmanifest.yaml
//	go run ./cmd/restartcheck -provider P -phase foundation-verify -manifest ROOT/manifest.yaml -fmanifest ROOT/fmanifest.yaml -report fnd-P.yaml
//	go run ./cmd/restartcheck -phase foundation-compare -reports fnd-fs.yaml,fnd-sqlite.yaml,fnd-postgres.yaml -report fnd-cross.yaml
//	go run ./cmd/restartcheck -provider P -phase query-persist -manifest ROOT/manifest.yaml -qmanifest ROOT/qmanifest.yaml
//	go run ./cmd/restartcheck -provider P -phase query-verify -manifest ROOT/manifest.yaml -qmanifest ROOT/qmanifest.yaml -report qry-P.yaml
//	go run ./cmd/restartcheck -provider P -phase verify -manifest ROOT/manifest.yaml -report report.yaml   (disposes postgres)
//
// foundation-persist seeds nothing: it consumes the determination
// population the determination phases left behind (re-seeding it would
// collide fail-closed at the record identity), so it must follow
// determination-verify. foundation-verify persists reproduction trigger-
// event records, so it is population-mutating, and never disposes postgres:
// it must precede the query phases (which record their manifest
// expectations over the final population) and always precede verify. The
// full chain order: persist → (enumerate-verify) → discovery-persist →
// discovery-verify → determination-persist → determination-verify →
// foundation-persist → foundation-verify → query-persist → query-verify →
// verify.
//
// For postgres, the persist phase provisions a provider-owned certification
// database on the maintenance server (postgres.BaseDSN, overridable with
// -pg-dsn or LATTICE_PG_BASE_DSN); the verify phase reuses it via the
// manifest and disposes it after the report is assembled.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/chorais/lattice/internal/harness"
	"github.com/chorais/lattice/internal/restart"
	"github.com/chorais/lattice/internal/store/postgres"

	"gopkg.in/yaml.v3"
)

func main() {
	provider := flag.String("provider", "filesystem", "certified provider to exercise (filesystem, sqlite, postgres)")
	phase := flag.String("phase", "", "validation phase: persist, verify, compare, enumerate-verify, enumerate-compare, discovery-persist, discovery-verify, discovery-compare, query-persist, query-verify, query-compare, determination-persist, determination-verify, determination-compare, foundation-persist, foundation-verify or foundation-compare")
	storage := flag.String("storage", "", "persist phase: durable storage root reused by the verify phase")
	manifestPath := flag.String("manifest", "", "persist phase: write the manifest to this path; verify phase: read it from here")
	reportPath := flag.String("report", "", "verify phase: write the RestartReport to this path; compare phase: write the CrossReport to this path")
	dmanifestPath := flag.String("dmanifest", "", "discovery-persist phase: write the discovery manifest to this path; discovery-verify phase: read it from here")
	qmanifestPath := flag.String("qmanifest", "", "query-persist phase: write the query manifest to this path; query-verify phase: read it from here")
	detmanifestPath := flag.String("detmanifest", "", "determination-persist phase: write the determination manifest to this path; determination-verify phase: read it from here")
	fmanifestPath := flag.String("fmanifest", "", "foundation-persist phase: write the foundation manifest to this path; foundation-verify phase: read it from here")
	reports := flag.String("reports", "", "compare phase: comma-separated per-provider report paths")
	pgDSN := flag.String("pg-dsn", "", "postgres maintenance DSN override (default: LATTICE_PG_BASE_DSN or the provider default)")
	flag.Parse()

	if *phase == "" {
		usageExit("no -phase given (persist, verify or compare)")
	}

	// This file lives at cmd/restartcheck/main.go; the repository root is
	// three directories up.
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		fatal("RESTARTCHECK: FAIL", "cannot resolve repository root")
	}
	repoRoot := filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))

	corpus := harness.Corpus{
		FixturesDir: filepath.Join(repoRoot, "tests", "fixtures", "generated"),
		IndexPath:   filepath.Join(repoRoot, "tests", "fixtures", "generated", "index_gen.yaml"),
	}

	baseDSN := postgres.BaseDSN()
	if *pgDSN != "" {
		baseDSN = *pgDSN
	}

	switch *phase {
	case "persist":
		persistPhase(*provider, *storage, *manifestPath, baseDSN, corpus)
	case "verify":
		verifyPhase(*manifestPath, *reportPath, baseDSN, corpus)
	case "compare":
		comparePhase(*reports, *reportPath)
	case "enumerate-verify":
		enumerateVerifyPhase(*manifestPath, *reportPath, baseDSN)
	case "enumerate-compare":
		enumerateComparePhase(*reports, *reportPath)
	case "discovery-persist":
		discoveryPersistPhase(*manifestPath, *dmanifestPath, baseDSN)
	case "discovery-verify":
		discoveryVerifyPhase(*manifestPath, *dmanifestPath, *reportPath, baseDSN)
	case "discovery-compare":
		discoveryComparePhase(*reports, *reportPath)
	case "query-persist":
		queryPersistPhase(*manifestPath, *qmanifestPath, baseDSN)
	case "query-verify":
		queryVerifyPhase(*manifestPath, *qmanifestPath, *reportPath, baseDSN)
	case "query-compare":
		queryComparePhase(*reports, *reportPath)
	case "determination-persist":
		determinationPersistPhase(*manifestPath, *detmanifestPath, baseDSN)
	case "determination-verify":
		determinationVerifyPhase(*manifestPath, *detmanifestPath, *reportPath, baseDSN)
	case "determination-compare":
		determinationComparePhase(*reports, *reportPath)
	case "foundation-persist":
		foundationPersistPhase(*manifestPath, *fmanifestPath, baseDSN)
	case "foundation-verify":
		foundationVerifyPhase(*manifestPath, *fmanifestPath, *reportPath, baseDSN)
	case "foundation-compare":
		foundationComparePhase(*reports, *reportPath)
	default:
		usageExit(fmt.Sprintf("unknown -phase %q (persist, verify, compare, enumerate-verify, enumerate-compare, discovery-persist, discovery-verify, discovery-compare, query-persist, query-verify, query-compare, determination-persist, determination-verify, determination-compare, foundation-persist, foundation-verify or foundation-compare)", *phase))
	}
}

// persistPhase runs the first half of the validation chain in this process
// and hands durable state to a future process via the manifest.
func persistPhase(provider, storage, manifestPath, baseDSN string, corpus harness.Corpus) {
	if strings.TrimSpace(storage) == "" {
		usageExit("persist phase requires -storage (durable storage root reused by the verify phase)")
	}
	if manifestPath == "" {
		usageExit("persist phase requires -manifest (handoff between the two processes)")
	}
	m, err := restart.PersistPhase(corpus, provider, storage, baseDSN)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (persist phase)", err.Error())
	}
	writeYAML(manifestPath, m, "RESTARTCHECK: FAIL (manifest write)")
	fmt.Printf("PROVIDER: %s\n", m.Provider)
	fmt.Printf("STORAGE: %s\n", m.Storage)
	for _, p := range m.Positives {
		fmt.Printf("  persisted %-36s %s/%s sha256=%s\n", p.File, p.Class, p.ID, p.SHA256[:16])
	}
	fmt.Printf("PERSIST: complete — terminate this process; verify in a new process with -manifest %s\n", manifestPath)
}

// verifyPhase is a new process: it reopens the storage a previous process
// left behind and measures the after-restart surface.
func verifyPhase(manifestPath, reportPath, baseDSN string, corpus harness.Corpus) {
	if manifestPath == "" {
		usageExit("verify phase requires -manifest (written by the persist phase process)")
	}
	var m restart.Manifest
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (manifest read)", err.Error())
	}
	if err := yaml.Unmarshal(data, &m); err != nil {
		fatal("RESTARTCHECK: FAIL (manifest decode)", err.Error())
	}
	report, err := restart.VerifyPhase(corpus, m, baseDSN)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (verify phase execution)", err.Error())
	}
	printReport(report)
	if reportPath != "" {
		writeYAML(reportPath, report, "RESTARTCHECK: FAIL (report write)")
	}
	if !report.Pass {
		os.Exit(1)
	}
}

// comparePhase measures cross-provider restart equivalence over the
// per-provider reports (deliverable D-5).
func comparePhase(reports, reportPath string) {
	if strings.TrimSpace(reports) == "" {
		usageExit("compare phase requires -reports (comma-separated per-provider report paths)")
	}
	var rs []restart.Report
	for _, path := range strings.Split(reports, ",") {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			fatal("RESTARTCHECK: FAIL (report read)", err.Error())
		}
		var r restart.Report
		if err := yaml.Unmarshal(data, &r); err != nil {
			fatal("RESTARTCHECK: FAIL (report decode: "+path+")", err.Error())
		}
		rs = append(rs, r)
	}
	cross, err := restart.Compare(rs)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (compare execution)", err.Error())
	}
	fmt.Println("PROVIDERS:")
	for _, p := range cross.Providers {
		fmt.Printf("  %s\n", p)
	}
	for _, c := range cross.Comparisons {
		v := "DIVERGENT"
		if c.Agree {
			v = "AGREE"
		}
		fmt.Printf("  %-12s vs %-12s %s — %s\n", c.A, c.B, v, c.Detail)
	}
	if cross.Pass {
		fmt.Println("RESTART EQUIVALENCE: PASS")
	} else {
		fmt.Println("RESTART EQUIVALENCE: FAIL")
	}
	if reportPath != "" {
		writeYAML(reportPath, cross, "RESTARTCHECK: FAIL (cross report write)")
	}
	if !cross.Pass {
		os.Exit(1)
	}
}

// enumerateVerifyPhase is a new process: it reopens the storage a persist
// phase process left behind and measures the enumeration restart surface
// (ECOS-F:6:1 T-12..T-14). Read-only: it never disposes postgres storage.
func enumerateVerifyPhase(manifestPath, reportPath, baseDSN string) {
	if manifestPath == "" {
		usageExit("enumerate-verify phase requires -manifest (written by the persist phase process)")
	}
	var m restart.Manifest
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (manifest read)", err.Error())
	}
	if err := yaml.Unmarshal(data, &m); err != nil {
		fatal("RESTARTCHECK: FAIL (manifest decode)", err.Error())
	}
	report, err := restart.EnumerateVerifyPhase(m, baseDSN)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (enumerate-verify phase execution)", err.Error())
	}
	printEnumerationReport(report)
	if reportPath != "" {
		writeYAML(reportPath, report, "RESTARTCHECK: FAIL (report write)")
	}
	if !report.Pass {
		os.Exit(1)
	}
}

// enumerateComparePhase measures cross-provider enumeration restart
// equivalence over the per-provider enumeration reports (ECOS-F:6:1 T-15).
func enumerateComparePhase(reports, reportPath string) {
	if strings.TrimSpace(reports) == "" {
		usageExit("enumerate-compare phase requires -reports (comma-separated per-provider enumeration report paths)")
	}
	var rs []restart.EnumerationReport
	for _, path := range strings.Split(reports, ",") {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			fatal("RESTARTCHECK: FAIL (report read)", err.Error())
		}
		var r restart.EnumerationReport
		if err := yaml.Unmarshal(data, &r); err != nil {
			fatal("RESTARTCHECK: FAIL (report decode: "+path+")", err.Error())
		}
		rs = append(rs, r)
	}
	cross, err := restart.CompareEnumerationReports(rs)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (enumerate-compare execution)", err.Error())
	}
	fmt.Println("PROVIDERS:")
	for _, p := range cross.Providers {
		fmt.Printf("  %s\n", p)
	}
	for _, c := range cross.Comparisons {
		v := "DIVERGENT"
		if c.Agree {
			v = "AGREE"
		}
		fmt.Printf("  %-12s vs %-12s %s — %s\n", c.A, c.B, v, c.Detail)
	}
	if cross.Pass {
		fmt.Println("ENUMERATION RESTART EQUIVALENCE: PASS")
	} else {
		fmt.Println("ENUMERATION RESTART EQUIVALENCE: FAIL")
	}
	if reportPath != "" {
		writeYAML(reportPath, cross, "RESTARTCHECK: FAIL (cross report write)")
	}
	if !cross.Pass {
		os.Exit(1)
	}
}

// discoveryPersistPhase is a new process: it reopens the storage the record
// persist phase left behind and executes the canonical discovery requests,
// recording each outcome for a later, independent process (ECOS-F:6:2
// T-21..T-23). Read-only over the certification database: it never disposes
// postgres — disposal remains the verify phase's discipline.
func discoveryPersistPhase(manifestPath, dmanifestPath, baseDSN string) {
	if manifestPath == "" {
		usageExit("discovery-persist phase requires -manifest (written by the persist phase process)")
	}
	if dmanifestPath == "" {
		usageExit("discovery-persist phase requires -dmanifest (handoff to the discovery-verify process)")
	}
	var m restart.Manifest
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (manifest read)", err.Error())
	}
	if err := yaml.Unmarshal(data, &m); err != nil {
		fatal("RESTARTCHECK: FAIL (manifest decode)", err.Error())
	}
	dm, err := restart.DiscoveryPersistPhase(m, baseDSN)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (discovery-persist phase execution)", err.Error())
	}
	writeYAML(dmanifestPath, dm, "RESTARTCHECK: FAIL (discovery manifest write)")
	fmt.Printf("PROVIDER: %s\n", dm.Provider)
	for _, r := range dm.Requests {
		fmt.Printf("  recorded %-18s %s sha256=%s denied=%d results=%d\n",
			r.Request, r.RecordRef, r.RecordSHA256[:16], r.VisibilityDenied, r.Results)
	}
	fmt.Printf("DISCOVERY PERSIST: complete — terminate this process; verify in a new process with -dmanifest %s\n", dmanifestPath)
}

// discoveryVerifyPhase is a further new process: it reopens the durable
// storage and measures the discovery estate across the restart — record
// persistence, identity-collision posture, deterministic reproduction and
// the discovery-record enumeration. It persists reproduction records, so it
// is population-mutating, and it never disposes postgres: run verify after
// discovery-verify in the postgres chain.
func discoveryVerifyPhase(manifestPath, dmanifestPath, reportPath, baseDSN string) {
	if manifestPath == "" {
		usageExit("discovery-verify phase requires -manifest (written by the persist phase process)")
	}
	if dmanifestPath == "" {
		usageExit("discovery-verify phase requires -dmanifest (written by the discovery-persist phase process)")
	}
	var m restart.Manifest
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (manifest read)", err.Error())
	}
	if err := yaml.Unmarshal(data, &m); err != nil {
		fatal("RESTARTCHECK: FAIL (manifest decode)", err.Error())
	}
	var dm restart.DiscoveryManifest
	ddata, err := os.ReadFile(dmanifestPath)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (discovery manifest read)", err.Error())
	}
	if err := yaml.Unmarshal(ddata, &dm); err != nil {
		fatal("RESTARTCHECK: FAIL (discovery manifest decode)", err.Error())
	}
	report, err := restart.DiscoveryVerifyPhase(m, dm, baseDSN)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (discovery-verify phase execution)", err.Error())
	}
	printDiscoveryReport(report)
	if reportPath != "" {
		writeYAML(reportPath, report, "RESTARTCHECK: FAIL (report write)")
	}
	if !report.Pass {
		os.Exit(1)
	}
}

// discoveryComparePhase measures cross-provider discovery restart
// equivalence over the per-provider discovery reports (ECOS-F:6:2 T-24).
func discoveryComparePhase(reports, reportPath string) {
	if strings.TrimSpace(reports) == "" {
		usageExit("discovery-compare phase requires -reports (comma-separated per-provider discovery report paths)")
	}
	var rs []restart.DiscoveryReport
	for _, path := range strings.Split(reports, ",") {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			fatal("RESTARTCHECK: FAIL (report read)", err.Error())
		}
		var r restart.DiscoveryReport
		if err := yaml.Unmarshal(data, &r); err != nil {
			fatal("RESTARTCHECK: FAIL (report decode: "+path+")", err.Error())
		}
		rs = append(rs, r)
	}
	cross, err := restart.CompareDiscoveryReports(rs)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (discovery-compare execution)", err.Error())
	}
	fmt.Println("PROVIDERS:")
	for _, p := range cross.Providers {
		fmt.Printf("  %s\n", p)
	}
	for _, c := range cross.Comparisons {
		v := "DIVERGENT"
		if c.Agree {
			v = "AGREE"
		}
		fmt.Printf("  %-12s vs %-12s %s — %s\n", c.A, c.B, v, c.Detail)
	}
	if cross.Pass {
		fmt.Println("DISCOVERY RESTART EQUIVALENCE: PASS")
	} else {
		fmt.Println("DISCOVERY RESTART EQUIVALENCE: FAIL")
	}
	if reportPath != "" {
		writeYAML(reportPath, cross, "RESTARTCHECK: FAIL (cross report write)")
	}
	if !cross.Pass {
		os.Exit(1)
	}
}

func printDiscoveryReport(r restart.DiscoveryReport) {
	fmt.Printf("PROVIDER: %s\n", r.Provider)
	fmt.Printf("PROCESS RESTART: %s\n", r.ProcessRestart)
	fmt.Println("DISCOVERY REQUESTS:")
	for _, v := range r.Requests {
		fmt.Printf("  %-18s exists=%t retrieved=%t sha256_match=%t contract_valid=%t collision_fail_closed=%t reproduction_match=%t %s\n",
			v.Request, v.ExistsAfterRestart, v.Retrieved, v.SHA256Match, v.ContractValid, v.CollisionFailClosed, v.ReproductionMatch, passFail(v.Pass))
		if !v.Pass && v.Detail != "" {
			fmt.Printf("    detail: %s\n", v.Detail)
		}
	}
	fmt.Printf("DISCOVERY RECORDS: enumerated=%d expected=%d\n", r.DiscoveryRecordsEnumerated, r.DiscoveryRecordsExpected)
	if r.Pass {
		fmt.Println("DISCOVERY RESTART VALIDATION: PASS")
	} else {
		fmt.Printf("DISCOVERY RESTART VALIDATION: FAIL (failed=%d)\n", r.Failed)
	}
}

// queryPersistPhase is a separate process: it reopens the durable storage
// the persist phase left behind and executes the canonical query requests,
// recording each outcome and the observed class populations for a later,
// independent process (ECOS-F:6:3 T-28..T-30). Read-only over the corpus and
// the certification database: it never disposes postgres — disposal remains
// the verify phase's discipline.
func queryPersistPhase(manifestPath, qmanifestPath, baseDSN string) {
	if manifestPath == "" {
		usageExit("query-persist phase requires -manifest (written by the persist phase process)")
	}
	if qmanifestPath == "" {
		usageExit("query-persist phase requires -qmanifest (handoff to the query-verify process)")
	}
	var m restart.Manifest
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (manifest read)", err.Error())
	}
	if err := yaml.Unmarshal(data, &m); err != nil {
		fatal("RESTARTCHECK: FAIL (manifest decode)", err.Error())
	}
	qm, err := restart.QueryPersistPhase(m, baseDSN)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (query-persist phase execution)", err.Error())
	}
	writeYAML(qmanifestPath, qm, "RESTARTCHECK: FAIL (query manifest write)")
	fmt.Printf("PROVIDER: %s\n", qm.Provider)
	for _, r := range qm.Requests {
		fmt.Printf("  recorded %-16s query_sha256=%s as=%s count=%d evaluated=%d denied=%d\n",
			r.Request, r.QuerySHA256[:16], r.As, r.Count, r.VisibilityEvaluated, r.VisibilityDenied)
	}
	fmt.Printf("QUERY PERSIST: complete — terminate this process; verify in a new process with -qmanifest %s\n", qmanifestPath)
}

// queryVerifyPhase is a further new process: it reopens the durable storage
// and measures the query estate across the restart — byte-identical outcome
// reproduction (query outcomes are deterministic and query persists no
// record) and unchanged class populations (read-only semantics). It is
// read-only and never disposes postgres: run verify after query-verify in
// the postgres chain.
func queryVerifyPhase(manifestPath, qmanifestPath, reportPath, baseDSN string) {
	if manifestPath == "" {
		usageExit("query-verify phase requires -manifest (written by the persist phase process)")
	}
	if qmanifestPath == "" {
		usageExit("query-verify phase requires -qmanifest (written by the query-persist phase process)")
	}
	var m restart.Manifest
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (manifest read)", err.Error())
	}
	if err := yaml.Unmarshal(data, &m); err != nil {
		fatal("RESTARTCHECK: FAIL (manifest decode)", err.Error())
	}
	var qm restart.QueryManifest
	qdata, err := os.ReadFile(qmanifestPath)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (query manifest read)", err.Error())
	}
	if err := yaml.Unmarshal(qdata, &qm); err != nil {
		fatal("RESTARTCHECK: FAIL (query manifest decode)", err.Error())
	}
	report, err := restart.QueryVerifyPhase(m, qm, baseDSN)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (query-verify phase execution)", err.Error())
	}
	printQueryReport(report)
	if reportPath != "" {
		writeYAML(reportPath, report, "RESTARTCHECK: FAIL (report write)")
	}
	if !report.Pass {
		os.Exit(1)
	}
}

// queryComparePhase measures cross-provider query restart equivalence over
// the per-provider query reports (ECOS-F:6:3 T-31).
func queryComparePhase(reports, reportPath string) {
	if strings.TrimSpace(reports) == "" {
		usageExit("query-compare phase requires -reports (comma-separated per-provider query report paths)")
	}
	var rs []restart.QueryReport
	for _, path := range strings.Split(reports, ",") {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			fatal("RESTARTCHECK: FAIL (report read)", err.Error())
		}
		var r restart.QueryReport
		if err := yaml.Unmarshal(data, &r); err != nil {
			fatal("RESTARTCHECK: FAIL (report decode: "+path+")", err.Error())
		}
		rs = append(rs, r)
	}
	cross, err := restart.CompareQueryReports(rs)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (query-compare execution)", err.Error())
	}
	fmt.Println("PROVIDERS:")
	for _, p := range cross.Providers {
		fmt.Printf("  %s\n", p)
	}
	for _, c := range cross.Comparisons {
		v := "DIVERGENT"
		if c.Agree {
			v = "AGREE"
		}
		fmt.Printf("  %-12s vs %-12s %s — %s\n", c.A, c.B, v, c.Detail)
	}
	if cross.Pass {
		fmt.Println("QUERY RESTART EQUIVALENCE: PASS")
	} else {
		fmt.Println("QUERY RESTART EQUIVALENCE: FAIL")
	}
	if reportPath != "" {
		writeYAML(reportPath, cross, "RESTARTCHECK: FAIL (cross report write)")
	}
	if !cross.Pass {
		os.Exit(1)
	}
}

func printQueryReport(r restart.QueryReport) {
	fmt.Printf("PROVIDER: %s\n", r.Provider)
	fmt.Printf("PROCESS RESTART: %s\n", r.ProcessRestart)
	fmt.Println("QUERY REQUESTS:")
	for _, v := range r.Requests {
		fmt.Printf("  %-16s outcome_exists=%t byte_identical=%t populations_unchanged=%t %s\n",
			v.Request, v.OutcomeExists, v.ByteIdentical, v.PopulationsUnchanged, passFail(v.Pass))
		if !v.Pass && v.Detail != "" {
			fmt.Printf("    detail: %s\n", v.Detail)
		}
	}
	if r.Pass {
		fmt.Println("QUERY RESTART VALIDATION: PASS")
	} else {
		fmt.Printf("QUERY RESTART VALIDATION: FAIL (failed=%d)\n", r.Failed)
	}
}

// determinationPersistPhase is a further new process: it reopens the
// durable storage the record persist phase left behind, seeds the
// determination population, executes the canonical propose and determine
// requests and records each outcome for the determination-verify process
// (ECOS-F:7:2 S-5). It never disposes postgres.
func determinationPersistPhase(manifestPath, detmanifestPath, baseDSN string) {
	if manifestPath == "" {
		usageExit("determination-persist phase requires -manifest (written by the persist phase process)")
	}
	if detmanifestPath == "" {
		usageExit("determination-persist phase requires -detmanifest (handoff to the determination-verify process)")
	}
	var m restart.Manifest
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (manifest read)", err.Error())
	}
	if err := yaml.Unmarshal(data, &m); err != nil {
		fatal("RESTARTCHECK: FAIL (manifest decode)", err.Error())
	}
	dm, err := restart.DeterminationPersistPhase(m, baseDSN)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (determination-persist phase execution)", err.Error())
	}
	writeYAML(detmanifestPath, dm, "RESTARTCHECK: FAIL (determination manifest write)")
	fmt.Printf("PROVIDER: %s\n", dm.Provider)
	for _, e := range dm.Executions {
		fmt.Printf("  recorded %-16s %-9s %s sha256=%s denial=%t\n",
			e.Request, e.Kind, e.RecordRef, e.RecordSHA256[:16], e.Denial)
	}
	fmt.Printf("DETERMINATION PERSIST: complete — terminate this process; verify in a new process with -detmanifest %s\n", detmanifestPath)
}

// determinationVerifyPhase is a further new process: it reopens the durable
// storage and measures the determination estate across the restart —
// record persistence, identity-collision posture, deterministic reproduction
// and the candidate and governance-record enumerations. It persists
// reproduction records, so it is population-mutating, and it never disposes
// postgres: run verify after determination-verify in the postgres chain.
func determinationVerifyPhase(manifestPath, detmanifestPath, reportPath, baseDSN string) {
	if manifestPath == "" {
		usageExit("determination-verify phase requires -manifest (written by the persist phase process)")
	}
	if detmanifestPath == "" {
		usageExit("determination-verify phase requires -detmanifest (written by the determination-persist phase process)")
	}
	var m restart.Manifest
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (manifest read)", err.Error())
	}
	if err := yaml.Unmarshal(data, &m); err != nil {
		fatal("RESTARTCHECK: FAIL (manifest decode)", err.Error())
	}
	var dm restart.DeterminationManifest
	dtdata, err := os.ReadFile(detmanifestPath)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (determination manifest read)", err.Error())
	}
	if err := yaml.Unmarshal(dtdata, &dm); err != nil {
		fatal("RESTARTCHECK: FAIL (determination manifest decode)", err.Error())
	}
	report, err := restart.DeterminationVerifyPhase(m, dm, baseDSN)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (determination-verify phase execution)", err.Error())
	}
	printDeterminationReport(report)
	if reportPath != "" {
		writeYAML(reportPath, report, "RESTARTCHECK: FAIL (report write)")
	}
	if !report.Pass {
		os.Exit(1)
	}
}

// determinationComparePhase measures cross-provider determination restart
// equivalence over the per-provider determination reports (ECOS-F:7:2 S-5).
func determinationComparePhase(reports, reportPath string) {
	if strings.TrimSpace(reports) == "" {
		usageExit("determination-compare phase requires -reports (comma-separated per-provider determination report paths)")
	}
	var rs []restart.DeterminationReport
	for _, path := range strings.Split(reports, ",") {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			fatal("RESTARTCHECK: FAIL (report read)", err.Error())
		}
		var r restart.DeterminationReport
		if err := yaml.Unmarshal(data, &r); err != nil {
			fatal("RESTARTCHECK: FAIL (report decode: "+path+")", err.Error())
		}
		rs = append(rs, r)
	}
	cross, err := restart.CompareDeterminationReports(rs)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (determination-compare execution)", err.Error())
	}
	fmt.Println("PROVIDERS:")
	for _, p := range cross.Providers {
		fmt.Printf("  %s\n", p)
	}
	for _, c := range cross.Comparisons {
		v := "DIVERGENT"
		if c.Agree {
			v = "AGREE"
		}
		fmt.Printf("  %-12s vs %-12s %s — %s\n", c.A, c.B, v, c.Detail)
	}
	if cross.Pass {
		fmt.Println("DETERMINATION RESTART EQUIVALENCE: PASS")
	} else {
		fmt.Println("DETERMINATION RESTART EQUIVALENCE: FAIL")
	}
	if reportPath != "" {
		writeYAML(reportPath, cross, "RESTARTCHECK: FAIL (cross report write)")
	}
	if !cross.Pass {
		os.Exit(1)
	}
}

// foundationPersistPhase is a further new process: it reopens the durable
// storage the determination chain left behind, seeds nothing (the
// foundation population is the determination population) and executes the
// canonical foundation requests, recording each outcome for the
// foundation-verify process (ECOS-F:7:3 S-5). It never disposes postgres.
func foundationPersistPhase(manifestPath, fmanifestPath, baseDSN string) {
	if manifestPath == "" {
		usageExit("foundation-persist phase requires -manifest (written by the persist phase process)")
	}
	if fmanifestPath == "" {
		usageExit("foundation-persist phase requires -fmanifest (handoff to the foundation-verify process)")
	}
	var m restart.Manifest
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (manifest read)", err.Error())
	}
	if err := yaml.Unmarshal(data, &m); err != nil {
		fatal("RESTARTCHECK: FAIL (manifest decode)", err.Error())
	}
	fm, err := restart.FoundationPersistPhase(m, baseDSN)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (foundation-persist phase execution)", err.Error())
	}
	writeYAML(fmanifestPath, fm, "RESTARTCHECK: FAIL (foundation manifest write)")
	fmt.Printf("PROVIDER: %s\n", fm.Provider)
	for _, e := range fm.Executions {
		fmt.Printf("  recorded %-16s %s trigger=%s linkage=%d sha256=%s\n",
			e.Request, e.RecordRef, e.Trigger, linkageCount(e), e.RecordSHA[:16])
	}
	fmt.Printf("FOUNDATION PERSIST: complete — terminate this process; verify in a new process with -fmanifest %s\n", fmanifestPath)
}

// linkageCount reports the governance-linkage count of one recorded
// foundation execution (0 when the execution carried no linkage evidence).
func linkageCount(e restart.FoundationExecutionRecord) int {
	if e.Linkage == nil {
		return 0
	}
	return e.Linkage.Determinations
}

// foundationVerifyPhase is a further new process: it reopens the durable
// storage and measures the foundation estate across the restart — record
// persistence, identity-collision posture, deterministic reproduction and
// the FD trigger-event enumeration. It persists reproduction trigger-event
// records, so it is population-mutating, and it never disposes postgres:
// run the query phases and verify after foundation-verify in the postgres
// chain.
func foundationVerifyPhase(manifestPath, fmanifestPath, reportPath, baseDSN string) {
	if manifestPath == "" {
		usageExit("foundation-verify phase requires -manifest (written by the persist phase process)")
	}
	if fmanifestPath == "" {
		usageExit("foundation-verify phase requires -fmanifest (written by the foundation-persist phase process)")
	}
	var m restart.Manifest
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (manifest read)", err.Error())
	}
	if err := yaml.Unmarshal(data, &m); err != nil {
		fatal("RESTARTCHECK: FAIL (manifest decode)", err.Error())
	}
	var fm restart.FoundationManifest
	fmdata, err := os.ReadFile(fmanifestPath)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (foundation manifest read)", err.Error())
	}
	if err := yaml.Unmarshal(fmdata, &fm); err != nil {
		fatal("RESTARTCHECK: FAIL (foundation manifest decode)", err.Error())
	}
	report, err := restart.FoundationVerifyPhase(m, fm, baseDSN)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (foundation-verify phase execution)", err.Error())
	}
	printFoundationReport(report)
	if reportPath != "" {
		writeYAML(reportPath, report, "RESTARTCHECK: FAIL (report write)")
	}
	if !report.Pass {
		os.Exit(1)
	}
}

// foundationComparePhase measures cross-provider foundation restart
// equivalence over the per-provider foundation reports (ECOS-F:7:3 S-5).
func foundationComparePhase(reports, reportPath string) {
	if strings.TrimSpace(reports) == "" {
		usageExit("foundation-compare phase requires -reports (comma-separated per-provider foundation report paths)")
	}
	var rs []restart.FoundationReport
	for _, path := range strings.Split(reports, ",") {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			fatal("RESTARTCHECK: FAIL (report read)", err.Error())
		}
		var r restart.FoundationReport
		if err := yaml.Unmarshal(data, &r); err != nil {
			fatal("RESTARTCHECK: FAIL (report decode: "+path+")", err.Error())
		}
		rs = append(rs, r)
	}
	cross, err := restart.CompareFoundationReports(rs)
	if err != nil {
		fatal("RESTARTCHECK: FAIL (foundation-compare execution)", err.Error())
	}
	fmt.Println("PROVIDERS:")
	for _, p := range cross.Providers {
		fmt.Printf("  %s\n", p)
	}
	for _, c := range cross.Comparisons {
		v := "DIVERGENT"
		if c.Agree {
			v = "AGREE"
		}
		fmt.Printf("  %-12s vs %-12s %s — %s\n", c.A, c.B, v, c.Detail)
	}
	if cross.Pass {
		fmt.Println("FOUNDATION RESTART EQUIVALENCE: PASS")
	} else {
		fmt.Println("FOUNDATION RESTART EQUIVALENCE: FAIL")
	}
	if reportPath != "" {
		writeYAML(reportPath, cross, "RESTARTCHECK: FAIL (cross report write)")
	}
	if !cross.Pass {
		os.Exit(1)
	}
}

func printFoundationReport(r restart.FoundationReport) {
	fmt.Printf("PROVIDER: %s\n", r.Provider)
	fmt.Printf("PROCESS RESTART: %s\n", r.ProcessRestart)
	fmt.Println("FOUNDATION EXECUTIONS:")
	for _, v := range r.Executions {
		fmt.Printf("  %-16s exists=%t retrieved=%t sha256_match=%t contract_valid=%t collision_fail_closed=%t reproduction_match=%t %s\n",
			v.Request, v.ExistsAfterRestart, v.Retrieved, v.SHA256Match, v.ContractValid, v.CollisionFailClosed, v.ReproductionMatch, passFail(v.Pass))
		if !v.Pass && v.Detail != "" {
			fmt.Printf("    detail: %s\n", v.Detail)
		}
	}
	fmt.Printf("FD TRIGGER-EVENT RECORDS: enumerated=%d expected=%d\n", r.FDEnumerated, r.FDExpected)
	if r.Pass {
		fmt.Println("FOUNDATION RESTART VALIDATION: PASS")
	} else {
		fmt.Printf("FOUNDATION RESTART VALIDATION: FAIL (failed=%d)\n", r.Failed)
	}
}

func printDeterminationReport(r restart.DeterminationReport) {
	fmt.Printf("PROVIDER: %s\n", r.Provider)
	fmt.Printf("PROCESS RESTART: %s\n", r.ProcessRestart)
	fmt.Println("DETERMINATION EXECUTIONS:")
	for _, v := range r.Executions {
		fmt.Printf("  %-16s %-9s exists=%t retrieved=%t sha256_match=%t contract_valid=%t collision_fail_closed=%t reproduction_match=%t %s\n",
			v.Request, v.Kind, v.ExistsAfterRestart, v.Retrieved, v.SHA256Match, v.ContractValid, v.CollisionFailClosed, v.ReproductionMatch, passFail(v.Pass))
		if !v.Pass && v.Detail != "" {
			fmt.Printf("    detail: %s\n", v.Detail)
		}
	}
	fmt.Printf("CANDIDATES: enumerated=%d expected=%d  GOVERNANCE RECORDS: enumerated=%d expected=%d\n",
		r.CandidatesEnumerated, r.CandidatesExpected, r.GovernanceEnumerated, r.GovernanceExpected)
	if r.Pass {
		fmt.Println("DETERMINATION RESTART VALIDATION: PASS")
	} else {
		fmt.Printf("DETERMINATION RESTART VALIDATION: FAIL (failed=%d)\n", r.Failed)
	}
}

func printEnumerationReport(r restart.EnumerationReport) {
	fmt.Printf("PROVIDER: %s\n", r.Provider)
	fmt.Printf("PROCESS RESTART: %s\n", r.ProcessRestart)
	fmt.Printf("CLASSES: %d  ABSENT-CLASS PROBE: %s\n", len(r.Classes), passFail(r.AbsentProbePass))
	for _, cr := range r.Classes {
		fmt.Printf("  %-34s expected=%-4d enumerated=%-4d canonical=%-5s manifest=%-5s %s\n",
			cr.Class, cr.Expected, cr.Enumerated, passFail(cr.CanonicalOrder), passFail(cr.MatchesManifest), passFail(cr.Pass))
		if !cr.Pass && cr.Detail != "" {
			fmt.Printf("    detail: %s\n", cr.Detail)
		}
	}
	if r.Pass {
		fmt.Println("ENUMERATION RESTART VALIDATION: PASS")
	} else {
		fmt.Printf("ENUMERATION RESTART VALIDATION: FAIL (failed=%d)\n", r.Failed)
	}
}

func printReport(r restart.Report) {
	fmt.Printf("PROVIDER: %s\n", r.Provider)
	fmt.Printf("PROCESS RESTART: %s\n", r.ProcessRestart)
	fmt.Println("POSITIVES:")
	for _, p := range r.Positives {
		fmt.Printf("  %-42s exists=%t retrieved=%t byte_identical=%t sha256_match=%t contract_valid=%t %s\n",
			p.File, p.ExistsAfterRestart, p.Retrieved, p.ByteIdentical, p.SHA256Match, p.ContractValid, passFail(p.Pass))
		if !p.Pass && p.Detail != "" {
			fmt.Printf("    detail: %s\n", p.Detail)
		}
	}
	fmt.Println("NEGATIVE RETRIES:")
	for _, n := range r.NegativeRetries {
		fmt.Printf("  %-42s class=%-4s rule=%-24s %s\n", n.File, n.Class, n.Rule, passFail(n.Pass))
		if !n.Pass && n.Detail != "" {
			fmt.Printf("    detail: %s\n", n.Detail)
		}
	}
	fmt.Println("PROBES:")
	for _, p := range r.Probes {
		fmt.Printf("  %-10s expected=%-22s class=%-4s rule=%-20s %s\n", p.Name, p.Expected, p.Class, p.Rule, passFail(p.Pass))
		if !p.Pass && p.Detail != "" {
			fmt.Printf("    detail: %s\n", p.Detail)
		}
	}
	if r.Pass {
		fmt.Println("RESTART VALIDATION: PASS")
	} else {
		fmt.Printf("RESTART VALIDATION: FAIL (failed=%d)\n", r.Failed)
	}
}

func passFail(pass bool) string {
	if pass {
		return "PASS"
	}
	return "FAIL"
}

func writeYAML(path string, v any, fail string) {
	out, err := yaml.Marshal(v)
	if err != nil {
		fatal(fail, err.Error())
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		fatal(fail, err.Error())
	}
	if err := os.WriteFile(path, out, 0o644); err != nil {
		fatal(fail, err.Error())
	}
	fmt.Printf("ARTEFACT: written to %s\n", path)
}

func usageExit(msg string) {
	fmt.Fprintln(os.Stderr, "RESTARTCHECK: FAIL (usage)")
	fmt.Fprintln(os.Stderr, msg)
	flag.Usage()
	os.Exit(2)
}

func fatal(context, detail string) {
	fmt.Fprintf(os.Stderr, "%s\n", context)
	fmt.Fprintf(os.Stderr, "%s\n", detail)
	os.Exit(2)
}
