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

type op string

const (
	opAppend    op = "a"
	opMult      op = "m"
	opDiv       op = "d"
	opReplace   op = "r"
	opOct       op = "o"
	opBackspace op = "b"
)

type expr struct {
	op op
	v1 int
	v2 int
}

func (e expr) apply(current int) int {
	s := fmt.Sprint(current)

	switch e.op {
	case opOct:
		return toOct(current)
	case opBackspace:
		if len(s) < 2 {
			return 0
		}
		return toInt(s[:len(s)-1])
	case opAppend:
		if current == 0 {
			return e.v1
		}
		return toInt(fmt.Sprintf("%s%d", s, e.v1))
	case opMult:
		return current * e.v1
	case opDiv:
		return current / e.v1
	case opReplace:
		return toInt(strings.ReplaceAll(s, fmt.Sprint(e.v1), fmt.Sprint(e.v2)))
	default:
		panic("unsupported op")
	}
}

func (e expr) applyLimited(current int) int {
	result := e.apply(current)
	if result > 9999 {
		return current
	}
	return result
}

func makeExpressions() []expr {
	var exprs []expr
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
			exprs = append(exprs, expr{op: opBackspace})
		case t == "oct":
			exprs = append(exprs, expr{op: opOct})
		case t[0] == '*':
			exprs = append(exprs, expr{op: opMult, v1: toInt(t[1:])})
		case t[0] == '/':
			exprs = append(exprs, expr{op: opDiv, v1: toInt(t[1:])})
		case strings.Contains(t, "->"):
			i := strings.Index(t, "->")
			exprs = append(exprs, expr{
				op: opReplace,
				v1: toInt(t[:i]),
				v2: toInt(t[i+2:]),
			})
		default:
			exprs = append(exprs, expr{op: opAppend, v1: toInt(t)})
		}
	}
	return exprs
}

func applyExpressions(exprs []expr) int {
	n := 0
	for _, e := range exprs {
		n = e.apply(n)
	}
	return n
}

func allExpressionOfLength(exprs []expr, n int) [][]expr {
	if n < 1 {
		panic("wtf")
	}

	var ret [][]expr
	if n == 1 {
		for _, e := range exprs {
			ret = append(ret, []expr{e})
		}
		return ret
	}

	for _, e := range exprs {
		minusOneExprs := allExpressionOfLength(exprs, n-1)
		for _, me := range minusOneExprs {
			full := append([]expr{e}, me...)
			ret = append(ret, full)
		}
	}
	return ret
}

func sumVals(m map[int]bool) int {
	ret := 0
	for k := range m {
		ret += k
	}
	return ret
}

func part1() {
	exprs := makeExpressions()
	mixers := allExpressionOfLength(exprs, 3)
	seen := map[int]bool{}
	for _, m := range mixers {
		n := applyExpressions(m)
		seen[n] = true
	}
	fmt.Println("Part 1 sum:", sumVals(seen))
}

func tryNext(current int, exprs []expr, seen map[int]bool) {
	// keep applying stuff but terminate when we hit a number already seen
	for _, e := range exprs {
		next := e.applyLimited(current)
		if !seen[next] {
			seen[next] = true
			tryNext(next, exprs, seen)
		}
	}
}

func part2() {
	seen := map[int]bool{0: true}
	exprs := makeExpressions()
	tryNext(0, exprs, seen)
	fmt.Println("Part 2 sum:", sumVals(seen))
}

func main() {
	part1()
	part2()
}
