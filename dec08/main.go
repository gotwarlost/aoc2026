package main

import (
	_ "embed"
	"fmt"
	"log"
	"strconv"
	"strings"
)

//go:embed test.txt
var input string

func toInt(s string) int {
	if strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

type inputs struct {
	seed   string
	start  int
	length int
}

var in inputs

func reverse(s string) string {
	b := []uint8(s)
	l := len(b)
	for i := 0; i < len(b)/2; i++ {
		b[i], b[l-i-1] = b[l-i-1], b[i]
	}
	return string(b)
}

func init() {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	for _, l := range lines {
		kv := strings.SplitN(l, ": ", 2)
		k := kv[0]
		v := kv[1]
		switch k {
		case "Seed":
			in.seed = v
		case "Password start":
			in.start = toInt(v) - 1
		case "Password length":
			in.length = toInt(v)
		default:
			panic("bas keyword:" + k)
		}
	}
	log.Println("inputs:", in)
}
func part1() {
	current := in.seed
	end := in.start + in.length
	n := 0
	for {
		piece := current[n : 2*n+1]
		current += reverse(piece)
		n++
		if len(current) >= end {
			break
		}
	}
	fmt.Println("Part 1:", current[in.start:in.start+in.length], "n=", n)
}

func part2() {
	for i := 60; i < 2000; i++ {
		in.start = i
		start := in.seed
		current := start
		end := in.start + in.length
		n := 0
		for {
			piece := current[n : 2*n+1]
			current += reverse(piece)
			n++
			if len(current) >= end {
				break
			}
		}
		word := current[in.start : in.start+in.length]
		log.Println("first occurrence", strings.Index(current, word), "in", end)
	}
}

func main() {
	part1()
	part2()
}
