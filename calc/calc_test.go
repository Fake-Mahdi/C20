package calc_test

import (
	"testing"

	"github.com/Fake-Mahdi/C20/calc"
)

func TestCompute(t *testing.T) {
	tests := []struct {
		a, b float64
		op   string
		want float64
		err  bool
	}{
		{4, 2, "+", 6, false},
		{4, 2, "-", 2, false},
		{4, 2, "*", 8, false},
		{4, 2, "/", 2, false},
		{4, 0, "/", 0, true},  // division by zero must error
		{4, 2, "%", 0, true},  // unknown operator
	}

	for _, tc := range tests {
		got, err := calc.Compute(tc.a, tc.op, tc.b)
		if tc.err && err == nil {
			t.Errorf("Compute(%v %s %v): expected error, got nil", tc.a, tc.op, tc.b)
		}
		if !tc.err && err != nil {
			t.Errorf("Compute(%v %s %v): unexpected error: %v", tc.a, tc.op, tc.b, err)
		}
		if !tc.err && got != tc.want {
			t.Errorf("Compute(%v %s %v) = %v, want %v", tc.a, tc.op, tc.b, got, tc.want)
		}
	}
}
