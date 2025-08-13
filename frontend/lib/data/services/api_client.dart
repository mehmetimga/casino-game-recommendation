import 'package:dio/dio.dart';
import '../models/game.dart';
import '../models/row_response.dart';
import '../models/prefs.dart';

class ApiClient {
  final Dio _dio;
  final String userId;

  ApiClient({required String baseUrl, this.userId = '11111111-1111-1111-1111-111111111111'})
      : _dio = Dio(BaseOptions(
          baseUrl: baseUrl,
          connectTimeout: const Duration(seconds: 30),
          receiveTimeout: const Duration(seconds: 30),
          headers: {
            'Content-Type': 'application/json',
          },
        )) {
    // Add interceptor for logging
    _dio.interceptors.add(LogInterceptor(
      requestBody: true,
      responseBody: true,
    ));
  }

  Future<Game> getGame(String id) async {
    try {
      final response = await _dio.get('/games/$id');
      final gameData = response.data['game'] ?? response.data;
      return Game.fromJson(gameData);
    } on DioException catch (e) {
      throw _handleError(e);
    }
  }

  Future<HomeRows> getHomeRecommendations({int limit = 24}) async {
    try {
      final response = await _dio.post('/recommend/home', data: {
        'user_id': userId,
        'limit': limit,
      });
      return HomeRows.fromJson(response.data);
    } on DioException catch (e) {
      throw _handleError(e);
    }
  }

  Future<List<Game>> getSimilarGames(String gameId, {int limit = 12}) async {
    try {
      final response = await _dio.post('/recommend/similar', data: {
        'user_id': userId,
        'game_id': gameId,
        'limit': limit,
      });
      return (response.data['games'] as List)
          .map((e) => Game.fromJson(e))
          .toList();
    } on DioException catch (e) {
      throw _handleError(e);
    }
  }

  Future<void> sendEvent({
    required String gameId,
    required String eventType,
    double? value,
  }) async {
    try {
      await _dio.post('/event', data: {
        'user_id': userId,
        'game_id': gameId,
        'event_type': eventType,
        if (value != null) 'value': value,
      });
    } on DioException catch (e) {
      // Log error but don't throw for event tracking
      print('Failed to send event: ${e.message}');
    }
  }

  Future<void> updatePreferences(UserPreferences prefs) async {
    try {
      await _dio.post('/prefs/$userId', data: prefs.toJson());
    } on DioException catch (e) {
      throw _handleError(e);
    }
  }

  String _handleError(DioException error) {
    if (error.type == DioExceptionType.connectionTimeout) {
      return 'Connection timeout';
    } else if (error.type == DioExceptionType.receiveTimeout) {
      return 'Receive timeout';
    } else if (error.type == DioExceptionType.connectionError) {
      return 'No internet connection';
    } else if (error.response != null) {
      final message = error.response?.data['error'] ?? 'Server error';
      return message;
    }
    return 'Unknown error occurred';
  }
}
