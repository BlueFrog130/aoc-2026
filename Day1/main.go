package main

import (
	_ "embed"
	"slices"
	"strconv"

	"aoc2026/shared"
)

//go:embed input.txt
var input string
var d = day1{}

func main() {
	shared.Run(input, d)
}

type day1 struct{}

func (d day1) Part1(input string) string {
	// Contains the counts, input is 100-999
	var table [899]uint16

	for v := range shared.Map(shared.LinesSeq(input), func(l string) uint16 {
		val, err := strconv.ParseUint(l, 10, 16)
		if err != nil {
			panic(err)
		}
		return uint16(val)
	}) {
		idx := v - 101
		table[idx]++
	}

	maxes := [...]int{-1, -1, -1}

	for i := range 3 {
		for j, v := range table {
			switch maxes[i] {
			case -1:
				maxes[i] = j
			default:
				if slices.Contains(maxes[:], j) {
					continue
				}
				if v > table[maxes[i]] {
					maxes[i] = j
				}
			}
		}
	}

	vals := shared.Map(slices.Values(maxes[:]), func(i int) uint16 {
		return uint16(i + 101)
	})

	agg := shared.Reduce(vals, uint64(1), func(acc uint64, x uint16) uint64 {
		return acc * uint64(x)
	})

	return strconv.FormatUint(agg, 10)
}

func (d day1) Part2(input string) string {
	return ""
}
