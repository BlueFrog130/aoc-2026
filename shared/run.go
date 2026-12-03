package shared

import (
	"fmt"
	"time"
)

// Run prints both parts' answers with how long each took.
func Run(input string, sln Solution) {
	for i, part := range []func(string) string{sln.Part1, sln.Part2} {
		start := time.Now()
		answer := part(input)
		fmt.Printf("Part %d: %v (%s)\n", i+1, answer, time.Since(start))
	}
}
