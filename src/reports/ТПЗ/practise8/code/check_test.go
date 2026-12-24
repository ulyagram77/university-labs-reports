package integers

import (
	"reflect"
	"testing"
)

type testCase[T any] struct {
	name string
	n    int64
	want T
}

func check[T any](t *testing.T, f func(int64) T,
	cases []testCase[T]) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := f(tc.n)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("n=%d: got %v, want %v",
					tc.n, got, tc.want)
			}
		})
	}
}
