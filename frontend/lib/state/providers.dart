import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:shared_preferences/shared_preferences.dart';
import '../data/services/api_client.dart';
import '../data/models/row_response.dart';
import '../data/models/game.dart';
import '../data/models/prefs.dart';
import '../utils/env.dart';

// Shared preferences provider
final sharedPreferencesProvider = Provider<SharedPreferences>((ref) {
  throw UnimplementedError();
});

// API client provider
final apiClientProvider = Provider<ApiClient>((ref) {
  final userId = ref.watch(userIdProvider);
  return ApiClient(
    baseUrl: Env.webApiBaseUrl,
    userId: userId,
  );
});

// User ID provider
final userIdProvider = StateProvider<String>((ref) {
  final prefs = ref.watch(sharedPreferencesProvider);
  return prefs.getString('user_id') ?? '11111111-1111-1111-1111-111111111111';
});

// Home recommendations provider
final homeRecommendationsProvider = FutureProvider<HomeRows>((ref) async {
  final api = ref.watch(apiClientProvider);
  return await api.getHomeRecommendations();
});

// Game detail provider
final gameDetailProvider = FutureProvider.family<Game, String>((ref, gameId) async {
  final api = ref.watch(apiClientProvider);
  return await api.getGame(gameId);
});

// Similar games provider
final similarGamesProvider = FutureProvider.family<List<Game>, String>((ref, gameId) async {
  final api = ref.watch(apiClientProvider);
  return await api.getSimilarGames(gameId);
});

// User preferences provider
final userPreferencesProvider = StateNotifierProvider<UserPreferencesNotifier, UserPreferences>((ref) {
  return UserPreferencesNotifier(ref);
});

class UserPreferencesNotifier extends StateNotifier<UserPreferences> {
  final Ref ref;

  UserPreferencesNotifier(this.ref) : super(UserPreferences()) {
    _loadPreferences();
  }

  Future<void> _loadPreferences() async {
    final prefs = ref.read(sharedPreferencesProvider);
    final savedPrefs = prefs.getString('user_preferences');
    if (savedPrefs != null) {
      // Parse saved preferences
      // For now, just use defaults
    }
  }

  Future<void> updatePreferences(UserPreferences newPrefs) async {
    state = newPrefs;
    
    // Save to backend
    final api = ref.read(apiClientProvider);
    await api.updatePreferences(newPrefs);
    
    // Save locally
    final prefs = ref.read(sharedPreferencesProvider);
    await prefs.setString('user_preferences', newPrefs.toJson().toString());
  }

  void updateDiscoveryBias(int value) {
    state = state.copyWith(discoveryBias: value);
  }

  void updatePopularityWeight(int value) {
    state = state.copyWith(popularityWeight: value);
  }

  void updateLanguages(List<String> languages) {
    state = state.copyWith(languages: languages);
  }

  void updateProviders(List<String> providers) {
    state = state.copyWith(providers: providers);
  }

  void updateMechanics(List<String> mechanics) {
    state = state.copyWith(mechanics: mechanics);
  }

  void updateExcludedThemes(List<String> themes) {
    state = state.copyWith(excludedThemes: themes);
  }
}

// Session timer provider
final sessionTimerProvider = StateNotifierProvider<SessionTimerNotifier, Duration>((ref) {
  return SessionTimerNotifier();
});

class SessionTimerNotifier extends StateNotifier<Duration> {
  SessionTimerNotifier() : super(Duration.zero) {
    _startTimer();
  }

  void _startTimer() {
    Stream.periodic(const Duration(seconds: 1), (i) => i).listen((_) {
      state = state + const Duration(seconds: 1);
    });
  }

  void reset() {
    state = Duration.zero;
  }
}

// RG (Responsible Gaming) state provider
final rgStateProvider = StateNotifierProvider<RGStateNotifier, RGState>((ref) {
  return RGStateNotifier(ref);
});

class RGState {
  final bool isSelfExcluded;
  final bool isOnCoolOff;
  final Duration? coolOffRemaining;

  RGState({
    this.isSelfExcluded = false,
    this.isOnCoolOff = false,
    this.coolOffRemaining,
  });
}

class RGStateNotifier extends StateNotifier<RGState> {
  final Ref ref;

  RGStateNotifier(this.ref) : super(RGState()) {
    _loadRGState();
  }

  Future<void> _loadRGState() async {
    final prefs = ref.read(sharedPreferencesProvider);
    final isExcluded = prefs.getBool('rg_self_excluded') ?? false;
    final coolOffUntil = prefs.getInt('rg_cool_off_until');
    
    if (coolOffUntil != null) {
      final coolOffDate = DateTime.fromMillisecondsSinceEpoch(coolOffUntil);
      final now = DateTime.now();
      if (coolOffDate.isAfter(now)) {
        state = RGState(
          isSelfExcluded: isExcluded,
          isOnCoolOff: true,
          coolOffRemaining: coolOffDate.difference(now),
        );
      }
    } else {
      state = RGState(isSelfExcluded: isExcluded);
    }
  }

  Future<void> setSelfExcluded(bool excluded) async {
    state = RGState(isSelfExcluded: excluded);
    final prefs = ref.read(sharedPreferencesProvider);
    await prefs.setBool('rg_self_excluded', excluded);
  }

  Future<void> setCoolOff(Duration duration) async {
    final until = DateTime.now().add(duration);
    state = RGState(
      isOnCoolOff: true,
      coolOffRemaining: duration,
    );
    final prefs = ref.read(sharedPreferencesProvider);
    await prefs.setInt('rg_cool_off_until', until.millisecondsSinceEpoch);
  }
}
