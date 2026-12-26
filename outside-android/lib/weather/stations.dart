/// The devices that measure the air, and what their services say; the
/// twin of internal/weather/stations.go.
library;

import 'dart:math' as math;

import 'address.dart';
import 'client.dart';
import 'report.dart';
import 'sources.dart';
import 'tables.dart';

/// One device.
class Station {
  const Station({required this.id, required this.name, required this.lat, required this.lon, required this.time, this.km = 0, this.values = const {}, this.us});

  factory Station.fromJson(Map<String, dynamic> j) => Station(
        id: j['id'] as String, name: j['name'] as String, lat: _num(j['lat']), lon: _num(j['lon']), time: j['time'] as int, km: _num(j['km']),
        values: {for (final e in (j['values'] as Map<String, dynamic>? ?? const {}).entries) e.key: _num(e.value)},
        us: (j['us'] as num?)?.toDouble(),
      );

  final String id; // sensors:11332, official:1437
  final String name;
  final double lat, lon;
  final int time;

  /// From the place it was asked for.
  final double km;

  /// µg/m³ by the key of the pollutant.
  final Map<String, double> values;

  /// The US index, where a map of stations has nothing more.
  final double? us;

  Map<String, dynamic> toJson() => {
        'id': id, 'name': name, 'lat': lat, 'lon': lon, 'time': time, 'km': km,
        if (values.isNotEmpty) 'values': values, 'us': ?us,
      };

  /// A key of [Tables.airs].
  String get network => id.split(':').first;

  double _away(double lat, double lon) {
    const degree = 111.2;
    final north = (this.lat - lat) * degree, east = (this.lon - lon) * degree * math.cos(lat * math.pi / 180);
    return math.sqrt(north * north + east * east);
  }

  Station _from(double lat, double lon) =>
      Station(id: id, name: name, lat: this.lat, lon: this.lon, time: time, km: round(_away(lat, lon), 1), values: values, us: us);
}

double _num(Object? v) => (v as num).toDouble();

/// The nearest first, each with how far it is.
List<Station> byDistance(List<Station> stations, double lat, double lon) {
  final sorted = [...stations]..sort((a, b) {
      final d = a._away(lat, lon).compareTo(b._away(lat, lon));
      return d != 0 ? d : a.id.compareTo(b.id);
    });
  return [for (final s in sorted) s._from(lat, lon)];
}

/// The devices that speak for a place: those within two kilometres, or
/// when they are too few, some from further away.
List<Station> pickNear(List<Station> stations) {
  final near = stations.takeWhile((s) => s.km <= 2).toList();
  return near.length >= 3 ? near : stations.take(5).toList();
}

const _broken = 'The service with the measurements sent something unreadable';

/// One station of each sensor, with the latest it sent. Indoor ones and
/// values that only say "broken" are left out.
List<Station> parseSensors(Object? body) {
  if (body is! List) throw const ServiceException(_broken);
  final latest = <String, Station>{};
  for (final r in body.whereType<Map<String, dynamic>>()) {
    final where = r['location'] as Map<String, dynamic>? ?? const {};
    final at = parseCoords('${where['latitude']},${where['longitude']}');
    final time = DateTime.tryParse('${'${r['timestamp']}'.replaceFirst(' ', 'T')}Z');
    if (at == null || time == null || where['indoor'] != 0) continue;
    final number = (r['sensor'] as Map<String, dynamic>)['id'];
    final values = <String, double>{};
    for (final v in (r['sensordatavalues'] as List? ?? const []).cast<Map<String, dynamic>>()) {
      final n = double.tryParse('${v['value']}');
      if (n == null || !(n > 0)) continue;
      // 999.9 and 1999.9 are what a blocked sensor says.
      if (v['value_type'] == 'P2' && n < 999) values['pm2_5'] = n;
      if (v['value_type'] == 'P1' && n < 1999) values['pm10'] = n;
    }
    final s = Station(id: 'sensors:$number', name: 'Sensor $number', lat: at.$1, lon: at.$2, time: time.millisecondsSinceEpoch ~/ 1000, values: values);
    final old = latest[s.id];
    if (values.isNotEmpty && (old == null || old.time < s.time)) latest[s.id] = s;
  }
  return latest.values.toList()..sort((a, b) => a.id.compareTo(b.id));
}

/// The official stations of a map: only their US index. A number below
/// zero is a citizen's sensor, which are a source of their own; "-" is a
/// station that is silent.
List<Station> parseOfficial(List<dynamic> rows) => [
      for (final r in rows.whereType<Map<String, dynamic>>())
        if (r['uid'] case final int id when id > 0)
          if ((double.tryParse('${r['aqi']}'), parseCoords('${r['lat']},${r['lon']}'), _time((r['station'] as Map?)?['time'])) case (final double us, final at?, final int time))
            Station(id: 'official:$id', name: clip((r['station'] as Map)['name']), lat: at.$1, lon: at.$2, time: time, us: us),
    ];

