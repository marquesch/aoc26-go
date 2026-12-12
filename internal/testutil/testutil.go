// Package testutil
package testutil

import (
	"testing"
)

type TestCase struct {
	Part     int
	Name     string
	Input    string
	Expected any
}

func RunTests(fn func(input string, part int) (any, error), cases []TestCase, t *testing.T) {
	for _, tt := range cases {
		t.Run(tt.Name, func(t *testing.T) {
			result, err := fn(tt.Input, tt.Part)
			if err != nil {
				t.Error(err)
			} else if result != tt.Expected {
				t.Errorf("expected %d, got %d", tt.Expected, result)
			}
		})
	}
}
