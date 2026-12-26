/// The devices that measure the air around a place, on a map. One of them
/// can be chosen to stand for the place. A page of its own and not a
/// sheet: a sheet would take the finger that moves the map.
library;

import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:latlong2/latlong.dart';

import '../places/places.dart';
import '../state/settings.dart';
import '../state/state.dart';
import '../weather/client.dart';
import '../weather/measure.dart';
import '../weather/report.dart';
import '../weather/stations.dart';
import '../weather/tables.dart';
import 'palette.dart';
import 'parts.dart';
import 'pictures.dart';

class MapPage extends ConsumerStatefulWidget {
  const MapPage(this.place, {super.key});
  final Place place;
  @override
  ConsumerState<MapPage> createState() => _MapPageState();
}

class _MapPageState extends ConsumerState<MapPage> {
  final _map = MapController();
  late final WeatherClient _client;
  late final List<Choice> _networks;
  late final Tables _tables;
  late String _network;
  List<Station> _found = const [];
  Station? _picked;
  String _note = 'Asking for the devices…';
  Timer? _rest;
  int _asked = 0; // only the last question counts

  @override
  void initState() {
    super.initState();
    final env = ref.read(envProvider), settings = ref.read(settingsProvider);
    _tables = env.tables;
    _client = WeatherClient(services: settings.services, get: env.get, tables: _tables);
    // The official stations only with a token: without one they say nothing.
    _networks = [for (final c in _tables.airs) if (c.network.isNotEmpty && (c.key != 'official' || settings.get('waqi_token').isNotEmpty)) c];
    _network = _networks.any((c) => c.key == settings.get('air_source')) ? settings.get('air_source') : _networks.first.key;
    final station = settings.station(widget.place.id);
    if (station.isNotEmpty) unawaited(_details(station));
  }

  @override
  void dispose() {
    _rest?.cancel();
    _map.dispose();
    super.dispose();
  }

  /// Asks when the map has come to rest, not for each step on the way.
  void _moved() {
    _rest?.cancel();
    _rest = Timer(const Duration(milliseconds: 400), _load);
  }

  Future<void> _load() async {
    final mine = ++_asked, b = _map.camera.visibleBounds;
    List<Station>? found;
    var note = '';
    try {
      found = await _client.stations(_network, (b.south, b.west, b.north, b.east));
      note = switch (found.length) {
        0 => 'No device reports from here.',
        1 => 'One device. Tap it to see what it measures.',
        final n => '$n devices. Tap one to see what it measures.',
      };
      if (found.any((s) => s.us != null)) note += ' The numbers on the map are the US index.';
    } on ServiceException catch (e) {
      note = '${e.message}.';
    } on Object {
      note = 'The measurements could not be read.';
    }
    if (!mounted || mine != _asked) return;
    setState(() {
      _found = found ?? _found;
      _note = note;
    });
  }

  /// Shows one device; a map of official stations has only their index,
  /// so what they measure is asked for.
  Future<void> _details(String id) async {
    final known = _found.where((s) => s.id == id).firstOrNull;
    if (known != null) setState(() => _picked = known);
    if (known != null && known.values.isNotEmpty) return;
    try {
      final full = await _client.station(id);
      if (mounted && (_picked == null || _picked!.id == id)) setState(() => _picked = full);
    } on Object catch (e) {
      if (mounted) setState(() => _note = e is ServiceException ? '${e.message}.' : 'The device could not be asked.');
    }
  }

  void _zoom(double step) => _map.move(_map.camera.center, (_map.camera.zoom + step).clamp(_minZoom, _maxZoom));

