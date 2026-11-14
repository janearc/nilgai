package dose_test

import (
	"math"
	"strings"
	"testing"

	"github.com/janearc/nilgai/searches/firang-2/dose"
	"pgregory.net/rapid"
)

// What the properties draw from. All are defined for these tests.
const (
	ten       = 10.0 // the base of the exponents drawn
	lowMass   = -6.0 // the least mass drawn, as an exponent: 1e-6 suns
	highMass  = 0.0  // the most mass drawn, as an exponent: 1 sun
	lowShare  = -9.0 // the least fraction drawn, as an exponent: 1e-9
	highShare = 0.0  // the most fraction drawn, as an exponent: all
	lowMore   = 1.5  // the least that more rock is, as many times
	highMore  = 10.0 // the most that more rock is, as many times
	within    = 1e-9 // how near, relative to the value, a property must come
	hydrogen  = "H"  // hydrogen, which the layer holds and the rock does not
	fewest    = 1    // the fewest elements a layer may hold in the anti-test
)

// elements are the symbols the properties draw from, in sorted order.
var elements = []string{"Al", "C", "Ca", "Fe", "Mg", "Ni", "O", "Si"}

// scene is a layer and a rock drawn from the physical ranges.
type scene struct {
	layer, rock dose.Of
}

// powerDrawn is ten to a power drawn between the two exponents.
func powerDrawn(property *rapid.T, low, high float64, name string) float64 {
	return math.Pow(ten, rapid.Float64Range(low, high).Draw(property, name))
}

// fractionsDrawn is a fraction drawn for each element, scaled down
// together if they total more than all.
func fractionsDrawn(property *rapid.T, label string,
	symbols []string) map[string]float64 {
	fractions := make(map[string]float64, len(symbols))
	total := none
	for _, symbol := range symbols {
		fractions[symbol] = powerDrawn(property, lowShare, highShare,
			label+symbol)
		total += fractions[symbol]
	}
	if total > allOf {
		for symbol := range fractions {
			fractions[symbol] /= total
		}
	}
	return fractions
}

// sceneDrawn is a scene whose layer holds hydrogen and the elements
// before the cut, and whose rock brings every element from the cut on,
// and any of those before it that it draws.
func sceneDrawn(property *rapid.T, cut int) scene {
	held := append([]string{hydrogen}, elements[:cut]...)
	brought := append([]string{}, elements[cut:]...)
	for _, symbol := range elements[:cut] {
		if rapid.Bool().Draw(property, "brings "+symbol) {
			brought = append(brought, symbol)
		}
	}
	return scene{
		layer: dose.Of{Mass: powerDrawn(property, lowMass, highMass, "layer"),
			Fractions: fractionsDrawn(property, "layer ", held)},
		rock: dose.Of{Mass: powerDrawn(property, lowMass, highMass, "rock"),
			Fractions: fractionsDrawn(property, "rock ", brought)},
	}
}

// swallowAt is the scene's change with the rock of this mass. It fails
// the property if the layer or the rock cannot be made or refuses.
func (drawn scene) swallowAt(property *rapid.T,
	mass float64) map[string]float64 {
	property.Helper()
	envelope, err := dose.NewEnvelope(drawn.layer)
	if err != nil {
		property.Fatal(err)
	}
	rock, err := dose.NewRock(dose.Of{Mass: mass,
		Fractions: drawn.rock.Fractions})
	if err != nil {
		property.Fatal(err)
	}
	change, err := envelope.Swallow(rock)
	if err != nil {
		property.Fatal(err)
	}
	return change
}

// added is what the rise adds to the ratio of the element to hydrogen,
// as a fraction of what it was: 10^rise - 1, by Expm1 so that a rise
// far below one part in a billion keeps its digits.
func added(rise float64) float64 {
	return math.Expm1(rise * math.Ln10)
}

// nearly reports whether the two are within the tolerance, relative to
// the second.
func nearly(got, want float64) bool {
	return math.Abs(got-want) <= within*math.Abs(want)
}

// theRiseIsTheDilution checks that for each element the rock brings,
// 10^rise - 1 is M_rock w_rock / (M_layer w_layer).
func theRiseIsTheDilution(property *rapid.T) {
	drawn := sceneDrawn(property, len(elements))
	change := drawn.swallowAt(property, drawn.rock.Mass)
	for symbol, brought := range drawn.rock.Fractions {
		want := drawn.rock.Mass * brought /
			(drawn.layer.Mass * drawn.layer.Fractions[symbol])
		if got := added(change[symbol]); !nearly(got, want) {
			property.Fatalf("%s: 10^rise - 1 is %v, not %v", symbol, got,
				want)
		}
	}
}

