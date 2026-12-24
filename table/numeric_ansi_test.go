package table

import "testing"

func TestStyledNumberSort(t *testing.T) {
	const two = "\x1b[32m2\x1b[0m"
	for _, mode := range []SortMode{AscNumeric, AscNumericAlpha, AscAlphaNumeric} {
		if equal, before := less(two, "10", SortBy{Mode: mode}); equal || !before {
			t.Errorf("mode %v: expected styled 2 before 10", mode)
		}
	}
}
