package main

import (
	"fmt"
	"io"

	"advent-of-code-2026/aoc"
)

var illegible byte = '?'

func CountLine(line string) int {
	lineLength := len(line)
	fmt.Println("lineLength: ", lineLength)

	// lineLength is the upper limit, so we loop on that.
	// Try every pattern length, from one character up to the length of the line.
	for patternLength := 1; patternLength <= lineLength; patternLength++ {
		pattern := line[:patternLength]
		fmt.Println("pattern: ", pattern)

		patternPosition := 0
		matches := true
		// Loop the whole string to check the pattern.
		for linePosition := range lineLength {
			fmt.Println("linePosition: ", linePosition)

			// If the character in the line does not match the character in the pattern, we set matches to false and break.
			if line[linePosition] != pattern[patternPosition] && line[linePosition] != illegible {
				matches = false
				break
			}
			// Move to the next character in the pattern, wrapping around if necessary.
			patternPosition++
			if patternPosition == patternLength {
				patternPosition = 0
			}
		}

		// if we are at the end, and we match the pattern, we return the pattern length.
		if matches {
			return patternLength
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
	for _, line := range lines {
		fmt.Println(line)
		patternLength := CountLine(line)
		fmt.Println("patternLength: ", patternLength)
	}

	total := 0

	return total, nil
}

func main() {
	aoc.Run(Part1)
}
