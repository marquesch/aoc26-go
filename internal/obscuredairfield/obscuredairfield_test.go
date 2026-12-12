package obscuredairfield

import (
	"testing"

	"github.com/marquesch/aoc26-go/internal/testutil"
)

func TestSolution(t *testing.T) {
	cases := []testutil.TestCase{
		{
			Name:     "7-8\n6-9,8\n1-4,6\n5-7,6,2\n9-2,4\n3-1\n8-3",
			Part:     1,
			Input:    "7-8\n6-9,8\n1-4,6\n5-7,6,2\n9-2,4\n3-1\n8-3",
			Expected: 6,
		},
	}

	testutil.RunTests(Solution, cases, t)
}
