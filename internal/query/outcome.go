// Query execution outcome (ECOS-F:6:3 S-10): the deterministic response
// payload emitted by one query execution. The outcome is a response, not a
// persisted record — query persists nothing (S-10 read-only posture; the
// §11/§12 no-op dispositions are evidenced by this: execution leaves the
// store population unchanged).
//
// No timestamp enters the outcome: identical executions over identical
// corpora render byte-identical payloads across every certified provider
// (cross-provider byte determinism). The outcome carries the governance
// context of the execution — the visibility discipline (B-7 consumed at
// access, denials counted content-free) and the trust discipline (B-6
// consumed at use, fail-closed to None) — so every query response is its
// own evidence artefact for CP3-C1/C2/C3/C4/C7 reuse.
package query

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"

	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// sha256Hex hex-encodes the SHA-256 of the document.
func sha256Hex(doc []byte) string {
	sum := sha256.Sum256(doc)
	return hex.EncodeToString(sum[:])
}

// Outcome is the complete, deterministic record of one query execution.
// The exported fields are the decodable evidence surface for restart
// validation and cross-provider equivalence.
type Outcome struct {
	// Kind is the behavioural kind ("query").
	Kind string `yaml:"kind"`
	// QuerySHA256 is the SHA-256 of the served IA-04 query document — the
	// request identity, since query (unlike discovery) persists no record.
	QuerySHA256 string `yaml:"query_sha256"`
	// As is the §15 materialisation the execution served.
	As string `yaml:"as"`
	// Classes are the resolved FROM classes in canonical order.
	Classes []string `yaml:"classes"`
	// Count is the post-LIMIT result count (§14/§15).
	Count int `yaml:"count"`
	// Enumerated counts the records enumerated across the FROM union
	// before any gate or filter.
	Enumerated int `yaml:"enumerated"`
	// GovernanceProposals tallies the governance proposals emitted by the
	// B-7 visibility evaluations this execution consumed (Engines Propose,
	// Governance Decides).
	GovernanceProposals int `yaml:"governance_proposals"`
	// Visibility is the B-7 access-gate context (ADR-0133 D-3): visibility
	// was evaluated at access for every enumerated candidate, denials were
	// counted content-free, and nothing was cached.
	Visibility VisibilityContext `yaml:"visibility"`
	// Trust is the B-6 trust-consumption context (ADR-0134 D-4): postures
	// were enumerated and evaluated at use, resolution is fail-closed to
	// None, and nothing was cached.
	Trust TrustContext `yaml:"trust"`

	// results carries the per-shape §15 materialisation nodes (unexported:
	// the count scope carries none and marshal omits the key entirely;
	// every other scope renders an empty sequence as [], never null).
	results []*yaml.Node
}

// VisibilityContext is the content-free visibility evidence of one
// execution. Denied counts never identify denied content.
type VisibilityContext struct {
	Discipline string `yaml:"discipline"`
	Evaluated  int    `yaml:"evaluated"`
	Denied     int    `yaml:"denied"`
}

// TrustContext is the content-free trust evidence of one execution.
// Matched counts posture records matched to candidate identities;
// Evaluations counts the B-6 ASSESS evaluations executed at use.
type TrustContext struct {
	Discipline  string `yaml:"discipline"`
	Consumed    bool   `yaml:"consumed"`
	Matched     int    `yaml:"matched"`
	Evaluations int    `yaml:"evaluations"`
}

// visibilityDiscipline and trustDiscipline name the governing doctrines in
// every outcome, so the response payload carries its own governance
// provenance.
const (
	visibilityDiscipline = "VIS-EVAL-AT-ACCESS (ADR-0133 D-3)"
	trustDiscipline      = "TR-EVAL-AT-USE (ADR-0134 D-4)"
)

