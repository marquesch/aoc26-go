// Package foggyforest
// day 3
package foggyforest

import (
	"strings"
)

func containsAll(treeMap map[[2]int]struct{}, points ...[2]int) bool {
	for _, point := range points {
		_, exists := treeMap[point]
		if !exists {
			return false
		}
	}
	return true
}

func Solution(input string, part int) (int, error) {
	treeMap := make(map[[2]int]struct{})
	lines := strings.Split(strings.TrimSpace(input), "\n")
	size := len(lines)
	total := 0

	for i, line := range lines {
		for j, runeValue := range line {
			if runeValue != '#' {
				continue
			}
			treeMap[[2]int{j + 1, i + 1}] = struct{}{}
		}
	}
	for p := range treeMap {
		x, y := p[0], p[1]
		if x == size || y == size {
			continue
		}
		for sideLen := 1; sideLen <= size-y; sideLen++ {
			var maxRotation int
			if part == 1 {
				maxRotation = 0
			} else {
				maxRotation = min(x, sideLen-1)
			}
			for rotation := max(x+sideLen-size, 0); rotation <= maxRotation; rotation++ {
				if containsAll(
					treeMap,
					[2]int{x + sideLen - rotation, y + rotation},
					[2]int{x + sideLen - 2*rotation, y + sideLen},
					[2]int{x - rotation, y + sideLen - rotation},
				) {
					total++
				}
			}
		}
	}
	return total, nil
}
