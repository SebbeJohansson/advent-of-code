package main

import (
	"testing"

	"advent-of-code-2026/aoc/aoctest"
)

func TestPart1(t *testing.T) {
	// aoctest.Expect(t, Part1, "test-input.txt", 1)
	// aoctest.ExpectFunc(t, CountLine, "rgbrgbrgbr", 3)
	aoctest.ExpectFunc(t, CountLine, "?rv", 2)
	// aoctest.ExpectFunc(t, CountLine, "o??v???y", 5)
	// aoctest.ExpectFunc(t, CountLine, "??bg?v??", 4)
	// aoctest.ExpectFunc(t, CountLine, "??b?????", 1)
	// aoctest.ExpectFunc(t, CountLine, "???", 1)
}
