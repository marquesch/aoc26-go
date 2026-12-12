// Package obscuredairfield
// day 6
package obscuredairfield

import (
	"errors"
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
		if len(n.linkable) == 3 {
			n.Link(node)
			mesh.PlaceNode(x, y, n)
			return n, nil
		}
	}

	return nil, errors.New("something went wrong")
}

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

	finalNode, err := GetNodeInPos(midPoint, midPoint, mesh, pool)
	if err != nil {
		return 0, err
	}
	return finalNode.value, nil
}
