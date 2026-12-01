// Package aoctest holds the shared plumbing for each day's tests.
package aoctest

import (
	"testing"

	"advent-of-code-2026/aoc"
)

// Expect runs solve on the file at path and fails the test
// if it returns an error or an answer other than want.
func Expect[T comparable](t *testing.T, solve aoc.Solver[T], path string, want T) {
	t.Helper()
	got, err := aoc.SolveFile(path, solve)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if got != want {
		t.Fatalf("%s: got %v, want %v", path, got, want)
	}
}
