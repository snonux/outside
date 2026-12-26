# Changelog

## 0.3.0

- Sources to choose from: seven weather models, and for the air the
  European or the global model, the dust sensors of Sensor.Community, or
  official stations by way of aqicn.org (with a free token of your own).
  In the settings, or `:model`, `:source` and `:pick` in the terminal.
- Measured air counts for this hour; the hours to come stay calculated.
  Of several devices nearby the middle value counts, or the nearest one.
- A map of the devices, behind "Air" on the phone and the web page and
  on `M` in the terminal (`outside devices` for scripts). One of them can
  stand for a place.
- The air says where its numbers are from, and what the model says when
  they are measured.

## 0.2.1

- Rain, its probability, snow, gusts and UV were shown one hour late, and
  "Rain in about ..." a quarter of an hour late: the service gives them at
  the end of their hour.
- "Rain in about ..." no longer announces rain that the forecast calls
  unlikely.

## 0.2.0

- Places can be more precise than a town: "Search streets and districts"
  below the search (ctrl-o in the terminal, `outside places add --address`)
  asks OpenStreetMap. Only then does what was typed go there. Positions
  are still kept and sent to about a kilometre.
- Places can have a name of one's own, such as "Home": the pencil in the
  list, `R` in the terminal, `outside places name`. On the phone, the
  pencil at "Where I am" keeps that spot as a place.

## 0.1.0

The first version: Android app, terminal client, web page and server.
