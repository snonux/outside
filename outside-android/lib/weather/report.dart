/// A report: everything a screen shows about one place, in the chosen
/// units and, where it can be, in words. The Dart twin of
/// internal/weather/report.go and words.go; testdata/golden.json holds
/// the two to the same answers. Change them together.
library;

import 'dart:convert';
import 'dart:math' as math;

import 'package:timezone/timezone.dart' as tz;

import 'alerts.dart';
import 'measure.dart';
import 'sources.dart';
import 'stations.dart';
import 'tables.dart';

/// The choices that change what a report says.
class Options {
  const Options({this.units = 'metric', this.index = 'auto', this.sensitive = false, this.pick = 'median'});
  final String units, index;

  /// Which of the devices nearby counts: median, nearest.
  final String pick;

  @override
  bool operator ==(Object other) => other is Options && units == other.units && index == other.index && sensitive == other.sensitive && pick == other.pick;
  @override
  int get hashCode => Object.hash(units, index, sensitive, pick);
  final bool sensitive;
}

/// One fetch of a place, as the services sent it; this is what is kept.
class Raw {
  const Raw({
    required this.fetched, required this.forecast, this.air, this.alerts = const [], this.alertsOk = false,
    this.sources = const Sources(), this.stations = const [], this.stationsFail = '',
  });

  factory Raw.fromJson(Map<String, dynamic> j) => Raw(
        fetched: j['fetched'] as int,
        forecast: j['forecast'] as Map<String, dynamic>,
        air: j['air'] as Map<String, dynamic>?,
        alerts: [for (final a in j['alerts'] as List? ?? const []) Alert.fromJson(a as Map<String, dynamic>)],
        alertsOk: j['alerts_ok'] as bool? ?? false,
        sources: Sources.fromJson(j['sources'] as Map<String, dynamic>? ?? const {}),
        stations: [for (final s in j['stations'] as List? ?? const []) Station.fromJson(s as Map<String, dynamic>)],
        stationsFail: j['stations_fail'] as String? ?? '',
      );

  final int fetched; // unix seconds
  final Map<String, dynamic> forecast;
  final Map<String, dynamic>? air;
  final List<Alert> alerts;
  final bool alertsOk;

  /// Those the rest is from; the devices nearby, when one of the sources
  /// measures; and why there are none.
  final Sources sources;
  final List<Station> stations;
  final String stationsFail;

  String encode() => jsonEncode({
        'fetched': fetched,
        'forecast': forecast,
        'air': ?air,
        'alerts': [for (final a in alerts) a.toJson()],
        'alerts_ok': alertsOk,
        'sources': sources.toJson(),
        'stations': [for (final s in stations) s.toJson()],
        'stations_fail': stationsFail,
      });

  Raw withAir(Map<String, dynamic>? other) => Raw(
      fetched: fetched, forecast: forecast, air: other, alerts: alerts, alertsOk: alertsOk, sources: sources, stations: stations, stationsFail: stationsFail);
}

class Units {
  const Units(this.temp, this.wind, this.rain, this.snow, this.visibility);

  factory Units.of(String system) => switch (system) {
        'metric-ms' => const Units('°C', 'm/s', 'mm', 'cm', 'km'),
        'uk' => const Units('°C', 'mph', 'mm', 'cm', 'mi'),
        'us' => const Units('°F', 'mph', 'in', 'in', 'mi'),
        _ => const Units('°C', 'km/h', 'mm', 'cm', 'km'),
      };

  final String temp, wind, rain, snow, visibility;
}

/// One hour, and also the present moment.
class Hour {
  Hour({
    required this.time, required this.temp, required this.feels, required this.humidity, required this.dew, required this.prob,
    required this.rain, required this.snow, required this.code, required this.text, required this.icon, required this.day,
    required this.cloud, required this.pressure, required this.visibility, required this.wind, required this.gust,
    required this.degrees, required this.uv, this.air, this.airBand = '',
  });

