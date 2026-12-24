package integers

import "testing"

func TestHexLetters(t *testing.T) {
	check(t, HexLetters, []testCase[int]{
		{"lower_bound", 1000000000, 4},
		{"digits_only", 1342177280, 0},
		{"letters_only", 4294967295, 8},
		{"upper_bound", 9999999999, 4},
		{"short", 999999999, -1},
		{"long", 10000000000, -1},
	})
}

func TestBinaryPairs(t *testing.T) {
	check(t, BinaryPairs, []testCase[Transitions]{
		{"zero", 0, Transitions{0, 0}},
		{"ones", 7, Transitions{0, 0}},
		{"one_change", 8, Transitions{0, 1}},
		{"overlap", 10, Transitions{1, 2}},
		{"negative", -21, Transitions{2, 2}},
	})
}
