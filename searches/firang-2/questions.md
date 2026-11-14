# firang 2: questions

## settled, 2026-11-08

- Fetched spectra are kept. The disk budget stops a run; it never
  evicts what was fetched.
- The shared parts live in nilgai: the Metal kernel, the instrument
  fusion, the forward model and the cell runner. Only firang 2's own
  tooling and numbers live in this folder.
- Results are written plain. gzip, from the standard library, only if
  their size calls for it.
- Step 0, the injection study, comes first: [stages.md](stages.md).

## open: the Galactic Centre

Mishra et al. work only black holes of 1e7 to 1e9 suns; Sgr A* is
4.1e6. Neither their model nor anyone's says whether its torus, when it
had one, made lava drops. We will devise a way of our own to read it.

Places to start from, none chosen:

- Their disk model is written out in full (their equations 1 to 14 and
  section 2): run it ourselves at 4.1e6 and see whether the streaming
  instability still sets in, and what masses it makes.
- Sgr A* has a disk of young massive stars about 6 million years old,
  formed in a gas disk round it: evidence a disk was there, and a clock
  for when.
- The stars nearest the centre, in APOGEE, as a population: a rock
  excess there against the bulge further out is a test that needs no
  model of the torus at all.

## open in the physics, from firang's synthesis

- No published case calibrates eating a stellar-mass rocky body; the
  surface response is unknown, and may not look like the ten-to-thirty
  Earth-mass cases at all.
- The signal fades by mixing, in anything from tens of millions of years
  to billions by the star's mass, the mass eaten and the model, so stars
  that ate long ago may show nothing.
