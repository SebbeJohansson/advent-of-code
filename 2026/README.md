# Advent of Code 2026

One Go module at the repo root. Each day is a folder with `main.go`, `main_test.go`, `input.txt` and `test-input.txt`.

Shared helpers:

- `aoc.Run(Part1)` or `aoc.Run(Part1, Part2)` in `main()` reads `input.txt` (or the path in the first argument) and prints each part's answer. `-part 2` runs only that part. All parts must return the same type.
- `return 0, aoc.ErrTodo` in a part that is not solved yet prints "not solved yet" instead of failing.
- `aoc.Lines(r)` inside a part returns the input as trimmed lines, blank lines included.
- `aoctest.Expect(t, Part2, "test-input.txt", want)` in tests checks the answer for an input file.

`Part1` and `Part2` have the signature `func(io.Reader) (T, error)`.

Run a day: `cd dayN-name && go run .` (add `-part 2` for one part). Test all days: `go test ./...` from the repo root.
