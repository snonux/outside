/// The drawings of the weather and of the buttons: the same paths as the
/// web page's (web/src/dom.ts); a test compares them.
library;

import 'package:flutter/material.dart';

import 'palette.dart';

const _cloud = 'M7 18a4 4 0 0 1-.3-8 5.2 5.2 0 0 1 10-.6A4.3 4.3 0 0 1 16.5 18z';
const _small = 'M7 14.500a3.6 3.6 0 0 1-.2-7.2 4.8 4.8 0 0 1 9.2-.5 3.9 3.9 0 0 1 .3 7.700z';
const _rays = 'M12 2.500v2.200M12 19.300v2.200M2.5 12h2.200M19.3 12h2.200M5.3 5.300l1.5 1.500M17.2 17.200l1.5 1.500M5.3 18.700l1.5-1.500M17.2 6.800l1.5-1.5';

/// Kind (its colour, and whether it is a line) and path.
const pictures = <String, List<(String, String)>>{
  'sun': [('sun', 'M12 7.300a4.7 4.7 0 1 0 0 9.4 4.7 4.7 0 0 0 0-9.400z'), ('sun line', _rays)],
  'moon': [('moon', 'M19.5 14.500A8 8 0 0 1 9.5 4.500a8 8 0 1 0 10 10z')],
  'part': [('sun', 'M16 4a4.5 4.5 0 1 0 0 9 4.5 4.5 0 0 0 0-9z'), ('cloud', _cloud)],
  'partmoon': [('moon', 'M21 10.500A5.5 5.5 0 0 1 14 3.500a5.5 5.5 0 1 0 7 7z'), ('cloud', _cloud)],
  'cloud': [('cloud', _cloud)],
  'fog': [('cloud', _small), ('cloud line', 'M5 18h14M7.5 21h9')],
  'drizzle': [('cloud', _small), ('rain line', 'M8.5 18v1.500M12 18v1.500M15.5 18v1.5')],
  'rain': [('cloud', _small), ('rain line', 'M8.5 17.500l-1.2 3.500M12.5 17.500l-1.2 3.500M16.5 17.500l-1.2 3.5')],
  'ice': [('cloud', _small), ('cold line', 'M8.5 17.500l-1.2 3.500M16.5 17.500l-1.2 3.500M12 18.500v.01M12 21v.01')],
  'snow': [('cloud', _small), ('cold line', 'M8 18v.01M12 18v.01M16 18v.01M10 21v.01M14 21v.01')],
  'storm': [('cloud', _small), ('sun', 'M12.8 15.500h-3l-1.3 4h2.400L10 23l5-5h-2.800z')],
};

const icons = <String, String>{
  'places': 'M12 21s-6.5-6-6.5-11a6.5 6.5 0 0 1 13 0c0 5-6.5 11-6.5 11zM12 12.500a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5z',
  'settings': 'M4 7h9M17 7h3M4 17h3M11 17h9M15 4.500v5M9 14.500v5',
  'refresh': 'M19.5 12a7.5 7.5 0 1 1-2.2-5.300M19.5 4v4h-4',
  'close': 'M6 6l12 12M18 6L6 18',
  'up': 'M6 15l6-6 6 6',
  'plus': 'M12 5v14M5 12h14',
  'minus': 'M5 12h14',
  'trash': 'M5 7h14M10 7V4.500h4V7M7 7l1 13h8l1-13',
  'pencil': 'M4.500 19.500l1-4.500L16 4.500l3.500 3.500L9 18.500zM13.500 7l3.500 3.5',
  'here': 'M12 3v3M12 18v3M3 12h3M18 12h3M12 16a4 4 0 1 0 0-8 4 4 0 0 0 0 8z',
  'alert': 'M12 4L2.8 19.500h18.400zM12 10v4.500M12 17v.01',
};

final _tokens = RegExp(r'[a-zA-Z]|-?(?:\d+\.\d+|\d+|\.\d+)');

