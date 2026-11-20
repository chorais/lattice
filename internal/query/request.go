// Query document parsing and validation (IA-04 §2..§6, §13, §14, §15, §18).
//
// The document key set is closed: from, using, where, sort, limit, as.
// Duplicate keys and unknown keys fail closed. Unknown keys cover the
// §1.3/§1.4/§19 chaining keywords (INTO / LET / VAR / WITH / PIPELINE):
// those keywords can only enter a query document as top-level sections, so
// the closed key set rejects them as structural violations — the
// non-procedural exclusions are enforced structurally, never by keyword
// blacklisting.
//
// WHERE is conjunctive (§5.2): every filter narrows the candidate set. The
// explicit boolean operators AND / OR are not part of IA-04 Version 1 and
// are rejected fail-closed wherever they appear as whole-word tokens in a
// filter (§5.3 posture; lowercase literals are ordinary data).
//
// Operator characters escaped with a backslash (§12 shadow escaping) are
// literal data: \= \~ \^ \$ \< \> \; \[ \] \, \\ unescape to themselves
// inside filter values and no shadow field is ever created. An unknown
// escape sequence fails closed.
package query

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// documentKeys is the closed IA-04 query document key set (§2.2).
var documentKeys = map[string]bool{
	"from":  true,
	"using": true,
	"where": true,
	"sort":  true,
	"limit": true,
	"as":    true,
}

// usingSchemes is the closed evaluation-context scheme set (§4.2):
// Perspective, Lens, Time, Viewer. Context is the only additional element
// named by the contract and is not realised as a scheme.
var usingSchemes = map[string]bool{
	"perspective": true,
	"lens":        true,
	"time":        true,
	"viewer":      true,
}

// registrySchemes are the registry-mode FROM schemes (§16). They are
// recognised and fail closed explicitly: no registry provider surface is
// realised in ECOS-F:6.
var registrySchemes = map[string]bool{
	"chorais": true,
	"plugins": true,
}

// outputScopes is the closed AS materialisation set (§15.2..§15.8).
var outputScopes = map[string]bool{
	"count":      true,
	"ids":        true,
	"references": true,
	"headers":    true,
	"records":    true,
	"payloads":   true,
	"hydrated":   true,
}

// defaultAs is the materialisation applied when the document omits AS.
const defaultAs = "references"

// intrinsicFields are the realised intrinsic surfaces (§8): the record
// envelope identity and class. The envelope carries no created / modified
// / version properties, so no such intrinsic field is advertised — the
// advertisement is register-faithful, never aspirational.
var intrinsicFields = map[string]string{
	"id":   "id",
	"type": "type",
}

// computedTrust is the one realised computed field (§9): trust, consumed
// through the B-6 behaviour surface at use. confidence / maturity /
// importance / priority are not realised computed surfaces and are never
// advertised.
const computedTrust = "trust"

// trustNoneLevel is the fail-closed trust resolution (never a positive).
const trustNoneLevel = "None"

// Filter is one parsed conjunctive WHERE item.
type Filter struct {
	// Field is the register-canonical field name the filter resolves to.
	Field string
	// Op is the parsed operator (= != > >= < <= ~= ^= $= in).
	Op string
	// Value is the unescaped comparison operand.
	Value string
	// Values carries the unescaped membership list for the `in` operator.
	Values []string
}

// matches evaluates the filter against one candidate field value.
func (f Filter) matches(val string) bool {
	switch f.Op {
	case "=":
		return val == f.Value
	case "!=":
		return val != f.Value
	case "~=":
		return strings.Contains(val, f.Value)
	case "^=":
		return strings.HasPrefix(val, f.Value)
	case "$=":
		return strings.HasSuffix(val, f.Value)
	case ">":
		return compareValues(val, f.Value) > 0
	case ">=":
		return compareValues(val, f.Value) >= 0
	case "<":
		return compareValues(val, f.Value) < 0
	case "<=":
		return compareValues(val, f.Value) <= 0
	case "in":
		for _, v := range f.Values {
			if val == v {
				return true
			}
		}
		return false
	default:
		// Unreachable: the parser admits only the closed operator set.
		return false
	}
}

// SortKey is one parsed SORT item (§13).
type SortKey struct {
	Field string
	Desc  bool
}

