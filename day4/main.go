package main

import (
	"aoc2026/shared"
	_ "embed"
	"strconv"
)

//go:embed input.txt
var input string

var d = day4{}

func main() {
	shared.Run(input, d)
}

type day4 struct{}

func (d day4) Part1(input string) string {
	sum := 0
	for _, line := range shared.Lines(input) {
		length := len(line)

		for p := 1; p <= length; p++ {
			buckets := make([]rune, p)
			valid := true

			for i, ch := range line {
				if ch == '?' {
					continue
				}

				idx := i % p
				if buckets[idx] == 0 {
					buckets[idx] = ch
				} else if buckets[idx] != ch {
					valid = false
					break
				}
			}

			if valid {
				sum += p
				break
			}
		}
	}

	return strconv.Itoa(sum)
}

func (d day4) Part2(input string) string {
	clean := make([]rune, 0)

	for _, ch := range input {
		if ch == '\r' || ch == '\n' {
			continue
		}
		clean = append(clean, ch)
	}

	for p := 1; p <= len(clean); p++ {
		buckets := make([]rune, p)
		valid := true

		for i, ch := range clean {
			if ch == '?' || ch == '\r' || ch == '\n' {
				continue
			}

			idx := i % p
			if buckets[idx] == 0 {
				buckets[idx] = ch
			} else if buckets[idx] != ch {
				valid = false
				break
			}
		}

		if valid {
			return strconv.Itoa(p)
		}
	}

	return strconv.Itoa(len(clean))
}
