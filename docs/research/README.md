# What a weather and air app should do

Done on 25 December 2026, before the first line of code. The full notes
with their sources: [weather features](weather_features.md),
[air pollution, pollen, UV](air_pollution.md), [data
sources](data_sources.md). This page is what came of them.

| Found | So Outside |
| --- | --- |
| People look for temperature (75 %) and rain (60 %) first; wind, humidity and "feels like" come far behind (35 to 37 %). | begins with the temperature and one sentence about the rain. The rest opens with a tap or a key. |
| Dark Sky is what people miss: the important thing first, bars instead of tables, "light rain" instead of false precision. | says "Light rain from 14 to 16, 71 %", and draws the days as bars on one scale. |
| Trust in forecasts falls after about ten days. | stops at ten. |
| Air Matters on Android is rated 2.6 of 5, with advertising and trackers. What people like is the detail for each pollutant and help with the day's decisions. | has both, without advertising. The main pollutant is named, the rest is behind it. |
| The usual complaint about air apps: the number is not that of my street, or there is no station near. | uses the CAMS model, which has a value everywhere, and says that it is calculated and not measured. |
| The European index was revised to follow the WHO's 2021 guidelines; its advice has two versions, for everybody and for sensitive people. | uses it by default, with a switch for careful advice. The US index comes with US units. |
| There is no recognised "good hour to go outside" score. | orders the hours of the day by rain, air, UV, heat and gusts, shows only the result, and calls it nothing medical. |
| Widgets that show old or no data are the second most common complaint. | has one widget, which always says from when its data is. |
| Terminal weather tools print once or play an animation. None was found with vi keys. | is a screen one moves through with `hjkl`, and has a line for status bars. |
| Most free sources want a key. Open-Meteo does not, covers the world, and can be run by oneself. | uses Open-Meteo, and lets you give the address of your own. |
| Official warnings are spread over more than a hundred services. KDE's alert server collects them, without a key. | asks that one, and says so when it does not answer. |

Left out on purpose: a rain radar (heavy, and a third of the people never
look at one), a choice of sources, icon packs, cards to rearrange, city
rankings, an account.
