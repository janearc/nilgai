package main

import (
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/celestial/orbit"
	"go.uber.org/mock/gomock"
)

// keeper answers the solver as farFromCentre does, and keeps every
// star it was handed, in the order they came.
type keeper struct {
	farFromCentre
	given []orbit.State
}

// back keeps a batch and answers it.
func (answers *keeper) back(stars []orbit.State, span measure.Duration,
	steps int) ([]orbit.Pass, []orbit.State, error) {
	answers.given = append(answers.given, stars...)
	return answers.farFromCentre.back(stars, span, steps)
}

// handed is every star a verb hands the solver when firang is run with
// the arguments, or the test stops.
func handed(test *testing.T, args ...string) []orbit.State {
	test.Helper()
	answers := &keeper{}
	controller := gomock.NewController(test)
	open, made := NewMockopener(controller), NewMocksolver(controller)
	open.EXPECT().Open(gomock.Any(), gomock.Any()).Return(made, nil)
	made.EXPECT().Close()
	made.EXPECT().Back(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(answers.back).AnyTimes()
	code, _, errs := firangRan(open, published{}, args...)
	if code != exitRan {
		test.Fatalf("exit %d: %s", code, errs)
	}
	return answers.given
}

// placed is where a star is and how it moves, as six numbers.
func placed(star orbit.State) (at, moving [3]float64) {
	numbers := star.Numbers()
	x, y, z := numbers.At()
	vx, vy, vz := numbers.Moving()
	return [3]float64{x, y, z}, [3]float64{vx, vy, vz}
}

// turnedAround fails unless forward is back star for star, each at its
// own place with its motion turned. A run that handed over no star, or
// a star at rest, shows nothing and fails too.
func turnedAround(test *testing.T, back, forward []orbit.State) {
	test.Helper()
	if len(back) == nothing || len(back) != len(forward) {
		test.Fatalf("%d stars back and %d forward", len(back), len(forward))
	}
	for which := range back {
		at, moving := placed(back[which])
		there, turning := placed(forward[which])
		want := [3]float64{-moving[0], -moving[1], -moving[2]}
		if moving == ([3]float64{}) {
			test.Errorf("star %d is at rest, and shows nothing", which)
		}
		if at != there || turning != want {
			test.Errorf("star %d: at %v moving %v back, at %v moving %v "+
				"forward", which, at, moving, there, turning)
		}
	}
}

// screenArgs is a screen of the centre star and the far star, written
// to a file of the test's own.
func screenArgs(test *testing.T) []string {
	test.Helper()
	product := productAt(test, centreRow(centreID), farRow(farID))
	return []string{"screen", "--numbers", numbersPath, "--gaia", product,
		"--into", intoA(test, "screen.tsv")}
}

// drawsArgs is the draws of the centre star and the far star, written
// to a file of the test's own.
func drawsArgs(test *testing.T) []string {
	test.Helper()
	product := productAt(test, centreRow(centreID), farRow(farID))
	stars := screenedAt(test, screened{row: firstRow, id: centreID},
		screened{row: secondRow, id: farID})
	return []string{"draws", "--numbers", numbersPath, "--gaia", product,
		"--screened", stars, "--into", intoA(test, "draws.tsv")}
}

// the test: screen --reversed hands the solver every star it would
// have handed it, at the same place, with its motion turned around.
func TestScreenReversedTurnsEveryStarItRuns(test *testing.T) {
	args := screenArgs(test)
	back := handed(test, args...)
	forward := handed(test, append(args, "--reversed")...)
	turnedAround(test, back, forward)
}

// the test: draws --reversed hands the solver every draw it would have
// handed it, at the same place, with its motion turned around. The
// draws come from the numbers' seed, so the two runs draw alike.
func TestDrawsReversedTurnsEveryDrawItRuns(test *testing.T) {
	args := drawsArgs(test)
	back := handed(test, args...)
	forward := handed(test, append(args, "--reversed")...)
	turnedAround(test, back, forward)
}

// the anti-test: without the switch a verb run twice hands the solver
// the same stars moving the same way, so what the tests above see
// turned is the switch's doing and not the run's.
func TestWithoutReversedNoStarIsTurned(test *testing.T) {
	for _, args := range [][]string{screenArgs(test), drawsArgs(test)} {
		once, again := handed(test, args...), handed(test, args...)
		if len(once) == nothing || len(once) != len(again) {
			test.Fatalf("%s: %d stars, then %d", args[0], len(once),
				len(again))
		}
		for which := range once {
			at, moving := placed(once[which])
			there, still := placed(again[which])
			if at != there || moving != still {
				test.Errorf("%s: star %d moved %v, then %v", args[0], which,
					moving, still)
			}
		}
	}
}
