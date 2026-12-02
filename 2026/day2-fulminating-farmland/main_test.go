package main

import (
	"testing"

	"advent-of-code-2026/aoc/aoctest"
)

func TestExample(t *testing.T) {
	aoctest.ExpectFunc(t, CalculateSteps, "roygbv", 11)
	aoctest.ExpectFunc(t, CalculateSteps, "vbgyor", 30)
	aoctest.ExpectFunc(t, CalculateSteps, "vvvvvv", 35)
	aoctest.Expect(t, Solve, "test-input.txt", 53)
}
