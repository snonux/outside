/// The hours side by side; a tap on one shows the rest of it below.
library;

import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../weather/report.dart';
import 'palette.dart';
import 'parts.dart';
import 'pictures.dart';

class HourStrip extends StatefulWidget {
  const HourStrip(this.report, this.hours, {super.key});
  final Report report;
  final List<Hour> hours;
  @override
  State<HourStrip> createState() => _HourStripState();
}

class _HourStripState extends State<HourStrip> {
  int? open; // the time of the hour that is open
  ScrollController? _scroll;

  @override
  void dispose() {
    _scroll?.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final r = widget.report, hours = widget.hours;
    if (hours.isEmpty) return const SizedBox();
    final scale = MediaQuery.textScalerOf(context);
    final width = scale.scale(54);
    // Begins with the hour it is now, also in the whole of today.
    final now = hours.indexWhere((h) => h.time <= r.now && r.now < h.time + 3600);
    _scroll ??= ScrollController(initialScrollOffset: now > 0 ? now * width : 0, keepScrollOffset: false);
    final temps = hours.map((h) => h.temp);
    final low = temps.reduce(math.min), high = temps.reduce(math.max);
    final top = hours.map((h) => h.rain).fold(r.units.rain == 'in' ? 0.08 : 2.0, math.max);
    final opened = hours.where((h) => h.time == open).firstOrNull;
    return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
      SizedBox(
        height: 10 + 3 + 27 + 26 + 42 + scale.scale(20) * 4.2,
        child: ListView.builder(
          controller: _scroll,
          scrollDirection: Axis.horizontal,
          padding: const EdgeInsets.symmetric(horizontal: 10),
          itemExtent: width,
          itemCount: hours.length,
          itemBuilder: (context, i) => _column(r, hours[i], i, low, math.max(high - low, 1), top),
        ),
      ),
      Unfold(open: opened != null, child: () => Padding(padding: const EdgeInsets.fromLTRB(18, 10, 18, 4), child: HourFacts(r, opened!))),
    ]);
  }

  Widget _column(Report r, Hour h, int i, double low, double span, double top) {
    final p = Palette.of(context);
    final midnight = i > 0 && r.date(h.time) != r.date(widget.hours[i - 1].time);
    final now = h.time <= r.now && r.now < h.time + 3600;
    final clock = r.clock(h.time, short: true);
    final name = now ? 'Now' : midnight ? shortDay(r, h.time) : r.hours24 ? clock.substring(0, 2) : clock;
    final on = h.time == open;
    void tap() => setState(() => open = on ? null : h.time);
    return Semantics(
      button: true,
      selected: on,
      excludeSemantics: true,
      onTap: tap,
      label: '${now ? 'Now' : r.stamp(h.time)}: ${deg(h.temp)}, ${h.text}, rain ${h.prob.round()}%${h.air == null ? '' : ', air ${h.air!.round()}'}',
      child: InkWell(
        onTap: tap,
        borderRadius: BorderRadius.circular(14),
        child: Container(
          decoration: BoxDecoration(color: on ? p.raised : null, borderRadius: BorderRadius.circular(14)),
          padding: const EdgeInsets.symmetric(vertical: 5),
          child: Column(children: [
            Text(name, maxLines: 1, style: TextStyle(fontSize: 14, color: midnight ? p.accent : p.muted, fontWeight: midnight || now ? FontWeight.w700 : null)),
            const SizedBox(height: 3),
            Picture(h.icon, day: h.day),
            Expanded(
              child: Align(
                alignment: Alignment(0, 1 - 2 * (h.temp - low) / span),
                child: Text(deg(h.temp), style: TextStyle(fontSize: 16, fontWeight: FontWeight.w700, color: warmth(p, r, h.temp))),
              ),
            ),
            SizedBox(
              height: 26,
              width: 18,
              child: Align(
                alignment: Alignment.bottomCenter,
                child: Container(
                    height: 26 * math.min(1, h.rain / top),
                    decoration: BoxDecoration(color: p.rain, borderRadius: const BorderRadius.vertical(top: Radius.circular(3)))),
              ),
            ),
            Text(h.prob >= 10 ? '${h.prob.round()}%' : ' ', style: TextStyle(fontSize: 13, color: p.rain)),
            Row(mainAxisAlignment: MainAxisAlignment.center, children: [
              if (h.air != null) ...[
                Dot(p.band(h.airBand), size: 7),
                const SizedBox(width: 3),
                Text('${h.air!.round()}', style: TextStyle(fontSize: 13, color: p.band(h.airBand))),
              ] else
                const Text(' ', style: TextStyle(fontSize: 13)),
            ]),
          ]),
        ),
      ),
    );
  }
}

class HourFacts extends StatelessWidget {
  const HourFacts(this.r, this.h, {super.key});
  final Report r;
  final Hour h;

  @override
  Widget build(BuildContext context) {
    final u = r.units;
    return Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
      Text('${r.stamp(h.time)}: ${h.text}', style: const TextStyle(fontSize: 16, fontWeight: FontWeight.w700)),
      const SizedBox(height: 8),
      Facts([
        ('Feels like', deg(h.feels), null),
        ('Rain', '${h.prob.round()}%, ${amount(h.rain)} ${u.rain}', null),
        if (h.snow > 0) ('Snow', '${amount(h.snow)} ${u.snow}', null),
        ('Wind', '${amount(h.wind)} ${u.wind} ${h.compass}', null),
        ('Gusts', '${amount(h.gust)} ${u.wind}', null),
        ('Humidity', '${h.humidity.round()}%', null),
        ('Dew point', deg(h.dew), null),
        ('Clouds', '${h.cloud.round()}%', null),
        ('Visibility', '${h.visibility.round()} ${u.visibility}', null),
        ('Pressure', '${h.pressure.round()} hPa', null),
        ('UV index', '${h.uv.round()}', null),
      ]),
    ]);
  }
}
