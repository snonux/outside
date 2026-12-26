# The server's API

For the web page and for the sync of places. All of it is JSON. Every
request under `/api/` carries the password in the header
`X-Outside-Password` (UTF-8). A header and not a cookie: another site
cannot make a browser send it.

An error is `{"error": "a sentence for the person"}` with a fitting
status: 401 for a wrong password, 429 after too many of them, 502 when a
weather service does not answer.

| Request | Answer |
| --- | --- |
| `GET /healthz` | `ok`, without a password |
| `GET /api/info` | `{"name": "outside", "version": "0.3.0", "api": 1, "official": false}`; official: the server has a token for the official stations |
| `POST /api/sync` | the merged list of places |
| `GET /api/search?q=sofia` | places by that name; "42.7, 23.3" works too |
| `GET /api/addresses?q=baker street, london` | streets, districts and houses, from OpenStreetMap, rounded to about a kilometre. Its [rules](https://operations.osmfoundation.org/policies/nominatim/) allow no search as one types: ask only when a person asks for it |
| `GET /api/report?lat=42.7&lon=23.32` | everything a screen shows about a place |
| `GET /api/stations?network=sensors&box=42.6,23.2,42.8,23.4` | the devices that measure the air on a part of the map (south, west, north, east; at most 1° by 2°), each with its value on the scale asked for. `network`: `sensors` or `official` |
| `GET /api/station?id=sensors:11332` | one device with all it measures |
| `GET /api/tile/12/2313/1509` | a piece of the map (zoom, column, row), a PNG. The page loads nothing from elsewhere, so the server fetches it and keeps it for a week |

`report` also takes `units` (`metric`, `metric-ms`, `uk`, `us`), `index`
(`auto`, `eu`, `us`), `sensitive=1` for the careful advice and `fresh=1`
to ask the services again. Where the numbers come from: `model` and
`air` (the keys in `shared/sources.json`), `pick` (`median`, `nearest`)
and `station`, the id of one device. `air.source` in the answer says in
words what they are from. `stations` and `station` take `units` and
`index` too. Its fields are those of `Report` in
`internal/weather/report.go`; `testdata/golden.json` has examples.

## Sync

```json
{"places": [
  {"id": "42.70,23.32", "name": "Sofia", "region": "Sofia-Capital", "country": "Bulgaria",
   "lat": 42.7, "lon": 23.32, "pos": 1, "updated": 1766650000000},
  {"id": "51.51,-0.13", "name": "London", "lat": 51.51, "lon": -0.13, "pos": 2,
   "updated": 1766650001000, "deleted": true}
]}
```

A client sends all entries it has, the removed ones too, or only those
that changed; it gets back the whole list and takes it over, except for
what it changed itself while the request was on its way.

- `id` is the position with two decimals; it must match `lat` and `lon`.
- `pos` orders the list, and the first is home. Moving a place between
  two others gives it a number between theirs.
- `updated` is in milliseconds. For each id the later entry wins. If both
  are from the same moment: the removed one, then the smaller `pos`, then
  the name that sorts first. A time in the future is brought down to the
  server's own.
- A removed place is kept, with `deleted`, for 400 days.

`testdata/sync.json` has cases that every client is tested against.
