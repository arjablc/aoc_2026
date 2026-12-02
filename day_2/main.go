package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {

	waypoints := map[string]int{"r": 1, "o": 2, "y": 3, "g": 4, "b": 5, "v": 6}
	//parse the file
	input, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Errorf("Failed opening file %e", err)
		os.Exit(1)
	}
	strippedInput := strings.Trim(string(input), " ")
	steps := strings.Split(strippedInput, "")
	distance := part_i(steps, waypoints)
	fmt.Printf("distance: %d", distance)
	largestDist := part_ii(steps, waypoints)
	fmt.Printf("Largest distance: %d", largestDist)

}

func part_i(steps []string, waypoints map[string]int) int {

	totalDistance := 0
	currentPos := 1

	for _, step := range steps {
		stepVal, exist := waypoints[step]
		if !exist {
			break
		}
		if stepVal <= currentPos {
			dist := (len(waypoints) - currentPos) + stepVal
			totalDistance += dist
			currentPos = stepVal
			continue
		}
		dist := stepVal - currentPos
		totalDistance += dist
		currentPos = stepVal
	}
	return totalDistance
}

func part_ii(steps []string, waypoints map[string]int) int {
	sortOrder := map[string]int{"r": 7, "o": 2, "y": 3, "g": 4, "b": 5, "v": 6}
	slices.SortFunc(steps, func(a, b string) int {
		// fmt.Printf("a and b in compare:%s %s\n", a, b)
		aval, exits := sortOrder[a]
		if !exits {
			aval = 0
		}
		bval, exits := sortOrder[b]
		if !exits {
			bval = 0
		}
		// fmt.Printf("aval and bval in compare:%d %d\n", aval, bval)
		return cmp.Compare(bval, aval)
	})
	dist := part_i(steps, waypoints)
	return dist
}
