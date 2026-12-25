# Weather features for a simple Android app and terminal TUI (as of 25 Dec 2026)

Method note: pages were read through a summarising fetch tool, so wording is paraphrased unless in quotation marks. About 29 searches/fetches were used, more than the 15 requested. Items under "Inferences" are the researcher's judgement, not sourced fact.

## What do users look at most?

### Takeaway
Temperature first, precipitation second, then a clear drop to humidity, wind, feels-like and radar. The best evidence is US-only surveys of what people say they look at; no in-app usage telemetry was found.

### Cited Findings
- YouGov (1,000 US adults, 14-20 April 2023, margin about 3%). Information people look for: temperature 75%, precipitation 60%, humidity 37%, wind 37%, feels-like 35%, air quality index 22%, visibility 18%. — [YouGov](https://yougov.com/en-us/articles/45672-how-and-where-americans-get-information-weather)
- Radar maps are polarising: 36% always/usually look, 35% sometimes, 26% rarely or never. — [YouGov](https://yougov.com/en-us/articles/45672-how-and-where-americans-get-information-weather)
- 60% check the forecast at least daily, 20% several times a day. 53% use weather apps, the top source. — [YouGov](https://yougov.com/en-us/articles/45672-how-and-where-americans-get-information-weather)
- Larger repeat survey (1,202 US adults, May 2022, vs 1,520 in 2006): high temperature was rated the most important attribute in 2022; precipitation timing was top in 2006. Use averaged about 118 forecasts per person per month. — [AMS CoFU2 report](https://ametsoc.org/sites/ams/assets/File/policy/CoFU2_JKL_2024.pdf)
- Same report: confidence falls with lead time, but confidence in forecasts 3+ days ahead has risen since 2006. — [AMS CoFU2 report](https://ametsoc.org/sites/ams/assets/File/policy/CoFU2_JKL_2024.pdf)
- A 2024 weather-app survey found only low to moderate confidence in forecasts beyond 10 days; perceived accuracy and consistency correlate with trust. — [Vaughn et al., NOAA repository](https://repository.library.noaa.gov/view/noaa/61161)

### Inferences
- The first screen should answer: how warm is it, will it rain and when, what are the next days like. Wind, humidity and feels-like fit one secondary line.
- Cap the forecast at 7 days, 10 at most. A 14-16 day view adds length where confidence is weakest.
- The 22% for air quality is general US interest. This user explicitly wants air quality, so it belongs on the first screen as one compact line.

### Gaps
- No measured in-app usage data found. No data on UV or alert-viewing share, and no European survey.
- A 300-student app-feature survey exists, but its [abstract](https://studio.m-anage.com/ams/97Annual/webprogram/Paper310547.html) gives no feature results and the related thesis PDF was blocked.

## What do praised apps do well, and what are they criticised for?

### Takeaway
Dark Sky is the recurring model: most important thing first, detail on demand, bars instead of number tables. Among open-source apps, Breezy Weather is the full-featured pole and Bura the minimal pole.

### Cited Findings
- **Dark Sky**, techniques: starts at "now"; temperature range bars drawn on a shared scale so days compare at a glance; rain as light/medium/heavy rather than falsely precise amounts; arrows for wind instead of "NW"; emphasis shifts to whatever matters now, such as an approaching storm. — [Nightingale](https://nightingaledvs.com/dark-sky-weather-data-viz/)
- **Apple Weather**, criticised there by former Dark Sky users for less efficient presentation and vague precipitation information. — [Nightingale](https://nightingaledvs.com/dark-sky-weather-data-viz/) Yet 75% of TidBITS poll respondents use it, often beside another app. — [TidBITS, 2023](https://tidbits.com/2023/09/11/do-you-use-it-apples-weather-leads-a-wide-array-of-popular-alternatives/) (self-selected Apple-focused readers; the Nightingale description may predate later Apple redesigns)
- **Windy**: one user calls it overwhelming because details come up front, the reverse of Dark Sky, while not wanting it dumbed down for professionals. Single post, April 2020. — [Windy Community](https://community.windy.com/topic/11686/user-friendliness-of-the-apps-and-website)
- **Yr**: readers "spoke glowingly about it". — [TidBITS](https://tidbits.com/2023/09/11/do-you-use-it-apples-weather-leads-a-wide-array-of-popular-alternatives/) A GrapheneOS user calls it "pretty good" but notes it is not open source. — [GrapheneOS forum](https://discuss.grapheneos.org/d/11137-best-privacy-respecting-weather-app/1)
- **Breezy Weather** 6.2.3 (F-Droid, 20 Dec 2026, 19 MiB, LGPL-3.0): up to 16 days, next-hour rain, air quality, pollen, sun/moon, alerts, many widgets, icon packs, live wallpaper, screen-reader focus, 50+ sources in total. — [F-Droid](https://f-droid.org/en/packages/org.breezyweather)
- Its F-Droid "freenet" build drops about 50 sources that are not libre/self-hostable, including MET Norway, Met Office and NWS, but keeps Open-Meteo, Bright Sky (DWD) and the FOSS Public Alert Server. — [F-Droid](https://f-droid.org/en/packages/org.breezyweather)
- It was the most recommended app in the GrapheneOS thread, for being open source, well designed and offering provider choice. — [GrapheneOS forum](https://discuss.grapheneos.org/d/11137-best-privacy-respecting-weather-app/1)
- **Geometric Weather**: users report it unmaintained and failing to fetch data; Breezy is its fork. **Rain**: "simple and beautiful". **Prognoza**: minimalist, with widget. — [GrapheneOS forum](https://discuss.grapheneos.org/d/11137-best-privacy-respecting-weather-app/1)
- **Bura** 1.9.3 (6 Nov 2026, 3.2 MB, GPL-3.0+): at-a-glance view plus graphs for depth, works offline, sparing with data, no API key, never accesses location, only network permissions. — [IzzyOnDroid](https://apt.izzysoft.de/fdroid/index/apk/com.davidtakac.bura?repo=main)

### Inferences
- Complexity-hiding patterns to copy: one scrolling screen; tap a day to expand its hours; show unusual things only when unusual (alert, high UV, strong wind, poor air); one good default source instead of a source picker.
- Likely clutter for this app: icon packs, live wallpaper, many widget styles, source pickers, radar layers, customisable card order.
- Bura is the closest existing match for KISS on Android; Breezy is the reference for alerts, air quality and accessibility.
- IzzyOnDroid tags Bura "NonFreeNet" for using Open-Meteo, while no anti-feature is listed for Breezy on F-Droid. Tagging may matter only if the app is submitted to such repositories.

### Gaps
- No sourced evaluation was found within budget for Merry Sky, Google Weather or Weawow. Evidence on Rain and Prognoza is a single forum comment each.
- No systematic Play Store or App Store review analysis was found.

## What works in terminal weather tools, and what are the vi conventions?

### Takeaway
Existing tools mostly print once and exit or decorate; none examined offers a vi-style interactive forecast. Useful ideas are the one-line output for status bars and the shared vi key set.

### Cited Findings
- **wttr.in**: full report by default, one-line formats 1-4 plus custom templates, JSON, and a v2 view graphing temperature and precipitation with sun and moon times. Location is inferred from IP if omitted. Documented tmux, WeeChat and conky use. — [wttr.in](https://github.com/chubin/wttr.in)
- **girouette** (Rust): configurable segments including 1-7 day forecast, hourly up to 48 h (default 3), alerts, AQI. Uses OpenWeather; own API key recommended because the default is rate-limited. The reviewer sees stiff competition from wego. — [LinuxLinks](https://www.linuxlinks.com/girouette-terminal-based-weather-app/2/)
- **weathr** (Rust, Open-Meteo): animated real-time conditions; only `q` and Ctrl+C work as keys, with manual refresh still on the roadmap. Auto-location sends a request to ipinfo.io and is optional. — [weathr README](https://raw.githubusercontent.com/Veirt/weathr/main/README.md)
- One published TUI standard: `gg`/`G` top/bottom, Ctrl+D/Ctrl+U half page, `/` search or filter, `n` next match, `:` command, `?` context help, `q` quit when no text field has focus, Esc back, `r` refresh, `a` add, `d` delete, Tab next field. — [Monospace TUI standard](https://coreyt.github.io/monospace-design-tui/standard/keyboard/)
- Same standard: letter keys are suppressed while typing, every available key appears in the footer, and pending prefixes such as `g` are shown. It is one author's standard, not an industry norm. — [Monospace TUI standard](https://coreyt.github.io/monospace-design-tui/standard/keyboard/)

### Inferences
- Suggested keys (proposal): `j`/`k` move through days, `h`/`l` move through hours, Enter expand, Esc back, `gg`/`G` first/last day, `/` find a place, `[`/`]` or `1`-`9` switch place, `a`/`d` add/remove place, `r` refresh, `u` units, `?` help, `:` commands, `q` quit.
- A short footer (`j/k day  / place  ? help  q quit`) suits "hide complexity" better than listing every key; this departs from the standard above.
- Provide `outside --once` and a one-line mode for tmux and scripts. Honour `NO_COLOR`, and never rely on colour or emoji width alone.

### Gaps
- wego's own documentation was not read. hjkl is long-standing vi behaviour but was not confirmed in the fetched summary.

## How should uncertainty, rain chance, feels-like and alerts be presented?

### Takeaway
Show rain chance as a plain percentage tied to a time, pair it with intensity, and keep uncertainty visible but light. Alerts need what, where, when, how bad and what to do.

### Cited Findings
- 63% of US adults correctly interpreted "Precipitation: 80%"; 15% thought it meant 80% of the area. Under-30s: 41% correct; 65+: 88%. — [YouGov](https://yougov.com/en-us/articles/45672-how-and-where-americans-get-information-weather)
- Another survey found most people read rain chance correctly, but some took it as intensity, total or duration. Most did not call a forecast wrong when rain fell nearby. — [Vaughn et al.](https://repository.library.noaa.gov/view/noaa/61161)
- The Met Office (2026) argues people can understand probabilistic forecasts and that showing uncertainty need not undermine confidence. — [Met Office](https://www.metoffice.gov.uk/about-us/news-and-media/media-centre/weather-and-climate-news/2026/why-probability-is-the-key-to-future-weather-forecasts)
- WMO wording scale: likely 70-89%, more likely than not 55-69%, unlikely 10-29%, very unlikely 1-9%. It accepts words or numbers, fitted to the audience, and shows temperature uncertainty as ranges. — [WMO](https://old.wmo.int/extranet/pages/prog/amp/pwsp/documents/PWS_1_CFU.pdf)
- WMO: save the strongest colours, with red only for a strong likelihood of high impact. — [WMO](https://old.wmo.int/extranet/pages/prog/amp/pwsp/documents/PWS_1_CFU.pdf)
- The CAP alert standard asks: what, where, how soon, how bad, how certain, what to do. WMO notes messages can be understood yet not prompt action. — [WMO Bulletin](https://wmo.int/media/magazine-article/communicating-life-saving-action-enhancing-messaging-early-warnings-systems)

### Inferences
- Write "70% rain, 15:00-17:00, light" rather than a bare "70%". Avoid decimals.
- Show feels-like beside the temperature only when it differs noticeably (for example 3 °C or more; the threshold is a design guess).
- Fade or widen later days instead of adding a confidence score.
- Alert banner sits above everything, shows only when active, and opens the issuer's full text and source.

### Gaps
- No sourced threshold for feels-like and no quantified evidence on weather-app alert fatigue were found.

## Offline, widgets, notifications, accessibility and privacy

### Takeaway
An app needing only network permission is viable and valued by privacy-minded users. Background features are where permissions and complexity grow.

### Cited Findings
- GrapheneOS users praise apps that work with a manual location and network permission alone; one argues any weather app is needless attack surface. — [GrapheneOS forum](https://discuss.grapheneos.org/d/11137-best-privacy-respecting-weather-app/1)
- Widgets recur as a reason for choosing an app, and an ugly or failing widget as a complaint. — [GrapheneOS forum](https://discuss.grapheneos.org/d/11137-best-privacy-respecting-weather-app/1)
- Contrast in permissions: Breezy requests foreground and background location, notifications, run at startup, foreground services, battery-optimisation exemption and more; Bura requests only network permissions. — [F-Droid](https://f-droid.org/en/packages/org.breezyweather), [IzzyOnDroid](https://apt.izzysoft.de/fdroid/index/apk/com.davidtakac.bura?repo=main)
- Bura works offline. — [IzzyOnDroid](https://apt.izzysoft.de/fdroid/index/apk/com.davidtakac.bura?repo=main)

### Inferences
- Default to place search. Offer "use my location" as an optional one-tap, foreground, approximate fix through Android's own location service, not Google Play Services. No IP lookup by default in the TUI.
- Round coordinates (about 0.01-0.1°) before sending them to the provider, and say plainly which provider receives them.
- Always open on cached data with an "updated 12 min ago" label; never blank the screen when offline.
- One resizable widget. Notifications off by default, with at most two switches: official warnings, and rain soon.
- Accessibility: text label for every icon and chart, system font scaling, contrast, no colour-only meaning.
- Without Play Services there is no Google push, so alerts need periodic background polling and may be delayed. They must not be described as a safety-critical warning system.

### Gaps
- No quantitative data on widget use or accessibility failures in weather apps. Android background limits and location APIs were not checked in documentation here.

## Ranked feature list

### Takeaway
One screen, three questions: now, rain, next days. Everything else is on demand or absent. The ranking is the researcher's judgement built on the evidence above.

### Cited Findings
- Main anchors: temperature 75% and precipitation 60% lead stated interest — [YouGov](https://yougov.com/en-us/articles/45672-how-and-where-americans-get-information-weather); most-important-first with shared-scale bars — [Nightingale](https://nightingaledvs.com/dark-sky-weather-data-viz/), [Windy Community](https://community.windy.com/topic/11686/user-friendliness-of-the-apps-and-website)

### Inferences
**Must have (in order)**
1. Current temperature, condition, today's high/low
2. Next 24 h by hour: temperature, rain chance and intensity
3. 7-day list with shared-scale range bars and rain chance
4. Air quality as one line, expandable
5. Active official warnings banner, shown only when present
6. Wind, feels-like, humidity in one secondary line; UV when it matters
7. Place search and a few saved places; location optional
8. Cached data with visible age
9. Units (metric/imperial), dark/light following the system
10. TUI: vi keys, `?` help, one-line/once mode

**Nice to have**
1. One Android widget
2. Opt-in notifications for warnings and rain soon
3. Next-hour rain, where the source supports it
4. Sunrise/sunset
5. Pollen, inside the air detail
6. JSON output in the CLI

**Leave out**
- Radar and map layers. This is the most debatable cut, since 36% always or usually look at radar; a link to an external site is a cheap substitute.
- Forecasts beyond 10 days, multiple-source picker, icon packs, live wallpaper, animations, news, video, social features, accounts, ads, tracking, lifestyle indices, pressure/dew point/visibility on the main screen, moon phases, configurable card layouts

### Gaps
- The list is not user-tested. Radar, and whether warnings can be reliable in the user's country, are the two choices to confirm.
