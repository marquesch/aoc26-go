// Package rythmicfactory
// day 5
package rythmicfactory

import (
	"strconv"
	"strings"
)

type button interface {
	Press(string) string
}

type appendButton struct {
	Value string
}

func (b *appendButton) Press(v string) string {
	if v == "0" {
		return b.Value
	}
	return v + b.Value
}

type multButton struct {
	Value int
}

func (b *multButton) Press(v string) string {
	val, _ := strconv.Atoi(v)
	return strconv.Itoa(val * b.Value)
}

type divButton struct {
	Value int
}

func (b *divButton) Press(v string) string {
	val, _ := strconv.Atoi(v)
	return strconv.Itoa(val / b.Value)
}

type replButton struct {
	ValueFrom string
	ValueTo   string
}

func (b *replButton) Press(v string) string {
	return strings.ReplaceAll(v, b.ValueFrom, b.ValueTo)
}

type octButton struct{}

func (b *octButton) Press(v string) string {
	val, _ := strconv.Atoi(v)
	return strconv.FormatInt(int64(val), 8)
}

type bkspButton struct{}

func (b *bkspButton) Press(v string) string {
	v = v[:len(v)-1]
	if v == "" {
		v = "0"
	}
	return v
}

func constrainedExec(v string, btn button, maxLen int) string {
	val := btn.Press(v)
	if len(val) > maxLen {
		return v
	}
	return val
}

func getButtons(input string) []button {
	var buttons []button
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

func partOne(buttons []button, results map[string]struct{}, total int) (int, error) {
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

func sumBranch(v string, buttons *[]button, results *map[string]struct{}) int {
	_, exists := (*results)[v]
	if exists {
		return 0
	}

	(*results)[v] = struct{}{}
	total, _ := strconv.Atoi(v)

	for _, btn := range *buttons {
		total += sumBranch(constrainedExec(v, btn, 4), buttons, results)
	}
	return total
}

func Solution(input string, part int) (int, error) {
	buttons := getButtons(input)
	results := make(map[string]struct{})
	total := 0
	if part == 1 {
		return partOne(buttons, results, total)
	}
	return sumBranch("0", &buttons, &results), nil
}
