package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
)

//go:embed inputs.txt
var inputProgram string

const numPositions = 6

var ordering = []uint8("roygbvroygbv")
var positions map[uint8]int

func init() {
	positions = map[uint8]int{}
	for i := range numPositions {
		positions[ordering[i]] = i
	}
}

// compute the distance covered by a program
func computeLength(program []uint8) int {
	distance := 0
	for _, step := range program {
		segment := distance / numPositions
		offset := distance % numPositions
		wantOffset := positions[step] % numPositions
		if wantOffset <= offset {
			segment++
		}
		distance = segment*numPositions + wantOffset
	}
	return distance
}

// partition an array into two, one that only contains the match character and another than contains everything else
func partition(array []uint8, s1 uint8) (this []uint8, rest []uint8) {
	for _, e := range array {
		if e == s1 {
			this = append(this, e)
		} else {
			rest = append(rest, e)
		}
	}
	return this, rest
}

// lame, stdlib should have slices.LastIndex
func lastIndex(array []uint8, x uint8) int {
	for i, a := range slices.Backward(array) {
		if a == x {
			return i
		}
	}
	panic("invariant violated")
}

// given a character, returns the next best candidates to find in order.
func candidatesInOrder(startChar uint8) []uint8 {
	var nextCandidates []uint8
	first := slices.Index(ordering, startChar)
	last := lastIndex(ordering, startChar)
	for i := last; i > first; i-- {
		nextCandidates = append(nextCandidates, ordering[i])
	}
	return nextCandidates
}

type result struct {
	optimized []uint8
	seen      map[uint8]bool
	remaining []uint8
}

// moves chars from remaining to optimized inside the result, recursively, one character at a time
func convertToLongest(r result, startChar uint8) result {
	for _, candidate := range candidatesInOrder(startChar) {
		if r.seen[candidate] { // already processed
			continue
		}
		if !slices.Contains(r.remaining, candidate) { // not available
			r.seen[candidate] = true
			continue
		}

		// add the candidate jumps
		next, rest := partition(r.remaining, candidate)
		r.optimized = append(r.optimized, next...)
		r.remaining = rest
		r.seen[candidate] = true

		// reprocess with this candidate as a starting point
		return convertToLongest(r, candidate)
	}
	// nothing left to process
	if len(r.remaining) > 0 {
		panic("invariant violated")
	}
	return r
}

func main() {
	steps := []uint8(strings.TrimSpace(inputProgram))
	fmt.Println("Part 1 length:", computeLength(steps))
	r := result{
		seen:      map[uint8]bool{},
		remaining: steps,
	}
	r = convertToLongest(r, 'r')
	if len(r.optimized) != len(steps) {
		panic("invariant violated")
	}
	fmt.Println("Part 2 length:", computeLength(r.optimized))
}
