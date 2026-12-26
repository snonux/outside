/// The whole app on made-up services, for the widget tests and the
/// screenshots.
library;

import 'dart:convert';
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:outside/main.dart';
import 'package:outside/places/places.dart';
import 'package:outside/state/state.dart';
import 'package:outside/state/store.dart';
import 'package:outside/ui/palette.dart';
import 'package:outside/ui/settings_sheet.dart';
import 'package:outside/weather/client.dart';
import 'package:outside/weather/tables.dart';
import 'package:outside_platform/outside_platform.dart';
import 'package:timezone/data/latest.dart' as tz;

Map<String, dynamic> readJson(String path) => jsonDecode(File(path).readAsStringSync()) as Map<String, dynamic>;
Tables tables() => Tables(readJson('assets/shared/codes.json'), readJson('assets/shared/health.json'), readJson('assets/shared/sources.json'));
Themes themes() => Themes(readJson('assets/shared/themes.json'));

class MemoryStore implements Store {
  final files = <String, String>{};
  @override
  String? read(String name) => files[name];
  @override
  void write(String name, String text) => files[name] = text;
  @override
  void remove(String name) => files.remove(name);
}

class MemorySecret implements Secret {
  String value = '';
  @override
  Future<String> read() async => value;
  @override
  Future<void> write(String password) async => value = password;
}

class FakePlatform implements OutsidePlatform {
  ({double lat, double lon})? at;
  bool allowed = true, widget = false;
  final notes = <String>[];
  Map<String, Object>? widgetData;

  @override
  Future<({double lat, double lon})?> locate() async => at;
  @override
  Future<bool> askToNotify() async => allowed;
  @override
  Future<bool> mayNotify() async => allowed;
  @override
  Future<void> notify({required String tag, required String title, required String text}) async => notes.add('$title | $text');
  @override
  Future<void> updateWidget(Map<String, Object> data) async => widgetData = data;
  @override
  Future<bool> hasWidget() async => widget;
}

/// Open-Meteo and the alert server, from the recorded answers.
class FakeServices {
  bool online = true, alertsWork = true, air = true, sensorsWork = true;
  String? warning;
  final asked = <Uri>[];

  static const towns = {
    'sofia': (42.70, 23.32, 'Sofia', 'Sofia-Capital', 'Bulgaria'),
    'london': (51.51, -0.13, 'London', 'England', 'United Kingdom'),
    'lisbon': (38.72, -9.14, 'Lisbon', '', 'Portugal'),
    'reykjavik': (64.14, -21.94, 'Reykjavik', '', 'Iceland'),
    'delhi': (28.65, 77.23, 'Delhi', '', 'India'),
    'tokyo': (35.69, 139.69, 'Tokyo', '', 'Japan'),
    'new-york': (40.71, -74.01, 'New York', '', 'United States'),
  };

  static Place place(String town) {
    final (lat, lon, name, region, country) = towns[town]!;
    return Place.at(name, region, country, lat, lon);
  }

  Future<({int status, String body})> get(Uri uri) async {
    asked.add(uri);
    if (!online) throw const ServiceException('The weather service cannot be reached');
    final q = uri.queryParameters;
    String near() {
      final lat = double.parse(q['latitude']!), lon = double.parse(q['longitude']!);
      return towns.entries.reduce((a, b) {
        double d(MapEntry<String, (double, double, String, String, String)> t) => (t.value.$1 - lat).abs() + (t.value.$2 - lon).abs();
        return d(a) <= d(b) ? a : b;
      }).key;
    }

    Object? body;
    switch (uri.path) {
      case '/v1/forecast':
        body = readJson('../testdata/raw_${near()}.json')['forecast'];
      case '/v1/air-quality':
        if (!air) return (status: 500, body: '{}');
        body = readJson('../testdata/raw_${near()}.json')['air'];
      case '/v1/search':
        final name = q['name']!.toLowerCase();
        body = {
          'results': [
            for (final (lat, lon, n, region, country) in towns.values)
              if (n.toLowerCase().startsWith(name)) {'name': n, 'admin1': region, 'country': country, 'latitude': lat, 'longitude': lon},
          ],
        };
      case '/search':
        body = q['q'] == 'nowhere' ? <Object>[] : readJson('../testdata/addresses.json')['answer'];
      case final path when path.startsWith('/airrohr/v1/'):
        if (!sensorsWork) return (status: 503, body: '');
        body = _sensors(path);
      case final path when path.startsWith('/v2/map/bounds') || path.startsWith('/feed/'):
        final f = readJson('../testdata/stations.json');
        body = q['token'] == 'token' ? {'status': 'ok', 'data': path.startsWith('/feed/') ? f['feed'] : f['bounds']} : {'status': 'error', 'data': 'Invalid key'};
      case '/alert/area':
        if (!alertsWork) return (status: 503, body: '');
        body = [if (warning != null) 'one'];
      default:
        return (status: 200, body: warning!);
    }
    return (status: 200, body: jsonEncode(body));
  }
}

