package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func toInt(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

type graph map[int][]int

func (g graph) periphery() (p graph, corners []int) {
	// subgraph of nodes on the periphery
	p = map[int][]int{}

	for n, conns := range g {
		switch len(conns) {
		case 2:
			corners = append(corners, n)
			p[n] = append(p[n], conns...)
		case 3:
			for _, end := range conns {
				// do not add internal nodes to connections
				if len(g[end]) < 4 {
					p[n] = append(p[n], end)
				}
			}
		case 4:
		default:
			panic("too many node connections")
		}
	}
	if len(corners) != 4 {
		panic("need 4 corners")
	}
	return
}

func (g graph) toGrid() *grid {
	periphery, corners := g.periphery()
	topLeft := corners[0] // doesn't matter what we call it - rotational symmetry
	cornerMap := map[int]bool{}
	for _, c := range corners[1:] {
		cornerMap[c] = true
	}

	// path along 2 edges we call "top" and "left"
	var top, left []int

	top = append(top, topLeft, periphery[topLeft][0])
	left = append(left, topLeft, periphery[topLeft][1])

	findPath := func(curr []int) []int {
		end := false
		for {
			tail := curr[len(curr)-1]
			prev := curr[len(curr)-2]
			if len(periphery[tail]) != 2 {
				panic(fmt.Sprintf("peripheral node with %d connections", len(periphery[tail])))
			}
			for _, conn := range periphery[tail] {
				if conn == prev {
					continue
				}
				curr = append(curr, conn)
				if cornerMap[conn] {
					end = true
				}
			}
			if end {
				break
			}
		}
		return curr
	}

	top = findPath(top)
	left = findPath(left)

	width := len(top)
	height := len(left)

	cells := make([][]int, height)
	for i := range height {
		cells[i] = make([]int, width)
		cells[i][0] = left[i]
	}
	for j := range width {
		cells[0][j] = top[j]
	}
	gr := &grid{
		width:  width,
		height: width,
		cells:  cells,
	}
	fillGrid(g, gr)
	return gr
}

func makeNodes() graph {
	nodes := map[int][]int{}
	for s := range strings.SplitSeq(strings.TrimSpace(input), "\n") {
		lr := strings.SplitN(s, "-", 2)
		if len(lr) != 2 {
			panic("bad input:" + s)
		}
		first := toInt(lr[0])

		rest := strings.Split(lr[1], ",")
		for _, r := range rest {
			second := toInt(r)
			nodes[first] = append(nodes[first], second)
			nodes[second] = append(nodes[second], first)
		}
	}
	return nodes
}

func common(c1, c2 []int, exclude int) int {
	for _, c := range c1 {
		if c == exclude {
			continue
		}
		if slices.Contains(c2, c) {
			return c
		}
	}
	panic("no common")
}

type point struct {
	row, col int
}

func (p point) add(p2 point) point {
	return point{row: p.row + p2.row, col: p.col + p2.col}
}

func (p point) sub(p2 point) point {
	return point{row: p.row - p2.row, col: p.col - p2.col}
}

type grid struct {
	width  int
	height int
	cells  [][]int
}

func (g *grid) findCoordinate(val int) point {
	for i, row := range g.cells {
		for j := range row {
			if g.cells[i][j] == val {
				return point{i, j}
			}
		}
	}
	panic(fmt.Sprintf("not found: %d", val))
}

func fillGrid(nodes graph, g *grid) {
	for i := 1; i < g.height; i++ {
		for j := 1; j < g.width; j++ {
			above := g.cells[i-1][j]
			left := g.cells[i][j-1]
			exclude := g.cells[i-1][j-1]
			g.cells[i][j] = common(nodes[above], nodes[left], exclude)
		}
	}
}

func variations(g *grid, base map[int]point) []map[int]point {
	rot := func(p point) point {
		return point{row: g.width - 1 - p.col, col: p.row}
	}
	rotAll := func(in map[int]point) map[int]point {
		ret := map[int]point{}
		for k, v := range in {
			ret[k] = rot(v)
		}
		return ret
	}

	hFlip := func(in map[int]point) map[int]point {
		ret := map[int]point{}
		for k, v := range in {
			ret[k] = point{v.row, g.width - 1 - v.col}
		}
		return ret
	}

	var candidates []map[int]point
	candidates = append(candidates, base, hFlip(base))

	prev := base
	for range 3 {
		curr := rotAll(prev)
		candidates = append(candidates, curr, hFlip(curr))
		prev = curr
	}
	return candidates
}

func part2(g *grid) {
	idToFind := 2026

	candidates := variations(g, map[int]point{
		1:        g.findCoordinate(1),
		2:        g.findCoordinate(2),
		3:        g.findCoordinate(3),
		idToFind: g.findCoordinate(idToFind),
	})

	expected := map[int]point{
		1: {47, 30},
		2: {29, 59},
		3: {56, 35},
	}
	for _, p := range candidates {
		diff := expected[1].sub(p[1])
		p[1] = p[1].add(diff)
		p[2] = p[2].add(diff)
		p[3] = p[3].add(diff)
		p[idToFind] = p[idToFind].add(diff)
	}

	for _, c := range candidates {
		if expected[1] == c[1] && expected[2] == c[2] && expected[3] == c[3] {
			fmt.Println("Part 2:", c[idToFind])
		}
	}
}

func main() {
	g := makeNodes()
	gr := g.toGrid()
	fmt.Println("Part 1:", gr.cells[gr.height/2][gr.width/2])
	part2(gr)
}
