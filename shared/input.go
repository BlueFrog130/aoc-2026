// Package shared holds helpers used across every day's solution.
package shared

import (
	"iter"
	"strconv"
	"strings"
)

// Lines splits raw input into lines, dropping a trailing newline and any \r
// (so inputs saved with Windows line endings behave the same).
func Lines(input string) []string {
	input = strings.ReplaceAll(input, "\r\n", "\n")
	input = strings.TrimRight(input, "\n")
	if input == "" {
		return nil
	}
	return strings.Split(input, "\n")
}

func LinesSeq(input string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for line := range strings.Lines(input) {
			if !yield(strings.TrimRight(line, "\r\n")) {
				return
			}
		}
	}
}

// Ints parses one integer per line.
func Ints(input string) []int {
	lines := Lines(input)
	out := make([]int, len(lines))
	for i, line := range lines {
		out[i] = Atoi(line)
	}
	return out
}

// Atoi parses an integer and panics on bad input; puzzle input is trusted.
func Atoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(err)
	}
	return n
}