// theRiseIsNeverBelowNone checks that no rise is below none, that what
// the rock lacks is at exactly none, and that the result holds the
// layer's elements and only those.
func theRiseIsNeverBelowNone(property *rapid.T) {
	drawn := sceneDrawn(property, len(elements))
	change := drawn.swallowAt(property, drawn.rock.Mass)
	if len(change) != len(drawn.layer.Fractions) {
		property.Fatalf("%v: not the layer's elements", change)
	}
	for symbol, rise := range change {
		_, brought := drawn.rock.Fractions[symbol]
		if rise < none || (!brought && rise != none) {
			property.Fatalf("%s rose %v dex, brought: %v", symbol, rise,
				brought)
		}
	}
}

// moreRockMovesMore checks that for each element the rock brings, a
// rock of more mass rises it further.
func moreRockMovesMore(property *rapid.T) {
	drawn := sceneDrawn(property, len(elements))
	more := drawn.rock.Mass * rapid.Float64Range(lowMore,
		highMore).Draw(property, "times")
	less := drawn.swallowAt(property, drawn.rock.Mass)
	greater := drawn.swallowAt(property, more)
	for symbol := range drawn.rock.Fractions {
		if !(greater[symbol] > less[symbol]) {
			property.Fatalf("%s: %v dex for %v suns, %v for %v", symbol,
				less[symbol], drawn.rock.Mass, greater[symbol], more)
		}
	}
}

// theAddedRatioIsLinearInRockMass checks that twice the rock adds twice
// the ratio: 10^rise(2m) - 1 is twice 10^rise(m) - 1.
func theAddedRatioIsLinearInRockMass(property *rapid.T) {
	drawn := sceneDrawn(property, len(elements))
	once := drawn.swallowAt(property, drawn.rock.Mass)
	double := drawn.swallowAt(property, twice*drawn.rock.Mass)
	for symbol := range drawn.rock.Fractions {
		got, want := added(double[symbol]), twice*added(once[symbol])
		if !nearly(got, want) {
			property.Fatalf("%s: twice the rock adds %v, not %v", symbol,
				got, want)
		}
	}
}

// aRockBringingWhatTheLayerLacksIsRefused checks that a rock bringing an
// element the layer lacks is refused, and the error names every such
// element, in sorted order.
func aRockBringingWhatTheLayerLacksIsRefused(property *rapid.T) {
	cut := rapid.IntRange(fewest, len(elements)-fewest).Draw(property, "cut")
	drawn := sceneDrawn(property, cut)
	envelope, err := dose.NewEnvelope(drawn.layer)
	if err != nil {
		property.Fatal(err)
	}
	rock, err := dose.NewRock(drawn.rock)
	if err != nil {
		property.Fatal(err)
	}
	_, err = envelope.Swallow(rock)
	named := strings.Join(elements[cut:], ", ")
	if err == nil || !strings.Contains(err.Error(), "brings "+named+" and") {
		property.Fatalf("%v, not a refusal naming %s", err, named)
	}
}

// the test: the rise is the dilution, for any layer and rock in range.
func TestPropertyTheRiseIsTheDilution(t *testing.T) {
	rapid.Check(t, theRiseIsTheDilution)
}

// the test: the rise is never below none, and is none for what the rock
// lacks.
func TestPropertyTheRiseIsNeverBelowNone(t *testing.T) {
	rapid.Check(t, theRiseIsNeverBelowNone)
}

// the test: more rock moves more.
func TestPropertyMoreRockMovesMore(t *testing.T) {
	rapid.Check(t, moreRockMovesMore)
}

// the test: the added ratio is linear in rock mass. A law in the square
// root of the mass passes the worked check that twice the rock is more,
// and less than twice, the dex; it does not pass this.
func TestPropertyTheAddedRatioIsLinear(t *testing.T) {
	rapid.Check(t, theAddedRatioIsLinearInRockMass)
}

// the anti-test: a rock bringing an element the layer lacks is refused,
// for any layer and rock in range.
func TestPropertyWhatTheLayerLacksIsRefused(t *testing.T) {
	rapid.Check(t, aRockBringingWhatTheLayerLacksIsRefused)
}
