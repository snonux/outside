/// The page of one place. First what one wants to know, then the hours,
/// the days and the air; what is behind each opens with a tap on it.
library;

import 'dart:math' as math;

import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../state/state.dart';
import '../weather/alerts.dart';
import '../weather/report.dart';
import 'days.dart';
import 'hours.dart';
import 'map_page.dart';
import 'palette.dart';
import 'parts.dart';
import 'pictures.dart';

class PlacePage extends ConsumerWidget {
  const PlacePage(this.id, {super.key, required this.refresh});
  final String id;
  final Future<void> Function() refresh;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final p = Palette.of(context);
    final known = ref.watch(knownProvider(id));
    final report = ref.watch(reportProvider(id));
    final waiting = known.busy || (known.raw == null && known.problem.isEmpty);
    return RefreshIndicator(
      onRefresh: refresh,
      color: p.accentText,
      backgroundColor: p.accent,
      child: ListView(
        key: PageStorageKey(id),
        physics: const AlwaysScrollableScrollPhysics(),
        padding: EdgeInsets.fromLTRB(14, 4, 14, 24 + MediaQuery.paddingOf(context).bottom),
        children: [
          if (report == null)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 90, horizontal: 20),
              child: Column(children: [
                Text(waiting ? 'Asking for the forecast…' : known.problem.isEmpty ? 'The saved forecast is too old.' : '${known.problem}.',
                    textAlign: TextAlign.center, style: TextStyle(color: p.muted, fontSize: 16)),
                if (!waiting) Padding(padding: const EdgeInsets.only(top: 18), child: FilledButton(onPressed: refresh, child: const Text('Try again'))),
              ]),
            )
          else ...[
            if (known.problem.isNotEmpty) _Problem('${known.problem}. This is from ${age(report.now - report.fetched)}.'),
            if (report.alerts.isNotEmpty) _AlertCard(report),
            _Now(report),
            Section(title: 'Hours', children: [HourStrip(report, report.hours.skip(report.nowIndex).take(30).toList())]),
            DaysSection(report),
            _AirSection(report, id),
            if (report.pollen.isNotEmpty) _PollenSection(report),
            _Foot(report),
          ],
        ],
      ),
    );
  }
}

class _Problem extends StatelessWidget {
  const _Problem(this.text);
  final String text;
  @override
  Widget build(BuildContext context) => Container(
        margin: const EdgeInsets.only(top: 6, bottom: 8),
        padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 10),
        decoration: BoxDecoration(color: Palette.of(context).raised, borderRadius: BorderRadius.circular(14)),
        child: Text(text),
      );
}

String _alertTime(Report r, Alert a) =>
    [if (a.from > r.now) 'from ${r.stamp(a.from)}', if (a.to > 0) 'until ${r.stamp(a.to)}'].join(', ');

class _AlertCard extends StatelessWidget {
  const _AlertCard(this.r);
  final Report r;

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    final first = r.alerts.first;
    final color = p.severity(first.severity);
    final time = _alertTime(r, first);
    return Padding(
      padding: const EdgeInsets.only(top: 6, bottom: 8),
      child: Material(
        color: p.surface,
        shape: RoundedRectangleBorder(side: BorderSide(color: color, width: 2), borderRadius: BorderRadius.circular(20)),
        clipBehavior: Clip.antiAlias,
        child: InkWell(
          onTap: () => _open(context),
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
            child: Row(children: [
              LineIcon('alert', color: color),
              const SizedBox(width: 12),
              Expanded(
                child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                  Text('${first.title}${r.alerts.length > 1 ? ' (and ${r.alerts.length - 1} more)' : ''}', style: const TextStyle(fontWeight: FontWeight.w700, fontSize: 16)),
                  if (time.isNotEmpty) Text(time, style: TextStyle(color: p.muted)),
                ]),
              ),
            ]),
          ),
        ),
      ),
    );
  }

  void _open(BuildContext context) => showPanel(context, _Alerts(r));
}

class _Alerts extends StatelessWidget {
  const _Alerts(this.r);
  final Report r;

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    return Panel('Official warnings', children: [
      for (final a in r.alerts) ...[
        Text(a.title, style: TextStyle(fontSize: 17, fontWeight: FontWeight.w700, color: p.severity(a.severity))),
        Text([a.severity, _alertTime(r, a), a.area].where((s) => s.isNotEmpty).join(', '), style: TextStyle(color: p.muted)),
        if (a.text.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 8), child: Text(a.text, style: const TextStyle(fontSize: 16))),
        if (a.advice.isNotEmpty)
          Padding(padding: const EdgeInsets.only(top: 8), child: Text(a.advice, style: const TextStyle(fontSize: 16, fontWeight: FontWeight.w700))),
        Padding(
          padding: const EdgeInsets.only(top: 8, bottom: 20),
          child: Wrap(crossAxisAlignment: WrapCrossAlignment.center, spacing: 8, children: [
            if (a.sender.isNotEmpty) Text(a.sender, style: TextStyle(color: p.muted)),
            if (a.url.isNotEmpty) TextButton(onPressed: () => openLink(a.url), child: const Text('More')),
          ]),
        ),
      ],
    ]);
  }
}

