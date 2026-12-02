package main

import (
	_ "embed"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

//go:embed inputs.txt
var inputs string

type counter struct {
	item  string
	count int
}

func main() {
	items := strings.Split(strings.TrimSpace(inputs), "\n")
	counts := map[string]int{}
	for _, item := range items {
		counts[item]++
	}
	var counters []counter
	for k, v := range counts {
		counters = append(counters, counter{k, v})
	}
	sort.Slice(counters, func(i, j int) bool {
		return counters[i].count > counters[j].count
	})
	top := counters[0:3]
	mult := 1
	for _, t := range top {
		x, _ := strconv.Atoi(t.item)
		mult *= x
	}
	fmt.Println("Part 1:", mult)

	mult = 1
	bottom := counters[len(counters)-3:]
	for _, t := range bottom {
		x, _ := strconv.Atoi(t.item)
		mult *= x
	}
	fmt.Println("Part 2:", mult)
}
