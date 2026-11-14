package nilgai_test

import (
	"math"
	"testing"

	"github.com/janearc/nilgai"
)

type positionCase struct {
	Name    string
	RA, Dec Num
}

type positionFixture struct{ Ok, Refused []positionCase }

func TestNewPosition(test *testing.T) {
	var fixture positionFixture
	load(test, "position", &fixture)
	for _, each := range fixture.Ok {
		got, err := nilgai.NewPosition(float64(each.RA), float64(each.Dec))
		if err != nil || got.RA() != float64(each.RA) ||
			got.Dec() != float64(each.Dec) {
			test.Errorf("%s: %v, %v", each.Name, got, err)
		}
	}
}

// TestGalacticLatitude checks that the Galactic latitude of real 4FGL
// positions is the file's own GLAT, and that the latitude of the poles is
// a right angle.
func TestGalacticLatitude(test *testing.T) {
	var fixture struct {
		Galactic struct {
			Tol   Num
			Cases []struct {
				Name    string
				RA, Dec Num
				Lat     Num
			}
		}
	}
	load(test, "position", &fixture)
	for _, each := range fixture.Galactic.Cases {
		position, err := nilgai.NewPosition(float64(each.RA), float64(each.Dec))
		if err != nil {
			test.Fatal(err)
		}
		got := position.GalacticLatitude()
		if math.Abs(got-float64(each.Lat)) > float64(fixture.Galactic.Tol) {
			test.Errorf("%s: b is %v, want %v", each.Name, got, each.Lat)
		}
	}
}

func TestNewPositionRefuses(test *testing.T) {
	var fixture positionFixture
	load(test, "position", &fixture)
	for _, each := range fixture.Refused {
		got, err := nilgai.NewPosition(float64(each.RA), float64(each.Dec))
		if err == nil || got != (nilgai.Position{}) {
			test.Errorf("%s was accepted: %v", each.Name, got)
		}
	}
}

// The north Galactic pole's position, in degrees, and the scan around it.
const (
	// poleRA is the pole's right ascension.
	poleRA = 192.85948
	// poleDec is the pole's declination.
	poleDec = 27.12825
	// poleScan is how many successive float64 declinations below the pole
	// the scan visits. On the machine this was written on, the sine rounds
	// past one a few hundred steps down, so this is well past that.
	poleScan = 2000
	// poleTol is how far from a right angle the latitude may be, in degrees.
	poleTol = 1e-5
)

// the test: a sine that rounding pushes past one is held at one, so the
// latitude is a right angle and not NaN. Rounding differs by machine (a
// fused multiply-add changes the sum), so no one position is trusted to
// reach the clamp: the test scans declinations just below the pole and
// requires every one to come out as a right angle.
func TestGalacticLatitudeSurvivesRounding(test *testing.T) {
	dec := poleDec
	for step := range poleScan {
		position, err := nilgai.NewPosition(poleRA, dec)
		if err != nil {
			test.Fatal(err)
		}
		if got := position.GalacticLatitude(); math.IsNaN(got) ||
			math.Abs(got-nilgai.RightAngle) > poleTol {
			test.Errorf("step %d, dec %v: b is %v, want %v", step, dec,
				got, nilgai.RightAngle)
		}
		dec = math.Nextafter(dec, math.Inf(-positive))
	}
}
