package main

import (
	_ "embed"

	"aoc2026/shared"
)

//go:embed input.txt
var input string
var d = day{}

func main() {
	shared.Run(input, d)
}

type day struct{}

func (day) Part1(input string) string {
	return ""
}

func (d day) Part2(input string) string {
	return ""
}
