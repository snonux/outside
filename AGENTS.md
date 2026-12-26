# Notes for agents working in this repository

## Layout

- `shared/`: what all clients have in common: `themes.json` (written by
  `tool/themes.py`, never by hand), `codes.json` (weather codes),
  `health.json` (air, pollen and UV scales with their advice),
  `sources.json` (the models and networks to choose from). Go embeds
  it; the Android app has copies (`just shared`).
- `internal/weather`: the core. `client.go` asks the services,
  `alerts.go` reads warnings, `report.go` and `words.go` make the report
  a screen shows, `stations.go` and `measure.go` bring in what devices
  measure. `outside-android/lib/weather` is the same in Dart.
- `internal/places`: the list and the merge of two lists; in Dart
  `lib/places/places.dart`.
- `internal/tui`, `internal/cli`, `internal/app`, `internal/config`,
  `internal/remote`: the terminal client.
- `internal/server`, `web/`: the server and its page (TypeScript without
  framework or bundler, `tsc` to `web/dist`). The page shows the reports
  the server makes and has no weather logic of its own.
- `internal/fake`: the services with made-up weather, for tests,
  pictures and `just dev`.
- `testdata/`: recorded answers and golden reports. Go and Dart are both
  tested against them.
- `outside-android/`: the Flutter app; `packages/outside_platform` is its
  Kotlin (location, notifications, widget).
- `deploy/helm/outside`, `image/Dockerfile`, `tests/chart_test.py`.
- `.github/workflows/android-release.yml`: builds, signs and releases the
  Android app.
- Releasing the app:
  [outside-android/README.md](outside-android/README.md#release).

## Rules

- Change a rule of the report in Go and in Dart together, then `just
  testdata`; read the diff of `testdata/golden.json` before committing it.
- Every client must work without the server.
- A failed request for warnings must be said. It must never look like
  "no warnings".
- What somebody's position is stays on their device; coordinates go out
  with two decimals.
- Text from services is cleaned (`clean`) and never becomes markup.
- New things go behind something: the first screen stays as short as it
  is ([docs/design.md](docs/design.md)).
- Dependencies of the Android app must be free software without Google
  Play services.
- Comments say why. No site-specific names, hosts or keys here.
- The version is in `internal/version`, `Chart.yaml` and, for the app,
  `outside-android/pubspec.yaml`.

## Checks

`just test` before every commit, `just android-test` when `shared/`,
`testdata/` or the app changed. `just shots` and `just android-shots`
draw the pictures of the docs and fail when something breaks on the way.
