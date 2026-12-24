package integers

import "testing"

func TestEqualHalves(t *testing.T) {
	check(t, EqualHalves, []testCase[bool]{
		{"equal", 123321, true},
		{"different", 123322, false},
		{"negative", -900009, true},
		{"short", 12345, false},
		{"long", 1233210, false},
	})
}

func TestOctalPalindrome(t *testing.T) {
	check(t, OctalPalindrome, []testCase[bool]{
		{"palindrome", 0o1221, true},
		{"outer", 0o1223, false},
		{"inner", 0o1231, false},
		{"short", 0o777, false},
		{"long", 0o10001, false},
	})
}

func TestEvenOddSums(t *testing.T) {
	check(t, EvenOddSums, []testCase[DigitSums]{
		{"mixed", 12345678, DigitSums{20, 16}},
		{"even", 22220000, DigitSums{8, 0}},
		{"odd", 11111111, DigitSums{0, 8}},
		{"short", 9999999, DigitSums{-1, -1}},
		{"long", 100000000, DigitSums{-1, -1}},
	})
}
