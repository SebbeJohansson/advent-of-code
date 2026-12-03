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

// ExpectFunc calls f with in and fails the test
// if it returns anything other than want.
func ExpectFunc[In any, Out comparable](t *testing.T, f func(In) Out, in In, want Out) {
	t.Helper()
	if got := f(in); got != want {
		t.Fatalf("%v: got %v, want %v", in, got, want)
	}
}
