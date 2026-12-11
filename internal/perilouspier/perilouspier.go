// Package perilouspier
// day 4
package perilouspier

import (
	"slices"
	"strings"
)

func allRepeatingColors(colorMap *map[int]rune, step, size int) bool {
	for pos, color := range *colorMap {
		if !isRepeatingColor(colorMap, color, pos, step, size) {
			return false
		}
	}
	return true
}

func isRepeatingColor(colorMap *map[int]rune, color rune, startingPos, step, size int) bool {
	for i := startingPos + step; i < size; i += step {
		value, exists := (*colorMap)[i]
		if exists && value != color {
			return false
		}
	}
	return true
}

func Solution(input string, part int) (int, error) {
	total := 0

	if part == 2 {
		input = strings.Join(strings.Split(input, "\n"), "")
	}

	for line := range strings.SplitSeq(strings.TrimSpace(input), "\n") {
		colorMap := make(map[int]rune)
		size := 0
		var uniqueColors []rune
		for pos, runeValue := range strings.TrimSpace(line) {
			size++
			if runeValue == '?' {
				continue
			}
			colorMap[pos] = runeValue
			if !slices.Contains(uniqueColors, runeValue) {
				uniqueColors = append(uniqueColors, runeValue)
			}
		}

		n := max(len(uniqueColors), 1)
		for !allRepeatingColors(&colorMap, n, size) {
			n++
		}

		total += n
	}

	return total, nil
}
