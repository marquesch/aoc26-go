package fulminatingfarmland

import (
	"testing"

	"github.com/marquesch/aoc26-go/internal/testutil"
)

func TestSolution(t *testing.T) {
	cases := []testutil.TestCase{
		{
			Name:     "roygbv",
			Part:     1,
			Input:    "roygbv",
			Expected: 11,
		},
		{
			Name:     "vbgyor",
			Part:     1,
			Input:    "vbgyor",
			Expected: 30,
		},
		{
			Name:     "vvvvvv",
			Part:     1,
			Input:    "vvvvvv",
			Expected: 35,
		},
		{
			Name:     "vrvbvg",
			Part:     2,
			Input:    "vrvbvg",
			Expected: 33,
		},
		{
			Name:     "groovyyoyo",
			Part:     2,
			Input:    "groovyyoyo",
			Expected: 55,
		},
		{
			Name:     "roygbvroygbvroygbv",
			Part:     2,
			Input:    "roygbvroygbvroygbv",
			Expected: 103,
		},
	}

	testutil.RunTests(Solution, cases, t)
}
