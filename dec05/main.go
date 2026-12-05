package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed input.txt
var inputs string

func toInt(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func toOct(n int) int {
	o := fmt.Sprintf("%o", n)
	return toInt(o)
}

type operator string

const (
	opAppend    operator = "a"
	opMult      operator = "m"
	opDiv       operator = "d"
	opReplace   operator = "r"
	opOct       operator = "o"
	opBackspace operator = "b"
)

type operation struct {
	op operator
	v1 int
	v2 int
}

func (o operation) apply(current int) int {
	s := fmt.Sprint(current)

	switch o.op {
	case opOct:
		return toOct(current)
	case opBackspace:
		if len(s) < 2 {
			return 0
		}
		return toInt(s[:len(s)-1])
	case opAppend:
		if current == 0 {
			return o.v1
		}
		return toInt(fmt.Sprintf("%s%d", s, o.v1))
	case opMult:
		return current * o.v1
	case opDiv:
		return current / o.v1
	case opReplace:
		return toInt(strings.ReplaceAll(s, fmt.Sprint(o.v1), fmt.Sprint(o.v2)))
	default:
		panic("unsupported op")
	}
}

func (o operation) applyLimited(current int) int {
	result := o.apply(current)
	if result > 9999 {
		return current
	}
	return result
}

func makeOperations() []operation {
	var ops []operation
	terms := strings.Split(strings.TrimSpace(inputs), " ")
	for _, t := range terms {
		if !(strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]")) {
			panic("malformed")
		}
		if len(t) < 3 {
			panic("too small")
		}
		t = t[1 : len(t)-1]
		switch {
		case t == "bksp":
			ops = append(ops, operation{op: opBackspace})
		case t == "oct":
			ops = append(ops, operation{op: opOct})
		case t[0] == '*':
			ops = append(ops, operation{op: opMult, v1: toInt(t[1:])})
		case t[0] == '/':
			ops = append(ops, operation{op: opDiv, v1: toInt(t[1:])})
		case strings.Contains(t, "->"):
			i := strings.Index(t, "->")
			ops = append(ops, operation{
				op: opReplace,
				v1: toInt(t[:i]),
				v2: toInt(t[i+2:]),
			})
		default:
			ops = append(ops, operation{op: opAppend, v1: toInt(t)})
		}
	}
	return ops
}

func sumVals(m map[int]bool) int {
	ret := 0
	for k := range m {
		ret += k
	}
	return ret
}

func try3(current int, ops []operation, seen map[int]bool, depth int) {
	for _, o := range ops {
		next := o.apply(current)
		if depth == 2 {
			seen[next] = true
		} else {
			try3(next, ops, seen, depth+1)
		}
	}

}

func part1(ops []operation) {
	seen := map[int]bool{0: true}
	try3(0, ops, seen, 0)
	fmt.Println("Part 1 sum:", sumVals(seen))
}

func tryMore(current int, ops []operation, seen map[int]bool) {
	for _, o := range ops {
		next := o.applyLimited(current)
		if !seen[next] {
			seen[next] = true
			tryMore(next, ops, seen)
		}
	}
}

func part2(ops []operation) {
	seen := map[int]bool{0: true}
	tryMore(0, ops, seen)
	fmt.Println("Part 2 sum:", sumVals(seen))
}

func main() {
	ops := makeOperations()
	part1(ops)
	part2(ops)
}
