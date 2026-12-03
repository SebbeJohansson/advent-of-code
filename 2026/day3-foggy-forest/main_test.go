package main

import (
	"testing"

	"advent-of-code-2026/aoc/aoctest"
)

func TestPart1(t *testing.T) {
	// One square each
	aoctest.Expect(t, Part1, "test-input-6.txt", 1)
	aoctest.Expect(t, Part1, "test-input-1.txt", 1)
	aoctest.Expect(t, Part1, "test-input-7.txt", 1)
	aoctest.Expect(t, Part1, "test-input-8.txt", 1)
	// Two squares each
	aoctest.Expect(t, Part1, "test-input-9.txt", 2)
	aoctest.Expect(t, Part1, "test-input-10.txt", 2)
	aoctest.Expect(t, Part1, "test-input-2.txt", 2)
	aoctest.Expect(t, Part1, "test-input-3.txt", 2)
	// Five squares (four small, one large)
	aoctest.Expect(t, Part1, "test-input-4.txt", 5)
	// 30 squares
	aoctest.Expect(t, Part1, "test-input-5.txt", 30)
}
