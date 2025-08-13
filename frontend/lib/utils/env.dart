class Env {
  static const String apiBaseUrl = String.fromEnvironment(
    'API_BASE_URL',
    defaultValue: 'http://localhost:8080',
  );

  // For web builds running in Docker
  static String get webApiBaseUrl {
    // When running in browser, use relative path to go through nginx proxy
    return '/api';
  }
}
