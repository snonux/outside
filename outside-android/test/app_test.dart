import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:outside/places/places.dart';
import 'package:outside/state/settings.dart';
import 'package:outside/state/state.dart';
import 'package:outside/ui/pictures.dart';

import 'harness.dart';

/// What scrolls the page of a place up and down.
Finder pageScroll() => find.byWidgetPredicate((w) => w is Scrollable && w.axisDirection == AxisDirection.down).first;

void main() {
  late FakeServices services;
  setUp(() => services = FakeServices());

  testWidgets('the first start: find a place, see its weather', (tester) async {
    final app = await pumpApp(tester, fakeEnv(services));
    expect(find.text('Where are you?'), findsOneWidget);
    await tester.enterText(find.byType(TextField), 'sof');
    await tester.pump(const Duration(milliseconds: 400));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Sofia'));
    await tester.pumpAndSettle();
    expect(find.text('Hours'), findsOneWidget);
    expect(find.textContaining('Best time outside'), findsOneWidget);
    expect(app.platform.widgetData!['title'], startsWith('Sofia'));
    // Kept for the next start, which needs no network.
    services.online = false;
    await pumpApp(tester, app.env);
    expect(find.text('Hours'), findsOneWidget);
  });

  testWidgets('swiping goes through the places', (tester) async {
    await pumpApp(tester, fakeEnv(services, towns: ['sofia', 'london']));
    await tester.flingFrom(const Offset(350, 160), const Offset(-300, 0), 1500);
    await tester.pumpAndSettle();
    expect(services.asked.where((u) => u.path == '/v1/forecast' && u.queryParameters['latitude'] == '51.51'), hasLength(1));
    await tester.tap(find.text('Sofia'));
    await tester.pumpAndSettle();
    expect(services.asked.where((u) => u.path == '/v1/forecast'), hasLength(2), reason: 'it is fresh');
  });

  testWidgets('an hour, a day and the air open with a tap', (tester) async {
    await pumpApp(tester, fakeEnv(services, towns: ['sofia']));
    await tester.tap(find.text('Now'));
    await tester.pumpAndSettle();
    expect(find.text('Dew point'), findsOneWidget);
    await tester.tap(find.text('Now'));
    await tester.pumpAndSettle();
    expect(find.text('Dew point'), findsNothing);
    await tester.scrollUntilVisible(find.text('Today'), 200, scrollable: pageScroll());
    await tester.tap(find.text('Today'));
    await tester.pumpAndSettle();
    expect(find.text('Sunrise'), findsOneWidget);
    await tester.tap(find.text('Today'));
    await tester.pumpAndSettle();
    await tester.scrollUntilVisible(find.text('Air'), 200, scrollable: pageScroll());
    await tester.tap(find.text('Air'));
    await tester.pumpAndSettle();
    expect(find.textContaining('not measured in your street'), findsOneWidget);
  });

  testWidgets('without a network the last forecast stays, and says so', (tester) async {
    var now = recorded();
    final env = fakeEnv(services, towns: ['sofia'], now: () => now);
    await pumpApp(tester, env);
    services.online = false;
    now = now.add(const Duration(hours: 3));
    await pumpApp(tester, env);
    expect(find.textContaining('cannot be reached. This is from 3 h ago'), findsOneWidget);
    expect(find.text('Hours'), findsOneWidget);
  });

  testWidgets('nothing kept and no network: a way to try again', (tester) async {
    services.online = false;
    await pumpApp(tester, fakeEnv(services, towns: ['sofia']));
    expect(find.text('The weather service cannot be reached.'), findsOneWidget);
    services.online = true;
    await tester.tap(find.text('Try again'));
    await tester.pumpAndSettle();
    expect(find.text('Hours'), findsOneWidget);
  });

  testWidgets('warnings: shown, and never silently missing', (tester) async {
    services.warning = File('../testdata/warning.xml').readAsStringSync();
    await pumpApp(tester, fakeEnv(services, towns: ['sofia']));
    await tester.tap(find.textContaining('Yellow thunderstorm warning'));
    await tester.pumpAndSettle();
    expect(find.text('Official warnings'), findsOneWidget);
    services
      ..warning = null
      ..alertsWork = false;
    await pumpApp(tester, fakeEnv(services, towns: ['sofia']));
    await tester.scrollUntilVisible(find.textContaining('Official warnings could not be asked for'), 400, scrollable: pageScroll());
  });

  testWidgets('places: remove, undo, where I am', (tester) async {
    final app = await pumpApp(tester, fakeEnv(services, towns: ['sofia', 'london']));
    await tester.tap(find.byTooltip('Places'));
    await tester.pumpAndSettle();
    await tester.tap(find.byTooltip('Remove Sofia'));
    await tester.pumpAndSettle();
    expect(app.container.read(placesProvider).map((p) => p.name), ['London']);
    await tester.tap(find.text('Undo'));
    await tester.pumpAndSettle();
    expect(app.container.read(placesProvider).map((p) => p.name), ['Sofia', 'London']);
    await tester.tap(find.text('Where I am'));
    await tester.pumpAndSettle();
    expect(find.textContaining('does not say where the phone is'), findsOneWidget);
    app.platform.at = (lat: 38.7223, lon: -9.1393);
    await tester.tap(find.text('Where I am'));
    await tester.pumpAndSettle();
    expect(app.container.read(placesProvider).map((p) => p.name), ['Here', 'Sofia', 'London']);
    expect(app.container.read(settingsProvider).get('here'), '38.72,-9.14');
    expect(readPlaces(app.env.store).all.map((p) => p.name), isNot(contains('Here')), reason: 'where the phone is stays on it');
  });

  testWidgets('places: an address, only when asked for, and own names', (tester) async {
    final app = await pumpApp(tester, fakeEnv(services, towns: ['sofia']));
    bool asked() => services.asked.any((u) => u.path == '/search');
    await tester.tap(find.byTooltip('Places'));
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField).first, 'lozenets');
    await tester.pumpAndSettle(const Duration(milliseconds: 400));
    expect(asked(), isFalse, reason: 'typing alone sends no address anywhere');
    await tester.tap(find.text('Search streets and districts'));
    await tester.pumpAndSettle();
    expect(asked(), isTrue);
    expect(find.textContaining('© OpenStreetMap contributors'), findsWidgets);
    await tester.tap(find.text('Lozenets'));
    await tester.pumpAndSettle();
    expect(app.container.read(placesProvider).last.id, '42.67,23.33');
    await tester.tap(find.byTooltip('Places'));
    await tester.pumpAndSettle();
    await tester.tap(find.byTooltip('Rename Lozenets'));
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField).last, 'Home');
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();
    expect(readPlaces(app.env.store).shown.map((p) => p.name), ['Sofia', 'Home']);
  });

  testWidgets('where I am can be kept under a name', (tester) async {
    final app = await pumpApp(tester, fakeEnv(services, towns: ['sofia'], settings: {'here': '38.72,-9.14'}));
    await tester.tap(find.byTooltip('Places'));
    await tester.pumpAndSettle();
    await tester.tap(find.byTooltip('Keep this spot'));
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField).last, 'Office');
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();
    expect(app.container.read(placesProvider).map((p) => p.name), ['Here', 'Sofia', 'Office']);
    await tester.tap(find.byTooltip('Keep this spot'));
    await tester.pumpAndSettle();
    expect(find.text('Office is about here already. It gets this name.'), findsOneWidget);
  });

  testWidgets('settings: theme, units, notifications', (tester) async {
    final app = await pumpApp(tester, fakeEnv(services, towns: ['sofia']));
    await tester.tap(find.byTooltip('Settings'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('°C, km/h').last);
    await tester.pumpAndSettle();
    await tester.tap(find.text('°F, mph').last);
    await tester.pumpAndSettle();
    expect(app.container.read(reportProvider(FakeServices.place('sofia').id))!.units.temp, '°F');
    await tester.scrollUntilVisible(find.text('Aurora'), 200, scrollable: find.byType(Scrollable).last);
    await tester.tap(find.text('Aurora'));
    await tester.pumpAndSettle();
    expect(app.container.read(settingsProvider).get('theme'), 'aurora');
    app.platform.allowed = false;
    await tester.scrollUntilVisible(find.text('The day ahead'), 300, scrollable: find.byType(Scrollable).last);
    await tester.tap(find.text('Bad air'));
    await tester.pumpAndSettle();
    expect(app.container.read(settingsProvider).on('air'), isFalse);
    app.platform.allowed = true;
    await tester.tap(find.text('Bad air'));
    await tester.pumpAndSettle();
    expect(Settings.read(app.env.store).on('air'), isTrue);
  });

  /// Opens the air of the place that is shown.
  Future<void> openAir(WidgetTester tester) async {
    await tester.scrollUntilVisible(find.text('Air'), 200, scrollable: pageScroll());
    await tester.drag(pageScroll(), const Offset(0, -200)); // clear of the edge
    await tester.pumpAndSettle();
    await tester.tap(find.text('Air'));
    await tester.pumpAndSettle();
    await tester.scrollUntilVisible(find.text('Devices on the map'), 200, scrollable: pageScroll());
    await tester.pumpAndSettle();
  }

  Future<void> choose(WidgetTester tester, String from, String to) async {
    await tester.ensureVisible(find.text(from).last);
    await tester.tap(find.text(from).last);
    await tester.pumpAndSettle();
    await tester.tap(find.text(to).last);
    await tester.pumpAndSettle();
  }

  testWidgets('sources: chosen in the settings, asked for at once', (tester) async {
    final app = await pumpApp(tester, fakeEnv(services, towns: ['sofia']));
    await tester.tap(find.byTooltip('Settings'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Sources'));
    await tester.pumpAndSettle();
    await choose(tester, 'Automatic', 'ECMWF');
    expect(services.asked.where((u) => u.queryParameters['models'] == 'ecmwf_ifs025'), hasLength(1));
    await choose(tester, 'Calculated', "Measured, citizens' sensors");
    await choose(tester, 'Middle of those nearby', 'The nearest');
    tester.state<NavigatorState>(find.byType(Navigator)).pop();
    await tester.pumpAndSettle();
    await openAir(tester);
    expect(find.textContaining('away by Sensor 1 (Sensor.Community)'), findsOneWidget);
    expect(find.textContaining('The model says'), findsOneWidget);
    // The phone's position goes nowhere more exactly than before.
    expect(services.asked.where((u) => u.path.contains('/filter/')).map((u) => u.path), everyElement(contains('area=42.70,23.32,5')));
    // The same after a new start, without asking again.
    final before = services.asked.length;
    await pumpApp(tester, app.env);
    expect(services.asked, hasLength(before));
  });

  testWidgets('sources: when the devices cannot be asked, it says so', (tester) async {
    services.sensorsWork = false;
    await pumpApp(tester, fakeEnv(services, towns: ['sofia'], settings: {'air_source': 'sensors'}));
    await openAir(tester);
    expect(find.textContaining('Until then this is calculated'), findsOneWidget);
    services.sensorsWork = true;
    await pumpApp(tester, fakeEnv(services, towns: ['sofia'], settings: {'air_source': 'official', 'waqi_token': 'wrong'}));
    await openAir(tester);
    expect(find.textContaining('The official stations cannot be asked: Invalid key'), findsOneWidget);
    expect(find.textContaining('wrong'), findsNothing);
  });

  testWidgets('the map: tap a device, let it stand for the place', (tester) async {
    final app = await pumpApp(tester, fakeEnv(services, towns: ['sofia', 'london']));
    Future<void> openMap() async {
      await openAir(tester);
      await tester.tap(find.text('Devices on the map'));
      await tester.pumpAndSettle();
      await tester.pump(const Duration(milliseconds: 500));
      await tester.pumpAndSettle();
    }

    await openMap();
    expect(find.textContaining('5 devices'), findsOneWidget);
    expect(find.text('World Air Quality Index'), findsNothing, reason: 'there is no token');
    expect(find.text('© OpenStreetMap contributors'), findsOneWidget);
    await tester.tap(find.bySemanticsLabel(RegExp('^Sensor 4: ')));
    await tester.pumpAndSettle();
    expect(find.text('40 µg/m³'), findsOneWidget);
    await tester.tap(find.text('Use it for Sofia'));
    await tester.pumpAndSettle();
    expect(find.text('Stop using it for Sofia'), findsOneWidget);
    await tester.tap(find.byTooltip('Closer'));
    await tester.pump(const Duration(milliseconds: 500));
    await tester.pageBack();
    await tester.pumpAndSettle();
    expect(find.textContaining('away by Sensor 4 (Sensor.Community)'), findsOneWidget);
    final settings = app.container.read(settingsProvider);
    expect((settings.station(Place.idOf(42.70, 23.32)), settings.station(Place.idOf(51.51, -0.13))), ('sensors:4', ''));
  });

  testWidgets('the map: official stations with a token', (tester) async {
    await pumpApp(tester, fakeEnv(services, towns: ['sofia'], settings: {'waqi_token': 'token', 'air_source': 'official'}));
    await openAir(tester);
    await tester.tap(find.text('Devices on the map'));
    await tester.pumpAndSettle();
    await tester.pump(const Duration(milliseconds: 500));
    await tester.pumpAndSettle();
    expect(find.text('World Air Quality Index'), findsOneWidget);
    expect(find.textContaining('US index'), findsOneWidget);
  });

  testWidgets('large text, a small phone and a tablet have room', (tester) async {
    services.warning = File('../testdata/warning.xml').readAsStringSync();
    for (final (size, scale) in [(const Size(320, 568), 1.0), (const Size(360, 740), 2.0), (const Size(1000, 700), 1.3)]) {
      await pumpApp(tester, fakeEnv(services, towns: ['sofia', 'london', 'new-york'], settings: {'units': 'us'}), size: size, textScale: scale);
      await tester.scrollUntilVisible(find.text('Now'), 100, scrollable: pageScroll());
      await tester.ensureVisible(find.text('Now'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Now'));
      await tester.pumpAndSettle();
      for (var i = 0; i < 8; i++) {
        await tester.drag(find.byType(PageView), const Offset(0, -400), warnIfMissed: false);
        await tester.pumpAndSettle();
      }
      for (final sheet in ['Places', 'Settings']) {
        await tester.tap(find.byTooltip(sheet));
        await tester.pumpAndSettle();
        await tester.tapAt(const Offset(5, 5));
        await tester.pumpAndSettle();
      }
    }
  });

  testWidgets('buttons are large enough and have names', (tester) async {
    final handle = tester.ensureSemantics();
    await pumpApp(tester, fakeEnv(services, towns: ['sofia', 'london']));
    await expectLater(tester, meetsGuideline(labeledTapTargetGuideline));
    await expectLater(tester, meetsGuideline(textContrastGuideline));
    handle.dispose();
  });

  test('the drawings are those of the web page', () {
    final web = File('../web/src/dom.ts').readAsStringSync();
    for (final d in [...icons.values, for (final shapes in pictures.values) for (final (_, d) in shapes) d]) {
      expect(web, contains('"$d"'));
      expect(parsePath(d).getBounds().inflate(0.01).isEmpty, isFalse, reason: d);
      expect(const Rect.fromLTRB(0, 0, 24, 24).inflate(1).contains(parsePath(d).getBounds().center), isTrue);
    }
  });

  test('moving a place', () {
    var list = const PlaceList();
    for (final t in ['sofia', 'london', 'lisbon']) {
      list = list.add(FakeServices.place(t), 5);
    }
    List<String> names(PlaceList l) => [for (final p in l.shown) p.name];
    expect(names(list.move(2, 0, 9)), ['Lisbon', 'Sofia', 'London']);
    expect(names(list.move(0, 2, 9)), ['London', 'Lisbon', 'Sofia']);
    expect(names(list.move(0, 1, 9)), ['London', 'Sofia', 'Lisbon']);
    // Many times between the same two: the numbers run out, not the order.
    for (var i = 0; i < 200; i++) {
      final want = names(list)..insert(1, names(list).last)..removeLast();
      list = list.move(2, 1, 10 + i);
      expect(names(list), want);
    }
  });
}
