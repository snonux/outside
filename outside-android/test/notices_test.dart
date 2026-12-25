import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:outside/background/job.dart';
import 'package:outside/background/notices.dart';
import 'package:outside/state/settings.dart';
import 'package:outside/weather/report.dart';

import 'harness.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  const all = Settings({'warnings': '1', 'rain': '1', 'air': '1', 'morning': '1'});

  test('the job tells each thing once, and nothing that is off', () async {
    final services = FakeServices()..warning = File('../testdata/warning.xml').readAsStringSync();
    final env = fakeEnv(services, towns: ['sofia'], settings: all.values);
    final notes = (env.platform as FakePlatform).notes;
    expect(await look(env, themes()), isTrue);
    expect(notes.where((n) => n.contains('Yellow thunderstorm warning')), hasLength(1));
    final before = notes.length;
    await look(env, themes());
    expect(notes, hasLength(before));

    final off = fakeEnv(services, towns: ['sofia']);
    await look(off, themes());
    expect((off.platform as FakePlatform).notes, isEmpty);
    expect((off.platform as FakePlatform).widgetData!['temp'], endsWith('°'));
  });

  test('no network: try again; no place: nothing to do', () async {
    expect(await look(fakeEnv(FakeServices()..online = false, towns: ['sofia']), themes()), isFalse);
    expect(await look(fakeEnv(FakeServices()), themes()), isTrue);
  });

  test('when each is told', () async {
    fakeEnv(FakeServices());
    final kinds = <String>{};
    for (final town in FakeServices.towns.keys) {
      final raw = Raw.fromJson(readJson('../testdata/raw_$town.json'));
      for (var h = 0; h < 48; h++) {
        final r = buildReport(raw, DateTime.fromMillisecondsSinceEpoch((raw.fetched + h * 3600) * 1000), all.options, tables());
        final hour = r.local(r.now).hour;
        for (final n in notices(town, r, all)) {
          kinds.add(n.tag);
          expect(n.title, isNotEmpty);
          if (n.tag == 'rain') expect(r.wetFrom - r.now, lessThanOrEqualTo(3 * 3600));
          if (n.tag == 'morning') expect(hour, inInclusiveRange(6, 9));
          if (n.tag == 'air') expect(r.air!.index, greaterThan(r.air!.scale.alert));
          if (n.tag != 'warning') expect(hour, inInclusiveRange(6, 21), reason: 'no noise at night');
        }
      }
    }
    expect(kinds, containsAll(['rain', 'air', 'morning']));
  });
}
