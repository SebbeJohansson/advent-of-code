// Package aoc holds the shared plumbing for each day's main().
package aoc

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// Solver reads a puzzle input and returns the answer.
type Solver[T any] func(io.Reader) (T, error)

// Run opens the input file, passes it to solve and prints the answer.
// The input path is the first command-line argument, or "input.txt".
// On any error it prints to stderr and exits with status 1.
func Run[T any](solve Solver[T]) {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	ans, err := SolveFile(path, solve)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(ans)
}

// Lines reads all of r and returns its lines with surrounding
// whitespace trimmed. Blank lines are kept, since puzzles often
// use them to separate groups. Lines may be up to 1 MB long.
func Lines(r io.Reader) ([]string, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	var lines []string
	for sc.Scan() {
		lines = append(lines, strings.TrimSpace(sc.Text()))
	}
	return lines, sc.Err()
}

// SolveFile opens path, runs solve on it and closes the file.
func SolveFile[T any](path string, solve Solver[T]) (T, error) {
	f, err := os.Open(path)
	if err != nil {
		var zero T
		return zero, err
	}
	defer f.Close()
	return solve(f)
}
