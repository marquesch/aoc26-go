// Package wordpass
// Day 8
package wordpass

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func Solution(input string, part int) (any, error) {
	seed, start, length := parseParams(input)

	if part == 2 {
		start += 100_000_000_000_000
	}

	return calculatePasswordBetween(seed, start, start+length), nil
}

func parseParams(input string) (string, int, int) {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	seed := strings.TrimSpace(lines[0])[6:]
	start, _ := strconv.Atoi(strings.TrimSpace(lines[1])[16:])
	length, _ := strconv.Atoi(strings.TrimSpace(lines[2])[17:])

	return seed, start, length
}

func reverseString(input string) string {
	runes := []rune(input)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func calculatePasswordBetween(seed string, a, b int) (rev string) {
	fmt.Printf("[%d, %d) -> %s\n", a, b, "abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccdceacbedeacc"[a:b])
	defer func() { fmt.Printf("[%d, %d) <- %s\n", a, b, rev) }()
	seedLen := len(seed)
	if b <= seedLen {
		return seed[a:b]
	}

	i := int(math.Ceil(solveForX(1, 1, -2*(b-seedLen))))
	lastIdx := seedLen + (i*i+i)/2
	initialIdx := lastIdx - i
	fmt.Printf("i: %d, last: %d, initial: %d\n", i, lastIdx, initialIdx)
	res := ""
	if a < initialIdx {
		res += calculatePasswordBetween(seed, a, initialIdx)
		res += calculatePasswordBetween(seed, initialIdx, b)
	} else {
		res += reverseString(calculatePasswordBetween(seed, i, 2*i)[a-initialIdx : b-initialIdx])
	}

	return res
}

func solveForX(a, b, c int) float64 {
	fmt.Printf("solveForX: %f\n", (-float64(b)+math.Sqrt(float64(b*b-4*a*c)))/2*float64(a))
	return (-float64(b) + math.Sqrt(float64(b*b-4*a*c))) / 2 * float64(a)
}
