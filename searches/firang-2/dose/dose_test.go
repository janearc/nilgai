package dose_test

import (
	"math"
	"strings"
	"testing"

	"github.com/janearc/nilgai/searches/firang-2/dose"
)

// These tests are the design of the dose, written before it: what a
// lump of rock does to the surface of the star that swallows it, once
// it is mixed through the outer convective layer and before mixing
// below thins it. Every number here is worked by hand from the
// dilution alone; none comes from a paper.

// What the worked cases are made of. All are defined for these tests.
const (
	layer    = 0.02   // solar masses: an outer layer about the Sun's
	starIron = 1e-3   // the mass fraction of iron in that layer
	starCarb = 4e-3   // the mass fraction of carbon in that layer
	lump     = 1e-4   // solar masses of rock
	allOf    = 1.0    // a mass fraction of everything
	half     = 0.5    // a mass fraction of half
	fifth    = 0.2    // a mass fraction of a fifth
	quarter  = 0.25   // a mass fraction of a quarter
	none     = 0.0    // no rock, or no part of it
	near     = 1e-12  // how near a worked number must come, in dex
	negative = -1e-4  // a mass below none
	tooMuch  = 1.5    // a mass fraction past everything
	sixfold  = 6.0    // the iron after a lump of pure iron, as many times
	threeAnd = 3.5    // the iron after a lump half iron, as many times
	carbonUp = 2.25   // the carbon after a lump of pure carbon, as many times
	carbonQ  = 1.3125 // the carbon after a lump a quarter carbon, as many times
	roundErr = 1e-12  // the most that fractions may pass all by, and no more
	twice    = 2.0    // two of a thing
	inLayer  = 2      // how many elements the worked layer holds
	asks     = 8      // how many times to ask for a list in sorted order
)

// iron is "Fe": the element the worked cases are in.
const iron = "Fe"

// carbon is "C": the layer's other element.
const carbon = "C"

// the elements the layer lacks, in sorted order, as a message lists them.
const (
	aluminium = "Al" // an element the layer lacks
	magnesium = "Mg" // an element the layer lacks
	sodium    = "Na" // an element the layer lacks
	silicon   = "Si" // an element the layer lacks
)

// starLayer is the outer layer of the worked cases: iron and carbon.
func starLayer(t *testing.T) *dose.Envelope {
	t.Helper()
	envelope, err := dose.NewEnvelope(dose.Of{Mass: layer,
		Fractions: map[string]float64{iron: starIron, carbon: starCarb}})
	if err != nil {
		t.Fatal(err)
	}
	return envelope
}

// rockOf is a lump of so much rock, of these mass fractions.
func rockOf(t *testing.T, mass float64,
	fractions map[string]float64) *dose.Rock {
	t.Helper()
	rock, err := dose.NewRock(dose.Of{Mass: mass, Fractions: fractions})
	if err != nil {
		t.Fatal(err)
	}
	return rock
}

// the test: the change is the dilution. A lump of pure iron of 1e-4
// suns into a layer of 0.02 suns holding iron at 1e-3 by mass adds
// 1e-4 suns of iron to 2e-5: six times the iron for the same hydrogen,
// so log10(6) dex.
func TestTheChangeIsTheDilution(t *testing.T) {
	change, err := starLayer(t).Swallow(rockOf(t, lump,
		map[string]float64{iron: allOf}))
	if err != nil {
		t.Fatal(err)
	}
	if want := math.Log10(sixfold); math.Abs(change[iron]-want) > near {
		t.Errorf("[Fe/H] up %v dex, not log10(6), %v", change[iron], want)
	}
}

// the test: half the lump iron is half the iron added: 5e-5 suns to
// 2e-5, three and a half times the iron, log10(3.5) dex.
func TestHalfIronAddsHalfTheIron(t *testing.T) {
	change, err := starLayer(t).Swallow(rockOf(t, lump,
		map[string]float64{iron: half}))
	if err != nil {
		t.Fatal(err)
	}
	if want := math.Log10(threeAnd); math.Abs(change[iron]-want) > near {
		t.Errorf("[Fe/H] up %v dex, not log10(3.5), %v", change[iron],
			want)
	}
}