class _Now extends StatelessWidget {
  const _Now(this.r);
  final Report r;

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    final c = r.current;
    final today = r.days.firstOrNull;
    const line = TextStyle(fontSize: 17, height: 1.35);
    final bold = line.copyWith(fontWeight: FontWeight.w600);
    return Padding(
      padding: const EdgeInsets.fromLTRB(6, 8, 6, 2),
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        // Large text pushes the words below the number instead of off the
        // screen.
        Wrap(crossAxisAlignment: WrapCrossAlignment.center, spacing: 14, children: [
          FittedBox(
            fit: BoxFit.scaleDown,
            child: Row(mainAxisSize: MainAxisSize.min, children: [
              Picture(c.icon, day: c.day, size: 84),
              const SizedBox(width: 10),
              Text(deg(c.temp), style: const TextStyle(fontSize: 68, height: 1.05, fontWeight: FontWeight.w300, letterSpacing: -2)),
            ]),
          ),
          ConstrainedBox(
            constraints: BoxConstraints(maxWidth: MediaQuery.textScalerOf(context).scale(1) > 1.2 ? double.infinity : math.max(150, MediaQuery.sizeOf(context).width - 270)),
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text(c.text, style: const TextStyle(fontSize: 19, fontWeight: FontWeight.w700)),
              Text('Feels like ${deg(c.feels)}', style: TextStyle(color: p.muted, fontSize: 15)),
              if (today != null) Text('High ${deg(today.max)}, low ${deg(today.min)}', style: TextStyle(color: p.muted, fontSize: 15)),
            ]),
          ),
        ]),
        const SizedBox(height: 10),
        if (r.soon.text.isNotEmpty)
          Padding(
            padding: const EdgeInsets.only(bottom: 4),
            child: Wrap(spacing: 14, crossAxisAlignment: WrapCrossAlignment.end, children: [Text(r.soon.text, style: bold.copyWith(color: p.rain)), _Quarters(r)]),
          ),
        Text(r.headline, style: bold),
        if (r.best.text.isNotEmpty)
          Text.rich(TextSpan(children: [TextSpan(text: 'Best time outside  ', style: TextStyle(color: p.muted)), TextSpan(text: r.best.text, style: bold)]), style: line),
        if (r.yesterday.isNotEmpty) Text(r.yesterday, style: line.copyWith(color: p.muted)),
      ]),
    );
  }
}

/// The next two hours of rain, a bar for each 15 minutes.
class _Quarters extends StatelessWidget {
  const _Quarters(this.r);
  final Report r;
  @override
  Widget build(BuildContext context) {
    final top = r.soon.rain.fold(r.units.rain == 'in' ? 0.04 : 1.0, math.max);
    return ExcludeSemantics(
      child: SizedBox(
        height: 25,
        child: Row(mainAxisSize: MainAxisSize.min, crossAxisAlignment: CrossAxisAlignment.end, children: [
          for (final v in r.soon.rain)
            Container(
                width: 10,
                height: 2 + 23 * v / top,
                margin: const EdgeInsets.only(right: 3),
                decoration: BoxDecoration(color: Palette.of(context).rain, borderRadius: BorderRadius.circular(2))),
        ]),
      ),
    );
  }
}

class _AirSection extends ConsumerStatefulWidget {
  const _AirSection(this.r, this.id);
  final Report r;
  final String id; // of the place
  @override
  ConsumerState<_AirSection> createState() => _AirSectionState();
}

