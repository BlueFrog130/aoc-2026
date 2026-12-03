package main

import "testing"

func BenchmarkPart1(b *testing.B) {
	for b.Loop() {
		part1(input)
	}
}

func BenchmarkPart2(b *testing.B) {
	for b.Loop() {
		part2(input)
	}
}