// the anti-test: what the rock does not hold does not move. Rock has no
// hydrogen, so an element it lacks keeps its ratio to hydrogen: carbon
// is said, and is none.
func TestWhatTheRockLacksDoesNotMove(t *testing.T) {
	change, err := starLayer(t).Swallow(rockOf(t, lump,
		map[string]float64{iron: allOf}))
	if err != nil {
		t.Fatal(err)
	}
	moved, said := change[carbon]
	if !said || moved != none {
		t.Errorf("[C/H] moved %v (said: %v), not none", moved, said)
	}
}

// the anti-test: no rock moves nothing.
func TestNoRockMovesNothing(t *testing.T) {
	change, err := starLayer(t).Swallow(rockOf(t, none,
		map[string]float64{iron: allOf}))
	if err != nil {
		t.Fatal(err)
	}
	for element, moved := range change {
		if moved != none {
			t.Errorf("[%s/H] moved %v dex with no rock", element, moved)
		}
	}
}

// the test: more rock moves more, and less than in proportion: twice the
// lump is not twice the dex.
func TestMoreRockMovesMoreButNotInProportion(t *testing.T) {
	once, err := starLayer(t).Swallow(rockOf(t, lump,
		map[string]float64{iron: allOf}))
	if err != nil {
		t.Fatal(err)
	}
	doubled, err := starLayer(t).Swallow(rockOf(t, lump+lump,
		map[string]float64{iron: allOf}))
	if err != nil {
		t.Fatal(err)
	}
	if !(doubled[iron] > once[iron] &&
		doubled[iron] < once[iron]+once[iron]) {
		t.Errorf("once %v dex, twice %v dex", once[iron], doubled[iron])
	}
}

// swallowed is what the worked layer does to the rock, which must be
// accepted whole.
func swallowed(t *testing.T, rock *dose.Rock) map[string]float64 {
	t.Helper()
	change, err := starLayer(t).Swallow(rock)
	if err != nil {
		t.Fatal(err)
	}
	return change
}

// worked reports whether the change is the worked one, to within near dex.
func worked(change, want float64) bool {
	return math.Abs(change-want) <= near
}

// the test: carbon in the rock is diluted by the layer's carbon, not its
// iron. A lump of pure carbon, 1e-4 suns, into 0.02 suns of layer at
// 4e-3 carbon, 8e-5 suns, is 2.25 times the carbon: log10(2.25) dex. The
// iron does not move.
func TestCarbonInTheRockIsDilutedByCarbon(t *testing.T) {
	change := swallowed(t, rockOf(t, lump, map[string]float64{carbon: allOf}))
	if want := math.Log10(carbonUp); !worked(change[carbon], want) {
		t.Errorf("[C/H] up %v dex, not log10(2.25), %v", change[carbon], want)
	}
	if change[iron] != none {
		t.Errorf("[Fe/H] moved %v dex with no iron in the rock", change[iron])
	}
}

// the test: a rock of several elements moves each by its own dilution:
// half iron is log10(3.5) dex, as above, and a quarter carbon is 2.5e-5
// suns to 8e-5, 1.3125 times the carbon.
func TestSeveralElementsEachMoveByTheirOwn(t *testing.T) {
	change := swallowed(t, rockOf(t, lump,
		map[string]float64{iron: half, carbon: quarter}))
	if want := math.Log10(threeAnd); !worked(change[iron], want) {
		t.Errorf("[Fe/H] up %v dex, not log10(3.5), %v", change[iron], want)
	}
	if want := math.Log10(carbonQ); !worked(change[carbon], want) {
		t.Errorf("[C/H] up %v dex, not log10(1.3125), %v", change[carbon],
			want)
	}
}

// the anti-test: a rock element at exactly none is accepted and skipped,
// and is absent from the result when the layer lacks it. Where the layer
// has it, it is at none.
func TestARockElementAtNoneIsSkipped(t *testing.T) {
	change := swallowed(t, rockOf(t, lump, map[string]float64{iron: allOf,
		carbon: none, magnesium: none}))
	if want := math.Log10(sixfold); !worked(change[iron], want) {
		t.Errorf("[Fe/H] up %v dex, not log10(6), %v", change[iron], want)
	}
	if moved, said := change[carbon]; !said || moved != none {
		t.Errorf("[C/H] moved %v (said: %v), not none", moved, said)
	}
	if moved, said := change[magnesium]; said {
		t.Errorf("[Mg/H] said, as %v, of an element the layer lacks", moved)
	}
}

