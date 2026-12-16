package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Errorf("Opening file:", err)
		os.Exit(1)
	}
	scanner := bufio.NewScanner(file)
	lines := parseFile(*scanner)

	for i := 0; i < len(lines); i++ {
		for j := 0; j < len(lines[i]); j++ {
			if j != '#' {
				continue
			}
			//diagonalCtr := 0

		}

	}

}

func parseFile(scanner bufio.Scanner) []string {
	var lines []string
	for scanner.Scan() {
		trimmed := strings.TrimLeft(scanner.Text(), " \n")
		lines = append(lines, trimmed)
	}
	return lines
}
