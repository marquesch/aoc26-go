// Package fulminatingfarmland
// day 2
package fulminatingfarmland

var colorPos map[rune]int = map[rune]int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

func getDist(initialColor, finalColor rune) int {
	initialPos, _ := colorPos[initialColor]
	finalPos, _ := colorPos[finalColor]

	dist := finalPos - initialPos
	if dist <= 0 {
		dist += len(colorPos)
	}

	return dist
}

func partTwo(input string) int {
	dist := 0
	runesMap := map[rune]int{
		'r': 0,
		'v': 0,
		'b': 0,
		'g': 0,
		'y': 0,
		'o': 0,
	}

	for _, runeValue := range input {
		freq, _ := runesMap[runeValue]
		runesMap[runeValue] = freq + 1
	}

	runeOrder := [6]rune{'r', 'v', 'b', 'g', 'y', 'o'}

	curr := 'r'
	for _, runeValue := range runeOrder {
		runeFreq, _ := runesMap[runeValue]
		if runeFreq == 0 {
			continue
		}
		dist += getDist(curr, runeValue) + (runeFreq-1)*6
		curr = runeValue
	}
	return dist
}

func partOne(input string) int {
	dist := 0
	currRune := 'r'
	for _, runeValue := range input {
		dist += getDist(currRune, runeValue)
		currRune = runeValue
	}
	return dist
}

func Solution(input string, part int) (int, error) {
	var dist int
	if part == 1 {
		dist = partOne(input)
	} else {
		dist = partTwo(input)
	}
	return dist, nil
}
