package main

import (
	"aoc2026/shared"
	_ "embed"
	"strconv"
)

//go:embed input.txt
var input string

var d = day3{}

func main() {
	shared.Run(input, d)
}

type day3 struct{}

func buildTreeMap(input string) [][]uint8 {
	lines := shared.Lines(input)

	treeMap := make([][]uint8, len(lines))

	for i, line := range lines {
		treeMap[i] = make([]uint8, len(line))
		for j, char := range line {
			switch char {
			case '#':
				treeMap[i][j] = 1
			}
		}
	}

	return treeMap
}

func (d day3) Part1(input string) string {
	var treeMap [][]uint8 = buildTreeMap(input)

	squares := 0

	for y, row := range treeMap {
		for x, val := range row {
			if val != 1 {
				continue
			}

			// Look ahead to all other trees in row
			for offset := x + 1; offset < len(row); offset++ {
				if treeMap[y][offset] != 1 {
					continue
				}

				// Got a tree, check if it is a square
				// bound check
				length := offset - x

				if y+length > len(treeMap)-1 {
					continue
				}

				if x+length > len(row)-1 {
					continue
				}

				// Check bottom left
				if treeMap[y+length][x] != 1 {
					continue
				}

				// Check bottom right
				if treeMap[y+length][x+length] != 1 {
					continue
				}

				// Got a square
				squares++
			}
		}
	}

	return strconv.Itoa(squares)
}

func (d day3) Part2(input string) string {
	var treeMap [][]uint8 = buildTreeMap(input)

	squares := 0

	for y, row := range treeMap {
		for x, val := range row {
			if val != 1 {
				continue
			}

			for rx := x + 1; rx < len(row); rx++ {
				dx := rx - x
				for ry := y; ry < len(treeMap); ry++ {
					dy := ry - y

					// Check R
					if !isTree(&treeMap, x+dx, y+dy) {
						continue
					}

					// Check B
					if !isTree(&treeMap, x+dx-dy, y+dy+dx) {
						continue
					}

					// Check L
					if !isTree(&treeMap, x-dy, y+dx) {
						continue
					}

					squares++
				}
			}
		}
	}

	return strconv.Itoa(squares)
}

func isTree(treeMap *[][]uint8, x, y int) bool {
	if y >= 0 && y < len(*treeMap) && x >= 0 && x < len((*treeMap)[y]) {
		return (*treeMap)[y][x] == 1
	}

	return false
}
