# Free data sources for a small weather and air quality app (no API key, no backend)

Checked 2026-12-25. Method note: the live APIs could not be called from the research environment (network policy), so endpoint facts come from official docs, the providers' own source repositories, and the source of a shipping open source client (Breezy Weather). Smoke-test each URL once before coding against it.

## Recommendation: which source for what?

### Takeaway
Use Open-Meteo for forecast, current conditions, air quality, pollen and place search. Use the KDE FOSS Public Alert Server (FPAS) for warnings, as an optional extra that may fail silently. Skip reverse geocoding and radar in version 1.

### Cited Findings
| Need | Primary | Endpoint | Key | Licence |
|---|---|---|---|---|
| Forecast + current | Open-Meteo | `https://api.open-meteo.com/v1/forecast` | none (non-commercial) | [CC BY 4.0](https://open-meteo.com/en/licence) |
| Air quality + pollen | Open-Meteo (CAMS data) | `https://air-quality-api.open-meteo.com/v1/air-quality` | none | CC BY 4.0 plus [CAMS credit](https://open-meteo.com/en/docs/air-quality-api) |
| Place search | Open-Meteo (GeoNames data) | `https://geocoding-api.open-meteo.com/v1/search` | none | [GeoNames CC BY](https://open-meteo.com/en/licence) |
| Alerts | FPAS | `https://alerts.kde.org/alert/area` then `/alert/{uuid}` | none | per issuing agency; service terms unread, see Gaps |

- Breezy Weather, a multi-source open source app, suggests Open-Meteo by default where it has no national source and calls it the only free and open source weather source on its list. It lists Open-Meteo as covering forecast, current, air quality, pollen and search, but not alerts or address lookup — [Breezy Weather SOURCES.md](https://github.com/breezy-weather/breezy-weather/blob/main/docs/SOURCES.md)
- The three Open-Meteo base URLs above match those in Breezy Weather's code — [OpenMeteoService.kt](https://github.com/breezy-weather/breezy-weather/blob/main/app/src/main/kotlin/org/breezyweather/sources/openmeteo/OpenMeteoService.kt)

### Inferences
- One refresh is two calls per place (forecast + air), plus one or more alert calls. The search call runs only when adding a place.
- Suggested requests:
```
https://api.open-meteo.com/v1/forecast?latitude=52.52&longitude=13.41
 &current=temperature_2m,apparent_temperature,relative_humidity_2m,is_day,precipitation,weather_code,wind_speed_10m,wind_direction_10m,wind_gusts_10m
 &hourly=temperature_2m,precipitation_probability,precipitation,weather_code,wind_speed_10m,uv_index,is_day
 &daily=weather_code,temperature_2m_max,temperature_2m_min,precipitation_sum,precipitation_probability_max,wind_speed_10m_max,uv_index_max,sunrise,sunset
 &timezone=auto&timeformat=unixtime&forecast_days=7

https://air-quality-api.open-meteo.com/v1/air-quality?latitude=52.52&longitude=13.41
 &current=european_aqi,us_aqi,pm2_5,pm10,nitrogen_dioxide,ozone,sulphur_dioxide
 &hourly=european_aqi,us_aqi,alder_pollen,birch_pollen,grass_pollen,mugwort_pollen,olive_pollen,ragweed_pollen
 &timezone=auto&timeformat=unixtime&forecast_days=4

https://geocoding-api.open-meteo.com/v1/search?name=Sofia&count=10&language=en&format=json
```

### Gaps
- None of these exact requests was executed.

## Open-Meteo forecast API

### Takeaway
One GET returns current, hourly and daily data for up to 16 days, in chosen units. The main trap is that default ISO timestamps ignore daylight saving changes inside the forecast range.

### Cited Findings
**Parameters** — [Forecast docs](https://open-meteo.com/en/docs), [parameter source](https://github.com/open-meteo/open-meteo-website/blob/main/src/lib/components/docs/api-parameters.svelte)
- `latitude`, `longitude` are required, WGS84. Comma-separated lists give several places, and then **the JSON root becomes a list** instead of an object.
- `temperature_unit`: `celsius` (default), `fahrenheit`. `wind_speed_unit`: `kmh` (default), `ms`, `mph`, `kn`. `precipitation_unit`: `mm` (default), `inch`.
- `forecast_days`: default 7, maximum 16. `past_days`: 0 to 92. Also `forecast_hours`, `past_hours`, `forecast_minutely_15`, `past_minutely_15`, `start_date`/`end_date`, `models` and `cell_selection` (default `land`).
- `timezone`: default GMT. `auto` resolves it from the coordinates, and any tz database name works. It is required when `daily` is used.
- **DST trap:** the UTC offset at request time is used for all ISO 8601 timestamps and daily boundaries, and "Daylight saving time (DST) changes within the requested range are ignored". For correct local times the docs say to request `timeformat=unixtime` and convert using the returned `timezone`.
- Data starts at 0:00 today, so hourly arrays contain past hours.

**Useful variables** — [options source](https://github.com/open-meteo/open-meteo-website/blob/main/src/routes/en/docs/options.ts)
- `current`: temperature_2m, relative_humidity_2m, apparent_temperature, is_day, precipitation, rain, showers, snowfall, weather_code, cloud_cover, pressure_msl, surface_pressure, wind_speed_10m, wind_direction_10m, wind_gusts_10m. These are from 15-minute **model** data, not a station.
- `hourly`: the above plus dew_point_2m, precipitation_probability, snow_depth, cloud_cover_low/mid/high, visibility, uv_index, uv_index_clear_sky, sunshine_duration, cape, freezing_level_height, and winds, soil and radiation.
- `daily`: weather_code, temperature_2m_max/min, apparent_temperature_max/min, uv_index_max, sunrise, sunset, daylight_duration, sunshine_duration, moonrise, moonset, moon_phase, rain_sum, showers_sum, snowfall_sum, precipitation_sum, precipitation_hours, precipitation_probability_max, wind_speed_10m_max, wind_gusts_10m_max, wind_direction_10m_dominant.
- `minutely_15`: temperature_2m, precipitation, rain, snowfall, weather_code, wind_speed_10m, wind_gusts_10m, visibility, cape, lightning_potential, is_day and more. Native 15-minute data exists only in North America (NOAA RRFS) and parts of Central Europe (DWD ICON-D2, Météo-France AROME). Elsewhere it is interpolated from hourly — [Forecast docs](https://open-meteo.com/en/docs)

**Models** — [Forecast docs](https://open-meteo.com/en/docs)
- Default `best_match` uses DWD ICON, NOAA GFS and ECMWF IFS as global backbone and adds regional models by location. The finest model wins for each variable and hour.
- Regional picks include KNMI HARMONIE (Netherlands, Belgium), MET Nordic (Scandinavia), UKMO 2 km (UK, Ireland), ICON-D2 (Central Europe), AROME HD 1.5 km (France), RRFS (North America) and JMA MSM (Japan). The rest of Europe gets ICON EU, and everywhere else global models only.
- Precipitation probability always comes from ensemble models.

**WMO weather codes (complete set the API emits)** — [code table source](https://github.com/open-meteo/open-meteo-website/blob/main/src/lib/components/variables/wmo-codes-table.svelte)

| Code | Meaning | Code | Meaning |
|---|---|---|---|
| 0 | Clear sky | 66 / 67 | Light / heavy freezing rain |
| 1 | Mainly clear | 71 / 73 / 75 | Slight / moderate / heavy snowfall |
| 2 | Partly cloudy | 77 | Snow grains |
| 3 | Overcast | 80 / 81 / 82 | Slight / moderate / violent rain showers |
| 45 / 48 | Fog / depositing rime fog | 85 / 86 | Slight / heavy snow showers |
| 51 / 53 / 55 | Light / moderate / dense drizzle | 95 / 97 | Thunderstorm / heavy thunderstorm |
| 56 / 57 | Light / dense freezing drizzle | 96 / 99 | Thunderstorm with slight / heavy hail |
| 61 / 63 / 65 | Slight / moderate / heavy rain | | |

- 96 and 99 come only from models with an explicit hail forecast, such as ICON or UKMO. The API sends numbers only, so the client must map text.

**Errors** — [Forecast docs](https://open-meteo.com/en/docs)
- HTTP 400 with `{"error": true, "reason": "Cannot initialize WeatherVariable from invalid String value tempeture_2m for key hourly"}`.

### Inferences
- Use `unixtime` in both clients. It removes the DST bug and avoids parsing local ISO strings.
- Let the server convert units, or fetch metric and convert locally. Local conversion is better if the user can switch units offline.
- Label the current value as a model estimate, not "measured".
- An "is it going to rain in the next hour" line is trustworthy only in the regions with native 15-minute data.

### Gaps
- The HTTP 429 body and any retry header are not described on the pages read. Handle 429 by status code.

## Open-Meteo limits, terms and attribution

### Takeaway
Free for a no-ads, no-subscription open source app. Limits apply per IP address and application, which suits an app with no backend. A visible linked credit is mandatory.

### Cited Findings
- Limits: under 10,000 calls a day, 5,000 an hour, 600 a minute. "Rate limits are applied by IP addresses and application" — [Terms](https://open-meteo.com/en/terms). The plan table on the same page adds 300,000 a month.
- Non-commercial includes "Private or non-profit websites or apps that do not have subscriptions or advertising". Tip jars are allowed. Ads or subscriptions make it commercial — [Terms](https://open-meteo.com/en/terms)
- Misusing IPs and applications may be blocked without notice. No uptime or accuracy guarantee — [Terms](https://open-meteo.com/en/terms)
- Requests with over 10 variables or over 2 weeks count as more than one call. 15 variables for 2 weeks is 1.5 calls — [Pricing FAQ](https://open-meteo.com/en/pricing)
- Server logs may contain coordinates and are deleted after 90 days, not shared with third parties — [Terms](https://open-meteo.com/en/terms)
- Data is CC BY 4.0: give credit, link the licence, state changes, and include a link next to places where the data is displayed — [Licence](https://open-meteo.com/en/licence)
- Air data needs credit to the CAMS ENSEMBLE data provider as well as Open-Meteo — [Air quality docs](https://open-meteo.com/en/docs/air-quality-api)
- The server code is AGPL and can be self-hosted — [open-meteo on GitHub](https://github.com/open-meteo/open-meteo)

### Inferences
- Refreshing 5 places every 30 minutes, two calls each, is 480 calls a day before variable weighting. That is well under the limit.
- Suggested credit line: "Weather data by Open-Meteo.com (CC BY 4.0). Air quality and pollen: CAMS ENSEMBLE / Copernicus. Places: GeoNames." Show the Open-Meteo link in the main view or footer, with the full list in About.
- Round coordinates to 2 decimals (about 1 km) before sending. It costs nothing against 1 to 11 km grids and improves privacy.

### Gaps
- "By application" is not defined. The terms do not say whether all installs of one app share a limit.

## Air quality and pollen

### Takeaway
Open-Meteo gives both the European and US index, each pollutant, and six pollens. Values are modelled at about 11 km in Europe and 45 km elsewhere, so they can miss street-level or local smoke events. Pollen is Europe only.

### Cited Findings
All from [Air quality docs](https://open-meteo.com/en/docs/air-quality-api) unless noted.
- `forecast_days`: default 5, up to 7. `past_days` 0 to 92. `domains`: `auto` (default), `cams_europe`, `cams_global`. The docs say `cell_selection` defaults to `nearest` here, unlike the forecast API.
- Pollutants: pm10, pm2_5, carbon_monoxide, nitrogen_dioxide, sulphur_dioxide, ozone, dust (all μg/m³); aerosol_optical_depth, uv_index, uv_index_clear_sky; ammonia (Europe only).
- Pollen: alder_pollen, birch_pollen, grass_pollen, mugwort_pollen, olive_pollen, ragweed_pollen, in grains/m³. Europe only, in season, with a 4-day forecast.
- Sources: CAMS Europe, 0.1° (~11 km), hourly, 4 days, updated every 24 hours. CAMS global, 0.4° (~45 km), 3-hourly, 5 days, updated every 12 hours. The two are not coupled and may disagree.
- `european_aqi` is the highest of five sub-indices (`european_aqi_pm2_5`, `_pm10`, `_nitrogen_dioxide`, `_ozone`, `_sulphur_dioxide`). It uses **hourly** concentrations for all five, the EEA bands revised in 2024, and interpolates within bands. It can exceed 100.

| European AQI | 0-20 Good | 20-40 Fair | 40-60 Moderate | 60-80 Poor | 80-100 Very poor | >100 Extremely poor |
|---|---|---|---|---|---|---|
| PM2.5 μg/m³ | 0-5 | 5-15 | 15-50 | 50-90 | 90-140 | >140 |
| PM10 | 0-15 | 15-45 | 45-120 | 120-195 | 195-270 | >270 |
| NO2 | 0-10 | 10-25 | 25-60 | 60-100 | 100-150 | >150 |
| O3 | 0-60 | 60-100 | 100-120 | 120-160 | 160-180 | >180 |
| SO2 | 0-20 | 20-40 | 40-125 | 125-190 | 190-275 | >275 |

- `us_aqi` is the highest of six sub-indices (the above plus `us_aqi_carbon_monoxide`) on EPA thresholds. PM uses a 24-hour rolling average and CO 8 hours. Ozone uses 1-hour and 8-hour, SO2 1-hour and 24-hour, whichever is worse. NO2 is hourly.
- US bands: 0-50 good, 50-100 moderate, 100-150 unhealthy for sensitive groups, 150-200 unhealthy, 200-300 very unhealthy, 300-500 hazardous. PM2.5 24-hour breakpoints are 9, 35.5, 55.5, 125.5, 225.5.

### Inferences
- The European index reacts within the hour. The US index lags for PM because of the 24-hour average. The same air can therefore look different on each scale.
- Never show a bare number: always show scale name + word + colour. 60 is "poor" on the European scale and "moderate" on the US scale.
- Default to European in Europe and US elsewhere, with one setting.
- Hide the pollen row when all values are null (outside Europe or off season). Null handling should be tested.

### Gaps
- Exact season months per pollen, and low/medium/high thresholds per species, are not given by Open-Meteo. Any pollen level wording needs a separate source.

## Place search and reverse geocoding

### Takeaway
Open-Meteo search is enough and allows search-as-you-type from three letters. Avoid reverse geocoding: show "Current location", or use Android's built-in geocoder if present.

### Cited Findings
- `GET /v1/search`: `name` (required), `count` (default 10, max 100), `language` (default `en`, lower case), `countryCode` (ISO alpha-2), `format`. "Paris, France" or "Los Angeles, CA" narrows results. Two characters match exactly, three or more match by prefix. Case and accents are ignored — [Geocoding docs](https://open-meteo.com/en/docs/geocoding-api)
- Results include id, name, latitude, longitude, elevation, timezone, country, country_code, admin1 to admin4, population, postcodes. Empty fields are omitted. `GET /v1/get?id=` fetches one place — [Geocoding docs](https://open-meteo.com/en/docs/geocoding-api)
- Nothing on that page offers reverse geocoding, and Breezy Weather lists address lookup as not available from Open-Meteo — [SOURCES.md](https://github.com/breezy-weather/breezy-weather/blob/main/docs/SOURCES.md)
- Nominatim public server ([policy](https://operations.osmfoundation.org/policies/nominatim/)): maximum 1 request per second **across all users of the app combined**, an identifying User-Agent, visible OSM credit, no auto-complete, and the app must be able to switch the service off without a software update. Periodic app requests are strongly discouraged. The policy also asks that anyone suggesting it via an LLM link the policy and explain these limits. The endpoint is `https://nominatim.openstreetmap.org/reverse?lat=&lon=&format=jsonv2` — [NominatimApi.kt](https://github.com/breezy-weather/breezy-weather/blob/main/app/src/main/kotlin/org/breezyweather/sources/nominatim/NominatimApi.kt)
- Photon (photon.komoot.io) supports search-as-you-type and reverse, but the demo server is only for projects with "very occasional searches", with no availability guarantee — [Photon README](https://github.com/komoot/photon)
- Breezy Weather also offers Android's own geocoder as an address source — [SOURCES.md](https://github.com/breezy-weather/breezy-weather/blob/main/docs/SOURCES.md)

### Inferences
- Simplest offline option: when the user taps "use my location", show "Current location", and if a saved place is within about 10 km use its name.

### Gaps
- Android's geocoder needs a backend on the device. Devices without Google services may have none, so treat it as optional. (Not verified in this research.)

## Severe weather alerts without a key

### Takeaway
FPAS is the only single keyless source found that covers many countries and takes a location directly. It is still young, so treat it as best effort. MeteoAlarm is harder: feeds are per country and need region matching.

### Cited Findings
**FPAS (KDE), recommended**
- Aggregates official CAP alerts from more than 200 sources and is actively monitored — [KDE blog, Nov 2025](https://planet.kde.org/volker-krause-2025-11-01-cap-implementation-workshop-2025)
- `GET https://alerts.kde.org/alert/area?min_lat=&max_lat=&min_lon=&max_lon=` returns a JSON list of ids — [FpasJsonApi.kt](https://github.com/breezy-weather/breezy-weather/blob/main/app/src/main/kotlin/org/breezyweather/sources/fpas/FpasJsonApi.kt). `GET /alert/{uuid}` returns CAP XML — [FpasXmlApi.kt](https://github.com/breezy-weather/breezy-weather/blob/main/app/src/main/kotlin/org/breezyweather/sources/fpas/FpasXmlApi.kt)
- Breezy Weather queries a box of ±0.001° and then drops `msgType=Cancel`, categories other than `Met`, `urgency=Past`, and alerts whose polygon does not contain the point. It lets users change the server address — [FpasService.kt](https://github.com/breezy-weather/breezy-weather/blob/main/app/src/main/kotlin/org/breezyweather/sources/fpas/FpasService.kt)
- Breezy Weather's docs describe it as "currently in early testing" — [SOURCES.md](https://github.com/breezy-weather/breezy-weather/blob/main/docs/SOURCES.md)

**Others**
- MeteoAlarm: the public Atom feeds on feeds.meteoalarm.org need no token. The EDR, MQTT and Metadata APIs do — [meteoalarm on PyPI](https://pypi.org/project/meteoalarm/). Feed pattern: `https://feeds.meteoalarm.org/feeds/meteoalarm-legacy-atom-{country}`, matched by country plus province name — [meteoalert-api](https://github.com/rolfberkenbosch/meteoalert-api). Content is described as CC BY 4.0 by that library's docs — [readthedocs](https://meteoalarm.readthedocs.io/en/latest/warnings.html)
- Germany: Bright Sky `https://api.brightsky.dev/alerts?lat=&lon=` takes a point — [BrightSkyApi.kt](https://github.com/breezy-weather/breezy-weather/blob/main/app/src/main/kotlin/org/breezyweather/sources/brightsky/BrightSkyApi.kt)
- US: api.weather.gov needs a User-Agent but no key. Data is free for any use, rate limits are unpublished, and the page says the User-Agent will be replaced by an API key in future — [NWS API docs](https://www.weather.gov/documentation/services-web-api)
- Nordic: MET Norway MetAlerts 2.0 (`https://api.met.no/weatherapi/metalerts/2.0/`), Norwegian warnings. Poll no more than every 10 minutes for notifications — [MET terms](https://api.met.no/doc/TermsOfService)
- WMO Severe Weather Information Centre covers more than 130 countries and territories and Breezy Weather uses it as an alert source — [SOURCES.md](https://github.com/breezy-weather/breezy-weather/blob/main/docs/SOURCES.md)

### Inferences
- An empty answer or a failure must not read as "no danger". Show nothing when empty, and "Warnings unavailable" on failure.
- Put alerts behind a small interface so a national source can be added later. CAP XML parsing is the main cost.

### Gaps
- FPAS terms of service exist on the KDE GitLab but could not be opened from here. Read them, and ask the maintainers whether a new client is welcome, before release.
- FPAS rate limits and uptime unknown.
- MeteoAlarm's own redistribution terms were not found on a primary page.
- NWS point query (`/alerts/active?point=lat,lon`) is commonly known but was not confirmed on the page read.

## Alternatives for forecast and air quality

### Takeaway
None beats Open-Meteo on "no key + worldwide + everything". The real gap is **measured** air values, and the good station sources need a key.

### Cited Findings
| Source | Key? | Better at | Problem |
|---|---|---|---|
| MET Norway (api.met.no) | No | Strong independent second forecast source, CC BY 4.0 | Needs identifying User-Agent with contact, max 4 decimals (else 403), honour `Expires` and `If-Modified-Since`, under 20 requests/s per application in total ([terms](https://api.met.no/doc/TermsOfService)) |
| Bright Sky (DWD) | No | Real station observations and radar, open source | DWD data, so mainly Germany ([README](https://github.com/jdemaeyer/brightsky)) |
| OpenWeather | Yes | Common commercial API | F-Droid marks apps using it NonFreeNet ([example](https://gitlab.com/fdroid/fdroiddata/-/blob/master/metadata/org.woheller69.weather.yml)) |
| WAQI / aqicn | Yes | Station readings worldwide | No redistribution as cached or archived data, no paid apps, mandatory credit, non-profits must email first ([terms](https://aqicn.org/api/tos)) |
| OpenAQ v3 | Yes, limits are per user key | Open measured data | 60 requests a minute, 2,000 an hour ([limits](https://docs.openaq.org/using-the-api/rate-limits)) |
| Sensor.Community | Yes (tried in December 2026) | Dense citizen PM sensors: about 150 outdoor ones within 5 km of the centre of Sofia | Hobby sensors, some send 999.9; contents under DbCL 1.0; CSV archive published daily ([wiki](https://github.com/opendata-stuttgart/meta/wiki/APIs)) |

### Inferences
- MET Norway is the best fallback if Open-Meteo is down, but a second forecast source conflicts with KISS. Leave it out of version 1.
- Bundling one shared WAQI or OpenAQ key in an open source app would expose it and share one quota among all users. Offer neither in version 1.
- Since 0.3.0 both WAQI (with the user's own token) and Sensor.Community (without) can be chosen; [design.md](../design.md#where-the-numbers-come-from) says how.
- Air Matters-style "nearest station" readings are therefore not reachable keylessly worldwide. Say "modelled" in the interface.

### Gaps
- EEA download services were not researched in depth. No finding on whether they suit a per-location live lookup.
- Sensor.Community live API limits were not found.

## Rain radar tiles

### Takeaway
Leave radar out of version 1. RainViewer's free tier was cut sharply on 1 January 2026.

### Cited Findings
- Since 1 January 2026: no nowcast, no satellite, only the Universal Blue colours, maximum zoom 7, 100 requests per IP per minute. What remains is 2 hours of past radar at 10-minute steps, for personal and educational use — [RainViewer transition FAQ](https://rainviewer.com/api/transition-faq.html)
- Conflict: RainViewer's [main API page](https://www.rainviewer.com/api.html) still mentions nowcast frames and colour variants. The dated transition page is more specific, and an independent project confirms the cuts as of October 2026 — [LibreWXR README](https://github.com/JoshuaKimsey/LibreWXR)
- LibreWXR is a self-hostable AGPL replacement with 60-minute nowcast and zoom 12. It also runs a public server, api.librewxr.net, under CC BY 4.0 — [LibreWXR README](https://github.com/JoshuaKimsey/LibreWXR)

### Inferences
- Radar also needs base map tiles, a second service with its own policy. `minutely_15` precipitation as a small bar chart gives most of the value in both terminal and phone.
- If radar is added later, LibreWXR fits an open source app better than RainViewer.

### Gaps
- LibreWXR public server capacity and long-term reliability are unknown.

## F-Droid anti-features

### Takeaway
Expect `TetheredNet` if the Open-Meteo address is hard-coded. A simple setting for the server address should avoid it.

### Cited Findings
- `TetheredNet`: apps that depend entirely on a service that is impossible or not easy to replace. It "would not be applied if there is a simple configuration option that allows pointing the app to a running instance of an alternative, publicly available, self-hostable server solution" — [F-Droid Anti-Features](https://f-droid.org/docs/Anti-Features/)
- `NonFreeNet`: apps that promote or depend entirely on a proprietary network service — [same page](https://f-droid.org/docs/Anti-Features/)
- `Tracking`: reporting activity without permission or by default, for example crash reports or update checks — [same page](https://f-droid.org/docs/Anti-Features/)
- Precedent with the flag: omWeather has `TetheredNet`, "Weather/Geocoding data is provided by Open-Meteo.com" — [fdroiddata](https://gitlab.com/fdroid/fdroiddata/-/blob/master/metadata/org.woheller69.omweather.yml)
- Precedent without: Breezy Weather's [metadata](https://gitlab.com/fdroid/fdroiddata/-/blob/master/metadata/org.breezyweather.yml) lists no anti-features. It lets users change the forecast, air quality and geocoding addresses — [OpenMeteoService.kt](https://github.com/breezy-weather/breezy-weather/blob/main/app/src/main/kotlin/org/breezyweather/sources/openmeteo/OpenMeteoService.kt)
- Older inconsistency: some versions of solXpect by the same author as omWeather were marked `NonFreeNet` — [fdroiddata](https://gitlab.com/fdroid/fdroiddata/-/blob/master/metadata/org.woheller69.solxpect.yml)

### Inferences
- Put the server address under one "Advanced" item, blank by default. It keeps the menu small and meets the exemption.
- Use the Android location service directly, not Google's fused location library, which is non-free.
- In a personally run F-Droid repository the owner sets these labels. The rules bind only for the official repository, but labelling honestly is still good practice.

### Gaps
- Final labelling is an F-Droid reviewer decision. Breezy Weather having no flag may also reflect its many alternative sources.
