/// The settings of this phone. They are not synced: what suits a phone
/// says nothing about the terminal.
library;

import 'dart:convert';

import '../places/places.dart';
import '../weather/client.dart';
import '../weather/report.dart';
import '../weather/sources.dart';
import 'store.dart';

/// The choices behind the settings with more than on and off.
const choices = <String, (String, List<(String, String)>)>{
  'units': ('Units', [('metric', '°C, km/h'), ('metric-ms', '°C, m/s'), ('uk', '°C, mph'), ('us', '°F, mph')]),
  'index': ('Air index', [('auto', 'Automatic'), ('eu', 'European'), ('us', 'US')]),
};

/// What the app may tell about by itself.
const noticeKinds = [
  ('warnings', 'Official warnings', 'As soon as one is out for your first place'),
  ('rain', 'Rain on its way', 'Up to three hours before'),
  ('air', 'Bad air', 'Once a day, when it is not good for you'),
  ('morning', 'The day ahead', 'Every morning in one line'),
];

class Settings {
  const Settings([this.values = const {}]);

  factory Settings.read(Store store) =>
      Settings({for (final e in (readObject(store, file) ?? const {}).entries) if (e.value is String) e.key: e.value as String});

  static const file = 'settings.json';
  final Map<String, String> values;

  String get(String key) => values[key] ?? choices[key]?.$2.first.$1 ?? '';
  bool on(String key) => values[key] == '1';

  Settings set(String key, String value) => Settings({...values, key: value});
  void save(Store store) => store.write(file, jsonEncode(values));

  Options get options => Options(units: get('units'), index: get('index'), sensitive: on('sensitive'), pick: get('air_pick'));

  /// Where the numbers of a place are to come from. The device chosen for
  /// it is a setting like the others, with the place in its name.
  Sources sources(String place) => Sources(model: get('weather_model'), air: get('air_source'), station: station(place));
  String station(String place) => get(stationKey(place));
  static String stationKey(String place) => 'station:$place';

  /// The pictures of the map.
  static const osm = 'https://tile.openstreetmap.org/{z}/{x}/{y}.png';
  String get tiles => get('tiles_url').isEmpty ? osm : get('tiles_url');

  Services get services => Services(
        forecast: get('forecast_url'), air: get('air_url'), search: get('search_url'), address: get('address_url'), alerts: get('alerts_url'),
        sensors: get('sensors_url'), official: get('official_url'), token: get('waqi_token'),
      );

  bool get anyNotice => noticeKinds.any((k) => on(k.$1));

  /// The place that moves with the phone. It is on this phone only and
  /// never sent to the server.
  static const hereId = 'here';
  Place? get here {
    final at = parseCoords(get('here'));
    return at == null ? null : Place(id: hereId, name: 'Here', lat: at.$1, lon: at.$2);
  }
}
