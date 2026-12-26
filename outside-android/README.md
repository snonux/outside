# Outside for Android

The phone version of [Outside](../README.md). Flutter with Riverpod, like
the other apps; it needs no server and no Google services.

![Screenshots](../docs/images/android.png)

- Swipe between places, pull to ask again, tap an hour, a day or the air
  for the rest of it.
- **Where I am** asks Android for the approximate position, only when
  tapped and later whenever the app is opened. The position stays on the
  phone; the weather services get it rounded to about a kilometre.
- **Tell me about** in the settings: official warnings, rain in the next
  three hours, bad air, the day ahead. All off at first. A job of Android
  looks once an hour, later when the phone saves battery; at night only
  severe warnings come through. It looks at the first place.
- **The widget** shows the first place and from when its data is.
- **My server** keeps the places in step with the terminal and the web
  page. Without a connection the app goes on and syncs later.

## Build

Flutter in the version of [`.flutter-version`](.flutter-version).

```sh
flutter pub get
flutter analyze && flutter test
flutter build apk --release --split-per-abi
```

Without `android/key.properties` the APK is signed with the debug key.

## Layout

`lib/weather` and `lib/places` are the twins of the Go packages (see
[docs/design.md](../docs/design.md)); `lib/state` what is kept and how it
changes; `lib/background` the hourly job, what is worth a notification,
and the widget's data; `lib/ui` the screens; `packages/outside_platform`
the Kotlin for location, notifications and widget. `assets/shared` holds
copies of `../shared` (`just shared`).

## Release

The [release workflow](../.github/workflows/android-release.yml) builds the
signed APKs for a tag `android-vX.Y.Z` that matches `version` in
`pubspec.yaml`, and attaches them to its GitHub release.
[snonux/fdroid](https://github.com/snonux/fdroid) serves them from there.

1. Raise `version:` in `pubspec.yaml`, both the version and the number after
   `+`, which must grow every time.
2. Rewrite `fastlane/metadata/android/en-US/changelogs/default.txt` (at most
   500 characters) and add the change to `../CHANGELOG.md`.
3. When it is on `main`, start the workflow, which creates the tag itself:
   `gh workflow run android-release.yml -R snonux/outside --ref main -f tag=android-vX.Y.Z`.
   If it fails, start it again with the same tag once the cause is fixed. It
   never moves a tag, so a fix in the code needs a new version.
4. F-Droid picks the release up within six hours, or at once with
   `gh workflow run publish.yml -R snonux/fdroid`.

The signing key is the app's identity: with another one nobody can update the
installed app. The workflow has it as the `ANDROID_*` secrets. Never make a
second one. The general rules are in
[releasing-apps.md](https://github.com/snonux/fdroid/blob/main/docs/releasing-apps.md).

## Dependencies

All are free software without Google Play services, also transitively:
flutter_riverpod, path_provider, flutter_secure_storage (the server's
password), timezone, xml, url_launcher, workmanager (androidx.work), and
flutter_map with latlong2 (the map of the devices, pure Dart).
