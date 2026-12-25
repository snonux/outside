/// The weather codes and the health scales (assets/shared, copies of
/// shared/ in the repository root, which the Go side reads too).
library;

import 'dart:convert';

import 'package:flutter/services.dart';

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
        alertSensitive = (j['alert_sensitive'] as num).toDouble();
  final String key, label;
  final List<Band> bands;

  /// Above this a notification is due.
  final double alert, alertSensitive;

  Band band(double index) => bands.firstWhere((b) => index <= b.top, orElse: () => bands.last);
}

class Named {
  Named(Map<String, dynamic> j)
      : key = j['key'] as String,
        label = j['label'] as String,
        about = j['about'] as String? ?? '',
        from = [for (final v in j['from'] as List? ?? const []) (v as num).toDouble()];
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
  Tables(Map<String, dynamic> codes, Map<String, dynamic> health)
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
        _uv = [for (final u in health['uv'] as List) UvBand(u as Map<String, dynamic>)];

  static Future<Tables> load(AssetBundle bundle) async => Tables(
        jsonDecode(await bundle.loadString('assets/shared/codes.json')) as Map<String, dynamic>,
        jsonDecode(await bundle.loadString('assets/shared/health.json')) as Map<String, dynamic>,
      );

  final Map<int, Code> _codes;
  final AirScale eu, us;
  final List<Named> pollutants, pollen;
  final List<String> pollenLevels, pollenColors;
  final List<UvBand> _uv;

  Code code(int code) => _codes[code] ?? const Code('Unknown', 'cloud', '', 0);
  UvBand uv(double index) => _uv.firstWhere((b) => index.round() <= b.top, orElse: () => _uv.last);
}
