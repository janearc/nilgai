package main

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/janearc/celestial/orbit"
)

// the property: a star turned keeps its place and moves the other way at
// the same speed, and turned twice is the star it was.
func TestTurnedKeepsThePlaceAndTurnsTheMotion(test *testing.T) {
	rapid.Check(test, func(t *rapid.T) {
		var numbers [6]float64
		for at := range numbers {
			numbers[at] = rapid.Float64Range(-1e21, 1e21).Draw(t, "n")
		}
		star := orbit.StateOf(numbers[0], numbers[1], numbers[2],
			numbers[3], numbers[4], numbers[5])
		once := turned([]orbit.State{star})[0].Numbers()
		x, y, z := once.At()
		vx, vy, vz := once.Moving()
		if x != numbers[0] || y != numbers[1] || z != numbers[2] ||
			vx != -numbers[3] || vy != -numbers[4] || vz != -numbers[5] {
			t.Fatalf("%v turned is %v", numbers, once)
		}
		twice := turned(turned([]orbit.State{star}))[0]
		if twice != star {
			t.Fatalf("%v turned twice is %v", star, twice)
		}
	})
}

// the anti-test: no stars turned are no stars.
func TestNoStarsTurnedAreNone(test *testing.T) {
	if got := turned(nil); len(got) != 0 {
		test.Errorf("%v", got)
	}
}
