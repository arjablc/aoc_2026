package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart_I(t *testing.T) {
	waypoints := map[string]int{"r": 1, "o": 2, "y": 3, "g": 4, "b": 5, "v": 6}

	dist := part_i(strings.Split("roygbv", ""), waypoints)
	assert.Equal(t, 11, dist)

	dist = part_i(strings.Split("vbgyor", ""), waypoints)
	assert.Equal(t, 30, dist)

	dist = part_i(strings.Split("vvvvvv", ""), waypoints)
	assert.Equal(t, 35, dist)
}

func TestPart_II(t *testing.T) {
	waypoints := map[string]int{"r": 1, "o": 2, "y": 3, "g": 4, "b": 5, "v": 6}
	tests := []struct {
		input string
		want  int
	}{
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assert.Equal(t, tt.want, part_ii(strings.Split(tt.input, ""), waypoints))
		})
	}
}
