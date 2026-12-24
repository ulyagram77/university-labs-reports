package integers

import "testing"

func TestGCD(t *testing.T) {
	tests := []struct {
		name       string
		a, b, want int64
	}{
		{"common_factor", 48, 18, 6},
		{"coprime", 17, 13, 1},
		{"equal", 9, 9, 9},
		{"reversed", 4, 20, 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := GCD(tc.a, tc.b); got != tc.want {
				t.Errorf("GCD(%d, %d) = %d, want %d",
					tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestIsPrime(t *testing.T) {
	check(t, IsPrime, []testCase[bool]{
		{"negative", -7, false},
		{"zero", 0, false},
		{"one", 1, false},
		{"two", 2, true},
		{"even", 14, false},
		{"square", 49, false},
		{"prime", 97, true},
	})
}
