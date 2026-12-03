package main

import (
	"testing"

	"advent-of-code-2026/aoc/aoctest"
)

func TestExample(t *testing.T) {
	aoctest.Expect(t, Solve, "test-input.txt", 186276)
}
