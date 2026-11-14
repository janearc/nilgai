# firang: what Gaia says of its own velocities

2026-11-07. Unreviewed.

Nineteen stars: the sixteen of [sixteen.md](sixteen.md); the two set
aside, 4094201527955913856 and 4066702325525092736; and
4385671099714045824, whose velocity LAMOST contradicts.

Each was asked for its radial velocity and the spectrograph's own
columns on it, in a circle of 0.001 degrees.

## What DR3 removed before it was published

ESA's validation of the radial velocities lists the cuts made before
release, so every star here has passed them:

- grvs_mag fainter than 14.5, and rv_expected_sig_to_noise under 2.
- templates cooler than 3100 K; at 14,500 K or hotter for grvs_mag of
  12 or brighter, and at 7000 K or hotter for fainter stars.
- stars double-lined in a tenth of their transits, or with emission
  lines in three tenths.
- some 34,000 stars named as spurious high-velocity stars; the page
  says that list was not complete.
- after a second check, some 44,000 grvs_mag, for light from nearby
  sources.

## The nineteen

Each line: the velocity and its error in km/s; transits used and how
many of them were deblended; visibility periods; the expected signal to
noise; the template's temperature, log g, [Fe/H] and the origin of its
parameters; grvs_mag, or a dash where DR3 gives none.

```
source_id              rv     err  tr/db per  S/N   template          grvs
4385671099714045824   -381.5   3.2 19/1  11 12.75  5750 1.5 -1.50 111  12.48
4066702325525092736   -691.9   6.8  3/3   3  2.09  5500 4.5  0.00   0    -  
4069681937636687232   -832.8   6.8  5/4   5  2.47  4750 2.5 -1.00 111    -  
4096420376877032832   -868.4   6.8  5/4   4  2.59  5500 4.5  0.00   0    -  
4107082822155354496   -698.7   6.8  4/4   3  2.81  5500 1.5 -1.00 111    -  
4091217212910201984   -846.3   6.9  4/2   4  3.58  6000 3.5 -2.00 110    -  
4143946590790321280   -763.4   7.2  4/1   4  2.52  5500 4.5  0.00   0  13.97
4061403710268439040   -773.1   7.9  6/4   5  3.04  5500 4.5  0.00   0  12.69
4102928386097611392   -727.6   8.3  3/3   3  2.44  5500 4.5  0.00   0    -  
4100249460448080512   -674.2   9.5  4/4   3  2.07  5750 1.0 -0.50 111    -  
4093519487238541952   -709.1  10.3  5/5   5  2.10  5500 4.5  0.00   0    -  
4093882944497820288   -657.0  10.3  3/3   2  4.84  5500 4.5  0.00   0    -  
4094201527955913856   -677.2  10.9 12/1   9  8.51  5500 4.5  0.00   0  12.79
4090667766374029184   -724.5  11.5  2/1   2  3.53  5750 1.5 -1.50 111    -  
4090819739418411392   -747.8  12.6  2/2   2  2.46  4500 4.5 -2.00 100    -  
4093771378486656640   -726.6  14.1  5/2   5  2.18  5000 4.0 -2.00 110    -  
4090739814376442496   -667.0  14.6  5/3   5  3.85  6250 1.5 -0.50 111  12.93
4099761964507496192   -738.8  16.4  7/2   7  3.82  6750 2.0 -0.25 111  13.26
4144764764877273216   -640.6  21.5  5/3   4  2.95  5750 0.5 -0.25 111  13.86
```

## What it shows

The sixteen all used method 2, with 2 to 7 transits and an expected
signal to noise of 2.07 to 4.84, just over the cut of 2. In 13 of them
half or more of the transits were deblended, a neighbour's light taken
out of the spectrum: in 9, all of them or all but one.

Eleven of the sixteen have no grvs_mag. Six used the same template,
5500 K, log g 4.5, [Fe/H] 0, with origin 0; the others' templates have
parameters of their own.

For method 2 the columns that would show a velocity changing between
transits are empty, so DR3 cannot say whether any is a binary.

Few transits, little light and spectra shared with neighbours are what
DR3 removed at its edges. That is the reading [sixteen.md](sixteen.md)
gave: a population of bad velocities. It is consistent, not proven;
DR4's velocities transit by transit would show it star by star.

- 4066702325525092736 is like the sixteen: 3 transits, all deblended,
  a signal to noise of 2.09, the same template, no grvs_mag.
- 4094201527955913856 is not: 12 transits over 9 periods, signal to
  noise 8.51, one deblended, grvs_mag 12.79. These columns give no
  reason to doubt -677.2 km/s; DR3's eclipsing-binary candidate flag
  does ([brief.md](candidates/brief.md)). Set aside until DR4.
- 4385671099714045824 is the best measured of the nineteen: 19
  transits over 11 periods and 909 days, a signal to noise of 12.75,
  one deblended, a template with parameters of its own.
- LAMOST's -46 km/s for it came from a spectrum of signal to noise 2.4
  to 9.2. The two disagree, Gaia's the better founded; which is wrong
  is open.

Its nearest neighbour in Gaia is G 17.93, 3.38 arcseconds off, with
under a seventieth of its light. Whether LAMOST's fibre sat on the
star the archive does not say.

## Where it comes from

- measured: the columns, in data/gaia-rv/, and the neighbours, in
  data/gaia-near/, fetched 2026-11-07 through celestial-data's gaia-rv
  and gaia-near, on its gaia-questions branch, not yet merged.
- read, 2026-11-07: ESA's validation page, Gaia DR3 documentation
  section 6.5.2, and gaia_source's data model for the column names.
- recalled, not read: that method 2 is the one Gaia uses for faint
  stars; that origin 0 marks a default template; that a transit is
  deblended when a neighbour's light overlaps the star's spectrum; and
  that LAMOST does far better than that signal to noise at G 13.2.

```sh
celestial-data fetch --archive gaia-rv --ra RA --dec DEC \
  --radius 0.001 --into data
celestial-data fetch --archive gaia-near --ra RA --dec DEC \
  --radius 0.03 --into data
```
