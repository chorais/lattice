// Package absence implements the ECOS-F:13:2 structural-absence observability
// gate (GAP-1/HR-1) against the ratified Lattice 1.0 doctrine.
//
// ADR-0150 LD-3.1 (ECOS-F:12:8, AUTHORITY-ECOS-F-12-8-REVIEW-01 AD-12-8-R3)
// records structural absence as an observable property of the determined
// design: Lattice 1.0 excludes Federation, Cross-Estate Collaboration and
// Cross-Boundary Exchange, and the realised estate must be able to
// demonstrate that absence with repeatable, machine-checkable, certification-
// grade evidence. This package is that evidence: it scans the realised
// estate — register class identifiers, the generated contract layer, all
// realised Go source (declarations and identifiers, never comments) and the
// cmd/ surface — for the vocabulary of the excluded planes, and additionally
// verifies the presence of the doctrine's negative guards (the markers that
// make the refusal behaviour observable rather than accidental).
//
// Scanning posture:
//
//   - identifiers only. Lattice doctrine legitimately discusses federation,
//     collaboration and exchange in comments, ADR prose and refusal-path
//     marker strings (e.g. the PKG-9 federation-semantics prohibition note);
//     those are doctrine, not structure, and are never scanned.
//   - the forbidden-stem list is deliberately narrow. Stems such as
//     "instrument", "exchange" and "bridge" are NOT scanned: the realised
//     estate legitimately carries GoverningInstrument (determination plane)
//     and Exchange*/Bridge* vocabulary in the ratified register (relationship
//     and agreement classes that pre-date and are independent of the F:12
//     federation determination). The absence gate observes the excluded
//     F:12 planes only: federation, cross-estate collaboration and
//     cross-boundary exchange as realised constructs.
//
// The gate never modifies the estate. A failure is a finding for review, not
// an instruction to edit: any discovered construct in an excluded plane is an
// architectural divergence and is routed to Authority, never silently
// removed here.
package absence

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Stems is the forbidden-identifier stem list: the realised-vocabulary
// surface of the planes structurally absent from Lattice 1.0 (ADR-0150
// LD-3.1 / LD-2 exclusions: Federation, Cross-Estate Collaboration,
// Cross-Boundary Exchange). Matching is case-insensitive on the lowercase
// identifier text and applies to parsed identifiers only — never to
// comments, strings or prose.
var Stems = []string{
	"federat",       // Federation (FD-1 .. FD-4; ADR-0148)
	"collaborat",    // Cross-Estate Collaboration (CB-1 .. CB-7; ADR-0148)
	"crossestate",   // Cross-estate boundary crossing (Never-Transfer Set posture)
	"crossboundary", // Cross-boundary exchange (ADR-0148 authority-boundary doctrine)
}

// familyFile is the decodable class-list shape of one register family file.
type familyFile struct {
	Classes []struct {
		ID string `yaml:"id"`
	} `yaml:"classes"`
}

// Config locates the estate surfaces the gate scans.
type Config struct {
	// FamiliesDir holds the register family files (contracts/families).
	FamiliesDir string
	// GenContractsPath is the generated contract layer
	// (internal/contract/gen/latticecontracts_gen.go).
	GenContractsPath string
	// InternalDir is the realised internal source tree (internal/).
	InternalDir string
	// CmdDir is the command surface (cmd/).
	CmdDir string
	// Guards are the negative-guard presence targets: file paths that must
	// carry their doctrine markers, making the refusal behaviour observable
	// rather than accidental.
	Guards []Guard
}

// Guard is one negative-guard presence target.
type Guard struct {
	// ID is the guard identity (e.g. "PKG-9").
	ID string
	// Path is the file that must carry the marker.
	Path string
	// Markers are the substrings that must each be present in the file.
	Markers []string
	// Detail is the doctrine posture the guard evidences.
	Detail string
}

// DefaultConfig builds the repository-estate configuration.
func DefaultConfig(repoRoot string) Config {
	return Config{
		FamiliesDir:      filepath.Join(repoRoot, "contracts", "families"),
		GenContractsPath: filepath.Join(repoRoot, "internal", "contract", "gen", "latticecontracts_gen.go"),
		InternalDir:      filepath.Join(repoRoot, "internal"),
		CmdDir:           filepath.Join(repoRoot, "cmd"),
		Guards: []Guard{
			{
				ID:   "PKG-9",
				Path: filepath.Join(repoRoot, "internal", "platform", "package.go"),
				Markers: []string{
					"PKG-9",
				},
				Detail: "packages never embed identity or federation semantics",
			},
			{
				ID:   "VIS-CLASS-MESH",
				Path: filepath.Join(repoRoot, "internal", "behaviour", "visibility.go"),
				Markers: []string{
					"VIS-CLASS-MESH",
				},
				Detail: "the visibility gate reserves and denies Mesh-classified access fail-closed",
			},
			{
				ID:   "FF-3/FF-9",
				Path: filepath.Join(repoRoot, "internal", "authoritytrust", "gate.go"),
				Markers: []string{
					"FailureOriginUnestablishable",
					"FailureProvenanceUnanswerable",
				},
				Detail: "the Layer-A authority gate refuses on failure classes only and never grants capability, ownership or trust",
			},
		},
	}
}