// the anti-test: a rock of no mass moves nothing and is never refused,
// whatever elements it names, the layer's or not. The result is the
// layer's elements, each at none.
func TestARockOfNoMassIsNeverRefused(t *testing.T) {
	change := swallowed(t, rockOf(t, none,
		map[string]float64{magnesium: allOf}))
	moved, said := change[iron]
	moved2, said2 := change[carbon]
	if len(change) != inLayer || !said || !said2 || moved != none ||
		moved2 != none {
		t.Errorf("%v: not the layer's elements, each at none", change)
	}
}

// the anti-test: rock holding an element the layer has none of would
// move it without bound; that is refused, not answered with infinity,
// and the refusal says which element and why.
func TestAnElementTheLayerLacksIsRefused(t *testing.T) {
	_, err := starLayer(t).Swallow(rockOf(t, lump,
		map[string]float64{magnesium: allOf}))
	if err == nil || !strings.Contains(err.Error(), magnesium) ||
		!strings.Contains(err.Error(), "no bound") {
		t.Errorf("%v", err)
	}
}

// the anti-test: the refusal names every element the layer lacks, in
// sorted order, the same on every ask. Map order is random, so one ask
// of many would show an unsorted list. An element the layer has is not
// named.
func TestEveryElementTheLayerLacksIsNamedInOrder(t *testing.T) {
	rock := rockOf(t, lump, map[string]float64{silicon: fifth,
		iron: fifth, aluminium: fifth, sodium: fifth, magnesium: fifth})
	const named = "brings Al, Mg, Na, Si and"
	for range asks {
		_, err := starLayer(t).Swallow(rock)
		if err == nil || !strings.Contains(err.Error(), named) {
			t.Fatalf("%v, not a refusal that says %q", err, named)
		}
	}
}