// Query is one parsed and validated IA-04 query document.
type Query struct {
	// Classes are the resolved register FROM classes in canonical order
	// (deduplicated; the union semantics of multiple FROM targets).
	Classes []string
	// Using carries the raw evaluation-context entries.
	Using []string
	// Filters are the conjunctive WHERE items in declaration order.
	Filters []Filter
	// Sort carries the multi-level SORT keys; the first is primary.
	Sort []SortKey
	// Limit is the §14 constraint; -1 means unbounded.
	Limit int
	// As is the §15 materialisation.
	As string
	// TrustUsed records that the computed trust field appears in WHERE or
	// SORT (drives the B-6 consumption stage and the trust context).
	TrustUsed bool
	// advertisement maps lowercased field names to their register-canonical
	// (or intrinsic / computed) names — the IA-04 §18 capability
	// advertisement for this query.
	advertisement map[string]string
	// payloadSHA256 is the SHA-256 of the served request document — the
	// request identity carried into the outcome (query persists no record,
	// so the response names its request by digest, never by record ref).
	payloadSHA256 string
}

// parse parses and validates the query document against register authority.
func (e *Executor) parse(payload []byte) (Query, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(payload, &root); err != nil {
		return Query{}, store.ET1("query", "E-MALFORMED-VALUE", "",
			"query is not parseable YAML: "+err.Error())
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
		return Query{}, store.ET1("query", "E-ENVELOPE", "", "query is empty")
	}
	doc := root.Content[0]
	if doc.Kind != yaml.MappingNode {
		return Query{}, store.ET1("query", "E-ENVELOPE", "", "query root must be a mapping")
	}

	q := Query{Limit: -1, As: defaultAs, advertisement: map[string]string{}, payloadSHA256: sha256Hex(payload)}
	seen := map[string]bool{}
	for i := 0; i+1 < len(doc.Content); i += 2 {
		key, value := doc.Content[i], doc.Content[i+1]
		if key.Kind != yaml.ScalarNode || key.Value == "" {
			return Query{}, store.ET1("query", "E-ENVELOPE", "", "query keys must be non-empty scalars")
		}
		if seen[key.Value] {
			return Query{}, store.ET1("query", "E-DUPLICATE-KEY", key.Value,
				"query key "+key.Value+" appears more than once")
		}
		seen[key.Value] = true
		if !documentKeys[key.Value] {
			return Query{}, store.ET1("query", "E-UNKNOWN-FIELD", key.Value,
				"query key "+key.Value+" is outside the closed IA-04 §2.2 section set "+
					"FROM/USING/WHERE/SORT/LIMIT/AS (§1.3/§1.4/§19 chaining keywords and "+
					"procedural extensions fail closed)")
		}
		switch key.Value {
		case "from":
			classes, err := e.parseFrom(value)
			if err != nil {
				return Query{}, err
			}
			q.Classes = classes
		case "using":
			using, err := parseUsing(value)
			if err != nil {
				return Query{}, err
			}
			q.Using = using
		case "where":
			filters, err := parseWhere(value)
			if err != nil {
				return Query{}, err
			}
			q.Filters = filters
		case "sort":
			keys, err := parseSort(value)
			if err != nil {
				return Query{}, err
			}
			q.Sort = keys
		case "limit":
			limit, err := parseLimit(value)
			if err != nil {
				return Query{}, err
			}
			q.Limit = limit
		case "as":
			if value.Kind != yaml.ScalarNode || value.Tag == "!!null" || value.Value == "" {
				return Query{}, store.ET1("query", "E-MALFORMED-VALUE", "as",
					"as must be a non-empty scalar")
			}
			if !outputScopes[value.Value] {
				return Query{}, store.ET1("query", "E-ENUM-MEMBERSHIP", "as",
					fmt.Sprintf("as %q is outside the IA-04 §15 output-scope set", value.Value))
			}
			q.As = value.Value
		}
	}

	if len(q.Classes) == 0 {
		return Query{}, store.ET1("query", "E-MISSING-REQUIRED", "from",
			"query FROM absent or empty")
	}

	// Capability advertisement (§18.3): the union of the register-declared
	// field names of the FROM classes, the realised intrinsic surfaces and
	// the realised computed surface. A field not advertised cannot be
	// queried.
	q.advertisement["id"] = "id"
	q.advertisement["type"] = "type"
	q.advertisement[computedTrust] = computedTrust
	for _, class := range q.Classes {
		for _, name := range e.classFields[class] {
			lower := strings.ToLower(name)
			if _, exists := q.advertisement[lower]; !exists {
				q.advertisement[lower] = name
			}
		}
	}

	// WHERE and SORT field resolution against the advertisement. Fields
	// are register-faithful: no lowercase alias field is invented; the
	// filter field text resolves to the register-declared name and the
	// store-side lookup matches case-insensitively (register names are the
	// field authority).
	for i := range q.Filters {
		name, err := q.advertise(q.Filters[i].Field)
		if err != nil {
			return Query{}, err
		}
		q.Filters[i].Field = name
		if name == computedTrust {
			q.TrustUsed = true
		}
	}
	for i := range q.Sort {
		name, err := q.advertise(q.Sort[i].Field)
		if err != nil {
			return Query{}, err
		}
		q.Sort[i].Field = name
		if name == computedTrust {
			q.TrustUsed = true
		}
	}
	if q.TrustUsed && len(q.Using) == 0 {
		return Query{}, store.ET1("query", "E-EVALUATION-CONTEXT", computedTrust,
			"the computed field "+computedTrust+" requires an evaluation context (IA-04 §9.4): "+
				"a USING entry is mandatory when trust is queried or sorted")
	}

	sort.Strings(q.Classes)
	return q, nil
}

