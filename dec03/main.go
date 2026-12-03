package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var inputs string

type point struct {
	row, col int
}

var forestPoints []point
var forest map[point]bool

func init() {
	lines := strings.Split(strings.TrimSpace(inputs), "\n")
	forest = map[point]bool{}
	for i, line := range lines {
		for j, col := range strings.Split(line, "") {
			if col == "#" {
				pt := point{i, j}
				forestPoints = append(forestPoints, pt)
				forest[pt] = true
			}
		}
	}
}

func main() {
	allSquares := 0
	unrotatedSquares := 0
	for i, first := range forestPoints {
		for _, second := range forestPoints[i+1:] {
			rowOffset := second.row - first.row
			colOffset := second.col - first.col
			if rowOffset < 0 && colOffset < 0 {
				continue
			}
			third := point{first.row + colOffset, first.col - rowOffset}
			fourth := point{second.row + colOffset, second.col - rowOffset}
			if forest[third] && forest[fourth] {
				allSquares++
				if first.row == second.row {
					unrotatedSquares++
				}
			}
		}
	}
	fmt.Println("p1", unrotatedSquares)
	fmt.Println("p2", allSquares/2)
}
