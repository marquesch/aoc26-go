package obscuredairfield

import (
	"iter"
	"strconv"
	"strings"
)

type NodePool struct {
	pool map[int]*Node
}

func NewNodePool() *NodePool {
	return &NodePool{pool: make(map[int]*Node)}
}

func (np *NodePool) Iter() iter.Seq[*Node] {
	return func(yield func(*Node) bool) {
		for _, n := range np.pool {
			if !yield(n) {
				return
			}
		}
	}
}

func (np *NodePool) GetNode(value int) *Node {
	n, _ := np.pool[value]
	return n
}

func (np *NodePool) AddNode(rawInput string) *Node {
	rawLine := strings.Split(rawInput, "-")
	value, _ := strconv.Atoi(rawLine[0])
	node, exists := np.pool[value]
	if !exists {
		node = NewNode(value)
	}
	for raw := range strings.SplitSeq(rawLine[1], ",") {
		linkableVal, _ := strconv.Atoi(raw)
		linkableNode, exists := np.pool[linkableVal]
		if !exists {
			linkableNode = NewNode(linkableVal)
			np.pool[linkableVal] = linkableNode
		}
		linkableNode.AddLinkable(node)
		node.AddLinkable(linkableNode)
	}

	np.pool[value] = node
	return node
}
