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

The workflow in [`ci/workflows`](../ci/workflows/android-release.yml),
once it is moved to `.github/workflows`, builds the signed APKs for a tag
`android-vX.Y.Z` that matches `version` in `pubspec.yaml`, and attaches
them to its GitHub release. [snonux/fdroid](https://github.com/snonux/fdroid)
serves them from there. How to make the first release and later ones:
[docs/publishing-on-fdroid.md](../docs/publishing-on-fdroid.md).

## Dependencies

All are free software without Google Play services, also transitively:
flutter_riverpod, path_provider, flutter_secure_storage (the server's
password), timezone, xml, url_launcher, and workmanager (androidx.work).
