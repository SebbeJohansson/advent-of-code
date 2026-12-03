package main

import (
	"testing"

	"advent-of-code-2026/aoc/aoctest"
)

func TestPart1(t *testing.T) {
	aoctest.ExpectFunc(t, CalculateSteps, "roygbv", 11)
	aoctest.ExpectFunc(t, CalculateSteps, "vbgyor", 30)
	aoctest.ExpectFunc(t, CalculateSteps, "vvvvvv", 35)
	aoctest.Expect(t, Part1, "test-input.txt", 53)
}

func TestPart2(t *testing.T) {
	aoctest.ExpectFunc(t, SortedSteps, "vrvbvg", 33)
	aoctest.ExpectFunc(t, SortedSteps, "groovyyoyo", 55)
	aoctest.ExpectFunc(t, SortedSteps, "roygbvroygbvroygbv", 103)
	aoctest.Expect(t, Part2, "test-input.txt", 283)
}
