package main

import (
	_ "embed"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

type instruction struct {
	add     bool
	number  int64
	cond    bool
	less    bool
	condVal int64
	text    string
}

func (i instruction) execute(acc int64) int64 {
	exec := true
	if i.cond && ((i.less && acc >= i.condVal) || (!i.less && acc <= i.condVal)) {
		exec = false
	}
	if !exec {
		return acc
	}
	if i.add {
		return acc + i.number
	}
	return i.number - acc
}

var instructions []instruction

func execute(initial int64, instructions []instruction) int64 {
	acc := initial
	for _, inst := range instructions {
		acc = inst.execute(acc)
	}
	return acc
}

func toInt(s string) int64 {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		panic(fmt.Sprintf("%s: %v", s, err))
	}
	return n
}

func init() {
	log.SetFlags(0)
	re := regexp.MustCompile(`acc = (acc|(?:-?\d+)) [+-] (acc|(-?\d+))\s*(if acc ([><]) (-?\d+))?`)
	for line := range strings.SplitSeq(strings.TrimSpace(input), "\n") {
		if !re.MatchString(line) {
			panic("no match for:" + line)
		}
		m := re.FindStringSubmatch(line)
		var inst instruction
		inst.text = line
		if m[1] == "acc" {
			inst.add = true
			inst.number = toInt(m[3])
		} else {
			inst.number = toInt(m[1])
		}
		if m[4] != "" {
			inst.cond = true
			inst.condVal = toInt(m[6])
			if m[5] == "<" {
				inst.less = true
			}
		}
		log.Printf("%s: %+v", line, inst)
		instructions = append(instructions, inst)
	}
}

func part1() {
	fmt.Println("Part 1", execute(2026, instructions))
}

func main() {
	part1()
}
