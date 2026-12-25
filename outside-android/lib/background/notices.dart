/// What is worth a notification, as a plain function of the report: the
/// job (job.dart) shows what it returns.
library;

import 'dart:convert';

import '../state/settings.dart';
import '../state/store.dart';
import '../weather/report.dart';

class Notice {
  const Notice(this.key, this.tag, this.title, this.text);

  /// The same key is never shown twice.
  final String key;

  /// A newer notice of the same tag takes the older one's place.
  final String tag;
  final String title, text;
}

/// Everything there is to say about a place now, said before or not.
List<Notice> notices(String place, Report r, Settings settings) {
  final hour = r.local(r.now).hour;
  // At night only what cannot wait.
  final awake = hour >= 7 && hour < 22;
  final today = r.date(r.now);
  final out = <Notice>[];

  if (settings.on('warnings')) {
    for (final a in r.alerts) {
      if (!awake && a.level < 3) continue;
      final times = [if (a.from > r.now) 'from ${r.stamp(a.from)}', if (a.to > 0) 'until ${r.stamp(a.to)}'].join(' ');
      // The id of a message changes with each update; what it says not.
      out.add(Notice('warning ${a.title} ${a.severity} ${a.from ~/ 86400}', 'warning ${a.title}', a.title,
          ['$place${times.isEmpty ? '' : ', $times'}', if (a.advice.isNotEmpty) a.advice].join('. ')));
    }
  }
  if (settings.on('rain') && awake && r.wetFrom > 0 && r.wetFrom - r.now <= 3 * 3600) {
    // Showers come and go: once in six hours is enough.
    out.add(Notice('rain ${r.wetFrom ~/ (6 * 3600)}', 'rain', r.headline, place));
  }
  final air = r.air;
  if (settings.on('air') && awake && air != null) {
    final limit = settings.on('sensitive') ? air.scale.alertSensitive : air.scale.alert;
    if (air.index > limit) {
      out.add(Notice('air $today', 'air', 'Air: ${air.band.label.toLowerCase()} (${air.index.round()})',
          ['$place. ${air.advice}', if (air.cleanest.isNotEmpty) 'Cleanest ${air.cleanest}.'].join(' ')));
    }
  }
  if (settings.on('morning') && hour >= 6 && hour < 10 && r.days.isNotEmpty) {
    final d = r.days.first;
    out.add(Notice('morning $today', 'morning', '$place: ${d.min.round()}° to ${d.max.round()}°',
        ['${r.headline}.', if (d.airText.isNotEmpty) 'Air at worst ${d.airText.toLowerCase()}.', if (d.uv >= 3) 'UV up to ${d.uv.round()}.'].join(' ')));
  }
  return out;
}

const _file = 'told.json';

/// Those of [all] that were not shown before; from now on they were.
List<Notice> untold(Store store, List<Notice> all) {
  List<String> told;
  try {
    told = (jsonDecode(store.read(_file) ?? '[]') as List).cast<String>().toList();
  } on Exception {
    told = [];
  }
  final out = [for (final n in all) if (!told.contains(n.key)) n];
  if (out.isEmpty) return out;
  told.addAll(out.map((n) => n.key));
  store.write(_file, jsonEncode(told.length > 60 ? told.sublist(told.length - 60) : told));
  return out;
}
