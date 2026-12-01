package repository

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/chorais/lattice/internal/store"
)

// Pagination (PAG): deterministic, stateless, cursor-based paging over the
// canonical general-enumeration listing (PAG-1, GE-9 composition). Cursors
// are opaque position tokens (PAG-2): stateless, non-authoritative, and
// never carrying truth. Page-size discipline is declared and enforced
// (PAG-7). Cursors are scope-safe: a cursor bound for another scope is
// refused, never silently reinterpreted (PAG-5).
//
// Realised pagination posture (PAG-6 posture (a), declared under
// AUTHORITY-ECOS-F-11-3-COMMISSION-01 and recorded in the realisation
// deliverable): a page is a deterministic slice over the canonical
// listing of the population as it exists at read time. A cursor does not
// freeze a snapshot; a page re-derived after population change reflects the
// changed population deterministically. Consumers requiring a frozen
// population capture the listing digest separately.

// Scope bounds a pagination request to the whole repository or one contract
// class (PAG-8).
type Scope struct {
	all   bool
	class string
}

// ScopeAll bounds a pagination request to the whole repository.
func ScopeAll() Scope { return Scope{all: true} }

// ScopeClass bounds a pagination request to one contract class. The class
// must be a safe enumeration argument (PAG-8).
func ScopeClass(class string) (Scope, error) {
	if err := store.ValidateEnumerationClass(class); err != nil {
		return Scope{}, store.ET1(opPage, RulePageScope, "class",
			"pagination scope class is not a safe enumeration argument: "+class)
	}
	return Scope{class: class}, nil
}

// contains reports whether a record reference falls within the scope.
func (s Scope) contains(ref store.RecordRef) bool {
	return s.all || s.class == ref.Class
}

// Page is one deterministic page of the canonical listing.
type Page struct {
	// Scope is the scope the page was derived under.
	Scope Scope
	// Refs are the page's record references in canonical order.
	Refs []store.RecordRef
	// NextCursor is the position token for the next page, empty when the
	// range is exhausted (PAG-5: an exhausted range yields a legitimate
	// empty page).
	NextCursor string
	// Exhausted reports whether no further records remain in the range.
	Exhausted bool
	// Posture discloses the governing register posture (RM-11).
	Posture Posture
}

// pageCursor is the stateless position token (PAG-2). Only scalar
// position fields are encoded: a cursor carries no truth, no authority and
// no governance content.
type pageCursor struct {
	Class string `json:"c"`
	ID    string `json:"i"`
}

func encodeCursor(c pageCursor) (string, error) {
	raw, err := json.Marshal(c)
	if err != nil {
		return "", store.ET1(opPage, RulePageCursor, "cursor", "cursor encoding failed: "+err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func decodeCursor(token string) (pageCursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return pageCursor{}, store.ET1(opPage, RulePageCursor, "cursor", "cursor is not a valid position token")
	}
	var c pageCursor
	if err := json.Unmarshal(raw, &c); err != nil {
		return pageCursor{}, store.ET1(opPage, RulePageCursor, "cursor", "cursor payload is not a valid position token")
	}
	if store.ContainsUnsafeComponent(c.Class) {
		return pageCursor{}, store.ET1(opPage, RulePageCursor, "class",
			"cursor class component is unsafe: "+c.Class)
	}
	if store.ContainsUnsafeComponent(c.ID) {
		return pageCursor{}, store.ET1(opPage, RulePageCursor, "id",
			"cursor identity component is unsafe: "+c.ID)
	}
	return c, nil
}

// Page returns one deterministic page of the canonical listing within the
// scope (PAG-1). An empty cursorToken starts the range. pageSize must lie
// within the declared discipline (PAG-7).
func (l *Layer) Page(scope Scope, cursorToken string, pageSize int) (Page, error) {
	if pageSize <= 0 {
		return Page{}, store.ET1(opPage, RulePageSize, "pageSize",
			fmt.Sprintf("page size must be positive; got %d", pageSize))
	}
	if pageSize > l.maxPageSize {
		return Page{}, store.ET1(opPage, RulePageSize, "pageSize",
			fmt.Sprintf("page size %d exceeds the declared bound %d (PAG-7)", pageSize, l.maxPageSize))
	}

	refs, err := l.EnumerateAll()
	if err != nil {
		return Page{}, err
	}

	start := 0
	if cursorToken != "" {
		c, err := decodeCursor(cursorToken)
		if err != nil {
			return Page{}, err
		}
		cursorRef := store.RecordRef{Class: c.Class, ID: c.ID}
		// Scope safety (PAG-5): a cursor bound for another scope is refused.
		if !scope.contains(cursorRef) {
			return Page{}, store.ET1(opPage, RulePageCursor, "cursor",
				"cursor position is outside the page scope")
		}
		start = -1
		for i, ref := range refs {
			if store.LessRecordRef(cursorRef, ref) {
				start = i
				break
			}
		}
		if start == -1 {
			// The cursor position is at or past the end of the range: a
			// legitimate exhausted page (PAG-5), never success-shaped data.
			return Page{Scope: scope, Refs: []store.RecordRef{}, Exhausted: true, Posture: l.Posture()}, nil
		}
	}

	end := start + pageSize
	if end > len(refs) {
		end = len(refs)
	}
	pageRefs := append([]store.RecordRef{}, refs[start:end]...)

	page := Page{Scope: scope, Refs: pageRefs, Exhausted: end >= len(refs), Posture: l.Posture()}
	if !page.Exhausted {
		token, err := encodeCursor(pageCursor{Class: pageRefs[len(pageRefs)-1].Class, ID: pageRefs[len(pageRefs)-1].ID})
		if err != nil {
			return Page{}, err
		}
		page.NextCursor = token
	}
	return page, nil
}
