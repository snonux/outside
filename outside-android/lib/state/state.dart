/// The state of the app: settings, places, and the weather of each
/// place. Everything works from what is kept on the phone and is made
/// new when the network allows.
library;

import 'dart:async';
import 'dart:convert';

import 'package:flutter_map/flutter_map.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:outside_platform/outside_platform.dart';

import '../places/places.dart';
import '../places/server.dart';
import '../weather/client.dart';
import '../weather/report.dart';
import '../weather/tables.dart';
import 'settings.dart';
import 'store.dart';

/// What the app stands on; tests put in their own.
class Env {
  const Env({
    required this.store, required this.secret, required this.tables, this.get = httpGet, this.platform = const OutsidePlatform(),
    this.now = DateTime.now, this.schedule = _never, this.tiles = _tiles,
  });
  final Store store;
  final Secret secret;
  final Tables tables;
  final Get get;
  final OutsidePlatform platform;
  final DateTime Function() now;

  /// Switches the background job on or off.
  final Future<void> Function(bool on) schedule;
  static Future<void> _never(bool on) async {}

  /// Where the pictures of the map come from. OpenStreetMap wants to know
  /// which app asks, and that it keeps what it has got: flutter_map does
  /// so for as long as the server says.
  final TileProvider Function() tiles;
  static TileProvider _tiles() => NetworkTileProvider(
        headers: {'User-Agent': userAgent},
        silenceExceptions: true, // a hole in the ground; the marks still stand
        cachingProvider: BuiltInMapCachingProvider.getOrCreateInstance(maxCacheSize: 50000000),
      );
}

final envProvider = Provider<Env>((ref) => throw UnimplementedError('given by main'));

final settingsProvider = NotifierProvider<SettingsNotifier, Settings>(SettingsNotifier.new);

class SettingsNotifier extends Notifier<Settings> {
  @override
  Settings build() => Settings.read(ref.read(envProvider).store);

  void set(String key, String value) {
    state = state.set(key, value)..save(ref.read(envProvider).store);
    if (noticeKinds.any((k) => k.$1 == key)) unawaited(schedule());
  }

  void toggle(String key, bool on) => set(key, on ? '1' : '');

  /// The background job runs while something needs it.
  Future<void> schedule() async {
    final env = ref.read(envProvider);
    await env.schedule(state.anyNotice || await env.platform.hasWidget());
  }

  /// Finds the phone. False: Android does not say where it is.
  Future<bool> locate() async {
    final at = await ref.read(envProvider).platform.locate();
    if (at == null) return false;
    // Kept as roughly as it is sent.
    set('here', '${at.lat.toStringAsFixed(2)},${at.lon.toStringAsFixed(2)}');
    return true;
  }
}

/// The time reports are made for; moved on by the home screen.
final clockProvider = NotifierProvider<ClockNotifier, DateTime>(ClockNotifier.new);

class ClockNotifier extends Notifier<DateTime> {
  @override
  DateTime build() => ref.read(envProvider).now();
  void tick() => state = ref.read(envProvider).now();
}

final listProvider = NotifierProvider<ListNotifier, PlaceList>(ListNotifier.new);

const placesFile = 'places.json';

PlaceList readPlaces(Store store) {
  try {
    return PlaceList.fromJson(readObject(store, placesFile) ?? const {'places': <Object>[]});
  } on TypeError {
    return const PlaceList();
  }
}

/// The saved places. With a server each change goes to it at once, or
/// at the next chance.
class ListNotifier extends Notifier<PlaceList> {
  bool _syncing = false, _again = false;

  @override
  PlaceList build() => readPlaces(ref.read(envProvider).store);

  int get _now => ref.read(envProvider).now().millisecondsSinceEpoch;

  void _set(PlaceList list) {
    state = list;
    ref.read(envProvider).store.write(placesFile, jsonEncode(list.toJson()));
  }

  void _change(PlaceList list) {
    if (identical(list, state)) return;
    _set(list);
    unawaited(sync());
  }

  /// Adds a place; its id is that of the place there is now.
  String add(Found f) {
    final p = Place.at(f.name, f.region, f.country, f.lat, f.lon);
    _change(state.add(p, _now));
    return p.id;
  }

  void remove(Place p) => _change(state.remove(p, _now));
  void rename(Place p, String name) => _change(state.rename(p, name, _now));

  /// Takes a removal back, to where the place was.
  void restore(Place p) => _change(state.put(p, _now));

  void move(int from, int to) => _change(state.move(from, to, _now));

  /// Brings the phone's places and the server's together. What went
  /// wrong is said in the settings only: the app does not need it.
  Future<void> sync() async {
    final url = ref.read(settingsProvider).get('server');
    if (url.isEmpty) return;
    if (_syncing) {
      _again = true;
      return;
    }
    _syncing = true;
    try {
      do {
        _again = false;
        await syncWith(Server(url, await ref.read(envProvider).secret.read()));
      } while (_again);
      ref.read(syncProvider.notifier).say('');
    } on ServiceException catch (e) {
      ref.read(syncProvider.notifier).say(e.message);
    } finally {
      _syncing = false;
    }
  }

