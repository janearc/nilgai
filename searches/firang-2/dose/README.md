# dose

What a lump of rock does to the surface of the star that swallows it:
the first half of firang 2's step 0, part two.

## the one idea

Rock swallowed into a star's outer convective layer is spread through
the whole layer. Rock holds no hydrogen, so an element's ratio to
hydrogen rises by what the rock brings, and nothing else:

    Δ[X/H] = log10(1 + M_rock w_rock / (M_layer w_layer))

M is a mass and w the element's mass fraction. An element the rock does
not hold does not move. Hydrogen in rock is refused, and so is an element
the layer has none of. Exact for a layer fully mixed, not yet thinned.

## using it

    layer, err := dose.NewEnvelope(dose.Of{Mass: 0.017, Fractions: star})
    rock, err := dose.NewRock(dose.Of{Mass: 8.35e-5, Fractions: rocky})
    change, err := layer.Swallow(rock) // dex, by element

Masses are in suns; fractions are by mass, keyed by element symbol. What
is not here yet, and the Kronos check, are in [kronos.md](kronos.md).
