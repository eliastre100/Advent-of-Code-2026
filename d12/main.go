package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type Position struct {
	X, Y int
}

type Path struct {
	Input    Position
	Output   Position
	Distance int
}

type Node struct {
	Position Position
	links    []Link
}

type Link struct {
	To       *Node
	Distance int
}

func (n *Node) Link(o *Node, distance int) {
	n.links = append(n.links, Link{o, distance})
}

func (n *Node) isEdge(nr *NodeRegistry) bool {
	return n.Position.X == 0 || n.Position.Y == 0 ||
		n.Position.X == nr.Width-1 || n.Position.Y == nr.Height-1
}

type NodeRegistry struct {
	Width  int
	Height int
	nodes  map[Position]*Node
}

func NewNodeRegistry(width, height int) *NodeRegistry {
	return &NodeRegistry{
		Width:  width,
		Height: height,
		nodes:  make(map[Position]*Node),
	}
}

func (nr *NodeRegistry) Get(pos Position) (*Node, bool) {
	node, ok := nr.nodes[pos]
	return node, ok
}

func (nr *NodeRegistry) GetOrCreate(pos Position) *Node {
	node, ok := nr.Get(pos)
	if ok {
		return node
	}
	node = &Node{Position: pos}
	nr.nodes[pos] = node
	return node
}

func (nr *NodeRegistry) ConnectNeighbours() {
	for _, node := range nr.nodes {
		r, ok := nr.Get(Position{node.Position.X + 1, node.Position.Y})
		if ok {
			node.Link(r, 1)
			r.Link(node, 1)
		}
		d, ok := nr.Get(Position{node.Position.X, node.Position.Y + 1})
		if ok {
			node.Link(d, 1)
			d.Link(node, 1)
		}
	}
}

func (nr *NodeRegistry) Compute() *NodeRegistry {
	res := NewNodeRegistry(nr.Width, nr.Height)

	for _, node := range nr.edgeNodes() {
		for to, dist := range nr.distancesFrom(node) {
			if to != node && to.isEdge(nr) {
				start := res.GetOrCreate(node.Position)
				end := res.GetOrCreate(to.Position)
				start.Link(end, dist)
				end.Link(start, dist)
			}
		}
	}
	return res
}

func (nr *NodeRegistry) Add(o *NodeRegistry, at Position) {
	for pos, o := range o.nodes {
		start := nr.GetOrCreate(Position{pos.X + at.X, pos.Y + at.Y})
		for _, link := range o.links {
			end := nr.GetOrCreate(Position{link.To.Position.X + at.X, link.To.Position.Y + at.Y})
			start.Link(end, link.Distance)
		}
	}
}

func (nr *NodeRegistry) Distance() int {
	res := int(^uint(0) >> 1)
	for _, node := range nr.nodes {
		if node.Position.X == 0 {
			for to, dist := range nr.distancesFrom(node) {
				if to.Position.X == nr.Width-1 && dist < res {
					res = dist
				}
			}
		}
	}
	return res
}

type candidate struct {
	Node     *Node
	Distance int
}

func (nr *NodeRegistry) distancesFrom(from *Node) map[*Node]int {
	dist := make(map[*Node]int)
	remain := []candidate{{Node: from, Distance: 0}}
	dist[from] = 0

	for len(remain) > 0 {
		current := remain[0]
		remain = remain[1:]

		for _, link := range current.Node.links {
			if curr, ok := dist[link.To]; ok && curr <= current.Distance+link.Distance {
				continue
			}
			dist[link.To] = current.Distance + link.Distance
			remain = append(remain, candidate{Node: link.To, Distance: current.Distance + link.Distance})
		}
	}
	return dist
}

func (nr *NodeRegistry) edgeNodes() []*Node {
	var edges []*Node
	for _, node := range nr.nodes {
		if node.isEdge(nr) {
			edges = append(edges, node)
		}
	}
	return edges
}

type Room struct {
	Name          string
	Template      [][]string // Grid of names
	expandedNodes map[int]*NodeRegistry
}

func NewRoom(name string, template [][]string, layout [][]rune) *Room {
	r := &Room{
		Name:          name,
		Template:      template,
		expandedNodes: make(map[int]*NodeRegistry),
	}
	r.expandedNodes[0] = layoutToNodes(layout)
	return r
}

func (r *Room) Walk(depth int, rooms map[string]*Room) (int, error) {
	if depth == 0 {
		return r.expandedNodes[0].Distance(), nil
	}

	expanded, err := r.Expand(depth, rooms)
	if err != nil {
		return 0, err
	}
	return expanded.Distance(), nil
}

func (r *Room) Expand(depth int, rooms map[string]*Room) (*NodeRegistry, error) {
	if paths, ok := r.expandedNodes[depth]; ok {
		return paths, nil
	}

	nodes := NewNodeRegistry(0, 0)
	for y, row := range r.Template {
		for x, name := range row {
			o, ok := rooms[name]
			if !ok {
				return nil, fmt.Errorf("room %s not found", name)
			}
			childNr, err := o.Expand(depth-1, rooms)
			if err != nil {
				return nil, err
			}
			if nodes.Width == 0 || nodes.Height == 0 {
				nodes.Width = childNr.Width * len(row)
				nodes.Height = childNr.Height * len(row)
			}
			nodes.Add(childNr, Position{X: x * childNr.Width, Y: y * childNr.Height})
		}
	}
	nodes.ConnectNeighbours()
	res := nodes.Compute()
	r.expandedNodes[depth] = res
	return res, nil
}

func layoutToNodes(layout [][]rune) *NodeRegistry {
	nr := NewNodeRegistry(len(layout[0]), len(layout))
	for y, row := range layout {
		for x, cell := range row {
			if cell == '.' {
				nr.GetOrCreate(Position{X: x, Y: y})
			}
		}
	}
	nr.ConnectNeighbours()
	return nr.Compute()
}

/////////////
// Parsing //
/////////////

func extractName(r *bufio.Scanner) (string, error) {
	if !r.Scan() {
		if err := r.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	line := strings.SplitN(r.Text(), "\"", 2)
	if len(line) != 2 {
		return "", errors.New("invalid name line")
	}
	r.Scan() // Clear next section delimiter
	return string(line[1][0]), nil
}

func extractTemplate(r *bufio.Scanner) ([][]string, error) {
	var t [][]string
	for r.Scan() {
		if r.Text() == "" {
			break
		}
		line := r.Text()
		t = append(t, strings.Split(line, ""))
	}
	if err := r.Err(); err != nil {
		return nil, r.Err()
	}
	return t, nil
}

func extractLayout(r *bufio.Scanner) ([][]rune, error) {
	var t [][]rune
	for r.Scan() {
		line := r.Text()
		if line == "" {
			break
		}
		t = append(t, []rune(line))
	}
	if err := r.Err(); err != nil {
		return nil, r.Err()
	}
	r.Scan() // Eat delimiter
	return t, nil
}

func extractRoom(r *bufio.Scanner) (*Room, error) {
	name, err := extractName(r)
	if err != nil {
		return nil, err
	}
	template, err := extractTemplate(r)
	if err != nil {
		return nil, err
	}
	layout, err := extractLayout(r)
	if err != nil {
		return nil, err
	}
	return NewRoom(name, template, layout), nil
}

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))

	rooms := make(map[string]*Room)
	for {
		r, err := extractRoom(scanner)
		if err != nil {
			if !errors.Is(err, io.EOF) {
				panic(err)
			}
			break
		}
		rooms[r.Name] = r
	}

	dist, err := rooms["T"].Walk(9, rooms)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v\n", dist)
}
