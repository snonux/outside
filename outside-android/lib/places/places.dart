/// The list of places and how two copies of it come together. The same
/// rules as internal/places: each entry says when it was last changed,
/// and the later change wins. testdata/sync.json checks both.
library;

import 'dart:math' as math;

class Place {
  const Place({
    required this.id, required this.name, this.region = '', this.country = '', required this.lat, required this.lon,
    this.pos = 0, this.updated = 0, this.deleted = false,
  });

  /// The id is made from the coordinates, so that the same town added on
  /// two devices is one entry.
  factory Place.at(String name, String region, String country, double lat, double lon) =>
      Place(id: idOf(lat, lon), name: name, region: region, country: country, lat: lat, lon: lon);

  factory Place.fromJson(Map<String, dynamic> j) => Place(
        id: j['id'] as String,
        name: j['name'] as String,
        region: j['region'] as String? ?? '',
        country: j['country'] as String? ?? '',
        lat: (j['lat'] as num).toDouble(),
        lon: (j['lon'] as num).toDouble(),
        pos: (j['pos'] as num).toDouble(),
        updated: (j['updated'] as num).toInt(),
        deleted: j['deleted'] as bool? ?? false,
      );

  final String id, name, region, country;
  final double lat, lon, pos;
  final int updated; // milliseconds
  final bool deleted; // kept, so that the others hear of it

  static String idOf(double lat, double lon) {
    String r(double v) => ((v * 100).round() / 100).toStringAsFixed(2);
    return '${r(lat)},${r(lon)}';
  }

  /// Where it is, behind the name.
  String get where => [region, country].where((s) => s.isNotEmpty).join(', ');

  bool get valid => id == idOf(lat, lon) && name.isNotEmpty && lat.abs() <= 90 && lon.abs() <= 180;

  Place change({String? name, double? pos, int? updated, bool? deleted}) => Place(id: id, name: name ?? this.name, region: region, country: country, lat: lat, lon: lon,
      pos: pos ?? this.pos, updated: updated ?? this.updated, deleted: deleted ?? this.deleted);

  Map<String, dynamic> toJson() => {
        'id': id, 'name': name, if (region.isNotEmpty) 'region': region, if (country.isNotEmpty) 'country': country,
        'lat': lat, 'lon': lon, 'pos': pos, 'updated': updated, if (deleted) 'deleted': true,
      };

  @override
  bool operator ==(Object other) =>
      other is Place && id == other.id && name == other.name && region == other.region && country == other.country &&
      lat == other.lat && lon == other.lon && pos == other.pos && updated == other.updated && deleted == other.deleted;
  @override
  int get hashCode => Object.hash(id, updated);
}

const maxPlaces = 100;

/// How many characters a person's own name for a place may have: at most
/// 200 bytes, which is what the server allows, in any script.
const maxName = 50;

/// Makes a typed name fit to be kept: one line, not too long.
String cleanName(String name) =>
    String.fromCharCodes(name.replaceAll(RegExp('[\u0000-\u001f\u007f-\u009f]'), ' ').trim().runes.take(maxName)).trim();

/// The places with the deleted ones among them. Never changed in place.
class PlaceList {
  const PlaceList([this.all = const []]);
  factory PlaceList.fromJson(Map<String, dynamic> j) =>
      PlaceList([for (final p in j['places'] as List) Place.fromJson(p as Map<String, dynamic>)]);

  final List<Place> all;
  Map<String, dynamic> toJson() => {'places': [for (final p in all) p.toJson()]};

  /// What a person sees; the first is home.
  List<Place> get shown => _sorted(all.where((p) => !p.deleted));

  static List<Place> _sorted(Iterable<Place> ps) =>
      ps.toList()..sort((a, b) => a.pos != b.pos ? a.pos.compareTo(b.pos) : a.id.compareTo(b.id));

  /// Stores an entry as changed now, never earlier than what is there.
  PlaceList put(Place p, int now) {
    final old = all.where((q) => q.id == p.id).firstOrNull;
    final stamped = p.change(updated: old == null ? now : math.max(now, old.updated + 1));
    return PlaceList([for (final q in all) if (q.id != p.id) q, stamped]);
  }

  /// At the end; one that is there already stays. The same list when it
  /// is full.
  PlaceList add(Place p, int now) {
    final list = shown;
    if (list.length >= maxPlaces || list.any((q) => q.id == p.id)) return this;
    return put(p.change(pos: list.isEmpty ? 1 : list.last.pos + 1, deleted: false), now);
  }

  /// Gives a place a name of one's own ("Home"). It stays the same place
  /// with the same id. The same list when nothing is left of the name.
  PlaceList rename(Place p, String name, int now) {
    name = cleanName(name);
    return name.isEmpty || name == p.name ? this : put(p.change(name: name), now);
  }

  PlaceList remove(Place p, int now) => put(p.change(deleted: true), now);

  /// Puts the place at one index of [shown] to another. Mostly that
  /// changes one entry: it gets a number between its new neighbours.
  PlaceList move(int from, int to, int now) {
    final list = shown;
    if (from < 0 || from >= list.length || to < 0 || to >= list.length || from == to) return this;
    final p = list.removeAt(from);
    final before = to > 0 ? list[to - 1].pos : list.first.pos - 2;
    final after = to < list.length ? list[to].pos : before + 2;
    final mid = (before + after) / 2;
    if (mid > before && mid < after) return put(p.change(pos: mid), now);
    list.insert(to, p);
    var out = this;
    for (final (i, q) in list.indexed) {
      out = out.put(q.change(pos: i + 1), now);
    }
    return out;
  }

  static bool _newer(Place a, Place b) {
    if (a.updated != b.updated) return a.updated > b.updated;
    if (a.deleted != b.deleted) return a.deleted;
    if (a.pos != b.pos) return a.pos < b.pos;
    return a.name.compareTo(b.name) < 0;
  }

  /// Two lists as one. The order does not matter, and doing it twice
  /// changes nothing.
  static List<Place> merge(List<Place> a, List<Place> b) {
    final byId = <String, Place>{};
    for (final p in [...a, ...b]) {
      final old = byId[p.id];
      if (old == null || _newer(p, old)) byId[p.id] = p;
    }
    return _sorted(byId.values);
  }

  /// Takes the server's answer. What was changed after [sent] was sent
  /// is newer than it and stays.
  PlaceList adopt(List<Place> answer, List<Place> sent) {
    final was = {for (final p in sent) p.id: p};
    final byId = {for (final p in answer) p.id: p};
    for (final p in all) {
      if (was[p.id] != p) byId[p.id] = p;
    }
    return PlaceList(_sorted(byId.values));
  }
}
