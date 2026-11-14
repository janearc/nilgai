// Package dose is what a lump of rock does to the surface of the star
// that swallows it, once the rock is mixed through the star's outer
// convective layer and before mixing below thins it.
//
// Rock holds no hydrogen, so an element's ratio to hydrogen rises by
// what the rock brings of it alone: Δ[X/H] = log10(1 + M_rock w_rock /
// (M_layer w_layer)), w each element's mass fraction. See README.md.
package dose

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
)

// What masses and fractions are measured against. All are defined.
const (
	none = 0.0 // no mass, and no part of one
	all  = 1.0 // the whole of a mass, as a fraction
	// roundOff is how far fractions that should make all may pass it
	// by adding: a few steps of a float64 at one.
	roundOff = 1e-12
	most     = math.MaxFloat64 // the most mass a float64 holds
)

// hydrogen is "H": the element a rock does not hold.
const hydrogen = "H"

// Envelope is a star's outer convective layer: its mass, in suns, and
// the mass fraction of each element in it, by symbol.
type Envelope struct {
	mass      float64
	fractions map[string]float64
}

// Rock is a lump of rock: its mass, in suns, and the mass fraction of
// each element in it, by symbol. It holds no hydrogen: hydrogen is
// absent from its fractions, or at none.
type Rock struct {
	mass      float64
	fractions map[string]float64
}

// Of is what a layer or a lump is made of: its mass, in suns, and the
// mass fraction of each element in it, by symbol.
type Of struct {
	Mass      float64
	Fractions map[string]float64
}

// NewEnvelope is a layer of what it is made of. It refuses a mass of
// none or less, or past the most a float64 holds, or not a number, and
// fractions that cannot be (see fractionsOf).
func NewEnvelope(made Of) (*Envelope, error) {
	if !(made.Mass > none && made.Mass <= most) {
		return nil, fmt.Errorf("a layer of %v suns cannot be",
			made.Mass)
	}
	kept, err := fractionsOf(made.Fractions)
	if err != nil {
		return nil, fmt.Errorf("the layer: %w", err)
	}
	return &Envelope{mass: made.Mass, fractions: kept}, nil
}

// NewRock is a lump of what it is made of. A lump of none is rock not
// swallowed. It refuses a mass below none, or past the most a float64
// holds, or not a number, fractions that cannot be (see fractionsOf),
// and any hydrogen above none: rock holds none.
func NewRock(made Of) (*Rock, error) {
	if !(made.Mass >= none && made.Mass <= most) {
		return nil, fmt.Errorf("a lump of %v suns cannot be", made.Mass)
	}
	kept, err := fractionsOf(made.Fractions)
	if err != nil {
		return nil, fmt.Errorf("the rock: %w", err)
	}
	if kept[hydrogen] > none {
		return nil, fmt.Errorf("the rock holds no hydrogen, and "+
			"this one has %v of its mass in it", kept[hydrogen])
	}
	return &Rock{mass: made.Mass, fractions: kept}, nil
}

// fractionsOf is a copy of mass fractions that can be: each from none to
// all, none of them not a number, and all together no more than all. It
// walks the elements in sorted order, so the first bad one by symbol is
// the one named, and the total is summed the same way every run.
func fractionsOf(fractions map[string]float64) (map[string]float64,
	error) {
	kept := make(map[string]float64, len(fractions))
	total := none
	for _, element := range slices.Sorted(maps.Keys(fractions)) {
		fraction := fractions[element]
		if !(fraction >= none && fraction <= all) {
			return nil, fmt.Errorf("%s at %v of the mass", element,
				fraction)
		}
		kept[element] = fraction
		total += fraction
	}
	if total > all+roundOff {
		return nil, fmt.Errorf("fractions that make %v of the mass",
			total)
	}
	return kept, nil
}

// Swallow is how far each element's ratio to hydrogen rises, in dex,
// when the layer takes in the rock and mixes it through. The result
// holds every element of the layer, and only those: one the rock lacks,
// or holds at none, is at none.
//
// A rock of no mass moves nothing, and is never refused. Otherwise rock
// holding an element above none that the layer has none of is refused,
// since the rise has no bound. The error names every such element, in
// sorted order.
func (layer *Envelope) Swallow(rock *Rock) (map[string]float64, error) {
	change := make(map[string]float64, len(layer.fractions))
	for element := range layer.fractions {
		change[element] = none
	}
	if rock.mass == none {
		return change, nil
	}
	if lacking := layer.unbound(rock); lacking != nil {
		return nil, fmt.Errorf("the rock brings %s and the "+
			"layer holds none: the rise has no bound",
			strings.Join(lacking, ", "))
	}
	for element, brought := range rock.fractions {
		if brought == none {
			continue
		}
		added := rock.mass * brought /
			(layer.mass * layer.fractions[element])
		change[element] = math.Log1p(added) / math.Ln10
	}
	return change, nil
}

// unbound is, in sorted order, each element the rock holds above none
// that the layer has none of. It is nil when the layer lacks nothing the
// rock brings.
func (layer *Envelope) unbound(rock *Rock) []string {
	var lacking []string
	for element, brought := range rock.fractions {
		if brought > none && layer.fractions[element] == none {
			lacking = append(lacking, element)
		}
	}
	slices.Sort(lacking)
	return lacking
}