  final int time;
  double temp, feels, dew, prob, rain, snow, pressure, visibility, wind, gust, uv;
  final double humidity, cloud, degrees;
  final int code;
  final String text, icon;
  final bool day;

  /// The index of the chosen scale; null: no data.
  double? air;
  String airBand;

  String get compass => compassOf(degrees);
}

class Day {
  Day({
    required this.time, required this.date, required this.name, required this.max, required this.min, required this.text, required this.icon,
    required this.code, required this.prob, required this.rain, required this.snow, required this.wind, required this.gust,
    required this.uv, required this.uvText, required this.uvBand, required this.sunrise, required this.sunset,
  });

  final int time;
  final String date;
  String name;
  double max, min, rain, snow, wind, gust;
  final String text, icon, uvText, uvBand;
  final int code, sunrise, sunset; // 0: the sun does not rise or set
  final double prob, uv;
  double? air;
  String airText = '', airBand = '';
}

/// The rain of the next two hours in steps of 15 minutes.
class Soon {
  const Soon(this.text, this.rain);
  final String text;
  final List<double> rain;
}

/// A stretch of time worth knowing; [from] is 0 when there is none.
class Window {
  const Window([this.text = '', this.from = 0, this.to = 0]);
  final String text;
  final int from, to;
}

class Pollutant {
  const Pollutant(this.key, this.label, this.about, this.value, this.index, this.band, this.text, {this.measured = false});

  /// By a device, not calculated.
  final bool measured;
  final String key, label, about, band, text;
  final double value, index;
}

class Air {
  const Air({
    required this.scale, required this.index, required this.band, required this.main, required this.advice,
    required this.cleanest, required this.pollutants, this.source = '', this.measured = false, this.calculated,
  });

  /// Where the numbers are from, in words.
  final String source;
  final bool measured;

  /// What the model says, when [index] is from a device.
  final double? calculated;
  final AirScale scale;
  final double index;
  final Band band;
  final String main, advice, cleanest;
  final List<Pollutant> pollutants;
}

/// One plant's pollen today. [level] is 0 to 4; -1: it has no classes.
class Pollen {
  const Pollen(this.label, this.value, this.level, this.text, this.band);
  final String label, text, band;
  final double value;
  final int level;
}

/// What is kept is too old to say anything about now.
class Expired implements Exception {
  const Expired();
  @override
  String toString() => 'The saved forecast is too old';
}

class Report {
  Report._(this.fetched, this.now, this.zone, this.location, this.units, this.hours24);
  final int fetched, now;
  final String zone;
  final tz.Location location;
  final Units units;
  final bool hours24;

  late Hour current;
  late int nowIndex;
  final List<Hour> hours = [];
  final List<Day> days = [];
  String headline = '', yesterday = '';

  /// The weather model chosen; empty: automatic.
  String model = '';

  /// When rain begins within the next 24 hours; 0: it does not, or it
  /// rains already. For the notifications.
  int wetFrom = 0;
  Soon soon = const Soon('', []);
  Window best = const Window();
  Air? air;
  final List<Pollen> pollen = [];
  late double moonPhase;
  late String moonText;
  List<Alert> alerts = const [];
  bool alertsOk = false;

  tz.TZDateTime local(int unix) => tz.TZDateTime.fromMillisecondsSinceEpoch(location, unix * 1000);

  String date(int unix) => _date(local(unix));

  /// A time of day as the clocks of the place show it. [short] leaves
  /// out the minutes of a full hour where that is usual.
  String clock(int unix, {bool short = false}) {
    final t = local(unix);
    final mm = t.minute.toString().padLeft(2, '0');
    if (hours24) return '${t.hour.toString().padLeft(2, '0')}:$mm';
    final h = t.hour % 12 == 0 ? 12 : t.hour % 12;
    final half = t.hour < 12 ? 'am' : 'pm';
    return short && t.minute == 0 ? '$h $half' : '$h:$mm $half';
  }