/// Reads the SVG path commands that the drawings use: M L H V C and
/// their relative forms, a, s and z.
Path parsePath(String d) {
  final path = Path();
  final tokens = _tokens.allMatches(d).map((m) => m[0]!).toList();
  var i = 0;
  var x = 0.0, y = 0.0, startX = 0.0, startY = 0.0;
  // The last control point, which "s" mirrors.
  var cx = 0.0, cy = 0.0;
  double next() => double.parse(tokens[i++]);
  bool more() => i < tokens.length && !RegExp('[a-zA-Z]').hasMatch(tokens[i]);
  while (i < tokens.length) {
    final command = tokens[i++];
    final lower = command.toLowerCase();
    final relative = command == lower;
    if (lower == 'z') {
      path.close();
      (x, y) = (startX, startY);
      continue;
    }
    var first = true;
    do {
      final dx = relative ? x : 0.0, dy = relative ? y : 0.0;
      switch (lower) {
        case 'm' || 'l':
          x = dx + next();
          y = dy + next();
          if (lower == 'm' && first) {
            path.moveTo(x, y);
            (startX, startY) = (x, y);
          } else {
            path.lineTo(x, y);
          }
        case 'h':
          x = dx + next();
          path.lineTo(x, y);
        case 'v':
          y = dy + next();
          path.lineTo(x, y);
        case 'c' || 's':
          final double ax, ay;
          if (lower == 'c') {
            (ax, ay) = (dx + next(), dy + next());
          } else {
            (ax, ay) = (2 * x - cx, 2 * y - cy);
          }
          (cx, cy) = (dx + next(), dy + next());
          (x, y) = (dx + next(), dy + next());
          path.cubicTo(ax, ay, cx, cy, x, y);
        case 'a':
          final rx = next(), ry = next(), turn = next();
          final large = next() != 0, sweep = next() != 0;
          x = dx + next();
          y = dy + next();
          path.arcToPoint(Offset(x, y), radius: Radius.elliptical(rx, ry), rotation: turn, largeArc: large, clockwise: sweep);
        default:
          throw FormatException('path command $command');
      }
      if (lower != 'c' && lower != 's') (cx, cy) = (x, y);
      first = false;
    } while (more());
  }
  return path;
}

final _parsed = <String, Path>{};
Path _path(String d) => _parsed[d] ??= parsePath(d);

/// The weather as a drawing; its words always stand beside it.
class Picture extends StatelessWidget {
  const Picture(this.icon, {super.key, this.day = true, this.size = 27});
  final String icon;
  final bool day;
  final double size;

  @override
  Widget build(BuildContext context) {
    final name = day ? icon : const {'sun': 'moon', 'part': 'partmoon'}[icon] ?? icon;
    return ExcludeSemantics(
        child: CustomPaint(size: Size.square(size), painter: _PicturePainter(pictures[name] ?? pictures['cloud']!, Palette.of(context))));
  }
}

class _PicturePainter extends CustomPainter {
  _PicturePainter(this.shapes, this.palette);
  final List<(String, String)> shapes;
  final Palette palette;

  @override
  void paint(Canvas canvas, Size size) {
    canvas.scale(size.width / 24);
    for (final (kind, d) in shapes) {
      final line = kind.endsWith(' line');
      final color = switch (kind.split(' ').first) {
        'sun' => palette.glow,
        'moon' => palette.muted,
        'rain' => palette.rain,
        'cold' => palette.band('cold'),
        _ => line ? palette.muted : Color.lerp(palette.surface, palette.muted, 0.55)!,
      };
      final paint = Paint()..color = color;
      if (line) {
        paint
          ..style = PaintingStyle.stroke
          ..strokeCap = StrokeCap.round
          ..strokeWidth = kind.startsWith('cold') ? 2 : 1.7;
      } else if (kind == 'cloud' && shapes.length > 1) {
        // An edge that sets the cloud off from the sun behind it.
        canvas.drawPath(_path(d), Paint()..color = palette.surface..style = PaintingStyle.stroke..strokeWidth = 1);
      }
      canvas.drawPath(_path(d), paint);
    }
  }

  @override
  bool shouldRepaint(_PicturePainter old) => old.shapes != shapes || old.palette != palette;
}

/// A button's drawing, in the colour of the icons around it.
class LineIcon extends StatelessWidget {
  const LineIcon(this.name, {super.key, this.color, this.size = 24});
  final String name;
  final Color? color;
  final double size;

  @override
  Widget build(BuildContext context) =>
      CustomPaint(size: Size.square(size), painter: _LinePainter(name, color ?? IconTheme.of(context).color ?? Palette.of(context).text));
}

class _LinePainter extends CustomPainter {
  _LinePainter(this.name, this.color);
  final String name;
  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    canvas.scale(size.width / 24);
    canvas.drawPath(
        _path(icons[name]!),
        Paint()
          ..color = color
          ..style = PaintingStyle.stroke
          ..strokeWidth = 1.9
          ..strokeCap = StrokeCap.round
          ..strokeJoin = StrokeJoin.round);
  }

  @override
  bool shouldRepaint(_LinePainter old) => old.name != name || old.color != color;
}
