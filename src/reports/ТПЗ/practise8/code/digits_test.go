package integers

import "testing"

func TestDigitSum(t *testing.T) {
	check(t, DigitSum, []testCase[int]{
		{"zero", 0, 0},
		{"one", 1, 1},
		{"leading_one", 1023, 6},
		{"negative", -507, 12},
		{"min_int64", -9223372036854775808, 89},
	})
}

func TestMaxDigit(t *testing.T) {
	check(t, MaxDigit, []testCase[int]{
		{"zero", 0, 0},
		{"middle", 193, 9},
		{"negative", -823, 8},
		{"last", 127, 7},
	})
}

func TestMinPositions(t *testing.T) {
	check(t, MinPositions, []testCase[[]int]{
		{"zero", 0, []int{1}},
		{"all_equal", 444, []int{1, 2, 3}},
		{"new_min", 332020, []int{4, 6}},
		{"negative", -121, []int{1, 3}},
	})
}
