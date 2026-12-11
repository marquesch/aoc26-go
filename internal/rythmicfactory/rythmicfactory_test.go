package rythmicfactory

import (
	"testing"

	"github.com/marquesch/aoc26-go/internal/testutil"
)

func TestSolution(t *testing.T) {
	cases := []testutil.TestCase{
		{
			Name:     "[9] [*9] [/2] [1->9] [oct] [bksp]",
			Part:     1,
			Input:    "[9] [*9] [/2] [1->9] [oct] [bksp]",
			Expected: 4268,
		},
		{
			Name:     "[9] [*9] [/2] [1->9] [oct] [bksp]",
			Part:     2,
			Input:    "[9] [*9] [/2] [1->9] [oct] [bksp]",
			Expected: 35332647,
		},
	}

	testutil.RunTests(Solution, cases, t)
}
