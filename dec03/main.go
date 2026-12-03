package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var inputs string

type point struct {
	x, y int
}

var forest map[point]bool

func init() {
	lines := strings.Split(strings.TrimSpace(inputs), "\n")
	forest = map[point]bool{}
	for i, line := range lines {
		for j, col := range strings.Split(line, "") {
			if col == "#" {
				pt := point{j, i}
				forest[pt] = true
			}
		}
	}
}

func main() {
	all := 0
	unrotated := 0
	for p1 := range forest {
		for p2 := range forest {
			if p1 == p2 {
				continue
			}
			dx := p2.x - p1.x
			dy := p2.y - p1.y
			if dx < 0 || dy < 0 {
				continue
			}
			p3 := point{p1.x + dy, p1.y - dx}
			p4 := point{p2.x + dy, p2.y - dx}
			if forest[p3] && forest[p4] {
				all++
				if dy == 0 {
					unrotated++
				}
			}
		}
	}
	fmt.Println("p1", unrotated)
	fmt.Println("p2", all)
}
