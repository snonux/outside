/// Small pieces that more than one part of the page uses.
library;

import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:url_launcher/url_launcher.dart';

import '../weather/report.dart';
import 'palette.dart';

String deg(double v) => '${v.round()}°';

/// An amount without digits that say nothing: 12, 3.4, 0.25.
String amount(double v) {
  if (v >= 10) return v.toStringAsFixed(0);
  final s = v.toStringAsFixed(2);
  return s.replaceFirst(RegExp(r'\.?0+$'), '');
}

/// The colour of a temperature in the report's unit.
Color warmth(Palette p, Report r, double t) => p.warmth(r.units.temp == '°F' ? (t - 32) * 5 / 9 : t);

String shortDay(Report r, int unix) => r.weekday(unix).substring(0, 3);

class Section extends StatelessWidget {
  const Section({super.key, this.title, required this.children, this.onTap});
  final String? title;
  final List<Widget> children;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    return Padding(
      padding: const EdgeInsets.only(top: 14),
      child: Material(
        color: p.surface,
        borderRadius: BorderRadius.circular(20),
        clipBehavior: Clip.antiAlias,
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: 14),
          child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
            if (title != null) Padding(padding: const EdgeInsets.fromLTRB(18, 0, 18, 6), child: Heading(title!)),
            ...children,
          ]),
        ),
      ),
    );
  }
}

class Heading extends StatelessWidget {
  const Heading(this.text, {super.key});
  final String text;
  @override
  Widget build(BuildContext context) => Semantics(
      header: true, child: Text(text, style: TextStyle(color: Palette.of(context).muted, fontSize: 13, fontWeight: FontWeight.w600, letterSpacing: .5)));
}

/// Names with their values, in as many columns as fit.
class Facts extends StatelessWidget {
  const Facts(this.facts, {super.key});
  final List<(String, String, Color?)> facts;

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    return LayoutBuilder(builder: (context, box) {
      final wanted = MediaQuery.textScalerOf(context).scale(112);
      final columns = math.max(1, (box.maxWidth / wanted).floor());
      return Wrap(runSpacing: 10, children: [
        for (final (name, value, color) in facts)
          SizedBox(
            width: box.maxWidth / columns - 0.01,
            child: MergeSemantics(
              child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                Text(name, style: TextStyle(color: p.muted, fontSize: 13)),
                Text(value, style: TextStyle(color: color, fontSize: 16)),
              ]),
            ),
          ),
      ]);
    });
  }
}

/// A value on its scale.
class Bar extends StatelessWidget {
  const Bar(this.share, this.color, {super.key});
  final double share;
  final Color color;

  @override
  Widget build(BuildContext context) => Container(
        height: 6,
        decoration: BoxDecoration(color: Palette.of(context).raised, borderRadius: BorderRadius.circular(3)),
        alignment: Alignment.centerLeft,
        child: FractionallySizedBox(
            widthFactor: share.clamp(0.03, 1), child: Container(decoration: BoxDecoration(color: color, borderRadius: BorderRadius.circular(3)))),
      );
}

class Dot extends StatelessWidget {
  const Dot(this.color, {super.key, this.size = 9});
  final Color color;
  final double size;
  @override
  Widget build(BuildContext context) => Container(width: size, height: size, decoration: BoxDecoration(color: color, shape: BoxShape.circle));
}

/// Opens or closes what is behind a row, with a little movement unless
/// the phone is set to go without.
class Unfold extends StatelessWidget {
  const Unfold({super.key, required this.open, required this.child});
  final bool open;
  final Widget Function() child;
  @override
  Widget build(BuildContext context) => AnimatedSize(
        duration: MediaQuery.disableAnimationsOf(context) ? Duration.zero : const Duration(milliseconds: 180),
        alignment: Alignment.topCenter,
        curve: Curves.easeOut,
        child: open ? child() : const SizedBox(width: double.infinity),
      );
}

Future<void> openLink(String url) async {
  final uri = Uri.tryParse(url);
  if (uri != null && (uri.isScheme('https') || uri.isScheme('http'))) await launchUrl(uri, mode: LaunchMode.externalApplication);
}

/// Opens a [Panel] over the page.
Future<void> showPanel(BuildContext context, Widget panel) => showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      constraints: const BoxConstraints(maxWidth: 640),
      builder: (_) => panel,
    );

class Panel extends StatelessWidget {
  const Panel(this.title, {super.key, required this.children});
  final String title;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) => Padding(
        padding: EdgeInsets.only(bottom: MediaQuery.viewInsetsOf(context).bottom),
        child: SingleChildScrollView(
          padding: EdgeInsets.fromLTRB(20, 0, 20, 24 + MediaQuery.paddingOf(context).bottom),
          child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, mainAxisSize: MainAxisSize.min, children: [
            Semantics(header: true, child: Text(title, style: const TextStyle(fontSize: 21, fontWeight: FontWeight.w600))),
            const SizedBox(height: 14),
            ...children,
          ]),
        ),
      );
}
