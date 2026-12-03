package main

import (
	"fmt"
	"io"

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

func CalculateSteps(steps string) int {
	positions := map[string]int{}
	positions["r"] = 0
	positions["o"] = 1
	positions["y"] = 2
	positions["g"] = 3
	positions["b"] = 4
	positions["v"] = 5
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

// Solve multiplies together the three IDs that appear most often.
func Solve(r io.Reader) (int, error) {
	lines, err := aoc.Lines(r)
	if err != nil {
		return 0, err
	}
	fmt.Println("lines: ", lines)
	total := CalculateSteps(lines[0])
	return total, nil
}

func main() {
	aoc.Run(Solve)
}
