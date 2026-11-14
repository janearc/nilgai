# firang 2: the stages

## 0. what can see it: the injection study

Two things are unknown. How far a swallowed lump of rock moves a
star's surface, and how far each survey can see a surface move through
its own noise. Without both, a sweep that finds nothing cannot say
whether nothing is there.

So we add rock to real stars, on paper, and see what is found.

1. Choose a few thousand real stars from each source (XP, LAMOST, RVS,
   APOGEE, GALAH), spread over temperature, gravity, metallicity and
   signal to noise. Made-up stars would lack each survey's own quirks.
2. Choose an amount of rock and a time since it was eaten. It mixes
   into the outer convective layer, about 0.02 suns in the Sun, far less
   in a hotter dwarf, most of a giant; mixing then thins it with time.
   So the same rock shows strongly in one star and barely in another.
3. Work out the surface abundances that leaves, then the spectrum, from
   the published grids, convolved with the instrument's line spread and
   resampled onto its pixels. Without that the injected lines are
   sharper than the survey could record, and the scorer learns sharpness.
4. The grid spectrum with the rock, divided by the one without,
   multiplied into the real spectrum, adds the signal and keeps the real
   noise. XP is coefficients with correlated errors, not pixels: its
   change goes in through XP's published basis, in coefficient space.
5. Score the pattern, not the metals alone: rock without hydrogen
   mostly looks like a more metal-rich star. What tells it apart is the
   refractories (Mg, Si, Fe, Ca, Al) up against C, N and O.
6. The scorer is blind. The harness alone knows which stars were
   injected and with how much; the scorer sees a bag of spectra, and the
   curve is read out after.
7. Into the bag go the injected copies, and three kinds the scorer
   should not flag: untouched stars; decoys, given a change as large as
   the rock's but of the wrong pattern; and real stars odd for ordinary
   reasons (alpha-rich, known peculiar, behind depleting dust).
8. Repeat from a few Earth masses up to a large share of the layer, and
   from just eaten to long ago, for each kind of star.

Untouched stars are not a clean null: one may have eaten rock, which is
the thing searched for. That is why the decoys and the ordinary odd
stars are there. (From the review, 2026-11-08.)

What comes out, for each source: the share of injected stars found
against the amount of rock and the time since, and the false-alarm
rates. Each twice: by kind of star, and weighted by the survey's own
mix of stars, which is what the sweep will see.

That decides which sources screen and which confirm, where the line
is, and how deep the sky is cut.

Later it turns what the sweep finds into a statement: if we find N, or
none, how often stars near a black hole have eaten rock, and how much.
firang's injection-recovery did the same for its orbits.

What it needs that we do not yet have is a forward model: a spectrum
from a star's abundances. Two ways, both in nilgai:

- Each survey's published grid of model spectra, interpolated.
- A model learned from each survey's own stars and their measured
  abundances, as The Cannon does (Ness et al. 2015): each pixel's flux
  a quadratic in the labels. It is Go and Metal, and is also the
  scorer.

One model never both makes the change and scores it: that would
measure the model's agreement with itself. The grids make the change
in steps 3 and 4; the learned model scores; no injected star is in
its training. (From the review, 2026-11-08.)

The learned model knows only the abundances its stars span; a large
dose of rock lies past them, where it can only guess. The grids reach
further, so they also check its scores at the far end.

Each survey's learned model says where it stops knowing, and no
recovery past that edge is reported from it alone.

Each source needs an adapter in celestial-data before its first fetch;
XP and RVS spectra have none yet: gaia there is catalogue rows only.
(From the review, 2026-11-08.)

Each run records the kernel's version, the grids' version, each
survey's data release, the learned model's version and the seeds.

Cost: the scoring is small, a few thousand stars a source and a few
dozen amounts of rock, in the GPU lane. The fetch is not: five sources
through paced adapters is network time. Not yet measured; it is
measured on a sample and written here before step 0 runs.

## 1. the sky in cells

grissom's mesh lays the sky out as an icosahedron's twenty faces, each
split into four as deep as asked; every edge a great-circle arc. A cell
is one uint64 key: its depth, its face and its path down. Locate gives
the cell a place falls in; Children and Parent move between depths.

- Depth 5: 20,480 cells of about 2 square degrees.
- Depth 6: 81,920 cells of about half a square degree.
- Depth 7: 327,680 cells of about an eighth.

XP holds about 5,300 stars to a square degree on average, far more in
the plane and the bulge. So a cell is split into its four children
while it holds more spectra than one chunk should: the key carries the
depth, so cells of several depths sit in one index.

## 2. map: one cell at a time

For a cell: ask each archive how many spectra it holds, split if too
many, then fetch them through celestial-data onto disk. What is fetched
is kept; the disk budget stops a run, and never evicts.

The Metal kernel then, for each star:

- puts every spectrum on a common wavelength grid, with its own
  resolution and noise;
- fuses a star's instruments into one, where it has several;
- normalises the continuum, and scores the fit with and without rock
  added, against a model of the star with nothing eaten.

## 3. reduce

Per star: its score, the element pattern behind it, and which data
gave it. Per cell: its key, each source's data release, the kernel's
version, and the stars over the line. Written plain; gzip if their
size calls for it.

A done index holds the keys of finished cells. A run resumes from it
and never repeats a cell; a new kernel version knows which cells it
has not seen. A cell split later is found through Parent.

## 4. follow-up

Stars over the line get a folder each, as firang's candidates do: what
the screen saw, the fine spectra that exist, what is missing.

## the disruption search

The same cells, the same map and reduce, over galaxy spectra from DESI
and SDSS. Scored for the iron coronal lines a flare leaves lit for
years (extreme coronal line emitters), and for flares short of
hydrogen.

IGR J12580+0134 (Lei et al. 2016) is the first template: a body of 8
to 40 Jupiter masses.

## on the laptop

The GPU lane, `GOMAXPROCS` 2, one cell at a time with a pause between,
and a disk budget that stops a run when reached. Sweeps of the whole
sky run overnight, at jane's word. Fetching needs the network; what is
fetched is kept.
