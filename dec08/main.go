package main

import (
	_ "embed"
	"fmt"
	"log"
	"math"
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
	start  int64
	length int
}

var in inputs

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
			in.start = int64(toInt(v) - 1)
		case "Password length":
			in.length = toInt(v)
		default:
			panic("bad keyword:" + k)
		}
	}
	log.Println("inputs:", in)
}

func reverse(s string) string {
	b := []uint8(s)
	l := len(b)
	for i := 0; i < l/2; i++ {
		b[i], b[l-i-1] = b[l-i-1], b[i]
	}
	return string(b)
}

/*
	seed-len + 1 + 2 + 3 + ... + n >= start-offset + length
	1 + 2 + ... + n >= (start-offset + length - seed-len)
	n * (n + 1 ) / 2 >= fixed-number
	n * (n + 1 ) >= 2*fixed-number
	n approx= 2*sqrt(2*fixed-number)
	We only need to store the first 2n chars - `n` chars at nth position, because we will be able to extract whatever we want from it.
*/

func getPassword(startOffset int64) string {
	end := in.start + startOffset + int64(in.length)
	current := in.seed
	currentLength := int64(len(current))
	n := int(2 * math.Sqrt(2*float64(end)))
	buildString := true

	counter := 0
	for {
		if buildString {
			piece := current[counter : 2*counter+1]
			current += reverse(piece)
			if len(current) > n {
				log.Println("stop storing at counter", counter, "length:", len(current))
				buildString = false
			}
		}
		prevLength := currentLength
		currentLength += int64(counter + 1)
		if currentLength >= end {
			previousPiece := reverse(current[counter-1 : 2*(counter-1)+1])
			piece := reverse(current[counter : 2*counter+1])
			endIndex := int(end - prevLength)
			startIndex := endIndex - in.length
			var leading string
			if startIndex < 0 {
				leading = previousPiece[len(previousPiece)+startIndex:]
				startIndex = 0
			}
			trailing := piece[startIndex:endIndex]
			return leading + trailing
		}
		counter++
	}
}

func main() {
	fmt.Println("Part 1:", getPassword(0))
	fmt.Println("Part 2:", getPassword(100000000000000))
}
