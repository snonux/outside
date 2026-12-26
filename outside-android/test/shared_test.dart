/// The app against what it shares with the Go side: the tables and the
/// golden reports. When a report here differs, one of the two languages
/// was changed without the other.
library;

import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:outside/places/places.dart';
import 'package:outside/weather/address.dart';
import 'package:outside/weather/alerts.dart';
import 'package:outside/weather/measure.dart';
import 'package:outside/weather/report.dart';
import 'package:outside/weather/sources.dart';
import 'package:outside/weather/stations.dart';
import 'harness.dart';
import 'package:timezone/data/latest.dart' as tz;




/// A report in the form the Go side writes it.
Map<String, dynamic> asJson(Report r) {
  Map<String, dynamic> hour(Hour h) => {
        'time': h.time, 'temp': h.temp, 'feels': h.feels, 'humidity': h.humidity, 'dew': h.dew, 'prob': h.prob, 'rain': h.rain,
        'snow': h.snow, 'code': h.code, 'text': h.text, 'icon': h.icon, 'day': h.day, 'cloud': h.cloud, 'pressure': h.pressure,
        'visibility': h.visibility, 'wind': h.wind, 'gust': h.gust, 'degrees': h.degrees, 'compass': h.compass, 'uv': h.uv, 'air': h.air,
        if (h.airBand.isNotEmpty) 'air_band': h.airBand,
      };
  final a = r.air;
  return {
    'fetched': r.fetched, 'now': r.now, 'zone': r.zone, 'clock': r.hours24 ? 24 : 12,
    'units': {'temp': r.units.temp, 'wind': r.units.wind, 'rain': r.units.rain, 'snow': r.units.snow, 'visibility': r.units.visibility},
    'current': hour(r.current), 'headline': r.headline, 'soon': {'text': r.soon.text, 'rain': r.soon.rain}, 'yesterday': r.yesterday,
    'best': {'from': r.best.from, 'to': r.best.to, 'text': r.best.text}, 'now_index': r.nowIndex,
    'hours': [for (final h in r.hours.take(30)) hour(h)],
    'days': [
      for (final d in r.days)
        {
          'time': d.time, 'date': d.date, 'name': d.name, 'max': d.max, 'min': d.min, 'code': d.code, 'text': d.text, 'icon': d.icon,
          'prob': d.prob, 'rain': d.rain, 'snow': d.snow, 'wind': d.wind, 'gust': d.gust, 'uv': d.uv, 'uv_text': d.uvText,
          'uv_band': d.uvBand, 'sunrise': d.sunrise, 'sunset': d.sunset, 'air': d.air,
          if (d.airText.isNotEmpty) 'air_text': d.airText, if (d.airBand.isNotEmpty) 'air_band': d.airBand,
        },
    ],
    'air': a == null
        ? null
        : {
            'scale': a.scale.key, 'scale_label': a.scale.label, 'index': a.index, 'band': a.band.key, 'text': a.band.label,
            'main': a.main, 'advice': a.advice, 'cleanest': a.cleanest, 'source': a.source, 'measured': a.measured, 'calculated': a.calculated,
            'pollutants': [
              for (final p in a.pollutants)
                {'key': p.key, 'label': p.label, 'about': p.about, 'value': p.value, 'index': p.index, 'band': p.band, 'text': p.text, 'measured': p.measured},
            ],
          },
    'pollen': [for (final p in r.pollen) {'label': p.label, 'value': p.value, 'level': p.level, 'text': p.text, 'band': p.band}],
    'moon': {'phase': r.moonPhase, 'text': r.moonText}, 'alerts': [for (final x in r.alerts) x.toJson()], 'alerts_ok': r.alertsOk, 'model': r.model,
  };
}

