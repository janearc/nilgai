# dose and Kronos: what is not here yet

The dose package dilutes rock into a star's mixed layer. This page holds
what it does not do yet, and the one check it must pass before it is
used: Kronos.

## the Kronos check

Miquelarena et al. (2024) fit 27.8 Earth masses of rock into Kronos's
layer of 0.017 suns, a refractory excess of about 0.23 dex. A first sum
by hand gives about 0.31.

The likely cause is not yet confirmed. TERRA, which fit the 27.8, sets
the layer's metals by the star's present [Fe/H] (Yana Galarza et al.
2016, appendix A, A.1). For Kronos that is +0.22, already raised by the
rock. A layer 10^0.22 times richer turns the sum into about 0.21.

This package dilutes into the layer as it was before the rock, as it
should. So to reach Kronos's 0.23 it will want less rock than 27.8 Earth
masses, nearer the 15 of Oh et al. (2018).

## the compositions

The compositions in that sum are recalled, not read: iron about 0.32 of
the Earth, 0.18 of a CM chondrite, the Sun's at 7.50. Asplund et al.
(2009) is now read at its page: tables 1 and 4.

The Earth is now Wang et al. (2018), Table 1, by mass, chosen in place
of Allègre et al. (2001). Mishra et al. give the rock no composition
beyond "pure dust" and "predominantly silicate".

The Sun's side needs atomic weights, to turn Asplund's numbers into
fractions by mass. They come from celestial's package elements, not yet
released: isotope masses from AME 2020 weighted by Lodders et al.'s
isotope shares, both read at their page.

## not modelled

How mixing below the layer thins the change with time: Behmard et al.
(2023, arXiv 2210.12121; 2022, arXiv 2210.11679).
