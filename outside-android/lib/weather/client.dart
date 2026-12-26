/// Asks the weather services: Open-Meteo for the forecast, the air and
/// the search, KDE's public alert server for warnings. The same requests
/// as internal/weather/client.go.
library;

import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'address.dart';
import 'alerts.dart';
import 'report.dart';
import 'sources.dart';
import 'stations.dart';
import 'tables.dart';

/// What went wrong, as a sentence for the screen.
class ServiceException implements Exception {
  const ServiceException(this.message);
  final String message;
  @override
  String toString() => message;
}

/// Fetches an address; an interface so that tests need no network.
typedef Get = Future<({int status, String body})> Function(Uri uri);

/// How the app introduces itself to the services.
const userAgent = 'outside (https://github.com/snonux/outside)';

Future<({int status, String body})> httpGet(Uri uri) async {
  final client = HttpClient()
    ..connectionTimeout = const Duration(seconds: 10)
    ..userAgent = userAgent;
  try {
    final res = await (await client.getUrl(uri)).close().timeout(const Duration(seconds: 15));
    return (status: res.statusCode, body: await res.transform(utf8.decoder).join().timeout(const Duration(seconds: 15)));
  } on TimeoutException {
    throw const ServiceException('The weather service did not answer in time');
  } on IOException {
    throw const ServiceException('The weather service cannot be reached');
  } on FormatException {
    throw const ServiceException('The weather service sent something unreadable');
  } finally {
    client.close(force: true);
  }
}

/// The addresses of the services, each a setting.
class Services {
  const Services({this.forecast = '', this.air = '', this.search = '', this.address = '', this.alerts = '', this.sensors = '', this.official = '', this.token = ''});
  final String forecast, air, search, address, alerts;

  /// Sensor.Community, and the World Air Quality Index with one's own
  /// token for it: without one it cannot be asked.
  final String sensors, official, token;

  static const defaults = Services(
    forecast: 'https://api.open-meteo.com',
    air: 'https://air-quality-api.open-meteo.com',
    search: 'https://geocoding-api.open-meteo.com',
    address: 'https://nominatim.openstreetmap.org',
    alerts: 'https://alerts.kde.org',
    sensors: 'https://data.sensor.community',
    official: 'https://api.waqi.info',
  );

  static String _or(String mine, String standard) {
    final s = mine.trim().replaceAll(RegExp(r'/+$'), '');
    return s.isEmpty ? standard : s;
  }

  Services filled() => Services(
        forecast: _or(forecast, defaults.forecast),
        air: _or(air, defaults.air),
        search: _or(search, defaults.search),
        address: _or(address, defaults.address),
        alerts: _or(alerts, defaults.alerts),
        sensors: _or(sensors, defaults.sensors),
        official: _or(official, defaults.official),
        token: token.trim(),
      );
}

class Found {
  const Found(this.name, this.region, this.country, this.lat, this.lon);
  final String name, region, country;
  final double lat, lon;
}

class WeatherClient {
  WeatherClient({Services services = const Services(), this.get = httpGet, this.tables}) : services = services.filled();

  /// Needed to choose sources and to read what devices measure.
  final Tables? tables;
  final Services services;
  final Get get;

  static const _current =
      'temperature_2m,apparent_temperature,relative_humidity_2m,precipitation,weather_code,cloud_cover,pressure_msl,wind_speed_10m,wind_direction_10m,wind_gusts_10m,is_day';
  static const _hourly =
      'temperature_2m,apparent_temperature,relative_humidity_2m,dew_point_2m,precipitation_probability,precipitation,snowfall,weather_code,cloud_cover,pressure_msl,visibility,wind_speed_10m,wind_direction_10m,wind_gusts_10m,uv_index,is_day';
  static const _daily =
      'weather_code,temperature_2m_max,temperature_2m_min,precipitation_sum,snowfall_sum,precipitation_probability_max,wind_speed_10m_max,wind_gusts_10m_max,uv_index_max,sunrise,sunset';
  static const _air =
      'european_aqi,european_aqi_pm2_5,european_aqi_pm10,european_aqi_nitrogen_dioxide,european_aqi_ozone,european_aqi_sulphur_dioxide,us_aqi,us_aqi_pm2_5,us_aqi_pm10,us_aqi_nitrogen_dioxide,us_aqi_ozone,us_aqi_sulphur_dioxide,pm2_5,pm10,nitrogen_dioxide,ozone,sulphur_dioxide,alder_pollen,birch_pollen,grass_pollen,mugwort_pollen,olive_pollen,ragweed_pollen';

  /// Two decimals are about a kilometre: finer than any of the models,
  /// and no more of where somebody is than the service needs.
  static String _where(double lat, double lon) =>
      'latitude=${lat.toStringAsFixed(2)}&longitude=${lon.toStringAsFixed(2)}&timezone=auto&timeformat=unixtime';

