package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Entry struct {
	Key   int
	Value int
}

func memInput() []string {
	input := `
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`
	ids := strings.Split(input, "\n")
	return ids
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		os.Exit(1)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)

	unoptimized(*scanner)

}

func unoptimized(scanner bufio.Scanner) {

	foundHash := make(map[int]int)
	for scanner.Scan() {
		id := scanner.Text()

		id = strings.TrimRight(id, "\r\n")

		numID, err := strconv.Atoi(id)
		if err != nil {
			fmt.Errorf("Error num conversion", err)
			// os.Exit(1)
		}
		if val, exist := foundHash[numID]; exist {
			foundHash[numID] = val + 1
		} else {
			foundHash[numID] = 1
		}

	}
	entries := make([]Entry, 0, len(foundHash))
	for k, v := range foundHash {
		entries = append(entries, Entry{Key: k, Value: v})
	}

	slices.SortFunc(entries, func(a, b Entry) int {
		// Change the ordering based on highest 3 or lowest 3
		return cmp.Compare(b.Value, a.Value)
	})
	highest := entries[len(entries)-3:]

	prod := 1
	for _, entry := range highest {
		prod *= entry.Key

	}
	print(prod)

}
