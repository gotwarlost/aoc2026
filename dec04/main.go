package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

var barcodes = strings.Split(strings.TrimSpace(input), "\n")

func isWildcard(c uint8) bool {
	return c == '?'
}

// 2 characters match if they are equal or at least 1 is a wildcard.
func matchChar(c1, c2 uint8) bool {
	return c1 == c2 || isWildcard(c1) || isWildcard(c2)
}

// two segments match if they match characters at every position
func matchSegment(seg1, seg2 []uint8) bool {
	if len(seg1) != len(seg2) {
		panic("wtf")
	}
	for i, s1 := range seg1 {
		if !matchChar(s1, seg2[i]) {
			return false
		}
	}
	return true
}

// a set of segments match if every segment matches every other segment
func matchSegmentSet(segments [][]uint8) bool {
	for i, s1 := range segments {
		for j := i + 1; j < len(segments); j++ {
			if !matchSegment(s1, segments[j]) {
				return false
			}
		}
	}
	return true
}

// create a long wildcard string for extracting padding chars
var wildcards = []uint8(strings.Repeat("?", len(input)+1))

// partition input into segments of supplied length padding wildcards as needed
func makeSegmentSet(in []uint8, segmentLength int) [][]uint8 {
	if segmentLength > len(in) {
		panic("wtf!")
	}
	barcode := append([]uint8(nil), in...)
	var result [][]uint8
	for {
		result = append(result, barcode[:segmentLength])
		barcode = barcode[segmentLength:]
		if len(barcode) == 0 {
			break
		}
		if len(barcode) < segmentLength {
			barcode = append(barcode, wildcards[:segmentLength-len(barcode)]...)
		}
	}
	return result
}

// compute the min instruction length for the barcode.
func computeMinimumLength(in string) int {
	// trailing wildcards don't add to the conversation
	barcode := strings.TrimRight(in, "?")
	// if only wildcards, we need 1 instruction
	if len(barcode) == 0 {
		return 1
	}
	// try matches at various lengths starting with 1
	for i := 0; i < len(barcode); i++ {
		ss := makeSegmentSet([]uint8(barcode), i+1)
		if matchSegmentSet(ss) {
			return i + 1
		}
	}
	// loop should not fall out since the last thing we are trying to match is a single segment
	panic("single segment created at the end should match itself!")
}

func main() {
	total := 0
	for _, bc := range barcodes {
		l := computeMinimumLength(bc)
		total += l
	}
	fmt.Println("P1", total)
	fmt.Println("P2", computeMinimumLength(strings.Join(barcodes, "")))
}