// advertise resolves a field name against the capability advertisement,
// fail-closed for unadvertised fields (§18.3 posture).
func (q Query) advertise(field string) (string, error) {
	name, ok := q.advertisement[strings.ToLower(strings.TrimSpace(field))]
	if !ok {
		return "", store.ET1("query", "E-UNKNOWN-FIELD", field,
			"field "+field+" is outside the IA-04 §18 capability advertisement for the "+
				"queried FROM classes (register-declared fields, intrinsic id/type and the "+
				"realised computed field "+computedTrust+" are queryable)")
	}
	return name, nil
}

// parseFrom resolves the FROM section (§3): register class IDs verbatim or
// knowledge schemes (<class scheme>://**|*), with registry schemes
// recognised and fail-closed (§16). Multiple targets form a union.
func (e *Executor) parseFrom(value *yaml.Node) ([]string, error) {
	if value.Kind != yaml.SequenceNode {
		return nil, store.ET1("query", "E-MALFORMED-VALUE", "from",
			"from must be a sequence of class identities")
	}
	seen := map[string]bool{}
	var classes []string
	for _, item := range value.Content {
		if item.Kind != yaml.ScalarNode || item.Tag == "!!null" || item.Value == "" {
			return nil, store.ET1("query", "E-MALFORMED-VALUE", "from",
				"from entries must be non-empty scalars")
		}
		class, err := e.resolveFromTarget(item.Value)
		if err != nil {
			return nil, err
		}
		if seen[class] {
			continue
		}
		seen[class] = true
		classes = append(classes, class)
	}
	if len(classes) == 0 {
		return nil, store.ET1("query", "E-MISSING-REQUIRED", "from", "from resolves to no class")
	}
	return classes, nil
}

// resolveFromTarget resolves one FROM entry to a register class ID.
func (e *Executor) resolveFromTarget(target string) (string, error) {
	scheme, path, hasScheme := strings.Cut(target, "://")
	if hasScheme {
		lower := strings.ToLower(scheme)
		if registrySchemes[lower] {
			return "", store.ET1("query", "E-REGISTRY-SURFACE", target,
				"registry-mode FROM target "+target+" is recognised (IA-04 §16) but the registry "+
					"provider surface is not realised in ECOS-F:6; the query fails closed and "+
					"no registry metadata capability is advertised (§18.3)")
		}
		class, ok := e.classScheme[lower]
		if !ok {
			return "", store.ET1("query", "E-UNKNOWN-FIELD", target,
				"knowledge FROM scheme "+scheme+" resolves to no register class")
		}
		if path != "**" && path != "*" {
			return "", store.ET1("query", "E-MALFORMED-VALUE", target,
				"knowledge FROM path must be ** or * (the provider estate is flat); got "+path)
		}
		return class, nil
	}
	if _, ok := e.classFields[target]; !ok {
		return "", store.ET1("query", "E-UNKNOWN-FIELD", target,
			"FROM target "+target+" is not a register class")
	}
	return target, nil
}

// parseUsing validates the USING evaluation context (§4): a sequence whose
// entries carry a scheme from the closed context set.
func parseUsing(value *yaml.Node) ([]string, error) {
	if value.Kind != yaml.SequenceNode {
		return nil, store.ET1("query", "E-MALFORMED-VALUE", "using",
			"using must be a sequence of evaluation-context entries")
	}
	var using []string
	seen := map[string]bool{}
	for _, item := range value.Content {
		if item.Kind != yaml.ScalarNode || item.Tag == "!!null" || item.Value == "" {
			return nil, store.ET1("query", "E-MALFORMED-VALUE", "using",
				"using entries must be non-empty scalars")
		}
		scheme, _, _ := strings.Cut(item.Value, ":")
		if !usingSchemes[strings.ToLower(scheme)] {
			return nil, store.ET1("query", "E-ENUM-MEMBERSHIP", "using",
				fmt.Sprintf("using scheme %q is outside the IA-04 §4.2 evaluation-context set", scheme))
		}
		if seen[item.Value] {
			continue
		}
		seen[item.Value] = true
		using = append(using, item.Value)
	}
	return using, nil
}