  static const weekdays = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];
  String weekday(int unix) => weekdays[local(unix).weekday - 1];

  /// A time with its day when that is not today.
  String stamp(int unix) => date(unix) == date(now) ? clock(unix) : '${weekday(unix).substring(0, 3)} ${clock(unix)}';
}

String _date(DateTime t) =>
    '${t.year.toString().padLeft(4, '0')}-${t.month.toString().padLeft(2, '0')}-${t.day.toString().padLeft(2, '0')}';

double round(double v, int digits) {
  final p = math.pow(10, digits).toDouble();
  return (v * p).round() / p + 0.0; // int in between: never "-0"
}

String compassOf(double degrees) => const ['N', 'NE', 'E', 'SE', 'S', 'SW', 'W', 'NW'][(degrees / 45).round() % 8];

/// Parallel lists with holes where a model has no value.
/// Parallel lists, with holes where a model has no value.
class Series {
  Series(Object? j) : _lists = j is Map<String, dynamic> ? j : const {};

  /// One that can be changed without changing what is kept.
  Series.copy(Object? j) : _lists = {if (j is Map<String, dynamic>) for (final e in j.entries) e.key: [...e.value as List]};
  final Map<String, dynamic> _lists;

  List<int?> get times => [for (final t in _lists['time'] as List? ?? const []) (t as num?)?.toInt()];

  double? at(String name, int i) {
    final list = _lists[name] as List?;
    if (list == null || i < 0 || i >= list.length) return null;
    return (list[i] as num?)?.toDouble();
  }

  double or0(String name, int i) => at(name, i) ?? 0;

  /// The hour a moment is in; -1: none of these.
  int hourAt(int now) => times.indexWhere((t) => t != null && t <= now && now < t + 3600);

  int addHour(int time) {
    (_lists['time'] ??= <Object?>[]).add(time);
    return (_lists['time'] as List).length - 1;
  }

  void set(String name, int i, double v) {
    final list = [...(_lists[name] as List? ?? const [])];
    while (list.length <= i) {
      list.add(null);
    }
    list[i] = v;
    _lists[name] = list;
  }
}

const _wetProb = 40, _wetRain = 0.1;
bool isWet(Hour h) => h.rain >= _wetRain && h.prob >= _wetProb;

/// How a time difference reads.
String age(int seconds) => switch (seconds) {
      < 90 => 'just now',
      < 3600 => '${seconds ~/ 60} min ago',
      < 48 * 3600 => '${seconds ~/ 3600} h ago',
      _ => '${seconds ~/ 86400} days ago',
    };

/// Makes the report of a place for a moment.
Report buildReport(Raw raw, DateTime now, Options options, Tables tables) => _Builder(raw, now, options, tables).build();

class _Builder {
  _Builder(this.raw, DateTime at, this.opt, this.tables)
      : now = at.millisecondsSinceEpoch ~/ 1000,
        f = Series(raw.forecast['hourly']),
        a = Series.copy(raw.air?['hourly']),
        scale = tables.scale(opt);

  final Raw raw;
  final int now;
  final Options opt;
  final Tables tables;
  final Series f, a;
  late final Measurement m;
  final AirScale scale;
  late final Report r;

  Report build() {
    final zone = raw.forecast['timezone'] as String? ?? '';
    tz.Location location;
    try {
      location = tz.getLocation(zone);
    } on tz.LocationNotFoundException {
      final offset = Duration(seconds: raw.forecast['utc_offset_seconds'] as int? ?? 0);
      location = tz.Location(zone, [tz.minTime], [0], [tz.TimeZone(offset, isDst: false, abbreviation: '')]);
    }
    r = Report._(raw.fetched, now, zone, location, Units.of(opt.units), opt.units != 'us');
    r.alerts = currentAlerts(raw.alerts, now);
    r.alertsOk = raw.alertsOk;
    final model = tables.model(raw.sources.model);
    if (model.id.isNotEmpty) r.model = model.label;
    final hour = f.hourAt(now);
    m = Measurement.into(a, raw: raw, now: now, scale: scale, options: opt, tables: tables, hour: hour < 0 ? null : f.times[hour]);
    _hours();
    _current();
    _days();
    _air();
    _pollen();
    _moon();
    r.headline = _headline();
    r.soon = _soon();
    r.best = _best();
    _convert();
    return r;
  }

