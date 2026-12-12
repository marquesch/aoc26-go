package obscuredairfield

import (
	"fmt"
)

type Node struct {
	value    int
	pos      [2]int
	linkable map[*Node]struct{}
}

func NewNode(val int) *Node {
	return &Node{value: val, linkable: make(map[*Node]struct{})}
}

func (n *Node) AddLinkable(node *Node) {
	n.linkable[node] = struct{}{}
}

func (n *Node) Link(other *Node) error {
	var exists bool
	_, exists = n.linkable[other]
	if !exists {
		return fmt.Errorf("can't link node %d to %d", n.value, other.value)
	}
	_, exists = other.linkable[n]
	if !exists {
		return fmt.Errorf("can't link node %d to %d", other.value, n.value)
	}

	delete(n.linkable, other)
	delete(other.linkable, n)
	return nil
}

func (n *Node) SetPos(x, y int) {
	n.pos = [2]int{x, y}
}

func (n *Node) GetPos() [2]int {
	return n.pos
}

func (n *Node) FindCommon(other *Node) (*Node, error) {
	for nodeVal := range n.linkable {
		for otherNodeVal := range other.linkable {
			if nodeVal == otherNodeVal {
				return nodeVal, nil
			}
		}
	}
	return nil, fmt.Errorf("could not find common node between %d and %d", n.value, other.value)
}
