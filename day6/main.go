package main

import (
	_ "embed"
	"strconv"
	"strings"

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
	graph := make(map[int][]int)

	for line := range shared.LinesSeq(input) {
		parts := strings.Split(line, "-")
		fromStr := parts[0]
		toStr := strings.Split(parts[1], ",")

		from64, _ := strconv.ParseInt(fromStr, 10, 0)
		from := int(from64)

		_, fromExists := graph[from]

		if !fromExists {
			graph[from] = make([]int, 0)
		}

		for _, str := range toStr {
			to64, _ := strconv.ParseInt(str, 10, 0)
			to := int(to64)
			_, toExists := graph[to]

			if !toExists {
				graph[to] = make([]int, 0)
			}

			graph[from] = append(graph[from], to)
			graph[to] = append(graph[to], from)
		}
	}

	return ""
}

func (d day) Part2(input string) string {
	return ""
}
