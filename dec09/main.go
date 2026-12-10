package main

import (
	_ "embed"
	"fmt"
	"log"
	"strings"
)

//go:embed input.txt
var input string

type direction int

const (
	_ direction = 1 << iota
	Up
	Down
	Left
	Right
)

type trace uint8

func (d trace) hasDir(dir direction) bool { return dirMap[d]&dir == dir }

const (
	topLeftCorner     trace = 'F'
	topRightCorner    trace = '7'
	bottomLeftCorner  trace = 'L'
	bottomRightCorner trace = 'J'
	obstruction       trace = '#'
	damaged           trace = '.'
	horizontal        trace = '-'
	vertical          trace = '|'
)

var dirMap = map[trace]direction{
	horizontal:        Left | Right,
	vertical:          Up | Down,
	topLeftCorner:     Down | Right,
	topRightCorner:    Down | Left,
	bottomLeftCorner:  Up | Right,
	bottomRightCorner: Up | Left,
}

var traceCosts = map[trace]int{
	topLeftCorner:     5,
	topRightCorner:    7,
	bottomLeftCorner:  11,
	bottomRightCorner: 13,
	horizontal:        3,
	vertical:          2,
}

type point struct {
	row, col int
}

type gridEdge struct {
	dir    direction
	target *gridNode
}

type gridNode struct {
	pt         point
	candidates []trace
	edges      []gridEdge
}

func (n *gridNode) hasCandidateWithDir(dir direction) bool {
	for _, c := range n.candidates {
		if c.hasDir(dir) {
			return true
		}
	}
	return false
}

func (n *gridNode) hasAllCandidatesWithDir(dir direction) bool {
	for _, c := range n.candidates {
		if !c.hasDir(dir) {
			return false
		}
	}
	return true
}

func (n *gridNode) removeCandidatesWithDir(dir direction) bool {
	var ret []trace
	changed := false
	for _, c := range n.candidates {
		if c.hasDir(dir) {
			changed = true
			continue
		}
		ret = append(ret, c)
	}
	n.candidates = ret
	return changed
}

func (n *gridNode) retainCandidatesWithDir(dir direction) bool {
	var ret []trace
	changed := false
	for _, c := range n.candidates {
		if !c.hasDir(dir) {
			changed = true
			continue
		}
		ret = append(ret, c)
	}
	n.candidates = ret
	return changed
}

type grid struct {
	cells      map[point]*gridNode
	rows, cols int
}

var g *grid

func init() {
	nodeMap := map[point]*gridNode{}

	lines := strings.Split(strings.TrimSpace(input), "\n")
	rows := len(lines)
	cols := len(lines[0])

	for row, line := range lines {
		cells := []trace(line)
		for col := range cols {
			pt := point{row, col}
			cell := &gridNode{
				pt: pt,
			}
			nodeMap[pt] = cell
			val := cells[col]
			switch val {
			case damaged:
				cell.candidates = []trace{horizontal, vertical, topLeftCorner, topRightCorner, bottomLeftCorner, bottomRightCorner}
			case obstruction:
			// nothing
			default:
				cell.candidates = []trace{val}
			}
		}
	}
	g = &grid{nodeMap, rows, cols}
	for row := range rows {
		for col := range cols {
			pt := point{row, col}
			n := g.cells[pt]
			n.edges = g.edgesFor(row, col)
		}
	}
}

var obstructionNode = &gridNode{pt: point{-1, -1}}

func (g *grid) edgesFor(row, col int) []gridEdge {
	var ret []gridEdge
	if col > 0 {
		ret = append(ret, gridEdge{Left, g.cells[point{row, col - 1}]})
	} else {
		ret = append(ret, gridEdge{Left, obstructionNode})
	}
	if row > 0 {
		ret = append(ret, gridEdge{Up, g.cells[point{row - 1, col}]})
	} else {
		ret = append(ret, gridEdge{Up, obstructionNode})
	}
	if col < g.cols-1 {
		ret = append(ret, gridEdge{Right, g.cells[point{row, col + 1}]})
	} else {
		ret = append(ret, gridEdge{Right, obstructionNode})
	}
	if row < g.rows-1 {
		ret = append(ret, gridEdge{Down, g.cells[point{row + 1, col}]})
	} else {
		ret = append(ret, gridEdge{Down, obstructionNode})
	}
	return ret
}

func (g *grid) dump() {
	for i := range g.rows {
		for j := range g.cols {
			vals := g.cells[point{i, j}].candidates
			var ch trace
			switch len(vals) {
			case 0:
				ch = obstruction
			case 1:
				ch = vals[0]
			default:
				ch = damaged
			}
			fmt.Printf("%c", ch)
			fmt.Print("")
		}
		fmt.Println()
	}
	fmt.Println()
}

func (g *grid) fill() bool {
	changed := false
	for i := range g.rows {
		for j := range g.cols {
			node := g.cells[point{i, j}]
			if len(node.candidates) <= 1 {
				continue
			}
			for _, e := range node.edges {
				dir := e.dir
				var reverseDir direction
				switch dir {
				case Left:
					reverseDir = Right
				case Right:
					reverseDir = Left
				case Up:
					reverseDir = Down
				case Down:
					reverseDir = Up
				}

				cellChanged1 := false
				cellChanged2 := false
				// must-not-connect
				if len(e.target.candidates) == 0 || !e.target.hasCandidateWithDir(reverseDir) {
					cellChanged1 = node.removeCandidatesWithDir(dir)
				}
				// must-connect
				if len(e.target.candidates) > 0 && e.target.hasAllCandidatesWithDir(reverseDir) {
					cellChanged2 = node.retainCandidatesWithDir(dir)
				}
				changed = changed || cellChanged1 || cellChanged2
			}
		}
	}
	return changed
}

func (g *grid) cost() int64 {
	var fullCost int64 = 0
	for i := range g.rows {
		for j := range g.cols {
			vals := g.cells[point{i, j}].candidates
			if len(vals) == 1 {
				cost, ok := traceCosts[vals[0]]
				if !ok {
					continue
				}
				fullCost += int64((1 + i + 1000*j) * cost)
			}
		}
	}
	return fullCost
}

func part1() {
	log.Println(g)
	g.dump()
	changed := true
	count := 0
	for changed {
		count++
		changed = g.fill()
	}
	log.Println(count, "iterations")
	g.dump()
	log.Println("COST:", g.cost())
}

func main() {
	log.SetFlags(0)
	part1()
}
