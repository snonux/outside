/// The settings on one page: what most people change first, the server
/// and the services folded away below.
library;

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../places/server.dart';
import '../state/settings.dart';
import '../state/state.dart';
import '../weather/client.dart';
import '../weather/tables.dart';
import 'palette.dart';
import 'parts.dart';

final themesProvider = Provider<Themes>((ref) => throw UnimplementedError('given by main'));

class SettingsSheet extends ConsumerStatefulWidget {
  const SettingsSheet({super.key});
  @override
  ConsumerState<SettingsSheet> createState() => _SettingsSheetState();
}

class _SettingsSheetState extends ConsumerState<SettingsSheet> {
  bool _refused = false; // Android does not allow notifications

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    final settings = ref.watch(settingsProvider);
    final set = ref.read(settingsProvider.notifier);

    Widget toggle(String key, String title, String about, {Future<bool> Function()? first}) => SwitchListTile(
          contentPadding: EdgeInsets.zero,
          title: Text(title),
          subtitle: Text(about, style: TextStyle(color: p.muted)),
          value: settings.on(key),
          onChanged: (on) async {
            if (on && first != null && !await first()) return;
            set.toggle(key, on);
          },
        );

    Future<bool> mayNotify() async {
      final may = await ref.read(envProvider).platform.askToNotify();
      if (mounted) setState(() => _refused = !may);
      return may;
    }

    final t = ref.read(envProvider).tables;
    final sources = '${t.model(settings.get('weather_model')).label} weather, air ${t.air(settings.get('air_source')).label.toLowerCase()}';

    return Panel('Settings', children: [
      for (final e in choices.entries) _Choose(e.key, e.value.$1, e.value.$2),
      toggle('sensitive', 'Careful air advice', 'For asthma, heart or lung disease, children and older people'),
      _Fold('Sources', sources, const _SourceForm()),
      const _Title('Theme'),
      _ThemeGrid(settings.get('theme'), (name) => set.set('theme', name)),
      const _Title('Tell me about'),
      if (_refused) Text('Notifications are switched off for Outside in the Android settings.', style: TextStyle(color: p.danger)),
      for (final (key, title, about) in noticeKinds) toggle(key, title, about, first: mayNotify),
      const SizedBox(height: 8),
      _Fold('My server', settings.get('server').isEmpty ? 'Keeps the places of your devices in step' : Uri.parse(settings.get('server')).host, const _ServerForm()),
      _Fold('Weather services', 'Other addresses, for your own Open-Meteo', const _ServiceForm()),
    ]);
  }
}

/// One setting with its choices. [wide]: their names need the whole row.
class _Choose extends ConsumerWidget {
  const _Choose(this.setting, this.title, this.options, {this.wide = false});
  final String setting, title;
  final List<(String, String)> options;
  final bool wide;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final chosen = ref.watch(settingsProvider).get(setting);
    final name = Text(title, style: const TextStyle(fontSize: 16));
    final menu = DropdownButton<String>(
      isExpanded: true,
      underline: const SizedBox(),
      value: options.any((o) => o.$1 == chosen) ? chosen : options.first.$1,
      onChanged: (v) => ref.read(settingsProvider.notifier).set(setting, v!),
      dropdownColor: Palette.of(context).raised,
      items: [for (final (value, label) in options) DropdownMenuItem(value: value, child: Text(label, overflow: TextOverflow.ellipsis))],
    );
    return Padding(
      padding: const EdgeInsets.only(bottom: 10),
      child: wide
          ? Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [Text(title, style: TextStyle(color: Palette.of(context).muted, fontSize: 13)), menu])
          : Row(children: [Expanded(child: name), SizedBox(width: MediaQuery.textScalerOf(context).scale(130), child: menu)]),
    );
  }
}

