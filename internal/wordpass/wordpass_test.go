package wordpass

import (
	"testing"

	"github.com/marquesch/aoc26-go/internal/testutil"
)

type getReversedStringBetweenTestCase struct {
	name     string
	seed     string
	a, b     int
	expected string
}

func TestSolution(t *testing.T) {
	cases := []testutil.TestCase{
		{
			Name:     "abcde",
			Part:     1,
			Input:    "Seed: abcde\nPassword start: 60\nPassword length: 8",
			Expected: "dceacbed",
		},
		{
			Name:     "abcde",
			Part:     2,
			Input:    "Seed: abcde\nPassword start: 60\nPassword length: 8",
			Expected: "edebcaac",
		},
	}

	testutil.RunTests(Solution, cases, t)
}

func TestGetPasswordStringBetween(t *testing.T) {
	cases := []getReversedStringBetweenTestCase{
		{
			name:     "abcde,0,5",
			seed:     "abcde",
			a:        0,
			b:        5,
			expected: "abcde",
		},
		{
			name:     "abcde,5,7",
			seed:     "abcde",
			a:        5,
			b:        7,
			expected: "ac",
		},
		{
			name:     "abcde,6,7",
			seed:     "abcde",
			a:        6,
			b:        8,
			expected: "cb",
		},
		{
			name:     "abcde,5,9",
			seed:     "abcde",
			a:        5,
			b:        9,
			expected: "acbe",
		},
		{
			name:     "abcde,39,44",
			seed:     "abcde",
			a:        39,
			b:        44,
			expected: "ebbed",
		},
		{
			name:     "abcde,59,67",
			seed:     "abcde",
			a:        59,
			b:        67,
			expected: "dceacbed",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			res := calculatePasswordBetween(c.seed, c.a, c.b)
			if c.expected != res {
				t.Errorf("expected %s, got %s", c.expected, res)
			}
		})
	}
}

func TestReverseString(t *testing.T) {
	cases := map[string]string{
		"edcba": "abcde",
		"abcde": "edcba",
		"ab":    "ba",
		"a":     "a",
	}
	for input, exp := range cases {
		t.Run(input, func(t *testing.T) {
			t.Parallel()
			res := reverseString(input)
			if exp != res {
				t.Errorf("expected %s, got %s", exp, res)
			}
		})
	}
}
