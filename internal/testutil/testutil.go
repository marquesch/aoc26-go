// Package test
package testutil

import (
	"testing"
)

type TestCase struct {
	Part     int
	Name     string
	Input    string
	Expected int
}

func RunTests(fn func(input string, part int) (int, error), cases []TestCase, t *testing.T) {
	for _, tt := range cases {
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()
			result, err := fn(tt.Input, tt.Part)
			if err != nil {
				t.Error(err)
			} else if result != tt.Expected {
				t.Errorf("expected %d, got %d", tt.Expected, result)
			}
		})
	}
}