/// Where the weather and the air come from.
class _SourceForm extends ConsumerWidget {
  const _SourceForm();

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final p = Palette.of(context), t = ref.read(envProvider).tables, settings = ref.watch(settingsProvider);
    final model = t.model(settings.get('weather_model')), air = t.air(settings.get('air_source'));
    List<(String, String)> named(List<Choice> list) => [for (final c in list) (c.key, c.label)];
    Widget about(String text) => Padding(padding: const EdgeInsets.only(bottom: 14), child: Text(text, style: TextStyle(color: p.muted, fontSize: 13)));
    return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
      _Choose('weather_model', 'Weather from', named(t.models), wide: true),
      about('${model.about}.'),
      _Choose('air_source', 'Air from', named(t.airs), wide: true),
      about('${air.about}.'),
      if (air.network.isNotEmpty) _Choose('air_pick', 'Which device counts', named(t.picks), wide: true),
      if (air.key == 'official') ...[
        const _TokenField(),
        Align(
          alignment: Alignment.centerLeft,
          child: TextButton(onPressed: () => openLink('https://aqicn.org/data-platform/token/'), child: const Text('Get a free one')),
        ),
      ],
    ]);
  }
}

/// Saved when it is complete, not with each letter: every change asks the
/// service anew.
class _TokenField extends ConsumerStatefulWidget {
  const _TokenField();
  @override
  ConsumerState<_TokenField> createState() => _TokenFieldState();
}

class _TokenFieldState extends ConsumerState<_TokenField> {
  late final _text = TextEditingController(text: ref.read(settingsProvider).get('waqi_token'));
  late final _set = ref.read(settingsProvider.notifier);
  final _focus = FocusNode();

  @override
  void initState() {
    super.initState();
    _focus.addListener(() {
      if (!_focus.hasFocus) _save();
    });
  }

  void _save() {
    if (_text.text.trim() != ref.read(settingsProvider).get('waqi_token')) _set.set('waqi_token', _text.text.trim());
  }

  @override
  void dispose() {
    _focus.dispose();
    _text.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => TextField(
        controller: _text,
        focusNode: _focus,
        autocorrect: false,
        enableSuggestions: false,
        onTapOutside: (_) => _focus.unfocus(),
        decoration: const InputDecoration(labelText: 'Your token for aqicn.org', floatingLabelBehavior: FloatingLabelBehavior.always),
      );
}

class _Title extends StatelessWidget {
  const _Title(this.text);
  final String text;
  @override
  Widget build(BuildContext context) => Padding(padding: const EdgeInsets.only(top: 18, bottom: 8), child: Heading(text));
}

class _Fold extends StatelessWidget {
  const _Fold(this.title, this.about, this.child);
  final String title, about;
  final Widget child;
  @override
  Widget build(BuildContext context) => ExpansionTile(
        tilePadding: EdgeInsets.zero,
        childrenPadding: const EdgeInsets.only(top: 4, bottom: 14),
        shape: const Border(),
        title: Text(title),
        subtitle: Text(about, style: TextStyle(color: Palette.of(context).muted)),
        children: [child],
      );
}

class _ThemeGrid extends ConsumerWidget {
  const _ThemeGrid(this.chosen, this.choose);
  final String chosen;
  final void Function(String name) choose;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final now = Palette.of(context);
    return LayoutBuilder(builder: (context, box) {
      final columns = (box.maxWidth / 150).floor().clamp(2, 4);
      final width = (box.maxWidth - 10 * (columns - 1)) / columns;
      return Wrap(spacing: 10, runSpacing: 10, children: [
        for (final t in <Palette?>[null, ...ref.watch(themesProvider).all])
          SizedBox(
            width: width,
            child: Semantics(
              selected: chosen == (t?.name ?? ''),
              button: true,
              child: Material(
                color: t?.background ?? now.raised,
                shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(14),
                  side: BorderSide(color: chosen == (t?.name ?? '') ? now.accent : now.border, width: chosen == (t?.name ?? '') ? 3 : 1),
                ),
                clipBehavior: Clip.antiAlias,
                child: InkWell(
                  onTap: () => choose(t?.name ?? ''),
                  child: Padding(
                    padding: const EdgeInsets.all(12),
                    child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                      Text(t?.label ?? 'System', maxLines: 1, overflow: TextOverflow.ellipsis, style: TextStyle(color: t?.text ?? now.text)),
                      const SizedBox(height: 8),
                      if (t == null)
                        Text('Light or dark', maxLines: 1, style: TextStyle(color: now.muted, fontSize: 11, height: 1.1))
                      else
                        Row(children: [
                          for (final c in [t.accent, t.band('good'), t.band('moderate'), t.band('very_poor')])
                            Padding(padding: const EdgeInsets.only(right: 6), child: Dot(c, size: 12)),
                        ]),
                    ]),
                  ),
                ),
              ),
            ),
          ),
      ]);
    });
  }
}

