package dustyshed

import (
	"testing"

	"github.com/marquesch/aoc26-go/internal/testutil"
)

func TestSolution(t *testing.T) {
	cases := []testutil.TestCase{
		{
			Name:     "part 1",
			Part:     1,
			Input:    "57\n57\n55\n57\n76\n78\n57\n45\n43\n78\n43\n76\n43\n78\n57\n45\n57\n76\n43\n43\n76",
			Expected: 186276,
		},
		{
			Name:     "part 2",
			Part:     2,
			Input:    "57\n57\n55\n57\n76\n78\n57\n45\n43\n78\n43\n76\n43\n78\n57\n45\n57\n76\n43\n43\n76",
			Expected: 193050,
		},
	}

	testutil.RunTests(Solution, cases, t)
}
