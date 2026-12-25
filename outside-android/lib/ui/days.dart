/// The days below each other; a tap on one opens it.
library;

import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../weather/report.dart';
import 'hours.dart';
import 'palette.dart';
import 'parts.dart';
import 'pictures.dart';

class DaysSection extends StatefulWidget {
  const DaysSection(this.report, {super.key});
  final Report report;
  @override
  State<DaysSection> createState() => _DaysSectionState();
}

class _DaysSectionState extends State<DaysSection> {
  String? open; // the date that is open

  @override
  Widget build(BuildContext context) {
    final r = widget.report;
    if (r.days.isEmpty) return const SizedBox();
    final low = r.days.map((d) => d.min).reduce(math.min), high = r.days.map((d) => d.max).reduce(math.max);
    return Section(title: 'Days', children: [
      for (final (i, d) in r.days.indexed) ...[
        if (i > 0) const Divider(indent: 18, endIndent: 18),
        _row(r, d, low, math.max(high - low, 1)),
        Unfold(open: open == d.date, child: () => _more(r, d)),
      ],
    ]);
  }

  Widget _row(Report r, Day d, double low, double span) {
    final p = Palette.of(context);
    final scale = MediaQuery.textScalerOf(context);
    final on = open == d.date;
    void tap() => setState(() => open = on ? null : d.date);
    Widget cell(BuildContext context, double width, String text, {Color? color, bool bold = false, TextAlign align = TextAlign.right, double size = 16}) => SizedBox(
        width: MediaQuery.textScalerOf(context).scale(width),
        child: Text(text, maxLines: 1, softWrap: false, textAlign: align, style: TextStyle(fontSize: size, color: color, fontWeight: bold ? FontWeight.w700 : null)));
    return Semantics(
      button: true,
      expanded: on,
      excludeSemantics: true,
      onTap: tap,
      label: '${d.name}: ${d.text}, ${deg(d.min)} to ${deg(d.max)}, rain ${d.prob.round()}%${d.airText.isEmpty ? '' : ', air ${d.airText.toLowerCase()}'}',
      child: InkWell(
        onTap: tap,
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 10),
          child: LayoutBuilder(builder: (context, box) {
            // Large letters take the room of the bar, and then grow only
            // as far as the row has room.
            const letters = 178, rest = 27 + 26 + 9;
            final bar = box.maxWidth - rest - scale.scale(letters.toDouble()) >= 24;
            return MediaQuery.withClampedTextScaling(
              maxScaleFactor: math.max(0.8, (box.maxWidth - rest) / letters),
              child: Builder(
                builder: (context) => Row(children: [
                  cell(context, 60, d.name == 'Today' ? 'Today' : '${shortDay(r, d.time + 3 * 3600)} ${int.parse(d.date.substring(8))}', align: TextAlign.left, bold: on),
                  Picture(d.icon),
                  cell(context, 42, d.prob >= 10 ? '${d.prob.round()}%' : '', color: p.rain, size: 13),
                  cell(context, 38, deg(d.min), color: warmth(p, r, d.min)),
                  const SizedBox(width: 10),
                  Expanded(child: bar ? _Span((d.min - low) / span, (d.max - low) / span, warmth(p, r, d.min), warmth(p, r, d.max)) : const SizedBox()),
                  const SizedBox(width: 4),
                  cell(context, 38, deg(d.max), color: warmth(p, r, d.max), bold: true),
                  const SizedBox(width: 12),
                  Dot(d.airBand.isEmpty ? Colors.transparent : p.band(d.airBand)),
                ]),
              ),
            );
          }),
        ),
      ),
    );
  }

  Widget _more(Report r, Day d) {
    final p = Palette.of(context), u = r.units;
    return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
      Padding(
        padding: const EdgeInsets.fromLTRB(18, 4, 18, 12),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Text(d.text, style: const TextStyle(fontSize: 16, fontWeight: FontWeight.w700)),
          const SizedBox(height: 8),
          Facts([
            ('Rain', '${d.prob.round()}%, ${amount(d.rain)} ${u.rain}', null),
            if (d.snow > 0) ('Snow', '${amount(d.snow)} ${u.snow}', null),
            ('Wind', '${amount(d.wind)} ${u.wind}', null),
            ('Gusts', '${amount(d.gust)} ${u.wind}', null),
            ('UV index', '${d.uv.round()}, ${d.uvText.toLowerCase()}', p.band(d.uvBand)),
            if (d.sunrise > 0) ('Sunrise', r.clock(d.sunrise), null),
            if (d.sunset > 0) ('Sunset', r.clock(d.sunset), null),
            if (d.name == 'Today') ('Moon', r.moonText, null),
            if (d.airText.isNotEmpty) ('Air, worst', d.airText, p.band(d.airBand)),
          ]),
        ]),
      ),
      HourStrip(r, [for (final h in r.hours) if (r.date(h.time) == d.date) h]),
      const SizedBox(height: 8),
    ]);
  }
}

/// Where the day's temperatures lie among those of all the days.
class _Span extends StatelessWidget {
  const _Span(this.from, this.to, this.low, this.high);
  final double from, to;
  final Color low, high;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
        builder: (context, box) => Container(
          height: 6,
          decoration: BoxDecoration(color: Palette.of(context).raised, borderRadius: BorderRadius.circular(3)),
          alignment: Alignment.centerLeft,
          padding: EdgeInsets.only(left: box.maxWidth * from),
          child: Container(
            width: math.max(6, box.maxWidth * (to - from)),
            decoration: BoxDecoration(gradient: LinearGradient(colors: [low, high]), borderRadius: BorderRadius.circular(3)),
          ),
        ),
      );
}