// parseWhere parses the conjunctive WHERE items (§5, §6).
func parseWhere(value *yaml.Node) ([]Filter, error) {
	if value.Kind != yaml.SequenceNode {
		return nil, store.ET1("query", "E-MALFORMED-VALUE", "where",
			"where must be a sequence of filter criteria")
	}
	var filters []Filter
	for _, item := range value.Content {
		if item.Kind != yaml.ScalarNode || item.Tag == "!!null" || strings.TrimSpace(item.Value) == "" {
			return nil, store.ET1("query", "E-MALFORMED-VALUE", "where",
				"where entries must be non-empty scalars")
		}
		f, err := parseFilter(item.Value)
		if err != nil {
			return nil, err
		}
		filters = append(filters, f)
	}
	return filters, nil
}

// parseFilter parses one filter string into (field, op, value). The
// operator scan honours backslash escaping: an escaped operator character
// is literal data (§12), never an operator.
func parseFilter(raw string) (Filter, error) {
	field, op, value, err := splitFilter(raw)
	if err != nil {
		return Filter{}, err
	}
	if err := rejectBooleanOperators(raw); err != nil {
		return Filter{}, err
	}
	f := Filter{Op: op}
	f.Field, err = unescape(field)
	if err != nil {
		return Filter{}, err
	}
	if strings.TrimSpace(f.Field) == "" {
		return Filter{}, store.ET1("query", "E-MALFORMED-VALUE", "where",
			"filter field is empty: "+raw)
	}
	switch op {
	case "in":
		f.Values, err = parseMembershipList(value)
		if err != nil {
			return Filter{}, err
		}
	default:
		f.Value, err = unescape(value)
		if err != nil {
			return Filter{}, err
		}
	}
	return f, nil
}

// splitFilter locates the first unescaped operator token or the set-
// membership ` in ` form. Two-character operators are matched before their
// one-character prefixes.
func splitFilter(raw string) (field, op, value string, err error) {
	// Set membership: `field in [..]` (§6.4).
	if i := unescapedIndex(raw, " in "); i >= 0 {
		return raw[:i], "in", raw[i+4:], nil
	}
	ops := []string{"~=", "^=", "$=", "!=", ">=", "<=", "=", ">", "<"}
	best := len(raw)
	bestOp := ""
	for _, op := range ops {
		if i := unescapedIndex(raw, op); i >= 0 && i < best {
			best, bestOp = i, op
		}
	}
	if bestOp == "" {
		return "", "", "", store.ET1("query", "E-UNKNOWN-OPERATOR", raw,
			"filter carries no IA-04 §6 operator (= != > >= < <= ~= ^= $= in); "+
				"boolean expression parsing is excluded (IA-04 §5.3)")
	}
	return raw[:best], bestOp, raw[best+len(bestOp):], nil
}

// unescapedIndex returns the index of the first occurrence of sep that is
// not preceded by a backslash escape, or -1. A backslash consumes the
// following character, so \\ hides both the escape character and a
// following operator character.
func unescapedIndex(s, sep string) int {
	for i := 0; i+len(sep) <= len(s); {
		if s[i] == '\\' {
			i += 2
			continue
		}
		if strings.HasPrefix(s[i:], sep) {
			return i
		}
		i++
	}
	return -1
}

// rejectBooleanOperators enforces §5.3: explicit AND and OR operators are
// not part of IA-04 Version 1. Whole-word uppercase tokens anywhere in the
// filter fail closed (lowercase text is ordinary data).
func rejectBooleanOperators(raw string) error {
	for _, token := range []string{" AND ", " OR "} {
		if strings.Contains(raw, token) || strings.HasPrefix(raw, strings.Trim(token, " ")+" ") ||
			strings.HasSuffix(raw, " "+strings.Trim(token, " ")) || raw == strings.Trim(token, " ") {
			return store.ET1("query", "E-BOOLEAN-OPERATOR", raw,
				"explicit boolean operators are not part of IA-04 Version 1 (§5.3): "+
					"WHERE is conjunctive and boolean expression parsing is excluded; fail closed")
		}
	}
	return nil
}