/// Five dust sensors around Sofia, each a bit further away and dirtier;
/// one of them, when it is asked for.
List<Object> _sensors(String path) {
  final one = RegExp(r'/sensor/(\d+)/').firstMatch(path)?[1];
  final at = recorded().toUtc().toIso8601String().substring(0, 19).replaceFirst('T', ' ');
  return [
    for (var i = 1; i <= 5; i++)
      if (one == null || one == '$i')
        {
          'timestamp': at,
          'location': {'latitude': '${42.70 + i * .003}', 'longitude': '${23.32 + (i.isEven ? .004 : -.004) * i}', 'indoor': 0},
          'sensor': {'id': i},
          'sensordatavalues': [{'value_type': 'P2', 'value': '${i * 10}'}, {'value_type': 'P1', 'value': '${i * 12}'}],
        },
  ];
}

/// A map without a network: nothing but its colour.
class NoTiles extends TileProvider {
  @override
  ImageProvider getImage(TileCoordinates coordinates, TileLayer options) => MemoryImage(TileProvider.transparentImage);
}

class App {
  App(this.env, this.container);
  final Env env;
  final ProviderContainer container;
  FakePlatform get platform => env.platform as FakePlatform;
}

/// The moment the recorded answers are from.
DateTime recorded() => DateTime.fromMillisecondsSinceEpoch((readJson('../testdata/raw_sofia.json')['fetched'] as int) * 1000);

Env fakeEnv(FakeServices services, {List<String> towns = const [], Map<String, String> settings = const {}, MemoryStore? store, DateTime Function()? now}) {
  tz.initializeTimeZones();
  final at = now ?? recorded;
  store ??= MemoryStore();
  if (towns.isNotEmpty) {
    var list = const PlaceList();
    for (final t in towns) {
      list = list.add(FakeServices.place(t), 1000);
    }
    store.write('places.json', jsonEncode(list.toJson()));
  }
  if (settings.isNotEmpty) store.write('settings.json', jsonEncode(settings));
  return Env(store: store, secret: MemorySecret(), tables: tables(), get: services.get, platform: FakePlatform(), now: at, tiles: NoTiles.new);
}

Future<App> pumpApp(WidgetTester tester, Env env, {Size size = const Size(411, 891), double textScale = 1}) async {
  tester.view
    ..physicalSize = size * tester.view.devicePixelRatio
    ..padding = FakeViewPadding.zero;
  tester.platformDispatcher.textScaleFactorTestValue = textScale;
  addTearDown(tester.view.reset);
  addTearDown(tester.platformDispatcher.clearAllTestValues);
  await tester.pumpWidget(ProviderScope(
      key: UniqueKey(), overrides: [envProvider.overrideWithValue(env), themesProvider.overrideWithValue(themes())], child: const OutsideApp()));
  await tester.pumpAndSettle();
  return App(env, ProviderScope.containerOf(tester.element(find.byType(OutsideApp))));
}

/// The real letters instead of the test font's boxes.
Future<void> loadFonts() async {
  final root = Platform.environment['FLUTTER_ROOT'] ?? File(Platform.resolvedExecutable).parent.parent.parent.parent.parent.parent.parent.path;
  final dir = '$root/bin/cache/artifacts/material_fonts';
  final roboto = FontLoader('Roboto');
  for (final f in ['Light', 'Regular', 'Medium', 'Bold']) {
    roboto.addFont(Future.value(ByteData.sublistView(File('$dir/Roboto-$f.ttf').readAsBytesSync())));
  }
  await roboto.load();
  // Roboto of the Flutter tool lacks the small 2 of NO₂, a phone's not.
  final other = File('/usr/share/fonts/opentype/inter/Inter-Medium.otf');
  if (other.existsSync()) await (FontLoader('sans-serif')..addFont(Future.value(ByteData.sublistView(other.readAsBytesSync())))).load();
  await (FontLoader('MaterialIcons')..addFont(Future.value(ByteData.sublistView(File('$dir/MaterialIcons-Regular.otf').readAsBytesSync())))).load();
}
