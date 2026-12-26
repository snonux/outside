/// What the devices nearby add to the air of this hour; the twin of
/// internal/weather/measure.go. testdata/measured.json holds the two to
/// the same answers.
library;

import 'dart:math' as math;

import 'report.dart';
import 'stations.dart';
import 'tables.dart';

class Measurement {
  Measurement._();

  /// The pollutants that are measured.
  final Set<String> keys = {};

  /// The index without them, when there are some.
  double? calculated;

  /// Where the numbers are from, in words.
  String source = '';

  /// Puts what devices measure in the place of what the model calculates
  /// for this hour, one pollutant at a time: a dust sensor knows nothing
  /// of ozone, and an index without ozone would call a bad summer day
  /// good. The hours to come stay calculated, nobody can measure them.
  static Measurement into(Series air, {required Raw raw, required int now, required AirScale scale, required Options options, required Tables tables, required int? hour}) {
    final m = Measurement._();
    final stations = [for (final s in raw.stations) if (now - s.time <= 3 * 3600 && s.time - now <= 600) s];
    final chosen = raw.sources.station;
    final silent = chosen.isNotEmpty && stations.firstOrNull?.id != chosen;
    var i = air.hourAt(now);
    if (i < 0 && stations.isNotEmpty && hour != null) i = air.addHour(hour);
    final model = air.at(scale.variable(), i);
    final used = <String, Station>{};
    if (i >= 0) {
      for (final p in tables.pollutants) {
        m._one(p.key, i, air, stations, used, scale, options);
      }
    }
    if (m.keys.isEmpty) {
      m.source = _calculated(raw, silent, tables);
      return m;
    }
    if (model != null) m.calculated = round(model, 0);
    // The index anew: it is that of the worst pollutant.
    air.set(scale.variable(), i, [for (final p in tables.pollutants) air.or0(scale.variable(p.key), i)].fold(0.0, math.max));
    m.source = '${silent ? 'The device you chose is silent right now. ' : ''}${m._words(air, i, used.values, options, tables)}';
    return m;
  }

  void _one(String key, int i, Series air, List<Station> stations, Map<String, Station> used, AirScale scale, Options options) {
    var from = stations.where((s) => s.values.containsKey(key));
    if (options.pick == 'nearest') from = from.take(1); // they are in the order of their distance
    if (from.isEmpty) return;
    used.addAll({for (final s in from) s.id: s});
    final v = median([for (final s in from) s.values[key]!]);
    final index = scale.indexOf(key, v);
    if (index == null) return;
    keys.add(key);
    air
      ..set(key, i, v)
      ..set(scale.variable(key), i, index);
  }

  String _words(Series air, int i, Iterable<Station> used, Options options, Tables tables) {
    final names = [for (final p in tables.pollutants) if (keys.contains(p.key)) p.label];
    final rest = tables.pollutants.any((p) => !keys.contains(p.key) && air.at(p.key, i) != null);
    final what = names.length > 1 ? '${names.take(names.length - 1).join(', ')} and ${names.last}' : names.single;
    final far = used.reduce((a, b) => b.km > a.km || (b.km == a.km && b.id.compareTo(a.id) < 0) ? b : a);
    final network = tables.air(far.network).network;
    final miles = options.units == 'us' || options.units == 'uk';
    final distance = '${(miles ? far.km * 0.621371 : far.km).toStringAsFixed(1)} ${miles ? 'mi' : 'km'}';
    final text = used.length == 1
        ? '$what measured $distance away by ${far.name} ($network).'
        : options.pick == 'nearest'
            ? '$what measured by the nearest devices, within $distance ($network).'
            : '$what measured: the middle of ${used.length} devices within $distance ($network).';
    return rest ? '$text The rest is calculated.' : text;
  }

  /// Also why nothing was measured, when a source that measures was
  /// chosen.
  static String _calculated(Raw raw, bool silent, Tables tables) {
    final c = tables.air(raw.sources.air);
    const area = 'calculated by a model for the area';
    if (raw.stationsFail.isNotEmpty) return '${raw.stationsFail[0].toUpperCase()}${raw.stationsFail.substring(1)}. Until then this is $area.';
    if (silent) return 'The device you chose is silent right now, so this is $area.';
    if (c.network.isNotEmpty) return 'No device nearby reports right now, so this is $area.';
    final by = switch (c.domain) { 'cams_europe' => 'the European model', 'cams_global' => 'the global model', _ => 'a model' };
    return 'Calculated by $by for the area, not measured in your street.';
  }
}

/// The middle value: one broken device does not move it.
double median(List<double> values) {
  values.sort();
  final n = values.length;
  return (values[(n - 1) ~/ 2] + values[n ~/ 2]) / 2;
}

/// A station on the scale of the options, as a map shows it.
class Reading {
  const Reading(this.station, this.scale, this.index, this.band);

  factory Reading.of(Station s, Options options, Tables tables) {
    var scale = tables.scale(options);
    double? worst;
    for (final p in tables.pollutants) {
      final v = s.values[p.key];
      final index = v == null ? null : scale.indexOf(p.key, v);
      if (index != null && (worst == null || index > worst)) worst = index;
    }
    if (worst == null && s.us != null) {
      worst = s.us;
      scale = tables.us; // on a map only the US index of an official station is known
    }
    final index = worst == null ? null : round(worst, 0);
    return Reading(s, scale, index, index == null ? null : scale.band(index));
  }

  final Station station;
  final AirScale scale;
  final double? index;
  final Band? band;
}
