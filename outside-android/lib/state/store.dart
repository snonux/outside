/// What the app keeps on the phone: small files with JSON in the app's
/// private directory. The background job runs beside the app, so each
/// file has one writer: the settings and the places are the app's, the
/// list of notifications that were shown is the job's, and a forecast
/// may come from both, whole each time.
library;

import 'dart:convert';
import 'dart:io';

import 'package:flutter_secure_storage/flutter_secure_storage.dart';

abstract interface class Store {
  String? read(String name);
  void write(String name, String text);
  void remove(String name);
}

class DiskStore implements Store {
  DiskStore(this.dir) {
    dir.createSync(recursive: true);
  }
  final Directory dir;

  File _file(String name) => File('${dir.path}/$name');

  @override
  String? read(String name) {
    try {
      return _file(name).readAsStringSync();
    } on FileSystemException {
      return null;
    }
  }

  /// Under another name first: a file is never found half written.
  @override
  void write(String name, String text) {
    final other = File('${dir.path}/$name.${identityHashCode(this)}.new')..writeAsStringSync(text, flush: true);
    other.renameSync(_file(name).path);
  }

  @override
  void remove(String name) {
    try {
      _file(name).deleteSync();
    } on FileSystemException {
      // It was not there.
    }
  }
}

/// The JSON object in a file, or null when there is none that reads.
Map<String, dynamic>? readObject(Store store, String name) {
  try {
    return jsonDecode(store.read(name) ?? 'null') as Map<String, dynamic>?;
  } on Exception {
    return null;
  } on TypeError {
    return null;
  }
}

/// The server's password.
abstract interface class Secret {
  Future<String> read();
  Future<void> write(String password);
}

class KeystoreSecret implements Secret {
  const KeystoreSecret();
  static const _storage = FlutterSecureStorage();
  static const _key = 'server_password';

  @override
  Future<String> read() async {
    try {
      return await _storage.read(key: _key) ?? '';
    } on Exception {
      return ''; // a key that Android has lost: sign in again
    }
  }

  @override
  Future<void> write(String password) => password.isEmpty ? _storage.delete(key: _key) : _storage.write(key: _key, value: password);
}