// buildOutcome assembles the outcome for one execution. Result nodes are
// materialised per the §15 AS scope; the count scope omits the results
// sequence entirely, every other scope renders it (empty remains a sequence
// — `[]`, never null).
func buildOutcome(
	q Query,
	candidates []store.RecordRef,
	admitted []store.RecordRef,
	filtered []store.RecordRef,
	denied int,
	proposals int,
	trustEvaluations int,
	trustMatched int,
	envelopes map[store.RecordRef]*envelope,
) *Outcome {
	o := &Outcome{
		Kind:                "query",
		QuerySHA256:         q.payloadSHA256,
		As:                  q.As,
		Classes:             append([]string{}, q.Classes...),
		Count:               len(filtered),
		Enumerated:          len(candidates),
		GovernanceProposals: proposals,
		Visibility: VisibilityContext{
			Discipline: visibilityDiscipline,
			Evaluated:  len(admitted),
			Denied:     denied,
		},
		Trust: TrustContext{
			Discipline:  trustDiscipline,
			Consumed:    q.TrustUsed,
			Matched:     trustMatched,
			Evaluations: trustEvaluations,
		},
	}

	for _, ref := range filtered {
		env := envelopes[ref]
		switch q.As {
		case "count":
			// Unreachable: count omits results entirely.
		case "ids":
			o.results = append(o.results, strNode(env.id))
		case "references":
			o.results = append(o.results, mapNode(
				"target_class", strNode(env.classType),
				"identifier", strNode(env.id),
			))
		case "headers":
			o.results = append(o.results, mapNode(
				"revision", strNode(env.revision),
				"type", strNode(env.classType),
				"id", strNode(env.id),
			))
		case "records", "hydrated":
			// records and hydrated share one realisation: the runtime
			// object model of a realised record IS the decoded stored
			// envelope document (revision/type/object). The node is the
			// decoded stored mapping, so the original key order and
			// structure are re-emitted exactly.
			o.results = append(o.results, env.node)
		case "payloads":
			o.results = append(o.results, env.object)
		}
	}
	return o
}

// marshal renders the outcome as deterministic YAML with a two-space
// indent. Field order is fixed; an empty results sequence renders as []
// (never null).
func (o *Outcome) marshal() ([]byte, error) {
	root := &yaml.Node{Kind: yaml.MappingNode}
	add := func(key string, val *yaml.Node) {
		root.Content = append(root.Content, strNode(key), val)
	}
	add("kind", strNode(o.Kind))
	add("query_sha256", strNode(o.QuerySHA256))
	add("as", strNode(o.As))
	add("classes", seqStrings(o.Classes))
	add("count", intNode(o.Count))
	add("enumerated", intNode(o.Enumerated))
	add("governance_proposals", intNode(o.GovernanceProposals))
	add("visibility", mapNode(
		"discipline", strNode(o.Visibility.Discipline),
		"evaluated", intNode(o.Visibility.Evaluated),
		"denied", intNode(o.Visibility.Denied),
	))
	add("trust", mapNode(
		"discipline", strNode(o.Trust.Discipline),
		"consumed", boolNode(o.Trust.Consumed),
		"matched", intNode(o.Trust.Matched),
		"evaluations", intNode(o.Trust.Evaluations),
	))
	if o.As != "count" {
		seq := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		seq.Content = append(seq.Content, o.results...)
		add("results", seq)
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(root); err != nil {
		return nil, err
	}
	enc.Close()
	return buf.Bytes(), nil
}

// strNode builds a tagged string scalar node.
func strNode(v string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v}
}

// intNode builds a tagged integer scalar node.
func intNode(v int) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: strconv.Itoa(v)}
}

// boolNode builds a tagged boolean scalar node.
func boolNode(v bool) *yaml.Node {
	s := "false"
	if v {
		s = "true"
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: s}
}

// seqStrings builds a string sequence node; an empty slice renders as [].
func seqStrings(vs []string) *yaml.Node {
	seq := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	for _, v := range vs {
		seq.Content = append(seq.Content, strNode(v))
	}
	return seq
}

// mapNode builds a mapping node from alternating key/value arguments:
// string arguments render as string scalars, node arguments pass through.
func mapNode(keysAndValues ...any) *yaml.Node {
	m := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	for _, kv := range keysAndValues {
		switch v := kv.(type) {
		case string:
			m.Content = append(m.Content, strNode(v))
		case *yaml.Node:
			m.Content = append(m.Content, v)
		default:
			panic(fmt.Sprintf("query: mapNode argument of unsupported type %T", kv))
		}
	}
	return m
}
