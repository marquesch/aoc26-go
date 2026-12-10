package foggyforest

import (
	"testing"

	"github.com/marquesch/aoc26-go/internal/testutil"
)

func TestSolution(t *testing.T) {
	cases := []testutil.TestCase{
		{
			Name:     ".#..#\n.....\n.....\n.#..#\n.....",
			Part:     1,
			Input:    ".#..#\n.....\n.....\n.#..#\n.....",
			Expected: 1,
		},
		{
			Name:     ".#..#\n.....\n.....\n.#..#\n.....",
			Part:     1,
			Input:    ".#..#\n.....\n.....\n.#..#\n.....",
			Expected: 1,
		},
		{
			Name:     ".....\n.....\n.##..\n.##..\n.....",
			Part:     1,
			Input:    ".....\n.....\n.##..\n.##..\n.....",
			Expected: 1,
		},
		{
			Name:     "#.###\n.##.#\n##.##\n.#.#.\n.##.#",
			Part:     1,
			Input:    "#.###\n.##.#\n##.##\n.#.#.\n.##.#",
			Expected: 1,
		},
		{
			Name:     "#..#\n.##.\n.##.\n#..#",
			Part:     1,
			Input:    "#..#\n.##.\n.##.\n#..#",
			Expected: 2,
		},
		{
			Name:     "#...#\n.....\n..#.#\n.....\n#.#.#",
			Part:     1,
			Input:    "#...#\n.....\n..#.#\n.....\n#.#.#",
			Expected: 2,
		},
		{
			Name:     ".##..\n.##.#\n.....\n#.##.\n..##.",
			Part:     1,
			Input:    ".##..\n.##.#\n.....\n#.##.\n..##.",
			Expected: 2,
		},
		{
			Name:     "#.#.#\n.....\n#.#.#\n.....\n#.#.#",
			Part:     1,
			Input:    "#.#.#\n.....\n#.#.#\n.....\n#.#.#",
			Expected: 5,
		},
		{
			Name:     "#####\n#####\n#####\n#####\n#####",
			Part:     1,
			Input:    "#####\n#####\n#####\n#####\n#####",
			Expected: 30,
		},
		{
			Name:     "#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#",
			Part:     2,
			Input:    "#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#",
			Expected: 6,
		},
		{
			Name:     "..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..",
			Part:     2,
			Input:    "..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..",
			Expected: 6,
		},
		{
			Name:     "#.###\n.##.#\n##.##\n.#.#.\n.##.#",
			Part:     2,
			Input:    "#.###\n.##.#\n##.##\n.#.#.\n.##.#",
			Expected: 5,
		},
		{
			Name:     "#######\n#######\n#######\n#######\n#######\n#######\n#######",
			Part:     2,
			Input:    "#######\n#######\n#######\n#######\n#######\n#######\n#######",
			Expected: 196,
		},
	}

	testutil.RunTests(Solution, cases, t)
}
