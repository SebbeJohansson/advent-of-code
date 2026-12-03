package main

import (
	"fmt"
	"io"
	"strings"

	"advent-of-code-2026/aoc"
)

var tree = "#"

type point struct{ x, y int }

func Part1(r io.Reader) (int, error) {
	lines, err := aoc.Lines(r)
	if err != nil {
		return 0, err
	}

	total := 0

	trees := map[point]struct{}{}
	points := []point{}

	for yCoordinate, line := range lines {
		// fmt.Println("yCoordinate: ", yCoordinate)
		// fmt.Println("line: ", line)
		if !strings.Contains(line, tree) {
			continue // y keeps its real value
		}
		for xCoordinate, character := range line {
			// fmt.Println("xCoordinate: ", xCoordinate)
			// fmt.Println("character: ", string(character))
			if string(character) == tree {
				treePoint := point{x: xCoordinate, y: yCoordinate}
				points = append(points, treePoint)
				trees[treePoint] = struct{}{}
			}
		}
		// total := CalculateSteps(line)
		// return total, nil
	}

	fmt.Println("trees", trees)
	for _, topLeftPoint := range points {
		for _, topRightPoint := range points {
			// Skip if different rows (y-coordinates) to avoid double counting
			if topLeftPoint.y != topRightPoint.y {
				continue
			}
			// Skip if the top-right point is not to the right of the top-left point
			if topRightPoint.x <= topLeftPoint.x {
				continue
			}
			fmt.Println("yPoint: ", topLeftPoint, ", xPoint: ", topRightPoint)

			// Check the height of the square based on the x-coordinates of the top points
			height := topRightPoint.x - topLeftPoint.x
			bottomLeftPoint := point{x: topLeftPoint.x, y: topLeftPoint.y + height}
			bottomRightPoint := point{x: topRightPoint.x, y: topRightPoint.y + height}

			// Check if the bottom points exist in the trees map
			if _, ok := trees[bottomLeftPoint]; ok {
				if _, ok := trees[bottomRightPoint]; ok {
					total++
					fmt.Println("Found square with corners:", topLeftPoint, topRightPoint, bottomLeftPoint, bottomRightPoint)
				}
			}

		}
	}

	return total, nil
}

func main() {
	aoc.Run(Part1)
}
