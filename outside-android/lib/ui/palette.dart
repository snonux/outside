/// The themes (assets/shared/themes.json, made by tool/themes.py) and
/// what Flutter makes of them.
library;

import 'dart:convert';

import 'package:flutter/material.dart';

/// The colours of one theme by role.
class Palette extends ThemeExtension<Palette> {
  Palette(this.name, this.label, this.dark, this._colors);

  factory Palette.fromJson(Map<String, dynamic> j) => Palette(j['name'] as String, j['label'] as String, j['base'] == 'dark', {
        for (final e in (j['colors'] as Map<String, dynamic>).entries)
          e.key: Color(0xff000000 | int.parse((e.value as String).substring(1), radix: 16)),
      });

  static Palette of(BuildContext context) => Theme.of(context).extension<Palette>()!;

  final String name, label;
  final bool dark;
  final Map<String, Color> _colors;

  Color get background => _colors['background']!;
  Color get surface => _colors['surface']!;
  Color get raised => _colors['raised']!;
  Color get text => _colors['text']!;
  Color get muted => _colors['muted']!;
  Color get border => _colors['border']!;
  Color get accent => _colors['accent']!;
  Color get accentText => _colors['accent_text']!;
  Color get rain => _colors['rain']!;
  Color get glow => _colors['glow']!;
  Color get danger => _colors['danger']!;

  /// The colour of an air, pollen or UV band; muted for none.
  Color band(String key) => _colors[key] ?? muted;

  /// The colour of a temperature in degrees Celsius.
  Color warmth(double celsius) => _colors[celsius < 8 ? 'cold' : celsius < 22 ? 'mild' : 'warm']!;

  Color severity(String s) => switch (s) { 'extreme' => danger, 'severe' => band('poor'), _ => band('moderate') };

  @override
  Palette copyWith() => this;
  @override
  Palette lerp(Palette? other, double t) => t < 0.5 ? this : other ?? this;

  late final ThemeData theme = _theme();

  ThemeData _theme() {
    final scheme = ColorScheme(
      brightness: dark ? Brightness.dark : Brightness.light,
      primary: accent, onPrimary: accentText, secondary: accent, onSecondary: accentText, error: danger, onError: surface,
      surface: surface, onSurface: text, onSurfaceVariant: muted, outline: border, outlineVariant: border,
      surfaceContainerHighest: raised, surfaceContainerHigh: raised, surfaceContainer: raised, surfaceContainerLow: surface,
      surfaceTint: Colors.transparent, inverseSurface: text, onInverseSurface: background, inversePrimary: background,
    );
    return ThemeData(
      colorScheme: scheme,
      // For signs that Roboto may lack, such as the small 2 of NO₂.
      fontFamilyFallback: const ['sans-serif'],
      scaffoldBackgroundColor: background,
      extensions: [this],
      dividerTheme: DividerThemeData(color: border.withValues(alpha: 0.45), thickness: 1, space: 1),
      bottomSheetTheme: BottomSheetThemeData(backgroundColor: surface, showDragHandle: true, dragHandleColor: border),
      inputDecorationTheme: InputDecorationThemeData(
        filled: true, fillColor: raised, hintStyle: TextStyle(color: muted), isDense: true,
        border: OutlineInputBorder(borderRadius: BorderRadius.circular(14), borderSide: BorderSide(color: border)),
        enabledBorder: OutlineInputBorder(borderRadius: BorderRadius.circular(14), borderSide: BorderSide(color: border)),
      ),
    );
  }
}

class Themes {
  Themes(Map<String, dynamic> j)
      : all = [for (final t in j['themes'] as List) Palette.fromJson(t as Map<String, dynamic>)],
        _light = j['default_light'] as String,
        _dark = j['default_dark'] as String;

  static Future<Themes> load(AssetBundle bundle) async =>
      Themes(jsonDecode(await bundle.loadString('assets/shared/themes.json')) as Map<String, dynamic>);

  final List<Palette> all;
  final String _light, _dark;

  Palette? named(String name) => all.where((t) => t.name == name).firstOrNull;

  /// The chosen theme; without a choice that of the system.
  Palette pick(String name, {required bool dark}) => named(name) ?? named(dark ? _dark : _light)!;
}
