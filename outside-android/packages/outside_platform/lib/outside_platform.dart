/// Android's location, notifications and home screen widget, over one
/// method channel (android/.../OutsidePlatformPlugin.kt).
library;

import 'package:flutter/services.dart';

class OutsidePlatform {
  const OutsidePlatform();

  static const _channel = MethodChannel('org.buetow.outside/platform');

  /// Where the phone is, to about a kilometre or two: asks for the
  /// permission (approximate only) when needed. Null: not allowed,
  /// switched off, or no answer in time.
  Future<({double lat, double lon})?> locate() async {
    final at = await _channel.invokeListMethod<double>('locate');
    return at == null || at.length != 2 ? null : (lat: at[0], lon: at[1]);
  }

  /// Asks for the permission to show notifications (Android 13 and
  /// later); true when the app may.
  Future<bool> askToNotify() async => await _channel.invokeMethod<bool>('askToNotify') ?? false;

  /// Whether the app may show notifications at all.
  Future<bool> mayNotify() async => await _channel.invokeMethod<bool>('mayNotify') ?? false;

  /// Shows (or replaces) the notification called [tag].
  Future<void> notify({required String tag, required String title, required String text}) =>
      _channel.invokeMethod<void>('notify', {'tag': tag, 'title': title, 'text': text});

  /// Hands the widget what it shows. It keeps it and draws itself.
  Future<void> updateWidget(Map<String, Object> data) => _channel.invokeMethod<void>('updateWidget', data);

  /// Whether a widget is on the home screen.
  Future<bool> hasWidget() async => await _channel.invokeMethod<bool>('hasWidget') ?? false;
}