int? _time(Object? iso) {
  final t = DateTime.tryParse('$iso');
  return t == null ? null : t.millisecondsSinceEpoch ~/ 1000;
}

/// One official station. It gives each pollutant as an index of its own;
/// the concentration is read back from the table of the index.
Station parseFeed(Map<String, dynamic> d, Tables tables) {
  final city = d['city'] as Map<String, dynamic>? ?? const {};
  final geo = city['geo'] as List? ?? const [];
  final at = geo.length == 2 ? parseCoords('${geo[0]},${geo[1]}') : null;
  final time = _time((d['time'] as Map?)?['iso']);
  if (at == null || time == null) throw const ServiceException(_broken);
  final parts = d['iaqi'] as Map<String, dynamic>? ?? const {};
  final values = {
    for (final e in tables.waqiParts.entries)
      if ((parts[e.key] as Map?)?['v'] case final num v when v >= 0) e.value.key: round(between(tables.waqiPoints, e.value.from, v.toDouble()), 1),
  };
  if (values.isEmpty) throw const ServiceException('The device does not report right now');
  return Station(id: 'official:${d['idx']}', name: clip(city['name']), lat: at.$1, lon: at.$2, time: time, values: values);
}

/// Asks the services that measure.
extension StationClient on WeatherClient {
  /// The stations a report needs: the device chosen, or those of the
  /// network around the place.
  Future<List<Station>> nearby(double lat, double lon, Sources src) async {
    if (src.station.isNotEmpty) {
      try {
        return byDistance([await station(src.station)], lat, lon);
      } on ServiceException {
        // It is silent: the report says so, and the others may answer.
      }
    }
    switch (src.air) {
      case 'sensors':
        return pickNear(byDistance(await _sensors('filter/area=${lat.toStringAsFixed(2)},${lon.toStringAsFixed(2)},5&type=${tables!.sensorTypes}'), lat, lon));
      case 'official':
        const wide = 0.25;
        final all = byDistance(await stations('official', (lat - wide, lon - wide, lat + wide, lon + wide)), lat, lon).take(5);
        // Asked one by one, because only then they say what they measure.
        final full = await Future.wait([for (final s in all) station(s.id).then<Station?>((s) => s).catchError((Object _) => null)]);
        return pickNear(byDistance([for (final s in full) ?s], lat, lon));
    }
    return const [];
  }

  /// The devices of a network on a part of the map: south, west, north,
  /// east. Rounded outwards: where exactly somebody looks is nobody's
  /// business.
  Future<List<Station>> stations(String network, (double, double, double, double) box) async {
    if (box.$3 - box.$1 > 1 || box.$4 - box.$2 > 2) throw const ServiceException('That is too much of the map, come closer');
    String out(double v, double Function(double) way) => (way(v * 100) / 100).toStringAsFixed(2);
    double down(double v) => v.floorToDouble();
    double up(double v) => v.ceilToDouble();
    final b = '${out(box.$1, down)},${out(box.$2, down)},${out(box.$3, up)},${out(box.$4, up)}';
    if (network == 'official') return parseOfficial(await _waqi('/v2/map/bounds?latlng=$b') as List);
    return _sensors('filter/box=$b&type=${tables!.sensorTypes}');
  }

  /// One device with all it measures.
  Future<Station> station(String id) async {
    if (!Sources.isStation(id)) throw const ServiceException('There is no such device');
    final number = id.split(':').last;
    if (id.startsWith('official')) return parseFeed(await _waqi('/feed/@$number/') as Map<String, dynamic>, tables!);
    return (await _sensors('sensor/$number/')).firstOrNull ?? (throw const ServiceException('The device does not report right now'));
  }

  Future<List<Station>> _sensors(String what) async => parseSensors(await _measured('${services.sensors}/airrohr/v1/$what'));

  Future<Object?> _measured(String address) async {
    try {
      return await json(address);
    } on ServiceException catch (e) {
      throw ServiceException(e.message.replaceFirst('weather service', 'service with the measurements'));
    }
  }

  /// The World Air Quality Index says in its answer whether it went well,
  /// and why not.
  Future<Object?> _waqi(String path) async {
    if (services.token.isEmpty) throw const ServiceException('The official stations need a token, see the settings');
    final answer = await _measured('${services.official}$path${path.contains('?') ? '&' : '?'}token=${Uri.encodeQueryComponent(services.token)}');
    if (answer is! Map) throw const ServiceException(_broken);
    final data = answer['data'];
    if (answer['status'] != 'ok') throw ServiceException('The official stations cannot be asked: ${data is String && clip(data).isNotEmpty ? clip(data) : 'no'}');
    if (data is! Map<String, dynamic> && data is! List) throw const ServiceException(_broken);
    return data;
  }
}
