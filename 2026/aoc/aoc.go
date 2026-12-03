// Package aoc holds the shared plumbing for each day's main().
package aoc

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

// Solver reads a puzzle input and returns the answer.
type Solver[T any] func(io.Reader) (T, error)

// ErrTodo is returned by a part that is not solved yet.
// Run prints "not solved yet" for it instead of failing.
var ErrTodo = errors.New("not solved yet")

// Run reads the input file once and prints the answer of each part.
// Pass the parts you have: aoc.Run(Part1) or aoc.Run(Part1, Part2).
//
//	go run .              every part on input.txt
//	go run . -part 2      only part 2
//	go run . test-input.txt
//
// On any error other than ErrTodo it exits with status 1.
func Run[T any](parts ...Solver[T]) {
	only := flag.Int("part", 0, "run only this part (1, 2, ...); 0 runs all")
	flag.Parse()
	path := "input.txt"
	if flag.NArg() > 0 {
		path = flag.Arg(0)
	}
	if *only < 0 || *only > len(parts) {
		fmt.Fprintf(os.Stderr, "part %d does not exist; this day has %d part(s)\n", *only, len(parts))
		os.Exit(1)
	}
	input, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ok := true
	for i, solve := range parts {
		if *only == 0 || *only == i+1 {
			ok = printPart(i+1, solve, input) && ok
		}
	}
	if !ok {
		os.Exit(1)
	}
}

func printPart[T any](n int, solve Solver[T], input []byte) bool {
	ans, err := solve(bytes.NewReader(input))
	switch {
	case errors.Is(err, ErrTodo):
		fmt.Printf("Part %d: %v\n", n, err)
	case err != nil:
		fmt.Fprintf(os.Stderr, "Part %d: %v\n", n, err)
		return false
	default:
		fmt.Printf("Part %d: %v\n", n, ans)
	}
	return true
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
