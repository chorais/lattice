// Package tests is the WP-07/WP-08 contract test foundation. These tests
// consume generated fixtures and the generated validator exclusively — no
// hand-authored contract assets (WP-04 Negative Fixture Principle).
package tests

import (
	"os"
	"path/filepath"
	"testing"

	latticecontracts "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registergen"

	"gopkg.in/yaml.v3"
)

// TestRegenerationGate enforces the WP-02 §4 / WP-04 A-10 discipline:
// regenerate → diff → empty diff or fail.
func TestRegenerationGate(t *testing.T) {
	if err := registergen.Verify(); err != nil {
		t.Fatalf("regeneration gate: non-empty diff:\n%v", err)
	}
}

type fixtureIndexEntry struct {
	File         string `yaml:"file"`
	Expected     string `yaml:"expected"`
	ExpectedRule string `yaml:"expected_rule"`
}

func loadFixtureIndex(t *testing.T) []fixtureIndexEntry {
	t.Helper()
	path := filepath.Join("fixtures", "generated", "index_gen.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture index: %v", err)
	}
	var entries []fixtureIndexEntry
	if err := yaml.Unmarshal(data, &entries); err != nil {
		t.Fatalf("parse fixture index: %v", err)
	}
	if len(entries) == 0 {
		t.Fatalf("fixture index is empty")
	}
	return entries
}

// TestPositiveFixturesAccepted covers WP-04-AC8h: generated validators accept
// all positive fixtures.
func TestPositiveFixturesAccepted(t *testing.T) {
	for _, entry := range loadFixtureIndex(t) {
		if entry.Expected != "accepted" {
			continue
		}
		t.Run(entry.File, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("fixtures", "generated", entry.File))
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}
			ok, violations := latticecontracts.ValidateLatticeDocument(data)
			if !ok {
				t.Fatalf("positive fixture rejected: %v", violations)
			}
		})
	}
}

// TestNegativeFixturesRejected covers WP-04-AC8b..AC8g: every negative fixture
// is rejected, and each is rejected for its contracted rule.
func TestNegativeFixturesRejected(t *testing.T) {
	for _, entry := range loadFixtureIndex(t) {
		if entry.Expected != "rejected" {
			continue
		}
		t.Run(entry.File, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("fixtures", "generated", entry.File))
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}
			ok, violations := latticecontracts.ValidateLatticeDocument(data)
			if ok {
				t.Fatalf("negative fixture accepted; expected rejection by rule %s", entry.ExpectedRule)
			}
			for _, v := range violations {
				if v.Rule == entry.ExpectedRule {
					return
				}
			}
			t.Fatalf("expected violation rule %s, got %v", entry.ExpectedRule, violations)
		})
	}
}

// TestAssertionTypeDecodes is a smoke check that the generated typed surface
// round-trips the positive fixture (WP-05 handoff prerequisite, SC-4).
func TestAssertionTypeDecodes(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("fixtures", "generated", "assertion-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var doc struct {
		Revision int                        `yaml:"revision"`
		Type     string                     `yaml:"type"`
		Object   latticecontracts.Assertion `yaml:"object"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("decode assertion: %v", err)
	}
	if doc.Type != "FA-ASSERTION" {
		t.Fatalf("unexpected envelope type: %s", doc.Type)
	}
	if doc.Object.Id == "" || doc.Object.Statement == "" {
		t.Fatalf("assertion identity fields did not decode: %+v", doc.Object)
	}
	if len(doc.Object.Evidence) != 1 || doc.Object.Evidence[0].TargetClass != "FA-ASSERTION" {
		t.Fatalf("evidence references did not decode: %+v", doc.Object.Evidence)
	}
}