  String date(int unix) => r.date(unix);

  /// The hours from today's first on.
  void _hours() {
    final today = date(now);
    final air = <int, int>{for (final (i, t) in a.times.indexed) ?t: i};
    r.nowIndex = -1;
    for (final (i, at) in f.times.indexed) {
      if (at == null || date(at).compareTo(today) < 0 || f.at('temperature_2m', i) == null) continue;
      final hour = _hour(at, (name) => f.or0(name, _during(name, i)));
      final index = a.at(scale.variable(), air[at] ?? -1);
      if (index != null) {
        hour.air = round(index, 0);
        hour.airBand = scale.band(hour.air!).key;
      }
      if (at <= now && now < at + 3600) r.nowIndex = r.hours.length;
      r.hours.add(hour);
    }
    if (r.nowIndex < 0) throw const Expired();
  }

  /// Where the value of a name for the hour that begins at i is. The
  /// service says temperature, wind and the like for the moment itself,
  /// but rain and what goes with it for the hour that ends at it: the
  /// rain from 14 to 15 o'clock stands at 15. The weather code is made
  /// from that rain, so it goes along.
  int _during(String name, int i) => switch (name) {
        'precipitation' || 'precipitation_probability' || 'snowfall' || 'weather_code' || 'wind_gusts_10m' || 'uv_index'
            when f.at(name, i + 1) != null =>
          i + 1,
        _ => i,
      };

  Hour _hour(int at, double Function(String) get) {
    final code = get('weather_code').toInt();
    final c = tables.code(code);
    return Hour(
      time: at, temp: get('temperature_2m'), feels: get('apparent_temperature'), humidity: get('relative_humidity_2m'),
      dew: get('dew_point_2m'), prob: get('precipitation_probability'), rain: get('precipitation'), snow: get('snowfall'),
      code: code, text: c.text, icon: c.icon, day: get('is_day') > 0, cloud: get('cloud_cover'), pressure: get('pressure_msl'),
      visibility: get('visibility'), wind: get('wind_speed_10m'), gust: get('wind_gusts_10m'), degrees: get('wind_direction_10m'),
      uv: get('uv_index'),
    );
  }

  /// What the service said about the moment, while that is about this
  /// hour; later it is the forecast for the hour it is now.
  void _current() {
    final hour = r.hours[r.nowIndex];
    final c = raw.forecast['current'];
    final said = c is Map<String, dynamic> && c['temperature_2m'] != null && now - raw.fetched <= 3600;
    if (!said) {
      r.current = _hour(now, (name) => f.or0(name, _during(name, _index(hour.time))))
        ..air = hour.air
        ..airBand = hour.airBand;
      return;
    }
    r.current = _hour(now, (name) => (c[name] as num?)?.toDouble() ?? 0)
      // The rain of "current" is that of 15 minutes: here it is a rate.
      ..rain *= 4
      ..dew = hour.dew
      ..prob = hour.prob
      ..snow = hour.snow
      ..visibility = hour.visibility
      ..uv = hour.uv
      ..air = hour.air
      ..airBand = hour.airBand;
  }

  int _index(int time) => f.times.indexOf(time);

