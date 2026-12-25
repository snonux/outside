# Air pollution, pollen and UV: features and exact numbers

Checked 2026-12-25. **[UNVERIFIED]** marks a number or statement not confirmed from an official source. Many pages were read through a summarising fetch tool, so text is paraphrased unless in quotation marks. The Open-Meteo source code was read directly.

## 1. What do Air Matters and its rivals offer?

### Takeaway
Air Matters covers a lot (stations, pollen, alerts, widgets, purifier control), but its Android version carries ads and is rated far lower than the iOS one. The visible complaints, across all apps, are about data that does not match local reality, broken widgets, and ad trackers. An ad-free, tracker-free app that is honest about its data source has a clear opening.

### Cited Findings

**Air Matters**
- Real-time air quality for 180+ countries from nearby stations; pollen data and forecasts; pollution and pollen alerts; Philips purifier and Laser Egg indoor monitor support; ad-supported on Android — [AppFollow Android listing](https://apps.appfollow.io/android/air-matters/com.freshideas.airindex?country=mk)
- AQI standards: the Android listing on RuStore names US, China, Netherlands, EU, UK and India; it limits pollen to US, Germany, Austria and Switzerland — [RuStore](https://www.rustore.ru/catalog/app/com.freshideas.airindex). The iOS listing names only US, China, UK and India, and says pollen covers "US and Europe" — [App Store](https://apps.apple.com/us/app/-/id477700080)
- iOS extras: widgets, Apple Watch complications, iMessage extension. PurpleAir and sensor.community sensors were added in 2020 — [App Store](https://apps.apple.com/us/app/-/id477700080)
- Free versus paid, Android: an optional yearly subscription of US$0.99 removes ads (price varies by country). No other paid feature is listed — [AppFollow](https://apps.appfollow.io/android/air-matters/com.freshideas.airindex?country=mk)
- Free versus paid, iOS: one purchase, "Air Matters Premium", US$4.99 — [App Store](https://apps.apple.com/us/app/-/id477700080)
- Ratings: Android 2.6 from 4,624 ratings, on a third-party tracker — [AppFollow](https://apps.appfollow.io/android/air-matters/com.freshideas.airindex?country=mk); iOS 4.6 from about 2.5K — [App Store](https://apps.apple.com/us/app/-/id477700080)
- Praise (iOS reviews): per-pollutant detail, watch complication, widgets, low battery use, help with daily decisions for children with respiratory problems and allergies — [App Store](https://apps.apple.com/us/app/-/id477700080)
- Criticism (iOS reviews): pollen numbers did not match local counts in Atlanta and the method is unexplained (2025); Beijing readings seemed too high (2019) — [App Store](https://apps.apple.com/us/app/-/id477700080)
- Privacy label: device ID and advertising data used for third-party advertising; precise location used for "other purposes" — [App Store](https://apps.apple.com/us/app/-/id477700080)

**IQAir AirVisual**
- 500,000+ locations, 7-day pollution and weather forecast, 2D/3D maps, advice for sensitive groups, wildfire alerts, 3-day pollen, six pollutants, city rankings, news, device control. 4.8 stars, about 345K reviews, 5M+ downloads — [Google Play](https://play.google.com/store/apps/details?id=com.airvisual)
- The reviews shown complain about widgets: "No data available", black or frozen widgets, unit flipping — [Google Play](https://play.google.com/store/apps/details?id=com.airvisual)

**Plume Labs**
- NO2, PM2.5, PM10, O3; 72-hour forecast; street-level maps in big cities; 7AM and 7PM reports; peak alerts; free. Last iOS version is 3.3.4 of May 2022. Reviews criticise a redesign and ad trackers — [App Store](https://apps.apple.com/us/app/id950289243?mt=8)
- Bought by AccuWeather in January 2022 — [TechCrunch](https://techcrunch.com/2022/01/24/accuweather-acquires-air-pollution-startup-plume-labs)

**European Air Quality Index app (EEA)**
- 3,500+ stations, forecasts, health advice, station and modelled maps, favourites, colour-blind mode, no ads, no usage tracking, free. 2.7 stars, but from only 3 US ratings — [App Store](https://apps.apple.com/us/app/-/id1566371648)
- One user reported almost no reporting stations in Italy. The EEA replied that countries decide on stations and pointed to the modelled map — [App Store](https://apps.apple.com/us/app/-/id1566371648)

### Inferences
- A model source such as CAMS gives a value everywhere, which avoids the "no station near me" complaint, at the cost of street-level accuracy.
- Widgets are valued and also a common failure. One small widget that shows its data age is better than several fragile ones.
- Plume appears unmaintained on iOS. That is an inference from the version date, not an announcement.

### Gaps
- The Google Play page of Air Matters was not read, so no Android review text was found. The cause of the 2.6 rating is unknown.
- Air Matters forecast length and map details were not stated in the listings read.
- Current Android status of Plume was not checked.

## 2. What are the exact index tables?

### Takeaway
Use the European AQI as default. The EEA revised its bands to follow WHO 2021, all from hourly values, and **Open-Meteo's current code implements exactly the revised bands**. So the app can use the `european_aqi*` fields directly and needs no band table for calculation.

### Cited Findings

**European AQI, current bands, µg/m³, hourly values for all five pollutants** — [EEA](https://airindex.eea.europa.eu/AQI/index.html)

| Pollutant | Good | Fair | Moderate | Poor | Very poor | Extremely poor |
|---|---|---|---|---|---|---|
| PM2.5 | 0–5 | 6–15 | 16–50 | 51–90 | 91–140 | >140 |
| PM10 | 0–15 | 16–45 | 46–120 | 121–195 | 196–270 | >270 |
| NO2 | 0–10 | 11–25 | 26–60 | 61–100 | 101–150 | >150 |
| O3 | 0–60 | 61–100 | 101–120 | 121–160 | 161–180 | >180 |
| SO2 | 0–20 | 21–40 | 41–125 | 126–190 | 191–275 | >275 |

- CO is not part of the European index. The overall band is the worst pollutant band — [EEA](https://airindex.eea.europa.eu/AQI/index.html)
- The first two bands follow WHO 2021, except SO2, which uses the EU directive limit — [EEA](https://airindex.eea.europa.eu/AQI/index.html)
- The revision report (ETC HE 2024/17, page dated 3 July 2025) says PM formerly used running 24-hour means and now uses hourly values. Health messages did not change — [ETC HE](https://www.eionet.europa.eu/etcs/etc-he/products/etc-he-products/etc-he-reports/etc-he-report-2024-17-eeas-revision-of-the-european-air-quality-index-bands)

**What Open-Meteo implements** (commit `6bf4270`, 24 Dec 2026)
- Thresholds: NO2 0/10/25/60/100/150; O3 0/60/100/120/160/180; SO2 0/20/40/125/190/275; PM2.5 0/5/15/50/90/140; PM10 0/15/45/120/195/270. These equal the EEA table. The code cites ETC HE 2024/17 — [AirQuality.swift](https://github.com/open-meteo/open-meteo/blob/main/Sources/App/Helper/AirQuality.swift)
- Each band spans 20 index points with linear interpolation, and values above 100 are extrapolated without a cap. The EEA publishes bands only, so the 0–100+ number is Open-Meteo's own scale — [AirQuality.swift](https://github.com/open-meteo/open-meteo/blob/main/Sources/App/Helper/AirQuality.swift)
- Labels: 0–20 good, 20–40 fair, 40–60 moderate, 60–80 poor, 80–100 very poor, over 100 extremely poor. `european_aqi` is the maximum of the pollutant indices — [Open-Meteo docs](https://open-meteo.com/en/docs/air-quality-api)
- European indices use raw hourly values, not running means — [VariableHourly.swift](https://github.com/open-meteo/open-meteo/blob/main/Sources/App/Controllers/VariableHourly.swift)

**US EPA AQI, including the May 2024 PM2.5 change** — [40 CFR 58 App. G](https://www.law.cornell.edu/cfr/text/40/appendix-G_to_part_58)

| AQI | Category | PM2.5 24h µg/m³ | PM10 24h µg/m³ | O3 8h ppm | O3 1h ppm | NO2 1h ppb | SO2 1h ppb | CO 8h ppm |
|---|---|---|---|---|---|---|---|---|
| 0–50 | Good | 0.0–9.0 | 0–54 | 0.000–0.054 | – | 0–53 | 0–35 | 0.0–4.4 |
| 51–100 | Moderate | 9.1–35.4 | 55–154 | 0.055–0.070 | – | 54–100 | 36–75 | 4.5–9.4 |
| 101–150 | Unhealthy for Sensitive Groups | 35.5–55.4 | 155–254 | 0.071–0.085 | 0.125–0.164 | 101–360 | 76–185 | 9.5–12.4 |
| 151–200 | Unhealthy | 55.5–125.4 | 255–354 | 0.086–0.105 | 0.165–0.204 | 361–649 | 186–304* | 12.5–15.4 |
| 201–300 | Very Unhealthy | 125.5–225.4 | 355–424 | 0.106–0.200 | 0.205–0.404 | 650–1249 | 305–604* | 15.5–30.4 |
| 301+ | Hazardous | 225.5+ | 425+ | use 1h | 0.405+ | 1250+ | 605+* | 30.5+ |

- *SO2 at AQI 200 and above uses 24-hour values. Points for AQI 500: PM2.5 325.4, PM10 604, O3 1h 0.604 ppm, NO2 2049 ppb, SO2 1004 ppb, CO 50.4 ppm — [40 CFR 58 App. G](https://www.law.cornell.edu/cfr/text/40/appendix-G_to_part_58)
- Truncate first: O3 to 3 decimals (ppm), PM2.5 and CO to 1, PM10/SO2/NO2 to integer. Then I = (Ihi−Ilo)/(BPhi−BPlo) × (C−BPlo) + Ilo, rounded. Report the highest — [40 CFR 58 App. G](https://www.law.cornell.edu/cfr/text/40/appendix-G_to_part_58)
- The EPA guidance document now has a May 2026 edition (EPA-403/B-26-003), after the May 2024 one — [EPA/AirNow PDF](https://document.airnow.gov/technical-assistance-document-for-the-reporting-of-daily-air-quailty.pdf)
- AirNow colours: #00E400, #FFFF00, #FF7E00, #FF0000, #8F3F97, #7E0023. ColorVision Assist set: #9EFF91, #FFC905, #FF8205, #F02200, #890997, #640015 — [EPA/AirNow PDF](https://document.airnow.gov/technical-assistance-document-for-the-reporting-of-daily-air-quailty.pdf)
- PM NowCast: over 12 hours, weight w = 1 − (max−min)/max, limited to 0.5–1; result = Σ(wⁱ·Cᵢ)/Σ(wⁱ), i = hours ago. At least 2 of the last 3 hours must be valid — [EPA/AirNow PDF](https://document.airnow.gov/technical-assistance-document-for-the-reporting-of-daily-air-quailty.pdf)
- Open-Meteo's US AQI uses the 2024 PM2.5 breakpoints with plain running means (24h PM, 8h O3 and CO), not NowCast. It converts µg/m³ to ppb with NO2 ÷1.88, O3 ÷1.96, SO2 ÷2.62, and CO to ppm with ÷1.15÷1000 — [AirQuality.swift](https://github.com/open-meteo/open-meteo/blob/main/Sources/App/Helper/AirQuality.swift), [VariableHourly.swift](https://github.com/open-meteo/open-meteo/blob/main/Sources/App/Controllers/VariableHourly.swift)

**WHO 2021 guideline levels** — AQG column: [Swiss TPH, reproducing the WHO table](https://www.swisstph.ch/fileadmin/user_upload/SwissTPH/Institute/Ludok/Aktuelle_Berichte/WHO2021_AQGpressInformation_EN.pdf); interim targets: [AirClim](https://www.airclim.org/who-air-quality-guidelines)

| Pollutant | Averaging | Guideline | Interim targets 1→4 |
|---|---|---|---|
| PM2.5 µg/m³ | annual | 5 | 35, 25, 15, 10 |
| PM2.5 | 24h | 15 | 75, 50, 37.5, 25 |
| PM10 µg/m³ | annual | 15 | 70, 50, 30, 20 |
| PM10 | 24h | 45 | 150, 100, 75, 50 |
| O3 µg/m³ | peak season | 60 | 100, 70 |
| O3 | 8h | 100 | 160, 120 |
| NO2 µg/m³ | annual | 10 | 40, 30, 20 |
| NO2 | 24h | 25 | 120, 50 |
| SO2 µg/m³ | 24h | 40 | 125, 50 |
| CO **mg/m³** | 24h | 4 | 7 |

- 24h and 8h values are 99th percentiles, so about 3–4 exceedance days a year are allowed. Peak season is the average of daily maximum 8h means over the six highest consecutive months — [Swiss TPH](https://www.swisstph.ch/fileadmin/user_upload/SwissTPH/Institute/Ludok/Aktuelle_Berichte/WHO2021_AQGpressInformation_EN.pdf)
- Source conflict: AirClim prints 50 as the SO2 guideline. Swiss TPH prints 40, which also matches the EEA's "Fair" limit. Use 40.

### Inferences
- Treat band limits as inclusive upper bounds: PM2.5 of 5.0 is index 20, still Good; 5.1 is Fair.
- Do not compare one hourly value with a WHO 24h guideline. Use a 24h mean, or leave the comparison out.
- Open-Meteo's US number can differ from AirNow, especially when smoke changes fast, because it uses neither NowCast nor truncation.
- Older code and blog posts still carry the pre-revision European bands. Do not copy tables from them.
- CO from Open-Meteo is in µg/m³. Divide by 1000 to compare with WHO mg/m³.

### Gaps
- WHO's own site shows the table only as an image, and the NCBI copy was blocked. WHO numbers therefore come from two secondary copies.
- The interim targets rest on AirClim alone, a page with one apparent error (above): treat as **[UNVERIFIED]**.
- WHO also keeps older short-period values: NO2 1h 200 µg/m³; SO2 10 min 500 µg/m³; CO 8h 10, 1h 35, 15 min 100 mg/m³ **[UNVERIFIED, from memory]**.
- No official European band colour codes were found.
- The date when the EEA site switched to the new bands was not found.

## 3. What is the official health advice per band?

### Takeaway
The EEA messages are one line each and ready to use. Show the general line, plus the sensitive line if the user turned on "I'm sensitive".

### Cited Findings

**EEA messages** (quoted where in quotation marks) — [EEA](https://airindex.eea.europa.eu/AQI/index.html)

| Band | General population | Sensitive populations |
|---|---|---|
| Good | Usual outdoor activities (paraphrase) | Same |
| Fair | Usual outdoor activities (paraphrase) | Same |
| Moderate | "Enjoy your usual outdoor activities" | "Consider reducing intense outdoor activities, if you experience symptoms." |
| Poor | "Consider reducing intense activities outdoors, if you experience symptoms such as sore eyes, a cough or sore throat" | "Consider reducing physical activities, particularly outdoors, especially if you experience symptoms." |
| Very poor | Same as Poor | "Reduce physical activities, particularly outdoors, especially if you experience symptoms." |
| Extremely poor | "Reduce physical activities outdoors." | "Avoid physical activities outdoors." |

- EEA sensitive groups: adults and children with respiratory problems, and adults with heart conditions — [EEA](https://airindex.eea.europa.eu/AQI/index.html)

**US EPA, paraphrased** — [EPA/AirNow PDF](https://document.airnow.gov/technical-assistance-document-for-the-reporting-of-daily-air-quailty.pdf)

| Band | Everyone | Sensitive groups |
|---|---|---|
| Good | Good day to be active outside | Same |
| Moderate | Fine | Unusually sensitive people: shorter, lighter activity; watch symptoms |
| Unhealthy for Sensitive Groups | Fine (inferred: no advice listed) | Shorter, lighter activity, more breaks; follow asthma plan |
| Unhealthy | Reduce intense activity | Avoid long or intense activity; consider moving indoors |
| Very Unhealthy | Limit exertion; consider indoors | Avoid outdoor physical activity |
| Hazardous | Avoid outdoor physical activity | Stay indoors |

- Sensitive groups by pollutant: O3: lung disease, children and teens, older adults, people active outdoors. PM: heart or lung disease, older adults, children and teens. NO2: lung disease, children and teens, older adults. SO2: asthma, children and teens, older adults. CO: heart disease — [EPA/AirNow PDF](https://document.airnow.gov/technical-assistance-document-for-the-reporting-of-daily-air-quailty.pdf)
- EPA warns that staying in with windows closed can be dangerous in extreme heat without air conditioning — [EPA/AirNow PDF](https://document.airnow.gov/technical-assistance-document-for-the-reporting-of-daily-air-quailty.pdf)

### Inferences
- Never mix one index with the other's advice. European "Moderate" and US "Moderate" cover different concentrations.
- "Air is fine, but close the windows" and similar rules need a heat check, given EPA's warning.

### Gaps
- Exact wording of the EEA Good and Fair messages, and of the EPA statements (PDF pages 8–12), should be copied from the originals before release.

## 4. What should be shown, and how honestly?

### Takeaway
Show one band word, one number and the main pollutant. Put the five pollutant values one level down. Label it as a model estimate for the area, not a measurement at the user's street.

### Cited Findings

**Pollutants and data honesty**
- Open-Meteo air data comes from CAMS models. Europe: 0.1° (about 11 km), hourly, 4-day forecast, updated every 24 h. Global: 0.4° (about 45 km), 3-hourly, 5 days, updated every 12 h. The two domains are not coupled and can disagree — [Open-Meteo docs](https://open-meteo.com/en/docs/air-quality-api)
- Clear attribution to the CAMS ENSEMBLE data provider and a reference to Open-Meteo are required — [Open-Meteo docs](https://open-meteo.com/en/docs/air-quality-api)
- The EEA itself mixes both: unverified hourly station data, gaps filled from CAMS, and a separate 1 km modelled layer. Stations with too few pollutants are shown semi-transparent — [EEA](https://airindex.eea.europa.eu/AQI/index.html)

**Pollen**
- Open-Meteo offers alder, birch, grass, mugwort, olive and ragweed in grains/m³: Europe only, in season only, 4-day forecast — [Open-Meteo docs](https://open-meteo.com/en/docs/air-quality-api)
- MeteoSwiss classes, **daily mean**, pollen/m³ — [MeteoSwiss](https://www.meteoswiss.admin.ch/dam/jcr:43b4f361-8bc1-4af7-a232-c126de0f2f80/Belastungsklassen-der-allergenen-Pollenarten_E.pdf)

| Type | Low | Moderate | High | Very high |
|---|---|---|---|---|
| Alder | 1–10 | 11–69 | 70–249 | ≥250 |
| Birch | 1–10 | 11–69 | 70–299 | ≥300 |
| Grass | 1–19 | 20–49 | 50–149 | ≥150 |
| Mugwort | 1–5 | 6–14 | 15–49 | ≥50 |
| Ragweed | 1–5 | 6–10 | 11–39 | ≥40 |
| Hazel (not in Open-Meteo) | 1–10 | 11–69 | 70–249 | ≥250 |
| Ash (not in Open-Meteo) | 1–10 | 11–99 | 100–349 | ≥350 |

- At low levels only the most sensitive people have symptoms — [MeteoSwiss](https://www.meteoswiss.admin.ch/dam/jcr:43b4f361-8bc1-4af7-a232-c126de0f2f80/Belastungsklassen-der-allergenen-Pollenarten_E.pdf)

**UV index**

| UVI | Band | Advice |
|---|---|---|
| 0–2 | Low | No protection needed |
| 3–5 | Moderate | Midday shade, shirt, hat, sunscreen |
| 6–7 | High | Same as Moderate |
| 8–10 | Very high | Avoid midday sun; shade, shirt, hat and sunscreen are a must |
| 11+ | Extreme | Same as Very high |

- Five band names and limits — [Environment Canada](https://www.canada.ca/en/environment-climate-change/services/weather-health/uv-index-sun-safety/how-to-use.html). WHO advice comes in three steps: 0–2, 3–7, 8+ — [WHO](https://www.who.int/news-room/q-a-detail/radiation-the-ultraviolet-(uv)-index)
- Snow can nearly double UV — [Environment Canada](https://www.canada.ca/en/environment-climate-change/services/weather-health/uv-index-sun-safety/how-to-use.html)
- Open-Meteo gives `uv_index` (with cloud) and `uv_index_clear_sky` — [Open-Meteo docs](https://open-meteo.com/en/docs/air-quality-api)

### Inferences
- Main pollutant = the highest of the five `european_aqi_*` sub-indices at that hour, never the highest µg/m³. Example: "Fair · 34 · mainly ozone". Omit it when the band is Good.
- Suggested label: "Model estimate for your area (about 11 km), CAMS". Near a busy road, real NO2 can be higher.
- Average Open-Meteo's hourly pollen over the day before applying the MeteoSwiss classes. Hourly peaks would overstate the class.
- Outside Europe or season, hide pollen instead of showing 0. A null is "no data", not "no pollen".
- Show one pollen line: the type with the highest class. Round UV to an integer before choosing the band.
- Pair colour with the band word always, which also suits the terminal.

### Gaps
- No official olive pollen classes were found: show the raw value or no class.
- National pollen classes differ. The MeteoSwiss set was the only one checked, and no single Europe-wide official set was found.

## 5. Is there a useful single recommendation, with evidence?

### Takeaway
Yes, if it is modest: "best time outside today", chosen as the cleanest daytime hours. The evidence supports shifting time and place and keeping people active. It does not support scaring healthy people off exercise at ordinary European levels.

### Cited Findings
- A UK government working paper concludes that for most people the long-term benefits of activity outweigh the short-term pollution risk, and that people should not be discouraged from exercising. It suggests adjusting route and timing. At-risk people should adapt intensity and watch symptoms — [GOV.UK working paper 4](https://gov.uk/government/publications/advice-given-to-the-air-quality-information-system-aqis-review-steering-group/working-paper-4-physical-activity-and-exposure-to-air-pollution)
- The strongest evidence of harm during exercise is for ozone (34 of 53 trials in one review); other pollutants were uncertain — [GOV.UK working paper 4](https://gov.uk/government/publications/advice-given-to-the-air-quality-information-system-aqis-review-steering-group/working-paper-4-physical-activity-and-exposure-to-air-pollution)
- An EPA review found 9 of 16 studies showed temporary effects, mostly on lung function. Healthy people can generally exercise in moderate pollution; people with heart or lung disease may be affected even when walking — [EPA](https://epa.gov/sciencematters/should-you-exercise-outside-air-pollution)
- Modelling: at a city-average PM2.5 of 22 µg/m³, the extra benefit of cycling peaked only after about 7 hours a day. All 30 health impact studies reviewed found net benefit, but most were from high-income countries — [Tainio et al. 2021](https://pmc.ncbi.nlm.nih.gov/articles/PMC7816214)
- Alerts do change behaviour: cycling in Sydney fell 14–35% after air quality alerts — [Tainio et al. 2021](https://pmc.ncbi.nlm.nih.gov/articles/PMC7816214)
- UK public advice: check the forecast before outdoor activity, use low-traffic routes, ventilate when cooking — [UK check-air-quality service](https://check-air-quality.service.gov.uk/location/ng25ld/actions-reduce-exposure)
- EPA suggests planning outdoor activity in the morning when ozone is raised — [EPA/AirNow PDF](https://document.airnow.gov/technical-assistance-document-for-the-reporting-of-daily-air-quailty.pdf)

### Inferences
- Suggested rule (a design choice, not an official standard): among daylight hours without rain, storm or extreme heat, pick the 2–3 hour window with the lowest `european_aqi`. Say "any time is fine" when all hours are Good or Fair.
- From Poor upward, show the EEA sentence instead of an invented one.
- Over-alerting could do harm by cutting healthy activity. Keep alerts off by default, with one threshold (default Poor, or Moderate for sensitive users).
- "Open the windows" has weaker support. If offered, phrase it as "outdoor air is cleanest around 14–16 h", not as a health claim. Cooking can call for ventilation whatever the outdoor index says.

### Gaps
- No official outdoor index threshold for opening or closing windows was found.
- No evidence was found that a combined "go outside" score improves health.

## 6. What should a minimal app include?

### Takeaway
One line of air on the main screen, details one step away, no settings beyond index choice and sensitivity.

### Cited Findings
- The features weighed below are those found in the products above: [Air Matters](https://apps.apple.com/us/app/-/id477700080), [AirVisual](https://play.google.com/store/apps/details?id=com.airvisual), [EEA app](https://apps.apple.com/us/app/-/id1566371648), [Plume](https://apps.apple.com/us/app/id950289243?mt=8). The ranking itself is judgement.

### Inferences

**Must have (ranked)**
1. Current European AQI: band word, number, colour, main pollutant.
2. One line of official advice.
3. Hourly air forecast for today and the next days, on the same time axis as the weather.
4. "Cleanest hours today" line.
5. UV index with band; protection hint from 3 upward.
6. Pollen line: highest type and class, hidden when there is no data.
7. Source, "model estimate" label and data age.
8. Detail view: the five pollutants with value and band.

**Nice to have (ranked)**
1. "I'm sensitive" switch that changes the advice line and alert threshold.
2. US AQI as the only alternative index.
3. One opt-in alert.
4. One small widget with data age.
5. Choice of which pollen types matter to the user.
6. Nearest station reading next to the model value.

**Leave out**
- Maps, city rankings, news, purifier and sensor control, accounts, ads and trackers.
- Six or more AQI standards; a home-made health score.
- CO in the main view (not in the European index), WHO comparison badges, cigarette equivalents.
- Long history charts.

### Gaps
- No user research was found on which of these features people use most. The ranking rests on reviews and the simplicity goal.
