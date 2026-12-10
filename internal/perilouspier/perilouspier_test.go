package perilouspier

import (
	"testing"

	"github.com/marquesch/aoc26-go/internal/testutil"
)

func TestSolution(t *testing.T) {
	cases := []testutil.TestCase{
		{
			Name:     "rgbrgbrgbr",
			Part:     1,
			Input:    "rgbrgbrgbr",
			Expected: 3,
		},
		{
			Name:     "?rv",
			Part:     1,
			Input:    "?rv",
			Expected: 2,
		},
		{
			Name:     "o??v???y",
			Part:     1,
			Input:    "o??v???y",
			Expected: 5,
		},
		{
			Name:     "??bg?v??",
			Part:     1,
			Input:    "??bg?v??",
			Expected: 1,
		},
		{
			Name:     "???",
			Part:     1,
			Input:    "???",
			Expected: 1,
		},
		{
			Name:     "part 1",
			Part:     1,
			Input:    "rgbrgbrgbr\n?rv\no??v???y\n??bg?v??\n??b?????\n???",
			Expected: 16,
		},
		{
			Name:     "part 2",
			Part:     2,
			Input:    "rgbrgbrgbr\n?rv\no??v???y\n??bg?v??\n??b?????\n???",
			Expected: 47,
		},
	}

	testutil.RunTests(Solution, cases, t)
}
