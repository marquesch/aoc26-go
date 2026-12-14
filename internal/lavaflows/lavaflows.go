// Package lavaflows
// day 7
package lavaflows

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Kind int

const (
	Between Kind = iota
	Offset
	Past
)

type Coordinate struct {
	location     string
	instructions []Instruction
	*Vector
}

func NewCoordinate(location string) *Coordinate {
	return &Coordinate{location: location, instructions: make([]Instruction, 0)}
}

func (c *Coordinate) AddInstruction(i Instruction) {
	c.instructions = append(c.instructions, i)
}

func (c *Coordinate) AddPosition(v *Vector) {
	c.Vector = v
}

type Vector struct {
	x, y int
}

func NewVector(x, y int) Vector {
	return Vector{x: x, y: y}
}

func Add(a, b Vector) Vector {
	return NewVector(a.x+b.x, a.y+b.y)
}

func Sub(a, b Vector) Vector {
	return NewVector(a.x-b.x, a.y-b.y)
}

func Mult(a Vector, b int) Vector {
	return NewVector(a.x*b, a.y*b)
}

func Div(a Vector, b int) Vector {
	return NewVector(a.x/b, a.y/b)
}

type Instruction struct {
	kind    Kind
	offset  Vector
	initial *Coordinate
	other   *Coordinate
}

func NewOffset(initial *Coordinate, offset Vector) Instruction {
	return Instruction{
		kind:    Offset,
		initial: initial,
		offset:  offset,
	}
}

func NewBetween(initial, other *Coordinate) Instruction {
	return Instruction{
		kind:    Between,
		initial: initial,
		other:   other,
	}
}

func NewPast(initial, other *Coordinate) Instruction {
	return Instruction{
		kind:    Past,
		initial: initial,
		other:   other,
	}
}

func Solution(input string, part int) (any, error) {
	coordinates := make(map[string]*Coordinate)
	for line := range strings.SplitSeq(strings.TrimSpace(input), "\n") {
		raw := strings.Split(strings.TrimSpace(line), " ")
		location := raw[0]
		c, _ := coordinates[location]
		if c == nil {
			c = NewCoordinate(location)
			coordinates[location] = c
		}
		switch raw[2] {
		case "at":
			v := parseVector(raw[3])
			coordinates[location].AddPosition(&v)
		case "between":
			from := raw[3]
			fromCoord, _ := coordinates[from]
			if fromCoord == nil {
				fromCoord = NewCoordinate(from)
				coordinates[from] = fromCoord
			}

			to := raw[5]
			toCoord, _ := coordinates[to]
			if toCoord == nil {
				toCoord = NewCoordinate(to)
				coordinates[to] = toCoord
			}

			c.AddInstruction(NewBetween(fromCoord, toCoord))
			fromCoord.AddInstruction(NewPast(toCoord, c))
			toCoord.AddInstruction(NewPast(fromCoord, c))
		default:
			from := raw[4]
			fromCoord, _ := coordinates[from]
			if fromCoord == nil {
				fromCoord = NewCoordinate(from)
				coordinates[from] = fromCoord
			}

			v := parseVector(raw[2])
			c.AddInstruction(NewOffset(fromCoord, v))
			fromCoord.AddInstruction(NewOffset(c, Mult(v, -1)))
		}
	}
	var getCoord func(string, []string) *Vector
	getCoord = func(location string, chain []string) *Vector {
		chain = append(chain, location)
		c, exists := coordinates[location]
		if !exists {
			panic(fmt.Sprintf("could not find coordinate %s", location))
		}
		if c.Vector != nil {
			return c.Vector
		}

		for _, i := range c.instructions {
			if i.initial != nil && slices.Contains(chain, i.initial.location) {
				continue
			}
			if i.other != nil && slices.Contains(chain, i.other.location) {
				continue
			}
			switch i.kind {
			case Offset:
				pos := getCoord(i.initial.location, chain)
				if pos == nil {
					continue
				}
				v := Add(*pos, i.offset)
				c.Vector = &v
				return c.Vector
			case Between:
				initialPos := getCoord(i.initial.location, chain)
				if initialPos == nil {
					continue
				}
				finalPos := getCoord(i.other.location, chain)
				if finalPos == nil {
					continue
				}
				v := Add(*initialPos, Div(Sub(*finalPos, *initialPos), 2))
				c.Vector = &v
				return c.Vector
			case Past:
				initialPos := getCoord(i.initial.location, chain)
				if initialPos == nil {
					continue
				}
				finalPos := getCoord(i.other.location, chain)
				if finalPos == nil {
					continue
				}
				v := Add(*finalPos, Mult(Sub(*finalPos, *initialPos), 2))
				c.Vector = &v
				return c.Vector
			}
		}
		return nil
	}

	var word string
	if part == 1 {
		word = "SHOVEL"
	} else {
		word = "X"
	}

	pos := getCoord(word, make([]string, 0))
	if pos == nil {
		panic("fodeu de vez")
	}
	return [2]int{pos.x, pos.y}, nil
}

func parseVector(raw string) Vector {
	splitted := strings.Split(raw, ",")
	x, _ := strconv.Atoi(splitted[0])
	y, _ := strconv.Atoi(splitted[1])
	return NewVector(x, y)
}
