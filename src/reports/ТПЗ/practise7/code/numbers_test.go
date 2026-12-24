package numbers

import "testing"

func TestIsEven(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want bool
	}{
		{name: "negative_even", n: -4, want: true},
		{name: "negative_odd", n: -3, want: false},
		{name: "zero", n: 0, want: true},
		{name: "positive_odd", n: 5, want: false},
		{name: "positive_even", n: 8, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsEven(tt.n); got != tt.want {
				t.Errorf("IsEven(%d) = %t, want %t",
					tt.n, got, tt.want)
			}
		})
	}
}

func TestSign(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want int
	}{
		{name: "negative", n: -7, want: -1},
		{name: "zero", n: 0, want: 0},
		{name: "positive", n: 9, want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Sign(tt.n); got != tt.want {
				t.Errorf("Sign(%d) = %d, want %d",
					tt.n, got, tt.want)
			}
		})
	}
}