// escapeSet is the closed §12 literal-data escape set: an escaped operator
// or structure character unescapes to itself; no shadow field is created.
var escapeSet = map[byte]bool{
	'\\': true,
	'=':  true,
	'~':  true,
	'^':  true,
	'$':  true,
	'<':  true,
	'>':  true,
	'!':  true,
	';':  true,
	'[':  true,
	']':  true,
	',':  true,
}

// unescape renders §12-escaped literal data. Unknown escape sequences fail
// closed; an unescaped trailing backslash fails closed.
func unescape(s string) (string, error) {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' {
			b.WriteByte(s[i])
			continue
		}
		if i+1 >= len(s) {
			return "", store.ET1("query", "E-MALFORMED-VALUE", "where",
				"filter carries a trailing escape character with nothing to unescape: "+s)
		}
		if !escapeSet[s[i+1]] {
			return "", store.ET1("query", "E-MALFORMED-VALUE", "where",
				fmt.Sprintf("filter carries an unknown escape sequence \\%c (§12 unescapes only "+
					"operator and structure characters to literal data)", s[i+1]))
		}
		b.WriteByte(s[i+1])
		i++
	}
	return b.String(), nil
}

// parseMembershipList parses the §6.4 set-membership operand [a,b,c]. The
// brackets are structural; elements are unescaped literal data separated
// by (unescaped) commas.
func parseMembershipList(raw string) ([]string, error) {
	trimmed := strings.TrimSpace(raw)
	if !strings.HasPrefix(trimmed, "[") || !strings.HasSuffix(trimmed, "]") {
		return nil, store.ET1("query", "E-MALFORMED-VALUE", "where",
			"set-membership operand must be a [a,b,c] bracketed list: "+raw)
	}
	inner := trimmed[1 : len(trimmed)-1]
	var values []string
	start := 0
	for i := 0; i <= len(inner); i++ {
		if i == len(inner) || (inner[i] == ',' && !escapedAt(inner, i)) {
			elem, err := unescape(inner[start:i])
			if err != nil {
				return nil, err
			}
			values = append(values, elem)
			start = i + 1
		}
	}
	if values == nil {
		values = []string{}
	}
	return values, nil
}

// escapedAt reports whether the byte at index i is preceded by an unbroken
// run of exactly one backslash escape (i.e. it is escaped).
func escapedAt(s string, i int) bool {
	if i == 0 || s[i-1] != '\\' {
		return false
	}
	// Count consecutive backslashes: an even count means the backslash is
	// itself escaped and the character is not.
	count := 0
	for j := i - 1; j >= 0 && s[j] == '\\'; j-- {
		count++
	}
	return count%2 == 1
}

// parseSort parses the multi-level SORT items (§13): `Field asc|desc`, the
// first listed key primary.
func parseSort(value *yaml.Node) ([]SortKey, error) {
	if value.Kind != yaml.SequenceNode {
		return nil, store.ET1("query", "E-MALFORMED-VALUE", "sort",
			"sort must be a sequence of ordering statements")
	}
	var keys []SortKey
	for _, item := range value.Content {
		if item.Kind != yaml.ScalarNode || item.Tag == "!!null" || strings.TrimSpace(item.Value) == "" {
			return nil, store.ET1("query", "E-MALFORMED-VALUE", "sort",
				"sort entries must be non-empty scalars")
		}
		raw := strings.TrimSpace(item.Value)
		idx := strings.LastIndex(raw, " ")
		if idx < 0 {
			return nil, store.ET1("query", "E-MALFORMED-VALUE", "sort",
				"sort entry must carry an asc|desc direction: "+raw)
		}
		field, dir := raw[:idx], raw[idx+1:]
		switch strings.ToLower(dir) {
		case "asc":
			keys = append(keys, SortKey{Field: field})
		case "desc":
			keys = append(keys, SortKey{Field: field, Desc: true})
		default:
			return nil, store.ET1("query", "E-ENUM-MEMBERSHIP", "sort",
				fmt.Sprintf("sort direction %q is outside the asc|desc set (IA-04 §13)", dir))
		}
	}
	return keys, nil
}

// parseLimit parses the §14 constraint: a non-negative integer scalar.
func parseLimit(value *yaml.Node) (int, error) {
	if value.Kind != yaml.ScalarNode || value.Tag != "!!int" {
		return 0, store.ET1("query", "E-MALFORMED-VALUE", "limit",
			"limit must be an integer scalar")
	}
	limit, err := strconv.Atoi(value.Value)
	if err != nil || limit < 0 {
		return 0, store.ET1("query", "E-MALFORMED-VALUE", "limit",
			"limit must be a non-negative integer: "+value.Value)
	}
	return limit, nil
}
