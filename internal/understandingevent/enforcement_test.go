package understandingevent

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/store"
)

// WS-B-2 M-B2-3 verification estate (event runtime half): the RS-2
// construction floor and the attribution validator refuse anonymous,
// ambiguous (blank-principal) and missing attribution with typed ET-1
// errors — every execution is attributable at the runtime boundary.

// RAT-B2-3 (event half): the construction floor refuses an event that
// carries no attribution — anonymous execution is impossible at the RS-2
// runtime boundary.
func TestMB23RuntimeAnonymousRefusal(t *testing.T) {
	e, err := NewEvent("fa-understanding-event-600")
	if err != nil {
		t.Fatalf("new event: %v", err)
	}
	err = ValidateConstruction(e)
	if err == nil || !store.IsET1(err) {
		t.Fatalf("construction floor accepts an unattributed event or is untyped: %v", err)
	}
	if !strings.Contains(err.Error(), "Attribution") {
		t.Fatalf("floor refusal does not disclose Attribution: %v", err)
	}
}

// RAT-B2-3A/3B (event half): every DP-ID-E role is mandatory — a missing
// or whitespace-only (blank principal) role is refused with the role
// named, typed and fail closed. A blank principal is unaccountable: it
// answers neither "who is this?" nor "who did this?".
func TestMB23RuntimeMissingAndBlankRefusals(t *testing.T) {
	roles := []struct{ name string }{
		{"Requested By"}, {"Executed By"}, {"Reviewed By"}, {"Approved By"},
	}
	base := Attribution{
		RequestedBy: "requested-by-principal",
		ExecutedBy:  "understanding-runtime",
		ReviewedBy:  "governance-review",
		ApprovedBy:  "owning-system",
	}
	blankValue := map[string]string{
		"Requested By": "",
		"Executed By":  "   ",
		"Reviewed By":  "\t",
		"Approved By":  "\n",
	}
	for _, r := range roles {
		missing := base
		clear(&missing, r.name)
		if err := missing.Validate(); err == nil || !store.IsET1(err) {
			t.Fatalf("%s missing: not a typed refusal: %v", r.name, err)
		} else if !strings.Contains(err.Error(), r.name) {
			t.Fatalf("%s missing: refusal does not name the role: %v", r.name, err)
		}

		blank := base
		blanket(&blank, r.name, blankValue[r.name])
		if err := blank.Validate(); err == nil || !store.IsET1(err) {
			t.Fatalf("%s blank: not a typed refusal: %v", r.name, err)
		} else if !strings.Contains(err.Error(), r.name) {
			t.Fatalf("%s blank: refusal does not name the role: %v", r.name, err)
		}
	}
}

func clear(a *Attribution, role string) {
	switch role {
	case "Requested By":
		a.RequestedBy = ""
	case "Executed By":
		a.ExecutedBy = ""
	case "Reviewed By":
		a.ReviewedBy = ""
	case "Approved By":
		a.ApprovedBy = ""
	}
}

func blanket(a *Attribution, role, value string) {
	switch role {
	case "Requested By":
		a.RequestedBy = value
	case "Executed By":
		a.ExecutedBy = value
	case "Reviewed By":
		a.ReviewedBy = value
	case "Approved By":
		a.ApprovedBy = value
	}
}
