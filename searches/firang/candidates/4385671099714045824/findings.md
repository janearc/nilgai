# Gaia DR3 4385671099714045824: what is known, 2026-11-06

Each line says how it is known: measured by a survey, modelled here, or
read. Nothing here is from memory but where it says so.

## measured

- Gaia DR3: radial velocity -381.5 +- 3.2 km/s; parallax 19.6 times its
  error, 3.54 kpc by its inverse; G 13.20; RUWE 1.00. l 19.22, b 28.83.
- LAMOST DR10, obsid 340309034, 2015-04-06, low resolution, class G8,
  S/N 2.4 in g, 3.4 in r, 9.2 in i: its pipeline's redshift
  -0.0001537 +- 0.0000172, cz -46 +- 5 km/s.
- that spectrum's calcium triplet, read here (draws/catriplet): the
  three lines are deepest together at +12 to +30 km/s (0.28 of the
  continuum), and absent at Gaia's -381.5 (0.04).
- Pan-STARRS, 77 detections 2009 to 2014: g 13.589, scatter 0.0016;
  y 12.952, scatter 0.013; r, i and z mostly saturated.
- not in APOGEE DR17 or GALAH DR4; no TESS light curve; no K2.
- the Digitized Sky Survey: POSS-I blue and red 1950-06-18, POSS-II
  blue 1990-05-24, red 1994-05-12, infrared 1997-06-04.
- SPHEREx: 375 images over it; 368 fetched, 7 refused by
  IRSA after two passes. Its 132 QR3 cutouts measured 2026-11-07, in
  scratch and unreviewed; the QR2 ones wait on calibration files.
- Gaia DR3's own account of its velocity, asked 2026-11-07, in
  [rv-quality.md](../../rv-quality.md): 19 transits over 11 visibility
  periods and 909 days, one deblended; expected signal to noise 12.75.
- its grvs_mag is 12.48, and its template 5750 K, log g 1.5, [Fe/H]
  -1.5. Of the nineteen stars asked, it is the best measured.
- Gaia's nearest neighbour to it is G 17.93, 3.38 arcseconds off, with
  under a seventieth of its light; the next is G 18.70 at 13.1.

## modelled

- firang's draws, with Gaia's velocity: 0.29 of 10,000 within 100 pc,
  the median nearest pass 168 pc (63 to 373). 487 km/s now, 5.7 kpc
  from the centre, escape speed there 538: bound, barely, turning
  about 200 kpc out by its energy.

## what it most likely is

Open. Two instruments disagree by 335 km/s. Gaia's -381.5 rests on 19
transits at a signal to noise of 12.75; LAMOST's -46 on one spectrum
at 2.4 to 9.2, its calcium triplet read here from that same spectrum.
Gaia's is the better founded.

A swing that large in a binary is implausible for a giant (recalled),
so one of them is wrong. Where LAMOST's fibre sat the archive does not
say; its signal to noise is low for a star of G 13.2 (recalled).

Corrected 2026-11-07: this said the star was not fast and Gaia's
velocity very likely spurious, before Gaia's own columns were asked.
It stays among the candidates. Gaia DR4's transit velocities, due 2
December 2026, or a spectrum at good signal to noise would decide.
