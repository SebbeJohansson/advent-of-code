package main

import (
	"fmt"
	"io"
	"strings"

	// "sort"
	// "strconv"

	"advent-of-code-2026/aoc"
)

/*
r 6
o 1
y 2
g 3
b 4
v 5



r 0
o 1
y 1
g 1
b 1
v 1
r 1
o 1

r 0
r 6
o 1
y 1
g 1
b 1
v 1

*/

var positions = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func CalculateSteps(steps string) int {
	instructions := steps

	currentPosition := 'r'
	total := 0
	for key, value := range instructions {
		nextCharacter := string(value)
		fmt.Println("key: ", key, ", nextCharacter: ", nextCharacter)
		stepsToNext := (positions[nextCharacter]-positions[string(currentPosition)]+5)%6 + 1
		fmt.Println("Going from ", string(currentPosition), " to ", nextCharacter, " takes ", stepsToNext, " steps")
		fmt.Println("stepsToNext: ", stepsToNext)
		total += stepsToNext
		currentPosition = rune(nextCharacter[0])
	}
	fmt.Println("total steps: ", total)
	return total
}

func SortInstructions(instructions string) string {
	const sortOrder = "rvbgyo"
	counts := map[string]int{}
	for i := 0; i < len(instructions); i++ {
		colour := string(instructions[i])
		counts[colour]++
	}

	var sortedInstructions strings.Builder
	for _, colour := range sortOrder {
		sortedInstructions.WriteString(strings.Repeat(string(colour), counts[string(colour)]))
	}
	return sortedInstructions.String()
}
func SortedSteps(instructions string) int {
	return CalculateSteps(SortInstructions(instructions))
}

// Part1 counts the steps to follow the first line of colours.
func Part1(r io.Reader) (int, error) {
	lines, err := aoc.Lines(r)
	if err != nil {
		return 0, err
	}
	fmt.Println("lines: ", lines)
	total := CalculateSteps(lines[0])
	return total, nil
}

// Part2 is not solved yet.
func Part2(r io.Reader) (int, error) {
	lines, err := aoc.Lines(r)
	if err != nil {
		return 0, err
	}

	fmt.Println("line: ", lines[0])
	sortedLine := SortInstructions(lines[0])
	fmt.Println("sorted line: ", sortedLine)
	total := CalculateSteps(sortedLine)
	fmt.Println("sorted line total: ", total)
	return total, nil
}

func main() {
	aoc.Run(Part1, Part2)
}