  /// Everything about a place. Only the forecast is needed: without the
  /// air or the warnings the report says that they are missing.
  Future<Raw> fetch(double lat, double lon, DateTime now, [Sources chosen = const Sources()]) async {
    final t = tables;
    final sources = t == null ? const Sources() : chosen.known(t);
    final air = _filled('${services.air}/v1/air-quality?${_where(lat, lon)}&forecast_days=5&hourly=$_air', '&domains=', t?.air(sources.air).domain ?? '')
        .then<Map<String, dynamic>?>((j) => j)
        .catchError((Object _) => null);
    final alerts = _alerts(lat, lon).then<List<Alert>?>((a) => a).catchError((Object _) => null);
    var fail = '';
    final stations = nearby(lat, lon, sources).catchError((Object e) {
      fail = e is ServiceException ? e.message : 'The measurements could not be read';
      return const <Station>[];
    });
    final forecast = await _filled('${services.forecast}/v1/forecast?${_where(lat, lon)}&past_days=1&forecast_days=10&current=$_current'
        '&hourly=$_hourly&daily=$_daily&minutely_15=precipitation&forecast_minutely_15=9',
        '&models=', t?.model(sources.model).id ?? '');
    final warned = await alerts;
    return Raw(
        fetched: now.millisecondsSinceEpoch ~/ 1000, forecast: forecast, air: await air, alerts: warned ?? const [], alertsOk: warned != null,
        sources: sources, stations: await stations, stationsFail: fail);
  }

  /// Asks one model and closes its gaps with the automatic choice.
  Future<Map<String, dynamic>> _filled(String address, String param, String model) async {
    final answers = await Future.wait([if (model.isNotEmpty) json('$address$param$model'), json(address)]);
    final parts = answers.whereType<Map<String, dynamic>>().toList();
    if (parts.length != answers.length) throw const ServiceException('The weather service sent something unreadable');
    return parts.length == 1 ? parts.single : fill(parts.first, parts.last);
  }

  Future<List<Alert>> _alerts(double lat, double lon) async {
    const d = 0.001;
    String n(double v) => v.toStringAsFixed(3);
    final ids = await json('${services.alerts}/alert/area?min_lat=${n(lat - d)}&max_lat=${n(lat + d)}&min_lon=${n(lon - d)}&max_lon=${n(lon + d)}');
    final out = <Alert>[];
    for (final id in (ids as List).cast<String>().take(20)) {
      final res = await get(Uri.parse('${services.alerts}/alert/${Uri.encodeComponent(id)}'));
      // "No warnings" must not be said when one could not be read.
      if (res.status != 200) throw ServiceException('The alert server answered ${res.status}');
      final alert = parseCap(res.body, lat, lon);
      if (alert != null) out.add(alert);
    }
    return out;
  }

  /// Reads JSON and turns the service's refusal into a sentence.
  Future<Object?> json(String address) async {
    final Uri uri;
    try {
      uri = Uri.parse(address);
      if (!uri.hasAuthority) throw const FormatException();
    } on FormatException {
      throw const ServiceException('The address of the weather service is not valid');
    }
    final res = await get(uri);
    Object? body;
    try {
      body = jsonDecode(res.body);
    } on FormatException {
      if (res.status == 200) throw const ServiceException('The weather service sent something unreadable');
    }
    if (res.status == 200) return body;
    final reason = body is Map ? body['reason'] : null;
    if (reason is! String && res.status == 429) throw const ServiceException('The weather service says: too many requests, try later');
    throw ServiceException(reason is String ? 'The weather service says: ${clean(reason).replaceFirst(RegExp(r'\.$'), '')}' : 'The weather service answered ${res.status}');
  }

  /// Places by name; coordinates ("42.7, 23.3") are taken as they are.
  Future<List<Found>> search(String query) async {
    query = query.trim();
    final at = parseCoords(query);
    if (at != null) return [Found('${at.$1.toStringAsFixed(2)}, ${at.$2.toStringAsFixed(2)}', '', '', at.$1, at.$2)];
    if (query.length < 2) return const [];
    final j = await json('${services.search}/v1/search?count=8&language=en&format=json&name=${Uri.encodeQueryComponent(query)}');
    final results = j is Map ? j['results'] as List? ?? const [] : const [];
    return [
      for (final p in results.cast<Map<String, dynamic>>())
        Found(clean(p['name'] as String), p['admin1'] == p['name'] ? '' : clean(p['admin1'] as String? ?? ''),
            clean(p['country'] as String? ?? ''), (p['latitude'] as num).toDouble(), (p['longitude'] as num).toDouble()),
    ];
  }

  /// Finds what [search] does not know: streets, houses and districts.
  /// It asks OpenStreetMap, whose rules allow no search as one types
  /// (https://operations.osmfoundation.org/policies/nominatim/), and what
  /// is typed may be somebody's home: only when a person asks for it.
  Future<List<Found>> addresses(String query) async {
    query = query.trim();
    if (query.length < 3) return const [];
    try {
      return parseAddresses(
          await json('${services.address}/search?format=jsonv2&addressdetails=1&limit=8&accept-language=en&q=${Uri.encodeQueryComponent(query)}'));
    } on ServiceException catch (e) {
      throw ServiceException(e.message.replaceFirst('weather service', 'address search'));
    } on TypeError {
      throw const ServiceException('The address search sent something unreadable');
    }
  }
}

(double, double)? parseCoords(String s) {
  final parts = s.split(',');
  if (parts.length != 2) return null;
  final lat = double.tryParse(parts[0].trim()), lon = double.tryParse(parts[1].trim());
  if (lat == null || lon == null || !(lat.abs() <= 90) || !(lon.abs() <= 180)) return null;
  return (lat, lon);
}