  Future<void> syncWith(Server server) async {
    final sent = state.all;
    final answer = await server.sync(sent);
    _set(state.adopt(answer, sent));
  }

  /// Signs in: keeps the server only when it has answered.
  Future<void> connect(String url, String password) async {
    await syncWith(Server(url, password));
    await ref.read(envProvider).secret.write(password);
    ref.read(settingsProvider.notifier).set('server', url);
    ref.read(syncProvider.notifier).say('');
  }

  Future<void> disconnect() async {
    ref.read(settingsProvider.notifier).set('server', '');
    await ref.read(envProvider).secret.write('');
  }
}

/// Why the last sync failed; empty when it did not.
final syncProvider = NotifierProvider<SyncNotifier, String>(SyncNotifier.new);

class SyncNotifier extends Notifier<String> {
  @override
  String build() => '';
  void say(String problem) => state = problem;
}

/// The places as one swipes through them.
final placesProvider = Provider<List<Place>>((ref) {
  final here = ref.watch(settingsProvider.select((s) => s.get('here')));
  return [?Settings({'here': here}).here, ...ref.watch(listProvider).shown];
});

String forecastFile(String id) => 'forecast_${id.replaceAll(',', '_')}.json';

Raw? readForecast(Store store, String id) {
  try {
    final j = readObject(store, forecastFile(id));
    return j == null ? null : Raw.fromJson(j);
  } on TypeError {
    return null;
  }
}

/// Asks for a forecast and keeps it.
Future<Raw> fetchForecast(Env env, Settings settings, Place p) async {
  var raw = await WeatherClient(services: settings.services, get: env.get, tables: env.tables).fetch(p.lat, p.lon, env.now(), settings.sources(p.id));
  // The kept air's hours are still right, if a bit older. Not for the
  // place that moves, and not from another source.
  if (raw.air == null && p.id != Settings.hereId) {
    final kept = readForecast(env.store, p.id);
    if (kept?.sources.air == raw.sources.air) raw = raw.withAir(kept?.air);
  }
  env.store.write(forecastFile(p.id), raw.encode());
  return raw;
}

/// What is known of a place: the last forecast and what went wrong with
/// the last try for a new one.
class Known {
  const Known({this.raw, this.problem = '', this.busy = false});
  final Raw? raw;
  final String problem;
  final bool busy;
}

final knownProvider = NotifierProvider.family<KnownNotifier, Known, String>(KnownNotifier.new);

class KnownNotifier extends Notifier<Known> {
  KnownNotifier(this.id);
  final String id;

  /// How long a forecast is used without asking again.
  static const fresh = Duration(minutes: 15);

  @override
  Known build() => Known(raw: readForecast(ref.read(envProvider).store, id));

  Future<void> load({bool force = false}) async {
    if (state.busy) return;
    final env = ref.read(envProvider);
    // The background job may have been here meanwhile.
    final kept = readForecast(env.store, id) ?? state.raw;
    final old = kept == null ? null : env.now().difference(DateTime.fromMillisecondsSinceEpoch(kept.fetched * 1000));
    final sources = ref.read(settingsProvider).sources(id).known(env.tables);
    if (!force && old != null && old.abs() < fresh && kept!.sources == sources) {
      if (kept.fetched != state.raw?.fetched) state = Known(raw: kept);
      return;
    }
    final place = ref.read(placesProvider).where((p) => p.id == id).firstOrNull;
    if (place == null) return;
    state = Known(raw: kept, problem: state.problem, busy: true);
    var next = Known(raw: kept);
    try {
      next = Known(raw: await fetchForecast(env, ref.read(settingsProvider), place));
    } on ServiceException catch (e) {
      next = Known(raw: kept, problem: e.message);
    } on Exception {
      next = Known(raw: kept, problem: 'The forecast could not be read');
    } on TypeError {
      next = Known(raw: kept, problem: 'The weather service sent something unreadable');
    }
    if (!ref.mounted) return;
    state = next;
    // Other sources were chosen while this was on its way.
    if (ref.read(settingsProvider).sources(id).known(env.tables) != sources) await load();
  }

  /// Another place under the same id: the phone has moved, away from the
  /// device that was chosen there.
  void forget() {
    if (ref.read(settingsProvider).station(id).isNotEmpty) ref.read(settingsProvider.notifier).set(Settings.stationKey(id), '');
    ref.read(envProvider).store.remove(forecastFile(id));
    state = const Known();
  }
}

/// The report of a place for now; null when nothing (or only something
/// too old) is known.
final reportProvider = Provider.family<Report?, String>((ref, id) {
  final raw = ref.watch(knownProvider(id).select((k) => k.raw));
  final options = ref.watch(settingsProvider.select((s) => s.options));
  final now = ref.watch(clockProvider);
  if (raw == null) return null;
  // A fetch can be a moment younger than the clock's last tick.
  final fetched = DateTime.fromMillisecondsSinceEpoch(raw.fetched * 1000);
  try {
    return buildReport(raw, fetched.isAfter(now) && fetched.difference(now).inMinutes < 10 ? fetched : now,
        options, ref.read(envProvider).tables);
  } on Expired {
    return null;
  }
});
