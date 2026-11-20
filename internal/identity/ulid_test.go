package identity

import "testing"

func TestIsULIDAcceptsCanonical(t *testing.T) {
	valid := []string{
		"01ARZ3NDEKTSV4RRFFQ69G5FAV", // canonical reference example
		"00000000000000000000000000", // zero timestamp is structurally valid
		"7ZZZZZZZZZZZZZZZZZZZZZZZZZ", // maximum timestamp head (first char = 7)
	}
	for _, s := range valid {
		if !IsULID(s) {
			t.Errorf("IsULID(%q) = false, want true", s)
		}
	}
}

func TestIsULIDRejectsMalformed(t *testing.T) {
	invalid := []string{
		"",                            // empty
		"01ARZ3NDEKTSV4RRFFQ69G5FA",   // too short
		"01ARZ3NDEKTSV4RRFFQ69G5FAVV", // too long
		"01ARZ3NDEKTSV4RRFFQ69G5FAI",  // excluded letter I
		"01ARZ3NDEKTSV4RRFFQ69G5FAL",  // excluded letter L
		"01ARZ3NDEKTSV4RRFFQ69G5FAO",  // excluded letter O
		"01ARZ3NDEKTSV4RRFFQ69G5FAU",  // excluded letter U
		"01arz3ndektsv4rrffq69g5fav",  // lowercase: rejected, never folded
		"81ARZ3NDEKTSV4RRFFQ69G5FAV",  // first char decodes to 8 > 7 (timestamp overflow)
		"ZZARZ3NDEKTSV4RRFFQ69G5FAV",  // first char decodes to 31 > 7
		"01ARZ3NDEKTSV4RRFFQ69G5FA-",  // non-alphabet character
		"01ARZ3NDEKTSV4RRFFQ69G5FüV",  // non-ASCII
	}
	for _, s := range invalid {
		if IsULID(s) {
			t.Errorf("IsULID(%q) = true, want false", s)
		}
	}
}
