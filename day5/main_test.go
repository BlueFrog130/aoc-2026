package main

import "testing"

type buttonCase struct {
	name        string
	input, x, y int
	want        int
}

func runButtonCases(t *testing.T, command int, cases []buttonCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := applyButton(c.input, command, c.x, c.y)
			if got != c.want {
				t.Errorf("applyButton(%d, %d, %d, %d) = %d; want %d", c.input, command, c.x, c.y, got, c.want)
			}
		})
	}
}

func TestApplyButtonAppendZero(t *testing.T) {
	runButtonCases(t, 0, []buttonCase{
		{"zero to zero", 0, 0, 0, 0},
		{"zero to number", 72, 0, 0, 720},
	})
}

func TestApplyButtonMultiply(t *testing.T) {
	runButtonCases(t, 1, []buttonCase{
		{"single digit", 6, 9, 0, 54},
		{"multiple digits", 123, 7, 0, 861},
		{"by one", 42, 1, 0, 42},
		{"by zero", 42, 0, 0, 0},
		{"zero input", 0, 9, 0, 0},
	})
}

func TestApplyButtonDivide(t *testing.T) {
	runButtonCases(t, 2, []buttonCase{
		{"exact", 54, 3, 0, 18},
		{"by one", 42, 1, 0, 42},
		{"by itself", 7, 7, 0, 1},
		{"zero input", 0, 3, 0, 0},
		{"truncates remainder", 10, 3, 0, 3},
	})
}

func TestApplyButtonReplace(t *testing.T) {
	runButtonCases(t, 3, []buttonCase{
		{"single digit", 1, 1, 9, 9},
		{"every occurrence", 1213, 1, 9, 9293},
		{"no match", 234, 1, 9, 234},
		{"same digit", 121, 1, 1, 121},
		{"inner and trailing zeros", 1020, 0, 9, 1929},
		{"leading digit becomes zero", 123, 1, 0, 23},
		{"all digits become zero", 111, 1, 0, 0},
		{"keeps existing target digits", 1919, 1, 9, 9999},
		{"zero input without match", 0, 1, 9, 0},
		{"zero input with match", 0, 0, 9, 9},
	})
}

func TestApplyButtonOctal(t *testing.T) {
	runButtonCases(t, 4, []buttonCase{
		{"zero", 0, 0, 0, 0},
		{"below base", 7, 0, 0, 7},
		{"base", 8, 0, 0, 10},
		{"two octal digits", 63, 0, 0, 77},
		{"base squared", 64, 0, 0, 100},
		{"inner zero", 65, 0, 0, 101},
		{"larger number", 729, 0, 0, 1331},
	})
}

func TestApplyButtonBackspace(t *testing.T) {
	runButtonCases(t, 5, []buttonCase{
		{"multiple digits", 729, 0, 0, 72},
		{"trailing zero", 720, 0, 0, 72},
		{"single digit", 7, 0, 0, 0},
		{"zero", 0, 0, 0, 0},
	})
}

func TestApplyButtonUnknownCommandPanics(t *testing.T) {
	for _, command := range []int{-1, 6} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("applyButton with command %d did not panic", command)
				}
			}()
			applyButton(1, command, 0, 0)
		}()
	}
}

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