class _ServerForm extends ConsumerStatefulWidget {
  const _ServerForm();
  @override
  ConsumerState<_ServerForm> createState() => _ServerFormState();
}

class _ServerFormState extends ConsumerState<_ServerForm> {
  final _address = TextEditingController(), _password = TextEditingController();
  bool _busy = false;
  String _problem = '';

  @override
  void dispose() {
    _address.dispose();
    _password.dispose();
    super.dispose();
  }

  Future<void> _connect() async {
    final url = Server.address(_address.text);
    if (url == null || _password.text.isEmpty) {
      setState(() => _problem = url == null ? 'That is not an address' : 'The password is missing');
      return;
    }
    setState(() {
      _busy = true;
      _problem = '';
    });
    var problem = '';
    try {
      await ref.read(listProvider.notifier).connect(url, _password.text);
      _password.clear();
    } on ServiceException catch (e) {
      problem = e.message;
    }
    if (!mounted) return;
    setState(() {
      _busy = false;
      _problem = problem;
    });
  }

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    final server = ref.watch(settingsProvider).get('server');
    if (server.isNotEmpty) {
      final problem = ref.watch(syncProvider);
      return Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text(problem.isEmpty ? 'The places are kept in step with $server.' : '$problem. The app goes on without it and tries again later.'),
        Wrap(children: [
          TextButton(onPressed: () => ref.read(listProvider.notifier).sync(), child: const Text('Sync now')),
          TextButton(onPressed: () => ref.read(listProvider.notifier).disconnect(), child: const Text('Disconnect')),
        ]),
      ]);
    }
    return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
      TextField(
          controller: _address, autocorrect: false, keyboardType: TextInputType.url, decoration: const InputDecoration(hintText: 'outside.example.org')),
      const SizedBox(height: 10),
      TextField(controller: _password, obscureText: true, onSubmitted: (_) => _connect(), decoration: const InputDecoration(hintText: 'Password')),
      if (_problem.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 8), child: Text(_problem, style: TextStyle(color: p.danger))),
      const SizedBox(height: 10),
      FilledButton(onPressed: _busy ? null : _connect, child: Text(_busy ? 'Asking the server…' : 'Connect')),
    ]);
  }
}

class _ServiceForm extends ConsumerWidget {
  const _ServiceForm();
  @override
  Widget build(BuildContext context, WidgetRef ref) {
    const d = Services.defaults;
    final settings = ref.read(settingsProvider);
    return Column(children: [
      for (final (key, label, standard) in [
        ('forecast_url', 'Forecast', d.forecast),
        ('air_url', 'Air', d.air),
        ('search_url', 'Search', d.search),
        ('address_url', 'Addresses', d.address),
        ('alerts_url', 'Warnings', d.alerts),
        ('sensors_url', 'Citizens\' sensors', d.sensors),
        ('official_url', 'Official stations', d.official),
        ('tiles_url', 'Map', Settings.osm),
      ])
        Padding(
          padding: const EdgeInsets.only(bottom: 10),
          child: TextFormField(
            initialValue: settings.get(key),
            autocorrect: false,
            keyboardType: TextInputType.url,
            onChanged: (v) => ref.read(settingsProvider.notifier).set(key, v.trim()),
            decoration: InputDecoration(labelText: label, hintText: standard, floatingLabelBehavior: FloatingLabelBehavior.always),
          ),
        ),
    ]);
  }
}
