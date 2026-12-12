// Package obscuredairfield
// day 6
package obscuredairfield

import (
	"errors"
	"fmt"
	"strings"
)

func GetNodeInPos(x, y int, mesh *Mesh, pool *NodePool) (*Node, error) {
	n := mesh.GetNode(x, y)
	if n != nil {
		return n, nil
	}

	var leftNode *Node
	var upperNode *Node
	var node *Node
	var err error
	if x > 1 {
		leftNode, err = GetNodeInPos(x-1, y, mesh, pool)
		if err != nil {
			return nil, err
		}
	}
	if y > 1 {
		upperNode, err = GetNodeInPos(x, y-1, mesh, pool)
		if err != nil {
			return nil, err
		}
	}

	if leftNode != nil && upperNode != nil {
		n, err = leftNode.FindCommon(upperNode)
		if err != nil {
			return nil, err
		}

		mesh.PlaceNode(x, y, n)
		leftNode.Link(n)
		upperNode.Link(n)

		return n, nil
	} else if leftNode != nil {
		node = leftNode
	} else {
		node = upperNode
	}

	for n := range node.linkable {
		if len(n.linkable) <= 3 {
			n.Link(node)
			mesh.PlaceNode(x, y, n)
			return n, nil
		}
	}

	return nil, errors.New("something went wrong")
}

func absInt(v int) int {
	return max(v, -v)
}

func getTransformationFunc(pos1A, pos1B, pos2A, pos2B [2]int) func(int, int) (int, int) {
	distAB1 := [2]int{pos1B[0] - pos1A[0], pos1B[1] - pos1A[1]}
	distAB2 := [2]int{pos2B[0] - pos2A[0], pos2B[1] - pos2A[1]}

	var ops []func(int, int) (int, int)

	if absInt(distAB1[0]) == absInt(distAB2[1]) {
		ops = append(ops, func(a, b int) (int, int) { return b, a })
		distAB1[0], distAB1[1] = distAB1[1], distAB1[0]
	}

	if distAB1[0] == -distAB2[0] {
		ops = append(ops, func(a, b int) (int, int) { return -a, b })
	}

	if distAB1[1] == -distAB2[1] {
		ops = append(ops, func(a, b int) (int, int) { return a, -b })
	}

	transformFunc := func(a, b int) (int, int) {
		for _, op := range ops {
			a, b = op(a, b)
		}
		return a, b
	}

	resultingA2x, resultingA2y := transformFunc(pos1A[0], pos1A[1])

	dislocation := [2]int{pos2A[0] - resultingA2x, pos2A[1] - resultingA2y}

	return func(a, b int) (int, int) {
		a, b = transformFunc(a, b)
		return a + dislocation[0], b + dislocation[1]
	}
}

// NOTE: part 2 expects another signature (passing ids and coordinates),
// so i decided to hardcode mentioned values instead.
// return is also problematic, so i just printed it inside the function instead
func Solution(input string, part int) (int, error) {
	pool := NewNodePool()
	nodesByLen := make(map[int][]*Node)
	for line := range strings.SplitSeq(strings.TrimSpace(input), "\n") {
		pool.AddNode(line)
	}

	for node := range pool.Iter() {
		startingLength := len(node.linkable)
		nodesByLen[startingLength] = append(nodesByLen[startingLength], node)
	}

	sideLen := len(nodesByLen[3])/4 + 2
	midPoint := sideLen/2 + 1

	mesh := NewMesh()
	mesh.PlaceNode(1, 1, nodesByLen[2][0])

	if part == 1 {
		finalNode, err := GetNodeInPos(midPoint, midPoint, mesh, pool)
		if err != nil {
			return 0, err
		}
		return finalNode.value, nil
	}
	_, err := GetNodeInPos(sideLen, sideLen, mesh, pool)
	if err != nil {
		return 0, err
	}
	// fixed to keep Solution signature
	light1 := [2]int{47, 30}
	light2 := [2]int{29, 59}
	f := getTransformationFunc(pool.GetNode(1).GetPos(), pool.GetNode(2).GetPos(), light1, light2)

	node2026 := pool.GetNode(2026)
	node2026x, node2026y := f(node2026.GetPos()[0], node2026.GetPos()[1])

	fmt.Printf("%d,%d\n", node2026x, node2026y)

	return 0, nil
}
