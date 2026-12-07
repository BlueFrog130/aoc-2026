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
var dOpt = day2Opt{}

func main() {
	shared.Run(input, d)

	shared.Run(input, dOpt)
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

type day2Opt struct{}

const track = "roygbv"

func (d day2Opt) Part1(input string) string {
	trackPos := [256]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

	dist, cur := 0, 0

	for _, target := range input {
		next := trackPos[target]
		// Steps forward from cur to next, same color loops around (6)
		dist += (next-cur+len(track)-1)%len(track) + 1
		cur = next
	}

	return strconv.Itoa(dist)
}

func (d day2Opt) Part2(input string) string {
	counts := [256]int{'r': 0, 'o': 0, 'y': 0, 'g': 0, 'b': 0, 'v': 0}

	for _, r := range input {
		counts[r]++
	}

	dist := 1 // starting at 1 to account for the start at 'r', assumes no missing 'r' inputs

	for _, c := range track {
		dist += counts[c]*6 - 1
	}

	return strconv.Itoa(dist)
}