  void _days() {
    final d = Series(raw.forecast['daily']);
    final today = date(now);
    final t = r.local(now);
    final tomorrow = _date(tz.TZDateTime(r.location, t.year, t.month, t.day + 1, 12));
    double? yesterday;
    for (final (i, at) in d.times.indexed) {
      final top = d.at('temperature_2m_max', i);
      if (at == null || top == null) continue;
      // The service's midnights follow today's clock, so after a change
      // of the clocks they can be an hour off.
      final inside = at + 3 * 3600;
      final day = date(inside);
      if (day.compareTo(today) < 0) {
        yesterday = top;
        continue;
      }
      final code = d.or0('weather_code', i).toInt();
      final uv = round(d.or0('uv_index_max', i), 0);
      final out = Day(
        time: at, date: day, name: r.weekday(inside), max: top, min: d.or0('temperature_2m_min', i), text: tables.code(code).text,
        icon: tables.code(code).icon, code: code, prob: d.or0('precipitation_probability_max', i), rain: d.or0('precipitation_sum', i),
        snow: d.or0('snowfall_sum', i), wind: d.or0('wind_speed_10m_max', i), gust: d.or0('wind_gusts_10m_max', i), uv: uv,
        uvText: tables.uv(uv).label, uvBand: tables.uv(uv).color, sunrise: d.or0('sunrise', i).toInt(), sunset: d.or0('sunset', i).toInt(),
      );
      if (day == today) {
        out.name = 'Today';
        if (yesterday != null) r.yesterday = _comparedTo(top - yesterday);
      } else if (day == tomorrow) {
        out.name = 'Tomorrow';
      }
      for (final h in r.hours) {
        if (h.air != null && date(h.time) == day) out.air = math.max(out.air ?? 0, h.air!);
      }
      if (out.air != null) {
        final band = scale.band(out.air!);
        out
          ..airText = band.label
          ..airBand = band.key;
      }
      r.days.add(out);
    }
  }

  String _comparedTo(double diff) {
    if (opt.units == 'us') diff = diff * 9 / 5;
    final n = diff.abs().round();
    if (n < 2) return 'About as warm as yesterday';
    return '$n° ${diff > 0 ? 'warmer' : 'colder'} than yesterday';
  }

  void _air() {
    final i = a.hourAt(now);
    final value = a.at(scale.variable(), i);
    if (value == null) return;
    final index = round(value, 0);
    final band = scale.band(index);
    final parts = <Pollutant>[];
    var worst = -1.0;
    var main = '';
    for (final p in tables.pollutants) {
      final v = a.at(p.key, i), s = a.at(scale.variable(p.key), i);
      if (v == null || s == null) continue;
      final sub = round(s, 0);
      final b = scale.band(sub);
      parts.add(Pollutant(p.key, p.label, p.about, round(v, 1), sub, b.key, b.label, measured: m.keys.contains(p.key)));
      // The highest index, never the most micrograms.
      if (sub > worst) {
        worst = sub;
        main = p.label;
      }
    }
    r.air = Air(scale: scale, index: index, band: band, main: band.key == 'good' ? '' : main,
        advice: opt.sensitive ? band.sensitive : band.advice, cleanest: _cleanest(), pollutants: parts, source: m.source, measured: m.keys.isNotEmpty, calculated: m.calculated);
  }

  /// Today's mean for each plant: the classes are made for it.
  void _pollen() {
    final today = date(now);
    final hours = [for (final (i, t) in a.times.indexed) if (t != null && date(t) == today) i];
    for (final p in tables.pollen) {
      final values = [for (final i in hours) ?a.at(p.key, i)];
      if (values.isEmpty) continue; // no data is not "no pollen"
      final mean = round(values.fold(0.0, (x, y) => x + y) / values.length, 0);
      final level = p.from.where((v) => mean >= v).length;
      r.pollen.add(p.from.isEmpty && mean > 0
          ? Pollen(p.label, mean, -1, '', '')
          : Pollen(p.label, mean, level, tables.pollenLevels[level], tables.pollenColors[level]));
    }
  }

  /// Counted from a new moon (6 January 2000, 18:14 UTC).
  void _moon() {
    final p = ((now - 947182440) / 86400 / 29.530588853) % 1;
    r.moonPhase = round(p, 2);
    r.moonText = const ['New moon', 'Waxing crescent', 'First quarter', 'Waxing gibbous', 'Full moon', 'Waning gibbous', 'Last quarter',
      'Waning crescent'][(p * 8).round() % 8];
  }

  // --- words ---

  String clock(int unix) => r.clock(unix, short: true);
  String dayWord(int unix) => date(unix) == date(now) ? '' : ' tomorrow';

