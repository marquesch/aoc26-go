package wordpass

import (
	"testing"

	"github.com/marquesch/aoc26-go/internal/testutil"
)

func TestSolution(t *testing.T) {
	cases := []testutil.TestCase{
		{
			Name:     "abcde",
			Part:     1,
			Input:    "Seed: abcde\nPassword start: 60\nPassword length: 8",
			Expected: "dceacbed",
		},
	}

	testutil.RunTests(Solution, cases, t)
}
