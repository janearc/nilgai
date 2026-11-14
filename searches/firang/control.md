# firang: the control, run forward

2026-11-07, the control the search was asked for. Unreviewed.
(Revised 2026-11-13: the premise named as an assumption, the wider
counts read, the reading narrowed to what the control bounds, and what
a run needs written down.)

A star on a plunging orbit passes the centre going in as often as
coming out. That is assumed here, not shown: it holds for stars well
mixed along their orbits, seen by a selection that treats both
directions alike.

If the seven were thrown from Sgr A*, running every star forward
instead of back would find fewer that meet the rule. If they are halo
stars passing through, it would find as many.

## How it ran

The same Gaia product, numbers.yaml and cmd/firang (nilgai firang
9e15753), with --reversed: each star's motion is turned round, so the
run back is the star's next ten million years.

- screen --reversed: 52,285 stars pass within 1 kpc of Sgr A* under
  either sun speed, against 57,532 run back.
- draws --reversed at 10,000 draws a star, as the seven were drawn:
  22.4 minutes on the GPU, 10.4 GB at its peak.
- the rule, numbers.yaml's: 400 km/s or more now, a fifth or more of
  the draws within 100 pc; then a radial velocity good to 5 km/s.

## What it found

Each line is the run back, then the control:

- the rule's speed and share: 7 and 7. Back, all seven move outward;
  forward, all seven fall inward.
- of those, a radial velocity good to 5 km/s: 5 and 6.
- 600 km/s or more and a fifth within 100 pc: 2 and 0. The two back
  are the two set aside, 4094201527955913856 and 4066702325525092736.
- a fifth or more within 100 pc at any speed: 29 and 40.
- 400 km/s or more at any share: 996 and 885.

The wider counts are not even. The screen found 52,285 forward
against 57,532 back, and 400 km/s at any share 885 forward against
996 back: each about a tenth fewer. A fifth within 100 pc at any speed
goes the other way, 29 back against 40 forward.

The control does not explain these differences, and the premise does
not predict them. Candidates, none of them tested: the bar, which the
potential lacks; the Sun's motion; the selection.

The seven forward, each its speed, the part of it outward, its share
within 100 pc and its radial velocity:

```
4362948347599331840   427 km/s   -426   0.52   +232.9 +- 0.8
5959734969736071680   575 km/s   -575   0.41   +581.8 +- 9.2
4042082576549993344   417 km/s   -415   0.30   +410.1 +- 0.7
4038251779314140288   406 km/s   -403   0.24   +370.4 +- 0.8
6033262129810586496   408 km/s   -405   0.23   +391.9 +- 3.9
4120807441639937664   446 km/s   -441   0.21   +391.8 +- 2.4
6757582044666730624   471 km/s   -466   0.20   +286.3 +- 3.5
```

## What it means

On speed and share, 7 stars meet the rule falling in and 7 climbing
out. With the radial-velocity cut, which the rule includes, it is 6
falling in against 5 climbing out.

Seven against seven is an excess of none, give or take about four,
the root of fourteen. So the control bounds the excess of outgoing
stars over incoming: none found, and about four either way not ruled
out. It does not show that no star among the seven was thrown.

The seven are consistent with stars that were not thrown. Nothing in
these counts needs Sgr A* to have thrown them, and nothing in them
rules it out for any one star.

The control cannot say what the fourteen are. Plunging halo orbits
pass the centre in both directions. A wrong radial velocity on a star
seen toward the centre also gives a path nearly through it, in either
sign.

Both give the same even count. The fourteen are nearly radial: each
moves almost wholly outward or inward, by the table above and by
[brief.md](candidates/brief.md). The control cannot tell the two
readings apart.

Of the seven run back, the findings read the five not set aside as
bound, 4385671099714045824 barely and with its velocity in dispute.
They read the two set aside as unbound, if their velocities are real.

Above 600 km/s it is 2 against 0: too few to read either way. Those
two are set aside on their velocities, as [sixteen.md](sixteen.md)
says.

## Where it comes from

Every number above is measured in these runs, into data/, which git
does not keep: control/screen.tsv, control/draws-10000.tsv and the
numbers it ran by, control/numbers-10000.yaml. The run back at 10,000
draws is draws-10000.tsv.

control/count.awk, which counts both by the rule and the wider cuts,
is under data/ too. So the counts cannot be run again from the
repository alone.

numbers-10000.yaml is the numbers the draws ran by, at 10,000 draws a
star. It is not in the repository, so nothing else in it is stated
here.

What a run needs, by the repository:

- the Gaia product, every Gaia DR3 star with a radial velocity. The
  fetch target in this search's .game gets it, after a session from
  celestial-data gaia-login.
- celestial and celestial-data: go.mod requires v0.0.7 and v0.0.2,
  and the tool builds at those with no go workspace. Which versions
  the control itself ran against is not written down.
- macOS: the solver's kernel is Metal, so the tool builds on darwin
  only.

```sh
celestial-data fetch --archive gaia --ra 0 --dec 0 --radius 180 \
  --into data
firang screen --reversed --numbers numbers.yaml \
  --gaia data/gaia/gaia_source_0_0_r180.fits \
  --into data/control/screen.tsv
firang draws --reversed --numbers data/control/numbers-10000.yaml \
  --gaia data/gaia/gaia_source_0_0_r180.fits \
  --screened data/control/screen.tsv \
  --into data/control/draws-10000.tsv
awk -f data/control/count.awk data/control/draws-10000.tsv
```

Run one heavy job at a time.
