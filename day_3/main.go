package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Point struct {
	x int
	y int
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Opening file: %v\n", err)
		os.Exit(1)
	}
	scanner := bufio.NewScanner(file)
	lines := parseFile(*scanner)

	treePoints := make(map[Point]struct{})

	// Take the coordinates of the trees only
	for i := 0; i < len(lines); i++ {
		for j := 0; j < len(lines[i]); j++ {
			if lines[i][j] == '#' {
				point := Point{i, j}
				treePoints[point] = struct{}{}
			}
		}
	}

	fmt.Printf("Part One: %d\n", partOne(len(lines), treePoints))
	fmt.Printf("Part Two: %d", partTwo(treePoints))

}

func partTwo(treePoints map[Point]struct{}) int {
	sqCounter := 0

	for a := range treePoints {
		for b := range treePoints {
			if a == b {
				continue
			}

			dx := a.x - b.x
			dy := a.y - b.y

			if !(dx > 0 && dy >= 0) {
				continue
			}

			// corresponding left points i.e c and d
			c := Point{x: a.x - dy, y: a.y + dx}
			d := Point{x: b.x - dy, y: b.y + dx}

			if _, exists := treePoints[c]; exists {
				if _, exists := treePoints[d]; exists {
					sqCounter++
				}
			}

		}
	}
	return sqCounter

}

func partOne(gridLen int, treePoints map[Point]struct{}) int {
	squareCounter := 0
	for point := range treePoints {
		// for every length of side of a potential square
		for i := 1; i < gridLen; i++ {
			isSq := isSquare(point, i, treePoints)
			if isSq {
				squareCounter++
			}
		}

	}

	return squareCounter

}

func isSquare(point Point, distance int, lookup map[Point]struct{}) bool {

	// check bottom left corner
	_, botLeft := lookup[Point{x: point.x + distance, y: point.y}]
	_, topRight := lookup[Point{x: point.x, y: point.y + distance}]
	_, botRight := lookup[Point{x: point.x + distance, y: point.y + distance}]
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