void main() {
  setUpAll(tz.initializeTimeZones);

  test('the copies of the shared files are up to date', () {
    for (final f in ['themes', 'codes', 'health', 'sources']) {
      expect(File('assets/shared/$f.json').readAsStringSync(), File('../shared/$f.json').readAsStringSync(), reason: 'run `just shared`');
    }
  });

  test('the same reports as the Go side', () {
    final rows = jsonDecode(File('../testdata/golden.json').readAsStringSync()) as List;
    expect(rows.length, greaterThan(20));
    for (final row in rows.cast<Map<String, dynamic>>()) {
      final raw = Raw.fromJson(readJson('../testdata/${row['file']}'));
      final r = buildReport(raw, DateTime.fromMillisecondsSinceEpoch((row['now'] as int) * 1000),
          Options(units: row['units'] as String, index: row['index'] as String, sensitive: row['sensitive'] as bool), tables());
      expect(asJson(r), row['report'], reason: '${row['file']} ${row['units']} ${row['now']}');
    }
  });

  test('the same air from the same devices', () {
    final rows = jsonDecode(File('../testdata/measured.json').readAsStringSync()) as List;
    final sofia = readJson('../testdata/raw_sofia.json');
    for (final row in rows.cast<Map<String, dynamic>>()) {
      final raw = Raw.fromJson({...sofia, 'sources': row['sources'], 'stations': row['stations'], 'stations_fail': row['stations_fail']});
      final r = buildReport(raw, DateTime.fromMillisecondsSinceEpoch((row['now'] as int) * 1000),
          Options(units: row['units'] as String, pick: row['pick'] as String? ?? 'median'), tables());
      final got = {'model': r.model, 'air': asJson(r)['air'], 'hour': r.hours[r.nowIndex].air, 'next': r.hours[r.nowIndex + 1].air, 'day': r.days.first.air};
      expect(got, {for (final k in got.keys) k: row[k]}, reason: '${row['sources']} ${row['pick']}');
    }
  });

  test('devices alone make a report of the air', () {
    final row = (jsonDecode(File('../testdata/measured.json').readAsStringSync()) as List).first as Map<String, dynamic>;
    final raw = Raw.fromJson({...readJson('../testdata/raw_delhi.json'), 'air': null, 'sources': row['sources']});
    final near = [for (final s in row['stations'] as List) Station.fromJson({...s as Map<String, dynamic>, 'time': raw.fetched})];
    final r = buildReport(Raw(fetched: raw.fetched, forecast: raw.forecast, sources: raw.sources, stations: near),
        DateTime.fromMillisecondsSinceEpoch(raw.fetched * 1000), const Options(), tables());
    expect((r.air!.index, r.air!.calculated, r.air!.pollutants.length), (44, null, 2));
  });

  test('what the services with the measurements say', () {
    final f = readJson('../testdata/stations.json');
    expect([for (final s in parseSensors(f['sensors'])) s.toJson()], f['want_sensors']);
    expect([for (final s in parseOfficial(f['bounds'] as List)) s.toJson()], f['want_bounds']);
    final feed = parseFeed(f['feed'] as Map<String, dynamic>, tables());
    expect(feed.toJson(), f['want_feed']);
    expect(Reading.of(feed, const Options(), tables()).scale.key, 'eu');
    expect(Reading.of(parseOfficial(f['bounds'] as List).single, const Options(), tables()).scale.key, 'us');
  });

  test('the gaps of a model are closed', () {
    final both = fill({'timezone': 'X', 'hourly': {'time': [1, 2, 3], 'a': [5, null, null]}}, {'hourly': {'time': [2, 3], 'a': [7, null], 'uv': [1, 2]}, 'current': {'b': 1}});
    expect(both['hourly'], {'time': [1, 2, 3], 'a': [5, 7, null], 'uv': [null, 1, 2]});
    expect(both['current'], {'b': 1});
  });

  test('a forecast that is too old says so', () {
    final raw = Raw.fromJson(readJson('../testdata/raw_sofia.json'));
    final late = DateTime.fromMillisecondsSinceEpoch(raw.fetched * 1000).add(const Duration(days: 20));
    expect(() => buildReport(raw, late, const Options(), tables()), throwsA(isA<Expired>()));
  });

  test('what is kept reads as it was', () {
    final raw = Raw.fromJson(readJson('../testdata/raw_sofia.json'));
    final again = Raw.fromJson(jsonDecode(raw.encode()) as Map<String, dynamic>);
    final now = DateTime.fromMillisecondsSinceEpoch(raw.fetched * 1000);
    expect(asJson(buildReport(again, now, const Options(), tables())), asJson(buildReport(raw, now, const Options(), tables())));
  });

  test('merging lists of places', () {
    for (final c in (readJson('../testdata/sync.json')['cases'] as List).cast<Map<String, dynamic>>()) {
      List<Place> side(String key) => [for (final p in c[key] as List) Place.fromJson(p as Map<String, dynamic>)];
      final a = side('a'), b = side('b'), want = side('want');
      expect(PlaceList.merge(a, b), want, reason: c['name'] as String);
      expect(PlaceList.merge(b, a), want, reason: c['name'] as String);
    }
  });

  test('addresses', () {
    final f = readJson('../testdata/addresses.json');
    final got = [for (final p in parseAddresses(f['answer'])) {'name': p.name, 'region': p.region, 'country': p.country, 'lat': p.lat, 'lon': p.lon}];
    expect(got, f['want']);
  });

  test('a name of one\'s own', () {
    final p = Place.at('Sofia', '', '', 42.7, 23.32);
    final list = const PlaceList().add(p, 1000);
    final q = list.rename(list.shown.first, '  My\nhome ', 500).shown.first;
    expect((q.name, q.id, q.updated), ('My home', p.id, 1001));
    expect(identical(list.rename(list.shown.first, ' \n', 2000), list), isTrue);
    expect(utf8.encode(cleanName('𓀀' * 99)).length, lessThanOrEqualTo(200));
  });

  test('a warning', () {
    final xml = File('../testdata/warning.xml').readAsStringSync();
    final a = parseCap(xml, 42.7, 23.32)!;
    expect([a.title, a.severity, a.to - a.from, a.area], ['Yellow thunderstorm warning', 'moderate', 6 * 3600, 'The whole region']);
    expect(parseCap(xml, 48, 11), isNull, reason: 'elsewhere');
    for (final (from, to) in [('Alert</msgType>', 'Cancel</msgType>'), ('>Actual<', '>Test<'), ('>Met<', '>Safety<'), ('>Future<', '>Past<')]) {
      expect(parseCap(xml.replaceFirst(from, to), 42.7, 23.32), isNull, reason: to);
    }
    final bare = xml.replaceAll(RegExp('<headline>.*?</headline>', dotAll: true), '').replaceAll(RegExp('<event>.*?</event>', dotAll: true), '<event>Issue</event>');
    expect(parseCap(bare, 42.7, 23.32)!.title, 'Official warning');
    expect(() => parseCap('<alert><info>', 0, 0), throwsFormatException);
  });
}
