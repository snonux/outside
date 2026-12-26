/// The one screen: the names of the places on top, the page of each
/// below, a swipe apart.
library;

import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../background/job.dart';
import '../state/settings.dart';
import '../state/state.dart';
import 'page.dart';
import 'palette.dart';
import 'parts.dart';
import 'pictures.dart';
import 'places_sheet.dart';
import 'settings_sheet.dart';

class Home extends ConsumerStatefulWidget {
  const Home({super.key});
  @override
  ConsumerState<Home> createState() => _HomeState();
}

class _HomeState extends ConsumerState<Home> {
  final _pages = PageController();
  late final AppLifecycleListener _life;
  Timer? _minutes;
  String _at = ''; // the id of the place that is shown

  @override
  void initState() {
    super.initState();
    _life = AppLifecycleListener(onShow: _wake, onHide: () => _minutes?.cancel());
    Future.microtask(_wake);
  }

  @override
  void dispose() {
    _minutes?.cancel();
    _life.dispose();
    _pages.dispose();
    super.dispose();
  }

  /// At the start and whenever the app comes back to the front.
  void _wake() {
    if (!mounted) return;
    _minutes?.cancel();
    _minutes = Timer.periodic(const Duration(minutes: 1), (_) => ref.read(clockProvider.notifier).tick());
    ref.read(clockProvider.notifier).tick();
    unawaited(ref.read(listProvider.notifier).sync());
    unawaited(ref.read(settingsProvider.notifier).schedule());
    unawaited(_load());
    unawaited(_moveHere());
  }

  /// Follows the phone; not more often than the forecast is made new.
  Future<void> _moveHere() async {
    final was = ref.read(settingsProvider).here;
    if (was == null) return;
    if (!await ref.read(settingsProvider.notifier).locate() || !mounted) return;
    final now = ref.read(settingsProvider).here!;
    if ((now.lat - was.lat).abs() < 0.03 && (now.lon - was.lon).abs() < 0.03) return;
    ref.read(knownProvider(Settings.hereId).notifier).forget();
    await _load();
  }

  Future<void> _load({bool force = false}) async {
    final places = ref.read(placesProvider);
    if (places.isEmpty) return;
    final id = places.any((p) => p.id == _at) ? _at : places.first.id;
    await ref.read(knownProvider(id).notifier).load(force: force);
    if (!mounted) return;
    ref.read(clockProvider.notifier).tick();
    // The widget shows the first place.
    final report = ref.read(reportProvider(id));
    if (id == places.first.id && report != null) {
      await showWidget(ref.read(envProvider), ref.read(themesProvider), ref.read(settingsProvider), places.first.name, report);
    }
  }

  void _show(String id) {
    // After the frame in which a new place has its page.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final i = ref.read(placesProvider).indexWhere((p) => p.id == id);
      if (i < 0 || !mounted) return;
      if (_pages.hasClients) _pages.jumpToPage(i);
      _seen(i);
    });
    WidgetsBinding.instance.ensureVisualUpdate();
  }

  void _seen(int i) {
    final places = ref.read(placesProvider);
    if (i >= places.length) return;
    setState(() => _at = places[i].id);
    unawaited(_load());
  }

  void _places() => showPanel(context, PlacesSheet(show: _show));
  void _settings() => showPanel(context, const SettingsSheet());

  @override
  Widget build(BuildContext context) {
    final places = ref.watch(placesProvider);
    // The list has changed (sorted, removed, synced): stay at the place.
    ref.listen(placesProvider, (before, after) {
      if (after.isEmpty) return;
      final i = after.indexWhere((p) => p.id == _at);
      _show(i < 0 ? after.first.id : _at);
    });
    final at = places.indexWhere((p) => p.id == _at).clamp(0, places.isEmpty ? 0 : places.length - 1);
    final shown = places.isEmpty ? '' : places[at].id; // before the first swipe _at is empty
    // Other sources, or another device: what is kept is from the old ones.
    ref.listen(settingsProvider.select((s) => (s.sources(shown), s.get('waqi_token'))), (_, _) => unawaited(_load()));
    return Scaffold(
      body: SafeArea(
        bottom: false,
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 680),
            child: Column(children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(8, 4, 6, 4),
                child: Row(children: [
                  Expanded(child: places.isEmpty ? const SizedBox() : _Tabs([for (final p in places) (p.id, p.name)], at, _show)),
                  if (places.isNotEmpty) IconButton(tooltip: 'Places', onPressed: _places, icon: LineIcon('places', color: Palette.of(context).muted)),
                  IconButton(tooltip: 'Settings', onPressed: _settings, icon: LineIcon('settings', color: Palette.of(context).muted)),
                ]),
              ),
              Expanded(
                child: places.isEmpty
                    ? _Empty(_show)
                    : PageView.builder(
                        controller: _pages,
                        onPageChanged: _seen,
                        itemCount: places.length,
                        itemBuilder: (_, i) => PlacePage(places[i].id, key: ValueKey(places[i].id), refresh: () => _load(force: true)),
                      ),
              ),
            ]),
          ),
        ),
      ),
    );
  }
}

class _Tabs extends StatefulWidget {
  const _Tabs(this.names, this.at, this.show);
  final List<(String, String)> names;
  final int at;
  final void Function(String id) show;
  @override
  State<_Tabs> createState() => _TabsState();
}

class _TabsState extends State<_Tabs> {
  final _current = GlobalKey();

  @override
  void didUpdateWidget(_Tabs old) {
    super.didUpdateWidget(old);
    if (old.at == widget.at) return;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final c = _current.currentContext;
      if (c != null) Scrollable.ensureVisible(c, alignment: 0.5, duration: const Duration(milliseconds: 150));
    });
  }

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    return SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      child: Row(children: [
        for (final (i, (id, name)) in widget.names.indexed)
          Semantics(
            key: i == widget.at ? _current : null,
            selected: i == widget.at,
            button: true,
            child: Material(
              color: i == widget.at ? p.accent : Colors.transparent,
              borderRadius: BorderRadius.circular(24),
              clipBehavior: Clip.antiAlias,
              child: InkWell(
                onTap: () => widget.show(id),
                child: Container(
                  constraints: const BoxConstraints(minHeight: 44),
                  alignment: Alignment.center,
                  padding: const EdgeInsets.symmetric(horizontal: 15),
                  child: Text(name, style: TextStyle(fontSize: 16, color: i == widget.at ? p.accentText : p.muted, fontWeight: i == widget.at ? FontWeight.w600 : null)),
                ),
              ),
            ),
          ),
      ]),
    );
  }
}

/// The first start.
class _Empty extends StatelessWidget {
  const _Empty(this.show);
  final void Function(String id) show;
  @override
  Widget build(BuildContext context) => ListView(padding: const EdgeInsets.symmetric(horizontal: 28), children: [
        const SizedBox(height: 60),
        const Center(child: Picture('part', size: 120)),
        const SizedBox(height: 12),
        const Text('Where are you?', textAlign: TextAlign.center, style: TextStyle(fontSize: 26, fontWeight: FontWeight.w600)),
        const SizedBox(height: 22),
        Finder(taken: show),
        Text('You can add as many places as you like later. The app asks for nothing else.',
            textAlign: TextAlign.center, style: TextStyle(color: Palette.of(context).muted)),
      ]);
}
