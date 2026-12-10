package main

import (
	_ "embed"
	"fmt"
	"log"
	"sort"
	"strings"
)

//go:embed input.txt
var input string

type cellType uint8

const (
	path    cellType = '.'
	crystal cellType = '#'
	shelter cellType = 'S'
)

type point struct {
	row, col int
}

func (p point) id() string {
	return fmt.Sprintf("%s:%s", p.row, p.col)
}

type regionNode struct {
	t     cellType
	pt    point
	links []*regionNode
}

type region struct {
	rows, cols int
	cells      map[point]*regionNode
	robots     []point
	shelters   []point
}

func loadRegion(s string) *region {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	r := &region{
		rows:  len(lines),
		cols:  len(lines[0]),
		cells: map[point]*regionNode{},
	}
	for row, line := range lines {
		rowCells := []cellType(line)
		for col, cell := range rowCells {
			pt := point{row, col}
			if cell == '@' {
				r.robots = append(r.robots, pt)
				cell = path
			}
			if cell == shelter {
				r.shelters = append(r.shelters, pt)
			}
			r.cells[pt] = &regionNode{
				t:  cell,
				pt: pt,
			}
		}
	}
	for row := range r.rows {
		for col := range r.cols {
			cell := r.cells[point{row, col}]
			if cell.t == crystal {
				continue
			}
			cell.links = r.pathTargetsFor(row, col)
		}
	}
	return r
}

func (r *region) pathTargetsFor(row, col int) []*regionNode {
	var adjacents []*regionNode
	if col > 0 {
		adjacents = append(adjacents, r.cells[point{row, col - 1}])
	}
	if row > 0 {
		adjacents = append(adjacents, r.cells[point{row - 1, col}])
	}
	if col < r.cols-1 {
		adjacents = append(adjacents, r.cells[point{row, col + 1}])
	}
	if row < r.rows-1 {
		adjacents = append(adjacents, r.cells[point{row + 1, col}])
	}
	var ret []*regionNode
	for _, target := range adjacents {
		if target.t != crystal {
			ret = append(ret, target)
		}
	}
	return ret
}

func (r *region) nonCrystalNodes() []*regionNode {
	var ret []*regionNode
	for _, n := range r.cells {
		if n.t == crystal {
			continue
		}
		ret = append(ret, n)
	}
	return ret
}

type shelterDistance struct {
	pt       point
	distance int
}

func (r *region) shortestRobotPaths() int {
	seenShelters := map[point]bool{}
	totalDistance := 0
	for _, robotPoint := range r.robots {
		var shelterDistances []shelterDistance
		for _, shelterPoint := range r.shelters {
			if seenShelters[shelterPoint] {
				continue
			}
			pf := newPathFinder(r.nonCrystalNodes(), robotPoint, shelterPoint)
			distance, found := pf.shortestPath()
			if !found {
				continue
			}
			shelterDistances = append(shelterDistances, shelterDistance{pt: shelterPoint, distance: distance})
		}
		sort.Slice(shelterDistances, func(i, j int) bool {
			return shelterDistances[i].distance < shelterDistances[j].distance
		})
		if len(shelterDistances) == 0 {
			panic(fmt.Sprintf("No path found from robot %v to any shelter", robotPoint))
		}
		seenShelters[shelterDistances[0].pt] = true
		totalDistance += shelterDistances[0].distance
	}
	return totalDistance
}

type pathFinder struct {
	start, target point
	nodes         map[point]*regionNode
	unvisited     map[point]bool
	lengths       map[point]int
}

func newPathFinder(nodes []*regionNode, start, target point) *pathFinder {
	pf := &pathFinder{
		start:     start,
		target:    target,
		nodes:     map[point]*regionNode{},
		unvisited: map[point]bool{},
		lengths:   map[point]int{},
	}
	for _, node := range nodes {
		pf.nodes[node.pt] = node
		pf.unvisited[node.pt] = true
		pf.lengths[node.pt] = sentinelDistance
		if node.pt == start {
			pf.lengths[node.pt] = 0
		}
	}
	return pf
}

var sentinel = point{-1, -1}
var sentinelDistance = 1000000

func (pf *pathFinder) cheapestNode() (point, bool) {
	ret := sentinel
	shortest := sentinelDistance + 1
	for pt, l := range pf.lengths {
		if _, ok := pf.unvisited[pt]; !ok {
			continue
		}
		if l < shortest {
			shortest = l
			ret = pt
		}
	}
	if ret == sentinel {
		return ret, false
	}
	return ret, true
}

func (pf *pathFinder) shortestPathInternal() {
	cheapest, found := pf.cheapestNode()
	if !found {
		return
	}
	delete(pf.unvisited, cheapest)

	d := pf.lengths[cheapest] + 1
	for _, target := range pf.nodes[cheapest].links {
		pt := target.pt
		if !pf.unvisited[pt] {
			continue
		}
		current := pf.lengths[target.pt]
		if current > d {
			pf.lengths[target.pt] = d
		}
	}
	pf.shortestPathInternal()
}

func (pf *pathFinder) shortestPath() (int, bool) {
	pf.shortestPathInternal()
	d := pf.lengths[pf.target]
	return d, d < sentinelDistance
}

var regions []*region

func init() {
	regionTexts := strings.Split(strings.TrimSpace(input), "\n\n")
	for _, rt := range regionTexts {
		regions = append(regions, loadRegion(rt))
	}
}

func part1() {
	result := 1
	for i, r := range regions {
		sp := r.shortestRobotPaths()
		log.Println("region", i, sp)
		result *= sp
	}
	fmt.Println("Part1:", result)
}

func main() {
	part1()
}
