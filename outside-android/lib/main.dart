import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'background/job.dart';
import 'state/state.dart';
import 'ui/home.dart';
import 'ui/palette.dart';
import 'ui/settings_sheet.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  LicenseRegistry.addLicense(() async* {
    yield const LicenseEntryWithLineBreaks(['Weather and air data'], 'Open-Meteo.com, CC BY 4.0\nCAMS ENSEMBLE data by the Copernicus Atmosphere Monitoring Service\nPlaces: GeoNames, CC BY 4.0\nAddresses and map: OpenStreetMap contributors, ODbL\nMeasurements: Sensor.Community, DbCL 1.0; World Air Quality Index Project and the agencies of its stations');
  });
  final env = await openEnv();
  final themes = await Themes.load(rootBundle);
  runApp(ProviderScope(overrides: [envProvider.overrideWithValue(env), themesProvider.overrideWithValue(themes)], child: const OutsideApp()));
}

class OutsideApp extends ConsumerWidget {
  const OutsideApp({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final name = ref.watch(settingsProvider.select((s) => s.get('theme')));
    final themes = ref.watch(themesProvider);
    return MaterialApp(
      title: 'Outside',
      debugShowCheckedModeBanner: false,
      theme: themes.pick(name, dark: false).theme,
      darkTheme: themes.pick(name, dark: true).theme,
      builder: (context, child) => AnnotatedRegion<SystemUiOverlayStyle>(
        value: (Palette.of(context).dark ? SystemUiOverlayStyle.light : SystemUiOverlayStyle.dark)
            .copyWith(statusBarColor: Colors.transparent, systemNavigationBarColor: Palette.of(context).background),
        child: child!,
      ),
      home: const Home(),
    );
  }
}