// the anti-test: a layer element at none is one the layer has none of:
// a rock bringing it is refused and the refusal names it, and a rock
// that does not bring it leaves it at none, said.
func TestALayerElementAtNoneIsOneItLacks(t *testing.T) {
	envelope, err := dose.NewEnvelope(dose.Of{Mass: layer,
		Fractions: map[string]float64{iron: starIron, carbon: none}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = envelope.Swallow(rockOf(t, lump,
		map[string]float64{carbon: half}))
	if err == nil || !strings.Contains(err.Error(), "brings "+carbon+" and") {
		t.Errorf("%v, not a refusal naming %s", err, carbon)
	}
	change, err := envelope.Swallow(rockOf(t, lump,
		map[string]float64{iron: allOf}))
	if moved, said := change[carbon]; err != nil || !said || moved != none {
		t.Errorf("[C/H] moved %v (said: %v), %v, not none", moved, said, err)
	}
}

// the test: a mass fraction of exactly none is a fraction that can be:
// the layer and the rock both take it. Rock holds no hydrogen, and
// hydrogen at none is that.
func TestAFractionOfNoneIsAccepted(t *testing.T) {
	noCarbon := map[string]float64{iron: starIron, carbon: none}
	if _, err := dose.NewEnvelope(dose.Of{Mass: layer,
		Fractions: noCarbon}); err != nil {
		t.Errorf("a layer with none of carbon: %v", err)
	}
	if _, err := dose.NewRock(dose.Of{Mass: lump,
		Fractions: map[string]float64{iron: allOf, carbon: none}}); err != nil {
		t.Errorf("a rock with none of carbon: %v", err)
	}
	noHydrogen := map[string]float64{iron: allOf, hydrogen: none}
	if _, err := dose.NewRock(dose.Of{Mass: lump,
		Fractions: noHydrogen}); err != nil {
		t.Errorf("a rock with none of hydrogen: %v", err)
	}
}

// the test: the most mass a float64 holds is a mass that can be, for a
// layer and for a lump.
func TestTheMostMassAFloatHoldsIsAccepted(t *testing.T) {
	ironAll := map[string]float64{iron: allOf}
	if _, err := dose.NewEnvelope(dose.Of{Mass: math.MaxFloat64,
		Fractions: ironAll}); err != nil {
		t.Errorf("a layer of the most: %v", err)
	}
	if _, err := dose.NewRock(dose.Of{Mass: math.MaxFloat64,
		Fractions: ironAll}); err != nil {
		t.Errorf("a lump of the most: %v", err)
	}
}

// the test: fractions that make all and the round-off allowed, no more,
// are accepted: 1 and 1e-12 total exactly that in a float64, whichever is
// added first. A little more is refused.
func TestFractionsAtTheRoundOffAreAccepted(t *testing.T) {
	if _, err := dose.NewRock(dose.Of{Mass: lump, Fractions: map[string]float64{
		iron: allOf, carbon: roundErr}}); err != nil {
		t.Errorf("fractions at the round-off: %v", err)
	}
	_, err := dose.NewRock(dose.Of{Mass: lump, Fractions: map[string]float64{
		iron: allOf, carbon: roundErr + roundErr}})
	if err == nil || !strings.Contains(err.Error(), "fractions that make") {
		t.Errorf("%v, not a refusal of fractions that make too much", err)
	}
}

// the anti-test: with two bad fractions the refusal names the first by
// symbol, and never the other, the same on every ask. Map order is
// random, so one ask of many would name the other.
func TestTheFirstBadFractionBySymbolIsNamed(t *testing.T) {
	bad := map[string]float64{iron: tooMuch, carbon: negative}
	for range asks {
		_, err := dose.NewRock(dose.Of{Mass: lump, Fractions: bad})
		if err == nil || !strings.Contains(err.Error(), "C at -0.0001") ||
			strings.Contains(err.Error(), iron) {
			t.Fatalf("%v, not a refusal naming only %s", err, carbon)
		}
	}
}

// refusal is a layer or a lump that cannot be, and what its refusal says.
type refusal struct {
	made    func() error // makes the layer or lump
	because string       // part of the message that only this refusal has
}

// layerOf is the error of making a layer of this mass and fractions.
func layerOf(mass float64, fractions map[string]float64) func() error {
	return func() error {
		_, err := dose.NewEnvelope(dose.Of{Mass: mass, Fractions: fractions})
		return err
	}
}

// lumpOf is the error of making a lump of this mass and fractions.
func lumpOf(mass float64, fractions map[string]float64) func() error {
	return func() error {
		_, err := dose.NewRock(dose.Of{Mass: mass, Fractions: fractions})
		return err
	}
}

// ironHalf is a lump or a layer half iron.
var ironHalf = map[string]float64{iron: half}

// refusals are the layers and lumps that cannot be, by what is wrong
// with each.
var refusals = map[string]refusal{
	"a layer of no mass": {layerOf(none, ironHalf),
		"a layer of 0 suns"},
	"a layer of NaN": {layerOf(math.NaN(), ironHalf),
		"a layer of NaN suns"},
	"a layer of plus infinity": {layerOf(math.Inf(1), ironHalf),
		"a layer of +Inf suns"},
	"a layer of minus infinity": {layerOf(math.Inf(-1), ironHalf),
		"a layer of -Inf suns"},
	"a negative lump": {lumpOf(negative, ironHalf),
		"a lump of -0.0001 suns"},
	"a lump of NaN": {lumpOf(math.NaN(), ironHalf),
		"a lump of NaN suns"},
	"a lump of plus infinity": {lumpOf(math.Inf(1), ironHalf),
		"a lump of +Inf suns"},
	"a lump of minus infinity": {lumpOf(math.Inf(-1), ironHalf),
		"a lump of -Inf suns"},
	"a fraction past all": {lumpOf(lump, map[string]float64{iron: tooMuch}),
		"the rock: Fe at 1.5 of the mass"},
	"a negative fraction": {layerOf(layer,
		map[string]float64{iron: negative}),
		"the layer: Fe at -0.0001 of the mass"},
	"a fraction of NaN": {layerOf(layer,
		map[string]float64{iron: math.NaN()}),
		"the layer: Fe at NaN of the mass"},
	"fractions over all together": {lumpOf(lump,
		map[string]float64{iron: allOf, carbon: half}),
		"the rock: fractions that make 1.5 of the mass"},
	"hydrogen in a rock": {lumpOf(lump, map[string]float64{hydrogen: half}),
		"the rock holds no hydrogen"},
}

// the anti-test: a layer or a lump that cannot be is refused when it is
// made, and for its own reason: a mass below none, or not a number, or
// past what a float64 holds, a layer of no mass, a mass fraction outside
// none to all, fractions over all together, and hydrogen in a rock.
func TestWhatCannotBeIsRefused(t *testing.T) {
	for name, refused := range refusals {
		if err := refused.made(); err == nil {
			t.Errorf("%s was made", name)
		} else if !strings.Contains(err.Error(), refused.because) {
			t.Errorf("%s: %q, which does not say %q", name, err,
				refused.because)
		}
	}
}
