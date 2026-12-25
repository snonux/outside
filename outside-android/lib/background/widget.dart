/// What the home screen widget shows (OutsideWidget.kt draws it).
library;

import '../ui/palette.dart';
import '../weather/report.dart';

Map<String, Object> widgetData(String place, Report r, Palette p) {
  final air = r.air;
  final today = r.days.isEmpty ? null : r.days.first;
  return {
    'ground': p.surface.toARGB32(),
    'text': p.text.toARGB32(),
    'muted': p.muted.toARGB32(),
    'airColor': (air == null ? p.muted : p.band(air.band.key)).toARGB32(),
    'temp': '${r.current.temp.round()}°',
    'title': [place, if (today != null) '${today.min.round()}° to ${today.max.round()}°'].join('  '),
    'line': r.soon.text.isNotEmpty ? r.soon.text : r.headline,
    'air': air == null ? '' : 'Air ${air.band.label.toLowerCase()} ${air.index.round()}',
    'age': 'at ${r.clock(r.fetched)}',
  };
}
