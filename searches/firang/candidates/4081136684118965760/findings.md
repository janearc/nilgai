# Noah's star, Gaia DR3 4081136684118965760: what is known, 2026-11-06

Gaia DR3 4081136684118965760 is colloquially referred to herein as
Noah's star.

Each line says how it is known: measured by a survey, modelled here, or
read in a paper. Nothing here is from memory but where it says so.

## measured

- APOGEE DR17, 2M19100020-2214052 (lco25m, three visits, S/N 179):
  radial velocity -364.8 km/s, its visits scattering 0.1; 4823 K, log
  g 1.98; [Fe/H] -0.81. No flag set on any value below.
- its abundances against iron: Mg +0.057, Al -0.213, Mn -0.255, C
  -0.244, N +0.113, O +0.309, Si +0.094, Ca +0.157, Ni -0.019. So
  [Mg/Mn] is +0.31 and [C/N] -0.36.
- Gaia DR3: radial velocity -366.9 +- 1.6 km/s, from ten transits;
  parallax 0.197 mas, 10.1 times its error; G 13.01. Two instruments
  agree it is fast.
- distances, kpc: astroNN's spectrum weighed with Gaia's parallax 3.92
  +- 0.27; Bailer-Jones 2021 4.46 geometric, 4.31 photogeometric; the
  parallax's inverse 5.06; StarHorse 6.29 (5.56 to 6.69); Gaia's own
  GSP-Phot 8.43, the outlier.
- Harvard's plates (DASCH DR7): 406 measures from 1893 to 1984; the 88
  unflagged are steady at 14.34 +- 0.14, no outburst, no eclipse. Their
  proper motion, 5.4 +- 1.1 and -3.4 +- 1.0 mas/yr, agrees with Gaia's.
- TESS saw it in one sector, 92, May and June 2025: QLP's light curve,
  200 s cadence, Tmag 12.32, the TESS Input Catalog's radius 17.1 suns,
  fetched through celestial-data's tess adapter into data/tess. K2's
  campaign 7 holds only an image of it; Kepler never looked.
- its only spectrum anywhere is APOGEE's, in the infrared. No archive
  holds an optical one, so lithium at 6708 A needs new time.
- that spectrum, looked at whole: ASPCAP's model fits it at chi-squared
  3.0 a pixel at S/N 179, no line doubled or broadened. Its largest
  departures are a pixel wide and change between visits; a few steady
  ones, 5 to 9 percent at 15224 and 16825 A, are line-list sized.
- APOGEE's three visits span MJD 58328 to 58621, some 290 days, and
  agree to 0.06 km/s (SkyServer's vscatter, read 2026-11-06).
- Pan-STARRS, 77 detections 2009 to 2014: g 13.781, scatter 0.008; y
  12.362, scatter 0.003. 34 are saturated; r, i and z are not usable.
- the Digitized Sky Survey: POSS-I blue and red 1954-07-30, SERC
  infrared 1997-09-09, AAO red 1998-05-27. The 31 arcsecond neighbour
  to the north-west is brighter on the 1954 blue plate.
- TESS sector 92's spectrum falls smoothly from low to high frequency,
  with no hump near the 12 µHz the scaling gives (constants recalled);
  its background there, some 290 ppm, is above a giant's modes.
- K2, campaign 7, two full-frame images (draws/k2look): channel 42,
  pixel 1015,29. In a 2-pixel aperture, 82,568 e/s on 2015-10-17 and
  80,525 on 2015-11-27; against a star 37 arcseconds away, 0.2921 and
  0.2929 of it: steady to 0.3 percent over 41 days.

## modelled

- firang's run (MWPotential2014 with Sgr A*, 10,000 draws from Gaia's
  errors): a share of 0.319 within 100 pc of Sgr A*. With the parallax
  corrected by -0.03 mas, the case nearest Bailer-Jones' distance: 0.17,
  its median nearest pass 254 pc, 9.4 Myr ago.
- the escape speed at its place in that model is 569 km/s; it moves at
  405. It is bound, and its orbit turns about 27 kpc out.
- astroNN's own orbit, in its own model, agrees: eccentricity 0.965,
  pericentre 0.49 kpc, apocentre 26.8, 4.6 kpc at most from the plane,
  angular momentum 249 kpc km/s, nearly none.

## its age and mass

- astroNN DR17: 6.8 +- 2.7 Gyr, its bias-corrected age.
- StarHorse v2: mass 0.774 suns (16th to 84th percentile 0.755 to
  2.128); no age, as for every giant (NOAGE).
- the TESS Input Catalog's radius with APOGEE's log g gives about 0.9 to
  1.25 suns; constants recalled. That mass grows as the distance
  squared, and the distances above span a factor of 2.6 in it.

## read

- Das, Hawkins and Jofre (2020, MNRAS 493, 5195), pages 3 to 8: stars
  accreted onto the Milky Way stand apart in [Mg/Mn] against [Al/Fe],
  their blob centred near -0.3, +0.5. This star, at -0.21, +0.31, lies
  inside its lower edge.
- their blob is 8 to 13 Gyr old. They cut stars richer than [Fe/H] -0.8
  as disc contaminants, and say [C/N] stops tracking age below about
  -0.8. This star is at -0.81.

## what it most likely is

An old star from Gaia-Enceladus, one of the last it made before it fell
into the Milky Way, on the plunging orbit its debris keeps: it fell
through the centre about nine million years ago and is climbing out.
That reading recalls the merger as some ten billion years ago.

If its age held below about 7 Gyr it would be hard to place: it seems
too old and metal-poor to have been thrown from the nucleus, and too
young for that merger. Neither can be said conclusively. The distance
is the age's uncertainty.

TESS's one sector does not show its oscillations. Gaia DR4's parallax,
due 2 December 2026, would decide it, or a spectrum's lithium.
