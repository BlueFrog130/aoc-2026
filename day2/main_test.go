package main

import "testing"

func BenchmarkPart1(b *testing.B) {
	for b.Loop() {
		d.Part1(input)
	}
}

func BenchmarkPart2(b *testing.B) {
	for b.Loop() {
		d.Part2(input)
	}
}

func BenchmarkPart1Opt(b *testing.B) {
	for b.Loop() {
		dOpt.Part1(input)
	}
}

func BenchmarkPart2Opt(b *testing.B) {
	for b.Loop() {
		dOpt.Part2(input)
	}
}
