package main

import (
	"fmt"
	"io"
	"sort"
	"strconv"

	"advent-of-code-2026/aoc"
)

// Part1 multiplies together the three IDs that appear most often.
func Part1(r io.Reader) (int, error) {
	counts := map[int]int{}
	lines, err := aoc.Lines(r)
	if err != nil {
		return 0, err
	}
	for _, line := range lines {
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return 0, fmt.Errorf("bad id %q: %w", line, err)
		}
		counts[n]++
	}
	if len(counts) < 3 {
		return 0, fmt.Errorf("need at least 3 distinct ids, got %d", len(counts))
	}
	ids := make([]int, 0, len(counts))
	for id := range counts {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return counts[ids[i]] > counts[ids[j]] })
	return ids[0] * ids[1] * ids[2], nil
}

// Part2 is not solved yet.
func Part2(r io.Reader) (int, error) {
	counts := map[int]int{}
	lines, err := aoc.Lines(r)
	if err != nil {
		return 0, err
	}
	for _, line := range lines {
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return 0, fmt.Errorf("bad id %q: %w", line, err)
		}
		counts[n]++
	}
	if len(counts) < 3 {
		return 0, fmt.Errorf("need at least 3 distinct ids, got %d", len(counts))
	}
	ids := make([]int, 0, len(counts))
	for id := range counts {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return counts[ids[i]] < counts[ids[j]] })
	return ids[0] * ids[1] * ids[2], nil
}

func main() {
	aoc.Run(Part1)
}