// Check is one gate verdict.
type Check struct {
	ID     string
	Name   string
	Pass   bool
	Detail string
}

// Report is the gate report.
type Report struct {
	Stems          []string
	ClassesScanned int
	FilesScanned   int
	Checks         []Check
	Pass           bool
}

// hit is one forbidden-vocabulary occurrence.
type hit struct {
	Kind     string // class | type | func | value | ident | dir
	Name     string
	Location string
}

func (h hit) String() string {
	return h.Kind + " " + h.Name + " (" + h.Location + ")"
}

// Run executes the absence gate. A returned error means the gate could not
// execute (unreadable estate); gate verdicts — including failures — are
// carried in the Report.
func Run(cfg Config) (Report, error) {
	report := Report{
		Stems:  append([]string{}, Stems...),
		Pass:   true,
		Checks: []Check{},
	}

	// AB-1 — register class-id absence: every declared class identifier is
	// free of excluded-plane vocabulary.
	classHits, classCount, err := scanFamilies(cfg.FamiliesDir)
	if err != nil {
		return report, fmt.Errorf("absence: scan families: %w", err)
	}
	report.ClassesScanned = classCount
	report.add(check("AB-1", "Register class-id absence", classHits))

	// AB-2 — generated contract-layer absence.
	genHits, err := scanGoDecls(cfg.GenContractsPath)
	if err != nil {
		return report, fmt.Errorf("absence: scan generated contracts: %w", err)
	}
	report.add(check("AB-2", "Generated contract-layer absence", genHits))

	// AB-3 — realised-source absence: declarations and identifiers across
	// the internal tree, comments never scanned.
	srcHits, srcCount, err := scanTree(cfg.InternalDir)
	if err != nil {
		return report, fmt.Errorf("absence: scan internal tree: %w", err)
	}
	cmdHits, cmdCount, err := scanTree(cfg.CmdDir)
	if err != nil {
		return report, fmt.Errorf("absence: scan cmd tree: %w", err)
	}
	report.FilesScanned = srcCount + cmdCount
	report.add(check("AB-3", "Realised-source absence", append(srcHits, cmdHits...)))

	// AB-4 — command-surface absence: no cmd/ directory in an excluded plane.
	dirHits, err := scanCmdDirs(cfg.CmdDir)
	if err != nil {
		return report, fmt.Errorf("absence: scan cmd directories: %w", err)
	}
	report.add(check("AB-4", "Command-surface absence", dirHits))

	// AB-5..AB-n — negative-guard presence: the doctrine's refusal markers
	// must exist, or the absence posture would be unobservable. A missing
	// guard is a gate verdict (carried in the report), not an execution
	// error: the estate must be able to demonstrate which guard failed.
	for i, g := range cfg.Guards {
		missing, err := verifyGuard(g)
		if err != nil {
			return report, fmt.Errorf("absence: guard %s: %w", g.ID, err)
		}
		c := Check{
			ID:     fmt.Sprintf("AB-%d", 5+i),
			Name:   "Negative-guard presence: " + g.ID,
			Pass:   len(missing) == 0,
			Detail: g.Detail,
		}
		if len(missing) > 0 {
			c.Detail = fmt.Sprintf("guard %s missing marker(s) %q in %s", g.ID, missing, g.Path)
		}
		report.add(c)
	}

	for _, c := range report.Checks {
		if !c.Pass {
			report.Pass = false
		}
	}
	return report, nil
}

func (r *Report) add(c Check) {
	if len(c.Detail) == 0 {
		c.Detail = "no excluded-plane vocabulary found"
	}
	r.Checks = append(r.Checks, c)
}

func check(id, name string, hits []hit) Check {
	c := Check{ID: id, Name: name, Pass: len(hits) == 0}
	if len(hits) > 0 {
		c.Detail = fmt.Sprintf("%d excluded-plane occurrence(s): %s", len(hits), joinHits(hits))
	}
	return c
}

