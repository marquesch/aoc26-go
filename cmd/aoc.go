package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"

	"github.com/marquesch/aoc26-go/internal/dustyshed"
	"github.com/marquesch/aoc26-go/internal/foggyforest"
	"github.com/marquesch/aoc26-go/internal/fulminatingfarmland"
	"github.com/marquesch/aoc26-go/internal/lavaflows"
	"github.com/marquesch/aoc26-go/internal/obscuredairfield"
	"github.com/marquesch/aoc26-go/internal/perilouspier"
	"github.com/marquesch/aoc26-go/internal/rythmicfactory"
	"github.com/marquesch/aoc26-go/internal/wordpass"
)

var dayFuncMap = map[int]func(input string, part int) (any, error){
	1: dustyshed.Solution,
	2: fulminatingfarmland.Solution,
	3: foggyforest.Solution,
	4: perilouspier.Solution,
	5: rythmicfactory.Solution,
	6: obscuredairfield.Solution,
	7: lavaflows.Solution,
	8: wordpass.Solution,
}

func main() {
	if len(os.Args) < 4 {
		fmt.Printf("Expected 3 positional arguments. Got %d\n", len(os.Args)-1)
		os.Exit(1)
	}

	day, part, input := os.Args[1], os.Args[2], os.Args[3]

	dayNum, err := strconv.Atoi(day)
	if err != nil {
		fmt.Printf("Invalid day number %s\n", day)
		os.Exit(1)
	}

	fn, exists := dayFuncMap[dayNum]
	if !exists {
		fmt.Printf("Wrong day number %s\n", day)
		os.Exit(1)
	}

	partNum, err := strconv.Atoi(part)
	if err != nil || !slices.Contains([]int{1, 2}, partNum) {
		fmt.Printf("Invalid part %s", part)
		os.Exit(1)
	}

	res, err := fn(input, partNum)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	switch r := res.(type) {
	case int:
	case string:
		fmt.Println(r)
	case [2]int:
		fmt.Printf("%d,%d\n", r[0], r[1])
	}
	os.Exit(0)
}
