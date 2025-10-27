package main_test

import(
	"fib-memo"
	"testing"
)

func TestTestMemoFib2(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		t *testing.T
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			main.TestMemoFib2(tt.t)
		})
	}
}