func joinHits(hits []hit) string {
	sort.Slice(hits, func(i, j int) bool { return hits[i].String() < hits[j].String() })
	parts := make([]string, 0, len(hits))
	for _, h := range hits {
		parts = append(parts, h.String())
	}
	return strings.Join(parts, "; ")
}

// scanFamilies parses every family YAML and collects declared class ids.
func scanFamilies(dir string) ([]hit, int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, 0, err
	}
	var hits []hit
	count := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, 0, err
		}
		var ff familyFile
		if err := yaml.Unmarshal(raw, &ff); err != nil {
			return nil, 0, fmt.Errorf("decode %s: %w", e.Name(), err)
		}
		for _, cls := range ff.Classes {
			if cls.ID == "" {
				continue
			}
			count++
			if s, ok := stemMatch(cls.ID); ok {
				hits = append(hits, hit{Kind: "class", Name: cls.ID, Location: e.Name() + " (stem " + s + ")"})
			}
		}
	}
	return hits, count, nil
}

// scanGoDecls parses one Go file and scans its top-level declaration names.
func scanGoDecls(path string) ([]hit, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return nil, err
	}
	return scanDecls(f, path), nil
}

// scanTree walks a source tree and scans every Go file's declarations and
// identifiers. Identifier-level scanning (not just declarations) is
// deliberate: a type or function *using* excluded-plane vocabulary through
// its identifiers is as much a realised construct as its declaration.
// testdata trees are skipped: they are dark-test territory by discipline and
// may legitimately carry planted violations.
func scanTree(root string) ([]hit, int, error) {
	var hits []hit
	count := 0
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		count++
		hits = append(hits, scanFile(f, path)...)
		return nil
	})
	return hits, count, err
}

// scanDecls scans top-level declaration names of a parsed file.
func scanDecls(f *ast.File, path string) []hit {
	var hits []hit
	for _, decl := range f.Decls {
		switch dn := decl.(type) {
		case *ast.FuncDecl:
			if dn.Name != nil {
				hits = append(hits, matchIdent(dn.Name.Name, "func", path)...)
			}
		case *ast.GenDecl:
			for _, spec := range dn.Specs {
				switch sp := spec.(type) {
				case *ast.TypeSpec:
					if sp.Name != nil {
						hits = append(hits, matchIdent(sp.Name.Name, "type", path)...)
					}
				case *ast.ValueSpec:
					for _, n := range sp.Names {
						hits = append(hits, matchIdent(n.Name, "value", path)...)
					}
				}
			}
		}
	}
	return hits
}

// scanFile scans declarations and every identifier occurrence.
func scanFile(f *ast.File, path string) []hit {
	hits := scanDecls(f, path)
	seen := map[string]bool{}
	for _, h := range hits {
		seen[h.String()] = true
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			for _, h := range matchIdent(id.Name, "ident", path) {
				key := h.String()
				if !seen[key] {
					seen[key] = true
					hits = append(hits, h)
				}
			}
		}
		return true
	})
	return hits
}

// scanCmdDirs checks cmd/ directory names.
func scanCmdDirs(cmdDir string) ([]hit, error) {
	entries, err := os.ReadDir(cmdDir)
	if err != nil {
		return nil, err
	}
	var hits []hit
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if s, ok := stemMatch(e.Name()); ok {
			hits = append(hits, hit{Kind: "dir", Name: e.Name(), Location: "cmd/ (stem " + s + ")"})
		}
	}
	return hits, nil
}

// verifyGuard checks that one guard file carries all its markers and
// returns the markers found missing (a missing marker is a gate verdict,
// never a silent pass). A returned error means the guard file is unreadable.
func verifyGuard(g Guard) ([]string, error) {
	raw, err := os.ReadFile(g.Path)
	if err != nil {
		return nil, err
	}
	text := string(raw)
	var missing []string
	for _, m := range g.Markers {
		if !strings.Contains(text, m) {
			missing = append(missing, m)
		}
	}
	return missing, nil
}

// matchIdent reports any forbidden-stem match on one identifier.
func matchIdent(name, kind, path string) []hit {
	if s, ok := stemMatch(name); ok {
		return []hit{{Kind: kind, Name: name, Location: path + " (stem " + s + ")"}}
	}
	return nil
}

// stemMatch reports the first forbidden stem contained in the lowercase
// identifier text.
func stemMatch(name string) (string, bool) {
	lower := strings.ToLower(name)
	for _, s := range Stems {
		if strings.Contains(lower, s) {
			return s, true
		}
	}
	return "", false
}
