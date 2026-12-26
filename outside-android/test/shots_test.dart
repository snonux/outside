/// The phone screenshots of the store page and the README, drawn by the
/// app itself on made-up weather. Only with a directory to write to:
///   OUTSIDE_SHOTS=fastlane/metadata/android/en-US/images/phoneScreenshots flutter test test/shots_test.dart
@TestOn('linux')
library;

import 'dart:io';
import 'dart:ui' as ui;

import 'package:flutter/material.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter_test/flutter_test.dart';

import 'harness.dart';

void main() {
  final dir = Platform.environment['OUTSIDE_SHOTS'] ?? '';

  Future<void> shoot(WidgetTester tester, String name) async {
    final layer = tester.binding.renderViews.first.debugLayer! as OffsetLayer;
    await tester.runAsync(() async {
      final image = await layer.toImage(Offset.zero & (tester.view.physicalSize), pixelRatio: 1);
      final png = await image.toByteData(format: ui.ImageByteFormat.png);
      File('$dir/$name.png')
        ..createSync(recursive: true)
        ..writeAsBytesSync(png!.buffer.asUint8List());
    });
  }

  testWidgets('shots', skip: dir.isEmpty, (tester) async {
    await tester.runAsync(loadFonts);
    // 1080 x 2340, as a usual phone.
    tester.view.devicePixelRatio = 2.625;
    const size = Size(1080 / 2.625, 2340 / 2.625);
    debugDisableShadows = false;
    final services = FakeServices()..warning = File('../testdata/warning.xml').readAsStringSync();
    const towns = ['sofia', 'london', 'lisbon', 'reykjavik'];
    final page = find.byWidgetPredicate((w) => w is Scrollable && w.axisDirection == AxisDirection.down).first;

    await pumpApp(tester, fakeEnv(services, towns: towns), size: size);
    await shoot(tester, '1');
    services.warning = null;
    await pumpApp(tester, fakeEnv(services, towns: ['lisbon', 'sofia'], settings: {'theme': 'dusk'}), size: size);
    await tester.drag(page, const Offset(0, -330));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Today'));
    await tester.pumpAndSettle();
    await shoot(tester, '2');
    await pumpApp(tester, fakeEnv(services, towns: ['delhi', 'london', 'sofia'], settings: {'theme': 'dark'}), size: size);
    await tester.scrollUntilVisible(find.text('Air'), 300, scrollable: page);
    await tester.tap(find.text('Air'));
    await tester.pumpAndSettle();
    await tester.drag(page, const Offset(0, -1200));
    await tester.pumpAndSettle();
    await shoot(tester, '3');
    await pumpApp(tester, fakeEnv(services, towns: towns, settings: {'theme': 'aurora'}), size: size);
    await tester.tap(find.byTooltip('Settings'));
    await tester.pumpAndSettle();
    await shoot(tester, '4');
    await pumpApp(tester, fakeEnv(services, towns: towns, settings: {'theme': 'golden-hour'}), size: size);
    await tester.tap(find.byTooltip('Places'));
    await tester.pumpAndSettle();
    await shoot(tester, '5');
    if (Platform.environment['OUTSIDE_SHOTS_MORE'] != null) {
      services.warning = File('../testdata/warning.xml').readAsStringSync();
      await pumpApp(tester, fakeEnv(services, towns: towns, settings: {'units': 'us'}), size: const Size(360, 740), textScale: 2);
      await shoot(tester, 'large');
      await pumpApp(tester, fakeEnv(services, towns: towns), size: const Size(320, 568));
      await shoot(tester, 'small');
      await pumpApp(tester, fakeEnv(services), size: size);
      await shoot(tester, 'empty');
      services.warning = null;
      for (final (name, scale) in [('map', 1.0), ('map-large', 2.0)]) {
        await pumpApp(tester, fakeEnv(services, towns: towns, settings: {'theme': 'dark', 'air_source': 'sensors', 'station:42.70,23.32': 'sensors:3'}), size: size, textScale: scale);
        await tester.scrollUntilVisible(find.text('Air'), 300, scrollable: page);
        await tester.ensureVisible(find.text('Air'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Air'));
        await tester.pumpAndSettle();
        await tester.scrollUntilVisible(find.text('Devices on the map'), 200, scrollable: page);
        await tester.pumpAndSettle();
        await shoot(tester, '$name-air');
        await tester.tap(find.text('Devices on the map'));
        await tester.pumpAndSettle();
        await tester.pump(const Duration(milliseconds: 500));
        await tester.pumpAndSettle();
        await shoot(tester, name);
      }
      await pumpApp(tester, fakeEnv(services, towns: towns, settings: {'air_source': 'official', 'theme': 'light'}), size: size);
      await tester.tap(find.byTooltip('Settings'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Sources'));
      await tester.pumpAndSettle();
      await shoot(tester, 'sources');
    }
    debugDisableShadows = true;
  });
}
