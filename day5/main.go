package main

import (
	_ "embed"
	"strconv"
	"strings"

	"aoc2026/shared"
)

//go:embed input.txt
var input string
var d = day5{}

func main() {
	shared.Run(input, d)
}

type day5 struct{}

// 0 -> Append num
// 1 -> Mult by x
// 2 -> Div by x
// 3 -> Replace x with y
// 4 -> Oct
// 5 -> Backspace

const (
	appendDigit = iota
	multiply
	divide
	replace
	octal
	backspace
)

func applyButton(input, command, x, y int) int {
	switch command {
	case appendDigit:
		return input*10 + x
	case multiply:
		return input * x
	case divide:
		return input / x
	case replace:
		n := input
		// 0 edge case
		if n == 0 && x == 0 {
			return y
		}

		out := 0
		place := 1
		for n > 0 {
			digit := n % 10
			if digit == x {
				digit = y
			}
			out += (digit * place)
			place *= 10
			n /= 10
		}
		return out
	case octal:
		n := input
		octal := 0
		place := 1
		for n > 0 {
			remainder := n % 8
			octal += remainder * place
			n /= 8
			place *= 10
		}
		return octal
	case backspace:
		return input / 10
	default:
		panic("Unknown command")
	}
}

type buttonPress struct {
	command, x, y int
}

func asiiToInt(char byte) int {
	return int(char) - '0'
}

func parseCommand(raw string) buttonPress {
	if raw == "[oct]" {
		return buttonPress{command: 4}
	}
	if raw == "[bksp]" {
		return buttonPress{command: 5}
	}
	slice := raw[1 : len(raw)-1]

	// Mult
	if slice[0] == '*' {
		return buttonPress{command: 1, x: asiiToInt(slice[1])}
	}

	// Div
	if slice[0] == '/' {
		return buttonPress{command: 2, x: asiiToInt(slice[1])}
	}

	// Check for number
	if len(slice) == 1 && slice[0] >= '0' && slice[0] <= '9' {
		return buttonPress{command: 0, x: asiiToInt(slice[0])}
	}

	// Swap
	return buttonPress{command: 3, x: asiiToInt(slice[0]), y: asiiToInt(slice[3])}
}

func (day5) Part1(input string) string {
	rawCommands := strings.Split(input, " ")
	commands := make([]buttonPress, len(rawCommands))

	for i, c := range rawCommands {
		commands[i] = parseCommand(c)
	}

	nums := shared.NewSet[int]()

	// Every 3 button permutation
	for _, command1 := range commands {
		button1 := applyButton(0, command1.command, command1.x, command1.y)
		nums.Add(button1)
		for _, command2 := range commands {
			button2 := applyButton(button1, command2.command, command2.x, command2.y)
			nums.Add(button2)
			for _, command3 := range commands {
				button3 := applyButton(button2, command3.command, command3.x, command3.y)
				nums.Add(button3)
			}
		}
	}

	sum := 0

	for value := range nums.Values() {
		sum += value
	}

	return strconv.Itoa(sum)
}

func (d day5) Part2(input string) string {
	// Make a graph of every possible combination ending in a number < 10000
	rawCommands := strings.Split(input, " ")
	commands := make([]buttonPress, len(rawCommands))

	for i, c := range rawCommands {
		commands[i] = parseCommand(c)
	}

	first := 0
	var queue shared.Queue[int]
	queue.Enqueue(first)
	seen := shared.NewSet(first)
	for queue.Len() > 0 {
		n, _ := queue.Dequeue()
		// Add all commands as children
		for _, c := range commands {
			nextVal := applyButton(n, c.command, c.x, c.y)
			// Can only handle 4 digits
			if nextVal > 9999 || seen.Contains(nextVal) {
				continue
			}
			queue.Enqueue(n)
			seen.Add(nextVal)
		}
	}

	sum := 0

	for value := range seen.Values() {
		sum += value
	}

	return strconv.Itoa(sum)
}