  // Closer says nothing more, wider is too much to ask for.
  static const _minZoom = 9.0, _maxZoom = 17.0;

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    return Scaffold(
      appBar: AppBar(
        backgroundColor: p.background,
        foregroundColor: p.text,
        surfaceTintColor: Colors.transparent,
        title: Text('The air around ${widget.place.name}', style: const TextStyle(fontSize: 19)),
      ),
      body: SafeArea(
        child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
          if (_networks.length > 1)
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 0, 16, 6),
              child: DropdownButton<String>(
                isExpanded: true,
                underline: const SizedBox(),
                dropdownColor: p.raised,
                value: _network,
                onChanged: (v) {
                  setState(() {
                    _network = v!;
                    _found = const [];
                    _note = 'Asking for the devices…';
                  });
                  unawaited(_load());
                },
                items: [for (final c in _networks) DropdownMenuItem(value: c.key, child: Text(c.network))],
              ),
            ),
          Expanded(child: _ground(p)),
          ConstrainedBox(
            // The map keeps the larger part, also with large letters.
            constraints: BoxConstraints(maxHeight: MediaQuery.sizeOf(context).height * .42),
            child: SingleChildScrollView(
              padding: const EdgeInsets.fromLTRB(18, 12, 18, 16),
              child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                Text(_note, style: TextStyle(color: p.muted)),
                if (_picked case final s?) _Device(widget.place, s),
              ]),
            ),
          ),
        ]),
      ),
    );
  }

  Widget _ground(Palette p) {
    final options = ref.watch(settingsProvider).options, home = LatLng(widget.place.lat, widget.place.lon);
    return FlutterMap(
      mapController: _map,
      options: MapOptions(
        initialCenter: home,
        minZoom: _minZoom,
        maxZoom: _maxZoom,
        backgroundColor: p.raised,
        interactionOptions: const InteractionOptions(flags: InteractiveFlag.all & ~InteractiveFlag.rotate),
        onMapReady: _moved,
        onPositionChanged: (_, _) => _moved(),
      ),
      children: [
        TileLayer(urlTemplate: ref.read(settingsProvider).tiles, maxNativeZoom: 19, tileProvider: ref.read(envProvider).tiles()),
        MarkerLayer(markers: [
          for (final s in _found)
            if (s.id != _picked?.id) _mark(Reading.of(s, options, _tables), p),
          Marker(point: home, width: 26, height: 26, child: IgnorePointer(child: DecoratedBox(decoration: BoxDecoration(shape: BoxShape.circle, border: Border.all(color: p.accent, width: 3))))),
          if (_picked case final s?) _mark(Reading.of(s, options, _tables), p), // on top of its neighbours
        ]),
        Align(
          alignment: Alignment.topRight,
          child: Padding(
            padding: const EdgeInsets.all(8),
            child: Column(mainAxisSize: MainAxisSize.min, spacing: 6, children: [
              for (final (icon, name, step) in [('plus', 'Closer', 1.0), ('minus', 'Further away', -1.0)])
                IconButton(tooltip: name, onPressed: () => _zoom(step), style: IconButton.styleFrom(backgroundColor: p.surface), icon: LineIcon(icon, color: p.text)),
            ]),
          ),
        ),
        // Their licence asks for the credit on the map itself.
        Align(
          alignment: Alignment.bottomRight,
          child: Material(
            color: p.surface,
            child: InkWell(
              onTap: () => openLink('https://www.openstreetmap.org/copyright'),
              child: Padding(padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3), child: Text('© OpenStreetMap contributors', style: TextStyle(color: p.accent, fontSize: 12))),
            ),
          ),
        ),
      ],
    );
  }

  Marker _mark(Reading r, Palette p) {
    final chosen = r.station.id == _picked?.id;
    return Marker(
      point: LatLng(r.station.lat, r.station.lon),
      width: 38, height: 38, // the finger's part; what is seen is smaller
      child: Semantics(
        button: true,
        selected: chosen,
        label: '${r.station.name}: ${_said(r)}',
        excludeSemantics: true,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: () => _details(r.station.id),
          child: Center(
            child: Container(
              width: 28, height: 28,
              alignment: Alignment.center,
              decoration: BoxDecoration(
                color: r.band == null ? p.muted : p.band(r.band!.key),
                shape: BoxShape.circle,
                border: Border.all(color: chosen ? p.accent : p.surface, width: chosen ? 4 : 2),
              ),
              // As large as fits, whatever the size of the letters is set to.
              child: FittedBox(fit: BoxFit.scaleDown, child: Text(r.index == null ? '' : '${r.index!.round()}', style: TextStyle(color: p.surface, fontSize: 11, fontWeight: FontWeight.w700))),
            ),
          ),
        ),
      ),
    );
  }
}

String _said(Reading r) => r.index == null ? 'nothing right now' : '${r.band!.label} ${r.index!.round()}';

/// What one device measures, and the button that takes it.
class _Device extends ConsumerWidget {
  const _Device(this.place, this.station);
  final Place place;
  final Station station;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final p = Palette.of(context), env = ref.read(envProvider), settings = ref.watch(settingsProvider);
    final r = Reading.of(station, settings.options, env.tables);
    final mine = settings.station(place.id) == station.id;
    final old = env.now().millisecondsSinceEpoch ~/ 1000 - station.time;
    return Padding(
      padding: const EdgeInsets.only(top: 10),
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, spacing: 8, children: [
        Text(station.name, style: const TextStyle(fontSize: 17, fontWeight: FontWeight.w700)),
        Wrap(spacing: 8, children: [
          Text(_said(r), style: TextStyle(fontWeight: FontWeight.w700, color: r.band == null ? p.muted : p.band(r.band!.key))),
          Text('${r.scale.label}, ${age(old)}', style: TextStyle(color: p.muted)),
        ]),
        if (station.values.isNotEmpty)
          Facts([
            for (final q in env.tables.pollutants)
              if (station.values[q.key] case final v?) (q.label, '${amount(v)} µg/m³', null),
          ]),
        FilledButton(
          style: mine ? FilledButton.styleFrom(backgroundColor: p.raised, foregroundColor: p.text) : null,
          onPressed: () => ref.read(settingsProvider.notifier).set(Settings.stationKey(place.id), mine ? '' : station.id),
          child: Text(mine ? 'Stop using it for ${place.name}' : 'Use it for ${place.name}'),
        ),
      ]),
    );
  }
}
