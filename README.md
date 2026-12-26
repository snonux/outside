<p align="center"><img src="assets/logo.svg" width="110" alt=""></p>

# Outside

The weather and the air outside, in one look: as an Android app, as a
vi-minded screen in the terminal, and as a web page on your own server.

![The Android app: now, a day, the air, themes, places](docs/images/android.png)

It answers first what one wants to know: how warm it is, when the rain
begins or ends, whether the air is good, and which hours of the day are
the best ones to be outside. Everything else (wind, humidity, pressure,
UV, each pollutant, pollen, the moon, the text of a warning) is there
too, one step behind.

- **Every program works alone.** Phone and terminal ask the weather
  services themselves and keep the last forecast for when there is no
  network. No account, no API key, no tracking.
- **With a server they share their places.** Add a town on the phone and
  the terminal has it. The server may be away for days; nothing waits for
  it.
- **Air as important as weather.** The European or the US index, the main
  pollutant, what it means for you, when it is cleanest.
- **Choose where the numbers come from.** Seven weather models; air
  calculated by two, or measured near you, with a map of the devices.
- **20 colour themes**, the same in all three.

## Terminal

![The terminal client](docs/images/terminal-page.png)

```sh
go install ./cmd/outside    # in a clone of this repository; or: mage install
outside              # the screen; ? lists the keys
outside line         # one line for a status bar
```

`h` `l` move by hours, `j` `k` by days, `gt` goes to the next place, `/`
finds a new one, `a` opens the air. [All of it](docs/terminal.md).

## Android

From the [F-Droid repository](https://github.com/snonux/fdroid), once the
first release is out. No Google services needed.
[More about the app](outside-android/README.md).

## Web page and server

![The web page](docs/images/web-page.png)

One small container (12 MB) with the page inside and one file to keep;
[install it with Helm](docs/server.md), for example on k3s. Try it here
with made-up weather: `just dev`, then <http://127.0.0.1:18580>, password
`dev-password`.

## Documentation

[The terminal client](docs/terminal.md), [the server](docs/server.md),
[its API](docs/API.md), [why it is the way it is](docs/design.md), and
[the research before it](docs/research/README.md). Agents read
[AGENTS.md](AGENTS.md) first.

## Data

Weather by [Open-Meteo.com](https://open-meteo.com/)
([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)), free for
non-commercial use. Air and pollen: CAMS ENSEMBLE data by the
[Copernicus Atmosphere Monitoring Service](https://atmosphere.copernicus.eu/),
by way of Open-Meteo. Places: [GeoNames](https://www.geonames.org/);
streets and districts: © [OpenStreetMap](https://www.openstreetmap.org/copyright)
contributors (ODbL), and so is the map. Measured air:
[Sensor.Community](https://sensor.community/) (DbCL), and with a token of
your own the [World Air Quality Index](https://waqi.info/) and the
agencies behind its stations, for non-commercial use.
Official warnings: the national services, by way of KDE's
[public alert server](https://invent.kde.org/webapps/foss-public-alert-server).
The programs change the data: they round it, convert units and put it in
words.

Air values are calculated by a model for an area of some kilometres,
unless you choose measured ones: those are from devices of other people,
unchecked. Neither they nor the advice replace a doctor's.

## License

MIT, see [LICENSE](LICENSE).