class _AirSectionState extends ConsumerState<_AirSection> {
  bool open = false;

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    final a = widget.r.air;
    if (a == null) {
      return Section(title: 'Air', children: [
        Padding(padding: const EdgeInsets.symmetric(horizontal: 18), child: Text('There is no air data for this place right now.', style: TextStyle(color: p.muted, fontSize: 16))),
      ]);
    }
    final color = p.band(a.band.key);
    return Padding(
      padding: const EdgeInsets.only(top: 14),
      child: Material(
        color: p.surface,
        borderRadius: BorderRadius.circular(20),
        clipBehavior: Clip.antiAlias,
        child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
          Semantics(
            button: true,
            expanded: open,
            child: InkWell(
              onTap: () => setState(() => open = !open),
              child: Padding(
                padding: const EdgeInsets.fromLTRB(18, 14, 18, 14),
                child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                  Row(children: [
                    const Expanded(child: Heading('Air')),
                    AnimatedRotation(turns: open ? 0 : .5, duration: const Duration(milliseconds: 180), child: LineIcon('up', color: p.muted, size: 20)),
                  ]),
                  Wrap(crossAxisAlignment: WrapCrossAlignment.end, spacing: 10, children: [
                    Text('${a.band.label} ${a.index.round()}', style: TextStyle(fontSize: 21, fontWeight: FontWeight.w700, color: color)),
                    if (a.main.isNotEmpty) Text('mostly ${a.main}', style: TextStyle(color: p.muted, fontSize: 16)),
                  ]),
                  const SizedBox(height: 4),
                  Text(a.advice, style: const TextStyle(fontSize: 16)),
                  if (a.cleanest.isNotEmpty) Text('Cleanest ${a.cleanest}', style: TextStyle(color: p.muted, fontSize: 16)),
                ]),
              ),
            ),
          ),
          Unfold(open: open, child: () => _more(a, p)),
        ]),
      ),
    );
  }

  void _devices() {
    final place = ref.read(placesProvider).where((q) => q.id == widget.id).firstOrNull;
    if (place != null) Navigator.of(context).push(MaterialPageRoute<void>(builder: (_) => MapPage(place)));
  }

  Widget _more(Air a, Palette p) {
    final top = a.scale.key == 'us' ? 300 : 100;
    return Padding(
      padding: const EdgeInsets.fromLTRB(18, 0, 18, 16),
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        for (final x in a.pollutants)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 7),
            child: MergeSemantics(
              child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                Wrap(spacing: 10, children: [
                  Text(x.label, style: const TextStyle(fontWeight: FontWeight.w700, fontSize: 15)),
                  Text(x.text, style: TextStyle(color: p.band(x.band), fontSize: 15)),
                  Text('${amount(x.value)} µg/m³', style: TextStyle(color: p.muted, fontSize: 15)),
                ]),
                Padding(padding: const EdgeInsets.symmetric(vertical: 5), child: Bar(x.index / top, p.band(x.band))),
                Text(x.about, style: TextStyle(color: p.muted, fontSize: 13)),
              ]),
            ),
          ),
        const SizedBox(height: 6),
        Text('${a.scale.label}. ${a.source}${a.calculated == null ? '' : ' The model says ${a.calculated!.round()}.'}', style: TextStyle(color: p.muted, fontSize: 13)),
        TextButton.icon(onPressed: _devices, style: TextButton.styleFrom(padding: EdgeInsets.zero), icon: LineIcon('places', color: p.accent, size: 20), label: const Text('Devices on the map')),
      ]),
    );
  }
}

class _PollenSection extends StatelessWidget {
  const _PollenSection(this.r);
  final Report r;

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    final there = r.pollen.where((x) => x.level != 0).toList();
    final scale = MediaQuery.textScalerOf(context);
    Widget level(Pollen x) =>
        Text(x.text.isEmpty ? '${x.value.round()} grains/m³' : x.text, style: TextStyle(fontSize: 15, color: x.band.isEmpty ? null : p.band(x.band)));
    return Section(title: 'Pollen', children: [
      if (there.isEmpty) Padding(padding: const EdgeInsets.symmetric(horizontal: 18), child: Text('None today.', style: TextStyle(color: p.muted, fontSize: 16))),
      for (final x in there)
        MergeSemantics(
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 5),
            child: Row(children: [
              SizedBox(width: scale.scale(80), child: Text(x.label, style: const TextStyle(fontWeight: FontWeight.w700, fontSize: 15))),
              // Large letters need the room of the bar.
              if (scale.scale(1) < 1.4) Expanded(child: x.level > 0 ? Bar(x.level / 4, p.band(x.band)) : const SizedBox()),
              const SizedBox(width: 12),
              if (scale.scale(1) < 1.4) SizedBox(width: scale.scale(96), child: level(x)) else Flexible(child: level(x)),
            ]),
          ),
        ),
    ]);
  }
}

/// How old it is and whose data it is: the licences ask for the links.
class _Foot extends StatefulWidget {
  const _Foot(this.r);
  final Report r;
  @override
  State<_Foot> createState() => _FootState();
}

class _FootState extends State<_Foot> {
  final meteo = TapGestureRecognizer()..onTap = () => openLink('https://open-meteo.com/');
  final cams = TapGestureRecognizer()..onTap = () => openLink('https://atmosphere.copernicus.eu/');

  @override
  void dispose() {
    meteo.dispose();
    cams.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context), r = widget.r;
    final link = TextStyle(color: p.accent, decoration: TextDecoration.underline, decorationColor: p.accent);
    return Padding(
      padding: const EdgeInsets.fromLTRB(10, 18, 10, 0),
      child: Text.rich(
        TextSpan(children: [
          TextSpan(text: 'Updated ${age(r.now - r.fetched)}. '),
          if (!r.alertsOk) const TextSpan(text: 'Official warnings could not be asked for. '),
          if (r.model.isNotEmpty) TextSpan(text: 'Forecast: ${r.model}. '),
          const TextSpan(text: 'Data: '),
          TextSpan(text: 'Open-Meteo.com', style: link, recognizer: meteo),
          const TextSpan(text: ' (CC BY 4.0), '),
          TextSpan(text: 'CAMS ENSEMBLE', style: link, recognizer: cams),
          const TextSpan(text: ', Sensor.Community, World Air Quality Index, GeoNames, © OpenStreetMap.'),
        ]),
        textAlign: TextAlign.center,
        style: TextStyle(color: p.muted, fontSize: 13, height: 1.5),
      ),
    );
  }
}
