# Advent of Code 2026

One Go module at the repo root. Each day is a folder with `main.go`, `main_test.go`, `input.txt` and `test-input.txt`.

Shared helpers:

- `aoc.Run(Solve)` in `main()` reads `input.txt` (or the path in the first argument) and prints the answer.
- `aoc.Lines(r)` inside `Solve` returns the input as trimmed lines, blank lines included.
- `aoctest.Expect(t, Solve, "test-input.txt", want)` in tests checks the answer for an input file.

`Solve` has the signature `func(io.Reader) (T, error)`.

Run a day: `cd dayN-name && go run .`. Test all days: `go test ./...` from the repo root.
