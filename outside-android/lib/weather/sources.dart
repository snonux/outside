/// Where the numbers come from, and how the gaps of one weather model are
/// closed; the twin of the sources in internal/weather/client.go, and of
/// fill.go.
library;

import 'tables.dart';

/// The ones chosen for a place; empty is the default.
class Sources {
  const Sources({this.model = '', this.air = '', this.station = ''});
  factory Sources.fromJson(Map<String, dynamic> j) =>
      Sources(model: j['model'] as String? ?? '', air: j['air'] as String? ?? '', station: j['station'] as String? ?? '');

  /// Keys of [Tables.models] and [Tables.airs].
  final String model, air;

  /// One device, whatever [air] says.
  final String station;

  Map<String, dynamic> toJson() => {if (model.isNotEmpty) 'model': model, if (air.isNotEmpty) 'air': air, if (station.isNotEmpty) 'station': station};

  /// With the defaults and what is not known left out, so that two ways
  /// of saying the same are equal.
  Sources known(Tables t) {
    String key(List<Choice> list, String key) => list.skip(1).any((c) => c.key == key) ? key : '';
    return Sources(model: key(t.models, model), air: key(t.airs, air), station: _station.hasMatch(station) ? station : '');
  }

  static final _station = RegExp(r'^(sensors|official):[0-9]{1,12}$');
  static bool isStation(String id) => _station.hasMatch(id);

  @override
  bool operator ==(Object other) => other is Sources && model == other.model && air == other.air && station == other.station;
  @override
  int get hashCode => Object.hash(model, air, station);
}

/// Closes the gaps of one answer with the values another has for the
/// same moments: hardly any model has everything (UV, the chance of rain,
/// pollen, ten days), and a gap would look like a zero.
Map<String, dynamic> fill(Map<String, dynamic> chosen, Map<String, dynamic> auto) {
  Map<String, dynamic> part(Map<String, dynamic> j, String name) => j[name] as Map<String, dynamic>? ?? const {};
  return {
    'timezone': chosen['timezone'],
    'utc_offset_seconds': chosen['utc_offset_seconds'],
    'current': {
      ...part(chosen, 'current'),
      for (final e in part(auto, 'current').entries)
        if (part(chosen, 'current')[e.key] == null) e.key: e.value,
    },
    for (final name in ['hourly', 'daily', 'minutely_15']) name: _series(part(chosen, name), part(auto, name)),
  };
}

Map<String, dynamic> _series(Map<String, dynamic> chosen, Map<String, dynamic> auto) {
  final times = chosen['time'] as List? ?? const [];
  if (times.isEmpty) return auto;
  final at = {for (final (i, t) in (auto['time'] as List? ?? const []).indexed) t: i};
  Object? value(Map<String, dynamic> from, String name, int? i) {
    final list = from[name] as List? ?? const [];
    return i == null || i >= list.length ? null : list[i];
  }

  return {
    for (final name in {...chosen.keys, ...auto.keys})
      name: [for (final (i, t) in times.indexed) value(chosen, name, i) ?? value(auto, name, at[t])],
  };
}
