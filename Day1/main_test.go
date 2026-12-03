package main

import "testing"

func BenchmarkPart1(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		d.Part1(input)
	}
}

func BenchmarkPart2(b *testing.B) {
	for b.Loop() {
		d.Part2(input)
	}
}
