// Package wordpass
// Day 8
package wordpass

import (
	"fmt"
	"strconv"
	"strings"
)

func Solution(input string, part int) (any, error) {
	seed, start, length := parseParams(input)

	if part == 2 {
		start += 100_000_000_000_000
	}

	i := 0
	pwString := seed
	for {
		pwString = pwString + reverseString(pwString[i:2*i+1])
		if len(pwString) >= start+length {
			return pwString[start : start+length], nil
		}
		fmt.Println(i)
		fmt.Println(len(pwString))
		i++
	}
}

func parseParams(input string) (string, int, int) {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	seed := strings.TrimSpace(lines[0])[6:]
	start, _ := strconv.Atoi(strings.TrimSpace(lines[1])[16:])
	length, _ := strconv.Atoi(strings.TrimSpace(lines[2])[17:])

	return seed, start - 1, length
}

func reverseString(input string) string {
	runes := []rune(input)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}