  /// What falls in a stretch of hours: "Light rain", "Thunderstorms".
  String _fall(List<Hour> hours) {
    final storms = hours.where((h) => h.code >= 95).length;
    if (storms > 0) return hours.length > 1 && storms * 2 < hours.length ? 'Rain and thunderstorms' : 'Thunderstorms';
    var worst = tables.code(hours.first.code);
    var most = 0.0;
    for (final h in hours) {
      final c = tables.code(h.code);
      if (c.rank > worst.rank) worst = c;
      most = math.max(most, h.rain);
    }
    if (worst.wet == 'ice') return 'Freezing rain';
    final snow = worst.wet == 'snow';
    final kind = snow ? 'snow' : 'rain';
    if (most < (snow ? 1 : 2.5)) return 'Light $kind';
    if (most >= (snow ? 2.5 : 7.6)) return 'Heavy $kind';
    return snow ? 'Snow' : 'Rain';
  }

  /// The rain of the next 24 hours in one sentence.
  String _headline() {
    final from = r.nowIndex, end = math.min(from + 24, r.hours.length);
    var start = from;
    while (start < end && !isWet(r.hours[start])) {
      start++;
    }
    if (start == end) return 'Dry for the next 24 hours';
    var stop = start;
    var prob = 0.0;
    while (stop < end && isWet(r.hours[stop])) {
      prob = math.max(prob, r.hours[stop].prob);
      stop++;
    }
    final what = _fall(r.hours.sublist(start, stop));
    final until = r.hours[stop - 1].time + 3600;
    if (start == from) {
      return stop == end ? '$what for the next 24 hours' : '$what until ${clock(until)}${dayWord(until - 1)}';
    }
    final first = r.wetFrom = r.hours[start].time;
    final day = dayWord(first);
    final times = 'from ${clock(first)} to ${clock(until)}';
    return day.isNotEmpty ? '$what$day $times, ${prob.round()}%' : '$what $times${dayWord(until - 1)}, ${prob.round()}%';
  }

  /// When the rain begins or ends, if it does within two hours. A
  /// quarter's rain fell in the 15 minutes before its time. It counts
  /// only in an hour in which rain is likely, so that this and the
  /// headline do not contradict each other.
  Soon _soon() {
    final q = Series(raw.forecast['minutely_15']);
    final rain = <double>[];
    var text = '';
    bool? wetNow;
    for (final (i, t) in q.times.indexed) {
      if (t == null || t <= now) continue;
      final v = q.or0('precipitation', i);
      rain.add(v);
      final start = t - 900;
      final wet = v >= _wetRain && r.hours.any((h) => h.time <= start && start < h.time + 3600 && h.prob >= _wetProb);
      wetNow ??= wet;
      if (text.isEmpty && wet != wetNow) {
        final minutes = math.max(5, ((start - now) / 300).round() * 5);
        final what = tables.code(r.current.code).wet == 'snow' || r.current.temp < 0.5 ? 'Snow' : 'Rain';
        text = '$what ${wetNow ? 'stops ' : ''}in about $minutes minutes';
      }
    }
    return Soon(text, rain);
  }

  /// How much an hour gets in the way of being outside. It only orders
  /// the hours of a day and is never shown: it is no measure of health.
  double _bother(Hour h) =>
      h.prob / 4 +
      (h.air ?? 0) +
      math.max(0, h.uv - 5) * 8 +
      math.max(0, (h.feels - 19).abs() - 6) * 1.5 +
      math.max(0, h.gust - 40);

