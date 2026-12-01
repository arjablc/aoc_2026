package main

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Entry struct {
	Key   int
	Value int
}

func main() {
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

	//parse the input to get each number line by line
	ids := strings.Split(input, "\n")
	// init a hashmap
	foundHash := make(map[int]int)

	for _, id := range ids {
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
		return cmp.Compare(b.Value, a.Value)
	})
	highest := entries[:3]

	prod := 1
	for _, entry := range highest {
		prod *= entry.Key

	}
	print(prod)

}
