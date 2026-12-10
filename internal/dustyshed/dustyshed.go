// Package dustyshed
// day 1
package dustyshed

import (
	"fmt"
	"strconv"
	"strings"
)

func Solution(input string, part int) (int, error) {
	idFreqs := make(map[int]int)
	for rawID := range strings.SplitSeq(input, "\n") {
		rawID = strings.TrimSpace(rawID)
		id, err := strconv.Atoi(rawID)
		if err != nil {
			fmt.Printf("Invalid id: %s", rawID)
			return 0, fmt.Errorf("invalid id %s", rawID)
		}
		freq, _ := idFreqs[id]
		idFreqs[id] = freq + 1
	}

	var freqRank [3]int
	var freqComp func(a, b int) bool
	if part == 1 {
		freqComp = func(a, b int) bool { return a <= b }
	} else {
		freqComp = func(a, b int) bool { return a >= b }
	}
	for id, freq := range idFreqs {
		refID := id
		for i := range 3 {
			if refID == 0 {
				break
			}
			if freqRank[i] == 0 || freqComp(idFreqs[freqRank[i]], freq) {
				refID, freqRank[i] = freqRank[i], refID
			}
		}
	}

	res := 1
	for _, id := range freqRank {
		res = res * id
	}

	return res, nil
}
