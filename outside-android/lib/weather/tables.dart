/// The weather codes and the health scales (assets/shared, copies of
/// shared/ in the repository root, which the Go side reads too).
library;

import 'dart:convert';

import 'package:flutter/services.dart';

import 'report.dart' show Options;

class Code {
  const Code(this.text, this.icon, this.wet, this.rank);
  final String text, icon, wet;
  final int rank;
}

class Band {
  Band(Map<String, dynamic> j)
      : key = j['key'] as String,
        label = j['label'] as String,
        top = (j['top'] as num).toDouble(),
        advice = j['advice'] as String,
        sensitive = j['sensitive'] as String;
  final String key, label, advice, sensitive;
  final double top;
}

/// One air quality index.
class AirScale {
  AirScale(this.key, Map<String, dynamic> j)
      : label = j['label'] as String,
        bands = [for (final b in j['bands'] as List) Band(b as Map<String, dynamic>)],
        alert = (j['alert'] as num).toDouble(),
        alertSensitive = (j['alert_sensitive'] as num).toDouble(),
        _breaks = {for (final e in (j['breaks'] as Map<String, dynamic>).entries) e.key: _numbers(e.value)};
  final String key, label;
  final List<Band> bands;

  /// Above this a notification is due.
  final double alert, alertSensitive;

  /// The index at some concentrations of each pollutant; "points" are the
  /// values of the index.
  final Map<String, List<double>> _breaks;

  /// A concentration in µg/m³ on this scale.
  double? indexOf(String pollutant, double v) {
    final from = _breaks[pollutant];
    return from == null || v < 0 ? null : between(from, _breaks['points']!, v);
  }

  /// Open-Meteo's name for the index, or for that of one pollutant.
  String variable([String pollutant = '']) => '${key == 'us' ? 'us_aqi' : 'european_aqi'}${pollutant.isEmpty ? '' : '_$pollutant'}';

  Band band(double index) => bands.firstWhere((b) => index <= b.top, orElse: () => bands.last);
}

List<double> _numbers(Object? list) => [for (final v in list as List? ?? const []) (v as num).toDouble()];

/// Reads a table of points: [from] says where v lies, [to] what it is
/// there. Beyond the last point it goes on as steeply as before.
double between(List<double> from, List<double> to, double v) {
  var i = 0;
  while (i < from.length - 2 && v > from[i + 1]) {
    i++;
  }
  return to[i] + (to[i + 1] - to[i]) * (v - from[i]) / (from[i + 1] - from[i]);
}

/// One of the sources a person can choose from (shared/sources.json).
class Choice {
  Choice(Map<String, dynamic> j)
      : key = j['key'] as String,
        label = j['label'] as String,
        about = j['about'] as String? ?? '',
        id = j['id'] as String? ?? '',
        domain = j['domain'] as String? ?? '',
        network = j['network'] as String? ?? '';
  final String key, label, about;

  /// Open-Meteo's name for a weather model, and for an air model.
  final String id, domain;

  /// Who measures; empty: calculated.
  final String network;
}

class Named {
  Named(Map<String, dynamic> j)
      : key = j['key'] as String,
        label = j['label'] as String? ?? '',
        about = j['about'] as String? ?? '',
        from = _numbers(j['from']);
  final String key, label, about;
  final List<double> from;
}

class UvBand {
  UvBand(Map<String, dynamic> j)
      : label = j['label'] as String,
        color = j['color'] as String,
        top = (j['top'] as num).toDouble(),
        advice = j['advice'] as String;
  final String label, color, advice;
  final double top;
}

class Tables {
  Tables(Map<String, dynamic> codes, Map<String, dynamic> health, Map<String, dynamic> sources)
      : _codes = {
          for (final e in (codes['codes'] as Map<String, dynamic>).entries)
            int.parse(e.key): Code(e.value['text'] as String, e.value['icon'] as String, e.value['wet'] as String, e.value['rank'] as int),
        },
        eu = AirScale('eu', health['eu'] as Map<String, dynamic>),
        us = AirScale('us', health['us'] as Map<String, dynamic>),
        pollutants = [for (final p in health['pollutants'] as List) Named(p as Map<String, dynamic>)],
        pollen = [for (final p in health['pollen']['types'] as List) Named(p as Map<String, dynamic>)],
        pollenLevels = (health['pollen']['levels'] as List).cast<String>(),
        pollenColors = (health['pollen']['colors'] as List).cast<String>(),
        models = _choices(sources['models']),
        airs = _choices(sources['air']),
        picks = _choices(sources['picks']),
        sensorTypes = (sources['sensor_types'] as List).join(','),
        waqiPoints = _numbers(sources['waqi']['points']),
        waqiParts = {
          for (final e in (sources['waqi'] as Map<String, dynamic>).entries)
            if (e.key != 'points') e.key: Named(e.value as Map<String, dynamic>),
        },
        _uv = [for (final u in health['uv'] as List) UvBand(u as Map<String, dynamic>)];

  static Future<Tables> load(AssetBundle bundle) async => Tables(
        jsonDecode(await bundle.loadString('assets/shared/codes.json')) as Map<String, dynamic>,
        jsonDecode(await bundle.loadString('assets/shared/health.json')) as Map<String, dynamic>,
        jsonDecode(await bundle.loadString('assets/shared/sources.json')) as Map<String, dynamic>,
      );

  final Map<int, Code> _codes;
  final AirScale eu, us;
  final List<Named> pollutants, pollen;
  final List<String> pollenLevels, pollenColors;
  final List<UvBand> _uv;

  static List<Choice> _choices(Object? list) => [for (final c in list as List) Choice(c as Map<String, dynamic>)];

  /// What there is to choose from; the first is the default.
  final List<Choice> models, airs, picks;

  /// The dust sensors of Sensor.Community, for its address.
  final String sensorTypes;

  /// How to get back from an index of aqicn.org to a concentration.
  final List<double> waqiPoints;
  final Map<String, Named> waqiParts;

  Choice model(String key) => models.firstWhere((c) => c.key == key, orElse: () => models.first);
  Choice air(String key) => airs.firstWhere((c) => c.key == key, orElse: () => airs.first);

  AirScale scale(Options o) => o.index == 'us' || (o.index != 'eu' && o.units == 'us') ? us : eu;

  Code code(int code) => _codes[code] ?? const Code('Unknown', 'cloud', '', 0);
  UvBand uv(double index) => _uv.firstWhere((b) => index.round() <= b.top, orElse: () => _uv.last);
}
