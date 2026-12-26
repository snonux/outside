# Why it is the way it is

## Easy, not simple

The first screen has room for one place and four sentences. A feature may
come in if it stays out of the way: an hour opens to eleven values, a day
to its own hours, the air to its pollutants. What is unusual comes
forward by itself (a warning, rain within two hours) and goes again.
Settings exist where people truly differ (units, index, careful advice,
theme) and not for layout.

## One core, two languages

The terminal client and the server are Go, the Android app is Dart. Each
has to work alone, so both need the rules that turn numbers into "Light
rain until 16". They are written twice and held together by
`testdata/golden.json`: seven towns, several moments, all units, and the
exact report for each. A rule changed on one side only fails the other
side's tests. The web page has no rules: it shows the server's report.

## Places

Each place carries the time of its last change; when two lists meet, the
later change of each place wins, and a removed place stays in the list as
removed so that the others hear of it. So the order in which devices sync
does not matter, and a device that was away for a month does not bring
back what was removed meanwhile. The id is the rounded position: the same
town added on two devices is one place.

A device sends its whole list and gets the whole list: with a hundred
places that is a few kilobytes, and there is no state to get wrong. The
clocks of the devices decide what is "later"; a change made here is
always counted as later than what is known here, whatever the clock says.

"Where I am" is not a place in this sense. It stays on the phone and is
never sent to the server, unless somebody keeps the spot under a name:
then it is a place like the others.

A name can be changed ("Home"); the place stays the same one. Two
addresses within the same hundredth of a degree are one place. The
forecast knows no difference between them either, so the clients say that
the place is there already instead of keeping it twice.

## Services

- **Open-Meteo**: forecast, air, pollen, search. No key, the whole world,
  15-minute rain where there is a model for it. It can be self-hosted,
  so every address is a setting.
- **OpenStreetMap** (its Nominatim): streets, districts and houses, which
  Open-Meteo's search does not know. Its
  [rules](https://operations.osmfoundation.org/policies/nominatim/) are
  one request a second for all users of a program together, and no search
  as one types; and what is typed may be somebody's home. So it is asked
  only with a button of its own, and what it answers is rounded to about
  a kilometre before anything keeps it.
- **Times** are asked for as seconds, in the zone of the place. The
  service gives local midnights with today's offset, which is an hour off
  after the clocks change; days are therefore told by the middle of the
  night, not by its start.
- Rain, probability, snow, gusts and UV stand at the **end** of their
  hour (or quarter) in the service's answer. A report shows them at the
  hour's beginning, together with the weather code made from them.
- **Warnings** come from KDE's FOSS Public Alert Server as CAP messages.
  If that fails, every client says "official warnings could not be asked
  for". Silence would be taken for safety.

## Where the numbers come from

Models differ, and so do places a street apart, so one can choose. The
choices are in `shared/sources.json`.

**Weather**: seven models besides the automatic choice, all by way of Open-Meteo. Hardly any has
everything (UV, the chance of rain, ten days), so what one lacks is
filled from the automatic choice. A gap would look like a zero.

**Air, calculated**: the European CAMS model (11 km), the global one
(45 km), or the better of the two. They can be far apart: on a winter day
in Sofia one said 43 and the other 18 for the same spot.

**Air, measured**: the dust sensors of
[Sensor.Community](https://sensor.community/), which need no key, and the
official stations by way of [aqicn.org](https://aqicn.org/), for which
everybody needs a token of their own: one inside a free program would be
public, and all users would share its quota. OpenAQ wants a key as well.
The live services of the European Environment Agency did not answer when
they were tried.

What is measured takes the place of what is calculated, one pollutant at
a time and for this hour only:

- A dust sensor knows nothing of ozone. An index of dust alone would call
  a bad summer afternoon good, so the rest stays calculated.
- Nobody can measure tomorrow, so the hours to come stay calculated too.
  The screen says what the model has for now, and one sees how far off
  it is.
- Sensors stand on balconies, some are broken, some beside a chimney.
  So the middle value of those within two kilometres counts (at least
  three; else of the five nearest), not the nearest one and not the mean.
  Whoever knows a good one takes it on the map, for that place.
- The dust sensors read too high in fog. Nothing corrects that here.
- When no device answers, the calculated value stands there and the
  source says why. When the chosen device is silent, it says that.

The index is computed from the concentrations with the breakpoints in
`shared/health.json`, the same that Open-Meteo uses, so that measured and
calculated values can be compared. Official stations send an index per
pollutant; the concentration is computed back from it, so it is less
exact than what the station itself publishes.

Which device was chosen is not synced: it stays on the device where it
was chosen, like the other settings.

## The map

OpenStreetMap's own pictures, asked for only when somebody opens the map,
with the program's name, kept for a week on the server and on the phone,
and with the credit on the map, as its
[rules](https://operations.osmfoundation.org/policies/tiles/) ask. The
page gets them through the server, so that a browser tells nobody but
one's own server what it looks at. The question for the devices goes out
with two decimals, rounded outwards.

## The air

The European index by default, the US one with US units. The main
pollutant is the one with the highest index, not with the most
micrograms. Pollen classes are made for daily means, so the day's mean
is shown. Where the model has no pollen (outside Europe) there is no
pollen card, instead of "none".

"Best time outside" puts the hours of daylight in an order by rain, air,
UV, temperature and gusts. The number behind it is not shown: it is good
for comparing the hours of one day and for nothing else.

## Themes

Generated by `tool/themes.py` from a few hues each, in a colour space
where the contrast can be set: every colour that text is written in has
at least 4.5:1 on every ground of its theme. The levels of air quality
never stand for themselves: a word or a number is always beside them.

## The server

One process, one file, one password. It keeps forecasts for a quarter of
an hour in memory, so that a page left open does not ask the service
again and again. It knows places and nothing about people.
