/// Reads the answers of OpenStreetMap's Nominatim; the twin of
/// internal/weather/address.go.
library;

import 'alerts.dart';
import 'client.dart';

/// How many characters of a name are kept: at most 200 bytes in any
/// script, which is what a list of places accepts.
const _maxText = 50;

/// Text of a service, short enough to be kept.
String clip(Object? s) {
  final text = clean('${s ?? ''}').replaceAll('\n', ' ');
  return text.runes.length <= _maxText ? text : String.fromCharCodes(text.runes.take(_maxText)).trim();
}

List<Found> parseAddresses(Object? answer) {
  final out = <Found>[];
  final seen = <String>{};
  for (final p in (answer as List).cast<Map<String, dynamic>>()) {
    final f = _found(p);
    // The parts of one street, for example, are one place.
    if (f != null && seen.add('${f.name}|${f.region}|${f.country}|${f.lat}|${f.lon}')) out.add(f);
  }
  return out;
}

/// The answer as a place. Its position is rounded to about a kilometre
/// here already: the list of places goes to the server, and nothing
/// needs to know the house.
Found? _found(Map<String, dynamic> p) {
  final at = parseCoords('${p['lat']},${p['lon']}');
  if (at == null) return null;
  final address = p['address'] as Map<String, dynamic>? ?? const {};
  String first(List<String> keys) => keys.map((k) => clip(address[k])).firstWhere((s) => s.isNotEmpty, orElse: () => '');
  var name = clip(p['name']);
  // A house: its street and number.
  if (name.isEmpty) name = clip('${first(['road', 'pedestrian', 'square'])} ${first(['house_number'])}');
  if (name.isEmpty) name = clip('${p['display_name'] ?? ''}'.split(',').first);
  if (name.isEmpty) return null;
  final region = {
    first(['suburb', 'city_district', 'quarter', 'neighbourhood']),
    first(['city', 'town', 'village', 'municipality', 'county', 'state']),
  }.where((s) => s.isNotEmpty && s != name);
  double round(double v) => (v * 100).round() / 100;
  return Found(name, clip(region.join(', ')), first(['country']), round(at.$1), round(at.$2));
}
