package main

import (
	"cmp"
	_ "embed"
	"slices"
	"strconv"

	"aoc2026/shared"
)

//go:embed input.txt
var input string
var d = day2{}
var dOpt = day2{}

func main() {
	shared.Run(input, d)
}

type day2 struct{}

func (d day2) Part1(input string) string {
	track := [...]rune{'r', 'o', 'y', 'g', 'b', 'v'}
	cur := 0
	dist := 0

	for _, target := range input {
		for {
			cur++
			if cur == len(track) {
				cur = 0
			}
			dist++
			if track[cur] == target {
				break
			}
		}
	}

	return strconv.Itoa(dist)
}

func (d day2) Part2(input string) string {
	// Desired sorting is rrrrvvvvvbbbbbggggggyyyyyooooo
	var rank = map[rune]int{
		'r': 0,
		'v': 1,
		'b': 2,
		'g': 3,
		'y': 4,
		'o': 5,
	}

	runes := []rune(input)
	slices.SortFunc(runes, func(a, b rune) int {
		return cmp.Compare(rank[a], rank[b])
	})

	track := [...]rune{'r', 'o', 'y', 'g', 'b', 'v'}
	cur := 0
	dist := 0

	for _, target := range runes {
		for {
			cur++
			if cur == len(track) {
				cur = 0
			}
			dist++
			if track[cur] == target {
				break
			}
		}
	}

	return strconv.Itoa(dist)
}
