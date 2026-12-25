/// The places: find one, go to one, sort and remove.
library;

import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../places/places.dart';
import '../state/settings.dart';
import '../state/state.dart';
import '../weather/client.dart';
import 'palette.dart';
import 'parts.dart';
import 'pictures.dart';

/// The search for a place, as one types. [taken] gets the id of the
/// place that was chosen.
class Finder extends ConsumerStatefulWidget {
  const Finder({super.key, required this.taken, this.focus = false});
  final void Function(String id) taken;
  final bool focus;
  @override
  ConsumerState<Finder> createState() => _FinderState();
}

class _FinderState extends ConsumerState<Finder> {
  final _text = TextEditingController();
  Timer? _timer;
  List<Found>? _found;
  String _problem = '';
  bool _locating = false;

  @override
  void dispose() {
    _timer?.cancel();
    _text.dispose();
    super.dispose();
  }

  void _typed(String _) {
    _timer?.cancel();
    _timer = Timer(const Duration(milliseconds: 300), _search);
  }

  Future<void> _search() async {
    final query = _text.text.trim();
    List<Found>? found;
    var problem = '';
    if (query.length >= 2) {
      try {
        found = await WeatherClient(services: ref.read(settingsProvider).services, get: ref.read(envProvider).get).search(query);
      } on Exception catch (e) {
        problem = e is ServiceException ? e.message : 'The search did not work';
      }
    }
    if (!mounted || query != _text.text.trim()) return;
    setState(() {
      _found = found;
      _problem = problem;
    });
  }

  void _take(Found f) => widget.taken(ref.read(listProvider.notifier).add(f));

  Future<void> _here() async {
    setState(() {
      _locating = true;
      _problem = '';
    });
    final ok = await ref.read(settingsProvider.notifier).locate();
    if (!mounted) return;
    setState(() {
      _locating = false;
      _problem = ok ? '' : 'Android does not say where the phone is. Is the location switched on and allowed for Outside?';
    });
    if (!ok) return;
    ref.read(knownProvider(Settings.hereId).notifier).forget();
    widget.taken(Settings.hereId);
  }

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    final found = _found;
    return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
      TextField(
        controller: _text,
        autofocus: widget.focus,
        onChanged: _typed,
        onSubmitted: (_) {
          if (found != null && found.isNotEmpty) _take(found.first);
        },
        textInputAction: TextInputAction.search,
        autocorrect: false,
        decoration: const InputDecoration(hintText: 'Name of a place'),
      ),
      if (_problem.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 10), child: Text(_problem, style: TextStyle(color: p.danger))),
      if (found != null && found.isEmpty) Padding(padding: const EdgeInsets.only(top: 10), child: Text('Nothing by that name.', style: TextStyle(color: p.muted))),
      for (final f in found ?? const <Found>[])
        ListTile(
          contentPadding: const EdgeInsets.symmetric(horizontal: 6),
          title: Text(f.name, style: const TextStyle(fontWeight: FontWeight.w700)),
          subtitle: Text([f.region, f.country].where((s) => s.isNotEmpty).join(', '), style: TextStyle(color: p.muted)),
          onTap: () => _take(f),
        ),
      if (found == null && ref.watch(settingsProvider).here == null)
        Align(
          alignment: Alignment.centerLeft,
          child: TextButton.icon(
            onPressed: _locating ? null : _here,
            icon: LineIcon('here', color: p.accent, size: 22),
            label: Text(_locating ? 'Looking for the phone…' : 'Where I am'),
          ),
        ),
    ]);
  }
}

class PlacesSheet extends ConsumerStatefulWidget {
  const PlacesSheet({super.key, required this.show});
  final void Function(String id) show;
  @override
  ConsumerState<PlacesSheet> createState() => _PlacesSheetState();
}

class _PlacesSheetState extends ConsumerState<PlacesSheet> {
  /// The place that was removed last, and the way back.
  (String, VoidCallback)? _removed;

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    final here = ref.watch(settingsProvider).here;
    final list = ref.watch(listProvider).shown;
    void go(String id) {
      Navigator.pop(context);
      widget.show(id);
    }

    void undo(String name, VoidCallback back) => setState(() => _removed = (name, back));
    final removed = _removed;

    Widget row(Place q, {int? index}) => ListTile(
          key: ValueKey(q.id),
          contentPadding: const EdgeInsets.only(left: 6),
          title: Text(q.name, style: const TextStyle(fontWeight: FontWeight.w700)),
          subtitle: Text(index == null ? 'Moves with the phone' : q.where, style: TextStyle(color: p.muted)),
          onTap: () => go(q.id),
          trailing: Row(mainAxisSize: MainAxisSize.min, children: [
            IconButton(
              tooltip: 'Remove ${q.name}',
              icon: LineIcon('trash', color: p.muted),
              onPressed: () {
                if (index == null) {
                  final was = ref.read(settingsProvider).get('here');
                  final settings = ref.read(settingsProvider.notifier)..set('here', '');
                  undo(q.name, () => settings.set('here', was));
                } else {
                  final places = ref.read(listProvider.notifier)..remove(q);
                  undo(q.name, () => places.restore(q));
                }
              },
            ),
            if (index != null && list.length > 1)
              ReorderableDragStartListener(
                  index: index,
                  child: Semantics(label: 'Move ${q.name}', child: Padding(padding: const EdgeInsets.all(12), child: Icon(Icons.drag_handle, color: p.muted)))),
          ]),
        );

    return Panel('Places', children: [
      Finder(taken: go),
      const SizedBox(height: 6),
      if (removed != null)
        Row(children: [
          const SizedBox(width: 6),
          Expanded(child: Text('${removed.$1} removed', style: TextStyle(color: p.muted))),
          TextButton(
              onPressed: () {
                removed.$2();
                setState(() => _removed = null);
              },
              child: const Text('Undo')),
        ]),
      if (here != null) row(here),
      ReorderableListView(
        shrinkWrap: true,
        physics: const NeverScrollableScrollPhysics(),
        buildDefaultDragHandles: false,
        onReorderItem: (from, to) => ref.read(listProvider.notifier).move(from, to),
        children: [for (final (i, q) in list.indexed) row(q, index: i)],
      ),
    ]);
  }
}
