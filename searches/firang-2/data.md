# firang 2: the data

## what the ash should look like

A lava drop is rock: silicates and metal. A star that swallows one takes
in magnesium, silicon, iron, aluminium, calcium, titanium, nickel and
chromium, and the oxygen bound in the silicates, but little carbon or
nitrogen, and no hydrogen or helium.

An icy blanet differs: it adds carbon, nitrogen and oxygen too (firang's
synthesis, section 3a).

So the reading is refractories against carbon and nitrogen, with oxygen
watched apart, and lithium where the star had burned its own. One good
spectrum tells rock from ice in principle.

How large the signal is, nobody has published. Ten to thirty Earth
masses of planet give 0.05 to 0.23 dex; a lava drop is stellar mass.

The signal fades with mixing. How fast is uncertain by orders: from tens
of millions of years to billions, by the star's mass, the mass eaten and
the model (firang's synthesis, 3a). Step 0 measures what each data set
can see, rather than assuming.

## to confirm: spectra fine enough for elements

- APOGEE DR17. Infrared, resolution about 22,500, about 650,000 stars,
  with C, N, O, Mg, Al, Si, Ca, Ti, Fe, Ni and others measured. Infrared
  sees through the dust to the Galactic Centre: the one survey that
  reaches stars near Sgr A*.
- GALAH DR4. Optical, resolution about 28,000, about 900,000 southern
  stars, about 30 elements with lithium among them.
- Gaia DR3 RVS. Resolution about 11,500 round the calcium triplet;
  mean spectra published for about a million stars, abundances from
  them for about 5.6 million.

## to screen: coarse, but nearly everything

- Gaia DR3 XP. About 220 million stars, as coefficients that become
  spectra at very low resolution. Published methods take metallicity
  and alpha from them.
- Rix et al. (2024) already find an extremely metal-rich knot at the
  Galactic Centre in XP, with a tail to about +1.0, and ask for spectra
  to confirm it: a ready list for step 0.
- LAMOST. About 20 million spectra at resolution about 1,800, and a
  set at about 7,500. Northern sky.
- DESI and SDSS. Tens of millions of spectra at 2,000 to 5,000. Stars
  for the screen; galaxies for the disruption search.
- SPHEREx. The whole sky from 0.75 to 5 microns at very low
  resolution, for dust round a star or a body being torn apart.
  celestial-data already fetches its cutouts.

## together

Several instruments see one star; Gaia's source id joins them.

- XP screens everything; APOGEE, GALAH or RVS confirms what stands out.
- APOGEE's infrared refractories with GALAH's optical lithium, for
  stars in both.
- XP or LAMOST's shape with SPHEREx's infrared: metals and dust in one
  fit. Each instrument goes onto one wavelength grid with its own
  resolution and noise, and the fit sees them together: the step the
  Metal kernel fuses, as grissom's composite shows layers together.

## derived

- XP coefficients sampled into spectra.
- Spectra turned into element lists: each survey's own pipeline, and
  data-driven methods trained across surveys.
- 2MASS and WISE photometry for coarse shape where nothing finer is.

## near black holes

- The Galactic Centre and the inner bulge, in APOGEE's fields.
- Stars whose orbits pass near the centre: firang's traceback,
  extended to every star with a usable spectrum.
- Stars thrown out of the centre: firang's candidates.
- The companions of the black holes Gaia found (BH1, BH2, BH3). Not an
  active galaxy, but a black hole beside a spectrum we can read.

Other galaxies' stars cannot be resolved, and lensing magnifies only a
handful of single stars at great distance, without the spectra this
needs. Other galaxies come in through the disruption search alone.
