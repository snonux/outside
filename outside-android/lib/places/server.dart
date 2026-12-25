/// Keeps the places in step with an Outside server (docs/API.md). The
/// app needs the server for nothing else.
library;

import 'dart:async';
import 'dart:convert';
import 'dart:io';

import '../weather/client.dart';
import 'places.dart';

class Server {
  const Server(this.url, this.password);
  final String url, password;

  /// The address as it is kept: https unless said otherwise. Null when
  /// it is none.
  static String? address(String typed) {
    var s = typed.trim().replaceAll(RegExp(r'/+$'), '');
    if (s.isEmpty) return null;
    if (!s.contains('://')) s = 'https://$s';
    final uri = Uri.tryParse(s);
    return uri != null && uri.host.isNotEmpty && (uri.isScheme('https') || uri.isScheme('http')) ? s : null;
  }

  Future<List<Place>> sync(List<Place> list) async {
    final client = HttpClient()..connectionTimeout = const Duration(seconds: 8);
    final int status;
    final String body;
    try {
      final req = await client.postUrl(Uri.parse('$url/api/sync'));
      req.headers.contentType = ContentType.json;
      // Header values are bytes; the password goes as its UTF-8.
      req.headers.set('X-Outside-Password', String.fromCharCodes(utf8.encode(password)));
      req.add(utf8.encode(jsonEncode(PlaceList(list).toJson())));
      final res = await req.close().timeout(const Duration(seconds: 10));
      status = res.statusCode;
      body = await res.transform(utf8.decoder).join().timeout(const Duration(seconds: 10));
    } on TimeoutException {
      throw const ServiceException('The server did not answer in time');
    } on IOException {
      throw const ServiceException('The server cannot be reached');
    } on FormatException {
      throw const ServiceException('That is not an Outside server');
    } finally {
      client.close(force: true);
    }
    if (status == 401) throw const ServiceException('The server does not accept the password');
    try {
      final answer = jsonDecode(body) as Map<String, dynamic>;
      if (status != 200) throw ServiceException(answer['error'] as String);
      final places = PlaceList.fromJson(answer).all;
      if (places.any((p) => !p.valid)) throw const FormatException();
      return places;
    } on FormatException {
      throw ServiceException(status == 200 ? 'That is not an Outside server' : 'The server answered $status');
    } on TypeError {
      throw ServiceException(status == 200 ? 'That is not an Outside server' : 'The server answered $status');
    }
  }
}
