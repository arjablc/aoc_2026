package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

type Point struct {
	x int
	y int
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Errorf("Opening file:", err)
		os.Exit(1)
	}
	scanner := bufio.NewScanner(file)
	lines := parseFile(*scanner)

	var treePoints []Point

	// Take the coordinates of the trees only
	for i := 0; i < len(lines); i++ {
		for j := 0; j < len(lines[i]); j++ {
			if lines[i][j] == '#' {
				treePoints = append(treePoints, Point{i, j})
			}
		}
	}

	fmt.Printf("Part One: %d\n", partOne(lines, treePoints))
	fmt.Printf("Part Two: %d", partTwo(lines, treePoints))

}

func partTwo(lines []string, treePoints []Point) int {
	sqCounter := 0

	for i := 0; i < len(treePoints); i++ {
		for j := 0; j < len(treePoints); j++ {
			if i == j {
				continue
			}
			a := treePoints[i]
			b := treePoints[j]

			dx := a.x - b.x
			dy := a.y - b.y

			if !(dx > 0 && dy >= 0) {
				continue
			}

			// corresponding left points i.e c and d
			c := Point{x: a.x - dy, y: a.y + dx}
			d := Point{x: b.x - dy, y: b.y + dx}

			if slices.Contains(treePoints, c) && slices.Contains(treePoints, d) {
				sqCounter++
			}

		}
	}
	return sqCounter

}

func partOne(lines []string, treePoints []Point) int {
	squareCounter := 0
	gridBoundary := len(lines)
	for _, point := range treePoints {
		// for every length of side of a potential square
		for i := 1; i < gridBoundary; i++ {
			isSq := isSquare(point, i, treePoints)
			if isSq {
				squareCounter++
			}
		}

	}

	return squareCounter

}

func isSquare(point Point, distance int, lookup []Point) bool {

	// check bottom left corner
	botLeft := slices.Contains(lookup, Point{x: point.x + distance, y: point.y})
	topRight := slices.Contains(lookup, Point{x: point.x, y: point.y + distance})
	botRight := slices.Contains(lookup, Point{x: point.x + distance, y: point.y + distance})
	return botLeft && botRight && topRight

}

func parseFile(scanner bufio.Scanner) []string {
	var lines []string
	for scanner.Scan() {
		trimmed := strings.TrimLeft(scanner.Text(), " \n")
		lines = append(lines, trimmed)
	}
	return lines
}
