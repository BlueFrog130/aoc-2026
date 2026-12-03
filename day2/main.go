package main

import (
	_ "embed"

	"aoc2026/shared"
)

//go:embed input.txt
var input string

func main() {
	shared.Run(input, part1, part2)
}

func part1(in string) int {
	lines := shared.Lines(in)
	_ = lines
	return 0
}

func part2(in string) int {
	return 0
}
