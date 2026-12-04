package main

import (
	"fmt"
	"io"
	"strings"

	"advent-of-code-2026/aoc"
)

/*

?rv

1 box: _
? -> skip         _
r -> write        r
v -> r is not v   fail

2 boxes: _ _
? -> skip         _ _
r -> write        _ r
v -> write        v r
done -> 2


*/

var illegible byte = '?'

const unknown byte = '_'

func CountLine(line string) int {
	lineLength := len(line)
	fmt.Println("lineLength: ", lineLength)

	// lineLength is the upper limit, so we loop on that.
	// Try every pattern length, from one character up to the length of the line.
	for instructions := 1; instructions <= lineLength; instructions++ {
		boxes := []byte(strings.Repeat(string(unknown), instructions))
		fmt.Println("pattern: ", boxes)

		box := 0
		matches := true
		// Loop the whole string to check the pattern.
		for linePosition := range lineLength {
			color := line[linePosition]
			fmt.Println("linePosition: ", linePosition)

			if color == illegible { // Smudge, no need to do anything.
			} else if boxes[box] == unknown { // No color decided here yet, grab from barcode.
				boxes[box] = color
			} else if boxes[box] != color { // Color mismatch, break and try next pattern length.
				matches = false
				break
			}

			// Move to the next character in the pattern, wrapping around if necessary.
			box++
			if box == instructions {
				box = 0
			}
		}

		// if we are at the end, and we match the pattern, we return the pattern length.
		if matches {
			return instructions
		}
	}
	// If no pattern is found, return the length of the line.
	return lineLength
}

func Part1(r io.Reader) (int, error) {
	lines, err := aoc.Lines(r)
	if err != nil {
		return 0, err
	}

	total := 0
	for _, line := range lines {
		fmt.Println(line)
		total += CountLine(line)
		// fmt.Println("patternLength: ", patternLength)
	}

	fmt.Println("total: ", total)

	return total, nil
}

func Part1(r io.Reader) (int, error) {
	lines, err := aoc.Lines(r)
	if err != nil {
		return 0, err
	}

	total := 0
	for _, line := range lines {
		fmt.Println(line)
		total += CountLine(line)
		// fmt.Println("patternLength: ", patternLength)
	}

	fmt.Println("total: ", total)

	return total, nil
}

func main() {
	aoc.Run(Part1)
}