  Window _best() {
    final (hours, day) = _daylight();
    if (hours.length < 2) return const Window();
    final dry = [for (final h in hours) if (!isWet(h) && h.code < 95) h];
    if (dry.isEmpty) return Window('No dry daylight hours ${day.toLowerCase()}');
    // The best two hours in a row, or the best one where there are no two.
    var low = double.infinity;
    var from = 0, to = 0;
    for (var i = 0; i + 1 < dry.length; i++) {
      if (dry[i + 1].time != dry[i].time + 3600) continue;
      final v = (_bother(dry[i]) + _bother(dry[i + 1])) / 2;
      if (v < low) (low, from, to) = (v, i, i + 1);
    }
    if (low == double.infinity) {
      for (final (i, h) in dry.indexed) {
        final v = _bother(h);
        if (v < low) (low, from, to) = (v, i, i);
      }
    }
    // Widen while the neighbours are about as good.
    const about = 6;
    while (from > 0 && dry[from - 1].time == dry[from].time - 3600 && _bother(dry[from - 1]) <= low + about) {
      from--;
    }
    while (to + 1 < dry.length && dry[to + 1].time == dry[to].time + 3600 && _bother(dry[to + 1]) <= low + about) {
      to++;
    }
    final a = dry[from].time, b = dry[to].time + 3600;
    if (to - from + 1 == hours.length) return Window(day == 'Today' ? 'Any time today until dark' : 'Any time tomorrow', a, b);
    var text = a <= now ? 'Now until ${clock(b)}' : '${clock(a)} to ${clock(b)}';
    if (day != 'Today') text = 'Tomorrow, $text';
    return Window(text, a, b);
  }

  /// What is left of today's daylight, or tomorrow's when less than two
  /// hours are.
  (List<Hour>, String) _daylight() {
    for (final (i, name) in const ['Today', 'Tomorrow'].indexed) {
      if (i >= r.days.length) break;
      final out = [for (final h in r.hours.skip(r.nowIndex)) if (h.day && date(h.time) == r.days[i].date) h];
      if (out.length >= 2) return (out, name);
    }
    return (const [], '');
  }

  /// The best three hours of air within the next 24, when they are worth
  /// waiting for.
  String _cleanest() {
    final next = r.hours.skip(r.nowIndex).take(24).takeWhile((h) => h.air != null).toList();
    if (next.length < 6) return '';
    var low = double.infinity, high = 0.0;
    var at = 0;
    for (final (i, h) in next.indexed) {
      high = math.max(high, h.air!);
      if (i + 2 >= next.length) continue;
      final mean = (h.air! + next[i + 1].air! + next[i + 2].air!) / 3;
      if (mean < low) (low, at) = (mean, i);
    }
    if (high - low < scale.bands.first.top / 2) return '';
    final from = next[at].time;
    return '${clock(from)} to ${clock(from + 3 * 3600)}${dayWord(from)}';
  }

  /// The chosen units, last: every rule above is written in metric.
  void _convert() {
    final u = r.units;
    double temp(double c) => round(u.temp == '°F' ? c * 9 / 5 + 32 : c, 1);
    double wind(double kmh) => switch (u.wind) { 'm/s' => round(kmh / 3.6, 1), 'mph' => round(kmh / 1.609344, 0), _ => round(kmh, 0) };
    double rain(double mm) => u.rain == 'in' ? round(mm / 25.4, 2) : round(mm, 1);
    double snow(double cm) => round(u.snow == 'in' ? cm / 2.54 : cm, 1);
    double see(double m) => round(m / (u.visibility == 'mi' ? 1609.344 : 1000), 0);
    for (final h in [r.current, ...r.hours]) {
      h
        ..temp = temp(h.temp)
        ..feels = temp(h.feels)
        ..dew = temp(h.dew)
        ..wind = wind(h.wind)
        ..gust = wind(h.gust)
        ..rain = rain(h.rain)
        ..snow = snow(h.snow)
        ..visibility = see(h.visibility)
        ..pressure = round(h.pressure, 0)
        ..uv = round(h.uv, 0);
    }
    for (final d in r.days) {
      d
        ..max = temp(d.max)
        ..min = temp(d.min)
        ..wind = wind(d.wind)
        ..gust = wind(d.gust)
        ..rain = rain(d.rain)
        ..snow = snow(d.snow);
    }
    r.soon = Soon(r.soon.text, [for (final v in r.soon.rain) rain(v)]);
  }
}
