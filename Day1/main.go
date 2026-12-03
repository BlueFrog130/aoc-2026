package main

import (
	_ "embed"
	"strconv"
	"strings"

	"aoc2026/shared"
)

//go:embed input.txt
var input string
var d = day1{}

func main() {
	shared.Run(input, d)
}

type day1 struct{}

func (day1) Part1(input string) string {
	var counts [1000]int
	for line := range strings.Lines(input) {
		counts[shared.Atoi(line)]++
	}

	var top [3]int // values, ordered by count (highest first)
	for v, c := range counts {
		switch {
		case c > counts[top[0]]:
			// set this to firsr slot, bump other 2
			top = [3]int{v, top[0], top[1]}
		case c > counts[top[1]]:
			// swap this for 2, move 2 to 3
			top[1], top[2] = v, top[1]
		case c > counts[top[2]]:
			// swap out 3rd
			top[2] = v
		}
	}
	return strconv.Itoa(top[0] * top[1] * top[2])
}

func (d day1) Part2(input string) string {
	return ""
}
