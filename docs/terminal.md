# The terminal client

```sh
go install ./cmd/outside    # or: mage install
```

`outside` opens the screen. The first time it asks where you are.

![The screen](images/terminal-page.png)

## Keys

| Keys | |
| --- | --- |
| `h` `l` | an hour back, on |
| `b` `w` | six hours back, on |
| `k` `j` | a day back, on |
| `0` `$` | first, last hour of the day |
| `gg` `G` | now, the last day |
| `gt` `gT` (`tab`, `L`, `H`) | next place, the one before; `3gt` is the third |
| `enter` | all about the hour and its day |
| `a` | air and pollen |
| `M` | the devices that measure the air around the place, on a wide screen with a map; `enter` takes the air from one, `x` ends that |
| `W` | official warnings |
| `esc` | back |
| `p` | all places side by side; there `dd` removes, `u` undoes, `J` `K` move, `R` renames |
| `/` | find and add a place; `ctrl-o` there finds streets and districts, with OpenStreetMap |
| `r` | ask again |
| `y` | copy the weather in a line |
| `T` | themes, shown as you move through them |
| `:` | commands, completed with `tab` |
| `?` | this list |
| `q` | leave |

A number repeats what follows it: `3j` is three days on. The arrow keys
work too.

![The themes](images/themes.png)

## Commands for scripts

```sh
outside line               # Sofia 18°C Overcast · Light rain from 14:00 to 16:00, 71% · air fair (27)
outside show London        # today and the days ahead; --json for all of it
outside devices Sofia      # what measures the air around it
outside places             # the list; add NAME, rm NAME
outside places add --address "Baker Street, London"   # a street or district
outside places name London Home                       # a name of your own
outside sync
```

In the status line of tmux:

```
set -g status-right '#(outside line)'
```

It answers from the kept forecast for a quarter of an hour, so it may be
run as often as you like.

## Settings

`~/.config/outside/config.toml`, written by the `:` commands as well. All of it is
optional.

```toml
units = "metric"          # metric, metric-ms, uk, us
air_index = "auto"        # auto, eu, us
sensitive = "no"          # yes: careful advice
weather_model = "auto"    # auto, ecmwf, icon, gfs, meteofrance, ukmo, metno, gem
air_source = "auto"       # auto, europe, global, sensors, official
air_pick = "median"       # of the devices nearby: median, nearest
waqi_token = "..."        # your own for the official stations, free at aqicn.org
theme = "dark"
server = "https://outside.example.org"
password_cmd = "pass outside"   # or password = "..."; written by `outside login`
# forecast_url, air_url, search_url, address_url, alerts_url, sensors_url,
# official_url: other services
```

`:model`, `:source` and `:pick` change the sources while you look at the
numbers. A device taken with `M` counts for that place only and before
the rest. [What the sources are](design.md#where-the-numbers-come-from).

The places, the devices taken for them and the last forecasts are in `~/.local/state/outside`.
