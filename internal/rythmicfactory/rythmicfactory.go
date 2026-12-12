// Package rythmicfactory
// day 5
package rythmicfactory

import (
	"strconv"
	"strings"
)

var (
	buttons []button
	results map[string]struct{}
)

func init() {
	results = make(map[string]struct{})
}

func Solution(input string, part int) (int, error) {
	buttons = getButtons(input)
	if part == 1 {
		return partOne()
	}
	return sumBranch("0"), nil
}

func getButtons(input string) []button {
	var btn button
	var value int
	for rawButton := range strings.SplitSeq(strings.TrimSpace(input), " ") {
		rawButton = strings.Trim(rawButton, "[]")
		switch first := rawButton[0]; first {
		case '*':
			value, _ = strconv.Atoi(string(rawButton[1]))
			btn = &multButton{Value: value}
		case '/':
			value, _ = strconv.Atoi(string(rawButton[1]))
			btn = &divButton{Value: value}
		case 'o':
			btn = &octButton{}
		case 'b':
			btn = &bkspButton{}
		default:
			if len(rawButton) == 1 {
				value, _ = strconv.Atoi(rawButton)
				btn = &appendButton{Value: strconv.Itoa(value)}
			} else {
				btn = &replButton{ValueFrom: string(rawButton[0]), ValueTo: string(rawButton[3])}
			}
		}
		buttons = append(buttons, btn)
	}
	return buttons
}

func partOne() (int, error) {
	total := 0
	for _, firstBtn := range buttons {
		for _, secondBtn := range buttons {
			for _, thirdBtn := range buttons {
				res := thirdBtn.Press(secondBtn.Press(firstBtn.Press("0")))
				_, exists := results[res]
				if exists {
					continue
				}
				val, _ := strconv.Atoi(res)
				total += val
				results[res] = struct{}{}
			}
		}
	}
	return total, nil
}

func sumBranch(v string) int {
	_, exists := results[v]
	if exists {
		return 0
	}

	results[v] = struct{}{}
	total, _ := strconv.Atoi(v)

	for _, btn := range buttons {
		total += sumBranch(constrainedExec(v, btn, 4))
	}
	return total
}
