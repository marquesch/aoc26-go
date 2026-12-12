// Package lavaflows
// day 7
package lavaflows

import (
	"fmt"
	"strconv"
	"strings"
)

type Kind int

const (
	Between Kind = iota
	Exact
	Distance
)

type Instruction struct {
	location string
	kind     Kind

	coord [2]int
	dif   [2]int
	ref   string
	refs  [2]string
}

func NewExact(location string, coord [2]int) Instruction {
	return Instruction{
		location: location,
		kind:     Exact,
		coord:    coord,
	}
}

func NewDistance(location string, ref string, dif [2]int) Instruction {
	return Instruction{
		location: location,
		kind:     Distance,
		ref:      ref,
		dif:      dif,
	}
}

func NewBetween(location string, refs [2]string) Instruction {
	return Instruction{
		location: location,
		kind:     Between,
		refs:     refs,
	}
}

func Solution(input string, part int) (any, error) {
	instructions := make(map[string]Instruction)
	for line := range strings.SplitSeq(strings.TrimSpace(input), "\n") {
		instruction := parseInstruction(line)
		instructions[instruction.location] = instruction
	}

	var getCoord func(string) [2]int
	getCoord = func(location string) [2]int {
		fmt.Printf("getting %s\n", location)
		i, exists := instructions[location]
		if !exists {
			panic("deu erradoo")
		}
		switch i.kind {
		case Exact:
			return i.coord
		case Distance:
			pos := getCoord(i.ref)
			return [2]int{pos[0] + i.dif[0], pos[1] + i.dif[1]}
		case Between:
			pos1 := getCoord(i.refs[0])
			pos2 := getCoord(i.refs[1])
			dist := [2]int{pos2[0] - pos1[0], pos2[1] - pos1[1]}
			return [2]int{pos1[0] + dist[0]/2, pos1[1] + dist[1]/2}
		default:
			return [2]int{}
		}
	}

	var word string
	if part == 1 {
		word = "SHOVEL"
	} else {
		word = "X"
	}
	return getCoord(word), nil
}

func parseCoord(raw string) [2]int {
	splitted := strings.Split(raw, ",")
	x, _ := strconv.Atoi(splitted[0])
	y, _ := strconv.Atoi(splitted[1])
	return [2]int{x, y}
}

func parseInstruction(line string) Instruction {
	raw := strings.Split(strings.TrimSpace(line), " ")
	location := raw[0]
	switch raw[2] {
	case "at":
		return NewExact(location, parseCoord(raw[3]))
	case "between":
		return NewBetween(location, [2]string{raw[3], raw[5]})
	default:
		return NewDistance(location, raw[4], parseCoord(raw[2]))
	}
}
