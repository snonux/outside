/// The background job: once an hour, while a notification is switched on
/// or the widget is on the home screen, it asks for the forecast of the
/// first place. It runs in an isolate of its own, without the app's
/// screens, on androidx.work (no Play services).
library;

import 'dart:io';
import 'dart:ui';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:path_provider/path_provider.dart';
import 'package:timezone/data/latest.dart' as tz;
import 'package:workmanager/workmanager.dart';

import '../state/settings.dart';
import '../state/state.dart';
import '../state/store.dart';
import '../ui/palette.dart';
import '../weather/report.dart';
import '../weather/tables.dart';
import 'notices.dart';
import 'widget.dart';

const _job = 'look-outside';

/// The parts the app and the job both stand on.
Future<Env> openEnv() async {
  tz.initializeTimeZones();
  return Env(
    store: DiskStore(Directory('${(await getApplicationSupportDirectory()).path}/outside')),
    secret: const KeystoreSecret(),
    tables: await Tables.load(rootBundle),
    schedule: schedule,
  );
}

Future<void> schedule(bool on) async {
  final work = Workmanager();
  await work.initialize(_worker);
  if (!on) return work.cancelByUniqueName(_job);
  await work.registerPeriodicTask(_job, _job,
      frequency: const Duration(hours: 1),
      // Kept as it is: each start of the app would put it off otherwise.
      existingWorkPolicy: ExistingPeriodicWorkPolicy.keep,
      constraints: Constraints(networkType: NetworkType.connected));
}

@pragma('vm:entry-point')
void _worker() {
  Workmanager().executeTask((_, _) async {
    WidgetsFlutterBinding.ensureInitialized();
    DartPluginRegistrant.ensureInitialized();
    return look(await openEnv(), await Themes.load(rootBundle));
  });
}

/// One round. False: try again soon.
Future<bool> look(Env env, Themes themes) async {
  final settings = Settings.read(env.store);
  final place = settings.here ?? readPlaces(env.store).shown.firstOrNull;
  if (place == null) return true;
  final Report r;
  try {
    r = buildReport(await fetchForecast(env, settings, place), env.now(), settings.options, env.tables);
  } on Object {
    return false;
  }
  await showWidget(env, themes, settings, place.name, r);
  if (await env.platform.mayNotify()) {
    for (final n in untold(env.store, notices(place.name, r, settings))) {
      await env.platform.notify(tag: n.tag, title: n.title, text: n.text);
    }
  }
  return true;
}

/// Hands the widget a report, in the chosen theme.
Future<void> showWidget(Env env, Themes themes, Settings settings, String place, Report r) {
  final dark = PlatformDispatcher.instance.platformBrightness == Brightness.dark;
  return env.platform.updateWidget(widgetData(place, r, themes.pick(settings.get('theme'), dark: dark)));
}
