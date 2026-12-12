package obscuredairfield

import "fmt"

type Mesh struct {
	nodeMap map[[2]int]*Node
}

func NewMesh() *Mesh {
	return &Mesh{nodeMap: make(map[[2]int]*Node)}
}

func (m *Mesh) GetNode(x, y int) *Node {
	node, _ := m.nodeMap[[2]int{x, y}]
	return node
}

func (m *Mesh) PlaceNode(x, y int, n *Node) error {
	_, exists := m.nodeMap[[2]int{x, y}]
	if exists {
		return fmt.Errorf("[%d, %d] already occupied", x, y)
	}
	m.nodeMap[[2]int{x, y}] = n
	n.SetPos(x, y)
	return nil
}
