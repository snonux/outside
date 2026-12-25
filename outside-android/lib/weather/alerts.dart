/// Official warnings: CAP messages, as internal/weather/alerts.go reads
/// them.
library;

import 'package:xml/xml.dart';

class Alert {
  const Alert({
    required this.id, required this.title, required this.severity, this.from = 0, this.to = 0,
    this.area = '', this.text = '', this.advice = '', this.sender = '', this.url = '',
  });

  factory Alert.fromJson(Map<String, dynamic> j) {
    String s(String key) => j[key] as String? ?? '';
    return Alert(id: s('id'), title: s('title'), severity: s('severity'), from: j['from'] as int? ?? 0, to: j['to'] as int? ?? 0,
        area: s('area'), text: s('text'), advice: s('advice'), sender: s('sender'), url: s('url'));
  }

  final String id, title, severity, area, text, advice, sender, url;
  final int from, to; // to is 0 when it is not said

  int get level => const {'minor': 1, 'moderate': 2, 'severe': 3, 'extreme': 4}[severity] ?? 0;

  Map<String, dynamic> toJson() => {
        'id': id, 'title': title, 'severity': severity, 'from': from, 'to': to, 'area': area, 'text': text, 'advice': advice,
        'sender': sender, 'url': url,
      };
}

/// Text from a service without control and direction characters.
String clean(String s) =>
    s.replaceAll(RegExp('[\u0000-\u0009\u000b-\u001f\u007f-\u009f\u202a-\u202e\u2066-\u2069]'), '').trim();

/// Reads one message. Null for one that is not a weather warning for
/// this point: a test, a cancellation, one that is over, or one whose
/// area lies elsewhere. A broken message throws a [FormatException].
Alert? parseCap(String xml, double lat, double lon) {
  final XmlElement root;
  try {
    root = XmlDocument.parse(xml).rootElement;
  } on XmlException {
    throw const FormatException('The alert server sent an unreadable warning');
  }
  Iterable<XmlElement> all(XmlElement e, String name) => e.childElements.where((c) => c.name.local == name);
  String get(XmlElement e, String name) => all(e, name).firstOrNull?.innerText.trim() ?? '';

  final infos = all(root, 'info').toList();
  final status = get(root, 'status');
  if (get(root, 'msgType') == 'Cancel' || (status.isNotEmpty && status != 'Actual') || infos.isEmpty) return null;
  final info = infos.firstWhere((i) => get(i, 'language').toLowerCase().startsWith('en'), orElse: () => infos.first);
  final categories = [for (final c in all(info, 'category')) c.innerText.trim()];
  if ((categories.isNotEmpty && !categories.contains('Met')) || get(info, 'urgency') == 'Past') return null;

  final areas = all(info, 'area').toList();
  var name = '';
  if (areas.isNotEmpty) {
    // An area without a polygon is given by a code only; the server has
    // matched it already.
    final area = areas.where((a) {
      final polygons = all(a, 'polygon').toList();
      return polygons.isEmpty || polygons.any((p) => _inPolygon(p.innerText, lat, lon));
    }).firstOrNull;
    if (area == null) return null;
    name = clean(get(area, 'areaDesc'));
  }
  var severity = get(info, 'severity').toLowerCase();
  if (!const ['minor', 'moderate', 'severe', 'extreme'].contains(severity)) severity = 'minor';
  final headline = clean(get(info, 'headline'));
  final title = headline.isEmpty ? clean(get(info, 'event')) : headline;
  final web = clean(get(info, 'web'));
  final onset = _time(get(info, 'onset'));
  return Alert(
    id: clean(get(root, 'identifier')),
    // The British flood warnings are called by what happened to the message.
    title: const ['', 'Issue', 'Update'].contains(title) ? 'Official warning' : title,
    severity: severity,
    from: onset == 0 ? _time(get(info, 'effective')) : onset,
    to: _time(get(info, 'expires')),
    area: name,
    text: clean(get(info, 'description')),
    advice: clean(get(info, 'instruction')),
    sender: clean(get(info, 'senderName')),
    url: web.startsWith('https://') || web.startsWith('http://') ? web : '',
  );
}

int _time(String s) => (DateTime.tryParse(s)?.millisecondsSinceEpoch ?? 0) ~/ 1000;

/// Counts how often a ray from the point crosses the outline
/// ("lat,lon lat,lon …").
bool _inPolygon(String polygon, double lat, double lon) {
  final ys = <double>[], xs = <double>[];
  for (final pair in polygon.trim().split(RegExp(r'\s+'))) {
    final at = pair.split(',');
    final y = double.tryParse(at.first), x = at.length > 1 ? double.tryParse(at[1]) : null;
    if (y == null || x == null) return false;
    ys.add(y);
    xs.add(x);
  }
  var inside = false;
  for (var i = 0, j = ys.length - 1; i < ys.length; j = i++) {
    if ((ys[i] > lat) != (ys[j] > lat) && lon < (xs[j] - xs[i]) * (lat - ys[i]) / (ys[j] - ys[i]) + xs[i]) inside = !inside;
  }
  return inside;
}

/// Without what is over and what is said twice, the worst first.
List<Alert> currentAlerts(List<Alert> all, int now) {
  final seen = <String>{};
  final out = [for (final a in all) if ((a.to == 0 || a.to > now) && seen.add('${a.title}|${a.from}')) a];
  return out..sort((a, b) => a.level != b.level ? b.level - a.level : a.from.compareTo(b.from));
}
